package main

import (
	"net/http"
	"path/filepath"
	"testing"

	dbq "workstation-cfn/internal/db"
)

func TestComputePoolsDefaultPoolExists(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	pool, err := app.queries.GetComputePool(contextBackground(), "cpool_default")
	if err != nil {
		t.Fatalf("expected default pool: %v", err)
	}
	if pool.Name != "默认算力池" || pool.PoolType != "mixed" || pool.Status != "active" {
		t.Fatalf("unexpected default pool: %+v", pool)
	}
}

func TestComputePoolSummaryAggregatesWorkerNodes(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, registered)
	if err := app.queries.UpsertComputePoolNode(contextBackground(), dbq.UpsertComputePoolNodeParams{
		PoolID:    "cpool_default",
		NodeID:    registered.NodeID,
		CreatedAt: contextNow(contextBackground()),
	}); err != nil {
		t.Fatalf("add node to pool: %v", err)
	}

	item, err := app.computePoolDetail(contextBackground(), "cpool_default")
	if err != nil {
		t.Fatalf("pool detail: %v", err)
	}
	if intValue(item["node_count"]) < 1 || intValue(item["online_node_count"]) < 1 || intValue(item["total_gpu_count"]) < 1 {
		t.Fatalf("expected pool node and GPU summary, got %+v", item)
	}
}

func TestComputePoolCRUDProtectsDefaultPool(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-pools", adminToken, map[string]any{
		"name": "GPU 推理池", "pool_type": "gpu", "status": "active", "description": "test",
		"schedulable":           false,
		"maintenance_enabled":   true,
		"maintenance_starts_at": "2026-06-08T20:00:00+08:00",
		"maintenance_ends_at":   "2026-06-08T22:00:00+08:00",
		"allowed_task_types":    []string{"llm_batch", "embedding_batch"},
		"default_queue_id":      "cqueue_default",
		"resource_mapping":      map[string]any{"gpu_runtime_resource_name": "nvidia.com/gpu"},
	}, http.StatusCreated, &created)
	if created["id"] == "" {
		t.Fatalf("expected created pool id, got %+v", created)
	}
	if created["schedulable"] != false || created["maintenance_enabled"] != true || created["default_queue_id"] != "cqueue_default" {
		t.Fatalf("expected created pool admission fields, got %+v", created)
	}
	if !contains(mustJSON(created["allowed_task_types"]), "llm_batch") || !contains(mustJSON(created["resource_mapping"]), "nvidia.com/gpu") {
		t.Fatalf("expected created pool mapping fields, got %+v", created)
	}

	res := request(t, handler, "/api/v1/compute-pools/cpool_default", http.MethodDelete, adminToken, nil)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected default pool delete rejected, got %d body=%s", res.Code, res.Body.String())
	}
}

