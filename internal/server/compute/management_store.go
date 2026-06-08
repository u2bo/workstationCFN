package compute

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
)

type ReplaceComputePoolNodesRequest struct {
	PoolID    string
	NodeIDs   []string
	CreatedAt int64
}

type StartQueuedComputeTaskRunRequest struct {
	TaskID             string
	RunID              string
	ReservationID      string
	NodeID             string
	CPUMilli           int64
	MemoryBytes        int64
	GPUCount           int64
	NPUCount           int64
	Attempt            int64
	RunnerType         string
	ScheduleResultJSON string
	StartedAt          int64
}

type SaveComputeQueueRequest struct {
	ID             string
	Name           string
	Description    string
	Status         string
	Priority       int64
	MaxActiveTasks int64
	ComputePoolID  string
	IsDefault      bool
	NowMillis      int64
}

type SaveComputePoolRequest struct {
	ID                   string
	Name                 string
	Description          string
	PoolType             string
	Status               string
	MaxActiveTasks       *int64
	LabelsJSON           string
	Schedulable          bool
	MaintenanceEnabled   bool
	MaintenanceStartsAt  string
	MaintenanceEndsAt    string
	AllowedTaskTypesJSON string
	DefaultQueueID       string
	AdmissionRulesJSON   string
	ResourceMappingJSON  string
	CreatedBy            string
	NowMillis            int64
}

type SaveComputeTaskRequest struct {
	ID                  string
	Name                string
	TemplateID          string
	TaskType            string
	NodeID              string
	Status              string
	Priority            int64
	Image               string
	CommandJSON         string
	EnvJSON             string
	ParametersJSON      string
	ResourceRequestJSON string
	ScheduleResultJSON  string
	RunnerType          string
	ExternalJobID       string
	ProgressPercent     int64
	CurrentStep         string
	ErrorCode           string
	ErrorMessage        string
	CreatedBy           string
	CreatedAt           int64
	QueuedAt            int64
	PoolID              string
	SchedulingMode      string
	QueueID             string
}

type UpdateComputeTaskStateRequest struct {
	TaskID             string
	Status             string
	ProgressPercent    int64
	CurrentStep        string
	ScheduleResultJSON string
	ExternalJobID      string
	ErrorCode          string
	ErrorMessage       string
	UpdatedAt          int64
	ScheduledAt        *int64
	StartedAt          *int64
	FinishedAt         *int64
}

type CompleteComputeTaskRunRequest struct {
	RunID         string
	Status        string
	ExternalJobID string
	FinishedAt    *int64
	ResultJSON    string
	ErrorCode     string
	ErrorMessage  string
}

type InsertComputeTaskEventRequest struct {
	ID          string
	TaskID      string
	RunID       string
	Severity    string
	Reason      string
	Message     string
	PayloadJSON string
	CreatedAt   int64
}

type InsertComputeTaskLogRequest struct {
	ID        string
	TaskID    string
	RunID     string
	Source    string
	Message   string
	CreatedAt int64
}

type SaveComputeQuotaPolicyRequest struct {
	ID             string
	Name           string
	Description    string
	SubjectType    string
	SubjectID      string
	ScopeType      string
	QueueID        string
	PoolID         string
	MaxActiveTasks *int64
	MaxQueuedTasks *int64
	MaxGPUCount    *int64
	MaxNPUCount    *int64
	MaxCPUMilli    *int64
	MaxMemoryBytes *int64
	Status         string
	CreatedBy      string
	NowMillis      int64
}

func CreateComputeQuotaPolicy(ctx context.Context, sqlDB *sql.DB, req SaveComputeQuotaPolicyRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
INSERT INTO compute_quota_policies (
  id, name, description, subject_type, subject_id, scope_type, queue_id, pool_id,
  max_active_tasks, max_queued_tasks, max_gpu_count, max_npu_count, max_cpu_milli, max_memory_bytes,
  status, created_by, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.ID,
		req.Name,
		req.Description,
		req.SubjectType,
		req.SubjectID,
		req.ScopeType,
		sqlNullableString(req.QueueID),
		sqlNullableString(req.PoolID),
		sqlNullableIntPtr(req.MaxActiveTasks),
		sqlNullableIntPtr(req.MaxQueuedTasks),
		sqlNullableIntPtr(req.MaxGPUCount),
		sqlNullableIntPtr(req.MaxNPUCount),
		sqlNullableIntPtr(req.MaxCPUMilli),
		sqlNullableIntPtr(req.MaxMemoryBytes),
		req.Status,
		sqlNullableString(req.CreatedBy),
		req.NowMillis,
		req.NowMillis,
	)
	return err
}

