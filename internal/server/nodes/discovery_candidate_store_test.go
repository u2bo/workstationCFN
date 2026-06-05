package nodes

import (
	"database/sql"
	"encoding/json"
	"testing"

	_ "modernc.org/sqlite"
)

func TestUpsertDiscoveryCandidateInsertsAndUpdatesByIP(t *testing.T) {
	sqlDB := newDiscoveryCandidateStoreTestDB(t)

	first, err := UpsertDiscoveryCandidate(sqlDB, UpsertDiscoveryCandidateRequest{
		NewID:     "cand_1",
		NowMillis: 1000,
		TouchSeen: true,
		Candidate: DiscoveryCandidateInput{
			ScanJobID:    "scan_1",
			Source:       "scan",
			Hostname:     "worker-1",
			IP:           " 10.1.1.20 ",
			OSType:       "linux",
			NodeType:     "cpu",
			Reachability: "reachable",
			Notes:        "ssh reachable",
			Metadata:     map[string]any{"open_ports": []any{float64(22)}},
		},
	})
	if err != nil {
		t.Fatalf("insert candidate: %v", err)
	}
	if first.InvalidIP || first.ID != "cand_1" {
		t.Fatalf("unexpected insert result: %+v", first)
	}
	assertDiscoveryCandidateRow(t, sqlDB, "cand_1", "discovered", "worker-1", "10.1.1.20", "scan_1", "", 1000, true)

	second, err := UpsertDiscoveryCandidate(sqlDB, UpsertDiscoveryCandidateRequest{
		NewID:     "cand_2",
		NowMillis: 900,
		TouchSeen: true,
		Candidate: DiscoveryCandidateInput{
			ScanJobID:        "scan_2",
			Source:           "scan",
			IP:               "10.1.1.20",
			OSType:           "ubuntu",
			NodeType:         "gpu",
			Status:           "discovered",
			LastJoinTokenID:  "join_1",
			RegisteredNodeID: "node_1",
			Metadata:         map[string]any{"open_ports": []any{float64(22), float64(3389)}},
		},
	})
	if err != nil {
		t.Fatalf("update candidate: %v", err)
	}
	if second.ID != "cand_1" {
		t.Fatalf("expected update to reuse existing ID, got %+v", second)
	}
	assertDiscoveryCandidateRow(t, sqlDB, "cand_1", "discovered", "worker-1", "10.1.1.20", "scan_2", "join_1", 1001, true)
}

func TestUpsertDiscoveryCandidatePreservesInvitedAndRegisteredState(t *testing.T) {
	sqlDB := newDiscoveryCandidateStoreTestDB(t)
	if _, err := sqlDB.Exec(`
INSERT INTO node_discovery_candidates (
  id, scan_job_id, source, hostname, ip, os_type, node_type, status, reachability,
  notes, last_error, last_join_token_id, registered_node_id, confidence_score,
  management_protocol, open_ports_json, evidence_json, metadata_json, last_seen_at, created_at, updated_at
) VALUES (
  'cand_invited', 'scan_old', 'scan', 'old-host', '10.1.1.30', 'linux', 'gpu', 'invited', 'reachable',
  'old note', 'old error', 'join_old', '', 0.5, 'ssh', '[22]', '{"old":true}', '{"metadata":true}', 1000, 1000, 1000
)`); err != nil {
		t.Fatalf("seed existing candidate: %v", err)
	}

	result, err := UpsertDiscoveryCandidate(sqlDB, UpsertDiscoveryCandidateRequest{
		NewID:     "cand_new",
		NowMillis: 2000,
		TouchSeen: false,
		Candidate: DiscoveryCandidateInput{
			ScanJobID: "scan_new",
			Source:    "scan",
			IP:        "10.1.1.30",
			OSType:    "linux",
			NodeType:  "cpu",
			Status:    "discovered",
		},
	})
	if err != nil {
		t.Fatalf("update invited candidate: %v", err)
	}
	if result.ID != "cand_invited" {
		t.Fatalf("expected existing candidate ID, got %+v", result)
	}
	assertDiscoveryCandidateRow(t, sqlDB, "cand_invited", "invited", "old-host", "10.1.1.30", "scan_new", "join_old", 1000, false)
}

