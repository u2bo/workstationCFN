package main

import (
	"net/http"
	"path/filepath"
	"testing"
)

func TestComputeQueuesDefaultQueueExists(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var list map[string]any
	getJSON(t, handler, "/api/v1/compute-queues", adminToken, &list)
	items := list["items"].([]any)
	if len(items) == 0 {
		t.Fatalf("expected default queue")
	}
	first := items[0].(map[string]any)
	if first["id"] != "cqueue_default" || first["is_default"] != true {
		t.Fatalf("expected default queue first, got %+v", first)
	}
}

func TestComputeQueuesCRUDAndProtections(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-queues", adminToken, map[string]any{
		"name":             "演示队列",
		"description":      "现场演示任务",
		"status":           "active",
		"priority":         80,
		"max_active_tasks": 1,
	}, http.StatusCreated, &created)
	if created["id"] == "" || created["name"] != "演示队列" || created["status"] != "active" {
		t.Fatalf("unexpected created queue: %+v", created)
	}
	id := created["id"].(string)

	postJSON(t, handler, "/api/v1/compute-queues/"+id+"/pause", adminToken, map[string]any{}, http.StatusOK, &created)
	if created["status"] != "paused" {
		t.Fatalf("expected paused queue, got %+v", created)
	}
	postJSON(t, handler, "/api/v1/compute-queues/"+id+"/resume", adminToken, map[string]any{}, http.StatusOK, &created)
	if created["status"] != "active" {
		t.Fatalf("expected active queue, got %+v", created)
	}

	res := request(t, handler, "/api/v1/compute-queues/cqueue_default", http.MethodDelete, adminToken, nil)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected default queue delete rejected, got %d body=%s", res.Code, res.Body.String())
	}
}

func TestComputeQueuesPermissions(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	createManagedUserForTest(t, app, "queue-viewer", "Viewer123!", "viewer")
	viewerToken := loginAccessToken(t, handler, "queue-viewer", "Viewer123!")

	var list map[string]any
	getJSON(t, handler, "/api/v1/compute-queues", viewerToken, &list)
	if len(list["items"].([]any)) == 0 {
		t.Fatalf("expected viewer to list queues, got %+v", list)
	}

	res := request(t, handler, "/api/v1/compute-queues", http.MethodPost, viewerToken, mustJSONBytes(map[string]any{
		"name": "viewer forbidden",
	}))
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected viewer create forbidden, got %d body=%s", res.Code, res.Body.String())
	}
	if adminToken == "" {
		t.Fatal("expected admin token")
	}
}

func TestComputeTaskDefaultsToDefaultQueue(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	taskID := createQueuedCPUTask(t, handler, adminToken, registered.NodeID, "default-queue-task")
	var detail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID, adminToken, &detail)
	if detail["queue_id"] != defaultComputeQueueID || detail["queue_name"] != "默认队列" {
		t.Fatalf("expected default queue, got %+v", detail)
	}
}

func TestComputeTaskUsesSelectedQueue(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	queueID := createTestComputeQueue(t, handler, adminToken, "高优队列", 90, 0)

	taskID := createQueuedCPUTaskInQueue(t, handler, adminToken, registered.NodeID, queueID, "selected-queue-task")
	var detail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID, adminToken, &detail)
	if detail["queue_id"] != queueID || detail["queue_name"] != "高优队列" {
		t.Fatalf("expected selected queue fields, got %+v", detail)
	}
}

func TestComputeTaskInheritsQueueComputePool(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)

	var pool map[string]any
	postJSON(t, handler, "/api/v1/compute-pools", adminToken, map[string]any{
		"name":      "队列绑定池",
		"pool_type": "cpu",
		"status":    "active",
	}, http.StatusCreated, &pool)
	poolID := pool["id"].(string)
	res := request(t, handler, "/api/v1/compute-pools/"+poolID+"/nodes/"+registered.NodeID, http.MethodPost, adminToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected node added to pool, got %d body=%s", res.Code, res.Body.String())
	}

	var queue map[string]any
	postJSON(t, handler, "/api/v1/compute-queues", adminToken, map[string]any{
		"name":            "绑定算力池队列",
		"priority":        50,
		"compute_pool_id": poolID,
	}, http.StatusCreated, &queue)

	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks", adminToken, map[string]any{
		"name":        "queue-pool-task",
		"template_id": "ctpl_embedding_batch",
		"queue_id":    queue["id"],
		"parameters": map[string]any{
			"model_name":   "BAAI/bge-m3",
			"input_source": "/data/input/docs.jsonl",
			"output_dir":   "/data/output/embeddings",
		},
		"resource_request": map[string]any{"device_type": "cpu", "gpu_count": 0, "npu_count": 0},
	}, http.StatusCreated, &created)
	if created["scheduling_mode"] != "pool" || created["pool_id"] != poolID {
		t.Fatalf("expected queue-bound task to inherit compute pool, got %+v", created)
	}
}

func TestComputeQueueCanUpdateQueuedTaskPriority(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	queueID := createTestComputeQueue(t, handler, adminToken, "优先级队列", 50, 0)
	taskID := createQueuedCPUTaskInQueue(t, handler, adminToken, registered.NodeID, queueID, "priority-task")

	var updated map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks/"+taskID+"/priority", adminToken, map[string]any{
		"priority": 95,
	}, http.StatusOK, &updated)
	if updated["priority"] != float64(95) {
		t.Fatalf("expected updated priority, got %+v", updated)
	}
}