func UpdateComputeQuotaPolicy(ctx context.Context, sqlDB *sql.DB, req SaveComputeQuotaPolicyRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
UPDATE compute_quota_policies
SET name = ?,
    description = ?,
    subject_type = ?,
    subject_id = ?,
    scope_type = ?,
    queue_id = ?,
    pool_id = ?,
    max_active_tasks = ?,
    max_queued_tasks = ?,
    max_gpu_count = ?,
    max_npu_count = ?,
    max_cpu_milli = ?,
    max_memory_bytes = ?,
    status = ?,
    updated_at = ?
WHERE id = ? AND deleted_at IS NULL`,
		req.Name,
		req.Description,
		req.SubjectType,
		req.SubjectID,
		req.ScopeType,
		sqlNullableString(req.QueueID),
		sqlNullableString(req.PoolID),
		sqlNullableIntPtr(req.MaxActiveTasks),
		sqlNullableIntPtr(req.MaxQueuedTasks),
		sqlNullableIntPtr(req.MaxGPUCount),
		sqlNullableIntPtr(req.MaxNPUCount),
		sqlNullableIntPtr(req.MaxCPUMilli),
		sqlNullableIntPtr(req.MaxMemoryBytes),
		req.Status,
		req.NowMillis,
		req.ID,
	)
	return err
}

func SoftDeleteComputeQuotaPolicy(ctx context.Context, sqlDB *sql.DB, quotaID string, deletedAt int64) error {
	_, err := sqlDB.ExecContext(ctx, `
UPDATE compute_quota_policies
SET deleted_at = ?, updated_at = ?
WHERE id = ? AND deleted_at IS NULL`,
		sqlNullableInt(deletedAt, true),
		deletedAt,
		quotaID,
	)
	return err
}

func CreateComputeTask(ctx context.Context, sqlDB *sql.DB, req SaveComputeTaskRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
INSERT INTO compute_tasks (
  id, name, template_id, task_type, node_id, status, priority, image,
  command_json, env_json, parameters_json, resource_request_json, schedule_result_json,
  runner_type, external_job_id, progress_percent, current_step, error_code, error_message,
  created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
  pool_id, scheduling_mode, queue_id
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, NULL, NULL, ?, ?, ?)`,
		req.ID,
		req.Name,
		req.TemplateID,
		req.TaskType,
		sqlNullableString(req.NodeID),
		req.Status,
		req.Priority,
		req.Image,
		nonEmptyJSONArray(req.CommandJSON),
		nonEmptyJSON(req.EnvJSON),
		nonEmptyJSON(req.ParametersJSON),
		nonEmptyJSON(req.ResourceRequestJSON),
		nonEmptyJSON(req.ScheduleResultJSON),
		req.RunnerType,
		sqlNullableString(req.ExternalJobID),
		req.ProgressPercent,
		sqlNullableString(req.CurrentStep),
		sqlNullableString(req.ErrorCode),
		sqlNullableString(req.ErrorMessage),
		sqlNullableString(req.CreatedBy),
		req.CreatedAt,
		req.CreatedAt,
		sqlNullableInt(req.QueuedAt, req.QueuedAt > 0),
		sqlNullableString(req.PoolID),
		req.SchedulingMode,
		sqlNullableString(req.QueueID),
	)
	return err
}

