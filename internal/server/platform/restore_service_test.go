package platform

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestRestorePrecheckerValidateRejectsChecksumMismatch(t *testing.T) {
	ctx := context.Background()
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_checksum_mismatch",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	})
	mutateZipEntry(t, archive, backupDatabasePackagePath, []byte("tampered database"))

	report, err := restorePrecheckerForTest(20).Validate(ctx, archive)

	if err == nil {
		t.Fatal("expected checksum validation error")
	}
	if report.Valid || report.Status != BackupPackageValidationStatusInvalid {
		t.Fatalf("expected invalid report, got %+v", report)
	}
	if !strings.Contains(strings.ToLower(report.FailureReason), "checksum") {
		t.Fatalf("expected checksum failure reason, got %q", report.FailureReason)
	}
}

func TestRestorePrecheckerValidateRejectsNewerSchemaVersion(t *testing.T) {
	ctx := context.Background()
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_new_schema",
		SchemaVersion:       21,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	})

	report, err := restorePrecheckerForTest(20).Validate(ctx, archive)

	if err == nil {
		t.Fatal("expected newer schema version error")
	}
	if report.Valid {
		t.Fatalf("expected schema-incompatible report to be invalid: %+v", report)
	}
	if !restoreReportHasFailedCheck(report, "schema_version") {
		t.Fatalf("expected schema_version failed check, got %+v", report.Checks)
	}
	if !strings.Contains(report.FailureReason, "schema") || !strings.Contains(report.FailureReason, "21") {
		t.Fatalf("expected visible schema failure reason, got %q", report.FailureReason)
	}
}

func TestRestorePrecheckerValidateRejectsMissingSchemaProvider(t *testing.T) {
	ctx := context.Background()
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_missing_schema_provider",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	})
	prechecker := restorePrecheckerForTest(20)
	prechecker.CurrentSchemaVersion = nil

	report, err := prechecker.Validate(ctx, archive)

	if err == nil {
		t.Fatal("expected missing schema provider to fail validation")
	}
	if report.Valid {
		t.Fatalf("expected invalid report for missing schema provider, got %+v", report)
	}
	if !restoreReportHasFailedCheck(report, "schema_version") {
		t.Fatalf("expected schema_version failed check, got %+v", report.Checks)
	}
	if !strings.Contains(strings.ToLower(report.FailureReason), "schema") || !strings.Contains(strings.ToLower(report.FailureReason), "provider") {
		t.Fatalf("expected visible schema provider failure reason, got %q", report.FailureReason)
	}
}

func TestRestorePrecheckerValidateWarnsOnPublicBaseURLMismatch(t *testing.T) {
	ctx := context.Background()
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_url_mismatch",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://old-control.example",
		BackupScope:         []string{"database"},
	})

	report, err := restorePrecheckerForTest(20).Validate(ctx, archive)

	if err != nil {
		t.Fatalf("expected URL mismatch to warn without blocking: %v", err)
	}
	if !report.Valid {
		t.Fatalf("expected valid report with warning, got %+v", report)
	}
	if !restoreReportHasWarning(report, "public base URL") {
		t.Fatalf("expected public base URL warning, got %+v", report.Warnings)
	}
}

func TestRestorePrecheckerValidateRejectsCurrentAppVersionBelowRequiredMinimum(t *testing.T) {
	ctx := context.Background()
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:         BackupFormatVersion,
		BackupID:              "backup_requires_newer_app",
		SchemaVersion:         20,
		SourcePublicBaseURL:   "https://workstation.test",
		AppVersion:            "1.4.0",
		RequiresMinAppVersion: "v1.3.0",
		BackupScope:           []string{"database"},
	})
	prechecker := restorePrecheckerForTest(20)
	prechecker.Env.AppVersion = "1.2.9"

	report, err := prechecker.Validate(ctx, archive)

	if err == nil {
		t.Fatal("expected app version compatibility error")
	}
	if report.Valid {
		t.Fatalf("expected invalid report for app version incompatibility, got %+v", report)
	}
	if !restoreReportHasFailedCheck(report, "app_version") {
		t.Fatalf("expected app_version failed check, got %+v", report.Checks)
	}
	if !strings.Contains(report.FailureReason, "1.2.9") || !strings.Contains(report.FailureReason, "1.3.0") {
		t.Fatalf("expected visible app version failure reason, got %q", report.FailureReason)
	}
}

