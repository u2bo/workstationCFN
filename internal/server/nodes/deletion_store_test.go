package nodes

import (
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"
)

func TestDeleteNodeDataRejectsActiveServices(t *testing.T) {
	sqlDB := newNodeDeletionTestDB(t)
	seedNodeDeletionRow(t, sqlDB, "node_1")
	if _, err := sqlDB.Exec(`INSERT INTO service_instances (id, node_id, deleted_at) VALUES ('svc_1', 'node_1', NULL)`); err != nil {
		t.Fatalf("seed active service: %v", err)
	}

	err := DeleteNodeData(sqlDB, "node_1")

	if !errors.Is(err, ErrNodeHasActiveServices) {
		t.Fatalf("expected ErrNodeHasActiveServices, got %v", err)
	}
	assertNodeDeletionCount(t, sqlDB, "nodes", "id", "node_1", 1)
}

func TestDeleteNodeDataRemovesNodeAndAssociatedRecords(t *testing.T) {
	sqlDB := newNodeDeletionTestDB(t)
	seedNodeDeletionRow(t, sqlDB, "node_1")
	for _, stmt := range []string{
		`INSERT INTO node_heartbeats (node_id) VALUES ('node_1')`,
		`INSERT INTO node_metrics (node_id) VALUES ('node_1')`,
		`INSERT INTO accelerator_metrics (node_id) VALUES ('node_1')`,
		`INSERT INTO accelerators (node_id) VALUES ('node_1')`,
		`INSERT INTO node_diagnostics (node_id) VALUES ('node_1')`,
		`INSERT INTO service_events (node_id) VALUES ('node_1')`,
		`INSERT INTO system_events (object_type, object_id) VALUES ('node', 'node_1')`,
		`INSERT INTO compute_pool_nodes (node_id) VALUES ('node_1')`,
	} {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed node association: %v", err)
		}
	}

	if err := DeleteNodeData(sqlDB, "node_1"); err != nil {
		t.Fatalf("delete node data: %v", err)
	}

	assertNodeDeletionCount(t, sqlDB, "nodes", "id", "node_1", 0)
	assertNodeDeletionCount(t, sqlDB, "node_heartbeats", "node_id", "node_1", 0)
	assertNodeDeletionCount(t, sqlDB, "node_metrics", "node_id", "node_1", 0)
	assertNodeDeletionCount(t, sqlDB, "accelerator_metrics", "node_id", "node_1", 0)
	assertNodeDeletionCount(t, sqlDB, "accelerators", "node_id", "node_1", 0)
	assertNodeDeletionCount(t, sqlDB, "node_diagnostics", "node_id", "node_1", 0)
	assertNodeDeletionCount(t, sqlDB, "service_events", "node_id", "node_1", 0)
	assertNodeDeletionCount(t, sqlDB, "compute_pool_nodes", "node_id", "node_1", 0)
	var systemEventCount int64
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM system_events WHERE object_type='node' AND object_id='node_1'`).Scan(&systemEventCount); err != nil {
		t.Fatalf("count system events: %v", err)
	}
	if systemEventCount != 0 {
		t.Fatalf("expected node system events to be removed, got %d", systemEventCount)
	}
}

func newNodeDeletionTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE nodes (id TEXT PRIMARY KEY)`,
		`CREATE TABLE service_instances (id TEXT PRIMARY KEY, node_id TEXT NOT NULL, deleted_at INTEGER)`,
		`CREATE TABLE node_heartbeats (node_id TEXT NOT NULL)`,
		`CREATE TABLE node_metrics (node_id TEXT NOT NULL)`,
		`CREATE TABLE accelerator_metrics (node_id TEXT NOT NULL)`,
		`CREATE TABLE accelerators (node_id TEXT NOT NULL)`,
		`CREATE TABLE node_diagnostics (node_id TEXT NOT NULL)`,
		`CREATE TABLE service_events (node_id TEXT)`,
		`CREATE TABLE system_events (object_type TEXT NOT NULL, object_id TEXT NOT NULL)`,
		`CREATE TABLE compute_pool_nodes (node_id TEXT NOT NULL)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create table: %v", err)
		}
	}
	return sqlDB
}

func seedNodeDeletionRow(t *testing.T, sqlDB *sql.DB, nodeID string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO nodes (id) VALUES (?)`, nodeID); err != nil {
		t.Fatalf("seed node: %v", err)
	}
}

func assertNodeDeletionCount(t *testing.T, sqlDB *sql.DB, table, column, value string, want int64) {
	t.Helper()
	var count int64
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM `+table+` WHERE `+column+` = ?`, value).Scan(&count); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	if count != want {
		t.Fatalf("expected %s count %d, got %d", table, want, count)
	}
}
