package compute

import (
	"context"
	"testing"
)

func TestPoolReadListBuildsItemsAndSummary(t *testing.T) {
	sqlDB := newComputePoolReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_pools (id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at) VALUES ('pool_1', 'Pool One', '', 'mixed', 'active', NULL, '{}', NULL, 1000, 1000)`,
		`INSERT INTO compute_pools (id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at) VALUES ('pool_2', 'Pool Two', '', 'gpu', 'maintenance', 2, '{}', 'usr_admin', 2000, 2000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed pool list read: %v\nsql=%s", err, stmt)
		}
	}

	read := PoolRead{
		DB: sqlDB,
		PoolItem: func(row ComputePoolRecord) map[string]any {
			return map[string]any{"id": row.ID, "status": row.Status}
		},
		ResourceSummary: func(_ context.Context, poolID string) (map[string]any, error) {
			if poolID == "pool_1" {
				return map[string]any{"node_count": int64(2), "online_node_count": int64(1), "schedulable_node_count": int64(1)}, nil
			}
			return map[string]any{"node_count": int64(1), "online_node_count": int64(1), "schedulable_node_count": int64(0)}, nil
		},
		Health: PoolHealth,
	}

	result, err := read.List(context.Background())
	if err != nil {
		t.Fatalf("pool read list: %v", err)
	}

	items := result["items"].([]map[string]any)
	summary := result["summary"].(map[string]any)
	if len(items) != 2 {
		t.Fatalf("unexpected pool items: %+v", items)
	}
	if summary["total"] != int64(2) || summary["active"] != int64(1) || summary["maintenance"] != int64(1) || summary["node_count"] != int64(3) {
		t.Fatalf("unexpected pool summary: %+v", summary)
	}
	if items[0]["health"] != "healthy" || items[1]["health"] != "maintenance" {
		t.Fatalf("unexpected pool health: %+v", items)
	}
	firstAdmission, ok := items[0]["admission_status"].(PoolAdmissionResult)
	if !ok || !firstAdmission.Allowed {
		t.Fatalf("expected active pool admission status, got %+v", items[0])
	}
	secondAdmission, ok := items[1]["admission_status"].(PoolAdmissionResult)
	if !ok || secondAdmission.Allowed || secondAdmission.ReasonCode != PoolAdmissionInMaintenance {
		t.Fatalf("expected maintenance pool admission status, got %+v", items[1])
	}
}