func TestRestorePrecheckerValidateAcceptsSupportedAppVersionForms(t *testing.T) {
	ctx := context.Background()
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:         BackupFormatVersion,
		BackupID:              "backup_requires_supported_app",
		SchemaVersion:         20,
		SourcePublicBaseURL:   "https://workstation.test",
		AppVersion:            "1.4.0",
		RequiresMinAppVersion: "1.3",
		BackupScope:           []string{"database"},
	})
	prechecker := restorePrecheckerForTest(20)
	prechecker.Env.AppVersion = "v1.3.0"

	report, err := prechecker.Validate(ctx, archive)

	if err != nil {
		t.Fatalf("expected compatible app version to pass: %v", err)
	}
	if !report.Valid || !restoreReportHasPassedCheck(report, "app_version") {
		t.Fatalf("expected app_version passed check, got %+v", report)
	}
}

func TestRestorePrecheckerValidateRejectsUnparseableRequiredAppVersion(t *testing.T) {
	ctx := context.Background()
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:         BackupFormatVersion,
		BackupID:              "backup_bad_required_app",
		SchemaVersion:         20,
		SourcePublicBaseURL:   "https://workstation.test",
		AppVersion:            "1.4.0",
		RequiresMinAppVersion: "release-new",
		BackupScope:           []string{"database"},
	})
	prechecker := restorePrecheckerForTest(20)
	prechecker.Env.AppVersion = "1.4.0"

	report, err := prechecker.Validate(ctx, archive)

	if err == nil {
		t.Fatal("expected unparseable required app version to fail")
	}
	if report.Valid || !restoreReportHasFailedCheck(report, "app_version") {
		t.Fatalf("expected failed app_version check, got %+v", report)
	}
}

func TestRestorePrecheckerValidateRejectsMissingCurrentAppVersionWhenMinimumRequired(t *testing.T) {
	ctx := context.Background()
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:         BackupFormatVersion,
		BackupID:              "backup_missing_current_app",
		SchemaVersion:         20,
		SourcePublicBaseURL:   "https://workstation.test",
		AppVersion:            "1.4.0",
		RequiresMinAppVersion: "1",
		BackupScope:           []string{"database"},
	})
	prechecker := restorePrecheckerForTest(20)
	prechecker.Env.AppVersion = ""

	report, err := prechecker.Validate(ctx, archive)

	if err == nil {
		t.Fatal("expected missing current app version to fail when backup declares a minimum")
	}
	if report.Valid || !restoreReportHasFailedCheck(report, "app_version") {
		t.Fatalf("expected failed app_version check, got %+v", report)
	}
}

func TestRestoreServiceDryRunCreatesRestoreJobAndReportWithoutChangingCurrentDB(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	seedCurrentState(t, sqlDB, "current")
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_dry_run",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database", "platform_config"},
	})
	service := restoreServiceForTest(t, store, "restore_dry_run", 20)

	job, err := service.DryRun(ctx, archive, "user_admin")

	if err != nil {
		t.Fatalf("dry run restore package: %v", err)
	}
	if job.ID != "restore_dry_run_1" || job.JobType != RestoreJobDryRun || job.Status != RestoreJobSucceeded {
		t.Fatalf("unexpected dry-run job: %+v", job)
	}
	if !job.PrecheckReport.Valid || job.PrecheckReport.Manifest == nil || job.PrecheckReport.Manifest.BackupID != "backup_dry_run" {
		t.Fatalf("expected persisted valid precheck report, got %+v", job.PrecheckReport)
	}
	if job.ImpactSummary.BackupID != "backup_dry_run" || !stringSliceContains(job.ImpactSummary.WillRestore, "database") {
		t.Fatalf("expected impact summary for backup scope, got %+v", job.ImpactSummary)
	}
	if got := readCurrentState(t, sqlDB); got != "current" {
		t.Fatalf("dry-run must not change current DB, got state %q", got)
	}
	stored, err := store.GetRestoreJob(ctx, job.ID)
	if err != nil {
		t.Fatalf("get stored restore job: %v", err)
	}
	if stored.Status != RestoreJobSucceeded || !stored.PrecheckReport.Valid || stored.ImpactSummary.BackupID != "backup_dry_run" {
		t.Fatalf("expected stored dry-run report and impact, got %+v", stored)
	}
}

