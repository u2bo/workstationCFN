package nodes

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestSetNodeSchedulingStateIsolatesNode(t *testing.T) {
	sqlDB := newSchedulingStoreTestDB(t)
	seedSchedulingNode(t, sqlDB, "node_1")

	err := SetNodeSchedulingState(sqlDB, SetNodeSchedulingStateRequest{
		NodeID:    "node_1",
		Isolate:   true,
		Reason:    " maintenance ",
		UserID:    "user_1",
		NowMillis: 2000,
	})
	if err != nil {
		t.Fatalf("isolate node: %v", err)
	}

	row := schedulingNodeState(t, sqlDB, "node_1")
	if row.SchedulingState != "isolated" || row.IsolationReason.String != "maintenance" || row.IsolatedBy.String != "user_1" {
		t.Fatalf("unexpected isolated state: %+v", row)
	}
	if !row.IsolatedAt.Valid || row.IsolatedAt.Int64 != 2000 || row.UpdatedAt != 2000 {
		t.Fatalf("unexpected isolated timestamps: %+v", row)
	}
}

func TestSetNodeSchedulingStateRestoresNodeAndClearsIsolationFields(t *testing.T) {
	sqlDB := newSchedulingStoreTestDB(t)
	seedSchedulingNode(t, sqlDB, "node_1")
	if _, err := sqlDB.Exec(`UPDATE nodes SET scheduling_state='isolated', isolation_reason='maintenance', isolated_at=1000, isolated_by='user_1', updated_at=1000 WHERE id='node_1'`); err != nil {
		t.Fatalf("seed isolated state: %v", err)
	}

	err := SetNodeSchedulingState(sqlDB, SetNodeSchedulingStateRequest{
		NodeID:    "node_1",
		Isolate:   false,
		NowMillis: 2000,
	})
	if err != nil {
		t.Fatalf("restore node: %v", err)
	}

	row := schedulingNodeState(t, sqlDB, "node_1")
	if row.SchedulingState != "active" || row.IsolationReason.Valid || row.IsolatedAt.Valid || row.IsolatedBy.Valid {
		t.Fatalf("expected isolation fields to be cleared, got %+v", row)
	}
	if row.UpdatedAt != 2000 {
		t.Fatalf("updated_at=%d, want 2000", row.UpdatedAt)
	}
}

func TestSetNodeSchedulingStateUsesDefaultIsolationReason(t *testing.T) {
	sqlDB := newSchedulingStoreTestDB(t)
	seedSchedulingNode(t, sqlDB, "node_1")

	err := SetNodeSchedulingState(sqlDB, SetNodeSchedulingStateRequest{
		NodeID:    "node_1",
		Isolate:   true,
		UserID:    "user_1",
		NowMillis: 2000,
	})
	if err != nil {
		t.Fatalf("isolate node: %v", err)
	}

	row := schedulingNodeState(t, sqlDB, "node_1")
	if row.IsolationReason.String != "manual isolation" {
		t.Fatalf("default reason=%q", row.IsolationReason.String)
	}
}

func newSchedulingStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`
CREATE TABLE nodes (
  id TEXT PRIMARY KEY,
  scheduling_state TEXT NOT NULL DEFAULT 'active',
  isolation_reason TEXT,
  isolated_at INTEGER,
  isolated_by TEXT,
  updated_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create nodes table: %v", err)
	}
	return sqlDB
}

func seedSchedulingNode(t *testing.T, sqlDB *sql.DB, id string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO nodes (id, scheduling_state, updated_at) VALUES (?, 'active', 1000)`, id); err != nil {
		t.Fatalf("seed node: %v", err)
	}
}

func schedulingNodeState(t *testing.T, sqlDB *sql.DB, id string) struct {
	SchedulingState string
	IsolationReason sql.NullString
	IsolatedAt      sql.NullInt64
	IsolatedBy      sql.NullString
	UpdatedAt       int64
} {
	t.Helper()
	var row struct {
		SchedulingState string
		IsolationReason sql.NullString
		IsolatedAt      sql.NullInt64
		IsolatedBy      sql.NullString
		UpdatedAt       int64
	}
	if err := sqlDB.QueryRow(`SELECT scheduling_state, isolation_reason, isolated_at, isolated_by, updated_at FROM nodes WHERE id = ?`, id).Scan(
		&row.SchedulingState,
		&row.IsolationReason,
		&row.IsolatedAt,
		&row.IsolatedBy,
		&row.UpdatedAt,
	); err != nil {
		t.Fatalf("query node: %v", err)
	}
	return row
}
