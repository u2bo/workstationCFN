-- name: CreateBackupJob :exec
INSERT INTO backup_jobs (
  id, job_type, status, backup_file_name, backup_file_path, backup_size_bytes,
  backup_scope_json, manifest_json, checksum_json, failure_reason,
  started_at, finished_at, created_by, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateBackupJobStatus :execrows
UPDATE backup_jobs
SET status = ?, backup_file_name = ?, backup_file_path = ?, backup_size_bytes = ?,
    manifest_json = ?, checksum_json = ?, failure_reason = ?, started_at = ?,
    finished_at = ?, updated_at = ?
WHERE id = ?;

-- name: GetBackupJob :one
SELECT * FROM backup_jobs WHERE id = ?;

-- name: ListBackupJobs :many
SELECT * FROM backup_jobs ORDER BY created_at DESC LIMIT ? OFFSET ?;

-- name: CountBackupJobs :one
SELECT COUNT(*) FROM backup_jobs;

-- name: DeleteBackupJob :execrows
DELETE FROM backup_jobs WHERE id = ?;

-- name: CreateRestoreJob :exec
INSERT INTO restore_jobs (
  id, job_type, status, backup_job_id, uploaded_file_path, manifest_json,
  precheck_report_json, impact_summary_json, failure_reason,
  started_at, finished_at, created_by, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateRestoreJobStatus :execrows
UPDATE restore_jobs
SET status = ?, manifest_json = ?, precheck_report_json = ?, impact_summary_json = ?,
    failure_reason = ?, started_at = ?, finished_at = ?, updated_at = ?
WHERE id = ?;

-- name: GetRestoreJob :one
SELECT * FROM restore_jobs WHERE id = ?;

-- name: ListRestoreJobs :many
SELECT * FROM restore_jobs ORDER BY created_at DESC LIMIT ? OFFSET ?;

-- name: CountRestoreJobs :one
SELECT COUNT(*) FROM restore_jobs;

-- name: UpsertBackupPolicy :exec
INSERT INTO backup_policies (
  id, enabled, schedule_type, schedule_time, schedule_weekday, retention_count,
  retention_days, backup_dir, capacity_warning_bytes, last_run_at, last_status,
  created_at, updated_at, updated_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  enabled = excluded.enabled,
  schedule_type = excluded.schedule_type,
  schedule_time = excluded.schedule_time,
  schedule_weekday = excluded.schedule_weekday,
  retention_count = excluded.retention_count,
  retention_days = excluded.retention_days,
  backup_dir = excluded.backup_dir,
  capacity_warning_bytes = excluded.capacity_warning_bytes,
  last_run_at = excluded.last_run_at,
  last_status = excluded.last_status,
  updated_at = excluded.updated_at,
  updated_by = excluded.updated_by;

-- name: UpdateBackupPolicyRunStatus :execrows
UPDATE backup_policies
SET last_run_at = ?, last_status = ?, updated_at = ?, updated_by = ?
WHERE id = ?;

-- name: GetBackupPolicy :one
SELECT * FROM backup_policies WHERE id = ?;