func TestRestoreServiceUploadRejectsPackageOverDefaultLimit(t *testing.T) {
	service := RestoreService{
		UploadDir: t.TempDir(),
		NewID:     sequentialRestoreID("restore_default_upload_limit"),
	}

	_, err := service.Upload(context.Background(), "backup.wsbak", newSeekableZeroReader(defaultRestoreMaxUploadBytes+1))

	if err == nil {
		t.Fatal("expected default restore upload size limit error")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "exceeds limit") {
		t.Fatalf("expected size limit error, got %v", err)
	}
}

func TestRestoreServiceUploadRejectsPackageOverCustomLimit(t *testing.T) {
	service := RestoreService{
		UploadDir: t.TempDir(),
		Limits:    BackupPackageLimits{MaxUploadBytes: 8},
		NewID:     sequentialRestoreID("restore_custom_upload_limit"),
	}

	_, err := service.Upload(context.Background(), "backup.wsbak", strings.NewReader("0123456789"))

	if err == nil {
		t.Fatal("expected custom restore upload size limit error")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "exceeds limit") {
		t.Fatalf("expected size limit error, got %v", err)
	}
}

func TestRestoreServiceValidateDryRunMissingSchemaProviderMarksRestoreJobFailed(t *testing.T) {
	testCases := []struct {
		name    string
		jobType RestoreJobType
		run     func(context.Context, RestoreService, string) (RestoreJob, error)
	}{
		{
			name:    "validate",
			jobType: RestoreJobValidate,
			run: func(ctx context.Context, service RestoreService, archive string) (RestoreJob, error) {
				return service.Validate(ctx, archive, "user_admin")
			},
		},
		{
			name:    "dry_run",
			jobType: RestoreJobDryRun,
			run: func(ctx context.Context, service RestoreService, archive string) (RestoreJob, error) {
				return service.DryRun(ctx, archive, "user_admin")
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			sqlDB := newBackupStoreTestDB(t)
			store := NewBackupStore(sqlDB)
			archive := buildRestorePackage(t, BackupManifest{
				FormatVersion:       BackupFormatVersion,
				BackupID:            "backup_missing_schema_provider_" + tc.name,
				SchemaVersion:       20,
				SourcePublicBaseURL: "https://workstation.test",
				BackupScope:         []string{"database"},
			})
			service := restoreServiceForTest(t, store, "restore_missing_schema_provider_"+tc.name, 20)
			service.Prechecker.CurrentSchemaVersion = nil

			job, err := tc.run(ctx, service, archive)

			if err == nil {
				t.Fatal("expected restore precheck to fail without schema provider")
			}
			if job.JobType != tc.jobType || job.Status != RestoreJobFailed {
				t.Fatalf("expected failed %s restore job, got %+v", tc.jobType, job)
			}
			if strings.TrimSpace(job.FailureReason) == "" || !strings.Contains(strings.ToLower(job.FailureReason), "schema") {
				t.Fatalf("expected visible schema provider failure reason, got %+v", job)
			}
			if !restoreReportHasFailedCheck(job.PrecheckReport, "schema_version") {
				t.Fatalf("expected schema_version failed check in job report, got %+v", job.PrecheckReport.Checks)
			}
			stored, getErr := store.GetRestoreJob(ctx, job.ID)
			if getErr != nil {
				t.Fatalf("get failed restore job: %v", getErr)
			}
			if stored.Status != RestoreJobFailed || stored.FailureReason == "" || stored.PrecheckReport.FailureReason == "" {
				t.Fatalf("expected stored failed restore job with failure reason, got %+v", stored)
			}
		})
	}
}

func TestRestoreServiceDryRunDoesNotCreateBackupJobs(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_no_backup_jobs",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	})
	service := restoreServiceForTest(t, store, "restore_no_backup_jobs", 20)

	if _, err := service.DryRun(ctx, archive, "user_admin"); err != nil {
		t.Fatalf("dry run restore package: %v", err)
	}

	backups, err := store.ListBackupJobs(ctx, 1, 20)
	if err != nil {
		t.Fatalf("list backup jobs: %v", err)
	}
	if backups.Total != 0 || len(backups.Items) != 0 {
		t.Fatalf("dry-run must not create backup jobs, got %+v", backups)
	}
}

