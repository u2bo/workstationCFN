package topology

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
	servercompute "workstation-cfn/internal/server/compute"
)

func TestReadLoadCollectionsUsesStoreRowsAndCallbacks(t *testing.T) {
	sqlDB := newTopologyReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_pools (id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at) VALUES ('pool_1', 'Pool One', '', 'mixed', 'active', NULL, '{}', NULL, 1000, 1000)`,
		`INSERT INTO compute_queues (id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at) VALUES ('queue_1', 'Queue One', '', 'active', 50, 1, 'pool_1', 1, 1000, 1000)`,
		`INSERT INTO compute_quota_policies (id, name, description, subject_type, subject_id, scope_type, queue_id, pool_id, max_active_tasks, max_queued_tasks, max_gpu_count, max_npu_count, max_cpu_milli, max_memory_bytes, status, created_by, created_at, updated_at, deleted_at) VALUES ('quota_1', 'Quota One', '', 'user', 'usr_admin', 'pool', NULL, 'pool_1', 2, NULL, 1, NULL, NULL, NULL, 'active', 'usr_admin', 1000, 1000, NULL)`,
		`INSERT INTO nodes (id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json, k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash, last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at, isolated_by, created_at, updated_at) VALUES ('node_1', 'Node One', 'node-one', '10.0.0.1', 'linux', 'ubuntu', 'amd64', 'gpu', 'worker', 'online', '{}', 'node-one', 1, '0.1.0', 1, 'hash', 1000, 1000, 'active', NULL, NULL, NULL, 1000, 1000)`,
		`INSERT INTO service_instances (id, created_at, deleted_at) VALUES ('svc_1', 1000, NULL)`,
		`INSERT INTO compute_tasks (id, name, template_id, task_type, node_id, status, priority, image, command_json, env_json, parameters_json, resource_request_json, schedule_result_json, runner_type, external_job_id, progress_percent, current_step, error_code, error_message, created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at, deleted_at, pool_id, scheduling_mode, queue_id) VALUES ('task_1', 'Task One', 'tmpl_1', 'llm_batch', 'node_1', 'running', 80, 'image', '[]', '{}', '{}', '{}', '{}', 'k3s_job', NULL, 50, 'running', NULL, NULL, 'usr_admin', 1000, 1000, 1000, 1000, 1000, NULL, NULL, 'pool_1', 'pool', 'queue_1')`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed topology read store: %v\nsql=%s", err, stmt)
		}
	}

	read := Read{
		DB: sqlDB,
		PoolItem: func(_ context.Context, row servercompute.ComputePoolRecord) (map[string]any, error) {
			return map[string]any{"id": row.ID, "kind": "pool"}, nil
		},
		QueueItem: func(_ context.Context, row servercompute.QueueRecord) (map[string]any, error) {
			return map[string]any{"id": row.ID, "kind": "queue"}, nil
		},
		QuotaItem: func(_ context.Context, row servercompute.QuotaPolicyRecord) (map[string]any, error) {
			return map[string]any{"id": row.ID, "kind": "quota"}, nil
		},
		NodeItem: func(_ context.Context, row servercompute.ComputePoolNodeRecord) (map[string]any, error) {
			return map[string]any{"id": row.ID, "kind": "node"}, nil
		},
		ServiceItem: func(_ context.Context, serviceID string) (map[string]any, error) {
			return map[string]any{"id": serviceID, "kind": "service"}, nil
		},
		TaskItem: func(row servercompute.ComputeTaskRecord) map[string]any {
			return map[string]any{"id": row.ID, "kind": "task"}
		},
	}

	ctx := context.Background()
	pools, err := read.LoadPools(ctx)
	if err != nil {
		t.Fatalf("load pools: %v", err)
	}
	queues, err := read.LoadQueues(ctx)
	if err != nil {
		t.Fatalf("load queues: %v", err)
	}
	quotas, err := read.LoadQuotaPolicies(ctx)
	if err != nil {
		t.Fatalf("load quotas: %v", err)
	}
	nodes, err := read.LoadNodes(ctx)
	if err != nil {
		t.Fatalf("load nodes: %v", err)
	}
	services, err := read.LoadServices(ctx)
	if err != nil {
		t.Fatalf("load services: %v", err)
	}
	tasks, err := read.LoadTasks(ctx)
	if err != nil {
		t.Fatalf("load tasks: %v", err)
	}

	assertSingleTopologyKind(t, pools, "pool_1", "pool")
	assertSingleTopologyKind(t, queues, "queue_1", "queue")
	assertSingleTopologyKind(t, quotas, "quota_1", "quota")
	assertSingleTopologyKind(t, nodes, "node_1", "node")
	assertSingleTopologyKind(t, services, "svc_1", "service")
	assertSingleTopologyKind(t, tasks, "task_1", "task")
}

func TestReadLoadReservationsAndAlertsMapsInternalRecords(t *testing.T) {
	sqlDB := newTopologyRuntimeReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO compute_tasks (id, queue_id, deleted_at) VALUES ('task_1', 'queue_1', NULL)`,
		`INSERT INTO compute_task_reservations (id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count, reason, reserved_at, released_at, created_at, updated_at) VALUES ('res_1', 'task_1', 'run_1', 'node_1', 'active', 1000, 2048, 1, 0, 'scheduled', 1000, NULL, 1000, 1000)`,
		`INSERT INTO alerts (id, severity, category, source_type, source_id, source_name, title, message, status, dedupe_key, first_seen_at, last_seen_at, acked_at, acked_by, resolved_at, resolved_by, occurrence_count, payload_json, created_at, updated_at) VALUES ('alert_1', 'warning', 'service', 'service', 'svc_1', 'Service One', 'Alert One', 'needs attention', 'open', 'alert-key', 1000, 1000, NULL, NULL, NULL, NULL, 1, '{}', 1000, 1000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed topology runtime read store: %v\nsql=%s", err, stmt)
		}
	}

	read := Read{DB: sqlDB}
	reservations, err := read.LoadReservations(context.Background())
	if err != nil {
		t.Fatalf("load reservations: %v", err)
	}
	alerts, err := read.LoadAlerts(context.Background())
	if err != nil {
		t.Fatalf("load alerts: %v", err)
	}

	if len(reservations) != 1 || reservations[0]["id"] != "res_1" || reservations[0]["gpu_count"] != int64(1) {
		t.Fatalf("unexpected reservations: %+v", reservations)
	}
	if len(alerts) != 1 || alerts[0]["id"] != "alert_1" || alerts[0]["source_type"] != "service" {
		t.Fatalf("unexpected alerts: %+v", alerts)
	}
	if alerts[0]["status"] != "open" {
		t.Fatalf("unexpected alert status: %+v", alerts[0])
	}
}

func assertSingleTopologyKind(t *testing.T, items []map[string]any, wantID, wantKind string) {
	t.Helper()
	if len(items) != 1 {
		t.Fatalf("unexpected item count: %+v", items)
	}
	if items[0]["id"] != wantID || items[0]["kind"] != wantKind {
		t.Fatalf("unexpected item: %+v want id=%s kind=%s", items[0], wantID, wantKind)
	}
}

func newTopologyReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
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
		`CREATE TABLE nodes (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			hostname TEXT,
			ip TEXT,
			os TEXT,
			os_version TEXT,
			arch TEXT,
			node_type TEXT NOT NULL,
			node_role TEXT NOT NULL,
			status TEXT NOT NULL,
			labels_json TEXT NOT NULL DEFAULT '{}',
			k8s_node_name TEXT,
			k8s_ready INTEGER NOT NULL DEFAULT 0,
			agent_version TEXT,
			agent_online INTEGER NOT NULL DEFAULT 0,
			agent_token_hash TEXT,
			last_heartbeat_at INTEGER,
			joined_at INTEGER,
			scheduling_state TEXT NOT NULL DEFAULT 'active',
			isolation_reason TEXT,
			isolated_at INTEGER,
			isolated_by TEXT,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
		`CREATE TABLE service_instances (
			id TEXT PRIMARY KEY,
			created_at INTEGER NOT NULL,
			deleted_at INTEGER
		)`,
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
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create topology read table: %v", err)
		}
	}
	return sqlDB
}

func newTopologyRuntimeReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE compute_tasks (
			id TEXT PRIMARY KEY,
			queue_id TEXT,
			deleted_at INTEGER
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
		`CREATE TABLE alerts (
			id TEXT PRIMARY KEY,
			severity TEXT NOT NULL,
			category TEXT NOT NULL,
			source_type TEXT NOT NULL,
			source_id TEXT,
			source_name TEXT,
			title TEXT NOT NULL,
			message TEXT NOT NULL,
			status TEXT NOT NULL,
			dedupe_key TEXT NOT NULL,
			first_seen_at INTEGER NOT NULL,
			last_seen_at INTEGER NOT NULL,
			acked_at INTEGER,
			acked_by TEXT,
			resolved_at INTEGER,
			resolved_by TEXT,
			occurrence_count INTEGER NOT NULL,
			payload_json TEXT NOT NULL DEFAULT '{}',
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create topology runtime read table: %v", err)
		}
	}
	return sqlDB
}