func TestUpsertDiscoveryCandidateReportsBlankIP(t *testing.T) {
	sqlDB := newDiscoveryCandidateStoreTestDB(t)
	result, err := UpsertDiscoveryCandidate(sqlDB, UpsertDiscoveryCandidateRequest{
		NewID:     "cand_blank",
		NowMillis: 1000,
		Candidate: DiscoveryCandidateInput{IP: " "},
	})
	if err != nil {
		t.Fatalf("blank IP should be reported without DB error: %v", err)
	}
	if !result.InvalidIP {
		t.Fatalf("expected invalid IP result, got %+v", result)
	}
}

func TestMarkDiscoveryCandidateRegisteredUpdatesCandidateByJoinToken(t *testing.T) {
	sqlDB := newDiscoveryCandidateStoreTestDB(t)
	if _, err := sqlDB.Exec(`
INSERT INTO node_discovery_candidates (
  id, scan_job_id, source, hostname, ip, os_type, node_type, status, reachability,
  notes, last_error, last_join_token_id, registered_node_id, confidence_score,
  management_protocol, open_ports_json, evidence_json, metadata_json, last_seen_at, created_at, updated_at
) VALUES (
  'cand_1', 'scan_1', 'scan', 'old-host', '10.1.1.20', 'linux', 'cpu', 'invited', 'reachable',
  'old note', 'install failed', 'join_1', '', 0.75, 'ssh', '[22]', '{"old":true}', '{}', 1000, 1000, 1000
)`); err != nil {
		t.Fatalf("seed candidate: %v", err)
	}

	err := MarkDiscoveryCandidateRegistered(sqlDB, MarkDiscoveryCandidateRegisteredRequest{
		TokenID:   "join_1",
		NodeID:    "node_1",
		NowMillis: 2000,
		Hostname:  "new-host",
		IP:        "10.1.1.21",
		OSType:    "win",
		NodeType:  "npu",
	})
	if err != nil {
		t.Fatalf("mark candidate registered: %v", err)
	}

	var row struct {
		Status           string
		Hostname         string
		IP               string
		OSType           string
		NodeType         string
		Reachability     string
		LastError        sql.NullString
		RegisteredNodeID string
		LastSeenAt       int64
		UpdatedAt        int64
	}
	if err := sqlDB.QueryRow(`
SELECT status, hostname, ip, os_type, node_type, reachability, last_error, registered_node_id, last_seen_at, updated_at
FROM node_discovery_candidates WHERE id = 'cand_1'`).Scan(
		&row.Status, &row.Hostname, &row.IP, &row.OSType, &row.NodeType, &row.Reachability, &row.LastError,
		&row.RegisteredNodeID, &row.LastSeenAt, &row.UpdatedAt,
	); err != nil {
		t.Fatalf("query candidate: %v", err)
	}
	if row.Status != "registered" || row.Hostname != "new-host" || row.IP != "10.1.1.21" || row.OSType != "windows" || row.NodeType != "npu" {
		t.Fatalf("unexpected identity fields after registration: %+v", row)
	}
	if row.Reachability != "reachable" || row.LastError.Valid || row.RegisteredNodeID != "node_1" || row.LastSeenAt != 2000 || row.UpdatedAt != 2000 {
		t.Fatalf("unexpected state fields after registration: %+v", row)
	}
}

func TestMarkDiscoveryCandidateRegisteredPreservesExistingHostnameAndIPWhenBlank(t *testing.T) {
	sqlDB := newDiscoveryCandidateStoreTestDB(t)
	if _, err := sqlDB.Exec(`
INSERT INTO node_discovery_candidates (
  id, scan_job_id, source, hostname, ip, os_type, node_type, status, reachability,
  notes, last_error, last_join_token_id, registered_node_id, confidence_score,
  management_protocol, open_ports_json, evidence_json, metadata_json, last_seen_at, created_at, updated_at
) VALUES (
  'cand_1', 'scan_1', 'scan', 'old-host', '10.1.1.20', 'linux', 'cpu', 'invited', 'reachable',
  'old note', 'install failed', 'join_1', '', 0.75, 'ssh', '[22]', '{"old":true}', '{}', 1000, 1000, 1000
)`); err != nil {
		t.Fatalf("seed candidate: %v", err)
	}

	err := MarkDiscoveryCandidateRegistered(sqlDB, MarkDiscoveryCandidateRegisteredRequest{
		TokenID:   "join_1",
		NodeID:    "node_1",
		NowMillis: 2000,
		Hostname:  "",
		IP:        "",
		OSType:    "linux",
		NodeType:  "gpu",
	})
	if err != nil {
		t.Fatalf("mark candidate registered: %v", err)
	}

	var hostname, ip string
	if err := sqlDB.QueryRow(`SELECT hostname, ip FROM node_discovery_candidates WHERE id = 'cand_1'`).Scan(&hostname, &ip); err != nil {
		t.Fatalf("query candidate: %v", err)
	}
	if hostname != "old-host" || ip != "10.1.1.20" {
		t.Fatalf("expected hostname/ip to be preserved, got hostname=%q ip=%q", hostname, ip)
	}
}

