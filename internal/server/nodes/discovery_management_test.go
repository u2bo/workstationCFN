package nodes

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"workstation-cfn/internal/server/httpapi"

	_ "modernc.org/sqlite"
)

func TestDiscoveryManagerCreateScanJobCreatesRecordAndResponse(t *testing.T) {
	sqlDB := newDiscoveryScanJobStoreTestDB(t)
	manager := DiscoveryManager{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 1500 },
		NewID: func(string) (string, error) {
			return "scan_1", nil
		},
	}

	job, err := manager.CreateScanJob(context.Background(), DiscoveryScanHTTPRequest{
		Subnet:   " 10.1.1.0/24 ",
		NodeType: "gpu",
	}, "user_1")
	if err != nil {
		t.Fatalf("create scan job: %v", err)
	}
	if job.ID != "scan_1" || job.Subnet != "10.1.1.0/24" || job.Status != "running" || job.NodeType != "gpu" {
		t.Fatalf("unexpected discovery scan job response: %+v", job)
	}
}

func TestDiscoveryManagerFinishGetCancelAndListScanJobs(t *testing.T) {
	sqlDB := newDiscoveryScanJobStoreTestDB(t)
	seq := 0
	manager := DiscoveryManager{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 2500 },
		NewID: func(string) (string, error) {
			seq++
			return fmt.Sprintf("scan_%d", seq), nil
		},
	}

	job, err := manager.CreateScanJob(context.Background(), DiscoveryScanHTTPRequest{
		Subnet:   "10.2.2.0/24",
		NodeType: "cpu",
	}, "user_1")
	if err != nil {
		t.Fatalf("create scan job: %v", err)
	}
	if err := manager.FinishScanJob(context.Background(), job.ID, "completed", 3, ""); err != nil {
		t.Fatalf("finish scan job: %v", err)
	}
	finished, err := manager.GetScanJob(job.ID)
	if err != nil {
		t.Fatalf("get finished scan job: %v", err)
	}
	if finished.Status != "completed" || finished.CandidateCount != 3 || finished.FinishedAt == nil {
		t.Fatalf("unexpected finished scan job: %+v", finished)
	}

	job2, err := manager.CreateScanJob(context.Background(), DiscoveryScanHTTPRequest{
		Subnet:   "10.2.3.0/24",
		NodeType: "gpu",
	}, "user_1")
	if err != nil {
		t.Fatalf("create second scan job: %v", err)
	}
	canceled, err := manager.CancelScanJob(context.Background(), job2.ID)
	if err != nil {
		t.Fatalf("cancel scan job: %v", err)
	}
	if canceled.Status != "cancel_requested" || canceled.CancelRequestedAt == nil {
		t.Fatalf("unexpected canceled scan job: %+v", canceled)
	}

	items, err := manager.ListScanJobs(10)
	if err != nil {
		t.Fatalf("list scan jobs: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 jobs, got %+v", items)
	}
}