func SoftDeleteComputeTask(ctx context.Context, sqlDB *sql.DB, taskID string, deletedAt int64) error {
	_, err := sqlDB.ExecContext(ctx, `
UPDATE compute_tasks
SET deleted_at = ?, updated_at = ?
WHERE id = ? AND deleted_at IS NULL`,
		sqlNullableInt(deletedAt, true),
		deletedAt,
		taskID,
	)
	return err
}

func UpdateComputeTaskPriority(ctx context.Context, sqlDB *sql.DB, taskID string, priority, updatedAt int64) error {
	_, err := sqlDB.ExecContext(ctx, `
UPDATE compute_tasks
SET priority = ?, updated_at = ?
WHERE id = ? AND deleted_at IS NULL AND status = 'queued'`,
		priority,
		updatedAt,
		taskID,
	)
	return err
}

func UpdateComputeTaskState(ctx context.Context, sqlDB *sql.DB, req UpdateComputeTaskStateRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
UPDATE compute_tasks
SET status = ?,
    progress_percent = ?,
    current_step = ?,
    schedule_result_json = ?,
    external_job_id = ?,
    error_code = ?,
    error_message = ?,
    updated_at = ?,
    scheduled_at = ?,
    started_at = ?,
    finished_at = ?
WHERE id = ?`,
		req.Status,
		req.ProgressPercent,
		sqlNullableString(req.CurrentStep),
		nonEmptyJSON(req.ScheduleResultJSON),
		sqlNullableString(req.ExternalJobID),
		sqlNullableString(req.ErrorCode),
		sqlNullableString(req.ErrorMessage),
		req.UpdatedAt,
		sqlNullableIntPtr(req.ScheduledAt),
		sqlNullableIntPtr(req.StartedAt),
		sqlNullableIntPtr(req.FinishedAt),
		req.TaskID,
	)
	return err
}

func CompleteComputeTaskRun(ctx context.Context, sqlDB *sql.DB, req CompleteComputeTaskRunRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
UPDATE compute_task_runs
SET status = ?, external_job_id = ?, finished_at = ?, result_json = ?, error_code = ?, error_message = ?
WHERE id = ?`,
		req.Status,
		sqlNullableString(req.ExternalJobID),
		sqlNullableIntPtr(req.FinishedAt),
		nonEmptyJSON(req.ResultJSON),
		sqlNullableString(req.ErrorCode),
		sqlNullableString(req.ErrorMessage),
		req.RunID,
	)
	return err
}

func ReleaseTerminalComputeTaskReservations(ctx context.Context, sqlDB *sql.DB, releasedAt int64) error {
	_, err := sqlDB.ExecContext(ctx, `
UPDATE compute_task_reservations
SET status = 'released',
    reason = 'terminal task',
    released_at = ?,
    updated_at = ?
WHERE status = 'active'
  AND task_id IN (
    SELECT id FROM compute_tasks
    WHERE status IN ('succeeded', 'failed', 'canceled') OR deleted_at IS NOT NULL
  )`,
		sqlNullableInt(releasedAt, true),
		releasedAt,
	)
	return err
}

func ReleaseComputeTaskReservationsForTask(ctx context.Context, sqlDB *sql.DB, taskID, reason string, releasedAt int64) error {
	_, err := sqlDB.ExecContext(ctx, `
UPDATE compute_task_reservations
SET status = 'released',
    reason = ?,
    released_at = ?,
    updated_at = ?
WHERE task_id = ? AND status = 'active'`,
		sqlNullableString(reason),
		sqlNullableInt(releasedAt, true),
		releasedAt,
		taskID,
	)
	return err
}

func ReleaseOrphanComputeTaskReservations(ctx context.Context, sqlDB *sql.DB, releasedAt, reservedBefore int64) error {
	_, err := sqlDB.ExecContext(ctx, `
UPDATE compute_task_reservations
SET status = 'released',
    reason = 'ORPHAN_RESERVATION_RELEASED',
    released_at = ?,
    updated_at = ?
WHERE status = 'active'
  AND reserved_at <= ?
  AND (
    task_id NOT IN (SELECT id FROM compute_tasks WHERE deleted_at IS NULL)
    OR task_id IN (
      SELECT id FROM compute_tasks
      WHERE deleted_at IS NOT NULL
         OR status NOT IN ('scheduling', 'pulling', 'running')
    )
  )`,
		sqlNullableInt(releasedAt, true),
		releasedAt,
		reservedBefore,
	)
	return err
}

