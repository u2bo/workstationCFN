package nodes

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleNodeRouteReturnsDetail(t *testing.T) {
	handler := Handlers{
		NodeDetail: func(nodeID string) (any, error) {
			if nodeID != "node_1" {
				t.Fatalf("unexpected node id: %q", nodeID)
			}
			return map[string]any{"id": nodeID, "hostname": "worker-1"}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/node_1", nil)
	rec := httptest.NewRecorder()
	handler.HandleNodeRoute(rec, req, "usr_1")

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestHandleNodeRouteUpdatesLabels(t *testing.T) {
	handler := Handlers{
		UpdateNodeLabels: func(_ context.Context, nodeID string, labels map[string]any) (any, error) {
			if nodeID != "node_1" || labels["site"] != "lab-a" {
				t.Fatalf("unexpected label update: node=%q labels=%+v", nodeID, labels)
			}
			return map[string]any{"id": nodeID, "labels": labels}, nil
		},
	}

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/nodes/node_1/labels", strings.NewReader(`{"labels":{"site":"lab-a"}}`))
	rec := httptest.NewRecorder()
	handler.HandleNodeRoute(rec, req, "usr_1")

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}

	var envelope struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v body=%s", err, rec.Body.String())
	}
	labels := envelope.Data["labels"].(map[string]any)
	if labels["site"] != "lab-a" {
		t.Fatalf("unexpected labels: %+v", envelope.Data)
	}
}

func TestHandleNodeRouteIsolatesAndRestoresNode(t *testing.T) {
	var calls []struct {
		NodeID  string
		Isolate bool
		Reason  string
		ActorID string
	}
	handler := Handlers{
		SetNodeSchedulingState: func(nodeID string, isolate bool, reason, actorID string) (any, error) {
			calls = append(calls, struct {
				NodeID  string
				Isolate bool
				Reason  string
				ActorID string
			}{NodeID: nodeID, Isolate: isolate, Reason: reason, ActorID: actorID})
			return map[string]any{"id": nodeID, "scheduling_state": map[bool]string{true: "isolated", false: "active"}[isolate]}, nil
		},
	}

	isolateReq := httptest.NewRequest(http.MethodPost, "/api/v1/nodes/node_1/isolate", strings.NewReader(`{"reason":"maintenance"}`))
	isolateRec := httptest.NewRecorder()
	handler.HandleNodeRoute(isolateRec, isolateReq, "usr_admin")
	if isolateRec.Code != http.StatusOK {
		t.Fatalf("isolate status=%d body=%s", isolateRec.Code, isolateRec.Body.String())
	}

	restoreReq := httptest.NewRequest(http.MethodPost, "/api/v1/nodes/node_1/restore", strings.NewReader(`{}`))
	restoreRec := httptest.NewRecorder()
	handler.HandleNodeRoute(restoreRec, restoreReq, "usr_admin")
	if restoreRec.Code != http.StatusOK {
		t.Fatalf("restore status=%d body=%s", restoreRec.Code, restoreRec.Body.String())
	}

	if len(calls) != 2 {
		t.Fatalf("expected 2 scheduling calls, got %+v", calls)
	}
	if !calls[0].Isolate || calls[0].Reason != "maintenance" || calls[0].ActorID != "usr_admin" {
		t.Fatalf("unexpected isolate call: %+v", calls[0])
	}
	if calls[1].Isolate || calls[1].Reason != "" || calls[1].ActorID != "usr_admin" {
		t.Fatalf("unexpected restore call: %+v", calls[1])
	}
}

func TestHandleNodeRouteDeletesNode(t *testing.T) {
	handler := Handlers{
		DeleteNode: func(nodeID string) error {
			if nodeID != "node_1" {
				t.Fatalf("unexpected delete node id: %q", nodeID)
			}
			return nil
		},
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/nodes/node_1", nil)
	rec := httptest.NewRecorder()
	handler.HandleNodeRoute(rec, req, "usr_1")

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestHandleNodeRouteMapsMissingNodeTo404(t *testing.T) {
	handler := Handlers{
		NodeDetail: func(string) (any, error) {
			return nil, sql.ErrNoRows
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/missing", nil)
	rec := httptest.NewRecorder()
	handler.HandleNodeRoute(rec, req, "usr_1")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