func TestPausedQueueKeepsTasksQueued(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{submitCalled: make(chan struct{}), releaseRun: make(chan struct{})}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 10, MaxActiveTasksPerNode: 10}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	queueID := createTestComputeQueue(t, handler, adminToken, "暂停队列", 50, 0)
	postJSON(t, handler, "/api/v1/compute-queues/"+queueID+"/pause", adminToken, map[string]any{}, http.StatusOK, nil)

	taskID := createQueuedCPUTaskInQueue(t, handler, adminToken, registered.NodeID, queueID, "paused-queue-task")
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued tasks: %v", err)
	}

	var detail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+taskID, adminToken, &detail)
	if detail["status"] != "queued" || detail["error_code"] != "QUEUE_PAUSED" || runner.submitCount != 0 {
		t.Fatalf("expected QUEUE_PAUSED queued task without runner submit, detail=%+v submitCount=%d", detail, runner.submitCount)
	}
}

func TestQueueConcurrencyLimitKeepsSecondTaskQueued(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{submitCalled: make(chan struct{}), releaseRun: make(chan struct{})}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 10, MaxActiveTasksPerNode: 10}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	queueID := createTestComputeQueue(t, handler, adminToken, "单并发队列", 50, 1)

	first := createQueuedCPUTaskInQueue(t, handler, adminToken, registered.NodeID, queueID, "queue-first")
	second := createQueuedCPUTaskInQueue(t, handler, adminToken, registered.NodeID, queueID, "queue-second")

	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued tasks: %v", err)
	}
	var firstDetail, secondDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+first, adminToken, &firstDetail)
	getJSON(t, handler, "/api/v1/compute-tasks/"+second, adminToken, &secondDetail)
	if firstDetail["status"] != "running" {
		t.Fatalf("expected first task running, got %+v", firstDetail)
	}
	if secondDetail["status"] != "queued" || secondDetail["error_code"] != "QUEUE_CONCURRENCY_LIMIT" {
		t.Fatalf("expected second queued by queue concurrency, got %+v", secondDetail)
	}
}

func TestSchedulerScansHigherPriorityQueueFirst(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{submitCalled: make(chan struct{}), releaseRun: make(chan struct{})}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 1, MaxActiveTasksPerNode: 10}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	lowQueueID := createTestComputeQueue(t, handler, adminToken, "低优队列", 10, 0)
	highQueueID := createTestComputeQueue(t, handler, adminToken, "高优队列二", 90, 0)

	lowTaskID := createQueuedCPUTaskInQueue(t, handler, adminToken, registered.NodeID, lowQueueID, "low-queue-task")
	highTaskID := createQueuedCPUTaskInQueue(t, handler, adminToken, registered.NodeID, highQueueID, "high-queue-task")

	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued tasks: %v", err)
	}
	var lowDetail, highDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+lowTaskID, adminToken, &lowDetail)
	getJSON(t, handler, "/api/v1/compute-tasks/"+highTaskID, adminToken, &highDetail)
	if highDetail["status"] != "running" {
		t.Fatalf("expected high priority queue task running, got %+v", highDetail)
	}
	if lowDetail["status"] != "queued" || lowDetail["error_code"] != "CONCURRENCY_LIMIT" {
		t.Fatalf("expected low priority queue task waiting behind global limit, got %+v", lowDetail)
	}
}

func TestComputeQueueDetailShowsTasksAndReservations(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{submitCalled: make(chan struct{}), releaseRun: make(chan struct{})}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 10, MaxActiveTasksPerNode: 10}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	queueID := createTestComputeQueue(t, handler, adminToken, "详情队列", 50, 0)
	taskID := createQueuedCPUTaskInQueue(t, handler, adminToken, registered.NodeID, queueID, "detail-queue-task")

	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued tasks: %v", err)
	}

	var detail map[string]any
	getJSON(t, handler, "/api/v1/compute-queues/"+queueID, adminToken, &detail)
	if detail["id"] != queueID || detail["reservation_summary"] == nil || !contains(mustJSON(detail), taskID) {
		t.Fatalf("expected task and reservation summary in queue detail, got %+v", detail)
	}
}

func createTestComputeQueue(t *testing.T, handler http.Handler, adminToken, name string, priority, maxActiveTasks int64) string {
	t.Helper()
	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-queues", adminToken, map[string]any{
		"name":             name,
		"priority":         priority,
		"max_active_tasks": maxActiveTasks,
	}, http.StatusCreated, &created)
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatalf("expected created queue id, got %+v", created)
	}
	return id
}

func createQueuedCPUTaskInQueue(t *testing.T, handler http.Handler, adminToken, nodeID, queueID, name string) string {
	t.Helper()
	var created map[string]any
	postJSON(t, handler, "/api/v1/compute-tasks", adminToken, map[string]any{
		"name":        name,
		"template_id": "ctpl_embedding_batch",
		"queue_id":    queueID,
		"node_id":     nodeID,
		"parameters": map[string]any{
			"model_name":   "BAAI/bge-m3",
			"input_source": "/data/input/docs.jsonl",
			"output_dir":   "/data/output/embeddings",
		},
		"resource_request": map[string]any{"device_type": "cpu", "gpu_count": 0, "npu_count": 0},
	}, http.StatusCreated, &created)
	if created["status"] != "queued" {
		t.Fatalf("expected created CPU task to be queued, got %+v", created)
	}
	return created["id"].(string)
}

