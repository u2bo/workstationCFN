package platform

import (
	"net/http"

	"workstation-cfn/internal/server/shared"
)

func platformAuditActor(r *http.Request) shared.AuditActor {
	return shared.AuditActorFromContextOrRequest(r.Context(), r, shared.AuditRequestOptions{})
}

func (h Handlers) recordAudit(r *http.Request, event shared.AuditEvent) error {
	if h.AuditRecorder == nil {
		return nil
	}
	return h.AuditRecorder.RecordAudit(r.Context(), platformAuditActor(r), normalizePlatformAuditEvent(event))
}

func (h InstallHandlers) recordAudit(r *http.Request, actor shared.AuditActor, event shared.AuditEvent) error {
	if h.AuditRecorder == nil {
		return nil
	}
	return h.AuditRecorder.RecordAudit(r.Context(), actor, normalizePlatformAuditEvent(event))
}

func normalizePlatformAuditEvent(event shared.AuditEvent) shared.AuditEvent {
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