func TestComputePoolDeleteRejectsPoolReferences(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	queuePoolID := createComputePoolForDeleteTest(t, handler, adminToken, "queue-bound-pool")
	postJSON(t, handler, "/api/v1/compute-queues", adminToken, map[string]any{
		"name":            "queue-bound-delete",
		"priority":        50,
		"compute_pool_id": queuePoolID,
	}, http.StatusCreated, nil)
	res := request(t, handler, "/api/v1/compute-pools/"+queuePoolID, http.MethodDelete, adminToken, nil)
	if res.Code != http.StatusConflict || !contains(res.Body.String(), "POOL_IN_USE_BY_QUEUE") {
		t.Fatalf("expected queue-bound pool delete conflict, got %d body=%s", res.Code, res.Body.String())
	}

	servicePoolID := createComputePoolForDeleteTest(t, handler, adminToken, "service-bound-pool")
	now := contextNow(contextBackground())
	if _, err := app.sqlDB.Exec(`
INSERT INTO service_instances (
  id, name, template_id, template_type, node_id, pool_id, scheduling_mode,
  status, desired_status, image, ports_json, volumes_json, env_json, parameters_json,
  namespace, workload_kind, workload_name, health_status, created_at, updated_at
) VALUES (
  'svc_pool_delete_guard', 'pool-delete-guard', 'tpl_ollama', 'ollama', 'node_control_plane', ?, 'pool',
  'running', 'running', 'ollama/ollama:latest', '[]', '[]', '{}', '{}',
  'workstation-system', 'Deployment', 'pool-delete-guard', 'passing', ?, ?
)`, servicePoolID, now, now); err != nil {
		t.Fatalf("seed service pool reference: %v", err)
	}
	res = request(t, handler, "/api/v1/compute-pools/"+servicePoolID, http.MethodDelete, adminToken, nil)
	if res.Code != http.StatusConflict || !contains(res.Body.String(), "POOL_IN_USE_BY_SERVICE") {
		t.Fatalf("expected service-bound pool delete conflict, got %d body=%s", res.Code, res.Body.String())
	}

	taskPoolID := createComputePoolForDeleteTest(t, handler, adminToken, "task-bound-pool")
	if _, err := app.sqlDB.Exec(`
INSERT INTO compute_tasks (
  id, name, template_id, task_type, node_id, status, priority, image,
  command_json, env_json, parameters_json, resource_request_json, schedule_result_json,
  runner_type, progress_percent, created_at, updated_at, queued_at,
  pool_id, scheduling_mode, queue_id
) VALUES (
  'ctask_pool_delete_guard', 'pool-delete-task', 'ctpl_embedding_batch', 'embedding_batch', NULL, 'queued', 50, 'test-image',
  '[]', '{}', '{}', '{}', '{}',
  'fake', 0, ?, ?, ?,
  ?, 'pool', 'cqueue_default'
)`, now, now, now, taskPoolID); err != nil {
		t.Fatalf("seed task pool reference: %v", err)
	}
	res = request(t, handler, "/api/v1/compute-pools/"+taskPoolID, http.MethodDelete, adminToken, nil)
	if res.Code != http.StatusConflict || !contains(res.Body.String(), "POOL_IN_USE_BY_TASK") {
		t.Fatalf("expected task-bound pool delete conflict, got %d body=%s", res.Code, res.Body.String())
	}
}

func TestComputePoolUpdateRequiresPermission(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	createManagedUserForTest(t, app, "pool-viewer", "Viewer123!", "viewer")
	viewerToken := loginAccessToken(t, handler, "pool-viewer", "Viewer123!")

	var list map[string]any
	getJSON(t, handler, "/api/v1/compute-pools", viewerToken, &list)
	if len(list["items"].([]any)) == 0 {
		t.Fatalf("expected viewer to list pools, got %+v", list)
	}

	res := request(t, handler, "/api/v1/compute-pools", http.MethodPost, viewerToken, mustJSONBytes(map[string]any{
		"name": "viewer forbidden pool", "pool_type": "cpu",
	}))
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected viewer create forbidden, got %d body=%s", res.Code, res.Body.String())
	}

	res = request(t, handler, "/api/v1/compute-pools/cpool_default", http.MethodPatch, viewerToken, mustJSONBytes(map[string]any{
		"name": "viewer patch forbidden",
	}))
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected viewer patch forbidden, got %d body=%s", res.Code, res.Body.String())
	}

	if adminToken == "" {
		t.Fatal("expected admin token")
	}
}

func TestWorkerNodeRegistersIntoDefaultComputePool(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	pool, err := app.queries.GetComputePoolForNode(contextBackground(), registered.NodeID)
	if err != nil {
		t.Fatalf("expected worker node to join default pool: %v", err)
	}
	if pool.ID != "cpool_default" {
		t.Fatalf("expected default pool, got %+v", pool)
	}
}

