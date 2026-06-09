package platform

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	_ "modernc.org/sqlite"
)

func TestBackupPolicyValidationRejectsBadSchedule(t *testing.T) {
	policy := validBackupPolicyForTest()
	policy.ScheduleType = "hourly"

	err := policy.Validate()
	if err == nil {
		t.Fatal("expected validation error")
	}
	var validationErr BackupPolicyValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected BackupPolicyValidationError, got %T: %v", err, err)
	}
	if !backupPolicyFieldErrorContains(validationErr.Fields, "schedule_type") {
		t.Fatalf("expected schedule_type field error, got %+v", validationErr.Fields)
	}
}

func TestBackupStoreGetOrDefaultPolicyUsesProductBackupDir(t *testing.T) {
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)

	policy, err := store.GetOrDefaultPolicy(context.Background(), RuntimeEnvironment{DataDir: "D:\\local\\data"}, 1234)
	if err != nil {
		t.Fatalf("get default policy: %v", err)
	}

	if policy.ID != DefaultBackupPolicyID || policy.BackupDir != "/data/backups" {
		t.Fatalf("unexpected default policy identity/dir: %+v", policy)
	}
	if policy.Enabled || policy.ScheduleType != "daily" || policy.ScheduleTime != "02:00" || policy.ScheduleWeekday != 1 {
		t.Fatalf("unexpected default schedule: %+v", policy)
	}
	if policy.RetentionCount != 7 || policy.RetentionDays != 30 || policy.CapacityWarningBytes != 5368709120 {
		t.Fatalf("unexpected default retention/capacity: %+v", policy)
	}
	if policy.CreatedAtMillis != 1234 || policy.UpdatedAtMillis != 1234 {
		t.Fatalf("unexpected default timestamps: %+v", policy)
	}
}

func TestBackupStoreUpsertPolicyThenGetOrDefaultPolicy(t *testing.T) {
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	lastRunAt := int64(1500)
	policy := BackupPolicy{
		ID:                   DefaultBackupPolicyID,
		Enabled:              true,
		ScheduleType:         "weekly",
		ScheduleTime:         "23:30",
		ScheduleWeekday:      5,
		RetentionCount:       9,
		RetentionDays:        45,
		BackupDir:            "/data/custom-backups",
		CapacityWarningBytes: 6 * 1024 * 1024 * 1024,
		LastRunAtMillis:      &lastRunAt,
		LastStatus:           string(JobSucceeded),
		CreatedAtMillis:      1000,
		UpdatedAtMillis:      2000,
		UpdatedBy:            "user_admin",
	}

	if err := store.UpsertPolicy(context.Background(), policy); err != nil {
		t.Fatalf("upsert policy: %v", err)
	}
	got, err := store.GetOrDefaultPolicy(context.Background(), RuntimeEnvironment{}, 3000)
	if err != nil {
		t.Fatalf("read policy: %v", err)
	}

	if !reflect.DeepEqual(got, policy) {
		t.Fatalf("policy mismatch:\n got: %+v\nwant: %+v", got, policy)
	}
}

func TestBackupStoreUpsertPolicyUpdatesRuntimeStatus(t *testing.T) {
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	firstRunAt := int64(1500)
	secondRunAt := int64(2500)
	policy := validBackupPolicyForTest()
	policy.LastRunAtMillis = &firstRunAt
	policy.LastStatus = string(JobSucceeded)

	if err := store.UpsertPolicy(context.Background(), policy); err != nil {
		t.Fatalf("insert policy: %v", err)
	}

	policy.LastRunAtMillis = &secondRunAt
	policy.LastStatus = string(JobFailed)
	policy.UpdatedAtMillis = 3000
	if err := store.UpsertPolicy(context.Background(), policy); err != nil {
		t.Fatalf("update policy runtime status: %v", err)
	}

	got, err := store.GetOrDefaultPolicy(context.Background(), RuntimeEnvironment{}, 4000)
	if err != nil {
		t.Fatalf("read policy: %v", err)
	}
	if got.LastRunAtMillis == nil || *got.LastRunAtMillis != secondRunAt {
		t.Fatalf("expected last_run_at %d, got %+v", secondRunAt, got.LastRunAtMillis)
	}
	if got.LastStatus != string(JobFailed) {
		t.Fatalf("expected last_status %q, got %q", JobFailed, got.LastStatus)
	}
}

