package nodes

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestRegisterAgentNodeCreatesWorkerNodeAndInitialDiagnostic(t *testing.T) {
	sqlDB := newAgentRegistrationStoreTestDB(t)

	err := RegisterAgentNode(sqlDB, RegisterAgentNodeRequest{
		NodeID:             "node_1",
		Name:               "worker-1",
		Hostname:           "worker-1",
		IP:                 "10.1.1.20",
		OS:                 "linux",
		OSVersion:          "Ubuntu 24.04",
		Arch:               "amd64",
		NodeType:           "bad",
		K3sNodeName:        "worker-1",
		AgentVersion:       "0.1.0",
		AgentTokenHash:     "agent_hash_1",
		DiagnosticID:       "diag_1",
		NowMillis:          2000,
		DiagnosticMessage:  "Agent registered and online",
		DiagnosticSeverity: "info",
	})
	if err != nil {
		t.Fatalf("register agent node: %v", err)
	}

	var node struct {
		ID              string
		Name            string
		Hostname        string
		IP              string
		NodeType        string
		NodeRole        string
		Status          string
		LabelsJSON      string
		K8sNodeName     string
		K3sReady        bool
		AgentVersion    string
		AgentOnline     bool
		AgentTokenHash  string
		LastHeartbeatAt int64
		JoinedAt        int64
		SchedulingState string
		CreatedAt       int64
		UpdatedAt       int64
	}
	if err := sqlDB.QueryRow(`
SELECT id, name, hostname, ip, node_type, node_role, status, labels_json,
       k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash,
       last_heartbeat_at, joined_at, scheduling_state, created_at, updated_at
FROM nodes WHERE id = 'node_1'`).Scan(
		&node.ID,
		&node.Name,
		&node.Hostname,
		&node.IP,
		&node.NodeType,
		&node.NodeRole,
		&node.Status,
		&node.LabelsJSON,
		&node.K8sNodeName,
		&node.K3sReady,
		&node.AgentVersion,
		&node.AgentOnline,
		&node.AgentTokenHash,
		&node.LastHeartbeatAt,
		&node.JoinedAt,
		&node.SchedulingState,
		&node.CreatedAt,
		&node.UpdatedAt,
	); err != nil {
		t.Fatalf("query node: %v", err)
	}
	if node.ID != "node_1" || node.Name != "worker-1" || node.NodeRole != "worker" || node.Status != "online" {
		t.Fatalf("unexpected node identity/state: %+v", node)
	}
	if node.NodeType != "gpu" || node.LabelsJSON != "{}" || node.K8sNodeName != "worker-1" || !node.K3sReady || !node.AgentOnline {
		t.Fatalf("unexpected node defaults: %+v", node)
	}
	if node.AgentTokenHash != "agent_hash_1" || node.LastHeartbeatAt != 2000 || node.JoinedAt != 2000 || node.CreatedAt != 2000 || node.UpdatedAt != 2000 {
		t.Fatalf("unexpected node token/timestamps: %+v", node)
	}

	var diagnostic struct {
		NodeID   string
		CheckKey string
		Status   string
		Severity string
		Message  string
		Checked  int64
		Created  int64
	}
	if err := sqlDB.QueryRow(`SELECT node_id, check_key, status, severity, message, checked_at, created_at FROM node_diagnostics WHERE id = 'diag_1'`).Scan(
		&diagnostic.NodeID,
		&diagnostic.CheckKey,
		&diagnostic.Status,
		&diagnostic.Severity,
		&diagnostic.Message,
		&diagnostic.Checked,
		&diagnostic.Created,
	); err != nil {
		t.Fatalf("query diagnostic: %v", err)
	}
	if diagnostic.NodeID != "node_1" || diagnostic.CheckKey != "agent.heartbeat" || diagnostic.Status != "passing" || diagnostic.Severity != "info" {
		t.Fatalf("unexpected diagnostic state: %+v", diagnostic)
	}
	if diagnostic.Message != "Agent registered and online" || diagnostic.Checked != 2000 || diagnostic.Created != 2000 {
		t.Fatalf("unexpected diagnostic details: %+v", diagnostic)
	}
}

func TestRegisterAgentNodeDefaultsNameToNodeIDAndRejectsRequiredFields(t *testing.T) {
	sqlDB := newAgentRegistrationStoreTestDB(t)
	if err := RegisterAgentNode(sqlDB, RegisterAgentNodeRequest{
		NodeID:         "node_1",
		AgentTokenHash: "agent_hash_1",
		NowMillis:      2000,
	}); err != nil {
		t.Fatalf("register minimal node: %v", err)
	}

	var name string
	if err := sqlDB.QueryRow(`SELECT name FROM nodes WHERE id = 'node_1'`).Scan(&name); err != nil {
		t.Fatalf("query node name: %v", err)
	}
	if name != "node_1" {
		t.Fatalf("name=%q, want node_1", name)
	}

	for _, req := range []RegisterAgentNodeRequest{
		{AgentTokenHash: "hash", NowMillis: 2000},
		{NodeID: "node_missing_hash", NowMillis: 2000},
		{NodeID: "node_missing_now", AgentTokenHash: "hash"},
	} {
		if err := RegisterAgentNode(sqlDB, req); err == nil {
			t.Fatalf("expected request %+v to be rejected", req)
		}
	}
}

func TestAgentTokenHashMatches(t *testing.T) {
	sqlDB := newAgentRegistrationStoreTestDB(t)
	if err := RegisterAgentNode(sqlDB, RegisterAgentNodeRequest{
		NodeID:         "node_1",
		AgentTokenHash: "hash_1",
		NowMillis:      2000,
	}); err != nil {
		t.Fatalf("register node: %v", err)
	}

	matched, err := AgentTokenHashMatches(sqlDB, "node_1", "hash_1")
	if err != nil {
		t.Fatalf("match token: %v", err)
	}
	if !matched {
		t.Fatalf("expected matching token")
	}

	matched, err = AgentTokenHashMatches(sqlDB, "node_1", "wrong")
	if err != nil {
		t.Fatalf("mismatch token: %v", err)
	}
	if matched {
		t.Fatalf("expected mismatching token to be rejected")
	}

	matched, err = AgentTokenHashMatches(sqlDB, "missing", "hash_1")
	if err != nil {
		t.Fatalf("missing node token: %v", err)
	}
	if matched {
		t.Fatalf("expected missing node to be rejected")
	}
}

func newAgentRegistrationStoreTestDB(t *testing.T) *sql.DB {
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
  node_role TEXT NOT NULL,
  status TEXT NOT NULL,
  labels_json TEXT NOT NULL,
  k8s_node_name TEXT,
  k8s_ready INTEGER NOT NULL,
  agent_version TEXT,
  agent_online INTEGER NOT NULL,
  agent_token_hash TEXT NOT NULL,
  last_heartbeat_at INTEGER,
  joined_at INTEGER,
  scheduling_state TEXT NOT NULL,
  isolation_reason TEXT,
  isolated_at INTEGER,
  isolated_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create nodes table: %v", err)
	}
	if _, err := sqlDB.Exec(`
CREATE TABLE node_diagnostics (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  check_key TEXT NOT NULL,
  status TEXT NOT NULL,
  severity TEXT NOT NULL,
  message TEXT,
  checked_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create node diagnostics table: %v", err)
	}
	return sqlDB
}
