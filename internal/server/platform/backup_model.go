package platform

import (
	"fmt"
)

const (
	DefaultBackupPolicyID = "default"
	BackupFormatVersion   = "1"

	defaultBackupDir                  = "/data/backups"
	defaultBackupCapacityWarningBytes = int64(5368709120)
)

type BackupJobType string
type BackupJobStatus string
type RestoreJobType string
type RestoreJobStatus string

const (
	BackupJobManual             BackupJobType = "manual"
	BackupJobScheduled          BackupJobType = "scheduled"
	BackupJobPreRestoreSnapshot BackupJobType = "pre_restore_snapshot"

	JobPending   BackupJobStatus = "pending"
	JobRunning   BackupJobStatus = "running"
	JobSucceeded BackupJobStatus = "succeeded"
	JobFailed    BackupJobStatus = "failed"
	JobCanceled  BackupJobStatus = "canceled"

	RestoreJobValidate         RestoreJobType = "validate"
	RestoreJobDryRun           RestoreJobType = "dry_run"
	RestoreJobRestoreCurrent   RestoreJobType = "restore_current"
	RestoreJobRestoreMigration RestoreJobType = "restore_migration"

	RestoreJobPending   RestoreJobStatus = "pending"
	RestoreJobRunning   RestoreJobStatus = "running"
	RestoreJobSucceeded RestoreJobStatus = "succeeded"
	RestoreJobFailed    RestoreJobStatus = "failed"
	RestoreJobCanceled  RestoreJobStatus = "canceled"
)

type BackupManifest struct {
	FormatVersion         string   `json:"format_version"`
	BackupID              string   `json:"backup_id"`
	BackupType            string   `json:"backup_type"`
	CreatedAt             string   `json:"created_at"`
	SourceControlPlaneID  string   `json:"source_control_plane_id"`
	SourceHostname        string   `json:"source_hostname"`
	SourcePublicBaseURL   string   `json:"source_public_base_url"`
	AppVersion            string   `json:"app_version"`
	GitCommit             string   `json:"git_commit"`
	SchemaVersion         int64    `json:"schema_version"`
	BackupScope           []string `json:"backup_scope"`
	RequiresMinAppVersion string   `json:"requires_min_app_version"`
	Notes                 string   `json:"notes"`
}

type BackupPolicy struct {
	ID                   string `json:"id"`
	Enabled              bool   `json:"enabled"`
	ScheduleType         string `json:"schedule_type"`
	ScheduleTime         string `json:"schedule_time"`
	ScheduleWeekday      int64  `json:"schedule_weekday"`
	RetentionCount       int64  `json:"retention_count"`
	RetentionDays        int64  `json:"retention_days"`
	BackupDir            string `json:"backup_dir"`
	CapacityWarningBytes int64  `json:"capacity_warning_bytes"`
	LastRunAtMillis      *int64 `json:"last_run_at,omitempty"`
	LastStatus           string `json:"last_status"`
	CreatedAtMillis      int64  `json:"created_at"`
	UpdatedAtMillis      int64  `json:"updated_at"`
	UpdatedBy            string `json:"updated_by"`
}

type BackupOverview struct {
	Policy    BackupPolicy  `json:"policy"`
	Jobs      BackupJobList `json:"jobs"`
	LatestJob *BackupJob    `json:"latest_job,omitempty"`
}

type BackupJob struct {
	ID               string          `json:"id"`
	JobType          BackupJobType   `json:"job_type"`
	Status           BackupJobStatus `json:"status"`
	BackupFileName   string          `json:"backup_file_name"`
	BackupFilePath   string          `json:"backup_file_path"`
	BackupSizeBytes  int64           `json:"backup_size_bytes"`
	BackupScope      []string        `json:"backup_scope"`
	Manifest         *BackupManifest `json:"manifest,omitempty"`
	Checksums        BackupChecksums `json:"checksums"`
	FailureReason    string          `json:"failure_reason"`
	StartedAtMillis  *int64          `json:"started_at,omitempty"`
	FinishedAtMillis *int64          `json:"finished_at,omitempty"`
	CreatedBy        string          `json:"created_by"`
	CreatedAtMillis  int64           `json:"created_at"`
	UpdatedAtMillis  int64           `json:"updated_at"`
}

