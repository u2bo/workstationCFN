package compute

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestQuotaReaderListAndDetailAssembleUsageScopeNamesAndBlockedTasks(t *testing.T) {
	sqlDB := newQuotaReaderTestDB(t)
	seedQuotaReaderPool(t, sqlDB, "pool_1", "Pool One")
	seedQuotaReaderQueue(t, sqlDB, "queue_1", "Queue One")
	seedQuotaReaderQuota(t, sqlDB)
	seedQuotaReaderBlockedTask(t, sqlDB)

	reader := QuotaReader{
		DB: sqlDB,
		ResolveSubjectName: func(context.Context, string) (string, error) {
			return "Quota User", nil
		},
		TaskResponse: func(row ComputeTaskRecord) map[string]any {
			return map[string]any{"id": row.ID, "status": row.Status}
		},
	}

	list, err := reader.List(context.Background())
	if err != nil {
		t.Fatalf("list quotas: %v", err)
	}
	items := list["items"].([]map[string]any)
	summary := list["summary"].(map[string]any)
	if len(items) != 1 {
		t.Fatalf("expected 1 quota item, got %+v", list)
	}
	if summary["total"] != int64(1) || summary["active"] != int64(1) {
		t.Fatalf("unexpected quota summary: %+v", summary)
	}
	if items[0]["subject_name"] != "Quota User" || items[0]["queue_name"] != "Queue One" || items[0]["pool_name"] != "Pool One" {
		t.Fatalf("unexpected list item names: %+v", items[0])
	}
	if items[0]["usage"].(map[string]any)["queued_tasks"] != int64(1) {
		t.Fatalf("unexpected usage map: %+v", items[0]["usage"])
	}

	detail, err := reader.Detail(context.Background(), "quota_1")
	if err != nil {
		t.Fatalf("quota detail: %v", err)
	}
	blocked := detail["blocked_tasks"].([]map[string]any)
	if len(blocked) != 1 || blocked[0]["id"] != "task_blocked" || blocked[0]["blocked_by"] != "QUOTA_GPU_LIMIT" {
		t.Fatalf("unexpected blocked tasks: %+v", blocked)
	}
}

func TestQuotaReaderAddsWarningWhenSubjectLookupFails(t *testing.T) {
	sqlDB := newQuotaReaderTestDB(t)
	seedQuotaReaderQuota(t, sqlDB)

	reader := QuotaReader{
		DB: sqlDB,
		ResolveSubjectName: func(context.Context, string) (string, error) {
			return "", sql.ErrNoRows
		},
	}

	detail, err := reader.Detail(context.Background(), "quota_1")
	if err != nil {
		t.Fatalf("quota detail: %v", err)
	}
	if detail["warning"] != "quota subject user lookup failed" {
		t.Fatalf("unexpected warning: %+v", detail)
	}
}

func newQuotaReaderTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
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
		`CREATE TABLE compute_queues (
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
)`,
		`CREATE TABLE compute_pools (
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
)`,
		`CREATE TABLE compute_tasks (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  template_id TEXT NOT NULL,
  task_type TEXT NOT NULL,
  node_id TEXT,
  status TEXT NOT NULL,
  priority INTEGER NOT NULL,
  image TEXT NOT NULL,
  command_json TEXT NOT NULL,
  env_json TEXT NOT NULL,
  parameters_json TEXT NOT NULL,
  resource_request_json TEXT NOT NULL,
  schedule_result_json TEXT NOT NULL,
  runner_type TEXT NOT NULL,
  external_job_id TEXT,
  progress_percent INTEGER NOT NULL DEFAULT 0,
  current_step TEXT,
  error_code TEXT,
  error_message TEXT,
  created_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  queued_at INTEGER,
  scheduled_at INTEGER,
  started_at INTEGER,
  finished_at INTEGER,
  deleted_at INTEGER,
  pool_id TEXT,
  scheduling_mode TEXT NOT NULL DEFAULT 'node',
  queue_id TEXT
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
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create quota reader table: %v", err)
		}
	}
	return sqlDB
}

func seedQuotaReaderQuota(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_quota_policies (
id, name, description, subject_type, subject_id, scope_type, queue_id, pool_id,
max_active_tasks, max_queued_tasks, max_gpu_count, status, created_by, created_at, updated_at
) VALUES (
'quota_1', 'Quota One', 'desc', 'user', 'usr_1', 'queue', 'queue_1', 'pool_1',
2, 5, 1, 'active', 'usr_admin', 1000, 1000
)`); err != nil {
		t.Fatalf("seed quota policy: %v", err)
	}
}

func seedQuotaReaderQueue(t *testing.T, sqlDB *sql.DB, queueID, name string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_queues (id, name, status, created_at, updated_at) VALUES (?, ?, 'active', 1000, 1000)`, queueID, name); err != nil {
		t.Fatalf("seed queue: %v", err)
	}
}

func seedQuotaReaderPool(t *testing.T, sqlDB *sql.DB, poolID, name string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_pools (id, name, status, created_at, updated_at) VALUES (?, ?, 'active', 1000, 1000)`, poolID, name); err != nil {
		t.Fatalf("seed pool: %v", err)
	}
}

func seedQuotaReaderBlockedTask(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_tasks (
id, name, template_id, task_type, node_id, status, priority, image, command_json, env_json,
parameters_json, resource_request_json, schedule_result_json, runner_type, progress_percent,
error_code, created_by, created_at, updated_at, pool_id, scheduling_mode, queue_id
) VALUES (
'task_blocked', 'task blocked', 'tmpl_1', 'embedding_batch', NULL, 'queued', 50, 'image', '[]', '{}',
'{}', '{}', '{}', 'k3s_job', 0, 'QUOTA_GPU_LIMIT', 'usr_1', 1000, 2000, 'pool_1', 'queue', 'queue_1'
)`); err != nil {
		t.Fatalf("seed blocked task: %v", err)
	}
}
