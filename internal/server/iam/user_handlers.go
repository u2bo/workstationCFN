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

type ManagedUserPayload struct {
	ID                   string   `json:"id"`
	Username             string   `json:"username"`
	DisplayName          string   `json:"display_name"`
	Description          string   `json:"description"`
	RoleID               string   `json:"role_id"`
	RoleCode             string   `json:"role_code"`
	RoleName             string   `json:"role_name"`
	Status               string   `json:"status"`
	Permissions          []string `json:"permissions"`
	IsSystem             bool     `json:"is_system"`
	Source               string   `json:"source"`
	ExternalDN           string   `json:"external_dn,omitempty"`
	ExternalUsername     string   `json:"external_username,omitempty"`
	Email                string   `json:"email,omitempty"`
	LastDirectoryLoginAt int64    `json:"last_directory_login_at,omitempty"`
}

type UserHandlers struct {
	DB            *sql.DB
	AuthService   AuthService
	NowMillis     func(context.Context) int64
	RandomID      func(string) (string, error)
	PasswordHash  func(string) string
	AuditRecorder shared.AuditRecorder
}

func (h UserHandlers) HandleUsers(w http.ResponseWriter, r *http.Request, actor AuthUser) {
	switch r.Method {
	case http.MethodGet:
		rows, err := ListUsers(r.Context(), h.DB)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		items := make([]ManagedUserPayload, 0, len(rows))
		for _, row := range rows {
			payload, err := h.managedUserPayloadByID(r.Context(), row.ID)
			if err != nil {
				httpapi.WriteError(w, err)
				return
			}
			items = append(items, payload)
		}
		httpapi.WriteJSON(w, http.StatusOK, items)
	case http.MethodPost:
		var req struct {
			Username    string `json:"username"`
			DisplayName string `json:"display_name"`
			Description string `json:"description"`
			Password    string `json:"password"`
			RoleID      string `json:"role_id"`
		}
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		req.Username = strings.TrimSpace(req.Username)
		req.Password = strings.TrimSpace(req.Password)
		req.RoleID = strings.TrimSpace(req.RoleID)
		if req.Username == "" || req.Password == "" || req.RoleID == "" {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "username, password and role_id are required"})
			return
		}
		role, err := GetRole(r.Context(), h.DB, req.RoleID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "role not found"})
				return
			}
			httpapi.WriteError(w, err)
			return
		}

		now := h.now(r.Context())
		userID, err := h.randomID("usr")
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		displayName := firstNonEmpty(strings.TrimSpace(req.DisplayName), req.Username)
		description := strings.TrimSpace(req.Description)
		err = CreateUser(r.Context(), h.DB, CreateUserRequest{
			ID:                userID,
			Username:          req.Username,
			PasswordHash:      h.passwordHashValue(req.Password),
			Role:              role.Code,
			DisplayName:       displayName,
			Description:       description,
			RoleID:            role.ID,
			IsSystem:          false,
			Status:            "active",
			TokenVersion:      1,
			PasswordChangedAt: now,
			CreatedAt:         now,
			UpdatedAt:         now,
		})
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		payload, err := h.managedUserPayloadByID(r.Context(), userID)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, actor, shared.AuditEvent{
			Module:     auditModuleUsers,
			Action:     "create",
			ObjectType: "user",
			ObjectID:   userID,
			ObjectName: payload.Username,
			Result:     shared.AuditResultSuccess,
			ChangeSummary: map[string]any{
				"username":     payload.Username,
				"display_name": payload.DisplayName,
				"description":  payload.Description,
				"role_id":      payload.RoleID,
				"role_code":    payload.RoleCode,
				"status":       payload.Status,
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

func (h UserHandlers) HandleUserRoute(w http.ResponseWriter, r *http.Request, actor AuthUser) {
	userID := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/users/"), "/")
	switch {
	case userID == "":
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "user route not found"})
	case strings.HasSuffix(userID, "/reset-password") && r.Method == http.MethodPost:
		h.handleUserResetPassword(w, r, actor, strings.TrimSuffix(userID, "/reset-password"))
	case strings.HasSuffix(userID, "/disable") && r.Method == http.MethodPost:
		h.handleUserStatusAction(w, r, actor, strings.TrimSuffix(userID, "/disable"), "disabled")
	case strings.HasSuffix(userID, "/enable") && r.Method == http.MethodPost:
		h.handleUserStatusAction(w, r, actor, strings.TrimSuffix(userID, "/enable"), "active")
	case strings.HasSuffix(userID, "/logout-all") && r.Method == http.MethodPost:
		h.handleUserLogoutAll(w, r, actor, strings.TrimSuffix(userID, "/logout-all"))
	case r.Method == http.MethodDelete:
		h.handleUserDelete(w, r, actor, userID)
	case r.Method == http.MethodGet:
		payload, err := h.managedUserPayloadByID(r.Context(), userID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "user not found"})
				return
			}
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, payload)
	case r.Method == http.MethodPatch:
		h.handleUserPatch(w, r, actor, userID)
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "user route not found"})
	}
}

