package nodes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"workstation-cfn/internal/server/shared"
)

func TestNodeHandlersRecordJoinAndManagementAudit(t *testing.T) {
	recorder := &nodesAuditCapture{}
	handlers := Handlers{
		AuditRecorder: recorder,
		IssueJoinToken: func(context.Context, JoinTokenIssueRequest) (JoinTokenIssueResult, error) {
			return JoinTokenIssueResult{
				Token:       "join_secret",
				ExpiresAt:   "2026-01-01T00:00:00Z",
				OSType:      "linux",
				NodeType:    "gpu",
				K3sManaged:  true,
				JoinCommand: "curl install",
			}, nil
		},
		UpdateNodeLabels: func(_ context.Context, nodeID string, labels map[string]any) (any, error) {
			return map[string]any{"id": nodeID, "name": "worker-1", "labels": labels}, nil
		},
		SetNodeSchedulingState: func(nodeID string, isolate bool, reason, actorID string) (any, error) {
			state := "active"
			if isolate {
				state = "isolated"
			}
			return map[string]any{"id": nodeID, "name": "worker-1", "scheduling_state": state}, nil
		},
		DeleteNode: func(nodeID string) error {
			return nil
		},
	}

	actor := shared.AuditActor{UserID: "usr_admin", Username: "admin", ClientType: shared.AuditClientWebConsole, ClientName: shared.AuditClientName(shared.AuditClientWebConsole)}
	joinReq := auditRequest(http.MethodPost, "/api/v1/nodes/join-token", `{"name":"gpu join","os_type":"linux","node_type":"gpu"}`, actor)
	joinRes := httptest.NewRecorder()
	handlers.HandleJoinToken(joinRes, joinReq, actor.UserID)
	if joinRes.Code != http.StatusCreated {
		t.Fatalf("join status=%d body=%s", joinRes.Code, joinRes.Body.String())
	}

	labelReq := auditRequest(http.MethodPatch, "/api/v1/nodes/node_1/labels", `{"labels":{"site":"lab-a"}}`, actor)
	labelRes := httptest.NewRecorder()
	handlers.HandleNodeRoute(labelRes, labelReq, actor.UserID)
	if labelRes.Code != http.StatusOK {
		t.Fatalf("labels status=%d body=%s", labelRes.Code, labelRes.Body.String())
	}

	isolateReq := auditRequest(http.MethodPost, "/api/v1/nodes/node_1/isolate", `{"reason":"maintenance"}`, actor)
	isolateRes := httptest.NewRecorder()
	handlers.HandleNodeRoute(isolateRes, isolateReq, actor.UserID)
	if isolateRes.Code != http.StatusOK {
		t.Fatalf("isolate status=%d body=%s", isolateRes.Code, isolateRes.Body.String())
	}

	deleteReq := auditRequest(http.MethodDelete, "/api/v1/nodes/node_1", ``, actor)
	deleteRes := httptest.NewRecorder()
	handlers.HandleNodeRoute(deleteRes, deleteReq, actor.UserID)
	if deleteRes.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", deleteRes.Code, deleteRes.Body.String())
	}

	if len(recorder.events) != 4 {
		t.Fatalf("expected four audit events, got %+v", recorder.events)
	}
	wantActions := []string{"create_join_token", "update", "isolate", "delete"}
	for i, action := range wantActions {
		if recorder.events[i].Module != "nodes" || recorder.events[i].Action != action || recorder.events[i].Result != shared.AuditResultSuccess {
			t.Fatalf("unexpected audit event %d: %+v", i, recorder.events[i])
		}
	}
	if recorder.events[0].Metadata["token"] != nil || recorder.events[0].Metadata["join_token"] != nil {
		t.Fatalf("join token audit should not include raw token: %+v", recorder.events[0])
	}
}

func auditRequest(method, path, body string, actor shared.AuditActor) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req.WithContext(shared.ContextWithAuditActor(req.Context(), actor))
}

type nodesAuditCapture struct {
	actors []shared.AuditActor
	events []shared.AuditEvent
}

func (c *nodesAuditCapture) RecordAudit(ctx context.Context, actor shared.AuditActor, event shared.AuditEvent) error {
	c.actors = append(c.actors, actor)
	c.events = append(c.events, event)
	return nil
}
