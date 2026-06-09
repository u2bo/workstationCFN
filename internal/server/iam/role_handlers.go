package iam

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"workstation-cfn/internal/server/httpapi"
	"workstation-cfn/internal/server/shared"
)

type ManagedRolePayload struct {
	ID                string   `json:"id"`
	Code              string   `json:"code"`
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	IsBuiltin         bool     `json:"is_builtin"`
	Status            string   `json:"status"`
	PermissionVersion int64    `json:"permission_version"`
	Permissions       []string `json:"permissions"`
}

type RoleHandlers struct {
	DB            *sql.DB
	NowMillis     func(context.Context) int64
	RandomID      func(string) (string, error)
	AuditRecorder shared.AuditRecorder
}

func (h RoleHandlers) HandlePermissionCatalog(w http.ResponseWriter, r *http.Request, actor AuthUser) {
	if r.Method != http.MethodGet {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, PermissionCatalog())
}

func (h RoleHandlers) HandleRoles(w http.ResponseWriter, r *http.Request, actor AuthUser) {
	switch r.Method {
	case http.MethodGet:
		rows, err := ListRoles(r.Context(), h.DB)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		items := make([]ManagedRolePayload, 0, len(rows))
		for _, row := range rows {
			payload, err := h.managedRolePayloadByID(r.Context(), row.ID)
			if err != nil {
				httpapi.WriteError(w, err)
				return
			}
			items = append(items, payload)
		}
		httpapi.WriteJSON(w, http.StatusOK, items)
	case http.MethodPost:
		var req struct {
			Code        string   `json:"code"`
			Name        string   `json:"name"`
			Description string   `json:"description"`
			Permissions []string `json:"permissions"`
		}
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		if req.Code == "" || req.Name == "" {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "code and name are required"})
			return
		}
		if err := validatePermissionCodes(req.Permissions); err != nil {
			httpapi.WriteError(w, err)
			return
		}
		roleID, err := h.randomID("role")
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		now := h.now(r.Context())
		if err := CreateRole(r.Context(), h.DB, CreateRoleRequest{
			ID:                roleID,
			Code:              req.Code,
			Name:              req.Name,
			Description:       req.Description,
			IsBuiltin:         false,
			Status:            "active",
			PermissionVersion: 1,
			CreatedAt:         now,
			UpdatedAt:         now,
		}); err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if err := h.replaceRolePermissions(r.Context(), roleID, req.Permissions); err != nil {
			httpapi.WriteError(w, err)
			return
		}
		payload, err := h.managedRolePayloadByID(r.Context(), roleID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, actor, shared.AuditEvent{
			Module:     auditModuleRoles,
			Action:     "create",
			ObjectType: "role",
			ObjectID:   payload.ID,
			ObjectName: payload.Name,
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"code":        payload.Code,
				"name":        payload.Name,
				"description": payload.Description,
				"permissions": payload.Permissions,
				"status":      payload.Status,
			},
		}); auditErr != nil {
			httpapi.WriteError(w, auditErr)
			return
		}
		httpapi.WriteJSONStatus(w, http.StatusCreated, payload)
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
	}
}

func (h RoleHandlers) HandleRoleRoute(w http.ResponseWriter, r *http.Request, actor AuthUser) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/roles/")
	switch {
	case strings.HasSuffix(rest, "/clone") && r.Method == http.MethodPost:
		h.handleRoleClone(w, r, actor, strings.TrimSuffix(rest, "/clone"))
	case r.Method == http.MethodGet:
		payload, err := h.managedRolePayloadByID(r.Context(), rest)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "role not found"})
				return
			}
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, payload)
	case r.Method == http.MethodPatch:
		h.handleRolePatch(w, r, actor, rest)
	case r.Method == http.MethodDelete:
		h.handleRoleDelete(w, r, actor, rest)
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "role route not found"})
	}
}