func TestComputePoolNodeMembershipRejectsControlPlaneAndBusyNode(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 10, MaxActiveTasksPerNode: 10}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var pool map[string]any
	postJSON(t, handler, "/api/v1/compute-pools", adminToken, map[string]any{
		"name": "CPU 业务池", "pool_type": "cpu", "status": "active",
	}, http.StatusCreated, &pool)
	poolID := pool["id"].(string)

	res := request(t, handler, "/api/v1/compute-pools/"+poolID+"/nodes/node_control_plane", http.MethodPost, adminToken, nil)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected control-plane rejected, got %d body=%s", res.Code, res.Body.String())
	}

	taskID := createQueuedCPUTask(t, handler, adminToken, registered.NodeID, "cpu-busy-pool-move")
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued task: %v", err)
	}
	var task map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID, adminToken, &task)
	if task["status"] != "running" || task["reservation"] == nil {
		t.Fatalf("expected active reservation before pool move, got %+v", task)
	}

	res = request(t, handler, "/api/v1/compute-pools/"+poolID+"/nodes/"+registered.NodeID, http.MethodPost, adminToken, nil)
	if res.Code != http.StatusConflict {
		t.Fatalf("expected busy node rejected, got %d body=%s", res.Code, res.Body.String())
	}
}

func TestComputeTaskValidationFiltersCandidatesByPool(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	gpuNode := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, gpuNode)
	cpuNode := registerNodeWithIdentity(t, handler, adminToken, map[string]any{
		"hostname":  "cpu-node-test",
		"node_type": "cpu",
	})

	var cpuPool map[string]any
	postJSON(t, handler, "/api/v1/compute-pools", adminToken, map[string]any{
		"name": "CPU 验证池", "pool_type": "cpu", "status": "active",
	}, http.StatusCreated, &cpuPool)
	cpuPoolID := cpuPool["id"].(string)
	res := request(t, handler, "/api/v1/compute-pools/"+cpuPoolID+"/nodes/"+cpuNode.NodeID, http.MethodPost, adminToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected cpu node added to pool, got %d body=%s", res.Code, res.Body.String())
	}

	var preview map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks/validate", adminToken, map[string]any{
		"template_id":     "ctpl_embedding_batch",
		"scheduling_mode": "pool",
		"pool_id":         cpuPoolID,
		"parameters": map[string]any{
			"model_name": "BAAI/bge-m3", "input_source": "/data/input/docs.jsonl", "output_dir": "/data/output/embeddings",
		},
		"resource_request": map[string]any{"device_type": "gpu", "gpu_count": 1},
	}, http.StatusOK, &preview)
	if preview["feasible"] == true {
		t.Fatalf("expected gpu task to be infeasible in cpu-only pool, got %+v", preview)
	}
	if !contains(mustJSON(preview), "not in target compute pool") {
		t.Fatalf("expected preview to explain pool filtering, got %+v", preview)
	}
}

func TestPoolConcurrencyLimitKeepsSecondTaskQueued(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 10, MaxActiveTasksPerNode: 10}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNodeWithIdentity(t, handler, adminToken, map[string]any{
		"hostname":  "cpu-pool-runner",
		"node_type": "cpu",
	})

	limit := int64(1)
	var pool map[string]any
	postJSON(t, handler, "/api/v1/compute-pools", adminToken, map[string]any{
		"name": "限流 CPU 池", "pool_type": "cpu", "status": "active", "max_active_tasks": limit,
	}, http.StatusCreated, &pool)
	poolID := pool["id"].(string)
	res := request(t, handler, "/api/v1/compute-pools/"+poolID+"/nodes/"+registered.NodeID, http.MethodPost, adminToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected node added to pool, got %d body=%s", res.Code, res.Body.String())
	}

	first := createQueuedPoolCPUTask(t, handler, adminToken, poolID, "pool-concurrency-first")
	second := createQueuedPoolCPUTask(t, handler, adminToken, poolID, "pool-concurrency-second")
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued tasks: %v", err)
	}

	var firstDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+first, adminToken, &firstDetail)
	if firstDetail["status"] != "running" {
		t.Fatalf("expected first task running, got %+v", firstDetail)
	}
	var secondDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+second, adminToken, &secondDetail)
	if secondDetail["status"] != "queued" || secondDetail["error_code"] != "POOL_CONCURRENCY_LIMIT" {
		t.Fatalf("expected second task queued by pool concurrency, got %+v", secondDetail)
	}
}

