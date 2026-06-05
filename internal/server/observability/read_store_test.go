package observability

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestListPlatformLogsFiltersPaginatesAndParsesPayload(t *testing.T) {
	sqlDB := newPlatformLogReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO platform_logs (id, log_time, source_type, source_id, source_name, node_id, service_id, severity, category, message, payload_json, created_at) VALUES ('log_old', 1000, 'service_log', 'svc_1', 'task', 'node_1', 'svc_1', 'info', 'task', 'service started', '{"source":"task"}', 1000)`,
		`INSERT INTO platform_logs (id, log_time, source_type, source_id, source_name, node_id, service_id, severity, category, message, payload_json, created_at) VALUES ('log_match_old', 2000, 'service_event', 'svc_1', 'health', 'node_1', 'svc_1', 'error', 'health', 'image pull failed once', '{"reason":"pull"}', 2000)`,
		`INSERT INTO platform_logs (id, log_time, source_type, source_id, source_name, node_id, service_id, severity, category, message, payload_json, created_at) VALUES ('log_match_new', 3000, 'service_event', 'svc_1', 'health', 'node_1', 'svc_1', 'error', 'health', 'image pull failed twice', '{"reason":"pull"}', 3000)`,
		`INSERT INTO platform_logs (id, log_time, source_type, source_id, source_name, node_id, service_id, severity, category, message, payload_json, created_at) VALUES ('log_other_service', 4000, 'service_event', 'svc_2', 'health', 'node_1', 'svc_2', 'error', 'health', 'image pull failed elsewhere', '{}', 4000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed platform log: %v", err)
		}
	}

	got, err := ListPlatformLogs(sqlDB, PlatformLogFilter{
		Keyword:   "pull",
		ServiceID: "svc_1",
		Severity:  "error",
		Page:      1,
		PageSize:  1,
	})
	if err != nil {
		t.Fatalf("list platform logs: %v", err)
	}
	if got.Total != 2 || got.TotalPages != 2 || got.Page != 1 || got.PageSize != 1 {
		t.Fatalf("unexpected pagination: %+v", got)
	}
	if len(got.Items) != 1 || got.Items[0].ID != "log_match_new" || got.Items[0].LogTime != 3000 {
		t.Fatalf("unexpected first page items: %+v", got.Items)
	}
	if got.Items[0].Payload["reason"] != "pull" {
		t.Fatalf("payload was not parsed: %+v", got.Items[0].Payload)
	}
}

