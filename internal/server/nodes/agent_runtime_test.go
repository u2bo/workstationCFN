package nodes

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestAgentRuntimeUploadInstallReportResolvesJoinTokenAndCandidate(t *testing.T) {
	sqlDB := newAgentRuntimeTestDB(t)
	seedRegistrationToken(t, sqlDB, "join_1", "hash_join_1", "worker join", 0, 5000, int64Ptr(3), 1000, nil)
	seedAgentRuntimeCandidateWithJoinToken(t, sqlDB, "cand_1", "join_1", 1200)

	runtime := AgentRuntime{
		DB:             sqlDB,
		NowMillis:      func(context.Context) int64 { return 3000 },
		TokenNowMillis: func() int64 { return 3000 },
		NewID: func(prefix string) (string, error) {
			return prefix + "_1", nil
		},
		HashToken: func(value string) string { return "hash_" + value },
	}

	resp, err := runtime.UploadInstallReport(context.Background(), AgentInstallReportUploadRequest{
		RegistrationToken: "join_1",
		Hostname:          "worker-1",
		IP:                "10.1.1.20",
		OSType:            "linux",
		NodeType:          "cpu",
		Phase:             "install",
		Status:            "failed",
		Summary:           "k3s failed",
	}, "")
	if err != nil {
		t.Fatalf("upload install report: %v", err)
	}
	if resp.ID != "air_1" || resp.CandidateID != "cand_1" || resp.JoinTokenID != "join_1" {
		t.Fatalf("unexpected response: %+v", resp)
	}

	var candidateID, joinTokenID, status string
	if err := sqlDB.QueryRow(`SELECT candidate_id, join_token_id, status FROM agent_install_reports WHERE id = 'air_1'`).Scan(&candidateID, &joinTokenID, &status); err != nil {
		t.Fatalf("query install report: %v", err)
	}
	if candidateID != "cand_1" || joinTokenID != "join_1" || status != "failed" {
		t.Fatalf("unexpected stored report: candidate=%q join=%q status=%q", candidateID, joinTokenID, status)
	}
}

