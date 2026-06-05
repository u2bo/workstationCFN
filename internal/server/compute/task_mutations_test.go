package compute

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	_ "modernc.org/sqlite"
)

type taskMutationRunnerStub struct {
	cancelResult RunnerResult
	cancelCalls  int
	lastCanceled string
}

func (r *taskMutationRunnerStub) RunnerType() string {
	return "stub"
}

func (r *taskMutationRunnerStub) Submit(context.Context, RunSpec) RunnerResult {
	return RunnerResult{}
}

func (r *taskMutationRunnerStub) Refresh(context.Context, string) RunnerResult {
	return RunnerResult{}
}

func (r *taskMutationRunnerStub) Run(context.Context, RunSpec) RunnerResult {
	return RunnerResult{}
}

func (r *taskMutationRunnerStub) Cancel(_ context.Context, externalJobID string) RunnerResult {
	r.cancelCalls++
	r.lastCanceled = externalJobID
	if r.cancelResult.ExternalJobID == "" {
		r.cancelResult.ExternalJobID = externalJobID
	}
	return r.cancelResult
}

func TestTaskMutationsRetryTaskUpdatesParametersAndQueuesTask(t *testing.T) {
	sqlDB := newComputeTaskMutationTestDB(t)
	seedTaskMutationTask(t, sqlDB, mutationTaskSeed{
		ID:             "task_retry",
		Status:         "failed",
		ParametersJSON: `{"simulate_failure":true,"batch_size":8}`,
	})

	mutations := TaskMutations{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 5000 },
		NewID: func(prefix string) string {
			return prefix + "_1"
		},
	}

	err := mutations.RetryTask(context.Background(), "task_retry", TaskRetryRequest{
		Parameters: map[string]any{
			"simulate_failure": false,
		},
	})
	if err != nil {
		t.Fatalf("retry task: %v", err)
	}

	row, err := GetComputeTask(sqlDB, "task_retry")
	if err != nil {
		t.Fatalf("get retried task: %v", err)
	}
	if row.Status != "queued" || row.CurrentStep != "queued for retry" || row.ErrorCode != "" || row.ErrorMessage != "" {
		t.Fatalf("unexpected retried task state: %+v", row)
	}
	if row.ParametersJSON != `{"batch_size":8,"simulate_failure":false}` {
		t.Fatalf("unexpected retried parameters json: %s", row.ParametersJSON)
	}
	events, err := ListComputeTaskEvents(sqlDB, "task_retry")
	if err != nil {
		t.Fatalf("list retry events: %v", err)
	}
	if len(events) != 1 || events[0].Reason != "retry" || events[0].Severity != "info" {
		t.Fatalf("unexpected retry events: %+v", events)
	}
}

func TestTaskMutationsRetryTaskRejectsActiveTask(t *testing.T) {
	sqlDB := newComputeTaskMutationTestDB(t)
	seedTaskMutationTask(t, sqlDB, mutationTaskSeed{
		ID:             "task_running",
		Status:         "running",
		ParametersJSON: `{"simulate_failure":true}`,
	})

	mutations := TaskMutations{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 5000 },
		NewID: func(prefix string) string {
			return prefix + "_1"
		},
	}

	err := mutations.RetryTask(context.Background(), "task_running", TaskRetryRequest{})
	if err == nil {
		t.Fatalf("expected retry active task to fail")
	}
	var validationErr RequestValidationError
	if !errors.As(err, &validationErr) || validationErr.Code != "TASK_RUNNING" {
		t.Fatalf("expected TASK_RUNNING validation error, got %v", err)
	}
}