func (h UserHandlers) handleUserPatch(w http.ResponseWriter, r *http.Request, actor AuthUser, userID string) {
	var req struct {
		DisplayName *string `json:"display_name"`
		Description *string `json:"description"`
		RoleID      *string `json:"role_id"`
	}
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	user, err := GetUser(r.Context(), h.DB, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "user not found"})
			return
		}
		httpapi.WriteError(w, err)
		return
	}
	if err := ensureSystemUserMutable(user); err != nil {
		httpapi.WriteError(w, err)
		return
	}

	nextRoleID := user.RoleID
	if req.RoleID != nil {
		nextRoleID = strings.TrimSpace(*req.RoleID)
	}
	if nextRoleID == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "role_id is required"})
		return
	}
	if err := h.ensureLastAdminSafe(r.Context(), user, nextRoleID, user.Status); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	role, err := GetRole(r.Context(), h.DB, nextRoleID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "role not found"})
			return
		}
		httpapi.WriteError(w, err)
		return
	}

	displayName := firstNonEmpty(valueOrEmpty(req.DisplayName), user.DisplayName, user.Username)
	description := user.Description
	if req.Description != nil {
		description = strings.TrimSpace(*req.Description)
	}

	now := h.now(r.Context())
	if err := UpdateManagedUserProfileAndRole(r.Context(), h.DB, UpdateManagedUserProfileAndRoleRequest{
		UserID:      userID,
		DisplayName: displayName,
		Description: description,
		RoleCode:    role.Code,
		RoleID:      role.ID,
		RoleChanged: role.ID != user.RoleID,
		RevokedAt:   now,
		UpdatedAt:   now,
	}); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	payload, err := h.managedUserPayloadByID(r.Context(), userID)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if auditErr := h.recordAudit(r, actor, shared.AuditEvent{
		Module:     auditModuleUsers,
		Action:     "update",
		ObjectType: "user",
		ObjectID:   userID,
		ObjectName: payload.Username,
		Result:     shared.AuditResultSuccess,
		ChangeSummary: map[string]any{
			"display_name": payload.DisplayName,
			"description":  payload.Description,
			"role_id":      payload.RoleID,
			"role_code":    payload.RoleCode,
		},
	}); auditErr != nil {
		httpapi.WriteError(w, auditErr)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, payload)
}

