package compute

import (
	"context"
	"testing"
)

func TestTaskOverviewReadBuildsOverviewPayload(t *testing.T) {
	sqlDB := newComputeTaskReadStoreTestDB(t)
	stmts := []string{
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
		computeTaskInsertSQL("task_running", "pool_1", "running", 1000, "", "node_1", "running"),
		computeTaskInsertSQL("task_queued", "pool_1", "queued", 2000, "", "node_1", "queued"),
		computeTaskInsertSQL("task_failed", "pool_1", "failed", 3000, "", "node_2", "failed"),
		`UPDATE compute_tasks SET error_code='CONCURRENCY_LIMIT' WHERE id='task_queued'`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at)
		 VALUES ('res_1', 'task_running', 'run_1', 'node_1', 'active', 1000, 2048, 1, 0, 'scheduled', 1000, 1000, 1000)`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, created_at, updated_at)
		 VALUES ('res_2', 'task_queued', 'run_2', 'node_1', 'active', 2000, 4096, 0, 1, 'waiting', 2000, 2000, 2000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed task overview: %v\nsql=%s", err, stmt)
		}
	}

	read := TaskOverviewRead{
		DB: sqlDB,
		SchedulerConfig: func(context.Context) (SchedulerConfig, error) {
			return SchedulerConfig{
				MaxActiveTasks:                3,
				MaxActiveTasksPerNode:         1,
				QueuedTimeoutSeconds:          60,
				SchedulingTimeoutSeconds:      120,
				RunningTimeoutSeconds:         180,
				OrphanReservationGraceSeconds: 240,
			}, nil
		},
		ActiveTaskCount: func(context.Context) (int64, error) {
			return 1, nil
		},
		RecentTaskMap: func(row ComputeTaskRecord) map[string]any {
			return map[string]any{"id": row.ID, "status": row.Status}
		},
	}

	got, err := read.Overview(context.Background(), 5)
	if err != nil {
		t.Fatalf("overview: %v", err)
	}

	summary := got["summary"].(map[string]any)
	if summary["running"] != int64(1) || summary["queued"] != int64(1) || summary["failed"] != int64(1) {
		t.Fatalf("unexpected summary: %#v", summary)
	}
	reservation := got["reservation_summary"].(map[string]any)
	if reservation["reserved_cpu_milli"] != int64(3000) || reservation["reserved_memory_bytes"] != int64(6144) {
		t.Fatalf("unexpected reservation summary: %#v", reservation)
	}
	if reservation["reserved_gpu_count"] != int64(1) || reservation["reserved_npu_count"] != int64(1) {
		t.Fatalf("unexpected accelerator reservation summary: %#v", reservation)
	}
	waiting := got["waiting_reason_summary"].(map[string]int64)
	if waiting["CONCURRENCY_LIMIT"] != int64(1) {
		t.Fatalf("unexpected waiting reason summary: %#v", waiting)
	}
	schedulerConfig := got["scheduler_config"].(map[string]any)
	if schedulerConfig["max_active_tasks"] != int64(3) || schedulerConfig["orphan_reservation_grace_seconds"] != int64(240) {
		t.Fatalf("unexpected scheduler config: %#v", schedulerConfig)
	}
	activeTaskSummary := got["active_task_summary"].(map[string]any)
	if activeTaskSummary["global_active_count"] != int64(1) {
		t.Fatalf("unexpected active task summary: %#v", activeTaskSummary)
	}
	recent := got["recent_tasks"].([]map[string]any)
	if len(recent) != 3 || recent[0]["id"] != "task_failed" {
		t.Fatalf("unexpected recent tasks: %#v", recent)
	}
}
