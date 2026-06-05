package observability

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestOpsSnapshotBuildsWorkbenchAndIncidentReadModels(t *testing.T) {
	sqlDB := newOpsSnapshotTestDB(t)
	stmts := []string{
		`INSERT INTO nodes (id, name, status, last_heartbeat_at, created_at) VALUES ('node_offline', 'offline-node', 'online', 1000, 1000)`,
		`INSERT INTO nodes (id, name, status, last_heartbeat_at, created_at) VALUES ('node_load', 'loaded-node', 'high_load', 61000, 1100)`,
		`INSERT INTO nodes (id, name, status, last_heartbeat_at, created_at) VALUES ('node_ok', 'ok-node', 'online', 61000, 1200)`,
		`INSERT INTO service_instances (id, name, status, health_status, last_error, deleted_at, created_at) VALUES ('svc_bad', 'bad-service', 'abnormal', 'failing', 'probe failed', NULL, 1000)`,
		`INSERT INTO service_instances (id, name, status, health_status, last_error, deleted_at, created_at) VALUES ('svc_deleted', 'deleted-service', 'abnormal', 'failing', 'deleted', 1, 1100)`,
		`INSERT INTO deploy_tasks (id, type, target_type, target_id, status, progress_percent, current_step, error_code, error_message, created_at, started_at, finished_at) VALUES ('task_failed', 'deploy', 'service', 'svc_bad', 'failed', 90, 'checking', 'ERR', 'deploy failed', 1000, 1000, 2000)`,
		`INSERT INTO deploy_tasks (id, type, target_type, target_id, status, progress_percent, current_step, error_code, error_message, created_at, started_at, finished_at) VALUES ('task_ok', 'deploy', 'service', 'svc_ok', 'succeeded', 100, 'done', NULL, NULL, 900, 900, 1000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed ops snapshot source: %v", err)
		}
	}

	snapshot, err := LoadOpsSnapshot(sqlDB, 20)
	if err != nil {
		t.Fatalf("load ops snapshot: %v", err)
	}

	unhealthyNodes := UnhealthyNodes(snapshot, 70_000)
	if len(unhealthyNodes) != 2 {
		t.Fatalf("unhealthy nodes=%+v, want 2", unhealthyNodes)
	}
	unhealthyByID := mapsByID(unhealthyNodes)
	if unhealthyByID["node_offline"]["status"] != "offline" || unhealthyByID["node_load"]["status"] != "high_load" {
		t.Fatalf("unexpected unhealthy nodes: %+v", unhealthyNodes)
	}

	unhealthyServices := UnhealthyServices(snapshot)
	if len(unhealthyServices) != 1 || unhealthyServices[0]["id"] != "svc_bad" || unhealthyServices[0]["last_error"] != "probe failed" {
		t.Fatalf("unexpected unhealthy services: %+v", unhealthyServices)
	}

	failedTasks := RecentFailedTasks(snapshot)
	if len(failedTasks) != 1 || failedTasks[0]["id"] != "task_failed" || failedTasks[0]["action"] != "deploy" {
		t.Fatalf("unexpected failed tasks: %+v", failedTasks)
	}

	incidents := DashboardIncidents(snapshot, 70_000)
	if len(incidents) != 4 {
		t.Fatalf("incidents=%+v, want 4", incidents)
	}
	if incidents[0]["object_type"] != "node" || incidents[2]["object_type"] != "service" || incidents[3]["object_type"] != "task" {
		t.Fatalf("unexpected incidents: %+v", incidents)
	}
}

func mapsByID(items []map[string]any) map[string]map[string]any {
	result := map[string]map[string]any{}
	for _, item := range items {
		if id, ok := item["id"].(string); ok {
			result[id] = item
		}
	}
	return result
}

func newOpsSnapshotTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE nodes (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  status TEXT NOT NULL,
  last_heartbeat_at INTEGER,
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE service_instances (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  status TEXT NOT NULL,
  health_status TEXT NOT NULL,
  last_error TEXT,
  deleted_at INTEGER,
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE deploy_tasks (
  id TEXT PRIMARY KEY,
  type TEXT NOT NULL,
  target_type TEXT NOT NULL,
  target_id TEXT,
  status TEXT NOT NULL,
  progress_percent INTEGER NOT NULL,
  current_step TEXT,
  error_code TEXT,
  error_message TEXT,
  created_at INTEGER NOT NULL,
  started_at INTEGER,
  finished_at INTEGER
)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create ops snapshot table: %v", err)
		}
	}
	return sqlDB
}
