package compute

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"
)

func TestQueueManagementCreateQueueValidatesPoolAndPersists(t *testing.T) {
	sqlDB := newQueuePoolManagementTestDB(t)
	if _, err := sqlDB.Exec(`INSERT INTO compute_pools (id, name, status, created_at, updated_at) VALUES ('pool_1', 'Pool 1', 'active', 1000, 1000)`); err != nil {
		t.Fatalf("seed pool: %v", err)
	}

	service := QueueManagement{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 2000 },
		NewID: func(prefix string) string {
			return prefix + "_1"
		},
		Detail: func(_ context.Context, id string) (map[string]any, error) {
			queue, err := GetComputeQueue(sqlDB, id)
			if err != nil {
				return nil, err
			}
			return map[string]any{"id": queue.ID, "name": queue.Name, "compute_pool_id": queue.ComputePoolID}, nil
		},
	}

	item, err := service.CreateQueue(context.Background(), QueueRequest{
		Name:           "Batch",
		Status:         "active",
		Priority:       80,
		MaxActiveTasks: 2,
		ComputePoolID:  "pool_1",
	})
	if err != nil {
		t.Fatalf("create queue: %v", err)
	}
	if item["id"] != "cqueue_1" || item["compute_pool_id"] != "pool_1" {
		t.Fatalf("unexpected created queue detail: %+v", item)
	}

	_, err = service.CreateQueue(context.Background(), QueueRequest{
		Name:          "Bad Queue",
		ComputePoolID: "missing_pool",
	})
	if err == nil {
		t.Fatalf("expected missing pool to fail")
	}
	var validationErr RequestValidationError
	if !errors.As(err, &validationErr) || validationErr.Code != "NOT_FOUND" {
		t.Fatalf("expected NOT_FOUND error, got %v", err)
	}
}

