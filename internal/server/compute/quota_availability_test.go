package compute

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestQuotaAvailabilityCheckPassesWhenTaskCreatorMissing(t *testing.T) {
	checker := QuotaAvailability{
		DB: sqlMustOpenAvailabilityDB(t),
	}

	result, err := checker.CheckTask(context.Background(), ComputeTaskRecord{}, ResourceRequest{}, "", "")
	if err != nil {
		t.Fatalf("check quota availability: %v", err)
	}
	if !result.Available || result.Blocked || !boolValue(result.Details["quota_subject_missing"]) {
		t.Fatalf("unexpected missing-subject result: %+v", result)
	}
}

func TestQuotaAvailabilityCheckEvaluatesWaitingAndBlockedStates(t *testing.T) {
	sqlDB := sqlMustOpenAvailabilityDB(t)
	seedQuotaAvailabilityTables(t, sqlDB)

	checker := QuotaAvailability{
		DB: sqlDB,
		ResolveSubjectName: func(context.Context, string) (string, error) {
			return "Quota User", nil
		},
	}

	waiting, err := checker.CheckTask(context.Background(), ComputeTaskRecord{
		ID:        "task_waiting",
		Status:    "queued",
		CreatedBy: "usr_1",
	}, ResourceRequest{GPUCount: 1}, "queue_1", "")
	if err != nil {
		t.Fatalf("check waiting quota: %v", err)
	}
	if waiting.Available || waiting.Blocked || waiting.Code != "QUOTA_GPU_LIMIT" || waiting.Reason != "user gpu quota reached" {
		t.Fatalf("unexpected waiting result: %+v", waiting)
	}
	if stringValue(waiting.Details["subject_name"]) != "Quota User" {
		t.Fatalf("expected subject name in details, got %+v", waiting.Details)
	}

	blocked, err := checker.CheckTask(context.Background(), ComputeTaskRecord{
		ID:        "task_blocked",
		Status:    "queued",
		CreatedBy: "usr_1",
	}, ResourceRequest{GPUCount: 2}, "queue_1", "")
	if err != nil {
		t.Fatalf("check blocked quota: %v", err)
	}
	if blocked.Available || !blocked.Blocked || blocked.Code != "QUOTA_GPU_LIMIT" || blocked.Reason != "task request exceeds gpu quota" {
		t.Fatalf("unexpected blocked result: %+v", blocked)
	}
}

func sqlMustOpenAvailabilityDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return sqlDB
}

func seedQuotaAvailabilityTables(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	stmts := []string{
		`CREATE TABLE compute_quota_policies (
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
		)`,
		`CREATE TABLE compute_tasks (
		  id TEXT PRIMARY KEY,
		  created_by TEXT,
		  status TEXT NOT NULL,
		  queue_id TEXT,
		  pool_id TEXT,
		  deleted_at INTEGER
		)`,
		`CREATE TABLE compute_task_reservations (
		  id TEXT PRIMARY KEY,
		  task_id TEXT NOT NULL,
		  status TEXT NOT NULL,
		  cpu_milli INTEGER NOT NULL DEFAULT 0,
		  memory_bytes INTEGER NOT NULL DEFAULT 0,
		  gpu_count INTEGER NOT NULL DEFAULT 0,
		  npu_count INTEGER NOT NULL DEFAULT 0
		)`,
		`INSERT INTO compute_quota_policies (
		  id, name, description, subject_type, subject_id, scope_type, queue_id, pool_id,
		  max_gpu_count, status, created_at, updated_at
		) VALUES ('quota_gpu', 'GPU quota', '', 'user', 'usr_1', 'queue', 'queue_1', NULL, 1, 'active', 1000, 1000)`,
		`INSERT INTO compute_tasks (id, created_by, status, queue_id, pool_id, deleted_at) VALUES ('task_running', 'usr_1', 'running', 'queue_1', NULL, NULL)`,
		`INSERT INTO compute_task_reservations (id, task_id, status, gpu_count) VALUES ('reservation_1', 'task_running', 'active', 1)`,
		`INSERT INTO compute_tasks (id, created_by, status, queue_id, pool_id, deleted_at) VALUES ('task_waiting', 'usr_1', 'queued', 'queue_1', NULL, NULL)`,
		`INSERT INTO compute_tasks (id, created_by, status, queue_id, pool_id, deleted_at) VALUES ('task_blocked', 'usr_1', 'queued', 'queue_1', NULL, NULL)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed quota availability table: %v", err)
		}
	}
}