func (h RoleHandlers) handleRoleClone(w http.ResponseWriter, r *http.Request, actor AuthUser, roleID string) {
	source, err := h.managedRolePayloadByID(r.Context(), roleID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "role not found"})
			return
		}
		httpapi.WriteError(w, err)
		return
	}
	var req struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	if req.Code == "" || req.Name == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "code and name are required"})
		return
	}
	newRoleID, err := h.randomID("role")
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	now := h.now(r.Context())
	if err := CreateRole(r.Context(), h.DB, CreateRoleRequest{
		ID:                newRoleID,
		Code:              req.Code,
		Name:              req.Name,
		Description:       source.Description,
		IsBuiltin:         false,
		Status:            "active",
		PermissionVersion: 1,
		CreatedAt:         now,
		UpdatedAt:         now,
	}); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if err := h.replaceRolePermissions(r.Context(), newRoleID, source.Permissions); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	payload, err := h.managedRolePayloadByID(r.Context(), newRoleID)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if auditErr := h.recordAudit(r, actor, shared.AuditEvent{
		Module:     auditModuleRoles,
		Action:     "clone",
		ObjectType: "role",
		ObjectID:   payload.ID,
		ObjectName: payload.Name,
		Result:     shared.AuditResultSuccess,
		ChangeSummary: map[string]any{
			"source_role_id": roleID,
			"code":           payload.Code,
			"name":           payload.Name,
			"permissions":    payload.Permissions,
		},
	}); auditErr != nil {
		httpapi.WriteError(w, auditErr)
		return
	}
	httpapi.WriteJSONStatus(w, http.StatusCreated, payload)
}

func (h RoleHandlers) handleRolePatch(w http.ResponseWriter, r *http.Request, actor AuthUser, roleID string) {
	role, err := GetRole(r.Context(), h.DB, roleID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "role not found"})
			return
		}
		httpapi.WriteError(w, err)
		return
	}
	if role.IsBuiltin {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusConflict, Code: "BUILTIN_ROLE_IMMUTABLE", Message: "builtin role cannot be modified"})
		return
	}
	current, err := h.managedRolePayloadByID(r.Context(), roleID)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	var req struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Status      string   `json:"status"`
		Permissions []string `json:"permissions"`
	}
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	if len(req.Permissions) == 0 {
		req.Permissions = current.Permissions
	}
	if err := validatePermissionCodes(req.Permissions); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	nextName := firstNonEmpty(req.Name, role.Name)
	nextDescription := firstNonEmpty(req.Description, current.Description)
	nextStatus := firstNonEmpty(req.Status, role.Status)
	versionChanged := nextStatus != role.Status || !SameStringSet(req.Permissions, current.Permissions)
	now := h.now(r.Context())
	nextPermissionVersion := role.PermissionVersion
	if versionChanged {
		nextPermissionVersion++
	}
	if err := UpdateManagedRole(r.Context(), h.DB, UpdateManagedRoleRequest{
		RoleID:            roleID,
		Name:              nextName,
		Description:       nextDescription,
		Status:            nextStatus,
		PermissionVersion: nextPermissionVersion,
		Permissions:       req.Permissions,
		UpdatedAt:         now,
	}); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	payload, err := h.managedRolePayloadByID(r.Context(), roleID)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	action := "update"
	if !SameStringSet(req.Permissions, current.Permissions) {
		action = "update_permissions"
	}
	if auditErr := h.recordAudit(r, actor, shared.AuditEvent{
		Module:     auditModuleRoles,
		Action:     action,
		ObjectType: "role",
		ObjectID:   roleID,
		ObjectName: payload.Name,
		Result:     shared.AuditResultSuccess,
		ChangeSummary: map[string]any{
			"name":               payload.Name,
			"description":        payload.Description,
			"status":             payload.Status,
			"permissions":        payload.Permissions,
			"previous_perms":     current.Permissions,
			"permission_version": payload.PermissionVersion,
		},
	}); auditErr != nil {
		httpapi.WriteError(w, auditErr)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, payload)
}

func (h RoleHandlers) handleRoleDelete(w http.ResponseWriter, r *http.Request, actor AuthUser, roleID string) {
	role, err := GetRole(r.Context(), h.DB, roleID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "role not found"})
			return
		}
		httpapi.WriteError(w, err)
		return
	}
	if role.IsBuiltin {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusConflict, Code: "BUILTIN_ROLE_IMMUTABLE", Message: "builtin role cannot be deleted"})
		return
	}
	users, err := ListUsersByRoleID(r.Context(), h.DB, roleID)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if len(users) > 0 {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusConflict, Code: "ROLE_IN_USE", Message: "role is still assigned to users"})
		return
	}
	if err := DeleteManagedRole(r.Context(), h.DB, roleID); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if auditErr := h.recordAudit(r, actor, shared.AuditEvent{
		Module:     auditModuleRoles,
		Action:     "delete",
		ObjectType: "role",
		ObjectID:   roleID,
		ObjectName: role.Name,
		Result:     shared.AuditResultSuccess,
	}); auditErr != nil {
		httpapi.WriteError(w, auditErr)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
