package main

import (
	"net/http"

	serveriam "workstation-cfn/internal/server/iam"
	servershared "workstation-cfn/internal/server/shared"
)

func hasPermission(user apiUser, permission string) bool {
	return serveriam.HasPermission(user.Permissions, permission)
}

func requirePermission(w http.ResponseWriter, user apiUser, permission string) bool {
	if hasPermission(user, permission) {
		return true
	}
	writeError(w, httpError{status: http.StatusForbidden, code: "FORBIDDEN", message: "permission denied"})
	return false
}

func (a *app) withPermission(permission string, next func(http.ResponseWriter, *http.Request, apiUser)) http.HandlerFunc {
	return a.authHandlers().WithAuth(func(w http.ResponseWriter, r *http.Request, user apiUser) {
		if !hasPermission(user, permission) {
			if err := a.recordAccessDenied(r, user, permission); err != nil {
				writeError(w, err)
				return
			}
			writeError(w, httpError{status: http.StatusForbidden, code: "FORBIDDEN", message: "permission denied"})
			return
		}
		next(w, r, user)
	})
}

func (a *app) withComputeTasksAccess(next func(http.ResponseWriter, *http.Request, apiUser)) http.HandlerFunc {
	return a.withResolvedPermission(serveriam.ComputeTasksPermission, next)
}

func (a *app) withComputeTaskRouteAccess(next func(http.ResponseWriter, *http.Request, apiUser)) http.HandlerFunc {
	return a.withResolvedPermission(serveriam.ComputeTaskRoutePermission, next)
}

func (a *app) withNodesAccess(next func(http.ResponseWriter, *http.Request, apiUser)) http.HandlerFunc {
	return a.withResolvedPermission(serveriam.NodesPermission, next)
}

func (a *app) withServicesAccess(next func(http.ResponseWriter, *http.Request, apiUser)) http.HandlerFunc {
	return a.withResolvedPermission(serveriam.ServicesPermission, next)
}

func (a *app) withServiceRouteAccess(next func(http.ResponseWriter, *http.Request, apiUser)) http.HandlerFunc {
	return a.withResolvedPermission(serveriam.ServiceRoutePermission, next)
}

func (a *app) withUsersAccess(next func(http.ResponseWriter, *http.Request, apiUser)) http.HandlerFunc {
	return a.withResolvedPermission(serveriam.UsersPermission, next)
}

func (a *app) withRolesAccess(next func(http.ResponseWriter, *http.Request, apiUser)) http.HandlerFunc {
	return a.withResolvedPermission(serveriam.RolesPermission, next)
}

func (a *app) withResolvedPermission(resolve func(string, string) string, next func(http.ResponseWriter, *http.Request, apiUser)) http.HandlerFunc {
	return a.authHandlers().WithAuth(func(w http.ResponseWriter, r *http.Request, user apiUser) {
		permission := resolve(r.URL.Path, r.Method)
		if !hasPermission(user, permission) {
			if err := a.recordAccessDenied(r, user, permission); err != nil {
				writeError(w, err)
				return
			}
			writeError(w, httpError{status: http.StatusForbidden, code: "FORBIDDEN", message: "permission denied"})
			return
		}
		next(w, r, user)
	})
}

func (a *app) recordAccessDenied(r *http.Request, user apiUser, permission string) error {
	actor := servershared.AuditActorFromRequest(r, servershared.AuditRequestOptions{})
	actor.UserID = user.ID
	actor.Username = user.Username
	actor.DisplayName = user.DisplayName
	actor.RoleCode = user.RoleCode
	return a.auditRecorder().RecordAudit(r.Context(), actor, servershared.AuditEvent{
		Module:        "auth",
		Action:        "access_denied",
		ObjectType:    "permission",
		ObjectID:      permission,
		ObjectName:    permission,
		Result:        servershared.AuditResultDenied,
		FailureReason: "permission denied",
		Metadata: map[string]any{
			"method":     r.Method,
			"path":       r.URL.Path,
			"permission": permission,
		},
	})
}
