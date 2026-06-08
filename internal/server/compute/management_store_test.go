package compute

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestReplaceComputePoolNodesReplacesAllNodesAtomically(t *testing.T) {
	sqlDB := newComputePoolNodeManagementTestDB(t)
	if _, err := sqlDB.Exec(`INSERT INTO compute_pool_nodes (pool_id, node_id, created_at) VALUES ('pool_1', 'node_old', 1000)`); err != nil {
		t.Fatalf("seed pool node: %v", err)
	}

	err := ReplaceComputePoolNodes(context.Background(), sqlDB, ReplaceComputePoolNodesRequest{
		PoolID:    "pool_1",
		NodeIDs:   []string{"node_new_1", "node_new_2"},
		CreatedAt: 2000,
	})
	if err != nil {
		t.Fatalf("replace compute pool nodes: %v", err)
	}

	assertPoolNodeAbsent(t, sqlDB, "pool_1", "node_old")
	assertPoolNodeCreatedAt(t, sqlDB, "pool_1", "node_new_1", 2000)
	assertPoolNodeCreatedAt(t, sqlDB, "pool_1", "node_new_2", 2000)
}

func TestStartQueuedComputeTaskRunCreatesReservationRunAndUpdatesTask(t *testing.T) {
	sqlDB := newComputeTaskStartManagementTestDB(t)
	seedQueuedComputeTask(t, sqlDB, "task_1")

	started, err := StartQueuedComputeTaskRun(context.Background(), sqlDB, StartQueuedComputeTaskRunRequest{
		TaskID:             "task_1",
		RunID:              "run_1",
		ReservationID:      "res_1",
		NodeID:             "node_1",
		CPUMilli:           2000,
		MemoryBytes:        4096,
		GPUCount:           1,
		NPUCount:           0,
		Attempt:            2,
		RunnerType:         "k3s_job",
		ScheduleResultJSON: `{"ok":true}`,
		StartedAt:          3000,
	})
	if err != nil {
		t.Fatalf("start queued compute task run: %v", err)
	}
	if !started {
		t.Fatalf("expected queued task to start")
	}

	var taskStatus, currentStep string
	var scheduledAt, startedAt int64
	if err := sqlDB.QueryRow(`SELECT status, current_step, scheduled_at, started_at FROM compute_tasks WHERE id = 'task_1'`).Scan(&taskStatus, &currentStep, &scheduledAt, &startedAt); err != nil {
		t.Fatalf("query started task: %v", err)
	}
	if taskStatus != "scheduling" || currentStep != "reserved resources; submitting to runner" || scheduledAt != 3000 || startedAt != 3000 {
		t.Fatalf("unexpected task state: status=%q step=%q scheduled_at=%d started_at=%d", taskStatus, currentStep, scheduledAt, startedAt)
	}

	var reservationStatus string
	var cpuMilli, memoryBytes, gpuCount int64
	if err := sqlDB.QueryRow(`SELECT status, cpu_milli, memory_bytes, gpu_count FROM compute_task_reservations WHERE id = 'res_1'`).Scan(&reservationStatus, &cpuMilli, &memoryBytes, &gpuCount); err != nil {
		t.Fatalf("query reservation: %v", err)
	}
	if reservationStatus != "active" || cpuMilli != 2000 || memoryBytes != 4096 || gpuCount != 1 {
		t.Fatalf("unexpected reservation: status=%q cpu=%d memory=%d gpu=%d", reservationStatus, cpuMilli, memoryBytes, gpuCount)
	}

	var runStatus string
	var attempt int64
	if err := sqlDB.QueryRow(`SELECT status, attempt FROM compute_task_runs WHERE id = 'run_1'`).Scan(&runStatus, &attempt); err != nil {
		t.Fatalf("query compute task run: %v", err)
	}
	if runStatus != "scheduling" || attempt != 2 {
		t.Fatalf("unexpected run: status=%q attempt=%d", runStatus, attempt)
	}
}

