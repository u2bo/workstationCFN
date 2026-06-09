package platform

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type BackupService struct {
	Store          BackupStore
	SQLDB          *sql.DB
	Env            RuntimeEnvironment
	PackageBuilder BackupPackageBuilder
	NowMillis      func(context.Context) int64
	NewID          func(prefix string) (string, error)
	SnapshotSQLite func(context.Context, *sql.DB, string) error
}

func (s BackupService) CreateManualBackup(ctx context.Context, actorID string) (BackupJob, error) {
	id, err := s.newID("backup")
	if err != nil {
		return BackupJob{}, err
	}
	policy, err := s.Store.GetOrDefaultPolicy(ctx, s.Env, s.now(ctx))
	if err != nil {
		return BackupJob{}, err
	}

	startedAt := s.now(ctx)
	job := BackupJob{
		ID:              id,
		JobType:         BackupJobManual,
		Status:          JobRunning,
		BackupScope:     []string{"database"},
		StartedAtMillis: &startedAt,
		CreatedBy:       backupActorID(actorID),
		CreatedAtMillis: startedAt,
		UpdatedAtMillis: startedAt,
	}
	if err := s.Store.CreateBackupJob(ctx, job); err != nil {
		return BackupJob{}, err
	}

	backupDir := strings.TrimSpace(policy.BackupDir)
	if backupDir == "" {
		return s.markBackupJobFailed(ctx, job, errors.New("backup policy backup_dir is required"))
	}
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		return s.markBackupJobFailed(ctx, job, fmt.Errorf("create backup dir: %w", err))
	}

	snapshotDir, err := s.createSnapshotDir()
	if err != nil {
		return s.markBackupJobFailed(ctx, job, err)
	}
	defer os.RemoveAll(snapshotDir)

	snapshotPath := filepath.Join(snapshotDir, "workstation-cfn.db")
	if err := s.snapshot(ctx, snapshotPath); err != nil {
		return s.markBackupJobFailed(ctx, job, fmt.Errorf("snapshot sqlite database: %w", err))
	}

	manifest, err := s.backupManifest(job.ID, startedAt)
	if err != nil {
		return s.markBackupJobFailed(ctx, job, err)
	}
	outputFileName := fmt.Sprintf("workstation-cfn-backup-%s%s", job.ID, backupPackageExtension)
	result, err := s.PackageBuilder.Build(ctx, BuildBackupPackageRequest{
		Manifest:             manifest,
		DatabaseSnapshotPath: snapshotPath,
		OutputDir:            backupDir,
		OutputFileName:       outputFileName,
	})
	if err != nil {
		return s.markBackupJobFailed(ctx, job, fmt.Errorf("build backup package: %w", err))
	}

	finishedAt := s.now(ctx)
	job.Status = JobSucceeded
	job.BackupFileName = outputFileName
	job.BackupFilePath = result.PackagePath
	job.BackupSizeBytes = result.SizeBytes
	job.Manifest = &result.Manifest
	job.Checksums = result.Checksums
	job.FailureReason = ""
	job.FinishedAtMillis = &finishedAt
	job.UpdatedAtMillis = finishedAt
	if err := s.Store.MarkBackupJob(ctx, job); err != nil {
		return BackupJob{}, err
	}
	return job, nil
}

func (s BackupService) Overview(ctx context.Context) (BackupOverview, error) {
	policy, err := s.Store.GetOrDefaultPolicy(ctx, s.Env, s.now(ctx))
	if err != nil {
		return BackupOverview{}, err
	}
	jobs, err := s.Store.ListBackupJobs(ctx, 1, 1)
	if err != nil {
		return BackupOverview{}, err
	}
	var latest *BackupJob
	if len(jobs.Items) > 0 {
		item := jobs.Items[0]
		latest = &item
	}
	return BackupOverview{
		Policy:    policy,
		Jobs:      jobs,
		LatestJob: latest,
	}, nil
}

func (s BackupService) List(ctx context.Context, page, pageSize int) (BackupJobList, error) {
	return s.Store.ListBackupJobs(ctx, page, pageSize)
}

func (s BackupService) Detail(ctx context.Context, id string) (BackupJob, error) {
	return s.Store.GetBackupJob(ctx, strings.TrimSpace(id))
}

