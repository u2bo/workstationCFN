package main

import (
	"net/http"
	"path/filepath"
	"testing"
)

func newComputeQuotaTestApp(t *testing.T) (*app, http.Handler, string) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	return app, handler, adminToken
}

func TestComputeQuotaPolicyCRUD(t *testing.T) {
	app, handler, adminToken := newComputeQuotaTestApp(t)
	userID := createManagedUserForTest(t, app, "quota-user-1", "Quota123!", "operator")

	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-quotas", adminToken, map[string]any{
		"name":             "测试用户全局额度",
		"description":      "限制用户算力任务并发",
		"subject_type":     "user",
		"subject_id":       userID,
		"scope_type":       "global",
		"max_active_tasks": 1,
		"max_queued_tasks": 5,
		"max_gpu_count":    1,
		"status":           "active",
	}, http.StatusCreated, &created)

	if created["subject_id"] != userID || created["scope_type"] != "global" || created["status"] != "active" {
		t.Fatalf("unexpected quota policy: %+v", created)
	}
	if created["usage"] == nil || created["remaining"] == nil || created["limits"] == nil {
		t.Fatalf("expected quota usage, remaining and limits in response: %+v", created)
	}

	var list map[string]any
	getJSON(t, handler, "/api/v1/compute-quotas", adminToken, &list)
	if len(list["items"].([]any)) != 1 {
		t.Fatalf("expected quota policy in list: %+v", list)
	}

	id := created["id"].(string)
	var updated map[string]any
	patchJSON(t, handler, "/api/v1/compute-quotas/"+id, adminToken, map[string]any{
		"name":             "测试用户全局额度二",
		"subject_type":     "user",
		"subject_id":       userID,
		"scope_type":       "global",
		"max_active_tasks": 2,
		"max_queued_tasks": 6,
		"max_gpu_count":    1,
		"status":           "active",
	}, http.StatusOK, &updated)
	if updated["name"] != "测试用户全局额度二" {
		t.Fatalf("expected updated quota name, got %+v", updated)
	}

	var detail map[string]any
	getJSON(t, handler, "/api/v1/compute-quotas/"+id, adminToken, &detail)
	if detail["id"] != id || detail["subject_name"] == "" {
		t.Fatalf("expected quota detail with subject name, got %+v", detail)
	}

	deleteJSON(t, handler, "/api/v1/compute-quotas/"+id, adminToken, http.StatusOK, nil)
	getJSON(t, handler, "/api/v1/compute-quotas", adminToken, &list)
	if len(list["items"].([]any)) != 0 {
		t.Fatalf("expected soft deleted quota hidden from list: %+v", list)
	}
}

func TestComputeQuotaPolicyValidation(t *testing.T) {
	app, handler, adminToken := newComputeQuotaTestApp(t)
	userID := createManagedUserForTest(t, app, "quota-user-2", "Quota123!", "operator")

	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-quotas", adminToken, map[string]any{
		"name":             "用户全局额度",
		"subject_type":     "user",
		"subject_id":       userID,
		"scope_type":       "global",
		"max_active_tasks": 1,
		"status":           "active",
	}, http.StatusCreated, &created)

	cases := []struct {
		name       string
		payload    map[string]any
		wantStatus int
		wantCode   string
	}{
		{
			name: "duplicate active global policy",
			payload: map[string]any{
				"name":             "重复全局额度",
				"subject_type":     "user",
				"subject_id":       userID,
				"scope_type":       "global",
				"max_active_tasks": 1,
				"status":           "active",
			},
			wantStatus: http.StatusConflict,
			wantCode:   "QUOTA_POLICY_CONFLICT",
		},
		{
			name: "queue scope requires queue id",
			payload: map[string]any{
				"name":             "队列额度",
				"subject_type":     "user",
				"subject_id":       userID,
				"scope_type":       "queue",
				"max_active_tasks": 1,
				"status":           "active",
			},
			wantStatus: http.StatusBadRequest,
			wantCode:   "QUOTA_POLICY_INVALID_SCOPE",
		},
		{
			name: "pool scope requires pool id",
			payload: map[string]any{
				"name":             "算力池额度",
				"subject_type":     "user",
				"subject_id":       userID,
				"scope_type":       "pool",
				"max_active_tasks": 1,
				"status":           "active",
			},
			wantStatus: http.StatusBadRequest,
			wantCode:   "QUOTA_POLICY_INVALID_SCOPE",
		},
		{
			name: "negative limit rejected",
			payload: map[string]any{
				"name":             "负数额度",
				"subject_type":     "user",
				"subject_id":       userID,
				"scope_type":       "global",
				"max_active_tasks": -1,
				"status":           "active",
			},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_FAILED",
		},
		{
			name: "at least one limit required",
			payload: map[string]any{
				"name":         "空额度",
				"subject_type": "user",
				"subject_id":   userID,
				"scope_type":   "global",
				"status":       "active",
			},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_FAILED",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			res := request(t, handler, "/api/v1/compute-quotas", http.MethodPost, adminToken, mustJSONBytes(tt.payload))
			if res.Code != tt.wantStatus || !contains(res.Body.String(), tt.wantCode) {
				t.Fatalf("expected %d %s, got %d body=%s", tt.wantStatus, tt.wantCode, res.Code, res.Body.String())
			}
		})
	}
}

