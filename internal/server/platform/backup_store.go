package platform

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	db "workstation-cfn/internal/db"
)

const (
	defaultBackupPage     = 1
	defaultBackupPageSize = 20
	maxBackupPageSize     = 100
)

type BackupStore struct {
	q *db.Queries
}

func NewBackupStore(sqlDB *sql.DB) BackupStore {
	return BackupStore{q: db.New(sqlDB)}
}

func (s BackupStore) CreateBackupJob(ctx context.Context, job BackupJob) error {
	scopeJSON, err := marshalBackupScope(job.BackupScope)
	if err != nil {
		return err
	}
	manifestJSON, err := marshalBackupManifest(job.Manifest)
	if err != nil {
		return err
	}
	checksumJSON, err := marshalBackupChecksums(job.Checksums)
	if err != nil {
		return err
	}
	return s.q.CreateBackupJob(ctx, db.CreateBackupJobParams{
		ID:              job.ID,
		JobType:         string(job.JobType),
		Status:          string(job.Status),
		BackupFileName:  job.BackupFileName,
		BackupFilePath:  job.BackupFilePath,
		BackupSizeBytes: job.BackupSizeBytes,
		BackupScopeJson: scopeJSON,
		ManifestJson:    manifestJSON,
		ChecksumJson:    checksumJSON,
		FailureReason:   job.FailureReason,
		StartedAt:       sqlNullInt64Ptr(job.StartedAtMillis),
		FinishedAt:      sqlNullInt64Ptr(job.FinishedAtMillis),
		CreatedBy:       job.CreatedBy,
		CreatedAt:       job.CreatedAtMillis,
		UpdatedAt:       job.UpdatedAtMillis,
	})
}