func UpdateComputeTaskParametersForRetry(ctx context.Context, sqlDB *sql.DB, taskID, parametersJSON string, updatedAt int64) error {
	_, err := sqlDB.ExecContext(ctx, `
UPDATE compute_tasks
SET status = 'queued',
    parameters_json = ?,
    progress_percent = 0,
    current_step = 'queued for retry',
    error_code = NULL,
    error_message = NULL,
    updated_at = ?,
    queued_at = ?,
    scheduled_at = NULL,
    started_at = NULL,
    finished_at = NULL
WHERE id = ? AND deleted_at IS NULL`,
		nonEmptyJSON(parametersJSON),
		updatedAt,
		sqlNullableInt(updatedAt, true),
		taskID,
	)
	return err
}

func InsertComputeTaskEvent(ctx context.Context, sqlDB *sql.DB, req InsertComputeTaskEventRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
INSERT INTO compute_task_events (id, task_id, run_id, severity, reason, message, payload_json, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		req.ID,
		req.TaskID,
		sqlNullableString(req.RunID),
		req.Severity,
		req.Reason,
		req.Message,
		nonEmptyJSON(req.PayloadJSON),
		req.CreatedAt,
	)
	return err
}

func InsertComputeTaskLog(ctx context.Context, sqlDB *sql.DB, req InsertComputeTaskLogRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
INSERT INTO compute_task_logs (id, task_id, run_id, source, message, created_at)
VALUES (?, ?, ?, ?, ?, ?)`,
		req.ID,
		req.TaskID,
		sqlNullableString(req.RunID),
		req.Source,
		req.Message,
		req.CreatedAt,
	)
	return err
}

func CreateComputePool(ctx context.Context, sqlDB *sql.DB, req SaveComputePoolRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
INSERT INTO compute_pools (
  id, name, description, pool_type, status, max_active_tasks, labels_json,
  schedulable, maintenance_enabled, maintenance_starts_at, maintenance_ends_at,
  allowed_task_types_json, default_queue_id, admission_rules_json, resource_mapping_json,
  created_by, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.ID,
		req.Name,
		req.Description,
		req.PoolType,
		req.Status,
		sqlNullableIntPtr(req.MaxActiveTasks),
		nonEmptyJSON(req.LabelsJSON),
		boolInt(req.Schedulable),
		boolInt(req.MaintenanceEnabled),
		sqlNullableString(req.MaintenanceStartsAt),
		sqlNullableString(req.MaintenanceEndsAt),
		nonEmptyJSONArray(req.AllowedTaskTypesJSON),
		sqlNullableString(req.DefaultQueueID),
		nonEmptyJSON(req.AdmissionRulesJSON),
		nonEmptyJSON(req.ResourceMappingJSON),
		sqlNullableString(req.CreatedBy),
		req.NowMillis,
		req.NowMillis,
	)
	return err
}

func UpdateComputePool(ctx context.Context, sqlDB *sql.DB, req SaveComputePoolRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
UPDATE compute_pools
SET name = ?,
    description = ?,
    pool_type = ?,
    status = ?,
    max_active_tasks = ?,
    labels_json = ?,
    schedulable = ?,
    maintenance_enabled = ?,
    maintenance_starts_at = ?,
    maintenance_ends_at = ?,
    allowed_task_types_json = ?,
    default_queue_id = ?,
    admission_rules_json = ?,
    resource_mapping_json = ?,
    updated_at = ?
WHERE id = ?`,
		req.Name,
		req.Description,
		req.PoolType,
		req.Status,
		sqlNullableIntPtr(req.MaxActiveTasks),
		nonEmptyJSON(req.LabelsJSON),
		boolInt(req.Schedulable),
		boolInt(req.MaintenanceEnabled),
		sqlNullableString(req.MaintenanceStartsAt),
		sqlNullableString(req.MaintenanceEndsAt),
		nonEmptyJSONArray(req.AllowedTaskTypesJSON),
		sqlNullableString(req.DefaultQueueID),
		nonEmptyJSON(req.AdmissionRulesJSON),
		nonEmptyJSON(req.ResourceMappingJSON),
		req.NowMillis,
		req.ID,
	)
	return err
}

