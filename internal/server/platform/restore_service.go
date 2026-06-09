package platform

import (
	"context"
	"encoding/json"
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
	RestoreRequiresRestartCode                = "RESTORE_REQUIRES_RESTART"
	RestoreMaintenanceLockRequiredCode        = "MAINTENANCE_LOCK_REQUIRED"
)

type RestoreService struct {
	Store                BackupStore
	Env                  RuntimeEnvironment
	UploadDir            string
	ReportDir            string
	Prechecker           RestorePrechecker
	BackupService        BackupService
	MaintenanceLock      *MaintenanceLock
	PreRestoreSnapshot   func(context.Context, string) (BackupJob, error)
	DBRestoreExecutor    DBRestoreExecutor
	SessionCleaner       RestoreSessionCleaner
	RestoreAuditRecorder RestoreAuditRecorder
	Limits               BackupPackageLimits
	NowMillis            func(context.Context) int64
	NewID                func(prefix string) (string, error)
}

type DBRestoreExecutor interface {
	RestoreDatabase(context.Context, DBRestoreRequest) (DBRestoreResult, error)
}

type DBRestoreRequest struct {
	JobID                 string
	ActorID               string
	PackageFileName       string
	ExtractedDatabasePath string
	TargetDatabasePath    string
	PreRestoreSnapshotID  string
	Manifest              *BackupManifest
}

type DBRestoreResult struct {
	DatabaseReplaced bool
	RequiresRestart  bool
	Message          string
}

type RestoreSessionCleaner interface {
	ClearRestoreSessions(context.Context) error
}

type RestoreAuditRecorder interface {
	RecordRestoreAudit(context.Context, RestoreAuditEvent) error
}

type RestoreAuditEvent struct {
	JobID         string
	BackupID      string
	Result        string
	FailureReason string
	ActorID       string
	AtMillis      int64
}

type RestoreExecutionError struct {
	Code    string
	Message string
	Cause   error
}

func (e RestoreExecutionError) Error() string {
	message := strings.TrimSpace(e.Message)
	if message == "" && e.Cause != nil {
		message = e.Cause.Error()
	}
	if message == "" {
		message = "restore execution failed"
	}
	if strings.TrimSpace(e.Code) == "" {
		return message
	}
	return e.Code + ": " + message
}

func (e RestoreExecutionError) Unwrap() error {
	return e.Cause
}

type restoreExecutionReport struct {
	JobID                string          `json:"job_id"`
	Status               string          `json:"status"`
	Code                 string          `json:"code,omitempty"`
	Message              string          `json:"message,omitempty"`
	ActorID              string          `json:"actor_id,omitempty"`
	UploadRef            string          `json:"upload_ref,omitempty"`
	PackageFileName      string          `json:"package_file_name,omitempty"`
	BackupID             string          `json:"backup_id,omitempty"`
	PreRestoreSnapshotID string          `json:"pre_restore_snapshot_id,omitempty"`
	Manifest             *BackupManifest `json:"manifest,omitempty"`
	StartedAtMillis      int64           `json:"started_at"`
	FinishedAtMillis     *int64          `json:"finished_at,omitempty"`
	Events               []string        `json:"events"`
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
	uploadedFileRef := id + backupPackageExtension
	targetPath := filepath.Join(uploadDir, uploadedFileRef)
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
		UploadID:        id,
		UploadedFileRef: uploadedFileRef,
		FilePath:        targetPath,
		FileName:        baseName,
		SizeBytes:       sizeBytes,
	}, nil
}

func (s RestoreService) Validate(ctx context.Context, uploadRef string, actorID string) (RestoreJob, error) {
	return s.runPrecheck(ctx, RestoreJobValidate, uploadRef, actorID)
}

func (s RestoreService) DryRun(ctx context.Context, uploadRef string, actorID string) (RestoreJob, error) {
	return s.runPrecheck(ctx, RestoreJobDryRun, uploadRef, actorID)
}

