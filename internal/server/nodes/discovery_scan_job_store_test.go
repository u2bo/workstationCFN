package nodes

import (
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"
)

func TestCreateAndGetDiscoveryScanJob(t *testing.T) {
	sqlDB := newDiscoveryScanJobStoreTestDB(t)

	job, err := CreateDiscoveryScanJob(sqlDB, CreateDiscoveryScanJobRequest{
		ID:        "scan_1",
		Subnet:    " 10.1.1.0/24 ",
		NodeType:  "bad",
		CreatedBy: "user_1",
		NowMillis: 1000,
	})
	if err != nil {
		t.Fatalf("create scan job: %v", err)
	}
	if job.ID != "scan_1" || job.Subnet != "10.1.1.0/24" || job.NodeType != "gpu" || job.Status != "running" {
		t.Fatalf("unexpected created job: %+v", job)
	}
	if job.CandidateCount != 0 || job.ScannedCount != 0 || job.FailedCount != 0 || job.ProgressPercent != 0 {
		t.Fatalf("unexpected created counters: %+v", job)
	}

	stored, err := DiscoveryScanJobByID(sqlDB, "scan_1")
	if err != nil {
		t.Fatalf("get scan job: %v", err)
	}
	if stored.ID != job.ID || stored.Subnet != job.Subnet || stored.NodeType != job.NodeType || stored.CreatedAtMillis != 1000 {
		t.Fatalf("stored job mismatch: got %+v from %+v", stored, job)
	}
}

func TestFinishAndCancelDiscoveryScanJob(t *testing.T) {
	sqlDB := newDiscoveryScanJobStoreTestDB(t)
	if _, err := CreateDiscoveryScanJob(sqlDB, CreateDiscoveryScanJobRequest{
		ID:        "scan_1",
		Subnet:    "10.1.1.0/24",
		NodeType:  "cpu",
		CreatedBy: "user_1",
		NowMillis: 1000,
	}); err != nil {
		t.Fatalf("create scan job: %v", err)
	}

	finished, err := FinishDiscoveryScanJob(sqlDB, FinishDiscoveryScanJobRequest{
		ID:             "scan_1",
		Status:         "failed",
		CandidateCount: 2,
		ErrorMessage:   " scan failed ",
		NowMillis:      2000,
	})
	if err != nil {
		t.Fatalf("finish scan job: %v", err)
	}
	if finished.Status != "failed" || finished.CandidateCount != 2 || finished.ScannedCount != 2 || finished.FailedCount != 1 || finished.ProgressPercent != 100 {
		t.Fatalf("unexpected finished job: %+v", finished)
	}
	if finished.ErrorMessage != "scan failed" || finished.FinishedAtMillis == nil || *finished.FinishedAtMillis != 2000 {
		t.Fatalf("unexpected finish metadata: %+v", finished)
	}

	unchanged, err := CancelDiscoveryScanJob(sqlDB, "scan_1", 3000)
	if err != nil {
		t.Fatalf("cancel finished scan job: %v", err)
	}
	if unchanged.Status != "failed" || unchanged.CancelRequestedAtMillis != nil {
		t.Fatalf("finished job should not be changed by cancel, got %+v", unchanged)
	}
}

func TestCancelDiscoveryScanJobMarksRunningJob(t *testing.T) {
	sqlDB := newDiscoveryScanJobStoreTestDB(t)
	if _, err := CreateDiscoveryScanJob(sqlDB, CreateDiscoveryScanJobRequest{
		ID:        "scan_1",
		Subnet:    "10.1.1.0/24",
		NodeType:  "cpu",
		CreatedBy: "user_1",
		NowMillis: 1000,
	}); err != nil {
		t.Fatalf("create scan job: %v", err)
	}

	canceled, err := CancelDiscoveryScanJob(sqlDB, "scan_1", 2000)
	if err != nil {
		t.Fatalf("cancel running scan job: %v", err)
	}
	if canceled.Status != "cancel_requested" || canceled.CancelRequestedAtMillis == nil || *canceled.CancelRequestedAtMillis != 2000 {
		t.Fatalf("unexpected canceled job: %+v", canceled)
	}
}

func TestListDiscoveryScanJobsOrdersByCreatedAt(t *testing.T) {
	sqlDB := newDiscoveryScanJobStoreTestDB(t)
	for _, seed := range []CreateDiscoveryScanJobRequest{
		{ID: "scan_old", Subnet: "10.1.1.0/24", NodeType: "cpu", CreatedBy: "user_1", NowMillis: 1000},
		{ID: "scan_new", Subnet: "10.1.2.0/24", NodeType: "gpu", CreatedBy: "user_1", NowMillis: 2000},
	} {
		if _, err := CreateDiscoveryScanJob(sqlDB, seed); err != nil {
			t.Fatalf("create scan job %s: %v", seed.ID, err)
		}
	}

	items, err := ListDiscoveryScanJobs(sqlDB, 50)
	if err != nil {
		t.Fatalf("list scan jobs: %v", err)
	}
	if len(items) != 2 || items[0].ID != "scan_new" || items[1].ID != "scan_old" {
		t.Fatalf("unexpected list ordering: %+v", items)
	}
}

func TestDiscoveryScanJobByIDReturnsNoRows(t *testing.T) {
	sqlDB := newDiscoveryScanJobStoreTestDB(t)
	_, err := DiscoveryScanJobByID(sqlDB, "missing")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func newDiscoveryScanJobStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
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