func TestComputeQuotaPolicyPermissions(t *testing.T) {
	app, handler, adminToken := newComputeQuotaTestApp(t)
	_ = adminToken
	createManagedUserForTest(t, app, "quota-viewer", "Viewer123!", "viewer")
	viewerToken := loginAccessToken(t, handler, "quota-viewer", "Viewer123!")

	var list map[string]any
	getJSON(t, handler, "/api/v1/compute-quotas", viewerToken, &list)

	res := request(t, handler, "/api/v1/compute-quotas", http.MethodPost, viewerToken, mustJSONBytes(map[string]any{
		"name": "viewer forbidden",
	}))
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected viewer create forbidden, got %d body=%s", res.Code, res.Body.String())
	}
}

func TestComputeQuotaKeepsTaskQueuedWhenUserGPUQuotaIsFull(t *testing.T) {
	runner := &asyncComputeRunnerProbe{submitCalled: make(chan struct{}), releaseRun: make(chan struct{})}
	app, handler, adminToken := newComputeQuotaSchedulerTestApp(t, runner)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, registered)
	userID := createManagedUserForTest(t, app, "quota-gpu-user", "Quota123!", "operator")
	userToken := loginAccessToken(t, handler, "quota-gpu-user", "Quota123!")
	createTestComputeQuotaPolicy(t, handler, adminToken, map[string]any{
		"name":          "GPU 单卡额度",
		"subject_type":  "user",
		"subject_id":    userID,
		"scope_type":    "global",
		"max_gpu_count": 1,
		"status":        "active",
	})

	first := createQueuedEmbeddingTask(t, handler, userToken, registered.NodeID, "quota-gpu-first")
	second := createQueuedEmbeddingTask(t, handler, userToken, registered.NodeID, "quota-gpu-second")

	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued tasks: %v", err)
	}
	if runner.submitCount != 1 {
		t.Fatalf("expected only first task to start, got submitCount=%d", runner.submitCount)
	}
	var firstDetail, secondDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+first, userToken, &firstDetail)
	getJSON(t, handler, "/api/v1/compute-tasks/"+second, userToken, &secondDetail)
	if firstDetail["status"] != "running" {
		t.Fatalf("expected first running, got %+v", firstDetail)
	}
	if secondDetail["status"] != "queued" || secondDetail["error_code"] != "QUOTA_GPU_LIMIT" {
		t.Fatalf("expected second queued by quota, got %+v", secondDetail)
	}
	if !contains(mustJSON(secondDetail["schedule_result"]), "quota") {
		t.Fatalf("expected quota details in schedule_result, got %+v", secondDetail["schedule_result"])
	}
}

func TestComputeQuotaBlocksTaskWhenRequestExceedsUserGPUQuota(t *testing.T) {
	runner := &asyncComputeRunnerProbe{submitCalled: make(chan struct{}), releaseRun: make(chan struct{})}
	app, handler, adminToken := newComputeQuotaSchedulerTestApp(t, runner)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPUs(t, handler, registered, 2)
	userID := createManagedUserForTest(t, app, "quota-gpu-block-user", "Quota123!", "operator")
	userToken := loginAccessToken(t, handler, "quota-gpu-block-user", "Quota123!")
	createTestComputeQuotaPolicy(t, handler, adminToken, map[string]any{
		"name":          "GPU 单任务上限",
		"subject_type":  "user",
		"subject_id":    userID,
		"scope_type":    "global",
		"max_gpu_count": 1,
		"status":        "active",
	})

	taskID := createQueuedEmbeddingTaskWithGPUCount(t, handler, userToken, registered.NodeID, "quota-gpu-too-large", 2)
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued task: %v", err)
	}
	var detail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID, userToken, &detail)
	if detail["status"] != "blocked" || detail["error_code"] != "QUOTA_GPU_LIMIT" || runner.submitCount != 0 {
		t.Fatalf("expected task blocked by quota without runner submit, detail=%+v submitCount=%d", detail, runner.submitCount)
	}
}