type BackupJobList struct {
	Items    []BackupJob `json:"items"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

type BackupDownload struct {
	FilePath  string `json:"file_path"`
	FileName  string `json:"file_name"`
	SizeBytes int64  `json:"size_bytes"`
}

type RestoreJob struct {
	ID               string                `json:"id"`
	JobType          RestoreJobType        `json:"job_type"`
	Status           RestoreJobStatus      `json:"status"`
	BackupJobID      string                `json:"backup_job_id"`
	UploadedFilePath string                `json:"uploaded_file_path"`
	Manifest         *BackupManifest       `json:"manifest,omitempty"`
	PrecheckReport   RestorePrecheckReport `json:"precheck_report"`
	ImpactSummary    RestoreImpactSummary  `json:"impact_summary"`
	FailureReason    string                `json:"failure_reason"`
	StartedAtMillis  *int64                `json:"started_at,omitempty"`
	FinishedAtMillis *int64                `json:"finished_at,omitempty"`
	CreatedBy        string                `json:"created_by"`
	CreatedAtMillis  int64                 `json:"created_at"`
	UpdatedAtMillis  int64                 `json:"updated_at"`
}

type RestoreJobList struct {
	Items    []RestoreJob `json:"items"`
	Total    int64        `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
}

type RestoreUpload struct {
	UploadID        string `json:"upload_id"`
	UploadedFileRef string `json:"uploaded_file_ref"`
	FilePath        string `json:"-"`
	FileName        string `json:"file_name"`
	SizeBytes       int64  `json:"size_bytes"`
}

type RestorePackageRequest struct {
	UploadID        string `json:"upload_id"`
	UploadedFileRef string `json:"uploaded_file_ref"`
	PackagePath     string `json:"package_path"`
}

func (r RestorePackageRequest) UploadReference() string {
	if r.UploadedFileRef != "" {
		return r.UploadedFileRef
	}
	if r.UploadID != "" {
		return r.UploadID
	}
	return r.PackagePath
}

type ChecksumFile struct {
	Path      string `json:"path"`
	SHA256    string `json:"sha256"`
	SizeBytes int64  `json:"size_bytes"`
}

type BackupChecksums struct {
	Files []ChecksumFile `json:"files"`
}

type BackupPackageValidationStatus string
type BackupValidationCheckStatus string

const (
	BackupPackageValidationStatusValid   BackupPackageValidationStatus = "valid"
	BackupPackageValidationStatusInvalid BackupPackageValidationStatus = "invalid"

	BackupValidationCheckPassed BackupValidationCheckStatus = "passed"
	BackupValidationCheckFailed BackupValidationCheckStatus = "failed"
)

type BackupValidationCheck struct {
	Name    string                      `json:"name"`
	Status  BackupValidationCheckStatus `json:"status"`
	Message string                      `json:"message,omitempty"`
}

type BackupPackageValidationReport struct {
	Valid             bool                          `json:"valid"`
	FormatVersion     string                        `json:"format_version"`
	BackupID          string                        `json:"backup_id"`
	Errors            []string                      `json:"errors"`
	Warnings          []string                      `json:"warnings"`
	ValidatedAtMillis int64                         `json:"validated_at"`
	Status            BackupPackageValidationStatus `json:"status"`
	Checks            []BackupValidationCheck       `json:"checks"`
	Manifest          *BackupManifest               `json:"manifest,omitempty"`
	FailureReason     string                        `json:"failure_reason"`
}

type RestorePrecheckReport = BackupPackageValidationReport

type RestoreImpactSummary struct {
	BackupID           string   `json:"backup_id"`
	TargetControlPlane string   `json:"target_control_plane"`
	WillRestore        []string `json:"will_restore"`
	WillOverwrite      []string `json:"will_overwrite"`
	Warnings           []string `json:"warnings"`
}

type BackupOverviewResponse struct {
	Overview BackupOverview `json:"overview"`
}

type BackupPolicyResponse struct {
	Policy BackupPolicy `json:"policy"`
}

type BackupJobResponse struct {
	Job BackupJob `json:"job"`
}

type BackupJobListResponse struct {
	Jobs BackupJobList `json:"jobs"`
}

type BackupPackageValidationResponse struct {
	Report BackupPackageValidationReport `json:"report"`
}

type RestoreImpactSummaryResponse struct {
	Impact RestoreImpactSummary `json:"impact"`
}

type RestoreJobResponse struct {
	Job RestoreJob `json:"job"`
}

type RestoreJobListResponse struct {
	Jobs RestoreJobList `json:"jobs"`
}

type RestoreUploadResponse struct {
	Upload RestoreUpload `json:"upload"`
}

func defaultBackupPolicy(nowMillis int64) BackupPolicy {
	return BackupPolicy{
		ID:                   DefaultBackupPolicyID,
		Enabled:              false,
		ScheduleType:         "daily",
		ScheduleTime:         "02:00",
		ScheduleWeekday:      1,
		RetentionCount:       7,
		RetentionDays:        30,
		BackupDir:            defaultBackupDir,
		CapacityWarningBytes: defaultBackupCapacityWarningBytes,
		CreatedAtMillis:      nowMillis,
		UpdatedAtMillis:      nowMillis,
	}
}

func jsonDecodeError(field string, id string, err error) error {
	return fmt.Errorf("decode backup %s for %s: %w", field, id, err)
}
