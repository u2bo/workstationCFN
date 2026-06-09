package compute

import (
	"net/http"

	"workstation-cfn/internal/server/shared"
)

func computeAuditActorFromRequest(r *http.Request) shared.AuditActor {
	return shared.AuditActorFromContextOrRequest(r.Context(), r, shared.AuditRequestOptions{})
}

func normalizeComputeAuditEvent(event shared.AuditEvent) shared.AuditEvent {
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

func recordComputeAudit(r *http.Request, recorder shared.AuditRecorder, event shared.AuditEvent) error {
	if recorder == nil {
		return nil
	}
	return recorder.RecordAudit(r.Context(), computeAuditActorFromRequest(r), normalizeComputeAuditEvent(event))
}

func auditMapID(value map[string]any, fallback string) string {
	for _, key := range []string{"id", "task_id", "service_id"} {
		if id := shared.StringValue(value[key]); id != "" {
			return id
		}
	}
	return fallback
}

func auditMapName(value map[string]any) string {
	return shared.StringValue(value["name"])
}

func auditFirstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