func TestComputeQuotaUsesQueueAndPoolScopes(t *testing.T) {
	runner := &asyncComputeRunnerProbe{submitCalled: make(chan struct{}), releaseRun: make(chan struct{})}
	app, handler, adminToken := newComputeQuotaSchedulerTestApp(t, runner)
	registered := registerNode(t, handler, adminToken)
	userID := createManagedUserForTest(t, app, "quota-scope-user", "Quota123!", "operator")
	userToken := loginAccessToken(t, handler, "quota-scope-user", "Quota123!")
	limitedQueueID := createTestComputeQueue(t, handler, adminToken, "额度限制队列", 90, 0)
	openQueueID := createTestComputeQueue(t, handler, adminToken, "开放队列", 80, 0)
	createTestComputeQuotaPolicy(t, handler, adminToken, map[string]any{
		"name":             "队列 active 为零",
		"subject_type":     "user",
		"subject_id":       userID,
		"scope_type":       "queue",
		"queue_id":         limitedQueueID,
		"max_active_tasks": 0,
		"status":           "active",
	})

	limitedTask := createQueuedCPUTaskInQueue(t, handler, userToken, registered.NodeID, limitedQueueID, "queue-quota-blocked")
	openTask := createQueuedCPUTaskInQueue(t, handler, userToken, registered.NodeID, openQueueID, "queue-quota-open")
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued tasks: %v", err)
	}
	var limitedDetail, openDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+limitedTask, userToken, &limitedDetail)
	getJSON(t, handler, "/api/v1/compute-tasks/"+openTask, userToken, &openDetail)
	if limitedDetail["status"] != "blocked" || limitedDetail["error_code"] != "QUOTA_ACTIVE_TASKS_LIMIT" {
		t.Fatalf("expected queue-scoped quota to block limited queue, got %+v", limitedDetail)
	}
	if openDetail["status"] != "running" {
		t.Fatalf("expected open queue task to run, got %+v", openDetail)
	}

	var pool map[string]any
	postJSON(t, handler, "/api/v1/compute-pools", adminToken, map[string]any{
		"name":      "额度池",
		"pool_type": "cpu",
		"status":    "active",
	}, http.StatusCreated, &pool)
	poolID := pool["id"].(string)
	poolNode := registerNodeWithIdentity(t, handler, adminToken, map[string]any{
		"hostname":      "pool-quota-node",
		"ip":            "10.1.1.22",
		"k8s_node_name": "pool-quota-node",
	})
	res := request(t, handler, "/api/v1/compute-pools/"+poolID+"/nodes/"+poolNode.NodeID, http.MethodPost, adminToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected node added to pool, got %d body=%s", res.Code, res.Body.String())
	}
	createTestComputeQuotaPolicy(t, handler, adminToken, map[string]any{
		"name":             "池 active 为零",
		"subject_type":     "user",
		"subject_id":       userID,
		"scope_type":       "pool",
		"pool_id":          poolID,
		"max_active_tasks": 0,
		"status":           "active",
	})
	poolTask := createQueuedCPUTaskInPool(t, handler, userToken, poolID, "pool-quota-blocked")
	if _, err := app.processComputeTaskNow(contextBackground(), poolTask); err != nil {
		t.Fatalf("schedule pool task: %v", err)
	}
	var poolDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+poolTask, userToken, &poolDetail)
	if poolDetail["status"] != "blocked" || poolDetail["error_code"] != "QUOTA_ACTIVE_TASKS_LIMIT" {
		t.Fatalf("expected pool-scoped quota to block pool task, got %+v", poolDetail)
	}
}

