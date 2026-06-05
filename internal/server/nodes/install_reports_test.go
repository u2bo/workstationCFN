package nodes

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestNormalizeOSType(t *testing.T) {
	cases := map[string]string{
		"":          "linux",
		"linux":     "linux",
		" WINDOWS ": "windows",
		"win":       "windows",
		"darwin":    "linux",
	}
	for input, want := range cases {
		if got := NormalizeOSType(input); got != want {
			t.Fatalf("NormalizeOSType(%q)=%q, want %q", input, got, want)
		}
	}
}

func TestNormalizeNodeType(t *testing.T) {
	cases := map[string]string{
		"":        "gpu",
		"cpu":     "cpu",
		" GPU ":   "gpu",
		"npu":     "npu",
		"unknown": "gpu",
	}
	for input, want := range cases {
		if got := NormalizeNodeType(input); got != want {
			t.Fatalf("NormalizeNodeType(%q)=%q, want %q", input, got, want)
		}
	}
}

func TestNormalizeInstallReportInput(t *testing.T) {
	checks := []map[string]any{{"key": "agent", "status": "ok"}}
	got := NormalizeInstallReportInput(InstallReportInput{
		NodeID:       " node_1 ",
		CandidateID:  " cand_1 ",
		Hostname:     " worker-1 ",
		IP:           " 10.1.1.10 ",
		OSType:       "win",
		NodeType:     "bad",
		Phase:        " ",
		Status:       " ",
		Summary:      " install running ",
		Checks:       checks,
		LogsExcerpt:  " log tail ",
		Remediation:  " restart service ",
		StartedAtMs:  100,
		FinishedAtMs: 200,
	})

	if got.NodeID != "node_1" || got.CandidateID != "cand_1" {
		t.Fatalf("expected IDs to be trimmed, got %+v", got)
	}
	if got.Hostname != "worker-1" || got.IP != "10.1.1.10" {
		t.Fatalf("expected host fields to be trimmed, got %+v", got)
	}
	if got.OSType != "windows" || got.NodeType != "gpu" {
		t.Fatalf("expected normalized os/node types, got %+v", got)
	}
	if got.Phase != "install" || got.Status != "running" {
		t.Fatalf("expected default phase/status, got %+v", got)
	}
	if got.Summary != "install running" || got.LogsExcerpt != "log tail" || got.Remediation != "restart service" {
		t.Fatalf("expected text fields to be trimmed, got %+v", got)
	}
	if len(got.Checks) != 1 || got.StartedAtMs != 100 || got.FinishedAtMs != 200 {
		t.Fatalf("expected checks and timestamps to be preserved, got %+v", got)
	}
}

func TestNormalizeInstallReportInputDefaultsChecksToEmptySlice(t *testing.T) {
	got := NormalizeInstallReportInput(InstallReportInput{})
	if got.Checks == nil {
		t.Fatalf("expected checks to default to empty slice, got nil")
	}
	if len(got.Checks) != 0 {
		t.Fatalf("expected empty checks, got %+v", got.Checks)
	}
}

func TestCreateAndListAgentInstallReports(t *testing.T) {
	sqlDB := newInstallReportStoreTestDB(t)

	created, err := CreateAgentInstallReport(sqlDB, AgentInstallReportRecord{
		ID:           "air_1",
		NodeID:       "node_1",
		CandidateID:  "cand_1",
		JoinTokenID:  "join_1",
		Hostname:     "worker-1",
		IP:           "10.1.1.20",
		OSType:       "linux",
		NodeType:     "cpu",
		Phase:        "install",
		Status:       "failed",
		Summary:      "k3s failed",
		Checks:       []map[string]any{{"key": "k3s", "status": "failed"}},
		LogsExcerpt:  "tail logs",
		Remediation:  "restart",
		StartedAtMs:  100,
		FinishedAtMs: 200,
		CreatedAtMs:  300,
	})
	if err != nil {
		t.Fatalf("create install report: %v", err)
	}
	if created.ID != "air_1" || created.NodeID != "node_1" || created.CandidateID != "cand_1" || created.JoinTokenID != "join_1" {
		t.Fatalf("unexpected created IDs: %+v", created)
	}
	if created.Status != "failed" || created.Summary != "k3s failed" || len(created.Checks) != 1 || created.StartedAtMs != 100 || created.FinishedAtMs != 200 || created.CreatedAtMs != 300 {
		t.Fatalf("unexpected created report: %+v", created)
	}

	byNode, err := ListAgentInstallReportsByNode(sqlDB, "node_1", 20)
	if err != nil {
		t.Fatalf("list by node: %v", err)
	}
	if len(byNode) != 1 || byNode[0].ID != "air_1" || byNode[0].Checks[0]["key"] != "k3s" {
		t.Fatalf("unexpected reports by node: %+v", byNode)
	}

	byCandidate, err := ListAgentInstallReportsByCandidate(sqlDB, "cand_1", 20)
	if err != nil {
		t.Fatalf("list by candidate: %v", err)
	}
	if len(byCandidate) != 1 || byCandidate[0].ID != "air_1" {
		t.Fatalf("unexpected reports by candidate: %+v", byCandidate)
	}
}

