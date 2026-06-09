package platform

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	defaultRestoreMaxUploadBytes        int64 = 1024 * 1024 * 1024
	restoreUploadMultipartOverheadBytes int64 = 1024 * 1024
)

type RestoreService struct {
	Store      BackupStore
	Env        RuntimeEnvironment
	UploadDir  string
	Prechecker RestorePrechecker
	Limits     BackupPackageLimits
	NowMillis  func(context.Context) int64
	NewID      func(prefix string) (string, error)
}

func (s RestoreService) Upload(ctx context.Context, originalName string, input io.Reader) (RestoreUpload, error) {
	if input == nil {
		return RestoreUpload{}, RestoreValidationError{Message: "restore upload file is required"}
	}
	baseName, err := restoreUploadFileName(originalName)
	if err != nil {
		return RestoreUpload{}, err
	}
	uploadDir := s.restoreUploadDir()
	if err := os.MkdirAll(uploadDir, 0o700); err != nil {
		return RestoreUpload{}, fmt.Errorf("create restore upload dir: %w", err)
	}
	if err := checkWritableRestoreDir(uploadDir); err != nil {
		return RestoreUpload{}, fmt.Errorf("restore upload dir is not writable: %w", err)
	}
	limits := s.effectiveLimits()
	if sizeBytes, ok, err := restoreUploadRemainingSize(input); err != nil {
		return RestoreUpload{}, err
	} else if ok && limits.MaxUploadBytes > 0 && sizeBytes > limits.MaxUploadBytes {
		return RestoreUpload{}, RestoreValidationError{Message: fmt.Sprintf("restore upload size %d exceeds limit %d", sizeBytes, limits.MaxUploadBytes)}
	}

	id, err := s.newID("upload")
	if err != nil {
		return RestoreUpload{}, err
	}
	targetPath := filepath.Join(uploadDir, id+"-"+baseName)
	output, err := os.OpenFile(targetPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return RestoreUpload{}, fmt.Errorf("create restore upload file: %w", err)
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(targetPath)
		}
	}()

	sizeBytes, err := copyRestoreUpload(ctx, output, input, limits)
	closeErr := output.Close()
	if err != nil {
		return RestoreUpload{}, err
	}
	if closeErr != nil {
		return RestoreUpload{}, fmt.Errorf("close restore upload file: %w", closeErr)
	}
	cleanup = false
	return RestoreUpload{
		FilePath:  targetPath,
		FileName:  baseName,
		SizeBytes: sizeBytes,
	}, nil
}

func (s RestoreService) Validate(ctx context.Context, packagePath string, actorID string) (RestoreJob, error) {
	return s.runPrecheck(ctx, RestoreJobValidate, packagePath, actorID)
}

func (s RestoreService) DryRun(ctx context.Context, packagePath string, actorID string) (RestoreJob, error) {
	return s.runPrecheck(ctx, RestoreJobDryRun, packagePath, actorID)
}

func (s RestoreService) List(ctx context.Context, page, pageSize int) (RestoreJobList, error) {
	return s.Store.ListRestoreJobs(ctx, page, pageSize)
}

func (s RestoreService) Detail(ctx context.Context, id string) (RestoreJob, error) {
	return s.Store.GetRestoreJob(ctx, strings.TrimSpace(id))
}

func (s RestoreService) runPrecheck(ctx context.Context, jobType RestoreJobType, packagePath string, actorID string) (RestoreJob, error) {
	id, err := s.newID("restore")
	if err != nil {
		return RestoreJob{}, err
	}
	startedAt := s.now(ctx)
	job := RestoreJob{
		ID:               id,
		JobType:          jobType,
		Status:           RestoreJobRunning,
		UploadedFilePath: strings.TrimSpace(packagePath),
		StartedAtMillis:  &startedAt,
		CreatedBy:        backupActorID(actorID),
		CreatedAtMillis:  startedAt,
		UpdatedAtMillis:  startedAt,
	}
	if err := s.Store.CreateRestoreJob(ctx, job); err != nil {
		return RestoreJob{}, err
	}

	prechecker := s.effectivePrechecker()
	var report RestorePrecheckReport
	var impact RestoreImpactSummary
	switch jobType {
	case RestoreJobValidate:
		report, err = prechecker.Validate(ctx, job.UploadedFilePath)
	case RestoreJobDryRun:
		report, impact, err = prechecker.DryRun(ctx, job.UploadedFilePath)
	default:
		err = RestoreValidationError{Message: fmt.Sprintf("unsupported restore precheck job type %s", jobType)}
	}
	if err != nil {
		return s.markRestoreJobFailed(ctx, job, report, impact, err)
	}

	finishedAt := s.now(ctx)
	job.Status = RestoreJobSucceeded
	job.Manifest = report.Manifest
	job.PrecheckReport = report
	job.ImpactSummary = impact
	job.FailureReason = ""
	job.FinishedAtMillis = &finishedAt
	job.UpdatedAtMillis = finishedAt
	if err := s.Store.MarkRestoreJob(ctx, job); err != nil {
		return job, fmt.Errorf("mark restore job succeeded: %w", err)
	}
	return job, nil
}