func (s RestoreService) ExecuteCurrentRestore(ctx context.Context, uploadRef string, actorID string) (RestoreJob, error) {
	lock := s.MaintenanceLock
	if lock == nil {
		return RestoreJob{}, RestoreExecutionError{Code: RestoreMaintenanceLockRequiredCode, Message: "restore execution requires the shared maintenance lock"}
	}
	release, acquired := lock.TryAcquire("restore_current")
	if !acquired {
		return RestoreJob{}, RestoreExecutionError{Code: "MAINTENANCE_LOCK_ACTIVE", Message: "another backup or restore operation is already running: " + lock.Reason()}
	}
	defer release()

	id, err := s.newID("restore")
	if err != nil {
		return RestoreJob{}, err
	}
	startedAt := s.now(ctx)
	actor := backupActorID(actorID)
	job := RestoreJob{
		ID:               id,
		JobType:          RestoreJobRestoreCurrent,
		Status:           RestoreJobRunning,
		UploadedFilePath: strings.TrimSpace(uploadRef),
		StartedAtMillis:  &startedAt,
		CreatedBy:        actor,
		CreatedAtMillis:  startedAt,
		UpdatedAtMillis:  startedAt,
	}
	if err := s.Store.CreateRestoreJob(ctx, job); err != nil {
		return RestoreJob{}, err
	}

	report := restoreExecutionReport{
		JobID:           job.ID,
		Status:          string(job.Status),
		ActorID:         actor,
		UploadRef:       job.UploadedFilePath,
		StartedAtMillis: startedAt,
		Events:          []string{"started"},
	}

	packagePath, err := s.resolveUploadReference(job.UploadedFilePath)
	if err != nil {
		return s.failRestoreExecution(ctx, job, &report, restoreUploadReferenceFailureReport(err.Error()), RestoreImpactSummary{}, err, "UPLOAD_REFERENCE_INVALID")
	}
	report.PackageFileName = filepath.Base(packagePath)

	prechecker := s.effectivePrechecker()
	precheckReport, err := prechecker.Validate(ctx, packagePath)
	impact := prechecker.impactSummary(precheckReport)
	job.Manifest = precheckReport.Manifest
	job.PrecheckReport = precheckReport
	job.ImpactSummary = impact
	if precheckReport.Manifest != nil {
		report.Manifest = precheckReport.Manifest
		report.BackupID = precheckReport.Manifest.BackupID
	}
	if err != nil {
		return s.failRestoreExecution(ctx, job, &report, precheckReport, impact, err, "RESTORE_PACKAGE_INVALID")
	}
	report.Events = append(report.Events, "validated")
	if _, err := s.writeRestoreExecutionReport(report); err != nil {
		return s.failRestoreExecution(ctx, job, &report, precheckReport, impact, err, "RESTORE_REPORT_WRITE_FAILED")
	}

	snapshot, err := s.createPreRestoreSnapshot(ctx, actor)
	if err != nil {
		return s.failRestoreExecution(ctx, job, &report, precheckReport, impact, fmt.Errorf("create pre_restore_snapshot: %w", err), "PRE_RESTORE_SNAPSHOT_FAILED")
	}
	job.BackupJobID = snapshot.ID
	report.PreRestoreSnapshotID = snapshot.ID
	report.Events = append(report.Events, "pre_restore_snapshot_created")
	if _, err := s.writeRestoreExecutionReport(report); err != nil {
		return s.failRestoreExecution(ctx, job, &report, precheckReport, impact, err, "RESTORE_REPORT_WRITE_FAILED")
	}

	if s.DBRestoreExecutor == nil {
		err := RestoreExecutionError{
			Code:    RestoreRequiresRestartCode,
			Message: "current process cannot safely quiesce and replace the SQLite database; restart the server and run the offline restore flow using the pre_restore_snapshot if rollback is needed",
		}
		return s.failRestoreExecution(ctx, job, &report, precheckReport, impact, err, RestoreRequiresRestartCode)
	}

	extractParent, extractedDB, err := s.extractRestoreDatabaseForExecution(ctx, packagePath)
	if err != nil {
		return s.failRestoreExecution(ctx, job, &report, precheckReport, impact, err, "RESTORE_EXTRACT_FAILED")
	}
	defer os.RemoveAll(extractParent)

	result, err := s.DBRestoreExecutor.RestoreDatabase(ctx, DBRestoreRequest{
		JobID:                 job.ID,
		ActorID:               actor,
		PackageFileName:       filepath.Base(packagePath),
		ExtractedDatabasePath: extractedDB,
		TargetDatabasePath:    strings.TrimSpace(s.Env.DatabasePath),
		PreRestoreSnapshotID:  snapshot.ID,
		Manifest:              precheckReport.Manifest,
	})
	if err != nil {
		return s.failRestoreExecution(ctx, job, &report, precheckReport, impact, err, "RESTORE_EXECUTION_FAILED")
	}
	if result.RequiresRestart {
		err := RestoreExecutionError{Code: RestoreRequiresRestartCode, Message: firstNonEmptyRestoreMessage(result.Message, "restore executor requires restart before database replacement")}
		return s.failRestoreExecution(ctx, job, &report, precheckReport, impact, err, RestoreRequiresRestartCode)
	}
	if !result.DatabaseReplaced {
		err := RestoreExecutionError{Code: "RESTORE_DATABASE_NOT_REPLACED", Message: firstNonEmptyRestoreMessage(result.Message, "restore executor did not replace the database")}
		return s.failRestoreExecution(ctx, job, &report, precheckReport, impact, err, "RESTORE_DATABASE_NOT_REPLACED")
	}
	report.Events = append(report.Events, "database_replaced")

	if s.SessionCleaner != nil {
		if err := s.SessionCleaner.ClearRestoreSessions(ctx); err != nil {
			return s.failRestoreExecution(ctx, job, &report, precheckReport, impact, fmt.Errorf("clear sessions after restore: %w", err), "RESTORE_SESSION_CLEANUP_FAILED")
		}
		report.Events = append(report.Events, "sessions_cleared")
	}

	finishedAt := s.now(ctx)
	job.Status = RestoreJobSucceeded
	job.FailureReason = ""
	job.FinishedAtMillis = &finishedAt
	job.UpdatedAtMillis = finishedAt
	if err := s.Store.MarkRestoreJob(ctx, job); err != nil {
		return job, fmt.Errorf("mark restore job succeeded: %w", err)
	}
	report.Status = string(job.Status)
	report.Code = ""
	report.Message = firstNonEmptyRestoreMessage(result.Message, "restore completed")
	report.FinishedAtMillis = &finishedAt
	report.Events = append(report.Events, "succeeded")
	if _, err := s.writeRestoreExecutionReport(report); err != nil {
		return job, err
	}
	if err := s.recordRestoreAudit(ctx, job, "success", ""); err != nil {
		return job, err
	}
	return job, nil
}