func TestComputePoolDetailIncludesReservationsAndRecentTasks(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 10, MaxActiveTasksPerNode: 10}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNodeWithIdentity(t, handler, adminToken, map[string]any{
		"hostname":  "pool-detail-worker",
		"node_type": "cpu",
	})

	var pool map[string]any
	postJSON(t, handler, "/api/v1/compute-pools", adminToken, map[string]any{
		"name": "详情 CPU 池", "pool_type": "cpu", "status": "active",
	}, http.StatusCreated, &pool)
	poolID := pool["id"].(string)
	res := request(t, handler, "/api/v1/compute-pools/"+poolID+"/nodes/"+registered.NodeID, http.MethodPost, adminToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected node added to pool, got %d body=%s", res.Code, res.Body.String())
	}

	taskID := createQueuedPoolCPUTask(t, handler, adminToken, poolID, "pool-detail-running-task")
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued task: %v", err)
	}

	var detail map[string]any
	getJSON(t, handler, "/api/v1/compute-pools/"+poolID, adminToken, &detail)
	reservations, _ := detail["reservations"].([]any)
	if len(reservations) == 0 {
		t.Fatalf("expected pool detail to include active reservations, got %+v", detail)
	}
	tasks, _ := detail["tasks"].([]any)
	if len(tasks) == 0 || tasks[0].(map[string]any)["id"] != taskID {
		t.Fatalf("expected pool detail to include recent pool task %s, got %+v", taskID, detail)
	}
}

func TestNodeResponsesIncludeComputePool(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var nodes []map[string]any
	getJSON(t, handler, "/api/v1/nodes", adminToken, &nodes)
	listNode := findNodeByID(t, nodes, registered.NodeID)
	if listNode["pool_id"] != defaultComputePoolID || listNode["pool_name"] == "" {
		t.Fatalf("expected list node to include default compute pool, got %+v", listNode)
	}

	var detail map[string]any
	getJSON(t, handler, "/api/v1/nodes/"+registered.NodeID, adminToken, &detail)
	if detail["pool_id"] != defaultComputePoolID || detail["pool_name"] == "" {
		t.Fatalf("expected detail node to include default compute pool, got %+v", detail)
	}
}

func createQueuedPoolCPUTask(t *testing.T, handler http.Handler, adminToken, poolID, name string) string {
	t.Helper()
	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks", adminToken, map[string]any{
		"name":            name,
		"template_id":     "ctpl_embedding_batch",
		"scheduling_mode": "pool",
		"pool_id":         poolID,
		"parameters": map[string]any{
			"model_name":   "BAAI/bge-m3",
			"input_source": "/data/input/docs.jsonl",
			"output_dir":   "/data/output/embeddings",
		},
		"resource_request": map[string]any{"device_type": "cpu", "gpu_count": 0, "npu_count": 0},
	}, http.StatusCreated, &created)
	if created["status"] != "queued" {
		t.Fatalf("expected created pool CPU task to be queued, got %+v", created)
	}
	return created["id"].(string)
}

func createComputePoolForDeleteTest(t *testing.T, handler http.Handler, adminToken, name string) string {
	t.Helper()
	var pool map[string]any
	postJSON(t, handler, "/api/v1/compute-pools", adminToken, map[string]any{
		"name":      name,
		"pool_type": "cpu",
		"status":    "active",
	}, http.StatusCreated, &pool)
	poolID, _ := pool["id"].(string)
	if poolID == "" {
		t.Fatalf("expected created pool id, got %+v", pool)
	}
	return poolID
}
