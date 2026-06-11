package compute

import (
	"context"
	"testing"
)

func TestTaskReadFromRecordBuildsTaskSummaryAndDetail(t *testing.T) {
	sqlDB := newComputeTaskReadStoreTestDB(t)
	stmts := []string{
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
		`CREATE TABLE compute_task_templates (
		  id TEXT PRIMARY KEY,
		  name TEXT NOT NULL,
		  type TEXT NOT NULL,
		  version TEXT NOT NULL,
		  description TEXT,
		  default_image TEXT NOT NULL,
		  parameters_schema_json TEXT NOT NULL DEFAULT '[]',
		  default_values_json TEXT NOT NULL DEFAULT '{}',
		  resource_requirements_json TEXT NOT NULL DEFAULT '{}',
		  enabled INTEGER NOT NULL DEFAULT 1,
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
		`INSERT INTO compute_queues (id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at) VALUES ('queue_1', 'Batch Queue', '', 'active', 50, 0, NULL, 0, 1000, 1000)`,
		`INSERT INTO compute_task_templates (id, name, type, version, description, default_image, parameters_schema_json, default_values_json, resource_requirements_json, enabled, created_at, updated_at) VALUES ('tmpl_1', 'LLM Batch', 'llm_batch', '1.0.0', 'desc', 'image', '[]', '{}', '{}', 1, 1000, 1000)`,
		`INSERT INTO compute_pools (id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at) VALUES ('pool_1', 'Pool One', '', 'mixed', 'active', NULL, '{}', NULL, 1000, 1000)`,
		computeTaskInsertSQL("task_queued", "pool_1", "queued", 1000, "queue_1", "node_1", "queued"),
		computeTaskInsertSQL("task_history", "pool_1", "succeeded", 500, "queue_1", "node_1", "done"),
		`UPDATE compute_tasks SET started_at = 100, finished_at = 60100 WHERE id = 'task_history'`,
		`UPDATE compute_tasks SET queued_at = 900, parameters_json = '{"model":"bge"}', resource_request_json = '{"gpu_count":1}', schedule_result_json = '{"phase":"queued"}' WHERE id = 'task_queued'`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at) VALUES ('res_1', 'task_queued', 'run_1', 'node_1', 'active', 1000, 2048, 1, 0, 'scheduled', 950, 950, 950)`,
		`INSERT INTO compute_task_runs (id, task_id, attempt, status, runner_type, external_job_id, node_id, started_at, result_json, created_at) VALUES ('run_1', 'task_queued', 1, 'running', 'k3s_job', 'job_1', 'node_1', 960, '{"ok":true}', 960)`,
		`INSERT INTO compute_task_events (id, task_id, run_id, severity, reason, message, payload_json, created_at) VALUES ('evt_1', 'task_queued', 'run_1', 'info', 'running', 'started', '{"step":"pull"}', 970)`,
		`INSERT INTO compute_task_logs (id, task_id, run_id, source, message, created_at) VALUES ('log_1', 'task_queued', 'run_1', 'runner', 'hello', 980)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed task read model: %v\nsql=%s", err, stmt)
		}
	}

	row, err := GetComputeTask(sqlDB, "task_queued")
	if err != nil {
		t.Fatalf("get compute task: %v", err)
	}
	read := TaskRead{
		DB:        sqlDB,
		NowMillis: func() int64 { return 5900 },
		QueueMap: func(queue QueueRecord) map[string]any {
			return map[string]any{"id": queue.ID, "name": queue.Name}
		},
		TemplateMap: func(template ComputeTaskTemplateRecord) map[string]any {
			return map[string]any{"id": template.ID, "type": template.Type}
		},
		NodeMap: func(_ context.Context, nodeID string) (map[string]any, error) {
			return map[string]any{"id": nodeID, "name": "Node One"}, nil
		},
		PoolMap: func(pool ComputePoolRecord) map[string]any {
			return map[string]any{"id": pool.ID, "name": pool.Name}
		},
	}

	item := read.FromRecord(context.Background(), row, true)
	if item["queue_name"] != "Batch Queue" || item["template_name"] != "LLM Batch" || item["pool_name"] != "Pool One" {
		t.Fatalf("unexpected related names: %+v", item)
	}
	if item["queue_position"] != int64(1) || item["queue_wait_seconds"] != int64(5) {
		t.Fatalf("unexpected queue info: %+v", item)
	}
	eta := item["eta"].(map[string]any)
	if eta["status"] != string(ETAStatusEstimated) {
		t.Fatalf("unexpected ETA: %+v", eta)
	}
	if item["node"].(map[string]any)["name"] != "Node One" {
		t.Fatalf("unexpected node summary: %+v", item["node"])
	}
	if item["reservation_summary"].(map[string]any)["gpu_count"] != int64(1) {
		t.Fatalf("unexpected reservation summary: %+v", item["reservation_summary"])
	}
	if len(item["runs"].([]map[string]any)) != 1 || len(item["events"].([]map[string]any)) != 1 || len(item["reservations"].([]map[string]any)) != 1 {
		t.Fatalf("unexpected detail collections: %+v", item)
	}
}

func TestTaskReadListBuildsMappedTaskRows(t *testing.T) {
	sqlDB := newComputeTaskReadStoreTestDB(t)
	stmts := []string{
		computeTaskInsertSQL("task_old", "pool_1", "queued", 1000, "queue_1", "", "old"),
		computeTaskInsertSQL("task_new", "pool_1", "running", 3000, "queue_1", "node_1", "new"),
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed task list read: %v\nsql=%s", err, stmt)
		}
	}

	read := TaskRead{
		DB:        sqlDB,
		NowMillis: func() int64 { return 5000 },
	}

	items, err := read.List(context.Background(), 1, 10)
	if err != nil {
		t.Fatalf("task read list: %v", err)
	}
	if len(items) != 2 || items[0]["id"] != "task_new" || items[1]["id"] != "task_old" {
		t.Fatalf("unexpected task list items: %+v", items)
	}
	if items[0]["status"] != "running" || items[1]["status"] != "queued" {
		t.Fatalf("unexpected task list statuses: %+v", items)
	}
	eta := items[0]["eta"].(map[string]any)
	if eta["status"] != string(ETAStatusNotApplicable) {
		t.Fatalf("unexpected terminal ETA: %+v", eta)
	}
}