func (s RestoreService) List(ctx context.Context, page, pageSize int) (RestoreJobList, error) {
	return s.Store.ListRestoreJobs(ctx, page, pageSize)
}

func (s RestoreService) Detail(ctx context.Context, id string) (RestoreJob, error) {
	return s.Store.GetRestoreJob(ctx, strings.TrimSpace(id))
}

func (s RestoreService) runPrecheck(ctx context.Context, jobType RestoreJobType, uploadRef string, actorID string) (RestoreJob, error) {
	id, err := s.newID("restore")
	if err != nil {
		return RestoreJob{}, err
	}
	startedAt := s.now(ctx)
	job := RestoreJob{
		ID:               id,
		JobType:          jobType,
		Status:           RestoreJobRunning,
		UploadedFilePath: strings.TrimSpace(uploadRef),
		StartedAtMillis:  &startedAt,
		CreatedBy:        backupActorID(actorID),
		CreatedAtMillis:  startedAt,
		UpdatedAtMillis:  startedAt,
	}
	if err := s.Store.CreateRestoreJob(ctx, job); err != nil {
		return RestoreJob{}, err
	}

	packagePath, err := s.resolveUploadReference(job.UploadedFilePath)
	if err != nil {
		return s.markRestoreJobFailed(ctx, job, restoreUploadReferenceFailureReport(err.Error()), RestoreImpactSummary{}, err)
	}

	prechecker := s.effectivePrechecker()
	var report RestorePrecheckReport
	var impact RestoreImpactSummary
	switch jobType {
	case RestoreJobValidate:
		report, err = prechecker.Validate(ctx, packagePath)
	case RestoreJobDryRun:
		report, impact, err = prechecker.DryRun(ctx, packagePath)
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

func (s RestoreService) failRestoreExecution(ctx context.Context, job RestoreJob, report *restoreExecutionReport, precheck RestorePrecheckReport, impact RestoreImpactSummary, cause error, code string) (RestoreJob, error) {
	var reportErr error
	if report != nil {
		finishedAt := s.now(ctx)
		report.Status = string(RestoreJobFailed)
		report.Code = code
		report.Message = cause.Error()
		report.FinishedAtMillis = &finishedAt
		report.Events = append(report.Events, "failed")
		_, reportErr = s.writeRestoreExecutionReport(*report)
	}
	failed, err := s.markRestoreJobFailed(ctx, job, precheck, impact, cause)
	if auditErr := s.recordRestoreAudit(ctx, failed, "failure", cause.Error()); auditErr != nil {
		err = fmt.Errorf("%w; failed to record restore failure audit: %v", err, auditErr)
	}
	if reportErr != nil {
		err = fmt.Errorf("%w; failed to write restore report: %v", err, reportErr)
	}
	return failed, err
}

func (s RestoreService) createPreRestoreSnapshot(ctx context.Context, actorID string) (BackupJob, error) {
	if s.PreRestoreSnapshot != nil {
		return s.PreRestoreSnapshot(ctx, actorID)
	}
	if s.BackupService.Store.q == nil {
		return BackupJob{}, errors.New("pre_restore_snapshot backup service is required")
	}
	return s.BackupService.CreatePreRestoreSnapshot(ctx, actorID)
}

func (s RestoreService) extractRestoreDatabaseForExecution(ctx context.Context, packagePath string) (string, string, error) {
	parent := strings.TrimSpace(s.Env.DataDir)
	if parent == "" {
		parent = os.TempDir()
	}
	workParent := filepath.Join(parent, "restore-execute")
	if err := os.MkdirAll(workParent, 0o700); err != nil {
		return "", "", fmt.Errorf("create restore execution work dir: %w", err)
	}
	extractParent, err := os.MkdirTemp(workParent, "extract-parent-*")
	if err != nil {
		return "", "", fmt.Errorf("create restore execution extract parent: %w", err)
	}
	extractTarget := filepath.Join(extractParent, "extract")
	if _, err := ValidateBackupPackage(ctx, packagePath, extractTarget, s.effectiveLimits()); err != nil {
		_ = os.RemoveAll(extractParent)
		return "", "", err
	}
	return extractParent, filepath.Join(extractTarget, filepath.FromSlash(backupDatabasePackagePath)), nil
}

func (s RestoreService) writeRestoreExecutionReport(report restoreExecutionReport) (string, error) {
	reportDir := s.restoreReportDir()
	if err := os.MkdirAll(reportDir, 0o700); err != nil {
		return "", fmt.Errorf("create restore report dir: %w", err)
	}
	if err := checkWritableRestoreDir(reportDir); err != nil {
		return "", fmt.Errorf("restore report dir is not writable: %w", err)
	}
	fileName := "restore_" + safeRestoreReportID(report.JobID) + ".json"
	targetPath := filepath.Join(reportDir, fileName)
	raw, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal restore report: %w", err)
	}
	raw = append(raw, '\n')
	tmp, err := os.CreateTemp(reportDir, "."+fileName+".tmp-*")
	if err != nil {
		return "", fmt.Errorf("create restore report temp file: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("write restore report: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("close restore report: %w", err)
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("publish restore report: %w", err)
	}
	return targetPath, nil
}

func (s RestoreService) recordRestoreAudit(ctx context.Context, job RestoreJob, result string, failureReason string) error {
	if s.RestoreAuditRecorder == nil {
		return nil
	}
	backupID := ""
	if job.Manifest != nil {
		backupID = job.Manifest.BackupID
	}
	return s.RestoreAuditRecorder.RecordRestoreAudit(ctx, RestoreAuditEvent{
		JobID:         job.ID,
		BackupID:      backupID,
		Result:        result,
		FailureReason: failureReason,
		ActorID:       job.CreatedBy,
		AtMillis:      s.now(ctx),
	})
}

func (s RestoreService) resolveUploadReference(ref string) (string, error) {
	ref = strings.TrimSpace(ref)
	if err := validateRestoreUploadReference(ref); err != nil {
		return "", err
	}
	uploadDir, err := filepath.Abs(s.restoreUploadDir())
	if err != nil {
		return "", RestoreValidationError{Message: fmt.Sprintf("resolve restore upload dir: %v", err)}
	}
	if strings.EqualFold(filepath.Ext(ref), backupPackageExtension) {
		return s.resolveUploadedFileRef(uploadDir, ref)
	}
	return s.resolveUploadID(uploadDir, ref)
}

func (s RestoreService) resolveUploadID(uploadDir string, uploadID string) (string, error) {
	entries, err := os.ReadDir(uploadDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", RestoreValidationError{Message: "restore upload reference not found"}
		}
		return "", RestoreValidationError{Message: fmt.Sprintf("read restore upload dir: %v", err)}
	}
	exactRef := uploadID + backupPackageExtension
	var matched string
	for _, entry := range entries {
		name := entry.Name()
		switch {
		case name == exactRef:
		case strings.HasPrefix(name, uploadID+"-") && strings.EqualFold(filepath.Ext(name), backupPackageExtension):
		default:
			continue
		}
		if matched != "" {
			return "", RestoreValidationError{Message: "restore upload reference is ambiguous"}
		}
		matched = name
	}
	if matched == "" {
		return "", RestoreValidationError{Message: "restore upload reference not found"}
	}
	return s.resolveUploadedFileRef(uploadDir, matched)
}

func (s RestoreService) resolveUploadedFileRef(uploadDir string, fileRef string) (string, error) {
	if !strings.EqualFold(filepath.Ext(fileRef), backupPackageExtension) {
		return "", RestoreValidationError{Message: fmt.Sprintf("restore upload reference must point to a %s file", backupPackageExtension)}
	}
	candidate := filepath.Clean(filepath.Join(uploadDir, fileRef))
	if !pathContainedInDir(uploadDir, candidate) {
		return "", RestoreValidationError{Message: "restore upload reference escapes upload directory"}
	}
	info, err := os.Lstat(candidate)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", RestoreValidationError{Message: "restore upload reference not found"}
		}
		return "", RestoreValidationError{Message: fmt.Sprintf("read restore upload reference: %v", err)}
	}
	if !info.Mode().IsRegular() {
		return "", RestoreValidationError{Message: "restore upload reference must point to a regular file"}
	}
	return candidate, nil
}