func TestRestoreServiceDryRunFailureMarksRestoreJobFailed(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_failed_dry_run",
		SchemaVersion:       21,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	})
	service := restoreServiceForTest(t, store, "restore_failed_dry_run", 20)

	job, err := service.DryRun(ctx, archive, "user_admin")

	if err == nil {
		t.Fatal("expected dry-run to fail")
	}
	if job.ID != "restore_failed_dry_run_1" || job.Status != RestoreJobFailed {
		t.Fatalf("expected failed dry-run restore job, got %+v", job)
	}
	if strings.TrimSpace(job.FailureReason) == "" || !strings.Contains(job.FailureReason, "schema") {
		t.Fatalf("expected visible dry-run failure reason, got %+v", job)
	}
	stored, getErr := store.GetRestoreJob(ctx, job.ID)
	if getErr != nil {
		t.Fatalf("get failed dry-run restore job: %v", getErr)
	}
	if stored.Status != RestoreJobFailed || stored.FailureReason == "" || stored.PrecheckReport.FailureReason == "" {
		t.Fatalf("expected stored failed dry-run job with report, got %+v", stored)
	}
}

func TestRestoreServiceValidateFailureMarksRestoreJobFailed(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_failed_validate",
		SchemaVersion:       21,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	})
	service := restoreServiceForTest(t, store, "restore_failed_validate", 20)

	job, err := service.Validate(ctx, archive, "user_admin")

	if err == nil {
		t.Fatal("expected validate to fail")
	}
	if job.ID != "restore_failed_validate_1" || job.Status != RestoreJobFailed {
		t.Fatalf("expected failed restore job, got %+v", job)
	}
	if strings.TrimSpace(job.FailureReason) == "" || !strings.Contains(job.FailureReason, "schema") {
		t.Fatalf("expected visible failure reason, got %+v", job)
	}
	stored, getErr := store.GetRestoreJob(ctx, job.ID)
	if getErr != nil {
		t.Fatalf("get failed restore job: %v", getErr)
	}
	if stored.Status != RestoreJobFailed || stored.FailureReason == "" || stored.PrecheckReport.FailureReason == "" {
		t.Fatalf("expected stored failed restore job with report, got %+v", stored)
	}
}

func TestRestoreServiceListAndDetailReturnValidationAndDryRunRecords(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	validateArchive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_validate_list",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	})
	dryRunArchive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_dry_run_list",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database", "templates"},
	})
	service := restoreServiceForTest(t, store, "restore_list", 20)

	validateJob, err := service.Validate(ctx, validateArchive, "user_admin")
	if err != nil {
		t.Fatalf("validate restore package: %v", err)
	}
	dryRunJob, err := service.DryRun(ctx, dryRunArchive, "user_admin")
	if err != nil {
		t.Fatalf("dry run restore package: %v", err)
	}

	list, err := service.List(ctx, 1, 20)
	if err != nil {
		t.Fatalf("list restore jobs: %v", err)
	}
	if list.Total != 2 || len(list.Items) != 2 {
		t.Fatalf("expected two restore jobs, got %+v", list)
	}
	if list.Items[0].ID != dryRunJob.ID || list.Items[1].ID != validateJob.ID {
		t.Fatalf("expected restore jobs ordered by created_at desc, got %+v", list.Items)
	}
	if !list.Items[0].PrecheckReport.Valid || list.Items[0].ImpactSummary.BackupID != "backup_dry_run_list" {
		t.Fatalf("expected dry-run list item to include report and impact, got %+v", list.Items[0])
	}
	detail, err := service.Detail(ctx, validateJob.ID)
	if err != nil {
		t.Fatalf("get restore job detail: %v", err)
	}
	if detail.ID != validateJob.ID || detail.PrecheckReport.Manifest == nil || detail.PrecheckReport.Manifest.BackupID != "backup_validate_list" {
		t.Fatalf("expected validation detail with precheck report, got %+v", detail)
	}
}

func buildRestorePackage(t *testing.T, manifest BackupManifest) string {
	t.Helper()
	if manifest.BackupScope == nil {
		manifest.BackupScope = []string{"database"}
	}
	return buildMinimalPackage(t, manifest)
}