func (s BackupService) Download(ctx context.Context, id string) (BackupDownload, error) {
	job, err := s.Store.GetBackupJob(ctx, strings.TrimSpace(id))
	if err != nil {
		return BackupDownload{}, err
	}
	if job.Status != JobSucceeded {
		return BackupDownload{}, fmt.Errorf("backup %s is not ready for download: status %s", job.ID, job.Status)
	}
	if strings.TrimSpace(job.BackupFilePath) == "" {
		return BackupDownload{}, fmt.Errorf("backup %s has no package file path", job.ID)
	}
	info, err := os.Stat(job.BackupFilePath)
	if err != nil {
		return BackupDownload{}, fmt.Errorf("read backup file: %w", err)
	}
	if info.IsDir() {
		return BackupDownload{}, fmt.Errorf("backup file path is a directory: %s", job.BackupFilePath)
	}
	fileName := strings.TrimSpace(job.BackupFileName)
	if fileName == "" {
		fileName = filepath.Base(job.BackupFilePath)
	}
	return BackupDownload{
		FilePath:  job.BackupFilePath,
		FileName:  fileName,
		SizeBytes: info.Size(),
	}, nil
}

func (s BackupService) Delete(ctx context.Context, id string) error {
	job, err := s.Store.GetBackupJob(ctx, strings.TrimSpace(id))
	if err != nil {
		return err
	}
	if strings.TrimSpace(job.BackupFilePath) == "" {
		return fmt.Errorf("backup %s has no package file path", job.ID)
	}
	if err := os.Remove(job.BackupFilePath); err != nil {
		return fmt.Errorf("remove backup file: %w", err)
	}
	return s.Store.DeleteBackupJob(ctx, job.ID)
}

func (s BackupService) markBackupJobFailed(ctx context.Context, job BackupJob, cause error) (BackupJob, error) {
	finishedAt := s.now(ctx)
	job.Status = JobFailed
	job.BackupFileName = ""
	job.BackupFilePath = ""
	job.BackupSizeBytes = 0
	job.Manifest = nil
	job.Checksums = BackupChecksums{}
	job.FailureReason = cause.Error()
	job.FinishedAtMillis = &finishedAt
	job.UpdatedAtMillis = finishedAt
	if err := s.Store.MarkBackupJob(ctx, job); err != nil {
		return job, fmt.Errorf("%w; additionally failed to mark backup job failed: %v", cause, err)
	}
	return job, cause
}

func (s BackupService) createSnapshotDir() (string, error) {
	parent := strings.TrimSpace(s.PackageBuilder.WorkDir)
	if parent == "" {
		parent = os.TempDir()
	}
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return "", fmt.Errorf("create backup snapshot work dir: %w", err)
	}
	dir, err := os.MkdirTemp(parent, "sqlite-snapshot-*")
	if err != nil {
		return "", fmt.Errorf("create sqlite snapshot dir: %w", err)
	}
	return dir, nil
}

func (s BackupService) snapshot(ctx context.Context, targetPath string) error {
	if s.SnapshotSQLite != nil {
		return s.SnapshotSQLite(ctx, s.SQLDB, targetPath)
	}
	return SnapshotSQLite(ctx, s.SQLDB, targetPath)
}

func (s BackupService) backupManifest(id string, createdAtMillis int64) (BackupManifest, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return BackupManifest{}, fmt.Errorf("read source hostname: %w", err)
	}
	return BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            id,
		BackupType:          string(BackupJobManual),
		CreatedAt:           time.UnixMilli(createdAtMillis).UTC().Format(time.RFC3339),
		SourceHostname:      hostname,
		SourcePublicBaseURL: s.Env.PublicBaseURL,
		BackupScope:         []string{"database"},
	}, nil
}

func (s BackupService) now(ctx context.Context) int64 {
	if s.NowMillis != nil {
		return s.NowMillis(ctx)
	}
	return time.Now().UnixMilli()
}

func (s BackupService) newID(prefix string) (string, error) {
	if s.NewID != nil {
		return s.NewID(prefix)
	}
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano()), nil
}

func backupActorID(actorID string) string {
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		return "platform_admin"
	}
	return actorID
}
