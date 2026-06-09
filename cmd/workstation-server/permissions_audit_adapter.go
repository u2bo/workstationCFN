package main

import (
	"net/http"

	servershared "workstation-cfn/internal/server/shared"
)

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
