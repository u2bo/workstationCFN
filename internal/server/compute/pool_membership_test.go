package compute

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func TestPoolMembershipReplaceNodesDeduplicatesValidatesAndReturnsDetail(t *testing.T) {
	sqlDB := newPoolMembershipTestDB(t)
	seedPoolMembershipPool(t, sqlDB, "pool_1", "active")
	seedPoolMembershipNode(t, sqlDB, "node_old", "worker")
	seedPoolMembershipNode(t, sqlDB, "node_new", "worker")
	if err := UpsertComputePoolNode(context.Background(), sqlDB, "pool_1", "node_old", 1000); err != nil {
		t.Fatalf("seed pool node: %v", err)
	}

	membership := PoolMembership{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 2000 },
		Detail: func(_ context.Context, poolID string) (map[string]any, error) {
			count, err := CountComputePoolNodes(sqlDB, poolID)
			if err != nil {
				return nil, err
			}
			return map[string]any{"id": poolID, "node_count": count}, nil
		},
	}

	item, err := membership.ReplaceNodes(context.Background(), "pool_1", []string{" node_new ", "node_new", ""})
	if err != nil {
		t.Fatalf("replace nodes: %v", err)
	}
	if item["id"] != "pool_1" || item["node_count"] != int64(1) {
		t.Fatalf("unexpected pool detail: %+v", item)
	}
	assertPoolNodeAbsent(t, sqlDB, "pool_1", "node_old")
	assertPoolNodeCreatedAt(t, sqlDB, "pool_1", "node_new", 2000)
}

func TestPoolMembershipAddNodeRejectsControlPlaneNode(t *testing.T) {
	sqlDB := newPoolMembershipTestDB(t)
	seedPoolMembershipPool(t, sqlDB, "pool_1", "active")
	seedPoolMembershipNode(t, sqlDB, "node_control", "control-plane")

	membership := PoolMembership{DB: sqlDB, Now: func(context.Context) int64 { return 2000 }}
	_, err := membership.AddNode(context.Background(), "pool_1", "node_control")
	if err == nil {
		t.Fatal("expected add control-plane node to fail")
	}
	var validationErr RequestValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected validation error, got %v", err)
	}
	if validationErr.Code != PoolGuardControlPlaneNode || validationErr.Message != "control-plane node cannot join compute pool" {
		t.Fatalf("unexpected validation error: %+v", validationErr)
	}
}

func TestPoolMembershipRemoveNodeRejectsBusyNode(t *testing.T) {
	sqlDB := newPoolMembershipTestDB(t)
	seedPoolMembershipPool(t, sqlDB, "pool_1", "active")
	seedPoolMembershipNode(t, sqlDB, "node_1", "worker")
	if err := UpsertComputePoolNode(context.Background(), sqlDB, "pool_1", "node_1", 1000); err != nil {
		t.Fatalf("seed pool node: %v", err)
	}
	seedPoolMembershipActiveReservation(t, sqlDB, "node_1")

	membership := PoolMembership{DB: sqlDB, Now: func(context.Context) int64 { return 2000 }}
	_, err := membership.RemoveNode(context.Background(), "pool_1", "node_1")
	if err == nil {
		t.Fatal("expected remove busy node to fail")
	}
	var validationErr RequestValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected validation error, got %v", err)
	}
	if validationErr.Code != PoolGuardNodeHasReservation || validationErr.Message != "node has active compute reservation" {
		t.Fatalf("unexpected validation error: %+v", validationErr)
	}
}

func newPoolMembershipTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE compute_pool_nodes (
  pool_id TEXT NOT NULL,
  node_id TEXT NOT NULL UNIQUE,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (pool_id, node_id)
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
		`CREATE TABLE nodes (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  hostname TEXT NOT NULL DEFAULT '',
  ip TEXT NOT NULL DEFAULT '',
  os TEXT NOT NULL DEFAULT '',
  os_version TEXT NOT NULL DEFAULT '',
  arch TEXT NOT NULL DEFAULT '',
  node_type TEXT NOT NULL DEFAULT 'cpu',
  node_role TEXT NOT NULL DEFAULT 'worker',
  status TEXT NOT NULL DEFAULT 'online',
  labels_json TEXT NOT NULL DEFAULT '{}',
  k8s_node_name TEXT,
  k8s_ready INTEGER NOT NULL DEFAULT 0,
  agent_version TEXT,
  agent_online INTEGER NOT NULL DEFAULT 1,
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
			t.Fatalf("create pool membership test table: %v", err)
		}
	}
	return sqlDB
}

func seedPoolMembershipPool(t *testing.T, sqlDB *sql.DB, poolID, status string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_pools (id, name, status, created_at, updated_at) VALUES (?, ?, ?, 1000, 1000)`, poolID, poolID, status); err != nil {
		t.Fatalf("seed pool: %v", err)
	}
}

func seedPoolMembershipNode(t *testing.T, sqlDB *sql.DB, nodeID, role string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO nodes (id, name, node_role, created_at, updated_at) VALUES (?, ?, ?, 1000, 1000)`, nodeID, nodeID, role); err != nil {
		t.Fatalf("seed node: %v", err)
	}
}

func seedPoolMembershipActiveReservation(t *testing.T, sqlDB *sql.DB, nodeID string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_task_reservations (id, task_id, node_id, status, reserved_at, created_at, updated_at) VALUES ('res_1', 'task_1', ?, 'active', 1000, 1000, 1000)`, nodeID); err != nil {
		t.Fatalf("seed active reservation: %v", err)
	}
}
