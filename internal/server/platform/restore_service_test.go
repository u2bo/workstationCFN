package platform

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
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
	ref := stageRestorePackageRefForTest(t, service, archive)

	job, err := service.DryRun(ctx, ref, "user_admin")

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

func TestRestoreServiceValidateDryRunRejectExternalPackagePath(t *testing.T) {
	testCases := []struct {
		name    string
		jobType RestoreJobType
		run     func(context.Context, RestoreService, string) (RestoreJob, error)
	}{
		{
			name:    "validate",
			jobType: RestoreJobValidate,
			run: func(ctx context.Context, service RestoreService, ref string) (RestoreJob, error) {
				return service.Validate(ctx, ref, "user_admin")
			},
		},
		{
			name:    "dry_run",
			jobType: RestoreJobDryRun,
			run: func(ctx context.Context, service RestoreService, ref string) (RestoreJob, error) {
				return service.DryRun(ctx, ref, "user_admin")
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			sqlDB := newBackupStoreTestDB(t)
			store := NewBackupStore(sqlDB)
			externalArchive := buildRestorePackage(t, BackupManifest{
				FormatVersion:       BackupFormatVersion,
				BackupID:            "backup_external_path_" + tc.name,
				SchemaVersion:       20,
				SourcePublicBaseURL: "https://workstation.test",
				BackupScope:         []string{"database"},
			})
			service := restoreServiceForTest(t, store, "restore_external_path_"+tc.name, 20)

			job, err := tc.run(ctx, service, externalArchive)

			if err == nil {
				t.Fatal("expected restore package outside upload dir to be rejected")
			}
			if job.JobType != tc.jobType || job.Status != RestoreJobFailed {
				t.Fatalf("expected failed %s restore job, got %+v", tc.jobType, job)
			}
			if !strings.Contains(strings.ToLower(job.FailureReason), "upload reference") {
				t.Fatalf("expected upload reference failure reason, got %+v", job)
			}
			stored, getErr := store.GetRestoreJob(ctx, job.ID)
			if getErr != nil {
				t.Fatalf("get failed restore job: %v", getErr)
			}
			if stored.Status != RestoreJobFailed || stored.FailureReason == "" {
				t.Fatalf("expected stored failed restore job with failure reason, got %+v", stored)
			}
		})
	}
}

func TestRestoreServiceValidateRejectsUnsafeUploadReferences(t *testing.T) {
	testCases := []struct {
		name string
		ref  string
	}{
		{name: "empty", ref: ""},
		{name: "dotdot", ref: ".." + string(filepath.Separator) + "backup.wsbak"},
		{name: "slash", ref: "nested/backup.wsbak"},
		{name: "backslash", ref: `nested\backup.wsbak`},
		{name: "windows_drive", ref: `C:\restore\backup.wsbak`},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			sqlDB := newBackupStoreTestDB(t)
			store := NewBackupStore(sqlDB)
			service := restoreServiceForTest(t, store, "restore_unsafe_ref_"+tc.name, 20)

			job, err := service.Validate(ctx, tc.ref, "user_admin")

			if err == nil {
				t.Fatalf("expected unsafe upload reference %q to be rejected", tc.ref)
			}
			if job.Status != RestoreJobFailed {
				t.Fatalf("expected failed restore job, got %+v", job)
			}
			if !strings.Contains(strings.ToLower(job.FailureReason), "upload reference") {
				t.Fatalf("expected upload reference failure reason, got %+v", job)
			}
		})
	}
}