func TestTaskMutationsCancelTaskCancelsRunnerRunAndReleasesReservations(t *testing.T) {
	sqlDB := newComputeTaskMutationTestDB(t)
	seedTaskMutationTask(t, sqlDB, mutationTaskSeed{
		ID:             "task_cancel",
		Status:         "running",
		ExternalJobID:  "job_123",
		ParametersJSON: `{"model":"bge-m3"}`,
		ScheduledAt:    int64Ptr(2000),
		StartedAt:      int64Ptr(2500),
	})
	seedTaskMutationRun(t, sqlDB, mutationRunSeed{
		ID:            "run_active",
		TaskID:        "task_cancel",
		Attempt:       1,
		Status:        "running",
		RunnerType:    "k3s_job",
		ExternalJobID: "job_123",
		NodeID:        "node_1",
		StartedAt:     int64Ptr(2500),
	})
	seedTaskMutationReservation(t, sqlDB, mutationReservationSeed{
		ID:         "res_active",
		TaskID:     "task_cancel",
		RunID:      "run_active",
		NodeID:     "node_1",
		Status:     "active",
		ReservedAt: 2500,
		CreatedAt:  2500,
		UpdatedAt:  2500,
	})

	runner := &taskMutationRunnerStub{
		cancelResult: RunnerResult{
			OK:            true,
			ExternalJobID: "job_123",
			Logs:          []string{"cancel requested", "job terminated"},
			Result:        map[string]any{"canceled": true},
		},
	}
	idSeq := 0
	mutations := TaskMutations{
		DB:     sqlDB,
		Runner: runner,
		Now:    func(context.Context) int64 { return 9000 },
		NewID: func(prefix string) string {
			idSeq++
			return fmt.Sprintf("%s_%d", prefix, idSeq)
		},
	}

	err := mutations.CancelTask(context.Background(), "task_cancel")
	if err != nil {
		t.Fatalf("cancel task: %v", err)
	}
	if runner.cancelCalls != 1 || runner.lastCanceled != "job_123" {
		t.Fatalf("unexpected runner cancel calls=%d last=%q", runner.cancelCalls, runner.lastCanceled)
	}

	task, err := GetComputeTask(sqlDB, "task_cancel")
	if err != nil {
		t.Fatalf("get canceled task: %v", err)
	}
	if task.Status != "canceled" || task.ErrorCode != "CANCELED" || task.FinishedAt == nil || *task.FinishedAt != 9000 {
		t.Fatalf("unexpected canceled task: %+v", task)
	}

	runs, err := ListComputeTaskRuns(sqlDB, "task_cancel")
	if err != nil {
		t.Fatalf("list canceled runs: %v", err)
	}
	if len(runs) != 1 || runs[0].Status != "canceled" || runs[0].FinishedAt == nil || *runs[0].FinishedAt != 9000 {
		t.Fatalf("unexpected canceled runs: %+v", runs)
	}

	reservations, err := ListComputeTaskReservations(sqlDB, "task_cancel")
	if err != nil {
		t.Fatalf("list canceled reservations: %v", err)
	}
	if len(reservations) != 1 || reservations[0].Status != "released" || reservations[0].Reason != "canceled" {
		t.Fatalf("unexpected canceled reservations: %+v", reservations)
	}

	logs, err := ListComputeTaskLogs(sqlDB, "task_cancel", 10)
	if err != nil {
		t.Fatalf("list cancel logs: %v", err)
	}
	if len(logs) != 2 {
		t.Fatalf("expected 2 cancel logs, got %+v", logs)
	}

	events, err := ListComputeTaskEvents(sqlDB, "task_cancel")
	if err != nil {
		t.Fatalf("list cancel events: %v", err)
	}
	if len(events) != 1 || events[0].Reason != "canceled" || events[0].Severity != "warning" {
		t.Fatalf("unexpected cancel events: %+v", events)
	}
}

func TestTaskMutationsCancelTaskRejectsFinishedTask(t *testing.T) {
	sqlDB := newComputeTaskMutationTestDB(t)
	seedTaskMutationTask(t, sqlDB, mutationTaskSeed{
		ID:             "task_done",
		Status:         "succeeded",
		ParametersJSON: `{"model":"bge-m3"}`,
	})

	mutations := TaskMutations{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 9000 },
		NewID: func(prefix string) string {
			return prefix + "_1"
		},
	}

	err := mutations.CancelTask(context.Background(), "task_done")
	if err == nil {
		t.Fatalf("expected cancel finished task to fail")
	}
	var validationErr RequestValidationError
	if !errors.As(err, &validationErr) || validationErr.Code != "TASK_FINISHED" {
		t.Fatalf("expected TASK_FINISHED validation error, got %v", err)
	}
}

func TestNewTaskMutationsUsesProvidedConfig(t *testing.T) {
	sqlDB := newComputeTaskMutationTestDB(t)
	runner := &taskMutationRunnerStub{}
	mutations := NewTaskMutations(TaskMutationsConfig{
		DB:     sqlDB,
		Runner: runner,
		Now:    func(context.Context) int64 { return 42 },
		NewID:  func(prefix string) string { return prefix + "_x" },
	})

	if mutations.DB != sqlDB {
		t.Fatalf("db not propagated")
	}
	if mutations.Runner != runner {
		t.Fatalf("runner not propagated")
	}
	if got := mutations.now(context.Background()); got != 42 {
		t.Fatalf("now=%d, want 42", got)
	}
	if got := mutations.nextID("abc"); got != "abc_x" {
		t.Fatalf("nextID=%q, want abc_x", got)
	}
}

type mutationTaskSeed struct {
	ID             string
	Status         string
	ParametersJSON string
	ExternalJobID  string
	ScheduledAt    *int64
	StartedAt      *int64
	FinishedAt     *int64
}

