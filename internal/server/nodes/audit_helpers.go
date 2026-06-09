package nodes

import (
	"net/http"

	"workstation-cfn/internal/server/shared"
)

func nodeAuditActor(r *http.Request) shared.AuditActor {
	return shared.AuditActorFromContextOrRequest(r.Context(), r, shared.AuditRequestOptions{})
}

func (h Handlers) recordAudit(r *http.Request, event shared.AuditEvent) error {
	if h.AuditRecorder == nil {
		return nil
	}
	return h.AuditRecorder.RecordAudit(r.Context(), nodeAuditActor(r), normalizeNodeAuditEvent(event))
}

func normalizeNodeAuditEvent(event shared.AuditEvent) shared.AuditEvent {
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

func auditObjectName(value any) string {
	if item, ok := value.(map[string]any); ok {
		if name := shared.StringValue(item["name"]); name != "" {
			return name
		}
		if hostname := shared.StringValue(item["hostname"]); hostname != "" {
			return hostname
		}
	}
	return ""
}