func TestDiscoveryManagerCandidateByIDAndListAttachOnboarding(t *testing.T) {
	sqlDB := newDiscoveryManagerCandidateTestDB(t)
	if _, err := sqlDB.Exec(`
INSERT INTO discovery_scan_jobs (id, subnet, node_type, status, candidate_count, scanned_count, failed_count, progress_percent, created_by, created_at)
VALUES ('scan_1', '10.1.1.0/24', 'gpu', 'running', 0, 0, 0, 0, 'user_1', 1000)`); err != nil {
		t.Fatalf("seed scan job: %v", err)
	}
	if _, err := sqlDB.Exec(`
INSERT INTO node_discovery_candidates (
  id, scan_job_id, source, hostname, ip, os_type, node_type, status, reachability,
  notes, last_error, last_join_token_id, registered_node_id, confidence_score,
  management_protocol, open_ports_json, evidence_json, metadata_json, last_seen_at, created_at, updated_at
) VALUES (
  'cand_1', 'scan_1', 'scan', 'worker-1', '10.1.1.20', 'linux', 'gpu', 'invited', 'reachable',
  '', '', 'join_1', '', 0.8, 'ssh', '[22]', '{}', '{}', 1000, 1000, 1000
)`); err != nil {
		t.Fatalf("seed candidate: %v", err)
	}
	if _, err := sqlDB.Exec(`
INSERT INTO agent_install_reports (
  id, node_id, candidate_id, join_token_id, hostname, ip, os_type, node_type,
  phase, status, summary, checks_json, logs_excerpt, remediation, started_at, finished_at, created_at
) VALUES (
  'rpt_1', NULL, 'cand_1', 'join_1', 'worker-1', '10.1.1.20', 'linux', 'gpu',
  'install', 'failed', 'network failed', '[]', '', '', 1100, 1200, 1200
)`); err != nil {
		t.Fatalf("seed install report: %v", err)
	}

	manager := DiscoveryManager{DB: sqlDB}
	candidate, err := manager.CandidateByID("cand_1")
	if err != nil {
		t.Fatalf("candidate by id: %v", err)
	}
	if candidate.ID != "cand_1" || candidate.Onboarding["stage"] != "install_failed" {
		t.Fatalf("unexpected candidate onboarding: %+v", candidate)
	}

	items, total, err := manager.ListCandidates(1, 10, "scan_1")
	if err != nil {
		t.Fatalf("list candidates: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].Onboarding["stage"] != "install_failed" {
		t.Fatalf("unexpected candidate list: total=%d items=%+v", total, items)
	}
}

func TestDiscoveryManagerSetSchedulingStateUsesDecisionAndStore(t *testing.T) {
	sqlDB := newDiscoveryManagerSchedulingTestDB(t)
	if _, err := sqlDB.Exec(`INSERT INTO nodes (id, node_role, scheduling_state, updated_at) VALUES ('node_1', 'worker', 'active', 1000)`); err != nil {
		t.Fatalf("seed worker node: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO nodes (id, node_role, scheduling_state, updated_at) VALUES ('node_cp', 'control-plane', 'active', 1000)`); err != nil {
		t.Fatalf("seed control-plane node: %v", err)
	}

	manager := DiscoveryManager{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 2000 },
	}

	err := manager.SetSchedulingState(context.Background(), "node_1", true, "maintenance", "user_1")
	if err != nil {
		t.Fatalf("set worker scheduling state: %v", err)
	}
	row := schedulingNodeState(t, sqlDB, "node_1")
	if row.SchedulingState != "isolated" || row.IsolationReason.String != "maintenance" {
		t.Fatalf("unexpected isolated node row: %+v", row)
	}

	err = manager.SetSchedulingState(context.Background(), "node_cp", true, "maintenance", "user_1")
	if err == nil {
		t.Fatalf("expected control-plane isolation to fail")
	}
	var opErr NodeOperationError
	if !errors.As(err, &opErr) || opErr.Code != "CONTROL_PLANE_PROTECTED" {
		t.Fatalf("expected CONTROL_PLANE_PROTECTED, got %v", err)
	}
}

func TestNodeSchedulingStateAPIErrorMapsDomainErrors(t *testing.T) {
	notFound := NodeSchedulingStateAPIError(sql.ErrNoRows)
	var httpErr httpapi.HTTPError
	if !errors.As(notFound, &httpErr) {
		t.Fatalf("expected http error for sql.ErrNoRows, got %T", notFound)
	}
	if httpErr.Status != http.StatusNotFound || httpErr.Code != "NOT_FOUND" {
		t.Fatalf("unexpected not found mapping: %+v", httpErr)
	}

	protected := NodeSchedulingStateAPIError(NodeOperationError{Code: "CONTROL_PLANE_PROTECTED", Message: "control-plane node cannot be isolated"})
	httpErr = httpapi.HTTPError{}
	if !errors.As(protected, &httpErr) {
		t.Fatalf("expected http error for protected node, got %T", protected)
	}
	if httpErr.Status != http.StatusConflict || httpErr.Code != "CONTROL_PLANE_PROTECTED" {
		t.Fatalf("unexpected protected mapping: %+v", httpErr)
	}
}

func newDiscoveryManagerCandidateTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB := newDiscoveryCandidateStoreTestDB(t)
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

func newDiscoveryManagerSchedulingTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`
CREATE TABLE nodes (
  id TEXT PRIMARY KEY,
  node_role TEXT NOT NULL,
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
