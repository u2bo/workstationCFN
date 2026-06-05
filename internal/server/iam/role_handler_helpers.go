package iam

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"workstation-cfn/internal/server/httpapi"
)

func (h RoleHandlers) managedRolePayloadByID(ctx context.Context, roleID string) (ManagedRolePayload, error) {
	record, err := ManagedRoleByID(ctx, h.DB, roleID)
	if err != nil {
		return ManagedRolePayload{}, err
	}
	role := record.Role
	return ManagedRolePayload{
		ID:                role.ID,
		Code:              role.Code,
		Name:              role.Name,
		Description:       role.Description,
		IsBuiltin:         role.IsBuiltin,
		Status:            role.Status,
		PermissionVersion: role.PermissionVersion,
		Permissions:       record.Permissions,
	}, nil
}

func (h RoleHandlers) replaceRolePermissions(ctx context.Context, roleID string, permissions []string) error {
	return ReplaceRolePermissions(ctx, h.DB, roleID, permissions, h.now(ctx))
}

func (h RoleHandlers) now(ctx context.Context) int64 {
	if h.NowMillis != nil {
		return h.NowMillis(ctx)
	}
	return time.Now().UnixMilli()
}

func (h RoleHandlers) randomID(prefix string) (string, error) {
	if h.RandomID == nil {
		return "", fmt.Errorf("role handler random id generator is required")
	}
	return h.RandomID(prefix)
}

func validatePermissionCodes(codes []string) error {
	unknown := UnknownPermissionCodes(codes, PermissionCatalog())
	if len(unknown) > 0 {
		return httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "unknown permission code: " + unknown[0]}
	}
	return nil
}
