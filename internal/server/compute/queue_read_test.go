package compute

import (
	"context"
	"testing"
)

func TestQueueReadListBuildsItemsAndSummary(t *testing.T) {
	sqlDB := newComputeQueueReadModelTestDB(t)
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
		`CREATE TABLE compute_pools (
		  id TEXT PRIMARY KEY,
		  name TEXT NOT NULL
		)`,
		`INSERT INTO compute_queues (id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at) VALUES ('queue_default', 'Default Queue', '', 'active', 90, 2, 'pool_1', 1, 1000, 1000)`,
		`INSERT INTO compute_queues (id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at) VALUES ('queue_paused', 'Paused Queue', '', 'paused', 10, 1, NULL, 0, 2000, 2000)`,
		`INSERT INTO compute_pools (id, name) VALUES ('pool_1', 'Primary Pool')`,
		computeTaskInsertSQL("task_queued", "pool_1", "queued", 1500, "queue_default", "", "queued"),
		`UPDATE compute_tasks SET error_code = 'QUEUE_PAUSED' WHERE id = 'task_queued'`,
		computeTaskInsertSQL("task_running", "pool_1", "running", 1600, "queue_default", "node_1", "running"),
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at) VALUES ('res_1', 'task_running', 'run_1', 'node_1', 'active', 1000, 2048, 1, 0, 'scheduled', 1650, 1650, 1650)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed queue list read model: %v\nsql=%s", err, stmt)
		}
	}

	read := QueueRead{
		DB: sqlDB,
		TaskResponse: func(row ComputeTaskRecord) map[string]any {
			return map[string]any{"id": row.ID, "status": row.Status}
		},
	}

	result, err := read.List(context.Background())
	if err != nil {
		t.Fatalf("queue read list: %v", err)
	}

	items := result["items"].([]map[string]any)
	summary := result["summary"].(map[string]any)
	if len(items) != 2 {
		t.Fatalf("unexpected queue items: %+v", items)
	}
	if summary["total"] != int64(2) || summary["active"] != int64(1) || summary["paused"] != int64(1) {
		t.Fatalf("unexpected queue summary: %+v", summary)
	}
	if items[0]["pool_name"] != "Primary Pool" || items[0]["active_task_count"] != int64(1) {
		t.Fatalf("unexpected first queue item: %+v", items[0])
	}
	if items[1]["queued_task_count"] != int64(0) || items[1]["reservation_summary"].(map[string]any)["active_count"] != int64(0) {
		t.Fatalf("unexpected second queue item defaults: %+v", items[1])
	}
}

func TestQueueReadDetailBuildsWaitingSummaryAndTaskBuckets(t *testing.T) {
	sqlDB := newComputeQueueReadModelTestDB(t)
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
		`INSERT INTO compute_queues (id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at) VALUES ('queue_1', 'Queue One', '', 'active', 50, 2, NULL, 0, 1000, 1000)`,
		computeTaskInsertSQL("task_queued", "pool_1", "queued", 1000, "queue_1", "", "queued"),
		`UPDATE compute_tasks SET error_code = 'WAITING_QUOTA' WHERE id = 'task_queued'`,
		computeTaskInsertSQL("task_running", "pool_1", "running", 2000, "queue_1", "node_1", "running"),
		computeTaskInsertSQL("task_failed", "pool_1", "failed", 3000, "queue_1", "node_1", "failed"),
		computeTaskInsertSQL("task_succeeded", "pool_1", "succeeded", 4000, "queue_1", "node_1", "done"),
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at) VALUES ('res_1', 'task_running', 'run_1', 'node_1', 'active', 1000, 2048, 0, 0, 'scheduled', 2100, 2100, 2100)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed queue detail read model: %v\nsql=%s", err, stmt)
		}
	}

	read := QueueRead{
		DB: sqlDB,
		TaskResponse: func(row ComputeTaskRecord) map[string]any {
			return map[string]any{"id": row.ID, "status": row.Status}
		},
	}

	result, err := read.Detail(context.Background(), "queue_1")
	if err != nil {
		t.Fatalf("queue read detail: %v", err)
	}

	if result["waiting_reason_summary"].(map[string]int64)["WAITING_QUOTA"] != 1 {
		t.Fatalf("unexpected waiting summary: %+v", result["waiting_reason_summary"])
	}
	if len(result["queued_tasks"].([]map[string]any)) != 1 || len(result["active_tasks"].([]map[string]any)) != 1 {
		t.Fatalf("unexpected queued/active buckets: %+v", result)
	}
	if len(result["recent_failed_tasks"].([]map[string]any)) != 1 || len(result["recent_succeeded_tasks"].([]map[string]any)) != 1 {
		t.Fatalf("unexpected terminal buckets: %+v", result)
	}
	if result["reservation_summary"].(map[string]any)["active_count"] != int64(1) {
		t.Fatalf("unexpected reservation summary: %+v", result["reservation_summary"])
	}
}