func TestLatestAgentInstallReportForCandidateUsesLastJoinToken(t *testing.T) {
	sqlDB := newInstallReportStoreTestDB(t)
	_, err := CreateAgentInstallReport(sqlDB, AgentInstallReportRecord{
		ID:          "air_old",
		CandidateID: "cand_1",
		Phase:       "install",
		Status:      "running",
		Checks:      []map[string]any{},
		CreatedAtMs: 100,
	})
	if err != nil {
		t.Fatalf("create old report: %v", err)
	}
	_, err = CreateAgentInstallReport(sqlDB, AgentInstallReportRecord{
		ID:          "air_token",
		JoinTokenID: "join_1",
		Phase:       "install",
		Status:      "failed",
		Summary:     "token report",
		Checks:      []map[string]any{},
		CreatedAtMs: 200,
	})
	if err != nil {
		t.Fatalf("create token report: %v", err)
	}

	latest, err := LatestAgentInstallReportForCandidate(sqlDB, "cand_1", "join_1")
	if err != nil {
		t.Fatalf("latest report: %v", err)
	}
	if latest == nil || latest.ID != "air_token" || latest.Summary != "token report" {
		t.Fatalf("expected latest token report, got %+v", latest)
	}
}

func TestInstallReportResponseFromRecord(t *testing.T) {
	response := InstallReportResponseFromRecord(AgentInstallReportRecord{
		ID:           "air_1",
		NodeID:       "node_1",
		CandidateID:  "cand_1",
		JoinTokenID:  "join_1",
		Hostname:     "worker-1",
		IP:           "10.1.1.10",
		OSType:       "linux",
		NodeType:     "cpu",
		Phase:        "install",
		Status:       "failed",
		Summary:      "k3s failed",
		Checks:       []map[string]any{{"key": "k3s_agent", "status": "failed"}},
		LogsExcerpt:  "tail",
		Remediation:  "restart",
		StartedAtMs:  100,
		FinishedAtMs: 200,
		CreatedAtMs:  300,
	})

	if response.ID != "air_1" || response.NodeID != "node_1" || response.CandidateID != "cand_1" || response.JoinTokenID != "join_1" {
		t.Fatalf("unexpected ids in response %+v", response)
	}
	if response.Phase != "install" || response.Status != "failed" || response.Summary != "k3s failed" {
		t.Fatalf("unexpected phase/status/summary in response %+v", response)
	}
	if response.StartedAt == nil || response.FinishedAt == nil {
		t.Fatalf("expected timestamps in response, got %+v", response)
	}
	if response.CreatedAt == "" || len(response.Checks) != 1 || response.Checks[0]["key"] != "k3s_agent" {
		t.Fatalf("unexpected response checks/timestamps %+v", response)
	}
}

func newInstallReportStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`
CREATE TABLE agent_install_reports (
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
  checks_json TEXT NOT NULL DEFAULT '[]',
  logs_excerpt TEXT,
  remediation TEXT,
  started_at INTEGER,
  finished_at INTEGER,
  created_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create agent install reports table: %v", err)
	}
	return sqlDB
}
