package iam

import (
	"net/http"

	"workstation-cfn/internal/server/shared"
)

const (
	auditModuleAuth  = "auth"
	auditModuleUsers = "users"
	auditModuleRoles = "roles"
)

func auditActorFromRequestUser(r *http.Request, user AuthUser) shared.AuditActor {
	actor := shared.AuditActorFromRequest(r, shared.AuditRequestOptions{})
	actor.UserID = user.ID
	actor.Username = user.Username
	actor.DisplayName = user.DisplayName
	actor.RoleCode = user.RoleCode
	return actor
}

func auditActorFromRequestUsername(r *http.Request, username string) shared.AuditActor {
	actor := shared.AuditActorFromRequest(r, shared.AuditRequestOptions{})
	actor.Username = username
	return actor
}

func normalizeAuditEvent(event shared.AuditEvent) shared.AuditEvent {
	if event.Result == "" {
		event.Result = shared.AuditResultSuccess
	}
	if event.ChangeSummary == nil {
		event.ChangeSummary = map[string]any{}
	}
	if event.Metadata == nil {
		event.Metadata = map[string]any{}
	}
	return event
}

func (h Handlers) recordAudit(r *http.Request, actor shared.AuditActor, event shared.AuditEvent) error {
	if h.AuditRecorder == nil {
		return nil
	}
	return h.AuditRecorder.RecordAudit(r.Context(), actor, normalizeAuditEvent(event))
}

func (h UserHandlers) recordAudit(r *http.Request, actor AuthUser, event shared.AuditEvent) error {
	if h.AuditRecorder == nil {
		return nil
	}
	return h.AuditRecorder.RecordAudit(r.Context(), auditActorFromRequestUser(r, actor), normalizeAuditEvent(event))
}

func (h RoleHandlers) recordAudit(r *http.Request, actor AuthUser, event shared.AuditEvent) error {
	if h.AuditRecorder == nil {
		return nil
	}
	return h.AuditRecorder.RecordAudit(r.Context(), auditActorFromRequestUser(r, actor), normalizeAuditEvent(event))
}
