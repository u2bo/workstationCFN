package services

import (
	"net/http"

	"workstation-cfn/internal/server/shared"
)

func serviceAuditActor(r *http.Request) shared.AuditActor {
	return shared.AuditActorFromContextOrRequest(r.Context(), r, shared.AuditRequestOptions{})
}

func (h Handlers) recordAudit(r *http.Request, event shared.AuditEvent) error {
	if h.AuditRecorder == nil {
		return nil
	}
	return h.AuditRecorder.RecordAudit(r.Context(), serviceAuditActor(r), normalizeServiceAuditEvent(event))
}

func normalizeServiceAuditEvent(event shared.AuditEvent) shared.AuditEvent {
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

func serviceResultID(value any) string {
	if item, ok := value.(map[string]any); ok {
		for _, key := range []string{"service_id", "id"} {
			if id := shared.StringValue(item[key]); id != "" {
				return id
			}
		}
	}
	return ""
}

func serviceResultName(value any) string {
	if item, ok := value.(map[string]any); ok {
		if name := shared.StringValue(item["name"]); name != "" {
			return name
		}
	}
	return ""
}

func deployRequestServiceName(req DeployRequestInput) string {
	if req.Parameters != nil {
		if name := shared.StringValue(req.Parameters["name"]); name != "" {
			return name
		}
	}
	return req.TemplateID
}
