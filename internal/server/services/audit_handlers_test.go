package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"workstation-cfn/internal/server/shared"
)

func TestServiceHandlersRecordDeployAndLifecycleAudit(t *testing.T) {
	recorder := &servicesAuditCapture{}
	handlers := Handlers{
		AuditRecorder: recorder,
		CreateService: func(context.Context, DeployRequestInput, string) (any, error) {
			return map[string]any{"service_id": "svc_1", "name": "ollama-01", "status": "deploying"}, nil
		},
		ServiceAction: func(serviceID, action, actorID string) (any, error) {
			return map[string]any{"service_id": serviceID, "name": "ollama-01", "action": action}, nil
		},
	}
	actor := shared.AuditActor{UserID: "usr_admin", Username: "admin", ClientType: shared.AuditClientWebConsole, ClientName: shared.AuditClientName(shared.AuditClientWebConsole)}

	deployReq := serviceAuditRequest(http.MethodPost, "/api/v1/services", `{"template_id":"tpl_ollama","node_id":"node_1","parameters":{"name":"ollama-01"}}`, actor)
	deployRes := httptest.NewRecorder()
	handlers.HandleServices(deployRes, deployReq, actor.UserID)
	if deployRes.Code != http.StatusCreated {
		t.Fatalf("deploy status=%d body=%s", deployRes.Code, deployRes.Body.String())
	}

	restartReq := serviceAuditRequest(http.MethodPost, "/api/v1/services/svc_1/restart", ``, actor)
	restartRes := httptest.NewRecorder()
	handlers.HandleServiceRoute(restartRes, restartReq, actor.UserID)
	if restartRes.Code != http.StatusOK {
		t.Fatalf("restart status=%d body=%s", restartRes.Code, restartRes.Body.String())
	}

	deleteReq := serviceAuditRequest(http.MethodDelete, "/api/v1/services/svc_1", ``, actor)
	deleteRes := httptest.NewRecorder()
	handlers.HandleServiceRoute(deleteRes, deleteReq, actor.UserID)
	if deleteRes.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", deleteRes.Code, deleteRes.Body.String())
	}

	if len(recorder.events) != 3 {
		t.Fatalf("expected three service audit events, got %+v", recorder.events)
	}
	want := []string{"deploy", "restart", "delete"}
	for i, action := range want {
		if recorder.events[i].Module != "services" || recorder.events[i].Action != action || recorder.events[i].Result != shared.AuditResultSuccess {
			t.Fatalf("unexpected service audit event %d: %+v", i, recorder.events[i])
		}
	}
}

func serviceAuditRequest(method, path, body string, actor shared.AuditActor) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req.WithContext(shared.ContextWithAuditActor(req.Context(), actor))
}

type servicesAuditCapture struct {
	actors []shared.AuditActor
	events []shared.AuditEvent
}

func (c *servicesAuditCapture) RecordAudit(ctx context.Context, actor shared.AuditActor, event shared.AuditEvent) error {
	c.actors = append(c.actors, actor)
	c.events = append(c.events, event)
	return nil
}