func TestRestoreServiceValidateDryRunAcceptUploadedFileReference(t *testing.T) {
	testCases := []struct {
		name string
		run  func(context.Context, RestoreService, string) (RestoreJob, error)
	}{
		{
			name: "validate",
			run: func(ctx context.Context, service RestoreService, ref string) (RestoreJob, error) {
				return service.Validate(ctx, ref, "user_admin")
			},
		},
		{
			name: "dry_run",
			run: func(ctx context.Context, service RestoreService, ref string) (RestoreJob, error) {
				return service.DryRun(ctx, ref, "user_admin")
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			sqlDB := newBackupStoreTestDB(t)
			store := NewBackupStore(sqlDB)
			service := restoreServiceForTest(t, store, "restore_uploaded_ref_"+tc.name, 20)
			archive := buildRestorePackage(t, BackupManifest{
				FormatVersion:       BackupFormatVersion,
				BackupID:            "backup_uploaded_ref_" + tc.name,
				SchemaVersion:       20,
				SourcePublicBaseURL: "https://workstation.test",
				BackupScope:         []string{"database"},
			})
			ref := uploadRestorePackageForTest(t, ctx, service, archive)

			job, err := tc.run(ctx, service, ref)

			if err != nil {
				t.Fatalf("restore precheck with uploaded file reference: %v", err)
			}
			if job.Status != RestoreJobSucceeded || !job.PrecheckReport.Valid {
				t.Fatalf("expected succeeded restore job with valid report, got %+v", job)
			}
			if filepath.IsAbs(job.UploadedFilePath) || strings.Contains(job.UploadedFilePath, string(filepath.Separator)) {
				t.Fatalf("restore job should persist upload reference instead of absolute path, got %q", job.UploadedFilePath)
			}
		})
	}
}

