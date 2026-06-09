package platform

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBackupServiceCreateManualBackupSnapshotsAndMarksSucceeded(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	backupDir := configureBackupServicePolicy(t, ctx, store)
	if _, err := sqlDB.ExecContext(ctx, `CREATE TABLE service_probe (id INTEGER PRIMARY KEY, name TEXT)`); err != nil {
		t.Fatalf("create probe table: %v", err)
	}
	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO service_probe (name) VALUES ('alpha')`); err != nil {
		t.Fatalf("insert probe row: %v", err)
	}

	var sawRunning bool
	service := BackupService{
		Store:          store,
		SQLDB:          sqlDB,
		Env:            RuntimeEnvironment{PublicBaseURL: "https://workstation.test"},
		PackageBuilder: BackupPackageBuilder{WorkDir: t.TempDir()},
		NowMillis:      fixedBackupClock(1000, 1100, 1200),
		NewID:          fixedBackupID("backup_manual_1"),
		SnapshotSQLite: func(ctx context.Context, db *sql.DB, targetPath string) error {
			job, err := store.GetBackupJob(ctx, "backup_manual_1")
			if err != nil {
				t.Fatalf("get running backup job: %v", err)
			}
			if job.Status != JobRunning {
				t.Fatalf("expected job to be running during snapshot, got %+v", job)
			}
			sawRunning = true
			return SnapshotSQLite(ctx, db, targetPath)
		},
	}

	job, err := service.CreateManualBackup(ctx, "user_admin")
	if err != nil {
		t.Fatalf("create manual backup: %v", err)
	}

	if !sawRunning {
		t.Fatal("expected service to persist running job before snapshot")
	}
	if job.ID != "backup_manual_1" || job.Status != JobSucceeded {
		t.Fatalf("unexpected returned job: %+v", job)
	}
	if job.BackupFileName != "workstation-cfn-backup-backup_manual_1.wsbak" {
		t.Fatalf("unexpected backup file name %q", job.BackupFileName)
	}
	if !strings.HasPrefix(job.BackupFilePath, backupDir) {
		t.Fatalf("expected package under policy backup dir %q, got %q", backupDir, job.BackupFilePath)
	}
	info, err := os.Stat(job.BackupFilePath)
	if err != nil {
		t.Fatalf("stat backup package: %v", err)
	}
	if info.Size() == 0 || job.BackupSizeBytes != info.Size() {
		t.Fatalf("expected non-empty package size, info=%d job=%d", info.Size(), job.BackupSizeBytes)
	}
	if job.Manifest == nil || job.Manifest.BackupID != job.ID || job.Manifest.FormatVersion != BackupFormatVersion {
		t.Fatalf("unexpected backup manifest: %+v", job.Manifest)
	}
	if len(job.Checksums.Files) == 0 {
		t.Fatalf("expected backup checksums to be recorded")
	}

	stored, err := store.GetBackupJob(ctx, job.ID)
	if err != nil {
		t.Fatalf("get stored backup job: %v", err)
	}
	if stored.Status != JobSucceeded || stored.BackupFilePath != job.BackupFilePath {
		t.Fatalf("expected stored succeeded job with package path, got %+v", stored)
	}
}

func TestBackupServiceCreateManualBackupSnapshotFailureMarksFailed(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	backupDir := configureBackupServicePolicy(t, ctx, store)
	service := BackupService{
		Store:          store,
		SQLDB:          sqlDB,
		PackageBuilder: BackupPackageBuilder{WorkDir: t.TempDir()},
		NowMillis:      fixedBackupClock(2000, 2100, 2200),
		NewID:          fixedBackupID("backup_snapshot_fail"),
		SnapshotSQLite: func(context.Context, *sql.DB, string) error {
			return errors.New("snapshot boom")
		},
	}

	job, err := service.CreateManualBackup(ctx, "user_admin")
	if err == nil {
		t.Fatal("expected snapshot failure")
	}
	if job.BackupFilePath != "" || job.BackupSizeBytes != 0 {
		t.Fatalf("failed backup must not return fake package data: %+v", job)
	}
	stored, getErr := store.GetBackupJob(ctx, "backup_snapshot_fail")
	if getErr != nil {
		t.Fatalf("get failed backup job: %v", getErr)
	}
	if stored.Status != JobFailed {
		t.Fatalf("expected failed job, got %+v", stored)
	}
	if !strings.Contains(stored.FailureReason, "snapshot boom") {
		t.Fatalf("expected explicit failure reason, got %q", stored.FailureReason)
	}
	if matches, globErr := filepath.Glob(filepath.Join(backupDir, "*.wsbak")); globErr != nil || len(matches) != 0 {
		t.Fatalf("expected no package files after snapshot failure, matches=%+v err=%v", matches, globErr)
	}
}

func TestBackupServiceCreateManualBackupMarkSucceededFailureCleansPackageAndMarksFailed(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	backupDir := configureBackupServicePolicy(t, ctx, store)
	if _, err := sqlDB.ExecContext(ctx, `
CREATE TRIGGER reject_backup_succeeded
BEFORE UPDATE ON backup_jobs
WHEN NEW.status = 'succeeded'
BEGIN
  SELECT RAISE(ABORT, 'mark succeeded boom');
END;`); err != nil {
		t.Fatalf("create reject succeeded trigger: %v", err)
	}
	service := BackupService{
		Store:          store,
		SQLDB:          sqlDB,
		PackageBuilder: BackupPackageBuilder{WorkDir: t.TempDir()},
		NowMillis:      fixedBackupClock(2300, 2400, 2500, 2600),
		NewID:          fixedBackupID("backup_mark_succeeded_fail"),
		SnapshotSQLite: SnapshotSQLite,
	}

	_, err := service.CreateManualBackup(ctx, "user_admin")
	if err == nil {
		t.Fatal("expected final mark succeeded failure")
	}
	if !strings.Contains(err.Error(), "failed to mark succeeded") {
		t.Errorf("expected mark succeeded context, got %v", err)
	}
	matches, globErr := filepath.Glob(filepath.Join(backupDir, "*.wsbak"))
	if globErr != nil {
		t.Fatalf("glob backup dir: %v", globErr)
	}
	if len(matches) != 0 {
		t.Errorf("expected package cleanup after final mark failure, got %+v", matches)
	}
	stored, getErr := store.GetBackupJob(ctx, "backup_mark_succeeded_fail")
	if getErr != nil {
		t.Fatalf("get backup job after mark failure: %v", getErr)
	}
	if stored.Status != JobFailed {
		t.Errorf("expected failed job after mark succeeded failure, got %+v", stored)
	}
	if strings.TrimSpace(stored.FailureReason) == "" {
		t.Errorf("expected failed job to keep explicit failure reason")
	}
}

func TestBackupServiceCreateManualBackupMarkSucceededFailureReportsFailedMarkFailure(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	backupDir := configureBackupServicePolicy(t, ctx, store)
	if _, err := sqlDB.ExecContext(ctx, `
CREATE TRIGGER reject_backup_status_update
BEFORE UPDATE ON backup_jobs
BEGIN
  SELECT RAISE(ABORT, 'mark anything boom');
END;`); err != nil {
		t.Fatalf("create reject update trigger: %v", err)
	}
	service := BackupService{
		Store:          store,
		SQLDB:          sqlDB,
		PackageBuilder: BackupPackageBuilder{WorkDir: t.TempDir()},
		NowMillis:      fixedBackupClock(2700, 2800, 2900, 3000),
		NewID:          fixedBackupID("backup_mark_failed_also_fails"),
		SnapshotSQLite: SnapshotSQLite,
	}

	_, err := service.CreateManualBackup(ctx, "user_admin")
	if err == nil {
		t.Fatal("expected mark succeeded and failed mark failure")
	}
	if !strings.Contains(err.Error(), "failed to mark succeeded") || !strings.Contains(err.Error(), "failed to mark failed") {
		t.Errorf("expected both mark failure contexts, got %v", err)
	}
	matches, globErr := filepath.Glob(filepath.Join(backupDir, "*.wsbak"))
	if globErr != nil {
		t.Fatalf("glob backup dir: %v", globErr)
	}
	if len(matches) != 0 {
		t.Errorf("expected package cleanup even when failed mark also fails, got %+v", matches)
	}
}

func TestBackupServiceDeleteRemovesFileAndMetadata(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	configureBackupServicePolicy(t, ctx, store)
	service := backupServiceForDeleteTest(t, sqlDB, store, "backup_delete_ok")

	job, err := service.CreateManualBackup(ctx, "user_admin")
	if err != nil {
		t.Fatalf("create backup for delete: %v", err)
	}

	if err := service.Delete(ctx, job.ID); err != nil {
		t.Fatalf("delete backup: %v", err)
	}
	if _, err := os.Stat(job.BackupFilePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected package file to be removed, stat err=%v", err)
	}
	if _, err := store.GetBackupJob(ctx, job.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected metadata to be removed, got %v", err)
	}
}

func TestBackupServiceDeleteMissingFileReturnsExplicitErrorAndKeepsMetadata(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	backupDir := configureBackupServicePolicy(t, ctx, store)
	missingPath := filepath.Join(backupDir, "missing.wsbak")
	job := BackupJob{
		ID:              "backup_missing_file",
		JobType:         BackupJobManual,
		Status:          JobSucceeded,
		BackupFileName:  filepath.Base(missingPath),
		BackupFilePath:  missingPath,
		BackupSizeBytes: 123,
		BackupScope:     []string{"database"},
		CreatedBy:       "user_admin",
		CreatedAtMillis: 3000,
		UpdatedAtMillis: 3000,
	}
	if err := store.CreateBackupJob(ctx, job); err != nil {
		t.Fatalf("create backup metadata: %v", err)
	}
	service := BackupService{Store: store}

	err := service.Delete(ctx, job.ID)
	if err == nil {
		t.Fatal("expected delete missing file error")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "backup file") {
		t.Fatalf("expected explicit backup file error, got %v", err)
	}
	if _, err := store.GetBackupJob(ctx, job.ID); err != nil {
		t.Fatalf("metadata should remain when file delete fails: %v", err)
	}
}

func TestBackupServiceDownloadRejectsPathOutsidePolicyBackupDir(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	configureBackupServicePolicy(t, ctx, store)
	outsidePath := writeBackupServiceTestFile(t, t.TempDir(), "outside.wsbak", []byte("outside backup"))
	job := createSucceededBackupMetadata(t, ctx, store, "backup_download_outside", outsidePath)
	service := BackupService{Store: store, NowMillis: fixedBackupClock(3100)}

	_, err := service.Download(ctx, job.ID)
	if err == nil {
		t.Fatal("expected download outside backup dir to fail")
	}
	if _, statErr := os.Stat(outsidePath); statErr != nil {
		t.Fatalf("outside file should remain readable: %v", statErr)
	}
}

func TestBackupServiceDeleteRejectsPathOutsidePolicyBackupDirAndKeepsFileAndMetadata(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	configureBackupServicePolicy(t, ctx, store)
	outsidePath := writeBackupServiceTestFile(t, t.TempDir(), "outside.wsbak", []byte("outside backup"))
	job := createSucceededBackupMetadata(t, ctx, store, "backup_delete_outside", outsidePath)
	service := BackupService{Store: store, NowMillis: fixedBackupClock(3200)}

	err := service.Delete(ctx, job.ID)
	if err == nil {
		t.Fatal("expected delete outside backup dir to fail")
	}
	if _, statErr := os.Stat(outsidePath); statErr != nil {
		t.Fatalf("outside file should not be deleted: %v", statErr)
	}
	if _, getErr := store.GetBackupJob(ctx, job.ID); getErr != nil {
		t.Fatalf("metadata should remain after rejected delete: %v", getErr)
	}
}

func TestBackupServiceDownloadRejectsNonBackupExtensionInsidePolicyBackupDir(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	backupDir := configureBackupServicePolicy(t, ctx, store)
	insidePath := writeBackupServiceTestFile(t, backupDir, "not-a-backup.txt", []byte("not a backup"))
	job := createSucceededBackupMetadata(t, ctx, store, "backup_download_bad_ext", insidePath)
	service := BackupService{Store: store, NowMillis: fixedBackupClock(3300)}

	_, err := service.Download(ctx, job.ID)
	if err == nil {
		t.Fatal("expected download of non-.wsbak file to fail")
	}
}

func TestBackupServiceDeleteRejectsNonBackupExtensionInsidePolicyBackupDir(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	backupDir := configureBackupServicePolicy(t, ctx, store)
	insidePath := writeBackupServiceTestFile(t, backupDir, "not-a-backup.txt", []byte("not a backup"))
	job := createSucceededBackupMetadata(t, ctx, store, "backup_delete_bad_ext", insidePath)
	service := BackupService{Store: store, NowMillis: fixedBackupClock(3400)}

	err := service.Delete(ctx, job.ID)
	if err == nil {
		t.Fatal("expected delete of non-.wsbak file to fail")
	}
	if _, statErr := os.Stat(insidePath); statErr != nil {
		t.Fatalf("non-.wsbak file should not be deleted: %v", statErr)
	}
	if _, getErr := store.GetBackupJob(ctx, job.ID); getErr != nil {
		t.Fatalf("metadata should remain after rejected delete: %v", getErr)
	}
}

func TestBackupServiceOverviewReturnsRecentBackupAndPolicyState(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	policy := validBackupPolicyForTest()
	policy.Enabled = true
	policy.BackupDir = filepath.Join(t.TempDir(), "backups")
	if err := os.MkdirAll(policy.BackupDir, 0o700); err != nil {
		t.Fatalf("create backup policy dir: %v", err)
	}
	if err := store.UpsertPolicy(ctx, policy); err != nil {
		t.Fatalf("upsert policy: %v", err)
	}
	oldJob := BackupJob{
		ID:              "backup_old",
		JobType:         BackupJobManual,
		Status:          JobSucceeded,
		BackupScope:     []string{"database"},
		CreatedBy:       "user_admin",
		CreatedAtMillis: 1000,
		UpdatedAtMillis: 1000,
	}
	newJob := oldJob
	newJob.ID = "backup_new"
	newJob.CreatedAtMillis = 2000
	newJob.UpdatedAtMillis = 2000
	if err := store.CreateBackupJob(ctx, oldJob); err != nil {
		t.Fatalf("create old job: %v", err)
	}
	if err := store.CreateBackupJob(ctx, newJob); err != nil {
		t.Fatalf("create new job: %v", err)
	}
	service := BackupService{
		Store:     store,
		Env:       RuntimeEnvironment{DataDir: t.TempDir()},
		NowMillis: fixedBackupClock(3000),
	}

	overview, err := service.Overview(ctx)
	if err != nil {
		t.Fatalf("get backup overview: %v", err)
	}
	if !overview.Policy.Enabled || overview.Policy.BackupDir != policy.BackupDir {
		t.Fatalf("expected policy state in overview, got %+v", overview.Policy)
	}
	if overview.LatestJob == nil || overview.LatestJob.ID != "backup_new" {
		t.Fatalf("expected latest backup_new, got %+v", overview.LatestJob)
	}
	if overview.Jobs.Total != 2 || len(overview.Jobs.Items) != 1 || overview.Jobs.Items[0].ID != "backup_new" {
		t.Fatalf("expected recent one-item job list, got %+v", overview.Jobs)
	}
}

func createSucceededBackupMetadata(t *testing.T, ctx context.Context, store BackupStore, id string, filePath string) BackupJob {
	t.Helper()
	job := BackupJob{
		ID:              id,
		JobType:         BackupJobManual,
		Status:          JobSucceeded,
		BackupFileName:  filepath.Base(filePath),
		BackupFilePath:  filePath,
		BackupSizeBytes: 123,
		BackupScope:     []string{"database"},
		CreatedBy:       "user_admin",
		CreatedAtMillis: 3000,
		UpdatedAtMillis: 3000,
	}
	if err := store.CreateBackupJob(ctx, job); err != nil {
		t.Fatalf("create backup metadata: %v", err)
	}
	return job
}

func writeBackupServiceTestFile(t *testing.T, root string, name string, data []byte) string {
	t.Helper()
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatalf("create test file dir: %v", err)
	}
	path := filepath.Join(root, name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write test file: %v", err)
	}
	return path
}

func configureBackupServicePolicy(t *testing.T, ctx context.Context, store BackupStore) string {
	t.Helper()
	backupDir := filepath.Join(t.TempDir(), "backups")
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		t.Fatalf("create backup policy dir: %v", err)
	}
	policy := validBackupPolicyForTest()
	policy.BackupDir = backupDir
	if err := store.UpsertPolicy(ctx, policy); err != nil {
		t.Fatalf("upsert backup policy: %v", err)
	}
	return backupDir
}

func backupServiceForDeleteTest(t *testing.T, sqlDB *sql.DB, store BackupStore, id string) BackupService {
	t.Helper()
	return BackupService{
		Store:          store,
		SQLDB:          sqlDB,
		PackageBuilder: BackupPackageBuilder{WorkDir: t.TempDir()},
		NowMillis:      fixedBackupClock(4000, 4100, 4200),
		NewID:          fixedBackupID(id),
		SnapshotSQLite: SnapshotSQLite,
	}
}

func fixedBackupID(id string) func(string) (string, error) {
	return func(prefix string) (string, error) {
		if prefix != "backup" {
			return "", errors.New("unexpected id prefix: " + prefix)
		}
		return id, nil
	}
}

func fixedBackupClock(values ...int64) func(context.Context) int64 {
	index := 0
	return func(context.Context) int64 {
		if len(values) == 0 {
			return 0
		}
		if index >= len(values) {
			return values[len(values)-1]
		}
		value := values[index]
		index++
		return value
	}
}