func TestStartQueuedComputeTaskRunDoesNothingForNonQueuedTask(t *testing.T) {
	sqlDB := newComputeTaskStartManagementTestDB(t)
	seedQueuedComputeTask(t, sqlDB, "task_1")
	if _, err := sqlDB.Exec(`UPDATE compute_tasks SET status = 'running' WHERE id = 'task_1'`); err != nil {
		t.Fatalf("mark task running: %v", err)
	}

	started, err := StartQueuedComputeTaskRun(context.Background(), sqlDB, StartQueuedComputeTaskRunRequest{
		TaskID:        "task_1",
		RunID:         "run_1",
		ReservationID: "res_1",
		NodeID:        "node_1",
		Attempt:       1,
		RunnerType:    "k3s_job",
		StartedAt:     3000,
	})
	if err != nil {
		t.Fatalf("start non-queued compute task run: %v", err)
	}
	if started {
		t.Fatalf("expected non-queued task to be left unchanged")
	}
	assertComputeTableCount(t, sqlDB, "compute_task_reservations", "id", "res_1", 0)
	assertComputeTableCount(t, sqlDB, "compute_task_runs", "id", "run_1", 0)
}

func TestComputeWorkerLifecycleStoreOperations(t *testing.T) {
	sqlDB := newComputeTaskStartManagementTestDB(t)
	seedQueuedComputeTask(t, sqlDB, "task_1")
	if _, err := sqlDB.Exec(`INSERT INTO compute_task_runs (id, task_id, attempt, status, runner_type, created_at) VALUES ('run_1', 'task_1', 1, 'running', 'k3s_job', 1000)`); err != nil {
		t.Fatalf("seed run: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, reserved_at, created_at, updated_at) VALUES ('res_1', 'task_1', 'run_1', 'node_1', 'active', 1000, 1000, 1000)`); err != nil {
		t.Fatalf("seed reservation: %v", err)
	}

	now := int64(2000)
	if err := UpdateComputeTaskState(context.Background(), sqlDB, UpdateComputeTaskStateRequest{
		TaskID:             "task_1",
		Status:             "running",
		ProgressPercent:    55,
		CurrentStep:        "refreshing",
		ScheduleResultJSON: `{"phase":"refresh"}`,
		ExternalJobID:      "job_1",
		UpdatedAt:          now,
		ScheduledAt:        int64Ptr(1500),
		StartedAt:          int64Ptr(1600),
	}); err != nil {
		t.Fatalf("update compute task state: %v", err)
	}
	if err := CompleteComputeTaskRun(context.Background(), sqlDB, CompleteComputeTaskRunRequest{
		RunID:         "run_1",
		Status:        "succeeded",
		ExternalJobID: "job_1",
		FinishedAt:    int64Ptr(now),
		ResultJSON:    `{"ok":true}`,
	}); err != nil {
		t.Fatalf("complete run: %v", err)
	}
	if err := ReleaseComputeTaskReservationsForTask(context.Background(), sqlDB, "task_1", "succeeded", now); err != nil {
		t.Fatalf("release task reservations: %v", err)
	}
	if err := InsertComputeTaskEvent(context.Background(), sqlDB, InsertComputeTaskEventRequest{ID: "evt_1", TaskID: "task_1", RunID: "run_1", Severity: "info", Reason: "succeeded", Message: "done", PayloadJSON: `{"ok":true}`, CreatedAt: now}); err != nil {
		t.Fatalf("insert task event: %v", err)
	}
	if err := InsertComputeTaskLog(context.Background(), sqlDB, InsertComputeTaskLogRequest{ID: "log_1", TaskID: "task_1", RunID: "run_1", Source: "runner", Message: "done", CreatedAt: now}); err != nil {
		t.Fatalf("insert task log: %v", err)
	}

	var taskStatus string
	var progress int64
	var externalJobID string
	if err := sqlDB.QueryRow(`SELECT status, progress_percent, external_job_id FROM compute_tasks WHERE id = 'task_1'`).Scan(&taskStatus, &progress, &externalJobID); err != nil {
		t.Fatalf("query task state: %v", err)
	}
	if taskStatus != "running" || progress != 55 || externalJobID != "job_1" {
		t.Fatalf("unexpected task state status=%q progress=%d external_job_id=%q", taskStatus, progress, externalJobID)
	}
	var runStatus string
	var resultJSON string
	if err := sqlDB.QueryRow(`SELECT status, result_json FROM compute_task_runs WHERE id = 'run_1'`).Scan(&runStatus, &resultJSON); err != nil {
		t.Fatalf("query run: %v", err)
	}
	if runStatus != "succeeded" || resultJSON != `{"ok":true}` {
		t.Fatalf("unexpected run status=%q result=%q", runStatus, resultJSON)
	}
	var reservationStatus, reason string
	if err := sqlDB.QueryRow(`SELECT status, reason FROM compute_task_reservations WHERE id = 'res_1'`).Scan(&reservationStatus, &reason); err != nil {
		t.Fatalf("query reservation: %v", err)
	}
	if reservationStatus != "released" || reason != "succeeded" {
		t.Fatalf("unexpected reservation status=%q reason=%q", reservationStatus, reason)
	}
	assertComputeTableCount(t, sqlDB, "compute_task_events", "id", "evt_1", 1)
	assertComputeTableCount(t, sqlDB, "compute_task_logs", "id", "log_1", 1)
}

func TestLoadSchedulerPolicyReturnsFallbackWhenSettingMissing(t *testing.T) {
	sqlDB := newSchedulerPolicyStoreTestDB(t)
	fallback := DefaultSchedulerPolicy()

	got, err := LoadSchedulerPolicy(context.Background(), sqlDB, "compute_scheduler_policy", fallback)
	if err != nil {
		t.Fatalf("load missing scheduler policy: %v", err)
	}
	if got != fallback {
		t.Fatalf("expected fallback policy, got %+v want %+v", got, fallback)
	}
}

func TestSaveAndLoadSchedulerPolicyRoundTripsValidatedJSON(t *testing.T) {
	sqlDB := newSchedulerPolicyStoreTestDB(t)
	policy := DefaultSchedulerPolicy()
	policy.MaxActiveTasks = 12
	policy.MaxActiveTasksPerNode = 3

	if err := SaveSchedulerPolicy(context.Background(), sqlDB, "compute_scheduler_policy", policy, "usr_admin", 4000); err != nil {
		t.Fatalf("save scheduler policy: %v", err)
	}
	got, err := LoadSchedulerPolicy(context.Background(), sqlDB, "compute_scheduler_policy", DefaultSchedulerPolicy())
	if err != nil {
		t.Fatalf("load scheduler policy: %v", err)
	}
	if got.MaxActiveTasks != 12 || got.MaxActiveTasksPerNode != 3 {
		t.Fatalf("unexpected scheduler policy: %+v", got)
	}

	var updatedBy string
	var createdAt, updatedAt int64
	if err := sqlDB.QueryRow(`SELECT updated_by, created_at, updated_at FROM platform_settings WHERE key = 'compute_scheduler_policy'`).Scan(&updatedBy, &createdAt, &updatedAt); err != nil {
		t.Fatalf("query platform setting audit fields: %v", err)
	}
	if updatedBy != "usr_admin" || createdAt != 4000 || updatedAt != 4000 {
		t.Fatalf("unexpected platform setting audit fields: updated_by=%q created_at=%d updated_at=%d", updatedBy, createdAt, updatedAt)
	}
}

func TestCreateUpdateAndDeleteComputeQueuePersistence(t *testing.T) {
	sqlDB := newComputeQueueManagementTestDB(t)

	if err := CreateComputeQueue(context.Background(), sqlDB, SaveComputeQueueRequest{
		ID:             "queue_1",
		Name:           "Batch",
		Description:    "batch jobs",
		Status:         "active",
		Priority:       80,
		MaxActiveTasks: 2,
		ComputePoolID:  "pool_1",
		IsDefault:      false,
		NowMillis:      1000,
	}); err != nil {
		t.Fatalf("create compute queue: %v", err)
	}
	queue, err := GetComputeQueue(sqlDB, "queue_1")
	if err != nil {
		t.Fatalf("get created queue: %v", err)
	}
	if queue.Name != "Batch" || queue.ComputePoolID != "pool_1" || queue.IsDefault {
		t.Fatalf("unexpected created queue: %+v", queue)
	}

	if err := UpdateComputeQueue(context.Background(), sqlDB, SaveComputeQueueRequest{
		ID:             "queue_1",
		Name:           "Batch Updated",
		Description:    "updated",
		Status:         "paused",
		Priority:       70,
		MaxActiveTasks: 3,
		ComputePoolID:  "",
		NowMillis:      2000,
	}); err != nil {
		t.Fatalf("update compute queue: %v", err)
	}
	queue, err = GetComputeQueue(sqlDB, "queue_1")
	if err != nil {
		t.Fatalf("get updated queue: %v", err)
	}
	if queue.Name != "Batch Updated" || queue.Status != "paused" || queue.ComputePoolID != "" || queue.UpdatedAt != 2000 {
		t.Fatalf("unexpected updated queue: %+v", queue)
	}

	if err := DeleteComputeQueue(context.Background(), sqlDB, "queue_1"); err != nil {
		t.Fatalf("delete compute queue: %v", err)
	}
	assertComputeTableCount(t, sqlDB, "compute_queues", "id", "queue_1", 0)
}

func TestDeleteComputeQueueDoesNotDeleteDefaultQueue(t *testing.T) {
	sqlDB := newComputeQueueManagementTestDB(t)
	if err := CreateComputeQueue(context.Background(), sqlDB, SaveComputeQueueRequest{
		ID:        "queue_default",
		Name:      "Default",
		Status:    "active",
		IsDefault: true,
		NowMillis: 1000,
	}); err != nil {
		t.Fatalf("create default queue: %v", err)
	}

	if err := DeleteComputeQueue(context.Background(), sqlDB, "queue_default"); err != nil {
		t.Fatalf("delete default queue should be a harmless no-op from SQL guard: %v", err)
	}
	assertComputeTableCount(t, sqlDB, "compute_queues", "id", "queue_default", 1)
}

func TestCreateUpdateAndDeleteComputePoolPersistence(t *testing.T) {
	sqlDB := newComputePoolManagementTestDB(t)
	maxActive := int64(4)

	if err := CreateComputePool(context.Background(), sqlDB, SaveComputePoolRequest{
		ID:             "pool_1",
		Name:           "GPU Pool",
		Description:    "gpu workers",
		PoolType:       "gpu",
		Status:         "active",
		MaxActiveTasks: &maxActive,
		LabelsJSON:     `{"site":"lab"}`,
		CreatedBy:      "usr_admin",
		NowMillis:      1000,
	}); err != nil {
		t.Fatalf("create compute pool: %v", err)
	}
	pool, err := GetComputePool(sqlDB, "pool_1")
	if err != nil {
		t.Fatalf("get created compute pool: %v", err)
	}
	if pool.Name != "GPU Pool" || pool.PoolType != "gpu" || pool.MaxActiveTasks == nil || *pool.MaxActiveTasks != 4 || pool.CreatedBy != "usr_admin" {
		t.Fatalf("unexpected created compute pool: %+v", pool)
	}

	if err := UpdateComputePool(context.Background(), sqlDB, SaveComputePoolRequest{
		ID:          "pool_1",
		Name:        "GPU Pool Updated",
		Description: "updated",
		PoolType:    "mixed",
		Status:      "maintenance",
		LabelsJSON:  `{}`,
		NowMillis:   2000,
	}); err != nil {
		t.Fatalf("update compute pool: %v", err)
	}
	pool, err = GetComputePool(sqlDB, "pool_1")
	if err != nil {
		t.Fatalf("get updated compute pool: %v", err)
	}
	if pool.Name != "GPU Pool Updated" || pool.Status != "maintenance" || pool.MaxActiveTasks != nil || pool.UpdatedAt != 2000 {
		t.Fatalf("unexpected updated compute pool: %+v", pool)
	}

	if err := DeleteComputePool(context.Background(), sqlDB, "pool_1"); err != nil {
		t.Fatalf("delete compute pool: %v", err)
	}
	assertComputeTableCount(t, sqlDB, "compute_pools", "id", "pool_1", 0)
}

func TestUpsertAndRemoveComputePoolNodePersistence(t *testing.T) {
	sqlDB := newComputePoolNodeManagementTestDB(t)

	if err := UpsertComputePoolNode(context.Background(), sqlDB, "pool_1", "node_1", 1000); err != nil {
		t.Fatalf("upsert compute pool node: %v", err)
	}
	assertPoolNodeCreatedAt(t, sqlDB, "pool_1", "node_1", 1000)

	if err := UpsertComputePoolNode(context.Background(), sqlDB, "pool_2", "node_1", 2000); err != nil {
		t.Fatalf("move compute pool node: %v", err)
	}
	assertPoolNodeAbsent(t, sqlDB, "pool_1", "node_1")
	assertPoolNodeCreatedAt(t, sqlDB, "pool_2", "node_1", 2000)

	if err := RemoveComputePoolNode(context.Background(), sqlDB, "pool_2", "node_1"); err != nil {
		t.Fatalf("remove compute pool node: %v", err)
	}
	assertPoolNodeAbsent(t, sqlDB, "pool_2", "node_1")
}

func TestCreateUpdatePriorityAndSoftDeleteComputeTaskPersistence(t *testing.T) {
	sqlDB := newComputeTaskReadStoreTestDB(t)

	if err := CreateComputeTask(context.Background(), sqlDB, SaveComputeTaskRequest{
		ID:                  "task_1",
		Name:                "Batch 1",
		TemplateID:          "tmpl_1",
		TaskType:            "llm_batch",
		NodeID:              "node_1",
		Status:              "queued",
		Priority:            50,
		Image:               "image:v1",
		CommandJSON:         `["run"]`,
		EnvJSON:             `{"A":"B"}`,
		ParametersJSON:      `{"name":"demo"}`,
		ResourceRequestJSON: `{"gpu":1}`,
		ScheduleResultJSON:  `{"feasible":true}`,
		RunnerType:          "k3s_job",
		ProgressPercent:     0,
		CurrentStep:         "queued",
		CreatedBy:           "usr_admin",
		CreatedAt:           1000,
		QueuedAt:            1000,
		PoolID:              "pool_1",
		SchedulingMode:      "pool",
		QueueID:             "queue_1",
	}); err != nil {
		t.Fatalf("create compute task: %v", err)
	}
	if err := UpdateComputeTaskPriority(context.Background(), sqlDB, "task_1", 80, 2000); err != nil {
		t.Fatalf("update compute task priority: %v", err)
	}
	task, err := GetComputeTask(sqlDB, "task_1")
	if err != nil {
		t.Fatalf("get compute task after priority update: %v", err)
	}
	if task.Priority != 80 || task.UpdatedAt != 2000 || task.NodeID != "node_1" {
		t.Fatalf("unexpected compute task after update: %+v", task)
	}

	if err := SoftDeleteComputeTask(context.Background(), sqlDB, "task_1", 3000); err != nil {
		t.Fatalf("soft delete compute task: %v", err)
	}
	assertComputeTableCount(t, sqlDB, "compute_tasks", "id", "task_1", 1)
	if _, err := GetComputeTask(sqlDB, "task_1"); err == nil {
		t.Fatalf("expected soft deleted task to be hidden from GetComputeTask")
	}
}

func TestCreateUpdateAndSoftDeleteComputeQuotaPolicyPersistence(t *testing.T) {
	sqlDB := newComputeQuotaManagementTestDB(t)
	maxActive := int64(2)
	maxQueued := int64(5)

	if err := CreateComputeQuotaPolicy(context.Background(), sqlDB, SaveComputeQuotaPolicyRequest{
		ID:             "quota_1",
		Name:           "User quota",
		Description:    "limits",
		SubjectType:    "user",
		SubjectID:      "usr_1",
		ScopeType:      "queue",
		QueueID:        "queue_1",
		MaxActiveTasks: &maxActive,
		MaxQueuedTasks: &maxQueued,
		Status:         "active",
		CreatedBy:      "usr_admin",
		NowMillis:      1000,
	}); err != nil {
		t.Fatalf("create quota policy: %v", err)
	}
	policy, err := GetComputeQuotaPolicy(sqlDB, "quota_1")
	if err != nil {
		t.Fatalf("get created quota policy: %v", err)
	}
	if policy.Name != "User quota" || policy.QueueID != "queue_1" || policy.MaxActiveTasks == nil || *policy.MaxActiveTasks != 2 || policy.CreatedBy != "usr_admin" {
		t.Fatalf("unexpected created quota policy: %+v", policy)
	}

	maxGPU := int64(1)
	if err := UpdateComputeQuotaPolicy(context.Background(), sqlDB, SaveComputeQuotaPolicyRequest{
		ID:          "quota_1",
		Name:        "Updated quota",
		Description: "updated",
		SubjectType: "user",
		SubjectID:   "usr_1",
		ScopeType:   "pool",
		PoolID:      "pool_1",
		MaxGPUCount: &maxGPU,
		Status:      "disabled",
		NowMillis:   2000,
	}); err != nil {
		t.Fatalf("update quota policy: %v", err)
	}
	policy, err = GetComputeQuotaPolicy(sqlDB, "quota_1")
	if err != nil {
		t.Fatalf("get updated quota policy: %v", err)
	}
	if policy.Name != "Updated quota" || policy.ScopeType != "pool" || policy.QueueID != "" || policy.PoolID != "pool_1" || policy.MaxGPUCount == nil || *policy.MaxGPUCount != 1 || policy.UpdatedAt != 2000 {
		t.Fatalf("unexpected updated quota policy: %+v", policy)
	}

	if err := SoftDeleteComputeQuotaPolicy(context.Background(), sqlDB, "quota_1", 3000); err != nil {
		t.Fatalf("soft delete quota policy: %v", err)
	}
	assertComputeTableCount(t, sqlDB, "compute_quota_policies", "id", "quota_1", 1)
	if _, err := GetComputeQuotaPolicy(sqlDB, "quota_1"); err == nil {
		t.Fatalf("expected soft deleted quota policy to be hidden")
	}
}

func newComputePoolNodeManagementTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE compute_pool_nodes (
  pool_id TEXT NOT NULL,
  node_id TEXT NOT NULL UNIQUE,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (pool_id, node_id)
)`); err != nil {
		t.Fatalf("create compute pool nodes table: %v", err)
	}
	return sqlDB
}

func newComputePoolManagementTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE compute_pools (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  pool_type TEXT NOT NULL DEFAULT 'mixed',
  status TEXT NOT NULL DEFAULT 'active',
  max_active_tasks INTEGER,
  labels_json TEXT NOT NULL DEFAULT '{}',
  schedulable INTEGER NOT NULL DEFAULT 1,
  maintenance_enabled INTEGER NOT NULL DEFAULT 0,
  maintenance_starts_at TEXT,
  maintenance_ends_at TEXT,
  allowed_task_types_json TEXT NOT NULL DEFAULT '[]',
  default_queue_id TEXT,
  admission_rules_json TEXT NOT NULL DEFAULT '{}',
  resource_mapping_json TEXT NOT NULL DEFAULT '{}',
  created_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create compute pool management table: %v", err)
	}
	return sqlDB
}

func newComputeQuotaManagementTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE compute_quota_policies (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  subject_type TEXT NOT NULL,
  subject_id TEXT NOT NULL,
  scope_type TEXT NOT NULL,
  queue_id TEXT,
  pool_id TEXT,
  max_active_tasks INTEGER,
  max_queued_tasks INTEGER,
  max_gpu_count INTEGER,
  max_npu_count INTEGER,
  max_cpu_milli INTEGER,
  max_memory_bytes INTEGER,
  status TEXT NOT NULL,
  created_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  deleted_at INTEGER
)`); err != nil {
		t.Fatalf("create compute quota table: %v", err)
	}
	return sqlDB
}

func newComputeTaskStartManagementTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE compute_tasks (
			id TEXT PRIMARY KEY,
			status TEXT NOT NULL,
			node_id TEXT,
			progress_percent INTEGER NOT NULL DEFAULT 0,
			current_step TEXT,
			schedule_result_json TEXT NOT NULL DEFAULT '{}',
			external_job_id TEXT,
			error_code TEXT,
			error_message TEXT,
			updated_at INTEGER NOT NULL DEFAULT 0,
			scheduled_at INTEGER,
			started_at INTEGER,
			finished_at INTEGER
		)`,
		`CREATE TABLE compute_task_reservations (
			id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL,
			run_id TEXT,
			node_id TEXT NOT NULL,
			status TEXT NOT NULL,
			cpu_milli INTEGER NOT NULL DEFAULT 0,
			memory_bytes INTEGER NOT NULL DEFAULT 0,
			gpu_count INTEGER NOT NULL DEFAULT 0,
			npu_count INTEGER NOT NULL DEFAULT 0,
			reason TEXT,
			reserved_at INTEGER NOT NULL,
			released_at INTEGER,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
		`CREATE TABLE compute_task_runs (
			id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL,
			attempt INTEGER NOT NULL,
			status TEXT NOT NULL,
			runner_type TEXT NOT NULL,
			external_job_id TEXT,
			node_id TEXT,
			started_at INTEGER,
			finished_at INTEGER,
			result_json TEXT NOT NULL DEFAULT '{}',
			error_code TEXT,
			error_message TEXT,
			created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE compute_task_events (
			id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL,
			run_id TEXT,
			severity TEXT NOT NULL,
			reason TEXT NOT NULL,
			message TEXT NOT NULL,
			payload_json TEXT NOT NULL DEFAULT '{}',
			created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE compute_task_logs (
			id TEXT PRIMARY KEY,
			task_id TEXT NOT NULL,
			run_id TEXT,
			source TEXT NOT NULL,
			message TEXT NOT NULL,
			created_at INTEGER NOT NULL
		)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create compute task start table: %v", err)
		}
	}
	return sqlDB
}

func newSchedulerPolicyStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE platform_settings (
  key TEXT PRIMARY KEY,
  value_json TEXT NOT NULL,
  updated_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create platform settings table: %v", err)
	}
	return sqlDB
}

func newComputeQueueManagementTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE compute_queues (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  priority INTEGER NOT NULL DEFAULT 50,
  max_active_tasks INTEGER NOT NULL DEFAULT 0,
  compute_pool_id TEXT,
  is_default INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create compute queue management table: %v", err)
	}
	return sqlDB
}

func seedQueuedComputeTask(t *testing.T, sqlDB *sql.DB, taskID string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_tasks (id, status, progress_percent, current_step, schedule_result_json, updated_at) VALUES (?, 'queued', 0, 'queued', '{}', 1000)`, taskID); err != nil {
		t.Fatalf("seed queued compute task: %v", err)
	}
}