type mutationRunSeed struct {
	ID            string
	TaskID        string
	Attempt       int64
	Status        string
	RunnerType    string
	ExternalJobID string
	NodeID        string
	StartedAt     *int64
	FinishedAt    *int64
}

type mutationReservationSeed struct {
	ID         string
	TaskID     string
	RunID      string
	NodeID     string
	Status     string
	ReservedAt int64
	CreatedAt  int64
	UpdatedAt  int64
}

func newComputeTaskMutationTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE compute_tasks (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL DEFAULT '',
			template_id TEXT NOT NULL DEFAULT '',
			task_type TEXT NOT NULL DEFAULT '',
			node_id TEXT,
			status TEXT NOT NULL,
			priority INTEGER NOT NULL DEFAULT 50,
			image TEXT NOT NULL DEFAULT '',
			command_json TEXT NOT NULL DEFAULT '[]',
			env_json TEXT NOT NULL DEFAULT '{}',
			parameters_json TEXT NOT NULL DEFAULT '{}',
			resource_request_json TEXT NOT NULL DEFAULT '{}',
			schedule_result_json TEXT NOT NULL DEFAULT '{}',
			runner_type TEXT NOT NULL DEFAULT 'k3s_job',
			external_job_id TEXT,
			progress_percent INTEGER NOT NULL DEFAULT 0,
			current_step TEXT,
			error_code TEXT,
			error_message TEXT,
			created_by TEXT,
			created_at INTEGER NOT NULL DEFAULT 1000,
			updated_at INTEGER NOT NULL DEFAULT 1000,
			queued_at INTEGER,
			scheduled_at INTEGER,
			started_at INTEGER,
			finished_at INTEGER,
			deleted_at INTEGER,
			pool_id TEXT,
			scheduling_mode TEXT NOT NULL DEFAULT 'manual',
			queue_id TEXT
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
			t.Fatalf("create task mutation table: %v", err)
		}
	}
	return sqlDB
}

func seedTaskMutationTask(t *testing.T, sqlDB *sql.DB, seed mutationTaskSeed) {
	t.Helper()
	if _, err := sqlDB.Exec(`
INSERT INTO compute_tasks (
	id, name, template_id, task_type, node_id, status, image,
	parameters_json, resource_request_json, schedule_result_json, runner_type,
	external_job_id, progress_percent, current_step, error_code, error_message,
	created_at, updated_at, queued_at, scheduled_at, started_at, finished_at
) VALUES (?, 'task', 'tmpl', 'embedding_batch', 'node_1', ?, 'image:latest', ?, '{}', '{}', 'k3s_job', ?, 40, 'running', 'OLD', 'old message', 1000, 1000, 1000, ?, ?, ?)`,
		seed.ID,
		seed.Status,
		seed.ParametersJSON,
		sqlNullableString(seed.ExternalJobID),
		sqlNullableIntPtr(seed.ScheduledAt),
		sqlNullableIntPtr(seed.StartedAt),
		sqlNullableIntPtr(seed.FinishedAt),
	); err != nil {
		t.Fatalf("seed task mutation task: %v", err)
	}
}

func seedTaskMutationRun(t *testing.T, sqlDB *sql.DB, seed mutationRunSeed) {
	t.Helper()
	if _, err := sqlDB.Exec(`
INSERT INTO compute_task_runs (
	id, task_id, attempt, status, runner_type, external_job_id, node_id,
	started_at, finished_at, result_json, error_code, error_message, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, '{}', NULL, NULL, 2000)`,
		seed.ID,
		seed.TaskID,
		seed.Attempt,
		seed.Status,
		seed.RunnerType,
		sqlNullableString(seed.ExternalJobID),
		sqlNullableString(seed.NodeID),
		sqlNullableIntPtr(seed.StartedAt),
		sqlNullableIntPtr(seed.FinishedAt),
	); err != nil {
		t.Fatalf("seed task mutation run: %v", err)
	}
}

func seedTaskMutationReservation(t *testing.T, sqlDB *sql.DB, seed mutationReservationSeed) {
	t.Helper()
	if _, err := sqlDB.Exec(`
INSERT INTO compute_task_reservations (
	id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count,
	reason, reserved_at, released_at, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, 2000, 4096, 1, 0, NULL, ?, NULL, ?, ?)`,
		seed.ID,
		seed.TaskID,
		sqlNullableString(seed.RunID),
		seed.NodeID,
		seed.Status,
		seed.ReservedAt,
		seed.CreatedAt,
		seed.UpdatedAt,
	); err != nil {
		t.Fatalf("seed task mutation reservation: %v", err)
	}
}
