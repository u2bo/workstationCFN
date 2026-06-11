package compute

import (
	"database/sql"
	"testing"
)

func TestETAEstimatorReturnsNotApplicableForTerminalTasks(t *testing.T) {
	sqlDB := newETAEstimatorTestDB(t)
	row := etaTaskRecord("task_done", "succeeded", 1_000)

	got := ETAEstimator{DB: sqlDB, NowMillis: func() int64 { return 10_000 }}.Estimate(row)

	if got.Status != ETAStatusNotApplicable {
		t.Fatalf("ETA status=%q, want %q", got.Status, ETAStatusNotApplicable)
	}
}

func TestETAEstimatorReturnsBlockedWhenScheduleResultHasBlockingReason(t *testing.T) {
	sqlDB := newETAEstimatorTestDB(t)
	row := etaTaskRecord("task_blocked", "blocked", 1_000)
	row.ScheduleResultJSON = `{"quota":{"blocked_by":"QUOTA_GPU_LIMIT"}}`

	got := ETAEstimator{DB: sqlDB, NowMillis: func() int64 { return 10_000 }}.Estimate(row)

	if got.Status != ETAStatusBlocked {
		t.Fatalf("ETA status=%q, want %q", got.Status, ETAStatusBlocked)
	}
	if got.BlockingReason != "QUOTA_GPU_LIMIT" {
		t.Fatalf("blocking reason=%q, want QUOTA_GPU_LIMIT", got.BlockingReason)
	}
}

func TestETAEstimatorReturnsInsufficientDataWithoutHistory(t *testing.T) {
	sqlDB := newETAEstimatorTestDB(t)
	insertETAQueue(t, sqlDB, "queue_1", 1)
	row := etaTaskRecord("task_queued", "queued", 1_000)

	got := ETAEstimator{DB: sqlDB, NowMillis: func() int64 { return 10_000 }}.Estimate(row)

	if got.Status != ETAStatusInsufficientData {
		t.Fatalf("ETA status=%q, want %q", got.Status, ETAStatusInsufficientData)
	}
}

func TestETAEstimatorEstimatesRangeFromHistoricalDurations(t *testing.T) {
	sqlDB := newETAEstimatorTestDB(t)
	insertETAQueue(t, sqlDB, "queue_1", 2)
	insertETATask(t, sqlDB, "ahead_1", "queued", 1_000, 1_000, nil, nil)
	insertETATask(t, sqlDB, "ahead_2", "queued", 2_000, 2_000, nil, nil)
	insertETATask(t, sqlDB, "history_1", "succeeded", 3_000, 0, etaInt64Ptr(10_000), etaInt64Ptr(610_000))
	insertETATask(t, sqlDB, "history_2", "succeeded", 4_000, 0, etaInt64Ptr(10_000), etaInt64Ptr(1_210_000))
	insertETATask(t, sqlDB, "history_3", "succeeded", 5_000, 0, etaInt64Ptr(10_000), etaInt64Ptr(1_810_000))
	row := etaTaskRecord("task_queued", "queued", 6_000)
	queuedAt := int64(6_000)
	row.QueuedAt = &queuedAt

	got := ETAEstimator{DB: sqlDB, NowMillis: func() int64 { return 10_000 }}.Estimate(row)

	if got.Status != ETAStatusEstimated {
		t.Fatalf("ETA status=%q, want %q: %+v", got.Status, ETAStatusEstimated, got)
	}
	if got.QueuePosition == nil || *got.QueuePosition != 3 {
		t.Fatalf("queue position=%v, want 3", got.QueuePosition)
	}
	if got.EstimatedWaitSecondsMin == nil || *got.EstimatedWaitSecondsMin != 1200 {
		t.Fatalf("min wait=%v, want 1200", got.EstimatedWaitSecondsMin)
	}
	if got.EstimatedWaitSecondsMax == nil || *got.EstimatedWaitSecondsMax != 1800 {
		t.Fatalf("max wait=%v, want 1800", got.EstimatedWaitSecondsMax)
	}
	if got.Confidence != "high" {
		t.Fatalf("confidence=%q, want high", got.Confidence)
	}
	if len(got.Basis) == 0 {
		t.Fatalf("basis should explain estimate: %+v", got)
	}
}