func DeleteComputePool(ctx context.Context, sqlDB *sql.DB, poolID string) error {
	_, err := sqlDB.ExecContext(ctx, `DELETE FROM compute_pools WHERE id = ?`, poolID)
	return err
}

func UpsertComputePoolNode(ctx context.Context, sqlDB *sql.DB, poolID, nodeID string, createdAt int64) error {
	_, err := sqlDB.ExecContext(ctx, `
INSERT INTO compute_pool_nodes (pool_id, node_id, created_at)
VALUES (?, ?, ?)
ON CONFLICT(node_id) DO UPDATE SET pool_id = excluded.pool_id, created_at = excluded.created_at`,
		poolID,
		nodeID,
		createdAt,
	)
	return err
}

func RemoveComputePoolNode(ctx context.Context, sqlDB *sql.DB, poolID, nodeID string) error {
	_, err := sqlDB.ExecContext(ctx, `DELETE FROM compute_pool_nodes WHERE pool_id = ? AND node_id = ?`, poolID, nodeID)
	return err
}

func CreateComputeQueue(ctx context.Context, sqlDB *sql.DB, req SaveComputeQueueRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
INSERT INTO compute_queues (
  id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.ID,
		req.Name,
		req.Description,
		req.Status,
		req.Priority,
		req.MaxActiveTasks,
		sqlNullableString(req.ComputePoolID),
		boolInt(req.IsDefault),
		req.NowMillis,
		req.NowMillis,
	)
	return err
}

