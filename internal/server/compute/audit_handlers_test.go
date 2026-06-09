package compute

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"workstation-cfn/internal/server/shared"
)

func TestComputeTaskHandlersRecordTaskAudit(t *testing.T) {
	recorder := &computeAuditCapture{}
	handlers := TaskHandlers{
		AuditRecorder: recorder,
		CreateTask: func(context.Context, string, TaskRequest) (map[string]any, error) {
			return map[string]any{"id": "ctask_1", "name": "batch-1", "template_id": "tpl_llm_batch"}, nil
		},
		CancelTask: func(context.Context, string) (map[string]any, error) {
			return map[string]any{"id": "ctask_1", "name": "batch-1", "status": "cancelled"}, nil
		},
		RetryTask: func(context.Context, string, TaskRetryRequest) (map[string]any, error) {
			return map[string]any{"id": "ctask_2", "name": "batch-1 retry", "source_task_id": "ctask_1"}, nil
		},
		DeleteTask: func(context.Context, string) error {
			return nil
		},
	}
	actor := computeAuditActor()

	createReq := computeAuditRequest(http.MethodPost, "/api/v1/compute-tasks", `{"name":"batch-1","template_id":"tpl_llm_batch","queue_id":"queue_1"}`, actor)
	createRes := httptest.NewRecorder()
	handlers.HandleTasks(createRes, createReq, actor.UserID)
	if createRes.Code != http.StatusCreated {
		t.Fatalf("create task status=%d body=%s", createRes.Code, createRes.Body.String())
	}

	cancelReq := computeAuditRequest(http.MethodPost, "/api/v1/compute-tasks/ctask_1/cancel", `{}`, actor)
	cancelRes := httptest.NewRecorder()
	handlers.HandleTaskRoute(cancelRes, cancelReq, true)
	if cancelRes.Code != http.StatusOK {
		t.Fatalf("cancel task status=%d body=%s", cancelRes.Code, cancelRes.Body.String())
	}

	retryReq := computeAuditRequest(http.MethodPost, "/api/v1/compute-tasks/ctask_1/retry", `{"parameters":{"a":1}}`, actor)
	retryRes := httptest.NewRecorder()
	handlers.HandleTaskRoute(retryRes, retryReq, true)
	if retryRes.Code != http.StatusOK {
		t.Fatalf("retry task status=%d body=%s", retryRes.Code, retryRes.Body.String())
	}

	deleteReq := computeAuditRequest(http.MethodDelete, "/api/v1/compute-tasks/ctask_1", ``, actor)
	deleteRes := httptest.NewRecorder()
	handlers.HandleTaskRoute(deleteRes, deleteReq, true)
	if deleteRes.Code != http.StatusOK {
		t.Fatalf("delete task status=%d body=%s", deleteRes.Code, deleteRes.Body.String())
	}

	assertComputeAuditActions(t, recorder.events, "compute_tasks", []string{"create", "cancel", "retry", "delete"})
}

