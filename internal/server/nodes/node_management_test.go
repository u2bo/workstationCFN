package nodes

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"testing"

	"workstation-cfn/internal/server/httpapi"

	_ "modernc.org/sqlite"
)

func TestNodeManagementUpdateLabelsPersistsAndReturnsDetail(t *testing.T) {
	sqlDB := newNodeManagementTestDB(t)
	seedNodeManagementNode(t, sqlDB, "node_1", "{}")

	manager := NodeManagement{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 2000 },
		Detail: func(nodeID string) (any, error) {
			row, err := GetNode(sqlDB, nodeID)
			if err != nil {
				return nil, err
			}
			return map[string]any{"id": row.ID, "labels_json": row.LabelsJSON}, nil
		},
	}

	item, err := manager.UpdateLabels(context.Background(), "node_1", map[string]any{"site": "lab-a"})
	if err != nil {
		t.Fatalf("update labels: %v", err)
	}
	detail := item.(map[string]any)
	if detail["id"] != "node_1" || detail["labels_json"] != `{"site":"lab-a"}` {
		t.Fatalf("unexpected detail: %+v", detail)
	}
	row, err := GetNode(sqlDB, "node_1")
	if err != nil {
		t.Fatalf("get node: %v", err)
	}
	if row.LabelsJSON != `{"site":"lab-a"}` || row.UpdatedAt != 2000 {
		t.Fatalf("unexpected stored node: %+v", row)
	}
}

func TestNodeManagementSetSchedulingStateReturnsDetailAndMapsDomainError(t *testing.T) {
	sqlDB := newNodeManagementTestDB(t)
	seedNodeManagementNode(t, sqlDB, "node_1", "{}")

	var got struct {
		NodeID  string
		Isolate bool
		Reason  string
		ActorID string
	}
	manager := NodeManagement{
		DB: sqlDB,
		Detail: func(nodeID string) (any, error) {
			return map[string]any{"id": nodeID, "scheduling_state": "isolated"}, nil
		},
		SetSchedulingState: func(_ context.Context, nodeID string, isolate bool, reason, actorID string) error {
			got = struct {
				NodeID  string
				Isolate bool
				Reason  string
				ActorID string
			}{nodeID, isolate, reason, actorID}
			return nil
		},
	}

	item, err := manager.SetScheduling(context.Background(), "node_1", true, "maintenance", "usr_admin")
	if err != nil {
		t.Fatalf("set scheduling: %v", err)
	}
	if got.NodeID != "node_1" || !got.Isolate || got.Reason != "maintenance" || got.ActorID != "usr_admin" {
		t.Fatalf("unexpected scheduling call: %+v", got)
	}
	detail := item.(map[string]any)
	if detail["scheduling_state"] != "isolated" {
		t.Fatalf("unexpected detail: %+v", detail)
	}

	manager.SetSchedulingState = func(context.Context, string, bool, string, string) error {
		return NodeOperationError{Code: "CONTROL_PLANE_PROTECTED", Message: "control-plane node cannot be isolated"}
	}
	_, err = manager.SetScheduling(context.Background(), "node_cp", true, "maintenance", "usr_admin")
	var apiErr httpapi.HTTPError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected httpapi.HTTPError, got %v", err)
	}
	if apiErr.Status != http.StatusConflict || apiErr.Code != "CONTROL_PLANE_PROTECTED" {
		t.Fatalf("unexpected api error: %+v", apiErr)
	}
}

func TestNodeManagementDeleteReturnsDetailErrorsAsAPIContract(t *testing.T) {
	sqlDB := newNodeManagementTestDB(t)
	seedNodeManagementNodeWithRole(t, sqlDB, "node_1", "{}", "worker")
	seedNodeManagementNodeWithRole(t, sqlDB, "node_cp", "{}", "control-plane")

	manager := NodeManagement{DB: sqlDB}

	if err := manager.Delete("node_1"); err != nil {
		t.Fatalf("delete worker node: %v", err)
	}
	if _, err := GetNode(sqlDB, "node_1"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected deleted node to be gone, got %v", err)
	}

	err := manager.Delete("node_cp")
	var apiErr httpapi.HTTPError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected httpapi.HTTPError, got %v", err)
	}
	if apiErr.Status != http.StatusConflict || apiErr.Code != "CONTROL_PLANE_PROTECTED" {
		t.Fatalf("unexpected api error: %+v", apiErr)
	}

	err = manager.Delete("missing")
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected httpapi.HTTPError for missing node, got %v", err)
	}
	if apiErr.Status != http.StatusNotFound || apiErr.Code != "NOT_FOUND" {
		t.Fatalf("unexpected missing-node api error: %+v", apiErr)
	}
}

func newNodeManagementTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE nodes (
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
)`); err != nil {
		t.Fatalf("create nodes table: %v", err)
	}
	for _, stmt := range []string{
		`CREATE TABLE service_instances (id TEXT PRIMARY KEY, node_id TEXT NOT NULL, deleted_at INTEGER)`,
		`CREATE TABLE node_heartbeats (node_id TEXT NOT NULL)`,
		`CREATE TABLE node_metrics (node_id TEXT NOT NULL)`,
		`CREATE TABLE accelerator_metrics (node_id TEXT NOT NULL)`,
		`CREATE TABLE accelerators (node_id TEXT NOT NULL)`,
		`CREATE TABLE node_diagnostics (node_id TEXT NOT NULL)`,
		`CREATE TABLE service_events (node_id TEXT)`,
		`CREATE TABLE system_events (object_type TEXT NOT NULL, object_id TEXT NOT NULL)`,
		`CREATE TABLE compute_pool_nodes (node_id TEXT NOT NULL)`,
	} {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create node management dependency table: %v", err)
		}
	}
	return sqlDB
}

func seedNodeManagementNode(t *testing.T, sqlDB *sql.DB, nodeID, labelsJSON string) {
	t.Helper()
	seedNodeManagementNodeWithRole(t, sqlDB, nodeID, labelsJSON, "worker")
}

func seedNodeManagementNodeWithRole(t *testing.T, sqlDB *sql.DB, nodeID, labelsJSON, role string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO nodes (id, name, node_role, labels_json, created_at, updated_at) VALUES (?, ?, ?, ?, 1000, 1000)`, nodeID, nodeID, role, labelsJSON); err != nil {
		t.Fatalf("seed node: %v", err)
	}
}