func UpdateComputeQueue(ctx context.Context, sqlDB *sql.DB, req SaveComputeQueueRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
UPDATE compute_queues
SET name = ?,
    description = ?,
    status = ?,
    priority = ?,
    max_active_tasks = ?,
    compute_pool_id = ?,
    updated_at = ?
WHERE id = ?`,
		req.Name,
		req.Description,
		req.Status,
		req.Priority,
		req.MaxActiveTasks,
		sqlNullableString(req.ComputePoolID),
		req.NowMillis,
		req.ID,
	)
	return err
}

func DeleteComputeQueue(ctx context.Context, sqlDB *sql.DB, queueID string) error {
	_, err := sqlDB.ExecContext(ctx, `DELETE FROM compute_queues WHERE id = ? AND is_default = 0`, queueID)
	return err
}

func LoadSchedulerPolicy(ctx context.Context, sqlDB *sql.DB, key string, fallback SchedulerPolicy) (SchedulerPolicy, error) {
	var raw string
	if err := sqlDB.QueryRowContext(ctx, `SELECT value_json FROM platform_settings WHERE key = ?`, key).Scan(&raw); err != nil {
		if err == sql.ErrNoRows {
			return fallback, nil
		}
		return SchedulerPolicy{}, err
	}
	policy := fallback
	if err := json.Unmarshal([]byte(raw), &policy); err != nil {
		return SchedulerPolicy{}, err
	}
	if err := ValidateSchedulerPolicy(policy); err != nil {
		return SchedulerPolicy{}, err
	}
	return policy, nil
}

func SaveSchedulerPolicy(ctx context.Context, sqlDB *sql.DB, key string, policy SchedulerPolicy, updatedBy string, nowMillis int64) error {
	if err := ValidateSchedulerPolicy(policy); err != nil {
		return err
	}
	raw, err := json.Marshal(policy)
	if err != nil {
		return err
	}
	_, err = sqlDB.ExecContext(ctx, `
INSERT INTO platform_settings (key, value_json, updated_by, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(key) DO UPDATE SET
  value_json = excluded.value_json,
  updated_by = excluded.updated_by,
  updated_at = excluded.updated_at`,
		key,
		string(raw),
		sqlNullableString(updatedBy),
		nowMillis,
		nowMillis,
	)
	return err
}

func ReplaceComputePoolNodes(ctx context.Context, sqlDB *sql.DB, req ReplaceComputePoolNodesRequest) (err error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.ExecContext(ctx, `DELETE FROM compute_pool_nodes WHERE pool_id = ?`, req.PoolID); err != nil {
		return err
	}
	seen := map[string]struct{}{}
	for _, nodeID := range req.NodeIDs {
		nodeID = strings.TrimSpace(nodeID)
		if nodeID == "" {
			continue
		}
		if _, ok := seen[nodeID]; ok {
			continue
		}
		seen[nodeID] = struct{}{}
		if _, err = tx.ExecContext(ctx, `
INSERT INTO compute_pool_nodes (pool_id, node_id, created_at)
VALUES (?, ?, ?)
ON CONFLICT(node_id) DO UPDATE SET pool_id = excluded.pool_id, created_at = excluded.created_at`,
			req.PoolID, nodeID, req.CreatedAt,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func StartQueuedComputeTaskRun(ctx context.Context, sqlDB *sql.DB, req StartQueuedComputeTaskRunRequest) (started bool, err error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var status string
	if err = tx.QueryRowContext(ctx, `SELECT status FROM compute_tasks WHERE id = ?`, req.TaskID).Scan(&status); err != nil {
		return false, err
	}
	if status != "queued" {
		_ = tx.Rollback()
		return false, nil
	}

	if _, err = tx.ExecContext(ctx, `
INSERT INTO compute_task_reservations (
  id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count,
  reason, reserved_at, released_at, created_at, updated_at
) VALUES (?, ?, ?, ?, 'active', ?, ?, ?, ?, ?, ?, NULL, ?, ?)`,
		req.ReservationID,
		req.TaskID,
		sqlNullableString(req.RunID),
		req.NodeID,
		req.CPUMilli,
		req.MemoryBytes,
		req.GPUCount,
		req.NPUCount,
		sqlNullableString("scheduled"),
		req.StartedAt,
		req.StartedAt,
		req.StartedAt,
	); err != nil {
		return false, err
	}
	if _, err = tx.ExecContext(ctx, `
INSERT INTO compute_task_runs (
  id, task_id, attempt, status, runner_type, external_job_id, node_id,
  started_at, finished_at, result_json, error_code, error_message, created_at
) VALUES (?, ?, ?, 'scheduling', ?, NULL, ?, ?, NULL, '{}', NULL, NULL, ?)`,
		req.RunID,
		req.TaskID,
		req.Attempt,
		req.RunnerType,
		sqlNullableString(req.NodeID),
		sqlNullableInt(req.StartedAt, true),
		req.StartedAt,
	); err != nil {
		return false, err
	}
	if _, err = tx.ExecContext(ctx, `
UPDATE compute_tasks
SET node_id = ?,
    status = 'scheduling',
    progress_percent = 20,
    current_step = ?,
    schedule_result_json = ?,
    external_job_id = NULL,
    error_code = NULL,
    error_message = NULL,
    updated_at = ?,
    scheduled_at = ?,
    started_at = ?,
    finished_at = NULL
WHERE id = ?`,
		sqlNullableString(req.NodeID),
		sqlNullableString("reserved resources; submitting to runner"),
		nonEmptyJSON(req.ScheduleResultJSON),
		req.StartedAt,
		sqlNullableInt(req.StartedAt, true),
		sqlNullableInt(req.StartedAt, true),
		req.TaskID,
	); err != nil {
		return false, err
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func sqlNullableString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: strings.TrimSpace(value) != ""}
}

func sqlNullableInt(value int64, valid bool) sql.NullInt64 {
	return sql.NullInt64{Int64: value, Valid: valid}
}

func sqlNullableIntPtr(value *int64) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *value, Valid: true}
}

func nonEmptyJSON(value string) string {
	if strings.TrimSpace(value) == "" {
		return "{}"
	}
	return value
}

func nonEmptyJSONArray(value string) string {
	if strings.TrimSpace(value) == "" {
		return "[]"
	}
	return value
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}