func TestBackupStoreCreateAndListBackupJobs(t *testing.T) {
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)

	first := BackupJob{
		ID:              "backup_1",
		JobType:         BackupJobManual,
		Status:          JobPending,
		BackupFileName:  "backup_1.wsbak",
		BackupFilePath:  "/data/backups/backup_1.wsbak",
		BackupSizeBytes: 1024,
		BackupScope:     []string{"database"},
		CreatedBy:       "user_admin",
		CreatedAtMillis: 1000,
		UpdatedAtMillis: 1000,
	}
	second := first
	second.ID = "backup_2"
	second.JobType = BackupJobScheduled
	second.Status = JobRunning
	second.CreatedAtMillis = 2000
	second.UpdatedAtMillis = 2000

	if err := store.CreateBackupJob(context.Background(), first); err != nil {
		t.Fatalf("create first backup job: %v", err)
	}
	if err := store.CreateBackupJob(context.Background(), second); err != nil {
		t.Fatalf("create second backup job: %v", err)
	}

	list, err := store.ListBackupJobs(context.Background(), -1, -50)
	if err != nil {
		t.Fatalf("list backup jobs: %v", err)
	}
	if list.Total != 2 || list.Page != 1 || list.PageSize <= 0 {
		t.Fatalf("unexpected normalized list metadata: %+v", list)
	}
	if len(list.Items) != 2 || list.Items[0].ID != "backup_2" || list.Items[1].ID != "backup_1" {
		t.Fatalf("unexpected backup job order/items: %+v", list.Items)
	}
}

func TestBackupStoreJSONFieldsRoundTrip(t *testing.T) {
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	startedAt := int64(1111)
	finishedAt := int64(2222)
	job := BackupJob{
		ID:              "backup_json",
		JobType:         BackupJobManual,
		Status:          JobSucceeded,
		BackupFileName:  "quoted-backup.wsbak",
		BackupFilePath:  `/data/backups/quoted "backup".wsbak`,
		BackupSizeBytes: 4096,
		BackupScope:     []string{`database,"main"`, `assets\files`},
		Manifest: &BackupManifest{
			FormatVersion:       BackupFormatVersion,
			BackupID:            "backup_json",
			BackupType:          string(BackupJobManual),
			CreatedAt:           "2026-06-09T02:00:00Z",
			SourceHostname:      `host-"one"`,
			SourcePublicBaseURL: `https://example.test/app?x=1&name="ws"`,
			SchemaVersion:       21,
			BackupScope:         []string{`database,"main"`, `assets\files`},
			Notes:               `notes with "quotes", commas, and \slashes`,
		},
		Checksums: BackupChecksums{Files: []ChecksumFile{
			{Path: `db/main,"one".sqlite`, SHA256: "abc123", SizeBytes: 2048},
			{Path: `assets\file.json`, SHA256: "def456", SizeBytes: 2048},
		}},
		StartedAtMillis:  &startedAt,
		FinishedAtMillis: &finishedAt,
		CreatedBy:        "user_admin",
		CreatedAtMillis:  1000,
		UpdatedAtMillis:  2000,
	}

	if err := store.CreateBackupJob(context.Background(), job); err != nil {
		t.Fatalf("create backup job: %v", err)
	}
	got, err := store.GetBackupJob(context.Background(), job.ID)
	if err != nil {
		t.Fatalf("get backup job: %v", err)
	}

	if !reflect.DeepEqual(got, job) {
		t.Fatalf("job mismatch after JSON round-trip:\n got: %+v\nwant: %+v", got, job)
	}
}

