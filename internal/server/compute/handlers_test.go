package compute

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReservationHandlersHandleReservationsAggregatesActiveReservations(t *testing.T) {
	handlers := ReservationHandlers{
		ListReservations: func() ([]ReservationRecord, error) {
			return []ReservationRecord{
				{ID: "res_1", TaskID: "task_1", NodeID: "node_1", Status: "active", CPUMilli: 1000, MemoryBytes: 2048, GPUCount: 1, ReservedAt: 1000, CreatedAt: 1000, UpdatedAt: 1000},
				{ID: "res_2", TaskID: "task_2", NodeID: "node_2", Status: "active", CPUMilli: 2000, MemoryBytes: 4096, NPUCount: 1, ReservedAt: 2000, CreatedAt: 2000, UpdatedAt: 2000},
			}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/compute-scheduler/reservations", nil)
	rec := httptest.NewRecorder()
	handlers.HandleReservations(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal reservations response: %v", err)
	}
	data := payload["data"].(map[string]any)
	summary := data["summary"].(map[string]any)
	items := data["items"].([]any)
	if summary["active_count"] != float64(2) {
		t.Fatalf("unexpected active_count: %#v", summary)
	}
	if summary["reserved_cpu_milli"] != float64(3000) || summary["reserved_memory_bytes"] != float64(6144) {
		t.Fatalf("unexpected resource summary: %#v", summary)
	}
	if summary["reserved_gpu_count"] != float64(1) || summary["reserved_npu_count"] != float64(1) {
		t.Fatalf("unexpected accelerator summary: %#v", summary)
	}
	if len(items) != 2 {
		t.Fatalf("unexpected items: %#v", payload)
	}
}

func TestReservationHandlersHandleNodeReservationsUsesNodeScopedLookup(t *testing.T) {
	var gotNodeID string
	handlers := ReservationHandlers{
		ListNodeReservations: func(nodeID string) ([]ReservationRecord, error) {
			gotNodeID = nodeID
			return []ReservationRecord{
				{ID: "res_1", TaskID: "task_1", NodeID: nodeID, Status: "active", CPUMilli: 1000, MemoryBytes: 2048, GPUCount: 1, ReservedAt: 1000, CreatedAt: 1000, UpdatedAt: 1000},
			}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/node_1/compute-reservations", nil)
	rec := httptest.NewRecorder()
	handlers.HandleNodeReservations(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotNodeID != "node_1" {
		t.Fatalf("expected node scoped lookup, got %q", gotNodeID)
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal node reservations response: %v", err)
	}
	data := payload["data"].(map[string]any)
	summary := data["summary"].(map[string]any)
	if summary["active_count"] != float64(1) || summary["reserved_gpu_count"] != float64(1) {
		t.Fatalf("unexpected node reservation summary: %#v", data)
	}
}

func TestPoolHandlersHandlePoolsDecodesPoolRequestPayload(t *testing.T) {
	var got PoolRequest
	handlers := PoolHandlers{
		CreatePool: func(_ context.Context, actorID string, req PoolRequest) (map[string]any, error) {
			if actorID != "user_1" {
				t.Fatalf("unexpected actorID: %q", actorID)
			}
			got = req
			return map[string]any{"id": "cpool_1", "name": req.Name, "pool_type": req.PoolType}, nil
		},
	}

	body := strings.NewReader(`{"name":" GPU Pool ","description":" test ","pool_type":"gpu","status":"active","max_active_tasks":3,"labels":{"region":"lab"}}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/compute-pools", body)
	rec := httptest.NewRecorder()
	handlers.HandlePools(rec, req, true, true, "user_1")

	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if got.Name != " GPU Pool " || got.PoolType != "gpu" {
		t.Fatalf("unexpected pool request decode: %+v", got)
	}
	if got.MaxActiveTasks == nil || *got.MaxActiveTasks != 3 {
		t.Fatalf("expected max_active_tasks decode, got %+v", got)
	}
	if got.Labels["region"] != "lab" {
		t.Fatalf("expected labels decode, got %+v", got.Labels)
	}
}

func TestPoolHandlersHandlePoolRouteNodeActionUsesScopedNodeID(t *testing.T) {
	var gotPoolID string
	var gotNodeID string
	handlers := PoolHandlers{
		AddNode: func(_ context.Context, poolID, nodeID string) (map[string]any, error) {
			gotPoolID = poolID
			gotNodeID = nodeID
			return map[string]any{"id": poolID}, nil
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/compute-pools/cpool_1/nodes/node_1", nil)
	rec := httptest.NewRecorder()
	handlers.HandlePoolRoute(rec, req, true, true, true, true)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotPoolID != "cpool_1" || gotNodeID != "node_1" {
		t.Fatalf("unexpected pool/node ids: pool=%q node=%q", gotPoolID, gotNodeID)
	}
}

func TestQuotaHandlersHandleQuotasDecodesQuotaRequestPayload(t *testing.T) {
	var got QuotaRequest
	handlers := QuotaHandlers{
		CreateQuota: func(_ context.Context, actorID string, req QuotaRequest) (map[string]any, error) {
			if actorID != "user_1" {
				t.Fatalf("unexpected actorID: %q", actorID)
			}
			got = req
			return map[string]any{"id": "quota_1", "name": req.Name, "subject_id": req.SubjectID}, nil
		},
	}

	body := strings.NewReader(`{"name":" User Quota ","description":" test ","subject_type":"user","subject_id":"usr_1","scope_type":"queue","queue_id":"queue_1","max_active_tasks":2,"max_queued_tasks":5,"max_gpu_count":1,"status":"active"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/compute-quotas", body)
	rec := httptest.NewRecorder()
	handlers.HandleQuotas(rec, req, true, true, "user_1")

	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if got.Name != " User Quota " || got.SubjectID != "usr_1" || got.QueueID != "queue_1" {
		t.Fatalf("unexpected quota request decode: %+v", got)
	}
	if got.MaxActiveTasks == nil || *got.MaxActiveTasks != 2 {
		t.Fatalf("expected max_active_tasks decode, got %+v", got)
	}
	if got.MaxGPUCount == nil || *got.MaxGPUCount != 1 {
		t.Fatalf("expected max_gpu_count decode, got %+v", got)
	}
}

func TestQuotaHandlersHandleQuotaRouteUsesScopedQuotaID(t *testing.T) {
	var gotQuotaID string
	handlers := QuotaHandlers{
		GetQuota: func(_ context.Context, quotaID string) (map[string]any, error) {
			gotQuotaID = quotaID
			return map[string]any{"id": quotaID}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/compute-quotas/quota_1", nil)
	rec := httptest.NewRecorder()
	handlers.HandleQuotaRoute(rec, req, true, true, true)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotQuotaID != "quota_1" {
		t.Fatalf("unexpected quota id: %q", gotQuotaID)
	}
}