func TestMarkDiscoveryCandidateInvitedStoresJoinToken(t *testing.T) {
	sqlDB := newDiscoveryCandidateStoreTestDB(t)
	if _, err := sqlDB.Exec(`
INSERT INTO node_discovery_candidates (
  id, scan_job_id, source, hostname, ip, os_type, node_type, status, reachability,
  notes, last_error, last_join_token_id, registered_node_id, confidence_score,
  management_protocol, open_ports_json, evidence_json, metadata_json, last_seen_at, created_at, updated_at
) VALUES (
  'cand_1', 'scan_1', 'scan', 'worker-1', '10.1.1.20', 'linux', 'cpu', 'discovered', 'reachable',
  '', '', '', '', 0.75, 'ssh', '[22]', '{}', '{}', 1000, 1000, 1000
)`); err != nil {
		t.Fatalf("seed candidate: %v", err)
	}

	err := MarkDiscoveryCandidateInvited(sqlDB, MarkDiscoveryCandidateInvitedRequest{
		CandidateID: "cand_1",
		TokenID:     "join_1",
		NowMillis:   2000,
	})
	if err != nil {
		t.Fatalf("mark candidate invited: %v", err)
	}

	var status, joinTokenID string
	var updatedAt int64
	if err := sqlDB.QueryRow(`SELECT status, last_join_token_id, updated_at FROM node_discovery_candidates WHERE id = 'cand_1'`).Scan(&status, &joinTokenID, &updatedAt); err != nil {
		t.Fatalf("query candidate: %v", err)
	}
	if status != "invited" || joinTokenID != "join_1" || updatedAt != 2000 {
		t.Fatalf("unexpected invited row: status=%q join=%q updated=%d", status, joinTokenID, updatedAt)
	}
}

func TestDiscoveryCandidateByIDDecodesRecord(t *testing.T) {
	sqlDB := newDiscoveryCandidateStoreTestDB(t)
	if _, err := sqlDB.Exec(`
INSERT INTO node_discovery_candidates (
  id, scan_job_id, source, hostname, ip, os_type, node_type, status, reachability,
  notes, last_error, last_join_token_id, registered_node_id, confidence_score,
  management_protocol, open_ports_json, evidence_json, metadata_json, last_seen_at, created_at, updated_at
) VALUES (
  'cand_1', 'scan_1', 'scan', 'worker-1', '10.1.1.20', 'linux', 'gpu', 'discovered', 'reachable',
  'ssh reachable', '', 'join_1', 'node_1', 0.85, 'ssh', '[22,3389]', '{"os_type":"linux"}', '{"open_ports":[22]}', 1500, 1000, 2000
)`); err != nil {
		t.Fatalf("seed candidate: %v", err)
	}

	got, err := DiscoveryCandidateByID(sqlDB, "cand_1")
	if err != nil {
		t.Fatalf("get candidate: %v", err)
	}
	if got.ID != "cand_1" || got.ScanJobID != "scan_1" || got.Hostname != "worker-1" || got.ManagementProtocol != "ssh" {
		t.Fatalf("unexpected identity fields: %+v", got)
	}
	if len(got.OpenPorts) != 2 || got.OpenPorts[0] != 22 || got.OpenPorts[1] != 3389 {
		t.Fatalf("unexpected open ports: %+v", got.OpenPorts)
	}
	if got.Evidence["os_type"] != "linux" || got.Metadata["open_ports"] == nil {
		t.Fatalf("expected decoded json maps, got evidence=%+v metadata=%+v", got.Evidence, got.Metadata)
	}
	if got.LastSeenAtMillis == nil || *got.LastSeenAtMillis != 1500 || got.CreatedAtMillis != 1000 || got.UpdatedAtMillis != 2000 {
		t.Fatalf("unexpected timestamps: %+v", got)
	}
}