func TestETAEstimatorEstimatesQueueConcurrencyWaitInsteadOfBlocking(t *testing.T) {
	sqlDB := newETAEstimatorTestDB(t)
	insertETAQueue(t, sqlDB, "queue_1", 1)
	insertETATask(t, sqlDB, "ahead_1", "queued", 1_000, 1_000, nil, nil)
	insertETATask(t, sqlDB, "history_1", "succeeded", 3_000, 0, etaInt64Ptr(10_000), etaInt64Ptr(70_000))
	row := etaTaskRecord("task_queued", "queued", 6_000)
	row.ScheduleResultJSON = `{"governance":{"blocked_by":"QUEUE_CONCURRENCY_LIMIT"}}`

	got := ETAEstimator{DB: sqlDB, NowMillis: func() int64 { return 10_000 }}.Estimate(row)

	if got.Status != ETAStatusEstimated {
		t.Fatalf("ETA status=%q, want %q for queue concurrency wait: %+v", got.Status, ETAStatusEstimated, got)
	}
	if got.BlockingReason != "" {
		t.Fatalf("blocking reason=%q, want empty", got.BlockingReason)
	}
}

func TestETAEstimatorCountsActiveTasksAsCurrentWave(t *testing.T) {
	sqlDB := newETAEstimatorTestDB(t)
	insertETAQueue(t, sqlDB, "queue_1", 1)
	insertETATask(t, sqlDB, "active_1", "running", 1_000, 0, etaInt64Ptr(1_000), nil)
	insertETATask(t, sqlDB, "history_1", "succeeded", 3_000, 0, etaInt64Ptr(10_000), etaInt64Ptr(70_000))
	row := etaTaskRecord("task_queued", "queued", 6_000)

	got := ETAEstimator{DB: sqlDB, NowMillis: func() int64 { return 10_000 }}.Estimate(row)

	if got.Status != ETAStatusEstimated {
		t.Fatalf("ETA status=%q, want %q: %+v", got.Status, ETAStatusEstimated, got)
	}
	if got.EstimatedWaitSecondsMin == nil || *got.EstimatedWaitSecondsMin != 60 {
		t.Fatalf("min wait=%v, want 60 because active task occupies concurrency", got.EstimatedWaitSecondsMin)
	}
	if got.EstimatedWaitSecondsMax == nil || *got.EstimatedWaitSecondsMax != 60 {
		t.Fatalf("max wait=%v, want 60 because active task occupies concurrency", got.EstimatedWaitSecondsMax)
	}
}

func newETAEstimatorTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB := newComputeTaskReadStoreTestDB(t)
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
		t.Fatalf("create compute queue table: %v", err)
	}
	return sqlDB
}

func insertETAQueue(t *testing.T, sqlDB *sql.DB, id string, maxActiveTasks int64) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_queues (id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at) VALUES (?, ?, '', 'active', 50, ?, NULL, 0, 1000, 1000)`, id, id, maxActiveTasks); err != nil {
		t.Fatalf("insert ETA queue: %v", err)
	}
}

func insertETATask(t *testing.T, sqlDB *sql.DB, id, status string, createdAt, queuedAt int64, startedAt, finishedAt *int64) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_tasks (
  id, name, template_id, task_type, node_id, status, priority, image, command_json,
  env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
  progress_percent, current_step, created_by, created_at, updated_at, queued_at,
  started_at, finished_at, pool_id, scheduling_mode, queue_id
) VALUES (?, ?, 'tmpl_1', 'llm_batch', NULL, ?, 50, 'image', '[]', '{}', '{}', '{}', '{}', 'k3s_job', 0, '', 'usr_admin', ?, ?, ?, ?, ?, 'pool_1', 'pool', 'queue_1')`,
		id, id, status, createdAt, createdAt, queuedAt, startedAt, finishedAt); err != nil {
		t.Fatalf("insert ETA task %s: %v", id, err)
	}
}

func etaTaskRecord(id, status string, createdAt int64) ComputeTaskRecord {
	queuedAt := createdAt
	return ComputeTaskRecord{
		ID:                  id,
		Name:                id,
		TemplateID:          "tmpl_1",
		TaskType:            "llm_batch",
		Status:              status,
		Priority:            50,
		Image:               "image",
		CommandJSON:         "[]",
		EnvJSON:             "{}",
		ParametersJSON:      "{}",
		ResourceRequestJSON: "{}",
		ScheduleResultJSON:  "{}",
		RunnerType:          "k3s_job",
		CreatedBy:           "usr_admin",
		CreatedAt:           createdAt,
		UpdatedAt:           createdAt,
		QueuedAt:            &queuedAt,
		PoolID:              "pool_1",
		SchedulingMode:      "pool",
		QueueID:             "queue_1",
	}
}

func etaInt64Ptr(value int64) *int64 {
	return &value
}