func TestRecentPlatformLogsAndSummaryReturnOperationalViews(t *testing.T) {
	sqlDB := newPlatformLogReadStoreTestDB(t)
	stmts := []string{
		`INSERT INTO platform_logs (id, log_time, source_type, severity, category, message, payload_json, created_at) VALUES ('log_info', 1000, 'service_log', 'info', 'task', 'started', '{}', 1000)`,
		`INSERT INTO platform_logs (id, log_time, source_type, severity, category, message, payload_json, created_at) VALUES ('log_error_old', 2000, 'service_event', 'error', 'health', 'failed old', '{}', 2000)`,
		`INSERT INTO platform_logs (id, log_time, source_type, severity, category, message, payload_json, created_at) VALUES ('log_error_new', 3000, 'service_event', 'error', 'health', 'failed new', '{}', 3000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed platform log: %v", err)
		}
	}

	recent, err := ListRecentPlatformLogs(sqlDB, 2)
	if err != nil {
		t.Fatalf("list recent platform logs: %v", err)
	}
	if len(recent) != 2 || recent[0].ID != "log_error_new" || recent[1].ID != "log_error_old" {
		t.Fatalf("unexpected recent logs: %+v", recent)
	}
	summary, err := PlatformLogSummary(sqlDB)
	if err != nil {
		t.Fatalf("platform log summary: %v", err)
	}
	if summary.Total != 3 || summary.BySeverity["error"] != 2 || summary.BySeverity["info"] != 1 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
}

func TestListAlertsUsesOperationalOrderingAndParsesPayload(t *testing.T) {
	sqlDB := newAlertReadStoreTestDB(t)
	seedAlertReadStoreRows(t, sqlDB)

	got, err := ListAlerts(sqlDB)
	if err != nil {
		t.Fatalf("list alerts: %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("unexpected alert count: %d", len(got))
	}
	wantOrder := []string{"alert_open_new", "alert_open_old", "alert_ack", "alert_resolved"}
	for i, want := range wantOrder {
		if got[i].ID != want {
			t.Fatalf("alert order[%d]=%q, want %q; got=%+v", i, got[i].ID, want, got)
		}
	}
	if got[0].Payload["node"] != "node_1" {
		t.Fatalf("payload was not parsed: %+v", got[0].Payload)
	}
}

func TestAlertByIDAndListAlertsByStatusReturnAlertReadModels(t *testing.T) {
	sqlDB := newAlertReadStoreTestDB(t)
	seedAlertReadStoreRows(t, sqlDB)

	alert, ok, err := AlertByID(sqlDB, "alert_ack")
	if err != nil {
		t.Fatalf("alert by id: %v", err)
	}
	if !ok || alert.ID != "alert_ack" || alert.AckedAt == nil || *alert.AckedAt != 2500 || alert.AckedBy != "usr_admin" {
		t.Fatalf("unexpected alert: ok=%v alert=%+v", ok, alert)
	}
	openAlerts, err := ListAlertsByStatus(sqlDB, "open", 1)
	if err != nil {
		t.Fatalf("list open alerts: %v", err)
	}
	if len(openAlerts) != 1 || openAlerts[0].ID != "alert_open_new" {
		t.Fatalf("unexpected open alerts: %+v", openAlerts)
	}
}

func TestListUnresolvedAlertsExcludesResolvedAlerts(t *testing.T) {
	sqlDB := newAlertReadStoreTestDB(t)
	seedAlertReadStoreRows(t, sqlDB)

	got, err := ListUnresolvedAlerts(sqlDB)
	if err != nil {
		t.Fatalf("list unresolved alerts: %v", err)
	}
	wantOrder := []string{"alert_open_new", "alert_open_old", "alert_ack"}
	if len(got) != len(wantOrder) {
		t.Fatalf("unexpected unresolved count: %d got=%+v", len(got), got)
	}
	for i, want := range wantOrder {
		if got[i].ID != want {
			t.Fatalf("unresolved alert order[%d]=%q, want %q; got=%+v", i, got[i].ID, want, got)
		}
	}
}

func TestUpsertAlertCreatesAndUpdatesByDedupeKey(t *testing.T) {
	sqlDB := newAlertReadStoreTestDB(t)

	err := UpsertAlert(sqlDB, UpsertAlertRequest{
		NewID:      "alert_new",
		NowMillis:  1000,
		Severity:   "warning",
		Category:   "node",
		SourceType: "node",
		SourceID:   "node_1",
		SourceName: "node-1",
		Title:      "node offline",
		Message:    "node heartbeat lost",
		DedupeKey:  "node::node_1::offline",
		Payload:    map[string]any{"node": "node_1"},
	})
	if err != nil {
		t.Fatalf("upsert new alert: %v", err)
	}
	alert, ok, err := AlertByID(sqlDB, "alert_new")
	if err != nil || !ok {
		t.Fatalf("alert by id after insert ok=%v err=%v", ok, err)
	}
	if alert.Status != "open" || alert.OccurrenceCount != 1 || alert.FirstSeenAt != 1000 || alert.LastSeenAt != 1000 {
		t.Fatalf("unexpected inserted alert: %+v", alert)
	}

	if _, err := sqlDB.Exec(`UPDATE alerts SET status='acknowledged', acked_at=1200, acked_by='usr_admin' WHERE id='alert_new'`); err != nil {
		t.Fatalf("mark alert acknowledged: %v", err)
	}
	err = UpsertAlert(sqlDB, UpsertAlertRequest{
		NewID:      "unused",
		NowMillis:  2000,
		Severity:   "error",
		Category:   "node",
		SourceType: "node",
		SourceID:   "node_1",
		SourceName: "node-1",
		Title:      "node offline",
		Message:    "node still offline",
		DedupeKey:  "node::node_1::offline",
		Payload:    map[string]any{"node": "node_1", "retry": true},
	})
	if err != nil {
		t.Fatalf("upsert existing alert: %v", err)
	}
	alert, ok, err = AlertByID(sqlDB, "alert_new")
	if err != nil || !ok {
		t.Fatalf("alert by id after update ok=%v err=%v", ok, err)
	}
	if alert.Status != "acknowledged" || alert.OccurrenceCount != 2 || alert.LastSeenAt != 2000 || alert.Message != "node still offline" || alert.Payload["retry"] != true {
		t.Fatalf("unexpected updated alert: %+v", alert)
	}
}

func TestResolveStaleActiveAlertsResolvesMissingOpenKeys(t *testing.T) {
	sqlDB := newAlertReadStoreTestDB(t)
	seedAlertReadStoreRows(t, sqlDB)

	if err := ResolveStaleActiveAlerts(sqlDB, map[string]bool{"node::new": true}, 7000); err != nil {
		t.Fatalf("resolve stale alerts: %v", err)
	}
	stale, ok, err := AlertByID(sqlDB, "alert_open_old")
	if err != nil || !ok {
		t.Fatalf("stale alert by id ok=%v err=%v", ok, err)
	}
	if stale.Status != "resolved" || stale.ResolvedAt == nil || *stale.ResolvedAt != 7000 {
		t.Fatalf("stale alert was not resolved: %+v", stale)
	}
	active, ok, err := AlertByID(sqlDB, "alert_open_new")
	if err != nil || !ok {
		t.Fatalf("active alert by id ok=%v err=%v", ok, err)
	}
	if active.Status != "open" {
		t.Fatalf("active alert should stay open: %+v", active)
	}
}

func TestUpdateAlertStatusRecordsActorAndTimestamp(t *testing.T) {
	sqlDB := newAlertReadStoreTestDB(t)
	seedAlertReadStoreRows(t, sqlDB)

	if err := UpdateAlertStatus(sqlDB, "alert_open_new", "acknowledged", "usr_admin", 8000); err != nil {
		t.Fatalf("ack alert: %v", err)
	}
	acked, ok, err := AlertByID(sqlDB, "alert_open_new")
	if err != nil || !ok {
		t.Fatalf("acked alert by id ok=%v err=%v", ok, err)
	}
	if acked.Status != "acknowledged" || acked.AckedAt == nil || *acked.AckedAt != 8000 || acked.AckedBy != "usr_admin" {
		t.Fatalf("unexpected acked alert: %+v", acked)
	}

	if err := UpdateAlertStatus(sqlDB, "alert_open_old", "resolved", "usr_ops", 9000); err != nil {
		t.Fatalf("resolve alert: %v", err)
	}
	resolved, ok, err := AlertByID(sqlDB, "alert_open_old")
	if err != nil || !ok {
		t.Fatalf("resolved alert by id ok=%v err=%v", ok, err)
	}
	if resolved.Status != "resolved" || resolved.ResolvedAt == nil || *resolved.ResolvedAt != 9000 || resolved.ResolvedBy != "usr_ops" {
		t.Fatalf("unexpected resolved alert: %+v", resolved)
	}
}

func TestRebuildPlatformLogsSnapshotBackfillsOperationalSources(t *testing.T) {
	sqlDB := newPlatformLogSnapshotStoreTestDB(t)
	stmts := []string{
		`INSERT INTO platform_logs (id, log_time, source_type, severity, category, message, payload_json, created_at) VALUES ('stale', 1, 'stale', 'info', 'general', 'stale row', '{}', 1)`,
		`INSERT INTO service_logs (id, service_id, source, message, created_at) VALUES ('svc_log_1', 'svc_1', 'runtime', 'service failed to start', 1000)`,
		`INSERT INTO service_events (id, service_id, node_id, severity, reason, message, source, occurred_at, created_at) VALUES ('evt_1', 'svc_1', 'node_1', 'warning', 'PULLING', 'image pulling', 'runtime', 2000, 2000)`,
		`INSERT INTO node_diagnostics (id, node_id, check_key, status, severity, message, checked_at, created_at) VALUES ('diag_1', 'node_1', 'docker', 'failed', 'error', 'docker unavailable', 3000, 3000)`,
		`INSERT INTO alerts (id, severity, category, source_type, source_id, source_name, title, message, status, dedupe_key, first_seen_at, last_seen_at, occurrence_count, payload_json, created_at, updated_at) VALUES ('alert_1', 'error', 'node', 'node', 'node_1', 'node-1', 'node offline', 'heartbeat lost', 'open', 'node::offline', 1000, 4000, 1, '{}', 1000, 4000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed snapshot source: %v", err)
		}
	}

	if err := RebuildPlatformLogsSnapshot(sqlDB); err != nil {
		t.Fatalf("rebuild platform logs snapshot: %v", err)
	}
	logs, err := ListRecentPlatformLogs(sqlDB, 10)
	if err != nil {
		t.Fatalf("list rebuilt logs: %v", err)
	}
	byID := map[string]PlatformLogRecord{}
	for _, item := range logs {
		byID[item.ID] = item
	}
	if _, ok := byID["stale"]; ok {
		t.Fatalf("stale platform log was not cleared: %+v", logs)
	}
	if byID["log_svc_log_1"].Severity != "error" || byID["log_svc_log_1"].ServiceID != "svc_1" {
		t.Fatalf("service log was not backfilled correctly: %+v", byID["log_svc_log_1"])
	}
	if byID["log_evt_1"].NodeID != "node_1" || byID["log_evt_1"].Category != "PULLING" {
		t.Fatalf("service event was not backfilled correctly: %+v", byID["log_evt_1"])
	}
	if byID["log_diag_1"].SourceType != "node_diagnostic" || byID["log_diag_1"].Payload["status"] != "failed" {
		t.Fatalf("node diagnostic was not backfilled correctly: %+v", byID["log_diag_1"])
	}
	if byID["log_alert_1"].SourceType != "alert" || byID["log_alert_1"].Payload["status"] != "open" {
		t.Fatalf("alert was not backfilled correctly: %+v", byID["log_alert_1"])
	}
}

func newPlatformLogReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE platform_logs (
  id TEXT PRIMARY KEY,
  log_time INTEGER NOT NULL,
  source_type TEXT NOT NULL,
  source_id TEXT,
  source_name TEXT,
  node_id TEXT,
  service_id TEXT,
  severity TEXT NOT NULL,
  category TEXT NOT NULL,
  message TEXT NOT NULL,
  payload_json TEXT NOT NULL DEFAULT '{}',
  created_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create platform log table: %v", err)
	}
	return sqlDB
}

func newPlatformLogSnapshotStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB := newPlatformLogReadStoreTestDB(t)
	stmts := []string{
		`CREATE TABLE service_logs (
  id TEXT PRIMARY KEY,
  service_id TEXT NOT NULL,
  source TEXT NOT NULL,
  message TEXT NOT NULL,
  created_at INTEGER NOT NULL
)`,
		`CREATE TABLE service_events (
  id TEXT PRIMARY KEY,
  service_id TEXT NOT NULL,
  node_id TEXT,
  severity TEXT NOT NULL,
  reason TEXT NOT NULL,
  message TEXT NOT NULL,
  source TEXT NOT NULL,
  occurred_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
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
		`CREATE TABLE alerts (
  id TEXT PRIMARY KEY,
  severity TEXT NOT NULL,
  category TEXT NOT NULL,
  source_type TEXT NOT NULL,
  source_id TEXT,
  source_name TEXT,
  title TEXT NOT NULL,
  message TEXT NOT NULL,
  status TEXT NOT NULL,
  dedupe_key TEXT NOT NULL,
  first_seen_at INTEGER NOT NULL,
  last_seen_at INTEGER NOT NULL,
  acked_at INTEGER,
  acked_by TEXT,
  resolved_at INTEGER,
  resolved_by TEXT,
  occurrence_count INTEGER NOT NULL DEFAULT 1,
  payload_json TEXT NOT NULL DEFAULT '{}',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create snapshot source table: %v", err)
		}
	}
	return sqlDB
}

func newAlertReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE alerts (
  id TEXT PRIMARY KEY,
  severity TEXT NOT NULL,
  category TEXT NOT NULL,
  source_type TEXT NOT NULL,
  source_id TEXT,
  source_name TEXT,
  title TEXT NOT NULL,
  message TEXT NOT NULL,
  status TEXT NOT NULL,
  dedupe_key TEXT NOT NULL,
  first_seen_at INTEGER NOT NULL,
  last_seen_at INTEGER NOT NULL,
  acked_at INTEGER,
  acked_by TEXT,
  resolved_at INTEGER,
  resolved_by TEXT,
  occurrence_count INTEGER NOT NULL DEFAULT 1,
  payload_json TEXT NOT NULL DEFAULT '{}',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create alert table: %v", err)
	}
	return sqlDB
}

func seedAlertReadStoreRows(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	stmts := []string{
		`INSERT INTO alerts (id, severity, category, source_type, source_id, source_name, title, message, status, dedupe_key, first_seen_at, last_seen_at, occurrence_count, payload_json, created_at, updated_at) VALUES ('alert_open_old', 'warning', 'node', 'node', 'node_1', 'node-1', 'old open', 'old open message', 'open', 'node::old', 1000, 2000, 1, '{}', 1000, 2000)`,
		`INSERT INTO alerts (id, severity, category, source_type, source_id, source_name, title, message, status, dedupe_key, first_seen_at, last_seen_at, occurrence_count, payload_json, created_at, updated_at) VALUES ('alert_open_new', 'error', 'node', 'node', 'node_1', 'node-1', 'new open', 'new open message', 'open', 'node::new', 1000, 3000, 2, '{"node":"node_1"}', 1000, 3000)`,
		`INSERT INTO alerts (id, severity, category, source_type, source_id, source_name, title, message, status, dedupe_key, first_seen_at, last_seen_at, acked_at, acked_by, occurrence_count, payload_json, created_at, updated_at) VALUES ('alert_ack', 'warning', 'service', 'service', 'svc_1', 'svc-1', 'acked', 'acked message', 'acknowledged', 'service::ack', 1000, 4000, 2500, 'usr_admin', 1, '{}', 1000, 4000)`,
		`INSERT INTO alerts (id, severity, category, source_type, source_id, source_name, title, message, status, dedupe_key, first_seen_at, last_seen_at, resolved_at, resolved_by, occurrence_count, payload_json, created_at, updated_at) VALUES ('alert_resolved', 'info', 'service', 'service', 'svc_2', 'svc-2', 'resolved', 'resolved message', 'resolved', 'service::resolved', 1000, 5000, 5500, 'usr_admin', 1, '{}', 1000, 5000)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("seed alert: %v", err)
		}
	}
}