func TestListDiscoveryCandidatesDefaultsToManualAndLatestScan(t *testing.T) {
	sqlDB := newDiscoveryCandidateStoreTestDB(t)
	seedDiscoveryScanJobs(t, sqlDB)
	seedDiscoveryCandidateForList(t, sqlDB, "cand_manual", "", "manual", "manual", 3000)
	seedDiscoveryCandidateForList(t, sqlDB, "cand_latest", "scan_new", "scan", "discovered", 2000)
	seedDiscoveryCandidateForList(t, sqlDB, "cand_old_scan", "scan_old", "scan", "discovered", 4000)

	result, err := ListDiscoveryCandidates(sqlDB, ListDiscoveryCandidatesRequest{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list candidates: %v", err)
	}
	if result.Total != 2 {
		t.Fatalf("total=%d, want 2", result.Total)
	}
	if len(result.Items) != 2 || result.Items[0].ID != "cand_manual" || result.Items[1].ID != "cand_latest" {
		t.Fatalf("unexpected default list: %+v", result.Items)
	}
}

func TestListDiscoveryCandidatesFiltersByScanJobAndPaginates(t *testing.T) {
	sqlDB := newDiscoveryCandidateStoreTestDB(t)
	seedDiscoveryScanJobs(t, sqlDB)
	seedDiscoveryCandidateForList(t, sqlDB, "cand_a", "scan_old", "scan", "discovered", 1000)
	seedDiscoveryCandidateForList(t, sqlDB, "cand_b", "scan_old", "scan", "discovered", 3000)
	seedDiscoveryCandidateForList(t, sqlDB, "cand_c", "scan_old", "scan", "discovered", 2000)
	seedDiscoveryCandidateForList(t, sqlDB, "cand_other", "scan_new", "scan", "discovered", 4000)

	result, err := ListDiscoveryCandidates(sqlDB, ListDiscoveryCandidatesRequest{Page: 2, PageSize: 1, ScanJobID: " scan_old "})
	if err != nil {
		t.Fatalf("list scan candidates: %v", err)
	}
	if result.Total != 3 {
		t.Fatalf("total=%d, want 3", result.Total)
	}
	if len(result.Items) != 1 || result.Items[0].ID != "cand_c" {
		t.Fatalf("unexpected paged list: %+v", result.Items)
	}
}

func TestDiscoveryCandidateIDForJoinTokenReturnsLatestCandidate(t *testing.T) {
	sqlDB := newDiscoveryCandidateStoreTestDB(t)
	seedDiscoveryCandidateWithJoinToken(t, sqlDB, "cand_old", "join_1", 1000)
	seedDiscoveryCandidateWithJoinToken(t, sqlDB, "cand_new", "join_1", 2000)
	seedDiscoveryCandidateWithJoinToken(t, sqlDB, "cand_other", "join_other", 3000)

	id, err := DiscoveryCandidateIDForJoinToken(sqlDB, "join_1")
	if err != nil {
		t.Fatalf("lookup candidate by join token: %v", err)
	}
	if id != "cand_new" {
		t.Fatalf("candidate id=%q, want cand_new", id)
	}
}

func TestDiscoveryCandidateIDForJoinTokenReturnsBlankForMissingOrBlankToken(t *testing.T) {
	sqlDB := newDiscoveryCandidateStoreTestDB(t)
	for _, tokenID := range []string{"missing", " "} {
		id, err := DiscoveryCandidateIDForJoinToken(sqlDB, tokenID)
		if err != nil {
			t.Fatalf("lookup %q: %v", tokenID, err)
		}
		if id != "" {
			t.Fatalf("expected blank candidate id for %q, got %q", tokenID, id)
		}
	}
}

func newDiscoveryCandidateStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`
CREATE TABLE node_discovery_candidates (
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
)`); err != nil {
		t.Fatalf("create candidate table: %v", err)
	}
	if _, err := sqlDB.Exec(`
CREATE TABLE discovery_scan_jobs (
  id TEXT PRIMARY KEY,
  subnet TEXT NOT NULL,
  node_type TEXT NOT NULL,
  status TEXT NOT NULL,
  candidate_count INTEGER NOT NULL DEFAULT 0,
  scanned_count INTEGER NOT NULL DEFAULT 0,
  failed_count INTEGER NOT NULL DEFAULT 0,
  progress_percent REAL NOT NULL DEFAULT 0,
  error_message TEXT,
  cancel_requested_at INTEGER,
  created_by TEXT,
  created_at INTEGER NOT NULL,
  finished_at INTEGER
)`); err != nil {
		t.Fatalf("create scan job table: %v", err)
	}
	return sqlDB
}