func TestComputeResourceHandlersRecordPoolQueueQuotaAudit(t *testing.T) {
	recorder := &computeAuditCapture{}
	actor := computeAuditActor()
	pools := PoolHandlers{
		AuditRecorder: recorder,
		CreatePool: func(context.Context, string, PoolRequest) (map[string]any, error) {
			return map[string]any{"id": "cpool_1", "name": "GPU Pool"}, nil
		},
		UpdatePool: func(context.Context, string, PoolRequest) (map[string]any, error) {
			return map[string]any{"id": "cpool_1", "name": "GPU Pool Updated"}, nil
		},
		ReplacePoolNodes: func(context.Context, string, []string) (map[string]any, error) {
			return map[string]any{"id": "cpool_1", "name": "GPU Pool Updated"}, nil
		},
		DeletePool: func(context.Context, string) error {
			return nil
		},
	}

	poolCreate := httptest.NewRecorder()
	pools.HandlePools(poolCreate, computeAuditRequest(http.MethodPost, "/api/v1/compute-pools", `{"name":"GPU Pool","pool_type":"gpu"}`, actor), true, true, actor.UserID)
	if poolCreate.Code != http.StatusCreated {
		t.Fatalf("pool create status=%d body=%s", poolCreate.Code, poolCreate.Body.String())
	}
	poolUpdate := httptest.NewRecorder()
	pools.HandlePoolRoute(poolUpdate, computeAuditRequest(http.MethodPatch, "/api/v1/compute-pools/cpool_1", `{"name":"GPU Pool Updated","pool_type":"gpu"}`, actor), true, true, true, true)
	if poolUpdate.Code != http.StatusOK {
		t.Fatalf("pool update status=%d body=%s", poolUpdate.Code, poolUpdate.Body.String())
	}
	poolNodes := httptest.NewRecorder()
	pools.HandlePoolRoute(poolNodes, computeAuditRequest(http.MethodPut, "/api/v1/compute-pools/cpool_1/nodes", `{"node_ids":["node_1"]}`, actor), true, true, true, true)
	if poolNodes.Code != http.StatusOK {
		t.Fatalf("pool nodes status=%d body=%s", poolNodes.Code, poolNodes.Body.String())
	}
	poolDelete := httptest.NewRecorder()
	pools.HandlePoolRoute(poolDelete, computeAuditRequest(http.MethodDelete, "/api/v1/compute-pools/cpool_1", ``, actor), true, true, true, true)
	if poolDelete.Code != http.StatusOK {
		t.Fatalf("pool delete status=%d body=%s", poolDelete.Code, poolDelete.Body.String())
	}

	queues := QueueHandlers{
		AuditRecorder: recorder,
		CreateQueue: func(context.Context, QueueRequest) (map[string]any, error) {
			return map[string]any{"id": "queue_1", "name": "Default"}, nil
		},
		UpdateQueue: func(context.Context, string, QueueRequest) (map[string]any, error) {
			return map[string]any{"id": "queue_1", "name": "Default Updated"}, nil
		},
		SetQueueStatus: func(context.Context, string, string) (map[string]any, error) {
			return map[string]any{"id": "queue_1", "name": "Default Updated"}, nil
		},
		DeleteQueue: func(context.Context, string) error {
			return nil
		},
	}
	queues.HandleQueues(httptest.NewRecorder(), computeAuditRequest(http.MethodPost, "/api/v1/compute-queues", `{"name":"Default"}`, actor), true, true)
	queues.HandleQueueRoute(httptest.NewRecorder(), computeAuditRequest(http.MethodPatch, "/api/v1/compute-queues/queue_1", `{"name":"Default Updated"}`, actor), true, true, true, true)
	queues.HandleQueueRoute(httptest.NewRecorder(), computeAuditRequest(http.MethodPost, "/api/v1/compute-queues/queue_1/pause", `{}`, actor), true, true, true, true)
	queues.HandleQueueRoute(httptest.NewRecorder(), computeAuditRequest(http.MethodDelete, "/api/v1/compute-queues/queue_1", ``, actor), true, true, true, true)

	quotas := QuotaHandlers{
		AuditRecorder: recorder,
		CreateQuota: func(context.Context, string, QuotaRequest) (map[string]any, error) {
			return map[string]any{"id": "quota_1", "name": "User Quota"}, nil
		},
		UpdateQuota: func(context.Context, string, QuotaRequest) (map[string]any, error) {
			return map[string]any{"id": "quota_1", "name": "User Quota Updated"}, nil
		},
		DeleteQuota: func(context.Context, string) error {
			return nil
		},
	}
	quotas.HandleQuotas(httptest.NewRecorder(), computeAuditRequest(http.MethodPost, "/api/v1/compute-quotas", `{"name":"User Quota","subject_type":"user","subject_id":"usr_1"}`, actor), true, true, actor.UserID)
	quotas.HandleQuotaRoute(httptest.NewRecorder(), computeAuditRequest(http.MethodPatch, "/api/v1/compute-quotas/quota_1", `{"name":"User Quota Updated"}`, actor), true, true, true)
	quotas.HandleQuotaRoute(httptest.NewRecorder(), computeAuditRequest(http.MethodDelete, "/api/v1/compute-quotas/quota_1", ``, actor), true, true, true)

	assertComputeAuditActions(t, recorder.events[:4], "compute_pools", []string{"create", "update", "update_nodes", "delete"})
	assertComputeAuditActions(t, recorder.events[4:8], "compute_queues", []string{"create", "update", "pause", "delete"})
	assertComputeAuditActions(t, recorder.events[8:11], "compute_quotas", []string{"create", "update", "delete"})
}

func TestSchedulerPolicyHandlersRecordUpdateAudit(t *testing.T) {
	recorder := &computeAuditCapture{}
	actor := computeAuditActor()
	policy := DefaultSchedulerPolicy()
	handlers := SchedulerPolicyHandlers{
		AuditRecorder: recorder,
		LoadPolicy: func(context.Context) (SchedulerPolicy, error) {
			return policy, nil
		},
		SavePolicy: func(_ context.Context, next SchedulerPolicy, actorID string) error {
			policy = next
			return nil
		},
	}
	body := `{"max_active_tasks":10,"max_active_tasks_per_node":2,"queued_timeout_seconds":60,"scheduling_timeout_seconds":30,"running_timeout_seconds":3600,"orphan_reservation_grace_seconds":120,"manual_node_selection_enabled":true,"manual_node_unavailable_policy":"reject"}`
	res := httptest.NewRecorder()
	handlers.HandlePolicy(res, computeAuditRequest(http.MethodPut, "/api/v1/compute-scheduler/policy", body, actor), true, true, actor.UserID)
	if res.Code != http.StatusOK {
		t.Fatalf("policy update status=%d body=%s", res.Code, res.Body.String())
	}
	assertComputeAuditActions(t, recorder.events, "scheduler_policy", []string{"update"})
}

func computeAuditRequest(method, path, body string, actor shared.AuditActor) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req.WithContext(shared.ContextWithAuditActor(req.Context(), actor))
}

func computeAuditActor() shared.AuditActor {
	return shared.AuditActor{UserID: "usr_admin", Username: "admin", ClientType: shared.AuditClientWebConsole, ClientName: shared.AuditClientName(shared.AuditClientWebConsole)}
}

func assertComputeAuditActions(t *testing.T, events []shared.AuditEvent, module string, actions []string) {
	t.Helper()
	if len(events) != len(actions) {
		t.Fatalf("expected %d %s audit events, got %+v", len(actions), module, events)
	}
	for i, action := range actions {
		if events[i].Module != module || events[i].Action != action || events[i].Result != shared.AuditResultSuccess {
			t.Fatalf("unexpected %s audit event %d: %+v", module, i, events[i])
		}
	}
}

type computeAuditCapture struct {
	actors []shared.AuditActor
	events []shared.AuditEvent
}

func (c *computeAuditCapture) RecordAudit(ctx context.Context, actor shared.AuditActor, event shared.AuditEvent) error {
	c.actors = append(c.actors, actor)
	c.events = append(c.events, event)
	return nil
}