func TestBackupStoreMarkBackupJobUpdatesStatusAndArtifacts(t *testing.T) {
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	startedAt := int64(1100)
	finishedAt := int64(1200)

	job := BackupJob{
		ID:              "backup_mark",
		JobType:         BackupJobManual,
		Status:          JobPending,
		BackupScope:     []string{"database"},
		CreatedBy:       "user_admin",
		CreatedAtMillis: 1000,
		UpdatedAtMillis: 1000,
	}
	if err := store.CreateBackupJob(context.Background(), job); err != nil {
		t.Fatalf("create backup job: %v", err)
	}

	job.Status = JobFailed
	job.BackupFileName = "backup_mark.wsbak"
	job.BackupFilePath = "/data/backups/backup_mark.wsbak"
	job.BackupSizeBytes = 8192
	job.Manifest = &BackupManifest{FormatVersion: BackupFormatVersion, BackupID: job.ID, BackupType: string(job.JobType)}
	job.Checksums = BackupChecksums{Files: []ChecksumFile{{Path: "backup_mark.wsbak", SHA256: "badc0ffee", SizeBytes: 8192}}}
	job.FailureReason = "checksum mismatch"
	job.StartedAtMillis = &startedAt
	job.FinishedAtMillis = &finishedAt
	job.UpdatedAtMillis = 1300

	if err := store.MarkBackupJob(context.Background(), job); err != nil {
		t.Fatalf("mark backup job: %v", err)
	}
	got, err := store.GetBackupJob(context.Background(), job.ID)
	if err != nil {
		t.Fatalf("get marked backup job: %v", err)
	}
	if !reflect.DeepEqual(got, job) {
		t.Fatalf("marked job mismatch:\n got: %+v\nwant: %+v", got, job)
	}
}

func TestBackupStoreMarkMissingBackupJobReturnsNoRows(t *testing.T) {
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)

	err := store.MarkBackupJob(context.Background(), BackupJob{
		ID:              "backup_missing",
		JobType:         BackupJobManual,
		Status:          JobFailed,
		CreatedAtMillis: 1000,
		UpdatedAtMillis: 2000,
	})
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestBackupStoreDeleteMissingBackupJobReturnsNoRows(t *testing.T) {
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)

	err := store.DeleteBackupJob(context.Background(), "backup_missing")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestBackupStoreEmptyChecksumsRoundTripUsesEmptyFiles(t *testing.T) {
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	job := BackupJob{
		ID:              "backup_empty_checksums",
		JobType:         BackupJobManual,
		Status:          JobSucceeded,
		BackupScope:     []string{"database"},
		CreatedBy:       "user_admin",
		CreatedAtMillis: 1000,
		UpdatedAtMillis: 1000,
	}

	if err := store.CreateBackupJob(context.Background(), job); err != nil {
		t.Fatalf("create backup job: %v", err)
	}
	got, err := store.GetBackupJob(context.Background(), job.ID)
	if err != nil {
		t.Fatalf("get backup job: %v", err)
	}
	if got.Checksums.Files == nil {
		t.Fatalf("expected empty checksum files slice, got nil")
	}
	if len(got.Checksums.Files) != 0 {
		t.Fatalf("expected no checksum files, got %+v", got.Checksums.Files)
	}
}

func TestBackupStoreGetBackupJobReturnsBadJSONError(t *testing.T) {
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)

	if _, err := sqlDB.Exec(`
INSERT INTO backup_jobs (
  id, job_type, status, backup_scope_json, manifest_json, checksum_json, created_at, updated_at
) VALUES (
  'backup_bad_json', 'manual', 'succeeded', '[]', '{"format_version":', '{}', 1000, 1000
);`); err != nil {
		t.Fatalf("insert bad JSON backup job: %v", err)
	}

	if _, err := store.GetBackupJob(context.Background(), "backup_bad_json"); err == nil {
		t.Fatal("expected bad JSON error")
	}
}

func newBackupStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	if _, err := sqlDB.Exec(`
CREATE TABLE backup_jobs (
  id TEXT PRIMARY KEY,
  job_type TEXT NOT NULL CHECK(job_type IN ('manual', 'scheduled', 'pre_restore_snapshot')),
  status TEXT NOT NULL CHECK(status IN ('pending', 'running', 'succeeded', 'failed', 'canceled')),
  backup_file_name TEXT NOT NULL DEFAULT '',
  backup_file_path TEXT NOT NULL DEFAULT '',
  backup_size_bytes INTEGER NOT NULL DEFAULT 0,
  backup_scope_json TEXT NOT NULL DEFAULT '[]',
  manifest_json TEXT NOT NULL DEFAULT '{}',
  checksum_json TEXT NOT NULL DEFAULT '{}',
  failure_reason TEXT NOT NULL DEFAULT '',
  started_at INTEGER,
  finished_at INTEGER,
  created_by TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE INDEX idx_backup_jobs_created_at ON backup_jobs(created_at DESC);
CREATE INDEX idx_backup_jobs_status ON backup_jobs(status, created_at DESC);
CREATE INDEX idx_backup_jobs_type ON backup_jobs(job_type, created_at DESC);

CREATE TABLE restore_jobs (
  id TEXT PRIMARY KEY,
  job_type TEXT NOT NULL CHECK(job_type IN ('validate', 'dry_run', 'restore_current', 'restore_migration')),
  status TEXT NOT NULL CHECK(status IN ('pending', 'running', 'succeeded', 'failed', 'canceled')),
  backup_job_id TEXT NOT NULL DEFAULT '',
  uploaded_file_path TEXT NOT NULL DEFAULT '',
  manifest_json TEXT NOT NULL DEFAULT '{}',
  precheck_report_json TEXT NOT NULL DEFAULT '{}',
  impact_summary_json TEXT NOT NULL DEFAULT '{}',
  failure_reason TEXT NOT NULL DEFAULT '',
  started_at INTEGER,
  finished_at INTEGER,
  created_by TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE backup_policies (
  id TEXT PRIMARY KEY,
  enabled INTEGER NOT NULL DEFAULT 0,
  schedule_type TEXT NOT NULL DEFAULT 'daily' CHECK(schedule_type IN ('daily', 'weekly')),
  schedule_time TEXT NOT NULL DEFAULT '02:00',
  schedule_weekday INTEGER NOT NULL DEFAULT 1,
  retention_count INTEGER NOT NULL DEFAULT 7,
  retention_days INTEGER NOT NULL DEFAULT 30,
  backup_dir TEXT NOT NULL DEFAULT '',
  capacity_warning_bytes INTEGER NOT NULL DEFAULT 5368709120,
  last_run_at INTEGER,
  last_status TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  updated_by TEXT NOT NULL DEFAULT ''
);`); err != nil {
		t.Fatalf("create backup store tables: %v", err)
	}
	return sqlDB
}

func validBackupPolicyForTest() BackupPolicy {
	return BackupPolicy{
		ID:                   DefaultBackupPolicyID,
		Enabled:              true,
		ScheduleType:         "daily",
		ScheduleTime:         "02:00",
		ScheduleWeekday:      1,
		RetentionCount:       7,
		RetentionDays:        30,
		BackupDir:            "/data/backups",
		CapacityWarningBytes: 5368709120,
		CreatedAtMillis:      1000,
		UpdatedAtMillis:      2000,
		UpdatedBy:            "user_admin",
	}
}

func backupPolicyFieldErrorContains(fields []FieldError, field string) bool {
	for _, item := range fields {
		if item.Field == field {
			return true
		}
	}
	return false
}