func TestRestoreServiceUploadReferenceDoesNotIncludeOriginalFileName(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	service := restoreServiceForTest(t, store, "restore_upload_ref_sanitized", 20)
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_upload_ref_sanitized",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	})
	input, err := os.Open(archive)
	if err != nil {
		t.Fatalf("open restore package: %v", err)
	}
	defer input.Close()

	upload, err := service.Upload(ctx, "backup..2026.wsbak", input)

	if err != nil {
		t.Fatalf("upload restore package: %v", err)
	}
	raw, err := json.Marshal(upload)
	if err != nil {
		t.Fatalf("marshal restore upload: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("decode restore upload: %v", err)
	}
	ref, _ := payload["uploaded_file_ref"].(string)
	if strings.TrimSpace(ref) == "" {
		t.Fatalf("expected uploaded_file_ref, got %s", raw)
	}
	if strings.Contains(ref, "..") || strings.Contains(ref, "backup..2026") {
		t.Fatalf("uploaded_file_ref should not include unsafe original file name, got %q", ref)
	}
	job, err := service.Validate(ctx, ref, "user_admin")
	if err != nil {
		t.Fatalf("validate uploaded reference: %v", err)
	}
	if job.Status != RestoreJobSucceeded {
		t.Fatalf("expected uploaded reference to validate successfully, got %+v", job)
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
			ref := stageRestorePackageRefForTest(t, service, archive)

			job, err := tc.run(ctx, service, ref)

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
	ref := stageRestorePackageRefForTest(t, service, archive)

	if _, err := service.DryRun(ctx, ref, "user_admin"); err != nil {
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
	ref := stageRestorePackageRefForTest(t, service, archive)

	job, err := service.DryRun(ctx, ref, "user_admin")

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
	ref := stageRestorePackageRefForTest(t, service, archive)

	job, err := service.Validate(ctx, ref, "user_admin")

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
	validateRef := stageRestorePackageRefForTest(t, service, validateArchive)
	dryRunRef := stageRestorePackageRefForTest(t, service, dryRunArchive)

	validateJob, err := service.Validate(ctx, validateRef, "user_admin")
	if err != nil {
		t.Fatalf("validate restore package: %v", err)
	}
	dryRunJob, err := service.DryRun(ctx, dryRunRef, "user_admin")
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

func TestRestoreExecuteRejectsWhenMaintenanceLockHeld(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	service := restoreExecuteServiceForTest(t, sqlDB, store, "restore_execute_lock", 20)
	ref := stageRestorePackageRefForTest(t, service, buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_execute_lock",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	}))
	release, acquired := service.MaintenanceLock.TryAcquire("manual_backup")
	if !acquired {
		t.Fatal("expected test lock acquisition")
	}
	defer release()

	job, err := service.ExecuteCurrentRestore(ctx, ref, "user_admin")

	if err == nil {
		t.Fatal("expected maintenance lock conflict")
	}
	if job.Status == RestoreJobSucceeded {
		t.Fatalf("restore must not succeed while lock is held: %+v", job)
	}
	jobs, listErr := store.ListRestoreJobs(ctx, 1, 20)
	if listErr != nil {
		t.Fatalf("list restore jobs: %v", listErr)
	}
	if jobs.Total != 0 {
		t.Fatalf("restore should be rejected before creating a job when lock is held, got %+v", jobs)
	}
}

func TestRestoreExecuteRequiresSharedMaintenanceLock(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	service := restoreExecuteServiceForTest(t, sqlDB, store, "restore_execute_missing_lock", 20)
	service.MaintenanceLock = nil
	ref := stageRestorePackageRefForTest(t, service, buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_execute_missing_lock",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	}))

	job, err := service.ExecuteCurrentRestore(ctx, ref, "user_admin")

	if err == nil || !strings.Contains(err.Error(), "MAINTENANCE_LOCK_REQUIRED") {
		t.Fatalf("expected shared maintenance lock requirement, job=%+v err=%v", job, err)
	}
	jobs, listErr := store.ListRestoreJobs(ctx, 1, 20)
	if listErr != nil {
		t.Fatalf("list restore jobs: %v", listErr)
	}
	if jobs.Total != 0 {
		t.Fatalf("restore should be rejected before creating a job without shared lock, got %+v", jobs)
	}
}

func TestRestoreExecuteRevalidatesPackageBeforeSnapshot(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	service := restoreExecuteServiceForTest(t, sqlDB, store, "restore_execute_revalidate", 20)
	ref := stageRestorePackageRefForTest(t, service, buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_execute_revalidate",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	}))

	if _, err := service.Validate(ctx, ref, "user_admin"); err != nil {
		t.Fatalf("initial validate should pass before package mutation: %v", err)
	}
	packagePath, err := service.resolveUploadReference(ref)
	if err != nil {
		t.Fatalf("resolve staged package: %v", err)
	}
	mutateZipEntry(t, packagePath, backupDatabasePackagePath, []byte("tampered after validate"))
	var snapshotCalled bool
	service.PreRestoreSnapshot = func(context.Context, string) (BackupJob, error) {
		snapshotCalled = true
		return BackupJob{ID: "backup_pre_restore"}, nil
	}

	job, err := service.ExecuteCurrentRestore(ctx, ref, "user_admin")

	if err == nil {
		t.Fatal("expected restore execute to reject mutated package")
	}
	if snapshotCalled {
		t.Fatal("restore execute must not create pre-restore snapshot after revalidation failure")
	}
	if job.Status != RestoreJobFailed {
		t.Fatalf("expected failed restore job, got %+v", job)
	}
	if !strings.Contains(strings.ToLower(job.FailureReason), "checksum") {
		t.Fatalf("expected checksum failure reason, got %q", job.FailureReason)
	}
}

func TestRestoreExecuteStopsWhenPreRestoreSnapshotFails(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	service := restoreExecuteServiceForTest(t, sqlDB, store, "restore_execute_snapshot_fail", 20)
	ref := stageRestorePackageRefForTest(t, service, buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_execute_snapshot_fail",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	}))
	events := []string{}
	service.PreRestoreSnapshot = func(context.Context, string) (BackupJob, error) {
		events = append(events, "snapshot")
		return BackupJob{}, errors.New("pre snapshot boom")
	}
	service.DBRestoreExecutor = dbRestoreExecutorFunc(func(context.Context, DBRestoreRequest) (DBRestoreResult, error) {
		events = append(events, "restore")
		return DBRestoreResult{DatabaseReplaced: true}, nil
	})

	job, err := service.ExecuteCurrentRestore(ctx, ref, "user_admin")

	if err == nil {
		t.Fatal("expected pre-restore snapshot failure")
	}
	if strings.Join(events, ",") != "snapshot" {
		t.Fatalf("restore must stop after failed pre-snapshot, events=%+v", events)
	}
	if job.Status != RestoreJobFailed || !strings.Contains(job.FailureReason, "pre snapshot boom") {
		t.Fatalf("expected failed restore job with snapshot reason, got %+v", job)
	}
}

func TestRestoreExecuteWritesRequiresRestartReportWithoutSensitivePackageContent(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	service := restoreExecuteServiceForTest(t, sqlDB, store, "restore_execute_report", 20)
	service.ReportDir = filepath.Join(t.TempDir(), "restore-reports")
	archive := createValidBackupZipWithPayload(t, map[string][]byte{
		backupDatabasePackagePath: []byte("raw-sensitive-database-token"),
	})
	ref := stageRestorePackageRefForTest(t, service, archive)

	job, err := service.ExecuteCurrentRestore(ctx, ref, "user_admin")

	if err == nil {
		t.Fatal("expected restore execute to require restart without DB executor")
	}
	if !strings.Contains(err.Error(), "RESTORE_REQUIRES_RESTART") {
		t.Fatalf("expected RESTORE_REQUIRES_RESTART error, got %v", err)
	}
	if job.Status != RestoreJobFailed || !strings.Contains(job.FailureReason, "RESTORE_REQUIRES_RESTART") {
		t.Fatalf("expected failed restore job with restart requirement, got %+v", job)
	}
	report := readSingleRestoreReportForTest(t, service.ReportDir)
	if report["job_id"] != job.ID || report["status"] != string(RestoreJobFailed) || report["code"] != "RESTORE_REQUIRES_RESTART" {
		t.Fatalf("unexpected restore report: %+v", report)
	}
	if report["pre_restore_snapshot_id"] == "" {
		t.Fatalf("expected report to include pre_restore_snapshot_id, got %+v", report)
	}
	rawReport, err := os.ReadFile(report["_path"].(string))
	if err != nil {
		t.Fatalf("read restore report: %v", err)
	}
	if strings.Contains(string(rawReport), "raw-sensitive-database-token") {
		t.Fatalf("restore report must not include raw package content: %s", rawReport)
	}
}

func TestRestoreExecuteFileReplacementRemovesStaleWALAndSHM(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	targetDB := filepath.Join(t.TempDir(), "workstation-cfn.db")
	if err := os.WriteFile(targetDB, []byte("old database"), 0o600); err != nil {
		t.Fatalf("write target db: %v", err)
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		if err := os.WriteFile(targetDB+suffix, []byte("stale "+suffix), 0o600); err != nil {
			t.Fatalf("write stale sidecar: %v", err)
		}
	}

	service := restoreExecuteServiceForTest(t, sqlDB, store, "restore_execute_file_replace", 20)
	service.Env.DatabasePath = targetDB
	service.PreRestoreSnapshot = func(context.Context, string) (BackupJob, error) {
		return BackupJob{ID: "backup_pre_restore_file_replace", Status: JobSucceeded}, nil
	}
	service.DBRestoreExecutor = dbRestoreExecutorFunc(func(ctx context.Context, req DBRestoreRequest) (DBRestoreResult, error) {
		if err := ReplaceSQLiteDatabaseFile(ctx, req.ExtractedDatabasePath, req.TargetDatabasePath); err != nil {
			return DBRestoreResult{}, err
		}
		return DBRestoreResult{DatabaseReplaced: true}, nil
	})
	archive := createValidBackupZipWithPayload(t, map[string][]byte{
		backupDatabasePackagePath: []byte("restored database"),
	})
	ref := stageRestorePackageRefForTest(t, service, archive)

	job, err := service.ExecuteCurrentRestore(ctx, ref, "user_admin")

	if err != nil {
		t.Fatalf("execute restore with file replacement executor: %v", err)
	}
	if job.Status != RestoreJobSucceeded {
		t.Fatalf("expected restore success, got %+v", job)
	}
	if got := string(mustReadFile(t, targetDB)); got != "restored database" {
		t.Fatalf("target db content=%q, want restored database", got)
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(targetDB + suffix); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expected stale sidecar %s to be removed, stat err=%v", suffix, err)
		}
	}
}

func TestRestoreExecuteSuccessClearsSessionsAndWritesAuditAfterReplacement(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	service := restoreExecuteServiceForTest(t, sqlDB, store, "restore_execute_success_hooks", 20)
	service.PreRestoreSnapshot = func(context.Context, string) (BackupJob, error) {
		return BackupJob{ID: "backup_pre_restore_success_hooks", Status: JobSucceeded}, nil
	}
	events := []string{}
	service.DBRestoreExecutor = dbRestoreExecutorFunc(func(context.Context, DBRestoreRequest) (DBRestoreResult, error) {
		events = append(events, "replace")
		return DBRestoreResult{DatabaseReplaced: true}, nil
	})
	service.SessionCleaner = sessionCleanerFunc(func(context.Context) error {
		events = append(events, "clean_sessions")
		return nil
	})
	service.RestoreAuditRecorder = restoreAuditRecorderFunc(func(_ context.Context, event RestoreAuditEvent) error {
		if event.Result != "success" {
			t.Fatalf("expected success audit event, got %+v", event)
		}
		events = append(events, "audit")
		return nil
	})
	ref := stageRestorePackageRefForTest(t, service, buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_execute_success_hooks",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	}))

	job, err := service.ExecuteCurrentRestore(ctx, ref, "user_admin")

	if err != nil {
		t.Fatalf("execute restore: %v", err)
	}
	if job.Status != RestoreJobSucceeded {
		t.Fatalf("expected succeeded restore job, got %+v", job)
	}
	if got := strings.Join(events, ","); got != "replace,clean_sessions,audit" {
		t.Fatalf("expected replacement before cleanup and success audit, got %s", got)
	}
}

func TestRestoreExecuteRequiresRestartDoesNotWriteSuccessAudit(t *testing.T) {
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	service := restoreExecuteServiceForTest(t, sqlDB, store, "restore_execute_no_success_audit", 20)
	var auditEvents []RestoreAuditEvent
	service.RestoreAuditRecorder = restoreAuditRecorderFunc(func(_ context.Context, event RestoreAuditEvent) error {
		auditEvents = append(auditEvents, event)
		return nil
	})
	ref := stageRestorePackageRefForTest(t, service, buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_execute_no_success_audit",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	}))

	job, err := service.ExecuteCurrentRestore(ctx, ref, "user_admin")

	if err == nil || !strings.Contains(err.Error(), "RESTORE_REQUIRES_RESTART") {
		t.Fatalf("expected RESTORE_REQUIRES_RESTART, job=%+v err=%v", job, err)
	}
	for _, event := range auditEvents {
		if event.Result == "success" {
			t.Fatalf("requires-restart path must not write success audit, events=%+v", auditEvents)
		}
	}
}

func buildRestorePackage(t *testing.T, manifest BackupManifest) string {
	t.Helper()
	if manifest.BackupScope == nil {
		manifest.BackupScope = []string{"database"}
	}
	return buildMinimalPackage(t, manifest)
}

func uploadRestorePackageForTest(t *testing.T, ctx context.Context, service RestoreService, archive string) string {
	t.Helper()
	input, err := os.Open(archive)
	if err != nil {
		t.Fatalf("open restore package for upload: %v", err)
	}
	defer input.Close()
	upload, err := service.Upload(ctx, filepath.Base(archive), input)
	if err != nil {
		t.Fatalf("upload restore package: %v", err)
	}
	raw, err := json.Marshal(upload)
	if err != nil {
		t.Fatalf("marshal restore upload: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("decode restore upload JSON: %v", err)
	}
	ref, _ := payload["uploaded_file_ref"].(string)
	if strings.TrimSpace(ref) == "" {
		t.Fatalf("expected restore upload to expose uploaded_file_ref, got %s", raw)
	}
	if filepath.IsAbs(ref) || strings.Contains(ref, "/") || strings.Contains(ref, `\`) {
		t.Fatalf("restore upload reference must not be a path, got %q", ref)
	}
	return ref
}

func stageRestorePackageRefForTest(t *testing.T, service RestoreService, archive string) string {
	t.Helper()
	uploadDir := service.restoreUploadDir()
	if err := os.MkdirAll(uploadDir, 0o700); err != nil {
		t.Fatalf("create restore upload dir: %v", err)
	}
	entries, err := os.ReadDir(uploadDir)
	if err != nil {
		t.Fatalf("read restore upload dir: %v", err)
	}
	ref := fmt.Sprintf("staged-%d-%s", len(entries)+1, filepath.Base(archive))
	if strings.Contains(ref, "/") || strings.Contains(ref, `\`) || strings.Contains(ref, "..") || !strings.EqualFold(filepath.Ext(ref), backupPackageExtension) {
		t.Fatalf("invalid staged restore package reference %q", ref)
	}
	content, err := os.ReadFile(archive)
	if err != nil {
		t.Fatalf("read restore package: %v", err)
	}
	if err := os.WriteFile(filepath.Join(uploadDir, ref), content, 0o600); err != nil {
		t.Fatalf("stage restore package: %v", err)
	}
	return ref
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

func restoreExecuteServiceForTest(t *testing.T, sqlDB *sql.DB, store BackupStore, idPrefix string, currentSchema int64) RestoreService {
	t.Helper()
	service := restoreServiceForTest(t, store, idPrefix, currentSchema)
	service.MaintenanceLock = NewMaintenanceLock()
	service.ReportDir = filepath.Join(t.TempDir(), "restore-reports")
	backupService := BackupService{
		Store:          store,
		SQLDB:          sqlDB,
		Env:            service.Env,
		PackageBuilder: BackupPackageBuilder{WorkDir: t.TempDir()},
		NowMillis:      fixedBackupClock(2000, 2100, 2200, 2300, 2400),
		NewID:          sequentialBackupID(idPrefix + "_pre"),
		SnapshotSQLite: SnapshotSQLite,
	}
	configureBackupServicePolicy(t, context.Background(), store)
	service.BackupService = backupService
	return service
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

type dbRestoreExecutorFunc func(context.Context, DBRestoreRequest) (DBRestoreResult, error)

func (f dbRestoreExecutorFunc) RestoreDatabase(ctx context.Context, req DBRestoreRequest) (DBRestoreResult, error) {
	return f(ctx, req)
}

type sessionCleanerFunc func(context.Context) error

func (f sessionCleanerFunc) ClearRestoreSessions(ctx context.Context) error {
	return f(ctx)
}

type restoreAuditRecorderFunc func(context.Context, RestoreAuditEvent) error

func (f restoreAuditRecorderFunc) RecordRestoreAudit(ctx context.Context, event RestoreAuditEvent) error {
	return f(ctx, event)
}

func readSingleRestoreReportForTest(t *testing.T, reportDir string) map[string]any {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(reportDir, "*.json"))
	if err != nil {
		t.Fatalf("glob restore reports: %v", err)
	}
	if len(matches) != 1 {
		t.Fatalf("expected one restore report, got %+v", matches)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatalf("read restore report: %v", err)
	}
	var report map[string]any
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatalf("decode restore report: %v\n%s", err, raw)
	}
	report["_path"] = matches[0]
	return report
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return raw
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
