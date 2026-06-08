package compute

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestPoolGovernanceRuntimeAvailabilityUsesStoreData(t *testing.T) {
	sqlDB := newPoolGovernanceRuntimeTestDB(t)
	seedPoolGovernancePool(t, sqlDB, "pool_1", "GPU Pool", "active", intPtr(2))
	seedPoolGovernanceTask(t, sqlDB, "task_running", "pool_1", "running")
	seedPoolGovernanceTask(t, sqlDB, "task_succeeded", "pool_1", "succeeded")

	runtime := PoolGovernanceRuntime{DB: sqlDB}

	available, result, err := runtime.Availability(context.Background(), "pool_1")
	if err != nil {
		t.Fatalf("availability: %v", err)
	}
	if !available {
		t.Fatalf("expected availability before hitting limit, got %+v", result)
	}
	if result["pool_active_count"] != int64(1) {
		t.Fatalf("unexpected active count: %+v", result)
	}

	seedPoolGovernanceTask(t, sqlDB, "task_scheduling", "pool_1", "scheduling")
	available, result, err = runtime.Availability(context.Background(), "pool_1")
	if err != nil {
		t.Fatalf("availability after second active task: %v", err)
	}
	if available || result["blocked_by"] != "POOL_CONCURRENCY_LIMIT" {
		t.Fatalf("expected pool limit to block availability, got available=%v result=%+v", available, result)
	}
}

func TestPoolGovernanceRuntimeEnsureNodeInDefaultPool(t *testing.T) {
	sqlDB := newPoolGovernanceRuntimeTestDB(t)
	seedPoolGovernancePool(t, sqlDB, DefaultPoolID, "Default Pool", "active", nil)
	seedPoolGovernancePool(t, sqlDB, "pool_2", "Secondary Pool", "active", nil)
	seedPoolGovernanceNode(t, sqlDB, "node_worker", "worker")
	seedPoolGovernanceNode(t, sqlDB, "node_control", "control-plane")
	seedPoolGovernancePoolNode(t, sqlDB, "pool_2", "node_existing")
	seedPoolGovernanceNode(t, sqlDB, "node_existing", "worker")

	runtime := PoolGovernanceRuntime{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 2000 },
	}

	if err := runtime.EnsureNodeInDefaultPool(context.Background(), "node_worker"); err != nil {
		t.Fatalf("ensure worker in default pool: %v", err)
	}
	assertPoolGovernancePoolAssignment(t, sqlDB, "node_worker", DefaultPoolID)

	if err := runtime.EnsureNodeInDefaultPool(context.Background(), "node_control"); err != nil {
		t.Fatalf("control plane should be ignored, got %v", err)
	}
	assertPoolGovernancePoolCount(t, sqlDB, "node_control", 0)

	if err := runtime.EnsureNodeInDefaultPool(context.Background(), "node_existing"); err != nil {
		t.Fatalf("existing pool assignment should be kept, got %v", err)
	}
	assertPoolGovernancePoolAssignment(t, sqlDB, "node_existing", "pool_2")
}

func newPoolGovernanceRuntimeTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE compute_pools (id TEXT PRIMARY KEY, name TEXT NOT NULL, description TEXT NOT NULL DEFAULT '', pool_type TEXT NOT NULL DEFAULT 'mixed', status TEXT NOT NULL DEFAULT 'active', max_active_tasks INTEGER, labels_json TEXT NOT NULL DEFAULT '{}', schedulable INTEGER NOT NULL DEFAULT 1, maintenance_enabled INTEGER NOT NULL DEFAULT 0, maintenance_starts_at TEXT, maintenance_ends_at TEXT, allowed_task_types_json TEXT NOT NULL DEFAULT '[]', default_queue_id TEXT, admission_rules_json TEXT NOT NULL DEFAULT '{}', resource_mapping_json TEXT NOT NULL DEFAULT '{}', created_by TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL DEFAULT 0, updated_at INTEGER NOT NULL DEFAULT 0)`,
		`CREATE TABLE compute_tasks (id TEXT PRIMARY KEY, pool_id TEXT, status TEXT NOT NULL, deleted_at INTEGER, queue_id TEXT)`,
		`CREATE TABLE nodes (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL DEFAULT '',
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
			created_at INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE compute_pool_nodes (pool_id TEXT NOT NULL, node_id TEXT NOT NULL UNIQUE, created_at INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(pool_id, node_id))`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create table: %v", err)
		}
	}
	return sqlDB
}

func seedPoolGovernancePool(t *testing.T, sqlDB *sql.DB, id, name, status string, maxActiveTasks *int64) {
	t.Helper()
	var limit any
	if maxActiveTasks != nil {
		limit = *maxActiveTasks
	}
	if _, err := sqlDB.Exec(`INSERT INTO compute_pools (id, name, status, max_active_tasks, labels_json, created_at, updated_at) VALUES (?, ?, ?, ?, '{}', 1000, 1000)`, id, name, status, limit); err != nil {
		t.Fatalf("seed pool: %v", err)
	}
}

func seedPoolGovernanceTask(t *testing.T, sqlDB *sql.DB, id, poolID, status string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_tasks (id, pool_id, status) VALUES (?, ?, ?)`, id, poolID, status); err != nil {
		t.Fatalf("seed task: %v", err)
	}
}

func seedPoolGovernanceNode(t *testing.T, sqlDB *sql.DB, nodeID, role string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO nodes (id, name, node_role, created_at, updated_at) VALUES (?, ?, ?, 1000, 1000)`, nodeID, nodeID, role); err != nil {
		t.Fatalf("seed node: %v", err)
	}
}

func seedPoolGovernancePoolNode(t *testing.T, sqlDB *sql.DB, poolID, nodeID string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_pool_nodes (pool_id, node_id, created_at) VALUES (?, ?, 1000)`, poolID, nodeID); err != nil {
		t.Fatalf("seed pool node: %v", err)
	}
}

func assertPoolGovernancePoolAssignment(t *testing.T, sqlDB *sql.DB, nodeID, wantPoolID string) {
	t.Helper()
	var got string
	if err := sqlDB.QueryRow(`SELECT pool_id FROM compute_pool_nodes WHERE node_id = ?`, nodeID).Scan(&got); err != nil {
		t.Fatalf("query pool assignment: %v", err)
	}
	if got != wantPoolID {
		t.Fatalf("expected node %s in pool %s, got %s", nodeID, wantPoolID, got)
	}
}

func assertPoolGovernancePoolCount(t *testing.T, sqlDB *sql.DB, nodeID string, want int64) {
	t.Helper()
	var got int64
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM compute_pool_nodes WHERE node_id = ?`, nodeID).Scan(&got); err != nil {
		t.Fatalf("count pool assignment: %v", err)
	}
	if got != want {
		t.Fatalf("expected node %s assignment count %d, got %d", nodeID, want, got)
	}
}

func intPtr(value int64) *int64 {
	return &value
}
