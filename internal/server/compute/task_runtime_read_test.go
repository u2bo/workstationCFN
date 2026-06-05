package compute

import (
	"context"
	"testing"
)

func TestTaskRuntimeReadFormatsEventsRunsAndLogs(t *testing.T) {
	sqlDB := newComputeTaskReadStoreTestDB(t)
	stmts := []string{
		computeTaskInsertSQL("task_refresh", "pool_1", "running", 1000, "queue_1", "node_1", "refresh"),
		`UPDATE compute_tasks SET runner_type = 'k3s_job', external_job_id = 'job_1', started_at = 900, updated_at = 1000 WHERE id = 'task_refresh'`,
		`INSERT INTO compute_task_runs (id, task_id, attempt, status, runner_type, external_job_id, node_id, started_at, result_json, created_at) VALUES ('run_1', 'task_refresh', 1, 'running', 'k3s_job', 'job_1', 'node_1', 900, '{"ok":true}', 900)`,
		`INSERT INTO compute_task_events (id, task_id, run_id, severity, reason, message, payload_json, created_at) VALUES ('evt_1', 'task_refresh', 'run_1', 'info', 'running', 'started', '{"step":"pull"}', 910)`,
		`INSERT INTO compute_task_logs (id, task_id, run_id, source, message, created_at) VALUES ('log_old', 'task_refresh', 'run_1', 'runner', 'old', 920), ('log_new', 'task_refresh', 'run_1', 'runner', 'new', 930)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed runtime read model: %v\nsql=%s", err, stmt)
		}
	}

	read := TaskRuntimeRead{DB: sqlDB}
	events := read.TaskEvents("task_refresh")
	if len(events) != 1 || events[0]["id"] != "evt_1" || events[0]["payload"].(map[string]any)["step"] != "pull" {
		t.Fatalf("unexpected task events: %+v", events)
	}
	runs := read.TaskRuns("task_refresh")
	if len(runs) != 1 || runs[0]["id"] != "run_1" || runs[0]["external_job_id"] != "job_1" {
		t.Fatalf("unexpected task runs: %+v", runs)
	}
	logs, err := read.TaskLogs(context.Background(), "task_refresh", 10)
	if err != nil {
		t.Fatalf("task logs: %v", err)
	}
	if len(logs) != 2 || logs[0]["id"] != "log_old" || logs[1]["id"] != "log_new" {
		t.Fatalf("unexpected task logs order: %+v", logs)
	}
}