func TestComputeQuotaLoweringDoesNotPreemptActiveTask(t *testing.T) {
	runner := &asyncComputeRunnerProbe{submitCalled: make(chan struct{}), releaseRun: make(chan struct{})}
	app, handler, adminToken := newComputeQuotaSchedulerTestApp(t, runner)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, registered)
	userID := createManagedUserForTest(t, app, "quota-lower-user", "Quota123!", "operator")
	userToken := loginAccessToken(t, handler, "quota-lower-user", "Quota123!")
	quotaID := createTestComputeQuotaPolicy(t, handler, adminToken, map[string]any{
		"name":          "先允许 GPU",
		"subject_type":  "user",
		"subject_id":    userID,
		"scope_type":    "global",
		"max_gpu_count": 1,
		"status":        "active",
	})

	first := createQueuedEmbeddingTask(t, handler, userToken, registered.NodeID, "quota-lower-first")
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule first task: %v", err)
	}
	patchJSON(t, handler, "/api/v1/compute-quotas/"+quotaID, adminToken, map[string]any{
		"name":          "调低 GPU 为零",
		"subject_type":  "user",
		"subject_id":    userID,
		"scope_type":    "global",
		"max_gpu_count": 0,
		"status":        "active",
	}, http.StatusOK, nil)
	second := createQueuedEmbeddingTask(t, handler, userToken, registered.NodeID, "quota-lower-second")
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule second task: %v", err)
	}
	var firstDetail, secondDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+first, userToken, &firstDetail)
	getJSON(t, handler, "/api/v1/compute-tasks/"+second, userToken, &secondDetail)
	if firstDetail["status"] != "running" {
		t.Fatalf("expected existing active task to keep running, got %+v", firstDetail)
	}
	if secondDetail["status"] != "blocked" || secondDetail["error_code"] != "QUOTA_GPU_LIMIT" {
		t.Fatalf("expected new task blocked after quota lowering, got %+v", secondDetail)
	}
}

func newComputeQuotaSchedulerTestApp(t *testing.T, runner *asyncComputeRunnerProbe) (*app, http.Handler, string) {
	t.Helper()
	app, handler, adminToken := newComputeQuotaTestApp(t)
	app.computeRunner = runner
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 10, MaxActiveTasksPerNode: 10}
	return app, handler, adminToken
}

func createTestComputeQuotaPolicy(t *testing.T, handler http.Handler, adminToken string, payload map[string]any) string {
	t.Helper()
	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-quotas", adminToken, payload, http.StatusCreated, &created)
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatalf("expected quota policy id, got %+v", created)
	}
	return id
}

func seedComputeTestGPUs(t *testing.T, handler http.Handler, registered agentRegisterResponse, count int) {
	t.Helper()
	accelerators := make([]map[string]any, 0, count)
	for i := 0; i < count; i++ {
		accelerators = append(accelerators, map[string]any{
			"type": "nvidia_gpu", "vendor": "NVIDIA", "model": "RTX 4090", "device_index": i,
			"uuid": "GPU-compute-quota-test-" + string(rune('0'+i)), "memory_total_bytes": 24 * 1024 * 1024 * 1024,
		})
	}
	postJSON(t, handler, "/api/agent/v1/accelerators", registered.AgentToken, map[string]any{
		"node_id":      registered.NodeID,
		"accelerators": accelerators,
	}, http.StatusOK, nil)
}

func createQueuedEmbeddingTaskWithGPUCount(t *testing.T, handler http.Handler, token, nodeID, name string, gpuCount int64) string {
	t.Helper()
	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks", token, map[string]any{
		"name":        name,
		"template_id": "ctpl_embedding_batch",
		"node_id":     nodeID,
		"parameters": map[string]any{
			"model_name":   "BAAI/bge-m3",
			"input_source": "/data/input/docs.jsonl",
			"output_dir":   "/data/output/embeddings",
		},
		"resource_request": map[string]any{"device_type": "gpu", "gpu_count": gpuCount},
	}, http.StatusCreated, &created)
	return created["id"].(string)
}

func createQueuedCPUTaskInPool(t *testing.T, handler http.Handler, token, poolID, name string) string {
	t.Helper()
	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks", token, map[string]any{
		"name":            name,
		"template_id":     "ctpl_embedding_batch",
		"pool_id":         poolID,
		"scheduling_mode": "pool",
		"parameters": map[string]any{
			"model_name":   "BAAI/bge-m3",
			"input_source": "/data/input/docs.jsonl",
			"output_dir":   "/data/output/embeddings",
		},
		"resource_request": map[string]any{"device_type": "cpu", "gpu_count": 0, "npu_count": 0},
	}, http.StatusCreated, &created)
	return created["id"].(string)
}