func (s RestoreService) markRestoreJobFailed(ctx context.Context, job RestoreJob, report RestorePrecheckReport, impact RestoreImpactSummary, cause error) (RestoreJob, error) {
	finishedAt := s.now(ctx)
	job.Status = RestoreJobFailed
	job.Manifest = report.Manifest
	job.PrecheckReport = report
	job.ImpactSummary = impact
	job.FailureReason = cause.Error()
	job.FinishedAtMillis = &finishedAt
	job.UpdatedAtMillis = finishedAt
	if err := s.Store.MarkRestoreJob(ctx, job); err != nil {
		return job, fmt.Errorf("%w; failed to mark restore job failed: %v", cause, err)
	}
	return job, cause
}

func (s RestoreService) effectivePrechecker() RestorePrechecker {
	prechecker := s.Prechecker
	if prechecker.Env == (RuntimeEnvironment{}) {
		prechecker.Env = s.Env
	}
	if prechecker.Limits == (BackupPackageLimits{}) {
		prechecker.Limits = s.effectiveLimits()
	}
	return prechecker
}

func (s RestoreService) effectiveLimits() BackupPackageLimits {
	limits := s.Limits
	limits.MaxUploadBytes = EffectiveRestoreUploadLimit(limits)
	return limits
}

func EffectiveRestoreUploadLimit(limits BackupPackageLimits) int64 {
	if limits.MaxUploadBytes > 0 {
		return limits.MaxUploadBytes
	}
	return defaultRestoreMaxUploadBytes
}

func EffectiveRestoreUploadHTTPBodyLimit(limits BackupPackageLimits) int64 {
	maxBytes := EffectiveRestoreUploadLimit(limits)
	if maxBytes <= 0 {
		return 0
	}
	const maxInt64 = int64(1<<63 - 1)
	if maxBytes > maxInt64-restoreUploadMultipartOverheadBytes {
		return maxInt64
	}
	return maxBytes + restoreUploadMultipartOverheadBytes
}

func (s RestoreService) restoreUploadDir() string {
	if strings.TrimSpace(s.UploadDir) != "" {
		return strings.TrimSpace(s.UploadDir)
	}
	if strings.TrimSpace(s.Env.DataDir) != "" {
		return filepath.Join(s.Env.DataDir, "restore-uploads")
	}
	return filepath.Join(os.TempDir(), "workstation-cfn-restore-uploads")
}

func (s RestoreService) now(ctx context.Context) int64 {
	if s.NowMillis != nil {
		return s.NowMillis(ctx)
	}
	return time.Now().UnixMilli()
}

func (s RestoreService) newID(prefix string) (string, error) {
	if s.NewID != nil {
		return s.NewID(prefix)
	}
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano()), nil
}

func restoreUploadFileName(originalName string) (string, error) {
	name := strings.TrimSpace(originalName)
	if name == "" {
		return "", RestoreValidationError{Message: "restore upload file name is required"}
	}
	if strings.ContainsRune(name, '\x00') {
		return "", RestoreValidationError{Message: "restore upload file name contains NUL byte"}
	}
	baseName := filepath.Base(name)
	if baseName == "." || baseName == string(filepath.Separator) || strings.TrimSpace(baseName) == "" {
		return "", RestoreValidationError{Message: "restore upload file name is invalid"}
	}
	if !strings.EqualFold(filepath.Ext(baseName), backupPackageExtension) {
		return "", RestoreValidationError{Message: fmt.Sprintf("restore upload must use %s extension", backupPackageExtension)}
	}
	return baseName, nil
}

func copyRestoreUpload(ctx context.Context, output *os.File, input io.Reader, limits BackupPackageLimits) (int64, error) {
	written, err := copyRestoreUploadWithContext(ctx, output, input, limits.MaxUploadBytes)
	if err != nil {
		var validationErr RestoreValidationError
		if errors.As(err, &validationErr) {
			return written, err
		}
		return written, fmt.Errorf("write restore upload file: %w", err)
	}
	return written, nil
}

func copyRestoreUploadWithContext(ctx context.Context, output *os.File, input io.Reader, maxBytes int64) (int64, error) {
	buffer := make([]byte, 32*1024)
	var written int64
	for {
		if err := ctx.Err(); err != nil {
			return written, err
		}
		n, readErr := input.Read(buffer)
		if n > 0 {
			nextWritten := written + int64(n)
			if maxBytes > 0 && nextWritten > maxBytes {
				return written, RestoreValidationError{Message: fmt.Sprintf("restore upload size exceeds limit %d", maxBytes)}
			}
			count, writeErr := output.Write(buffer[:n])
			written += int64(count)
			if writeErr != nil {
				return written, writeErr
			}
			if count != n {
				return written, io.ErrShortWrite
			}
		}
		if readErr == io.EOF {
			return written, nil
		}
		if readErr != nil {
			if errors.Is(readErr, context.Canceled) || errors.Is(readErr, context.DeadlineExceeded) {
				return written, readErr
			}
			return written, readErr
		}
	}
}

func restoreUploadRemainingSize(input io.Reader) (int64, bool, error) {
	seeker, ok := input.(io.Seeker)
	if !ok {
		return 0, false, nil
	}
	current, err := seeker.Seek(0, io.SeekCurrent)
	if err != nil {
		return 0, false, fmt.Errorf("read restore upload stream position: %w", err)
	}
	end, err := seeker.Seek(0, io.SeekEnd)
	if err != nil {
		return 0, false, fmt.Errorf("read restore upload size: %w", err)
	}
	if _, err := seeker.Seek(current, io.SeekStart); err != nil {
		return 0, false, fmt.Errorf("restore upload stream position: %w", err)
	}
	if end < current {
		return 0, false, fmt.Errorf("restore upload stream size is invalid")
	}
	return end - current, true, nil
}