func validateRestoreUploadReference(ref string) error {
	if ref == "" {
		return RestoreValidationError{Message: "restore upload reference is required"}
	}
	if filepath.IsAbs(ref) || filepath.VolumeName(ref) != "" {
		return RestoreValidationError{Message: "restore upload reference must not be an absolute path"}
	}
	if strings.Contains(ref, "..") {
		return RestoreValidationError{Message: "restore upload reference must not contain .."}
	}
	if strings.Contains(ref, "/") || strings.Contains(ref, `\`) {
		return RestoreValidationError{Message: "restore upload reference must not contain path separators"}
	}
	if strings.Contains(ref, ":") {
		return RestoreValidationError{Message: "restore upload reference must not contain a drive or volume name"}
	}
	return nil
}

func pathContainedInDir(dir string, candidate string) bool {
	rel, err := filepath.Rel(dir, candidate)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func restoreUploadReferenceFailureReport(message string) RestorePrecheckReport {
	report := newBackupPackageValidationReport()
	report.FailureReason = message
	report.Errors = append(report.Errors, message)
	addBackupValidationCheck(&report, "upload_reference", BackupValidationCheckFailed, message)
	return report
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

func (s RestoreService) restoreReportDir() string {
	if strings.TrimSpace(s.ReportDir) != "" {
		return strings.TrimSpace(s.ReportDir)
	}
	if strings.TrimSpace(s.Env.DataDir) != "" {
		return filepath.Join(s.Env.DataDir, "restore-reports")
	}
	return filepath.Join(os.TempDir(), "workstation-cfn-restore-reports")
}

func (s RestoreService) now(ctx context.Context) int64 {
	if s.NowMillis != nil {
		return s.NowMillis(ctx)
	}
	return time.Now().UnixMilli()
}

func ReplaceSQLiteDatabaseFile(ctx context.Context, sourceDatabasePath string, targetDatabasePath string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	sourceDatabasePath = strings.TrimSpace(sourceDatabasePath)
	targetDatabasePath = strings.TrimSpace(targetDatabasePath)
	if sourceDatabasePath == "" {
		return errors.New("source database path is required")
	}
	if targetDatabasePath == "" {
		return errors.New("target database path is required")
	}
	if strings.ContainsRune(sourceDatabasePath, '\x00') || strings.ContainsRune(targetDatabasePath, '\x00') {
		return errors.New("database path contains NUL byte")
	}
	sourceInfo, err := os.Stat(sourceDatabasePath)
	if err != nil {
		return fmt.Errorf("read source database: %w", err)
	}
	if sourceInfo.IsDir() {
		return fmt.Errorf("source database is a directory: %s", sourceDatabasePath)
	}
	targetDir := filepath.Dir(targetDatabasePath)
	if err := os.MkdirAll(targetDir, 0o700); err != nil {
		return fmt.Errorf("create target database dir: %w", err)
	}
	temp, err := os.CreateTemp(targetDir, ".restore-db-*")
	if err != nil {
		return fmt.Errorf("create temporary restored database: %w", err)
	}
	tempPath := temp.Name()
	cleanupTemp := true
	defer func() {
		if cleanupTemp {
			_ = os.Remove(tempPath)
		}
	}()
	input, err := os.Open(sourceDatabasePath)
	if err != nil {
		_ = temp.Close()
		return fmt.Errorf("open source database: %w", err)
	}
	_, copyErr := io.Copy(temp, input)
	closeInputErr := input.Close()
	closeTempErr := temp.Close()
	if copyErr != nil {
		return fmt.Errorf("copy restored database: %w", copyErr)
	}
	if closeInputErr != nil {
		return fmt.Errorf("close source database: %w", closeInputErr)
	}
	if closeTempErr != nil {
		return fmt.Errorf("close temporary restored database: %w", closeTempErr)
	}
	backupPrefix := targetDatabasePath + ".pre-restore-" + fmt.Sprintf("%d", time.Now().UnixNano())
	backupPath := backupPrefix
	hadTarget := false
	if _, err := os.Stat(targetDatabasePath); err == nil {
		hadTarget = true
		if err := os.Rename(targetDatabasePath, backupPath); err != nil {
			return fmt.Errorf("move current database before restore: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check target database: %w", err)
	}
	if err := moveSQLiteSidecars(targetDatabasePath, backupPrefix); err != nil {
		if hadTarget {
			_ = os.Rename(backupPath, targetDatabasePath)
		}
		return err
	}
	if err := os.Rename(tempPath, targetDatabasePath); err != nil {
		if hadTarget {
			_ = os.Rename(backupPath, targetDatabasePath)
		}
		return fmt.Errorf("publish restored database: %w", err)
	}
	cleanupTemp = false
	for _, sidecarPath := range sqliteSidecarPaths(targetDatabasePath) {
		if err := os.Remove(sidecarPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove stale sqlite sidecar %s: %w", filepath.Base(sidecarPath), err)
		}
	}
	return nil
}

func sqliteSidecarPaths(databasePath string) []string {
	return []string{databasePath + "-wal", databasePath + "-shm"}
}

func moveSQLiteSidecars(databasePath string, backupPrefix string) error {
	for _, sidecarPath := range sqliteSidecarPaths(databasePath) {
		if _, err := os.Stat(sidecarPath); err == nil {
			backupPath := backupPrefix + filepath.Base(sidecarPath[len(databasePath):])
			if err := os.Rename(sidecarPath, backupPath); err != nil {
				return fmt.Errorf("move current sqlite sidecar %s: %w", filepath.Base(sidecarPath), err)
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("check sqlite sidecar %s: %w", filepath.Base(sidecarPath), err)
		}
	}
	return nil
}

func safeRestoreReportID(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return "unknown"
	}
	var builder strings.Builder
	for _, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			builder.WriteRune(r)
			continue
		}
		builder.WriteByte('_')
	}
	value := builder.String()
	if value == "" {
		return "unknown"
	}
	return value
}

func firstNonEmptyRestoreMessage(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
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
