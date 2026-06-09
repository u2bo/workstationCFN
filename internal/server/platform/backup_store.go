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