func TestAgentRuntimeUploadInstallReportRejectsUnauthorizedNodeScopedRequest(t *testing.T) {
	sqlDB := newAgentRuntimeTestDB(t)
	runtime := AgentRuntime{
		DB:                   sqlDB,
		NowMillis:            func(context.Context) int64 { return 3000 },
		TokenNowMillis:       func() int64 { return 3000 },
		NewID:                func(prefix string) (string, error) { return prefix + "_1", nil },
		AgentAuthorizedToken: func(nodeID, token string) bool { return false },
	}

	_, err := runtime.UploadInstallReport(context.Background(), AgentInstallReportUploadRequest{
		NodeID: "node_1",
		Phase:  "install",
		Status: "running",
	}, "bad_token")
	if err == nil {
		t.Fatal("expected unauthorized error")
	}
	apiErr, ok := err.(interface{ Error() string })
	if !ok || apiErr.Error() == "" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAgentRuntimeRegisterAgentCreatesNodeConsumesTokenAndMarksCandidate(t *testing.T) {
	sqlDB := newAgentRuntimeTestDB(t)
	seedRegistrationToken(t, sqlDB, "join_1", "hash_join_1", "worker join", 0, 5000, int64Ptr(3), 1000, nil)
	seedAgentRuntimeCandidateWithJoinToken(t, sqlDB, "cand_1", "join_1", 1200)

	ensuredNodeID := ""
	runtime := AgentRuntime{
		DB:             sqlDB,
		NowMillis:      func(context.Context) int64 { return 3000 },
		TokenNowMillis: func() int64 { return 3000 },
		NewID: func(prefix string) (string, error) {
			return map[string]string{"node": "node_1", "diag": "diag_1"}[prefix], nil
		},
		NewToken:  func(prefix string) (string, error) { return "agent_token_1", nil },
		HashToken: func(value string) string { return "hash_" + value },
		EnsureNodeInDefaultPool: func(_ context.Context, nodeID string) error {
			ensuredNodeID = nodeID
			return nil
		},
	}

	resp, err := runtime.RegisterAgent(context.Background(), AgentRegisterRequest{
		RegistrationToken: "join_1",
		Hostname:          "worker-1",
		IP:                "10.1.1.20",
		OS:                "linux",
		OSVersion:         "Ubuntu 24.04",
		Arch:              "amd64",
		K8sNodeName:       "worker-1",
		AgentVersion:      "0.1.0",
		NodeType:          "cpu",
	})
	if err != nil {
		t.Fatalf("register agent: %v", err)
	}
	if resp.NodeID != "node_1" || resp.AgentToken != "agent_token_1" || ensuredNodeID != "node_1" {
		t.Fatalf("unexpected response or pool hook: resp=%+v ensured=%q", resp, ensuredNodeID)
	}

	var usedCount int64
	if err := sqlDB.QueryRow(`SELECT used_count FROM agent_registration_tokens WHERE id = 'join_1'`).Scan(&usedCount); err != nil {
		t.Fatalf("query token usage: %v", err)
	}
	if usedCount != 1 {
		t.Fatalf("used_count=%d, want 1", usedCount)
	}

	var registeredNodeID, status string
	if err := sqlDB.QueryRow(`SELECT registered_node_id, status FROM node_discovery_candidates WHERE id = 'cand_1'`).Scan(&registeredNodeID, &status); err != nil {
		t.Fatalf("query candidate: %v", err)
	}
	if registeredNodeID != "node_1" || status != "registered" {
		t.Fatalf("unexpected candidate state: node=%q status=%q", registeredNodeID, status)
	}
}

func newAgentRuntimeTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	statements := []string{
		`CREATE TABLE agent_registration_tokens (
  id TEXT PRIMARY KEY,
  token_hash TEXT NOT NULL UNIQUE,
  name TEXT,
  expires_at INTEGER NOT NULL,
  used_count INTEGER NOT NULL DEFAULT 0,
  max_uses INTEGER,
  created_by TEXT,
  created_at INTEGER NOT NULL,
  revoked_at INTEGER
)`,
		`CREATE TABLE node_discovery_candidates (
  id TEXT PRIMARY KEY,
  scan_job_id TEXT,
  source TEXT NOT NULL,
  hostname TEXT,
  ip TEXT NOT NULL UNIQUE,
  os_type TEXT NOT NULL,
  node_type TEXT NOT NULL,
  status TEXT NOT NULL,
  reachability TEXT NOT NULL,
  notes TEXT,
  last_error TEXT,
  last_join_token_id TEXT,
  registered_node_id TEXT,
  confidence_score REAL NOT NULL DEFAULT 0,
  management_protocol TEXT,
  open_ports_json TEXT NOT NULL DEFAULT '[]',
  evidence_json TEXT NOT NULL DEFAULT '{}',
  metadata_json TEXT NOT NULL DEFAULT '{}',
  last_seen_at INTEGER,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`,
		`CREATE TABLE agent_install_reports (
  id TEXT PRIMARY KEY,
  node_id TEXT,
  candidate_id TEXT,
  join_token_id TEXT,
  hostname TEXT,
  ip TEXT,
  os_type TEXT,
  node_type TEXT,
  phase TEXT NOT NULL,
  status TEXT NOT NULL,
  summary TEXT,
  checks_json TEXT NOT NULL,
  logs_excerpt TEXT,
  remediation TEXT,
  started_at INTEGER,
  finished_at INTEGER,
  created_at INTEGER NOT NULL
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
  labels_json TEXT NOT NULL,
  k8s_node_name TEXT,
  k8s_ready INTEGER NOT NULL DEFAULT 0,
  agent_version TEXT,
  agent_online INTEGER NOT NULL DEFAULT 0,
  agent_token_hash TEXT,
  last_heartbeat_at INTEGER,
  joined_at INTEGER,
  scheduling_state TEXT,
  isolation_reason TEXT,
  isolated_at INTEGER,
  isolated_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`,
		`CREATE TABLE node_diagnostics (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  check_key TEXT NOT NULL,
  status TEXT NOT NULL,
  severity TEXT NOT NULL,
  message TEXT NOT NULL,
  checked_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
)`,
	}
	for _, stmt := range statements {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create schema: %v", err)
		}
	}
	return sqlDB
}

func seedAgentRuntimeCandidateWithJoinToken(t *testing.T, sqlDB *sql.DB, id, joinTokenID string, updatedAt int64) {
	t.Helper()
	if _, err := sqlDB.Exec(`
INSERT INTO node_discovery_candidates (
  id, scan_job_id, source, hostname, ip, os_type, node_type, status, reachability,
  notes, last_error, last_join_token_id, registered_node_id, confidence_score,
  management_protocol, open_ports_json, evidence_json, metadata_json, last_seen_at, created_at, updated_at
) VALUES (?, '', 'scan', ?, ?, 'linux', 'cpu', 'invited', 'reachable', '', '', ?, '', 0.75, 'ssh', '[22]', '{}', '{}', ?, ?, ?)`,
		id,
		id+"-host",
		"10.1.2."+id[len(id)-1:],
		joinTokenID,
		updatedAt,
		updatedAt-500,
		updatedAt,
	); err != nil {
		t.Fatalf("seed candidate %s: %v", id, err)
	}
}