func assertPoolNodeAbsent(t *testing.T, sqlDB *sql.DB, poolID, nodeID string) {
	t.Helper()
	var got int64
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM compute_pool_nodes WHERE pool_id = ? AND node_id = ?`, poolID, nodeID).Scan(&got); err != nil {
		t.Fatalf("count pool node: %v", err)
	}
	if got != 0 {
		t.Fatalf("pool node count=%d, want 0 for pool_id=%q node_id=%q", got, poolID, nodeID)
	}
}

func assertPoolNodeCreatedAt(t *testing.T, sqlDB *sql.DB, poolID, nodeID string, want int64) {
	t.Helper()
	var got int64
	if err := sqlDB.QueryRow(`SELECT created_at FROM compute_pool_nodes WHERE pool_id = ? AND node_id = ?`, poolID, nodeID).Scan(&got); err != nil {
		t.Fatalf("query pool node: %v", err)
	}
	if got != want {
		t.Fatalf("pool node created_at=%d, want %d", got, want)
	}
}

func assertComputeTableCount(t *testing.T, sqlDB *sql.DB, table, column, value string, want int64) {
	t.Helper()
	var got int64
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM `+table+` WHERE `+column+` = ?`, value).Scan(&got); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	if got != want {
		t.Fatalf("%s count=%d, want %d", table, got, want)
	}
}