func TestQueueManagementProtectsDefaultQueueAndNonEmptyDelete(t *testing.T) {
	sqlDB := newQueuePoolManagementTestDB(t)
	if _, err := sqlDB.Exec(`INSERT INTO compute_queues (id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at) VALUES ('queue_default', '默认队列', '', 'active', 50, 0, NULL, 1, 1000, 1000)`); err != nil {
		t.Fatalf("seed default queue: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO compute_queues (id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at) VALUES ('queue_busy', 'Busy', '', 'active', 50, 0, NULL, 0, 1000, 1000)`); err != nil {
		t.Fatalf("seed busy queue: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO compute_tasks (id, queue_id, deleted_at) VALUES ('task_1', 'queue_busy', NULL)`); err != nil {
		t.Fatalf("seed queue task: %v", err)
	}

	service := QueueManagement{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 3000 },
		NewID: func(prefix string) string {
			return prefix + "_1"
		},
	}

	_, err := service.UpdateQueue(context.Background(), "queue_default", QueueRequest{Name: "Renamed Default"})
	if err == nil {
		t.Fatalf("expected default queue rename to fail")
	}
	var validationErr RequestValidationError
	if !errors.As(err, &validationErr) || validationErr.Code != "DEFAULT_QUEUE_PROTECTED" {
		t.Fatalf("expected DEFAULT_QUEUE_PROTECTED, got %v", err)
	}

	err = service.DeleteQueue(context.Background(), "queue_busy")
	if err == nil {
		t.Fatalf("expected busy queue delete to fail")
	}
	if !errors.As(err, &validationErr) || validationErr.Code != "QUEUE_EMPTY_REQUIRED" {
		t.Fatalf("expected QUEUE_EMPTY_REQUIRED, got %v", err)
	}
}

func TestPoolManagementCreateUpdateAndDeleteGuards(t *testing.T) {
	sqlDB := newQueuePoolManagementTestDB(t)
	service := PoolManagement{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 4000 },
		NewID: func(prefix string) string {
			return prefix + "_1"
		},
		Detail: func(_ context.Context, id string) (map[string]any, error) {
			pool, err := GetComputePool(sqlDB, id)
			if err != nil {
				return nil, err
			}
			return map[string]any{"id": pool.ID, "status": pool.Status, "pool_type": pool.PoolType}, nil
		},
		DeleteReferences: func(context.Context, string) (ComputePoolDeleteReferencesRecord, error) {
			return ComputePoolDeleteReferencesRecord{}, nil
		},
	}

	item, err := service.CreatePool(context.Background(), PoolRequest{
		Name:     "GPU Pool",
		PoolType: "gpu",
		Status:   "active",
	}, "usr_admin")
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	if item["id"] != "cpool_1" || item["pool_type"] != "gpu" {
		t.Fatalf("unexpected created pool detail: %+v", item)
	}

	if _, err := sqlDB.Exec(`INSERT INTO compute_pools (id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at) VALUES ('cpool_default', '默认算力池', '', 'mixed', 'active', NULL, '{}', NULL, 1000, 1000)`); err != nil {
		t.Fatalf("seed default pool: %v", err)
	}
	_, err = service.UpdatePool(context.Background(), "cpool_default", PoolRequest{Status: "maintenance"})
	if err == nil {
		t.Fatalf("expected default pool deactivate to fail")
	}
	var validationErr RequestValidationError
	if !errors.As(err, &validationErr) || validationErr.Code != "DEFAULT_POOL_PROTECTED" {
		t.Fatalf("expected DEFAULT_POOL_PROTECTED, got %v", err)
	}

	if _, err := sqlDB.Exec(`INSERT INTO compute_pool_nodes (pool_id, node_id) VALUES ('cpool_1', 'node_1')`); err != nil {
		t.Fatalf("seed pool node: %v", err)
	}
	err = service.DeletePool(context.Background(), "cpool_1")
	if err == nil {
		t.Fatalf("expected non-empty pool delete to fail")
	}
	if !errors.As(err, &validationErr) || validationErr.Code != PoolGuardPoolNotEmpty {
		t.Fatalf("expected POOL_NOT_EMPTY, got %v", err)
	}
}

func TestPoolManagementDeletePoolRejectsReferences(t *testing.T) {
	sqlDB := newQueuePoolManagementTestDB(t)
	if _, err := sqlDB.Exec(`INSERT INTO compute_pools (id, name, description, pool_type, status, max_active_tasks, labels_json, created_by, created_at, updated_at) VALUES ('pool_refs', 'Refs', '', 'mixed', 'active', NULL, '{}', NULL, 1000, 1000)`); err != nil {
		t.Fatalf("seed pool refs: %v", err)
	}

	service := PoolManagement{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 4000 },
		NewID: func(prefix string) string {
			return prefix + "_1"
		},
		DeleteReferences: func(context.Context, string) (ComputePoolDeleteReferencesRecord, error) {
			return ComputePoolDeleteReferencesRecord{QueueCount: 1}, nil
		},
	}

	err := service.DeletePool(context.Background(), "pool_refs")
	if err == nil {
		t.Fatalf("expected referenced pool delete to fail")
	}
	var validationErr RequestValidationError
	if !errors.As(err, &validationErr) || validationErr.Code != PoolGuardPoolInUseByQueue {
		t.Fatalf("expected POOL_IN_USE_BY_QUEUE, got %v", err)
	}
}

func newQueuePoolManagementTestDB(t *testing.T) *sql.DB {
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
		`CREATE TABLE compute_tasks (
		  id TEXT PRIMARY KEY,
		  queue_id TEXT,
		  deleted_at INTEGER
		)`,
		`CREATE TABLE compute_pool_nodes (
		  pool_id TEXT NOT NULL,
		  node_id TEXT NOT NULL,
		  PRIMARY KEY (pool_id, node_id)
		)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create queue/pool management table: %v", err)
		}
	}
	return sqlDB
}
