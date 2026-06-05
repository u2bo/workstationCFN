package nodes

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestSeedControlPlaneNodeUpsertsManagedControlPlane(t *testing.T) {
	sqlDB := newControlPlaneSeedTestDB(t)
	seed := ControlPlaneNodeSeed{
		Hostname:    "wcfn-host",
		IP:          "10.1.2.3",
		OS:          "linux",
		OSVersion:   "linux",
		Arch:        "amd64",
		K3sNodeName: "wcfn-k3s",
		K3sReady:    true,
		NowMillis:   1234,
	}

	if err := SeedControlPlaneNode(sqlDB, seed); err != nil {
		t.Fatalf("seed control-plane node: %v", err)
	}
	assertControlPlaneNode(t, sqlDB, "wcfn-host", "10.1.2.3", "wcfn-k3s", 1)

	if _, err := sqlDB.Exec(`
UPDATE nodes
SET node_role='worker', node_type='gpu', status='offline', scheduling_state='isolated',
    isolation_reason='test', isolated_by='tester', agent_online=1, agent_token_hash='hash'
WHERE id='node_control_plane'`); err != nil {
		t.Fatalf("mutate control-plane node: %v", err)
	}

	seed.Hostname = "wcfn-host-2"
	seed.IP = ""
	seed.K3sNodeName = "wcfn-host-2"
	seed.K3sReady = false
	seed.NowMillis = 5678
	if err := SeedControlPlaneNode(sqlDB, seed); err != nil {
		t.Fatalf("reseed control-plane node: %v", err)
	}
	assertControlPlaneNode(t, sqlDB, "wcfn-host-2", "", "wcfn-host-2", 0)
}

func newControlPlaneSeedTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`
CREATE TABLE nodes (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  hostname TEXT,
  ip TEXT,
  os TEXT,
  os_version TEXT,
  arch TEXT,
  node_type TEXT NOT NULL,
  node_role TEXT NOT NULL DEFAULT 'worker',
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
)`); err != nil {
		t.Fatalf("create nodes table: %v", err)
	}
	return sqlDB
}

func assertControlPlaneNode(t *testing.T, sqlDB *sql.DB, name, ip, k3sNodeName string, k3sReady int64) {
	t.Helper()
	var row struct {
		Name            string
		Hostname        string
		IP              sql.NullString
		NodeType        string
		NodeRole        string
		Status          string
		LabelsJSON      string
		K3sNodeName     string
		K3sReady        int64
		AgentOnline     int64
		AgentTokenHash  sql.NullString
		SchedulingState string
		IsolationReason sql.NullString
	}
	if err := sqlDB.QueryRow(`
SELECT name, hostname, ip, node_type, node_role, status, labels_json, k8s_node_name, k8s_ready,
       agent_online, agent_token_hash, scheduling_state, isolation_reason
FROM nodes WHERE id='node_control_plane'`).Scan(
		&row.Name, &row.Hostname, &row.IP, &row.NodeType, &row.NodeRole, &row.Status, &row.LabelsJSON,
		&row.K3sNodeName, &row.K3sReady, &row.AgentOnline, &row.AgentTokenHash, &row.SchedulingState, &row.IsolationReason,
	); err != nil {
		t.Fatalf("query control-plane node: %v", err)
	}
	if row.Name != name || row.Hostname != name || row.IP.String != ip || row.IP.Valid != (ip != "") {
		t.Fatalf("unexpected identity: %+v", row)
	}
	if row.NodeType != "cpu" || row.NodeRole != "control-plane" || row.Status != "online" {
		t.Fatalf("unexpected role/status: %+v", row)
	}
	if row.K3sNodeName != k3sNodeName || row.K3sReady != k3sReady {
		t.Fatalf("unexpected k3s state: %+v", row)
	}
	if row.AgentOnline != 0 || row.AgentTokenHash.Valid || row.SchedulingState != "active" || row.IsolationReason.Valid {
		t.Fatalf("expected managed control-plane reset, got %+v", row)
	}
	if row.LabelsJSON == "" || row.LabelsJSON == "{}" {
		t.Fatalf("expected managed labels, got %q", row.LabelsJSON)
	}
}