func TestPoolReadDetailBuildsNodesReservationsAndTasks(t *testing.T) {
	sqlDB := newComputePoolNodeReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_pools (id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at) VALUES ('pool_1', 'Pool One', '', 'mixed', 'active', NULL, '{}', NULL, 1000, 1000)`,
		`INSERT INTO nodes (id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json, k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash, last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at, isolated_by, created_at, updated_at) VALUES ('node_b', 'Node B', 'node-b', '10.0.0.2', 'linux', 'ubuntu', 'amd64', 'gpu', 'worker', 'online', '{}', 'node-b', 1, '0.1.0', 1, 'hash', 1000, 1000, 'active', NULL, NULL, NULL, 1000, 1000)`,
		`INSERT INTO compute_pool_nodes (pool_id, node_id, created_at) VALUES ('pool_1', 'node_b', 1000)`,
		`CREATE TABLE compute_tasks (
		  id TEXT PRIMARY KEY,
		  name TEXT NOT NULL,
		  template_id TEXT NOT NULL,
		  task_type TEXT NOT NULL,
		  node_id TEXT,
		  status TEXT NOT NULL,
		  priority INTEGER NOT NULL DEFAULT 50,
		  image TEXT NOT NULL,
		  command_json TEXT NOT NULL DEFAULT '[]',
		  env_json TEXT NOT NULL DEFAULT '{}',
		  parameters_json TEXT NOT NULL DEFAULT '{}',
		  resource_request_json TEXT NOT NULL DEFAULT '{}',
		  schedule_result_json TEXT NOT NULL DEFAULT '{}',
		  runner_type TEXT NOT NULL DEFAULT 'fake',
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
		  scheduling_mode TEXT NOT NULL DEFAULT 'pool',
		  queue_id TEXT
		)`,
		`INSERT INTO compute_tasks (id, name, template_id, task_type, node_id, status, priority, image, command_json, env_json, parameters_json, resource_request_json, schedule_result_json, runner_type, external_job_id, progress_percent, current_step, error_code, error_message, created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at, deleted_at, pool_id, scheduling_mode, queue_id) VALUES ('task_1', 'Task One', 'tmpl_1', 'llm_batch', 'node_b', 'running', 80, 'image', '[]', '{}', '{}', '{}', '{}', 'k3s_job', NULL, 50, 'running', NULL, NULL, 'usr_admin', 3000, 3000, 3000, 3000, 3000, NULL, NULL, 'pool_1', 'pool', 'queue_1')`,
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
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, released_at, created_at, updated_at) VALUES ('res_1', 'task_1', 'run_1', 'node_b', 'active', 1000, 2048, 1, 0, 'scheduled', 3000, NULL, 3000, 3000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed pool detail read: %v\nsql=%s", err, stmt)
		}
	}

	read := PoolRead{
		DB: sqlDB,
		PoolItem: func(row ComputePoolRecord) map[string]any {
			return map[string]any{"id": row.ID, "status": row.Status}
		},
		ResourceSummary: func(_ context.Context, poolID string) (map[string]any, error) {
			return map[string]any{"node_count": int64(1), "online_node_count": int64(1), "schedulable_node_count": int64(1), "pool_id": poolID}, nil
		},
		NodeItem: func(_ context.Context, row ComputePoolNodeRecord) (map[string]any, error) {
			return map[string]any{"id": row.ID, "name": row.Name}, nil
		},
		TaskItem: func(row ComputeTaskRecord) map[string]any {
			return map[string]any{"id": row.ID, "status": row.Status}
		},
		Health: PoolHealth,
	}

	result, err := read.Detail(context.Background(), "pool_1")
	if err != nil {
		t.Fatalf("pool read detail: %v", err)
	}
	if result["health"] != "healthy" {
		t.Fatalf("unexpected pool detail health: %+v", result)
	}
	admission, ok := result["admission_status"].(PoolAdmissionResult)
	if !ok || !admission.Allowed {
		t.Fatalf("expected pool detail admission status, got %+v", result)
	}
	if len(result["nodes"].([]map[string]any)) != 1 || len(result["reservations"].([]map[string]any)) != 1 || len(result["tasks"].([]map[string]any)) != 1 {
		t.Fatalf("unexpected pool detail collections: %+v", result)
	}
}

func TestPoolReadNodesBuildsNodeItems(t *testing.T) {
	sqlDB := newComputePoolNodeReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_pools (id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at) VALUES ('pool_1', 'Pool One', '', 'mixed', 'active', NULL, '{}', NULL, 1000, 1000)`,
		`INSERT INTO nodes (id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json, k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash, last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at, isolated_by, created_at, updated_at) VALUES ('node_b', 'Node B', 'node-b', '10.0.0.2', 'linux', 'ubuntu', 'amd64', 'gpu', 'worker', 'online', '{}', 'node-b', 1, '0.1.0', 1, 'hash', 1000, 1000, 'active', NULL, NULL, NULL, 1000, 1000)`,
		`INSERT INTO compute_pool_nodes (pool_id, node_id, created_at) VALUES ('pool_1', 'node_b', 1000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed pool nodes read: %v\nsql=%s", err, stmt)
		}
	}

	read := PoolRead{
		DB: sqlDB,
		NodeItem: func(_ context.Context, row ComputePoolNodeRecord) (map[string]any, error) {
			return map[string]any{"id": row.ID, "name": row.Name, "status": row.Status}, nil
		},
	}

	nodes, err := read.Nodes(context.Background(), "pool_1")
	if err != nil {
		t.Fatalf("pool read nodes: %v", err)
	}
	if len(nodes) != 1 || nodes[0]["id"] != "node_b" || nodes[0]["status"] != "online" {
		t.Fatalf("unexpected pool nodes: %+v", nodes)
	}
}