func seedDiscoveryCandidateWithJoinToken(t *testing.T, sqlDB *sql.DB, id, joinTokenID string, updatedAt int64) {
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

func seedDiscoveryScanJobs(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	if _, err := sqlDB.Exec(`
INSERT INTO discovery_scan_jobs (id, subnet, node_type, status, created_at)
VALUES
  ('scan_old', '10.1.1.0/24', 'cpu', 'completed', 1000),
  ('scan_new', '10.1.2.0/24', 'gpu', 'completed', 2000)
`); err != nil {
		t.Fatalf("seed scan jobs: %v", err)
	}
}

func seedDiscoveryCandidateForList(t *testing.T, sqlDB *sql.DB, id, scanJobID, source, status string, updatedAt int64) {
	t.Helper()
	if _, err := sqlDB.Exec(`
INSERT INTO node_discovery_candidates (
  id, scan_job_id, source, hostname, ip, os_type, node_type, status, reachability,
  notes, last_error, last_join_token_id, registered_node_id, confidence_score,
  management_protocol, open_ports_json, evidence_json, metadata_json, last_seen_at, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, 'linux', 'cpu', ?, 'reachable', '', '', '', '', 0.75, 'ssh', '[22]', '{}', '{}', ?, ?, ?)`,
		id,
		sqlNullString(scanJobID),
		source,
		id+"-host",
		"10.1.1."+id[len(id)-1:],
		status,
		updatedAt,
		updatedAt-500,
		updatedAt,
	); err != nil {
		t.Fatalf("seed candidate %s: %v", id, err)
	}
}

func assertDiscoveryCandidateRow(t *testing.T, sqlDB *sql.DB, id, status, hostname, ip, scanJobID, joinTokenID string, lastSeenAt int64, requireOpenPorts bool) {
	t.Helper()
	var row struct {
		Status          string
		Hostname        sql.NullString
		IP              string
		ScanJobID       sql.NullString
		LastJoinTokenID sql.NullString
		LastSeenAt      sql.NullInt64
		OpenPortsJSON   string
		EvidenceJSON    string
		UpdatedAt       int64
	}
	if err := sqlDB.QueryRow(`
SELECT status, hostname, ip, scan_job_id, last_join_token_id, last_seen_at, open_ports_json, evidence_json, updated_at
FROM node_discovery_candidates WHERE id = ?`, id).Scan(
		&row.Status, &row.Hostname, &row.IP, &row.ScanJobID, &row.LastJoinTokenID,
		&row.LastSeenAt, &row.OpenPortsJSON, &row.EvidenceJSON, &row.UpdatedAt,
	); err != nil {
		t.Fatalf("query candidate row: %v", err)
	}
	if row.Status != status || row.Hostname.String != hostname || row.IP != ip || row.ScanJobID.String != scanJobID || row.LastJoinTokenID.String != joinTokenID {
		t.Fatalf("unexpected row values: %+v", row)
	}
	if !row.LastSeenAt.Valid || row.LastSeenAt.Int64 != lastSeenAt {
		t.Fatalf("last_seen_at=%+v, want %d", row.LastSeenAt, lastSeenAt)
	}
	var openPorts []int
	if err := json.Unmarshal([]byte(row.OpenPortsJSON), &openPorts); err != nil {
		t.Fatalf("parse open ports: %v", err)
	}
	if requireOpenPorts && len(openPorts) == 0 {
		t.Fatalf("expected open port evidence, got %q", row.OpenPortsJSON)
	}
	var evidence map[string]any
	if err := json.Unmarshal([]byte(row.EvidenceJSON), &evidence); err != nil {
		t.Fatalf("parse evidence: %v", err)
	}
	if evidence["os_type"] == "" {
		t.Fatalf("expected enriched evidence, got %+v", evidence)
	}
}