func (s BackupStore) MarkBackupJob(ctx context.Context, job BackupJob) error {
	manifestJSON, err := marshalBackupManifest(job.Manifest)
	if err != nil {
		return err
	}
	checksumJSON, err := marshalBackupChecksums(job.Checksums)
	if err != nil {
		return err
	}
	rows, err := s.q.UpdateBackupJobStatus(ctx, db.UpdateBackupJobStatusParams{
		Status:          string(job.Status),
		BackupFileName:  job.BackupFileName,
		BackupFilePath:  job.BackupFilePath,
		BackupSizeBytes: job.BackupSizeBytes,
		ManifestJson:    manifestJSON,
		ChecksumJson:    checksumJSON,
		FailureReason:   job.FailureReason,
		StartedAt:       sqlNullInt64Ptr(job.StartedAtMillis),
		FinishedAt:      sqlNullInt64Ptr(job.FinishedAtMillis),
		UpdatedAt:       job.UpdatedAtMillis,
		ID:              job.ID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s BackupStore) ListBackupJobs(ctx context.Context, page, pageSize int) (BackupJobList, error) {
	page, pageSize = normalizeBackupPage(page, pageSize)
	total, err := s.q.CountBackupJobs(ctx)
	if err != nil {
		return BackupJobList{}, err
	}
	rows, err := s.q.ListBackupJobs(ctx, db.ListBackupJobsParams{
		Limit:  int64(pageSize),
		Offset: int64((page - 1) * pageSize),
	})
	if err != nil {
		return BackupJobList{}, err
	}
	items := make([]BackupJob, 0, len(rows))
	for _, row := range rows {
		item, err := backupJobFromDB(row)
		if err != nil {
			return BackupJobList{}, err
		}
		items = append(items, item)
	}
	return BackupJobList{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s BackupStore) GetBackupJob(ctx context.Context, id string) (BackupJob, error) {
	row, err := s.q.GetBackupJob(ctx, id)
	if err != nil {
		return BackupJob{}, err
	}
	return backupJobFromDB(row)
}

func (s BackupStore) DeleteBackupJob(ctx context.Context, id string) error {
	rows, err := s.q.DeleteBackupJob(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s BackupStore) CreateRestoreJob(ctx context.Context, job RestoreJob) error {
	manifestJSON, err := marshalBackupManifest(job.Manifest)
	if err != nil {
		return err
	}
	precheckJSON, err := marshalRestorePrecheckReport(job.PrecheckReport)
	if err != nil {
		return err
	}
	impactJSON, err := marshalRestoreImpactSummary(job.ImpactSummary)
	if err != nil {
		return err
	}
	return s.q.CreateRestoreJob(ctx, db.CreateRestoreJobParams{
		ID:                 job.ID,
		JobType:            string(job.JobType),
		Status:             string(job.Status),
		BackupJobID:        job.BackupJobID,
		UploadedFilePath:   job.UploadedFilePath,
		ManifestJson:       manifestJSON,
		PrecheckReportJson: precheckJSON,
		ImpactSummaryJson:  impactJSON,
		FailureReason:      job.FailureReason,
		StartedAt:          sqlNullInt64Ptr(job.StartedAtMillis),
		FinishedAt:         sqlNullInt64Ptr(job.FinishedAtMillis),
		CreatedBy:          job.CreatedBy,
		CreatedAt:          job.CreatedAtMillis,
		UpdatedAt:          job.UpdatedAtMillis,
	})
}

func (s BackupStore) MarkRestoreJob(ctx context.Context, job RestoreJob) error {
	manifestJSON, err := marshalBackupManifest(job.Manifest)
	if err != nil {
		return err
	}
	precheckJSON, err := marshalRestorePrecheckReport(job.PrecheckReport)
	if err != nil {
		return err
	}
	impactJSON, err := marshalRestoreImpactSummary(job.ImpactSummary)
	if err != nil {
		return err
	}
	rows, err := s.q.UpdateRestoreJobStatus(ctx, db.UpdateRestoreJobStatusParams{
		Status:             string(job.Status),
		ManifestJson:       manifestJSON,
		PrecheckReportJson: precheckJSON,
		ImpactSummaryJson:  impactJSON,
		FailureReason:      job.FailureReason,
		StartedAt:          sqlNullInt64Ptr(job.StartedAtMillis),
		FinishedAt:         sqlNullInt64Ptr(job.FinishedAtMillis),
		UpdatedAt:          job.UpdatedAtMillis,
		ID:                 job.ID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s BackupStore) ListRestoreJobs(ctx context.Context, page, pageSize int) (RestoreJobList, error) {
	page, pageSize = normalizeBackupPage(page, pageSize)
	total, err := s.q.CountRestoreJobs(ctx)
	if err != nil {
		return RestoreJobList{}, err
	}
	rows, err := s.q.ListRestoreJobs(ctx, db.ListRestoreJobsParams{
		Limit:  int64(pageSize),
		Offset: int64((page - 1) * pageSize),
	})
	if err != nil {
		return RestoreJobList{}, err
	}
	items := make([]RestoreJob, 0, len(rows))
	for _, row := range rows {
		item, err := restoreJobFromDB(row)
		if err != nil {
			return RestoreJobList{}, err
		}
		items = append(items, item)
	}
	return RestoreJobList{
		Items:    items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s BackupStore) GetRestoreJob(ctx context.Context, id string) (RestoreJob, error) {
	row, err := s.q.GetRestoreJob(ctx, id)
	if err != nil {
		return RestoreJob{}, err
	}
	return restoreJobFromDB(row)
}

func (s BackupStore) GetOrDefaultPolicy(ctx context.Context, env RuntimeEnvironment, nowMillis int64) (BackupPolicy, error) {
	_ = env
	row, err := s.q.GetBackupPolicy(ctx, DefaultBackupPolicyID)
	if err == nil {
		return backupPolicyFromDB(row), nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return BackupPolicy{}, err
	}
	return defaultBackupPolicy(nowMillis), nil
}

func (s BackupStore) UpsertPolicy(ctx context.Context, policy BackupPolicy) error {
	policy.ID = backupPolicyID(policy.ID)
	if err := policy.Validate(); err != nil {
		return err
	}
	return s.q.UpsertBackupPolicy(ctx, db.UpsertBackupPolicyParams{
		ID:                   policy.ID,
		Enabled:              boolInt64(policy.Enabled),
		ScheduleType:         policy.ScheduleType,
		ScheduleTime:         policy.ScheduleTime,
		ScheduleWeekday:      policy.ScheduleWeekday,
		RetentionCount:       policy.RetentionCount,
		RetentionDays:        policy.RetentionDays,
		BackupDir:            policy.BackupDir,
		CapacityWarningBytes: policy.CapacityWarningBytes,
		LastRunAt:            sqlNullInt64Ptr(policy.LastRunAtMillis),
		LastStatus:           policy.LastStatus,
		CreatedAt:            policy.CreatedAtMillis,
		UpdatedAt:            policy.UpdatedAtMillis,
		UpdatedBy:            policy.UpdatedBy,
	})
}

func (s BackupStore) UpdatePolicyRunStatus(ctx context.Context, id string, lastRunAtMillis int64, lastStatus string, updatedAtMillis int64, updatedBy string) error {
	rows, err := s.q.UpdateBackupPolicyRunStatus(ctx, db.UpdateBackupPolicyRunStatusParams{
		LastRunAt:  sqlNullInt64Ptr(&lastRunAtMillis),
		LastStatus: lastStatus,
		UpdatedAt:  updatedAtMillis,
		UpdatedBy:  updatedBy,
		ID:         backupPolicyID(id),
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func backupPolicyFromDB(row db.BackupPolicy) BackupPolicy {
	return BackupPolicy{
		ID:                   row.ID,
		Enabled:              row.Enabled != 0,
		ScheduleType:         row.ScheduleType,
		ScheduleTime:         row.ScheduleTime,
		ScheduleWeekday:      row.ScheduleWeekday,
		RetentionCount:       row.RetentionCount,
		RetentionDays:        row.RetentionDays,
		BackupDir:            row.BackupDir,
		CapacityWarningBytes: row.CapacityWarningBytes,
		LastRunAtMillis:      int64PtrFromNull(row.LastRunAt),
		LastStatus:           row.LastStatus,
		CreatedAtMillis:      row.CreatedAt,
		UpdatedAtMillis:      row.UpdatedAt,
		UpdatedBy:            row.UpdatedBy,
	}
}

func backupJobFromDB(row db.BackupJob) (BackupJob, error) {
	scope, err := unmarshalBackupScope(row.ID, row.BackupScopeJson)
	if err != nil {
		return BackupJob{}, err
	}
	manifest, err := unmarshalBackupManifest(row.ID, row.ManifestJson)
	if err != nil {
		return BackupJob{}, err
	}
	checksums, err := unmarshalBackupChecksums(row.ID, row.ChecksumJson)
	if err != nil {
		return BackupJob{}, err
	}
	return BackupJob{
		ID:               row.ID,
		JobType:          BackupJobType(row.JobType),
		Status:           BackupJobStatus(row.Status),
		BackupFileName:   row.BackupFileName,
		BackupFilePath:   row.BackupFilePath,
		BackupSizeBytes:  row.BackupSizeBytes,
		BackupScope:      scope,
		Manifest:         manifest,
		Checksums:        checksums,
		FailureReason:    row.FailureReason,
		StartedAtMillis:  int64PtrFromNull(row.StartedAt),
		FinishedAtMillis: int64PtrFromNull(row.FinishedAt),
		CreatedBy:        row.CreatedBy,
		CreatedAtMillis:  row.CreatedAt,
		UpdatedAtMillis:  row.UpdatedAt,
	}, nil
}

func restoreJobFromDB(row db.RestoreJob) (RestoreJob, error) {
	manifest, err := unmarshalBackupManifest(row.ID, row.ManifestJson)
	if err != nil {
		return RestoreJob{}, err
	}
	precheck, err := unmarshalRestorePrecheckReport(row.ID, row.PrecheckReportJson)
	if err != nil {
		return RestoreJob{}, err
	}
	impact, err := unmarshalRestoreImpactSummary(row.ID, row.ImpactSummaryJson)
	if err != nil {
		return RestoreJob{}, err
	}
	return RestoreJob{
		ID:               row.ID,
		JobType:          RestoreJobType(row.JobType),
		Status:           RestoreJobStatus(row.Status),
		BackupJobID:      row.BackupJobID,
		UploadedFilePath: row.UploadedFilePath,
		Manifest:         manifest,
		PrecheckReport:   precheck,
		ImpactSummary:    impact,
		FailureReason:    row.FailureReason,
		StartedAtMillis:  int64PtrFromNull(row.StartedAt),
		FinishedAtMillis: int64PtrFromNull(row.FinishedAt),
		CreatedBy:        row.CreatedBy,
		CreatedAtMillis:  row.CreatedAt,
		UpdatedAtMillis:  row.UpdatedAt,
	}, nil
}

func marshalBackupScope(scope []string) (string, error) {
	if scope == nil {
		scope = []string{}
	}
	raw, err := json.Marshal(scope)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func unmarshalBackupScope(id string, raw string) ([]string, error) {
	var scope []string
	if err := json.Unmarshal([]byte(raw), &scope); err != nil {
		return nil, jsonDecodeError("scope_json", id, err)
	}
	if scope == nil {
		scope = []string{}
	}
	return scope, nil
}

func marshalBackupManifest(manifest *BackupManifest) (string, error) {
	if manifest == nil {
		return "{}", nil
	}
	raw, err := json.Marshal(manifest)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func unmarshalBackupManifest(id string, raw string) (*BackupManifest, error) {
	if strings.TrimSpace(raw) == "{}" {
		return nil, nil
	}
	var manifest BackupManifest
	if err := json.Unmarshal([]byte(raw), &manifest); err != nil {
		return nil, jsonDecodeError("manifest_json", id, err)
	}
	return &manifest, nil
}

func marshalBackupChecksums(checksums BackupChecksums) (string, error) {
	if len(checksums.Files) == 0 {
		return "{}", nil
	}
	raw, err := json.Marshal(checksums)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func unmarshalBackupChecksums(id string, raw string) (BackupChecksums, error) {
	if strings.TrimSpace(raw) == "{}" {
		return BackupChecksums{Files: []ChecksumFile{}}, nil
	}
	var checksums BackupChecksums
	if err := json.Unmarshal([]byte(raw), &checksums); err != nil {
		return BackupChecksums{}, jsonDecodeError("checksum_json", id, err)
	}
	if checksums.Files == nil {
		checksums.Files = []ChecksumFile{}
	}
	return checksums, nil
}

func marshalRestorePrecheckReport(report RestorePrecheckReport) (string, error) {
	if report.Errors == nil && report.Warnings == nil && report.Checks == nil && report.Manifest == nil && report.Status == "" {
		return "{}", nil
	}
	raw, err := json.Marshal(report)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func unmarshalRestorePrecheckReport(id string, raw string) (RestorePrecheckReport, error) {
	if strings.TrimSpace(raw) == "{}" {
		return RestorePrecheckReport{Errors: []string{}, Warnings: []string{}, Checks: []BackupValidationCheck{}}, nil
	}
	var report RestorePrecheckReport
	if err := json.Unmarshal([]byte(raw), &report); err != nil {
		return RestorePrecheckReport{}, jsonDecodeError("precheck_report_json", id, err)
	}
	if report.Errors == nil {
		report.Errors = []string{}
	}
	if report.Warnings == nil {
		report.Warnings = []string{}
	}
	if report.Checks == nil {
		report.Checks = []BackupValidationCheck{}
	}
	return report, nil
}

func marshalRestoreImpactSummary(summary RestoreImpactSummary) (string, error) {
	if summary.BackupID == "" && summary.TargetControlPlane == "" && summary.WillRestore == nil && summary.WillOverwrite == nil && summary.Warnings == nil {
		return "{}", nil
	}
	if summary.WillRestore == nil {
		summary.WillRestore = []string{}
	}
	if summary.WillOverwrite == nil {
		summary.WillOverwrite = []string{}
	}
	if summary.Warnings == nil {
		summary.Warnings = []string{}
	}
	raw, err := json.Marshal(summary)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func unmarshalRestoreImpactSummary(id string, raw string) (RestoreImpactSummary, error) {
	if strings.TrimSpace(raw) == "{}" {
		return RestoreImpactSummary{WillRestore: []string{}, WillOverwrite: []string{}, Warnings: []string{}}, nil
	}
	var summary RestoreImpactSummary
	if err := json.Unmarshal([]byte(raw), &summary); err != nil {
		return RestoreImpactSummary{}, jsonDecodeError("impact_summary_json", id, err)
	}
	if summary.WillRestore == nil {
		summary.WillRestore = []string{}
	}
	if summary.WillOverwrite == nil {
		summary.WillOverwrite = []string{}
	}
	if summary.Warnings == nil {
		summary.Warnings = []string{}
	}
	return summary, nil
}

func normalizeBackupPage(page int, pageSize int) (int, int) {
	if page < 1 {
		page = defaultBackupPage
	}
	if pageSize < 1 {
		pageSize = defaultBackupPageSize
	}
	if pageSize > maxBackupPageSize {
		pageSize = maxBackupPageSize
	}
	return page, pageSize
}

func sqlNullInt64Ptr(value *int64) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *value, Valid: true}
}