func (h UserHandlers) handleUserResetPassword(w http.ResponseWriter, r *http.Request, actor AuthUser, userID string) {
	var req struct {
		Password string `json:"password"`
	}
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	req.Password = strings.TrimSpace(req.Password)
	if req.Password == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "password is required"})
		return
	}
	user, err := GetUser(r.Context(), h.DB, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "user not found"})
			return
		}
		httpapi.WriteError(w, err)
		return
	}
	if err := ensureSystemUserMutable(user); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if user.Source == "ldap" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusConflict, Code: "DIRECTORY_USER_PASSWORD_MANAGED_EXTERNALLY", Message: "directory user password is managed externally"})
		return
	}

	now := h.now(r.Context())
	if err := ResetManagedUserPassword(r.Context(), h.DB, ResetManagedUserPasswordRequest{
		UserID:       userID,
		PasswordHash: h.passwordHashValue(req.Password),
		ChangedAt:    now,
		UpdatedAt:    now,
	}); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if auditErr := h.recordAudit(r, actor, shared.AuditEvent{
		Module:     auditModuleUsers,
		Action:     "reset_password",
		ObjectType: "user",
		ObjectID:   userID,
		ObjectName: user.Username,
		Result:     shared.AuditResultSuccess,
		ChangeSummary: map[string]any{
			"password_changed": true,
		},
	}); auditErr != nil {
		httpapi.WriteError(w, auditErr)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h UserHandlers) handleUserStatusAction(w http.ResponseWriter, r *http.Request, actor AuthUser, userID, status string) {
	user, err := GetUser(r.Context(), h.DB, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "user not found"})
			return
		}
		httpapi.WriteError(w, err)
		return
	}
	if err := ensureSystemUserMutable(user); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if err := h.ensureLastAdminSafe(r.Context(), user, user.RoleID, status); err != nil {
		httpapi.WriteError(w, err)
		return
	}

	now := h.now(r.Context())
	if err := UpdateManagedUserStatus(r.Context(), h.DB, UpdateManagedUserStatusRequest{
		UserID:         userID,
		Status:         status,
		RevokeSessions: status == "disabled",
		RevokedAt:      now,
		UpdatedAt:      now,
	}); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	action := "enable"
	if status == "disabled" {
		action = "disable"
	}
	if auditErr := h.recordAudit(r, actor, shared.AuditEvent{
		Module:     auditModuleUsers,
		Action:     action,
		ObjectType: "user",
		ObjectID:   userID,
		ObjectName: user.Username,
		Result:     shared.AuditResultSuccess,
		ChangeSummary: map[string]any{
			"status": status,
		},
	}); auditErr != nil {
		httpapi.WriteError(w, auditErr)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h UserHandlers) handleUserDelete(w http.ResponseWriter, r *http.Request, actor AuthUser, userID string) {
	user, err := GetUser(r.Context(), h.DB, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "user not found"})
			return
		}
		httpapi.WriteError(w, err)
		return
	}
	if err := ensureSystemUserMutable(user); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if actor.ID == userID {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusConflict, Code: "SELF_DELETE_CONFLICT", Message: "cannot delete the current user"})
		return
	}
	if err := h.ensureLastAdminSafe(r.Context(), user, "", "deleted"); err != nil {
		httpapi.WriteError(w, err)
		return
	}

	if err := DeleteManagedUser(r.Context(), h.DB, userID); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if auditErr := h.recordAudit(r, actor, shared.AuditEvent{
		Module:     auditModuleUsers,
		Action:     "delete",
		ObjectType: "user",
		ObjectID:   userID,
		ObjectName: user.Username,
		Result:     shared.AuditResultSuccess,
	}); auditErr != nil {
		httpapi.WriteError(w, auditErr)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h UserHandlers) handleUserLogoutAll(w http.ResponseWriter, r *http.Request, actor AuthUser, userID string) {
	if err := h.AuthService.RevokeAllSessionsAndBumpUser(r.Context(), userID); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	if auditErr := h.recordAudit(r, actor, shared.AuditEvent{
		Module:     auditModuleUsers,
		Action:     "logout_all",
		ObjectType: "user",
		ObjectID:   userID,
		Result:     shared.AuditResultSuccess,
	}); auditErr != nil {
		httpapi.WriteError(w, auditErr)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