func restorePrecheckerForTest(currentSchema int64) RestorePrechecker {
	return RestorePrechecker{
		Env: RuntimeEnvironment{
			PublicBaseURL:  "https://workstation.test",
			DataDir:        filepath.Clean(os.TempDir()),
			KubeconfigPath: filepath.Join(os.TempDir(), "missing-kubeconfig.yaml"),
		},
		CurrentSchemaVersion: func(context.Context) (int64, error) {
			return currentSchema, nil
		},
		Limits: BackupPackageLimits{},
	}
}

func restoreServiceForTest(t *testing.T, store BackupStore, idPrefix string, currentSchema int64) RestoreService {
	t.Helper()
	env := RuntimeEnvironment{
		PublicBaseURL:  "https://workstation.test",
		DataDir:        t.TempDir(),
		KubeconfigPath: filepath.Join(t.TempDir(), "missing-kubeconfig.yaml"),
	}
	return RestoreService{
		Store:     store,
		Env:       env,
		UploadDir: filepath.Join(t.TempDir(), "restore-uploads"),
		Prechecker: RestorePrechecker{
			Env: env,
			CurrentSchemaVersion: func(context.Context) (int64, error) {
				return currentSchema, nil
			},
		},
		NowMillis: fixedBackupClock(1000, 1100, 1200, 1300, 1400, 1500, 1600),
		NewID:     sequentialRestoreID(idPrefix),
	}
}

func sequentialRestoreID(idPrefix string) func(string) (string, error) {
	var mu sync.Mutex
	index := 0
	return func(prefix string) (string, error) {
		if prefix != "restore" && prefix != "upload" {
			return "", errors.New("unexpected id prefix: " + prefix)
		}
		mu.Lock()
		defer mu.Unlock()
		index++
		return idPrefix + "_" + strconv.Itoa(index), nil
	}
}

func seedCurrentState(t *testing.T, db *sql.DB, value string) {
	t.Helper()
	if _, err := db.Exec(`CREATE TABLE current_state (value TEXT NOT NULL); INSERT INTO current_state (value) VALUES (?);`, value); err != nil {
		t.Fatalf("seed current state: %v", err)
	}
}

func readCurrentState(t *testing.T, db *sql.DB) string {
	t.Helper()
	var value string
	if err := db.QueryRow(`SELECT value FROM current_state`).Scan(&value); err != nil {
		t.Fatalf("read current state: %v", err)
	}
	return value
}

func restoreReportHasWarning(report RestorePrecheckReport, want string) bool {
	want = strings.ToLower(want)
	for _, warning := range report.Warnings {
		if strings.Contains(strings.ToLower(warning), want) {
			return true
		}
	}
	return false
}

func restoreReportHasFailedCheck(report RestorePrecheckReport, name string) bool {
	for _, check := range report.Checks {
		if check.Name == name && check.Status == BackupValidationCheckFailed {
			return true
		}
	}
	return false
}

func restoreReportHasPassedCheck(report RestorePrecheckReport, name string) bool {
	for _, check := range report.Checks {
		if check.Name == name && check.Status == BackupValidationCheckPassed {
			return true
		}
	}
	return false
}

func stringSliceContains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

type seekableZeroReader struct {
	size int64
	pos  int64
}

func newSeekableZeroReader(size int64) *seekableZeroReader {
	return &seekableZeroReader{size: size}
}

func (r *seekableZeroReader) Read(p []byte) (int, error) {
	if r.pos >= r.size {
		return 0, io.EOF
	}
	remaining := r.size - r.pos
	n := len(p)
	if int64(n) > remaining {
		n = int(remaining)
	}
	for i := 0; i < n; i++ {
		p[i] = 0
	}
	r.pos += int64(n)
	return n, nil
}

func (r *seekableZeroReader) Seek(offset int64, whence int) (int64, error) {
	var next int64
	switch whence {
	case io.SeekStart:
		next = offset
	case io.SeekCurrent:
		next = r.pos + offset
	case io.SeekEnd:
		next = r.size + offset
	default:
		return 0, errors.New("invalid seek whence")
	}
	if next < 0 {
		return 0, errors.New("negative seek position")
	}
	r.pos = next
	return r.pos, nil
}
