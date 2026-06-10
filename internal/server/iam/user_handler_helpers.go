package iam

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"workstation-cfn/internal/server/httpapi"
)

func (h UserHandlers) managedUserPayloadByID(ctx context.Context, userID string) (ManagedUserPayload, error) {
	record, err := ManagedUserByID(ctx, h.DB, userID)
	if err != nil {
		return ManagedUserPayload{}, err
	}

	user := record.User
	roleID := user.RoleID
	roleCode := user.Role
	roleName := ""
	if record.Role != nil {
		roleCode = record.Role.Code
		roleName = record.Role.Name
	}

	return ManagedUserPayload{
		ID:                   user.ID,
		Username:             user.Username,
		DisplayName:          firstNonEmpty(user.DisplayName, user.Username),
		Description:          user.Description,
		RoleID:               roleID,
		RoleCode:             roleCode,
		RoleName:             roleName,
		Status:               user.Status,
		Permissions:          record.Permissions,
		IsSystem:             user.IsSystem,
		Source:               firstNonEmpty(user.Source, "local"),
		ExternalDN:           user.ExternalDN,
		ExternalUsername:     user.ExternalUsername,
		Email:                user.Email,
		LastDirectoryLoginAt: user.LastDirectoryLoginAt,
	}, nil
}

func (h UserHandlers) ensureLastAdminSafe(ctx context.Context, user UserRecord, nextRoleID, nextStatus string) error {
	currentRoleID := user.RoleID
	if currentRoleID != "role_admin" || user.Status != "active" {
		return nil
	}
	if nextRoleID == "" {
		nextRoleID = currentRoleID
	}
	if nextStatus == "" {
		nextStatus = user.Status
	}
	if nextRoleID == "role_admin" && nextStatus == "active" {
		return nil
	}
	count, err := CountUsersByRoleIDAndStatus(ctx, h.DB, "role_admin", "active")
	if err != nil {
		return err
	}
	if count <= 1 {
		return httpapi.HTTPError{Status: http.StatusConflict, Code: "LAST_ADMIN_CONFLICT", Message: "cannot modify the last active admin"}
	}
	return nil
}

func (h UserHandlers) now(ctx context.Context) int64 {
	if h.NowMillis != nil {
		return h.NowMillis(ctx)
	}
	return time.Now().UnixMilli()
}

func (h UserHandlers) randomID(prefix string) (string, error) {
	if h.RandomID == nil {
		return "", fmt.Errorf("user handler random id generator is required")
	}
	return h.RandomID(prefix)
}

func (h UserHandlers) passwordHashValue(value string) string {
	if h.PasswordHash == nil {
		return value
	}
	return h.PasswordHash(value)
}

func ensureSystemUserMutable(user UserRecord) error {
	if user.IsSystem {
		return httpapi.HTTPError{Status: http.StatusConflict, Code: "SYSTEM_USER_IMMUTABLE", Message: "system administrator cannot be modified"}
	}
	return nil
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}
