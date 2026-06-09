package platform

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"workstation-cfn/internal/server/shared"
)

func TestInstallHandlersRecordCompleteInstallAudit(t *testing.T) {
	recorder := &platformAuditCapture{}
	handlers := installHandlersForTest(t, passedInstallPreflight())
	handlers.AuditRecorder = recorder
	req := httptest.NewRequest(http.MethodPost, "/api/v1/install/complete", bytes.NewBufferString(`{
		"config": {"public_base_url": "http://10.1.1.10:63382"},
		"admin": {"username":"admin","password": "StrongPass123!", "display_name": "Platform Admin"}
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Workstation-Client", "install_wizard")
	recorderHTTP := httptest.NewRecorder()

	handlers.HandleComplete(recorderHTTP, req)

	if recorderHTTP.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", recorderHTTP.Code, recorderHTTP.Body.String())
	}
	if len(recorder.events) != 1 {
		t.Fatalf("expected one audit event, got %+v", recorder.events)
	}
	event := recorder.events[0]
	if event.Module != "platform_config" || event.Action != "complete_install" || event.Result != shared.AuditResultSuccess {
		t.Fatalf("unexpected install audit event: %+v", event)
	}
	if event.Metadata["password"] != nil || event.ChangeSummary["password"] != nil {
		t.Fatalf("install audit should not contain password: %+v", event)
	}
}

type platformAuditCapture struct {
	actors []shared.AuditActor
	events []shared.AuditEvent
}

func (c *platformAuditCapture) RecordAudit(ctx context.Context, actor shared.AuditActor, event shared.AuditEvent) error {
	c.actors = append(c.actors, actor)
	c.events = append(c.events, event)
	return nil
}
