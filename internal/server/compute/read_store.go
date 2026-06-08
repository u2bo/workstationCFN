package compute

import (
	"database/sql"
	"strings"
)

type ReservationRecord struct {
	ID          string
	TaskID      string
	RunID       string
	NodeID      string
	Status      string
	CPUMilli    int64
	MemoryBytes int64
	GPUCount    int64
	NPUCount    int64
	Reason      string
	ReservedAt  int64
	ReleasedAt  *int64
	CreatedAt   int64
	UpdatedAt   int64
}

type ComputePoolDeleteReferencesRecord struct {
	QueueCount   int64
	ServiceCount int64
	TaskCount    int64
}

type ComputePoolRecord struct {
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
	CreatedAt            int64
	UpdatedAt            int64
}

type ComputePoolNodeRecord struct {
	ID              string
	Name            string
	Hostname        string
	IP              string
	OS              string
	OSVersion       string
	Arch            string
	NodeType        string
	NodeRole        string
	Status          string
	LabelsJSON      string
	K8sNodeName     string
	K8sReady        int64
	AgentVersion    string
	AgentOnline     int64
	AgentTokenHash  string
	LastHeartbeatAt *int64
	JoinedAt        *int64
	SchedulingState string
	IsolationReason string
	IsolatedAt      *int64
	IsolatedBy      string
	CreatedAt       int64
	UpdatedAt       int64
}

type ComputeTaskRecord struct {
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
	UpdatedAt           int64
	QueuedAt            *int64
	ScheduledAt         *int64
	StartedAt           *int64
	FinishedAt          *int64
	DeletedAt           *int64
	PoolID              string
	SchedulingMode      string
	QueueID             string
}

type ComputeTaskTemplateRecord struct {
	ID                       string
	Name                     string
	Type                     string
	Version                  string
	Description              string
	DefaultImage             string
	ParametersSchemaJSON     string
	DefaultValuesJSON        string
	ResourceRequirementsJSON string
	Enabled                  bool
	CreatedAt                int64
	UpdatedAt                int64
}

type ComputeTaskRunRecord struct {
	ID            string
	TaskID        string
	Attempt       int64
	Status        string
	RunnerType    string
	ExternalJobID string
	NodeID        string
	StartedAt     *int64
	FinishedAt    *int64
	ResultJSON    string
	ErrorCode     string
	ErrorMessage  string
	CreatedAt     int64
}

type ComputeTaskEventRecord struct {
	ID          string
	TaskID      string
	RunID       string
	Severity    string
	Reason      string
	Message     string
	PayloadJSON string
	CreatedAt   int64
}

type ComputeTaskLogRecord struct {
	ID        string
	TaskID    string
	RunID     string
	Source    string
	Message   string
	CreatedAt int64
}

type QueueRecord struct {
	ID             string
	Name           string
	Description    string
	Status         string
	Priority       int64
	MaxActiveTasks int64
	ComputePoolID  string
	IsDefault      bool
	CreatedAt      int64
	UpdatedAt      int64
}

type NodeCapacityRecord struct {
	CPUMilliKnown bool
	CPUMilli      int64
	MemoryKnown   bool
	MemoryBytes   int64
	GPUCount      int64
	NPUCount      int64
}

type ReservationUsageRecord struct {
	CPUMilli    int64
	MemoryBytes int64
	GPUCount    int64
	NPUCount    int64
}

type QuotaConflictCheckRequest struct {
	CurrentID   string
	SubjectType string
	SubjectID   string
	ScopeType   string
	QueueID     string
	PoolID      string
}

type QuotaPolicyRecord struct {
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
	CreatedAt      int64
	UpdatedAt      int64
	DeletedAt      *int64
}

type QueuePositionRequest struct {
	QueueID  string
	Priority int64
	QueuedAt int64
	TaskID   string
}

func ListComputeQueues(sqlDB *sql.DB) ([]QueueRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at
FROM compute_queues
ORDER BY is_default DESC, priority DESC, updated_at ASC, name ASC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanQueueRecords(rows)
}

func ListComputeQueuesForScheduling(sqlDB *sql.DB) ([]QueueRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at
FROM compute_queues
ORDER BY priority DESC, updated_at ASC, name ASC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanQueueRecords(rows)
}

func GetComputeQueue(sqlDB *sql.DB, queueID string) (QueueRecord, error) {
	row := sqlDB.QueryRow(`
SELECT id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at
FROM compute_queues
WHERE id = ?
`, queueID)
	return scanQueueRecord(row)
}

func GetDefaultComputeQueue(sqlDB *sql.DB) (QueueRecord, error) {
	row := sqlDB.QueryRow(`
SELECT id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at
FROM compute_queues
WHERE is_default = 1
LIMIT 1
`)
	return scanQueueRecord(row)
}

func ListComputePools(sqlDB *sql.DB) ([]ComputePoolRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, name, description, pool_type, status, max_active_tasks, labels_json,
       schedulable, maintenance_enabled, maintenance_starts_at, maintenance_ends_at,
       allowed_task_types_json, default_queue_id, admission_rules_json, resource_mapping_json,
       created_by, created_at, updated_at
FROM compute_pools
ORDER BY created_at ASC, name ASC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComputePoolRecords(rows)
}

func GetComputePool(sqlDB *sql.DB, poolID string) (ComputePoolRecord, error) {
	row := sqlDB.QueryRow(`
SELECT id, name, description, pool_type, status, max_active_tasks, labels_json,
       schedulable, maintenance_enabled, maintenance_starts_at, maintenance_ends_at,
       allowed_task_types_json, default_queue_id, admission_rules_json, resource_mapping_json,
       created_by, created_at, updated_at
FROM compute_pools
WHERE id = ?
`, poolID)
	return scanComputePoolRecord(row)
}

func GetComputePoolForNode(sqlDB *sql.DB, nodeID string) (ComputePoolRecord, error) {
	row := sqlDB.QueryRow(`
SELECT cp.id, cp.name, cp.description, cp.pool_type, cp.status, cp.max_active_tasks, cp.labels_json,
       cp.schedulable, cp.maintenance_enabled, cp.maintenance_starts_at, cp.maintenance_ends_at,
       cp.allowed_task_types_json, cp.default_queue_id, cp.admission_rules_json, cp.resource_mapping_json,
       cp.created_by, cp.created_at, cp.updated_at
FROM compute_pool_nodes cpn
JOIN compute_pools cp ON cp.id = cpn.pool_id
WHERE cpn.node_id = ?
`, nodeID)
	return scanComputePoolRecord(row)
}

func CountComputePoolNodes(sqlDB *sql.DB, poolID string) (int64, error) {
	var count int64
	err := sqlDB.QueryRow(`SELECT COUNT(*) FROM compute_pool_nodes WHERE pool_id = ?`, poolID).Scan(&count)
	return count, err
}

func ListComputePoolNodes(sqlDB *sql.DB, poolID string) ([]ComputePoolNodeRecord, error) {
	rows, err := sqlDB.Query(`
SELECT n.id, n.name, n.hostname, n.ip, n.os, n.os_version, n.arch, n.node_type, n.node_role, n.status, n.labels_json,
       n.k8s_node_name, n.k8s_ready, n.agent_version, n.agent_online, n.agent_token_hash,
       n.last_heartbeat_at, n.joined_at, n.scheduling_state, n.isolation_reason, n.isolated_at,
       n.isolated_by, n.created_at, n.updated_at
FROM compute_pool_nodes cpn
JOIN nodes n ON n.id = cpn.node_id
WHERE cpn.pool_id = ?
ORDER BY n.name ASC
`, poolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComputePoolNodeRecords(rows)
}

func ListComputePoolNodeIDs(sqlDB *sql.DB, poolID string) ([]string, error) {
	rows, err := sqlDB.Query(`
SELECT node_id
FROM compute_pool_nodes
WHERE pool_id = ?
ORDER BY node_id ASC
`, poolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var nodeID string
		if err := rows.Scan(&nodeID); err != nil {
			return nil, err
		}
		ids = append(ids, nodeID)
	}
	return ids, rows.Err()
}

func ListComputeNodes(sqlDB *sql.DB) ([]ComputePoolNodeRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json,
       k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash,
       last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at,
       isolated_by, created_at, updated_at
FROM nodes
ORDER BY created_at DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComputePoolNodeRecords(rows)
}

func GetComputeNode(sqlDB *sql.DB, nodeID string) (ComputePoolNodeRecord, error) {
	row := sqlDB.QueryRow(`
SELECT id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json,
       k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash,
       last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at,
       isolated_by, created_at, updated_at
FROM nodes
WHERE id = ?
`, nodeID)
	return scanComputePoolNodeRecord(row)
}

func CountComputeTasksByQueue(sqlDB *sql.DB, queueID string) (int64, error) {
	var count int64
	err := sqlDB.QueryRow(`SELECT COUNT(*) FROM compute_tasks WHERE deleted_at IS NULL AND queue_id = ?`, sqlNullableString(queueID)).Scan(&count)
	return count, err
}

func ListComputeTaskTemplates(sqlDB *sql.DB) ([]ComputeTaskTemplateRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, name, type, version, description, default_image, parameters_schema_json,
       default_values_json, resource_requirements_json, enabled, created_at, updated_at
FROM compute_task_templates
WHERE enabled = 1
ORDER BY id ASC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComputeTaskTemplateRecords(rows)
}

func GetComputeTaskTemplate(sqlDB *sql.DB, templateID string) (ComputeTaskTemplateRecord, error) {
	row := sqlDB.QueryRow(`
SELECT id, name, type, version, description, default_image, parameters_schema_json,
       default_values_json, resource_requirements_json, enabled, created_at, updated_at
FROM compute_task_templates
WHERE id = ? AND enabled = 1
`, templateID)
	return scanComputeTaskTemplateRecord(row)
}

func ListComputeTasks(sqlDB *sql.DB, limit, offset int64) ([]ComputeTaskRecord, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := sqlDB.Query(`
SELECT id, name, template_id, task_type, node_id, status, priority, image, command_json,
       env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
       external_job_id, progress_percent, current_step, error_code, error_message,
       created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
       deleted_at, pool_id, scheduling_mode, queue_id
FROM compute_tasks
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT ? OFFSET ?
`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComputeTaskRecords(rows)
}

func GetComputeTask(sqlDB *sql.DB, taskID string) (ComputeTaskRecord, error) {
	row := sqlDB.QueryRow(`
SELECT id, name, template_id, task_type, node_id, status, priority, image, command_json,
       env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
       external_job_id, progress_percent, current_step, error_code, error_message,
       created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
       deleted_at, pool_id, scheduling_mode, queue_id
FROM compute_tasks
WHERE id = ? AND deleted_at IS NULL
`, taskID)
	return scanComputeTaskRecord(row)
}

func CountComputeTaskRuns(sqlDB *sql.DB, taskID string) (int64, error) {
	var count int64
	err := sqlDB.QueryRow(`SELECT COUNT(*) FROM compute_task_runs WHERE task_id = ?`, taskID).Scan(&count)
	return count, err
}

func CountActiveComputeTasks(sqlDB *sql.DB) (int64, error) {
	var count int64
	err := sqlDB.QueryRow(`
SELECT COUNT(*)
FROM compute_tasks
WHERE deleted_at IS NULL
  AND status IN ('scheduling', 'pulling', 'running')
`).Scan(&count)
	return count, err
}

func CountActiveComputeTasksByNode(sqlDB *sql.DB, nodeID string) (int64, error) {
	var count int64
	err := sqlDB.QueryRow(`
SELECT COUNT(*)
FROM compute_tasks
WHERE deleted_at IS NULL
  AND node_id = ?
  AND status IN ('scheduling', 'pulling', 'running')
`, sqlNullableString(nodeID)).Scan(&count)
	return count, err
}

func ListRefreshableComputeTasks(sqlDB *sql.DB, runnerType string, limit int64) ([]ComputeTaskRecord, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := sqlDB.Query(`
SELECT id, name, template_id, task_type, node_id, status, priority, image, command_json,
       env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
       external_job_id, progress_percent, current_step, error_code, error_message,
       created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
       deleted_at, pool_id, scheduling_mode, queue_id
FROM compute_tasks
WHERE deleted_at IS NULL
  AND runner_type = ?
  AND status IN ('scheduling', 'pulling', 'running')
  AND external_job_id IS NOT NULL
ORDER BY updated_at ASC
LIMIT ?
`, runnerType, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComputeTaskRecords(rows)
}

func ListTimedOutQueuedComputeTasks(sqlDB *sql.DB, queuedBefore, limit int64) ([]ComputeTaskRecord, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := sqlDB.Query(`
SELECT id, name, template_id, task_type, node_id, status, priority, image, command_json,
       env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
       external_job_id, progress_percent, current_step, error_code, error_message,
       created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
       deleted_at, pool_id, scheduling_mode, queue_id
FROM compute_tasks
WHERE deleted_at IS NULL
  AND status = 'queued'
  AND queued_at IS NOT NULL
  AND queued_at <= ?
ORDER BY queued_at ASC
LIMIT ?
`, sqlNullableInt(queuedBefore, true), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComputeTaskRecords(rows)
}

func ListTimedOutSchedulingComputeTasks(sqlDB *sql.DB, scheduledBefore, limit int64) ([]ComputeTaskRecord, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := sqlDB.Query(`
SELECT id, name, template_id, task_type, node_id, status, priority, image, command_json,
       env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
       external_job_id, progress_percent, current_step, error_code, error_message,
       created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
       deleted_at, pool_id, scheduling_mode, queue_id
FROM compute_tasks
WHERE deleted_at IS NULL
  AND status = 'scheduling'
  AND COALESCE(scheduled_at, started_at, updated_at) <= ?
ORDER BY updated_at ASC
LIMIT ?
`, sqlNullableInt(scheduledBefore, true), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComputeTaskRecords(rows)
}

func ListTimedOutRunningComputeTasks(sqlDB *sql.DB, startedBefore, limit int64) ([]ComputeTaskRecord, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := sqlDB.Query(`
SELECT id, name, template_id, task_type, node_id, status, priority, image, command_json,
       env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
       external_job_id, progress_percent, current_step, error_code, error_message,
       created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
       deleted_at, pool_id, scheduling_mode, queue_id
FROM compute_tasks
WHERE deleted_at IS NULL
  AND status IN ('pulling', 'running')
  AND COALESCE(started_at, updated_at) <= ?
ORDER BY updated_at ASC
LIMIT ?
`, sqlNullableInt(startedBefore, true), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComputeTaskRecords(rows)
}

func ListComputeTaskRuns(sqlDB *sql.DB, taskID string) ([]ComputeTaskRunRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, task_id, attempt, status, runner_type, external_job_id, node_id,
       started_at, finished_at, result_json, error_code, error_message, created_at
FROM compute_task_runs
WHERE task_id = ?
ORDER BY attempt DESC, created_at DESC
`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ComputeTaskRunRecord{}
	for rows.Next() {
		item, err := scanComputeTaskRunRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func ListComputeTaskEvents(sqlDB *sql.DB, taskID string) ([]ComputeTaskEventRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, task_id, run_id, severity, reason, message, payload_json, created_at
FROM compute_task_events
WHERE task_id = ?
ORDER BY created_at DESC
`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ComputeTaskEventRecord{}
	for rows.Next() {
		item, err := scanComputeTaskEventRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func ListComputeTaskLogs(sqlDB *sql.DB, taskID string, limit int64) ([]ComputeTaskLogRecord, error) {
	if limit <= 0 {
		limit = 200
	}
	rows, err := sqlDB.Query(`
SELECT id, task_id, run_id, source, message, created_at
FROM compute_task_logs
WHERE task_id = ?
ORDER BY created_at DESC
LIMIT ?
`, taskID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ComputeTaskLogRecord{}
	for rows.Next() {
		item, err := scanComputeTaskLogRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func CountQueuedComputeTasksBefore(sqlDB *sql.DB, req QueuePositionRequest) (int64, error) {
	query := `
SELECT COUNT(*) AS count
FROM compute_tasks
WHERE deleted_at IS NULL
  AND status = 'queued'
`
	args := []any{}
	if strings.TrimSpace(req.QueueID) != "" {
		query += "  AND queue_id = ?\n"
		args = append(args, sqlNullableString(req.QueueID))
	}
	query += `  AND (
    priority > ?
    OR (priority = ? AND COALESCE(queued_at, created_at) < ?)
    OR (priority = ? AND COALESCE(queued_at, created_at) = ? AND id < ?)
  )`
	args = append(args, req.Priority, req.Priority, req.QueuedAt, req.Priority, req.QueuedAt, req.TaskID)
	var count int64
	err := sqlDB.QueryRow(query, args...).Scan(&count)
	return count, err
}

func GetActiveComputeTaskReservation(sqlDB *sql.DB, taskID string) (ReservationRecord, error) {
	row := sqlDB.QueryRow(`
SELECT id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count,
       reason, reserved_at, released_at, created_at, updated_at
FROM compute_task_reservations
WHERE task_id = ? AND status = 'active'
ORDER BY created_at DESC
LIMIT 1
`, taskID)
	return scanReservationRow(row)
}

func ListComputeTaskReservations(sqlDB *sql.DB, taskID string) ([]ReservationRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count,
       reason, reserved_at, released_at, created_at, updated_at
FROM compute_task_reservations
WHERE task_id = ?
ORDER BY created_at DESC
`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanReservationRows(rows)
}

func CountActiveComputeTasksByQueue(sqlDB *sql.DB, queueID string) (int64, error) {
	var count int64
	err := sqlDB.QueryRow(`
SELECT COUNT(*)
FROM compute_tasks
WHERE deleted_at IS NULL
  AND queue_id = ?
  AND status IN ('scheduling', 'pulling', 'running')
`, sqlNullableString(queueID)).Scan(&count)
	return count, err
}

func ComputeQueueTaskStatusSummary(sqlDB *sql.DB, queueID string) (map[string]int64, error) {
	rows, err := sqlDB.Query(`
SELECT status, COUNT(*) AS count
FROM compute_tasks
WHERE deleted_at IS NULL AND queue_id = ?
GROUP BY status
`, sqlNullableString(queueID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	summary := map[string]int64{}
	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		summary[status] = count
	}
	return summary, rows.Err()
}

func ComputeQueueWaitingReasonSummary(sqlDB *sql.DB, queueID string) (map[string]int64, error) {
	rows, err := sqlDB.Query(`
SELECT COALESCE(error_code, 'UNKNOWN') AS reason, COUNT(*) AS count
FROM compute_tasks
WHERE deleted_at IS NULL
  AND queue_id = ?
  AND status = 'queued'
  AND error_code IS NOT NULL
GROUP BY COALESCE(error_code, 'UNKNOWN')
`, sqlNullableString(queueID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	summary := map[string]int64{}
	for rows.Next() {
		var reason string
		var count int64
		if err := rows.Scan(&reason, &count); err != nil {
			return nil, err
		}
		summary[reason] = count
	}
	return summary, rows.Err()
}

func ListTasksByQueueAndStatus(sqlDB *sql.DB, queueID, status string, limit int64) ([]ComputeTaskRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := sqlDB.Query(`
SELECT id, name, template_id, task_type, node_id, status, priority, image, command_json,
       env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
       external_job_id, progress_percent, current_step, error_code, error_message,
       created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
       deleted_at, pool_id, scheduling_mode, queue_id
FROM compute_tasks
WHERE deleted_at IS NULL
  AND queue_id = ?
  AND status = ?
ORDER BY priority DESC, COALESCE(queued_at, created_at) ASC, created_at ASC
LIMIT ?
`, sqlNullableString(queueID), status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComputeTaskRecords(rows)
}

func ListQueuedTasksForQueue(sqlDB *sql.DB, runnerType, queueID string, limit int64) ([]ComputeTaskRecord, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := sqlDB.Query(`
SELECT id, name, template_id, task_type, node_id, status, priority, image, command_json,
       env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
       external_job_id, progress_percent, current_step, error_code, error_message,
       created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
       deleted_at, pool_id, scheduling_mode, queue_id
FROM compute_tasks
WHERE deleted_at IS NULL
  AND runner_type = ?
  AND status = 'queued'
  AND queue_id = ?
ORDER BY priority DESC, queued_at ASC, created_at ASC
LIMIT ?
`, runnerType, sqlNullableString(queueID), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComputeTaskRecords(rows)
}

func ListActiveTasksByQueue(sqlDB *sql.DB, queueID string, limit int64) ([]ComputeTaskRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := sqlDB.Query(`
SELECT id, name, template_id, task_type, node_id, status, priority, image, command_json,
       env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
       external_job_id, progress_percent, current_step, error_code, error_message,
       created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
       deleted_at, pool_id, scheduling_mode, queue_id
FROM compute_tasks
WHERE deleted_at IS NULL
  AND queue_id = ?
  AND status IN ('scheduling', 'pulling', 'running')
ORDER BY updated_at DESC
LIMIT ?
`, sqlNullableString(queueID), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComputeTaskRecords(rows)
}

func ListActiveReservationsForQueue(sqlDB *sql.DB, queueID string) ([]ReservationRecord, error) {
	rows, err := sqlDB.Query(`
SELECT r.id, r.task_id, r.run_id, r.node_id, r.status, r.cpu_milli, r.memory_bytes, r.gpu_count, r.npu_count,
       r.reason, r.reserved_at, r.released_at, r.created_at, r.updated_at
FROM compute_task_reservations r
JOIN compute_tasks t ON t.id = r.task_id
WHERE t.queue_id = ? AND t.deleted_at IS NULL AND r.status = 'active'
ORDER BY r.reserved_at ASC
`, sqlNullableString(queueID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanReservationRows(rows)
}

func ComputePoolExists(sqlDB *sql.DB, poolID string) (bool, error) {
	var count int64
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM compute_pools WHERE id = ?`, poolID).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func ComputePoolName(sqlDB *sql.DB, poolID string) (string, bool, error) {
	var name string
	if err := sqlDB.QueryRow(`SELECT name FROM compute_pools WHERE id = ?`, poolID).Scan(&name); err != nil {
		if err == sql.ErrNoRows {
			return "", false, nil
		}
		return "", false, err
	}
	return name, true, nil
}

func ComputeTaskStatusSummary(sqlDB *sql.DB) (map[string]int64, error) {
	rows, err := sqlDB.Query(`SELECT status, COUNT(*) FROM compute_tasks WHERE deleted_at IS NULL GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	summary := map[string]int64{"total": 0}
	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		summary[status] = count
		summary["total"] += count
	}
	return summary, rows.Err()
}

func ComputeTaskWaitingReasonSummary(sqlDB *sql.DB) (map[string]int64, error) {
	rows, err := sqlDB.Query(`
SELECT COALESCE(error_code, 'UNKNOWN') AS reason, COUNT(*)
FROM compute_tasks
WHERE deleted_at IS NULL AND status = 'queued' AND error_code IS NOT NULL
GROUP BY COALESCE(error_code, 'UNKNOWN')
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	summary := map[string]int64{}
	for rows.Next() {
		var reason string
		var count int64
		if err := rows.Scan(&reason, &count); err != nil {
			return nil, err
		}
		summary[reason] = count
	}
	return summary, rows.Err()
}

func NodeHasAccelerator(sqlDB *sql.DB, nodeID, deviceType string) (bool, error) {
	deviceType = strings.ToLower(strings.TrimSpace(deviceType))
	accelType := deviceType
	if deviceType == "gpu" {
		accelType = "nvidia_gpu"
	}
	var count int64
	err := sqlDB.QueryRow(`SELECT COUNT(*) FROM accelerators WHERE node_id = ? AND (type = ? OR type = ?)`, nodeID, deviceType, accelType).Scan(&count)
	return count > 0, err
}

func NodeCapacity(sqlDB *sql.DB, nodeID string) (NodeCapacityRecord, error) {
	capacity := NodeCapacityRecord{}
	var memoryTotal sql.NullInt64
	err := sqlDB.QueryRow(`SELECT memory_total_bytes FROM node_metrics WHERE node_id=? AND memory_total_bytes IS NOT NULL ORDER BY collected_at DESC LIMIT 1`, nodeID).Scan(&memoryTotal)
	if err != nil && err != sql.ErrNoRows {
		return capacity, err
	}
	if memoryTotal.Valid && memoryTotal.Int64 > 0 {
		capacity.MemoryKnown = true
		capacity.MemoryBytes = memoryTotal.Int64
	}
	rows, err := sqlDB.Query(`SELECT type, COUNT(*) FROM accelerators WHERE node_id=? GROUP BY type`, nodeID)
	if err != nil {
		return capacity, err
	}
	defer rows.Close()
	for rows.Next() {
		var typ string
		var count int64
		if err := rows.Scan(&typ, &count); err != nil {
			return capacity, err
		}
		typ = strings.ToLower(strings.TrimSpace(typ))
		switch {
		case typ == "gpu" || typ == "nvidia_gpu" || strings.Contains(typ, "gpu"):
			capacity.GPUCount += count
		case typ == "npu" || strings.Contains(typ, "npu") || strings.Contains(typ, "ascend"):
			capacity.NPUCount += count
		}
	}
	return capacity, rows.Err()
}

func ActiveReservationUsageByNode(sqlDB *sql.DB, nodeID string) (ReservationUsageRecord, error) {
	var usage ReservationUsageRecord
	if err := sqlDB.QueryRow(`
SELECT
  COALESCE(SUM(cpu_milli), 0) AS cpu_milli,
  COALESCE(SUM(memory_bytes), 0) AS memory_bytes,
  COALESCE(SUM(gpu_count), 0) AS gpu_count,
  COALESCE(SUM(npu_count), 0) AS npu_count
FROM compute_task_reservations
WHERE node_id = ? AND status = 'active'
`, nodeID).Scan(&usage.CPUMilli, &usage.MemoryBytes, &usage.GPUCount, &usage.NPUCount); err != nil {
		return ReservationUsageRecord{}, err
	}
	return usage, nil
}

func ActiveComputeQuotaConflictExists(sqlDB *sql.DB, req QuotaConflictCheckRequest) (bool, error) {
	query := `
SELECT COUNT(*)
FROM compute_quota_policies
WHERE deleted_at IS NULL
  AND status = 'active'
  AND subject_type = ?
  AND subject_id = ?
  AND scope_type = ?
  AND id <> ?
`
	args := []any{req.SubjectType, req.SubjectID, req.ScopeType, req.CurrentID}
	switch req.ScopeType {
	case "queue":
		query += " AND queue_id = ?"
		args = append(args, req.QueueID)
	case "pool":
		query += " AND pool_id = ?"
		args = append(args, req.PoolID)
	case "global":
		query += " AND queue_id IS NULL AND pool_id IS NULL"
	}
	var count int64
	if err := sqlDB.QueryRow(query, args...).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func ListComputeQuotaPolicies(sqlDB *sql.DB) ([]QuotaPolicyRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, name, description, subject_type, subject_id, scope_type, queue_id, pool_id,
       max_active_tasks, max_queued_tasks, max_gpu_count, max_npu_count, max_cpu_milli, max_memory_bytes,
       status, created_by, created_at, updated_at, deleted_at
FROM compute_quota_policies
WHERE deleted_at IS NULL
ORDER BY updated_at DESC, created_at DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanQuotaPolicyRecords(rows)
}

func GetComputeQuotaPolicy(sqlDB *sql.DB, quotaID string) (QuotaPolicyRecord, error) {
	row := sqlDB.QueryRow(`
SELECT id, name, description, subject_type, subject_id, scope_type, queue_id, pool_id,
       max_active_tasks, max_queued_tasks, max_gpu_count, max_npu_count, max_cpu_milli, max_memory_bytes,
       status, created_by, created_at, updated_at, deleted_at
FROM compute_quota_policies
WHERE id = ? AND deleted_at IS NULL
`, quotaID)
	return scanQuotaPolicyRecord(row)
}

func ListActiveComputeQuotaPoliciesForUser(sqlDB *sql.DB, subjectID, queueID, poolID string) ([]QuotaPolicyRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, name, description, subject_type, subject_id, scope_type, queue_id, pool_id,
       max_active_tasks, max_queued_tasks, max_gpu_count, max_npu_count, max_cpu_milli, max_memory_bytes,
       status, created_by, created_at, updated_at, deleted_at
FROM compute_quota_policies
WHERE deleted_at IS NULL
  AND status = 'active'
  AND subject_type = 'user'
  AND subject_id = ?
  AND (
    scope_type = 'global'
    OR (scope_type = 'queue' AND queue_id = ?)
    OR (scope_type = 'pool' AND pool_id = ?)
  )
ORDER BY CASE scope_type WHEN 'global' THEN 0 WHEN 'queue' THEN 1 ELSE 2 END, updated_at DESC
`, subjectID, sqlNullableString(queueID), sqlNullableString(poolID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanQuotaPolicyRecords(rows)
}

func ComputeQuotaUsageForUserScope(sqlDB *sql.DB, subjectID, queueID, poolID string) (QuotaUsage, error) {
	var usage QuotaUsage
	if err := sqlDB.QueryRow(`
SELECT
  COUNT(DISTINCT t.id) AS active_tasks,
  COALESCE(SUM(r.cpu_milli), 0) AS cpu_milli,
  COALESCE(SUM(r.memory_bytes), 0) AS memory_bytes,
  COALESCE(SUM(r.gpu_count), 0) AS gpu_count,
  COALESCE(SUM(r.npu_count), 0) AS npu_count
FROM compute_task_reservations r
JOIN compute_tasks t ON t.id = r.task_id
WHERE r.status = 'active'
  AND t.deleted_at IS NULL
  AND t.created_by = ?
  AND (? = '' OR t.queue_id = ?)
  AND (? = '' OR t.pool_id = ?)
`,
		sqlNullableString(subjectID),
		queueID,
		sqlNullableString(queueID),
		poolID,
		sqlNullableString(poolID),
	).Scan(&usage.ActiveTasks, &usage.CPUMilli, &usage.MemoryBytes, &usage.GPUCount, &usage.NPUCount); err != nil {
		return QuotaUsage{}, err
	}
	if err := sqlDB.QueryRow(`
SELECT COUNT(*) AS count
FROM compute_tasks
WHERE deleted_at IS NULL
  AND status = 'queued'
  AND created_by = ?
  AND (? = '' OR queue_id = ?)
  AND (? = '' OR pool_id = ?)
`,
		sqlNullableString(subjectID),
		queueID,
		sqlNullableString(queueID),
		poolID,
		sqlNullableString(poolID),
	).Scan(&usage.QueuedTasks); err != nil {
		return QuotaUsage{}, err
	}
	return usage, nil
}

func ListQuotaBlockedComputeTasks(sqlDB *sql.DB, subjectID, queueID, poolID string, limit int64) ([]ComputeTaskRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := sqlDB.Query(`
SELECT id, name, template_id, task_type, node_id, status, priority, image, command_json,
       env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
       external_job_id, progress_percent, current_step, error_code, error_message,
       created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
       deleted_at, pool_id, scheduling_mode, queue_id
FROM compute_tasks
WHERE deleted_at IS NULL
  AND created_by = ?
  AND error_code LIKE 'QUOTA_%'
  AND (? = '' OR queue_id = ?)
  AND (? = '' OR pool_id = ?)
ORDER BY updated_at DESC
LIMIT ?
`,
		sqlNullableString(subjectID),
		queueID,
		sqlNullableString(queueID),
		poolID,
		sqlNullableString(poolID),
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComputeTaskRecords(rows)
}

func ComputePoolDeleteReferences(sqlDB *sql.DB, poolID string) (ComputePoolDeleteReferencesRecord, error) {
	var refs ComputePoolDeleteReferencesRecord
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM compute_queues WHERE compute_pool_id = ?`, poolID).Scan(&refs.QueueCount); err != nil {
		return refs, err
	}
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM service_instances WHERE pool_id = ? AND deleted_at IS NULL`, poolID).Scan(&refs.ServiceCount); err != nil {
		return refs, err
	}
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM compute_tasks WHERE pool_id = ? AND deleted_at IS NULL`, poolID).Scan(&refs.TaskCount); err != nil {
		return refs, err
	}
	return refs, nil
}

func CountActiveReservationsForNode(sqlDB *sql.DB, nodeID string) (int64, error) {
	var count int64
	err := sqlDB.QueryRow(`SELECT COUNT(*) FROM compute_task_reservations WHERE node_id = ? AND status = 'active'`, nodeID).Scan(&count)
	return count, err
}

func CountActiveTasksForPool(sqlDB *sql.DB, poolID string) (int64, error) {
	var count int64
	err := sqlDB.QueryRow(`SELECT COUNT(*) FROM compute_tasks WHERE pool_id = ? AND deleted_at IS NULL AND status IN ('scheduling', 'pulling', 'running')`, poolID).Scan(&count)
	return count, err
}

func ListActiveReservations(sqlDB *sql.DB) ([]ReservationRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count,
       reason, reserved_at, released_at, created_at, updated_at
FROM compute_task_reservations
WHERE status = 'active'
ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ReservationRecord{}
	for rows.Next() {
		var item ReservationRecord
		var runID, reason sql.NullString
		var releasedAt sql.NullInt64
		if err := rows.Scan(&item.ID, &item.TaskID, &runID, &item.NodeID, &item.Status, &item.CPUMilli, &item.MemoryBytes, &item.GPUCount, &item.NPUCount, &reason, &item.ReservedAt, &releasedAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		item.RunID = nullString(runID)
		item.Reason = nullString(reason)
		item.ReleasedAt = nullableInt64Ptr(releasedAt)
		items = append(items, item)
	}
	return items, rows.Err()
}

func ListActiveReservationsForNode(sqlDB *sql.DB, nodeID string) ([]ReservationRecord, error) {
	rows, err := sqlDB.Query(`
SELECT id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count,
       reason, reserved_at, released_at, created_at, updated_at
FROM compute_task_reservations
WHERE node_id = ? AND status = 'active'
ORDER BY reserved_at ASC
`, nodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanReservationRows(rows)
}

func ListActiveReservationsForPool(sqlDB *sql.DB, poolID string) ([]ReservationRecord, error) {
	rows, err := sqlDB.Query(`
SELECT r.id, r.task_id, r.run_id, r.node_id, r.status, r.cpu_milli, r.memory_bytes, r.gpu_count, r.npu_count,
       r.reason, r.reserved_at, r.released_at, r.created_at, r.updated_at
FROM compute_task_reservations r
JOIN compute_pool_nodes cpn ON cpn.node_id = r.node_id
WHERE cpn.pool_id = ? AND r.status = 'active'
ORDER BY r.reserved_at ASC
`, poolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanReservationRows(rows)
}

func ListRecentTasksForPool(sqlDB *sql.DB, poolID string, limit int) ([]ComputeTaskRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := sqlDB.Query(`
SELECT id, name, template_id, task_type, node_id, status, priority, image, command_json,
       env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
       external_job_id, progress_percent, current_step, error_code, error_message,
       created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
       deleted_at, pool_id, scheduling_mode, queue_id
FROM compute_tasks
WHERE deleted_at IS NULL AND pool_id = ?
ORDER BY created_at DESC
LIMIT ?
`, poolID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComputeTaskRecords(rows)
}

func scanQueueRecords(rows *sql.Rows) ([]QueueRecord, error) {
	items := []QueueRecord{}
	for rows.Next() {
		item, err := scanQueueRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanQueueRecord(scanner interface{ Scan(dest ...any) error }) (QueueRecord, error) {
	var item QueueRecord
	var computePoolID sql.NullString
	var isDefault int64
	if err := scanner.Scan(&item.ID, &item.Name, &item.Description, &item.Status, &item.Priority, &item.MaxActiveTasks, &computePoolID, &isDefault, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return QueueRecord{}, err
	}
	item.ComputePoolID = nullString(computePoolID)
	item.IsDefault = isDefault == 1
	return item, nil
}

func scanComputePoolRecords(rows *sql.Rows) ([]ComputePoolRecord, error) {
	items := []ComputePoolRecord{}
	for rows.Next() {
		item, err := scanComputePoolRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanComputePoolRecord(scanner interface{ Scan(dest ...any) error }) (ComputePoolRecord, error) {
	var item ComputePoolRecord
	var maxActiveTasks sql.NullInt64
	var createdBy sql.NullString
	var maintenanceStartsAt, maintenanceEndsAt, defaultQueueID sql.NullString
	var schedulable, maintenanceEnabled int64
	if err := scanner.Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.PoolType,
		&item.Status,
		&maxActiveTasks,
		&item.LabelsJSON,
		&schedulable,
		&maintenanceEnabled,
		&maintenanceStartsAt,
		&maintenanceEndsAt,
		&item.AllowedTaskTypesJSON,
		&defaultQueueID,
		&item.AdmissionRulesJSON,
		&item.ResourceMappingJSON,
		&createdBy,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return ComputePoolRecord{}, err
	}
	item.MaxActiveTasks = nullableInt64Ptr(maxActiveTasks)
	item.Schedulable = schedulable != 0
	item.MaintenanceEnabled = maintenanceEnabled != 0
	item.MaintenanceStartsAt = nullString(maintenanceStartsAt)
	item.MaintenanceEndsAt = nullString(maintenanceEndsAt)
	item.DefaultQueueID = nullString(defaultQueueID)
	item.CreatedBy = nullString(createdBy)
	return item, nil
}

func scanComputePoolNodeRecords(rows *sql.Rows) ([]ComputePoolNodeRecord, error) {
	items := []ComputePoolNodeRecord{}
	for rows.Next() {
		item, err := scanComputePoolNodeRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanComputePoolNodeRecord(scanner interface{ Scan(dest ...any) error }) (ComputePoolNodeRecord, error) {
	var item ComputePoolNodeRecord
	var hostname, ip, osValue, osVersion, arch, k3sNodeName, agentVersion, agentTokenHash sql.NullString
	var lastHeartbeatAt, joinedAt, isolatedAt sql.NullInt64
	var isolationReason, isolatedBy sql.NullString
	if err := scanner.Scan(
		&item.ID,
		&item.Name,
		&hostname,
		&ip,
		&osValue,
		&osVersion,
		&arch,
		&item.NodeType,
		&item.NodeRole,
		&item.Status,
		&item.LabelsJSON,
		&k3sNodeName,
		&item.K8sReady,
		&agentVersion,
		&item.AgentOnline,
		&agentTokenHash,
		&lastHeartbeatAt,
		&joinedAt,
		&item.SchedulingState,
		&isolationReason,
		&isolatedAt,
		&isolatedBy,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return ComputePoolNodeRecord{}, err
	}
	item.Hostname = nullString(hostname)
	item.IP = nullString(ip)
	item.OS = nullString(osValue)
	item.OSVersion = nullString(osVersion)
	item.Arch = nullString(arch)
	item.K8sNodeName = nullString(k3sNodeName)
	item.AgentVersion = nullString(agentVersion)
	item.AgentTokenHash = nullString(agentTokenHash)
	item.LastHeartbeatAt = nullableInt64Ptr(lastHeartbeatAt)
	item.JoinedAt = nullableInt64Ptr(joinedAt)
	item.IsolationReason = nullString(isolationReason)
	item.IsolatedAt = nullableInt64Ptr(isolatedAt)
	item.IsolatedBy = nullString(isolatedBy)
	return item, nil
}

func scanComputeTaskRecords(rows *sql.Rows) ([]ComputeTaskRecord, error) {
	items := []ComputeTaskRecord{}
	for rows.Next() {
		item, err := scanComputeTaskRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanComputeTaskTemplateRecords(rows *sql.Rows) ([]ComputeTaskTemplateRecord, error) {
	items := []ComputeTaskTemplateRecord{}
	for rows.Next() {
		item, err := scanComputeTaskTemplateRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanComputeTaskTemplateRecord(scanner interface{ Scan(dest ...any) error }) (ComputeTaskTemplateRecord, error) {
	var item ComputeTaskTemplateRecord
	var description sql.NullString
	var enabled int64
	if err := scanner.Scan(
		&item.ID,
		&item.Name,
		&item.Type,
		&item.Version,
		&description,
		&item.DefaultImage,
		&item.ParametersSchemaJSON,
		&item.DefaultValuesJSON,
		&item.ResourceRequirementsJSON,
		&enabled,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return ComputeTaskTemplateRecord{}, err
	}
	item.Description = nullString(description)
	item.Enabled = enabled == 1
	return item, nil
}

func scanQuotaPolicyRecords(rows *sql.Rows) ([]QuotaPolicyRecord, error) {
	items := []QuotaPolicyRecord{}
	for rows.Next() {
		item, err := scanQuotaPolicyRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanQuotaPolicyRecord(scanner interface{ Scan(dest ...any) error }) (QuotaPolicyRecord, error) {
	var item QuotaPolicyRecord
	var queueID, poolID, createdBy sql.NullString
	var maxActiveTasks, maxQueuedTasks, maxGPUCount, maxNPUCount, maxCPUMilli, maxMemoryBytes, deletedAt sql.NullInt64
	if err := scanner.Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.SubjectType,
		&item.SubjectID,
		&item.ScopeType,
		&queueID,
		&poolID,
		&maxActiveTasks,
		&maxQueuedTasks,
		&maxGPUCount,
		&maxNPUCount,
		&maxCPUMilli,
		&maxMemoryBytes,
		&item.Status,
		&createdBy,
		&item.CreatedAt,
		&item.UpdatedAt,
		&deletedAt,
	); err != nil {
		return QuotaPolicyRecord{}, err
	}
	item.QueueID = nullString(queueID)
	item.PoolID = nullString(poolID)
	item.MaxActiveTasks = nullableInt64Ptr(maxActiveTasks)
	item.MaxQueuedTasks = nullableInt64Ptr(maxQueuedTasks)
	item.MaxGPUCount = nullableInt64Ptr(maxGPUCount)
	item.MaxNPUCount = nullableInt64Ptr(maxNPUCount)
	item.MaxCPUMilli = nullableInt64Ptr(maxCPUMilli)
	item.MaxMemoryBytes = nullableInt64Ptr(maxMemoryBytes)
	item.CreatedBy = nullString(createdBy)
	item.DeletedAt = nullableInt64Ptr(deletedAt)
	return item, nil
}

func scanReservationRows(rows *sql.Rows) ([]ReservationRecord, error) {
	items := []ReservationRecord{}
	for rows.Next() {
		item, err := scanReservationRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanReservationRow(scanner interface{ Scan(dest ...any) error }) (ReservationRecord, error) {
	var item ReservationRecord
	var runID, reason sql.NullString
	var releasedAt sql.NullInt64
	if err := scanner.Scan(&item.ID, &item.TaskID, &runID, &item.NodeID, &item.Status, &item.CPUMilli, &item.MemoryBytes, &item.GPUCount, &item.NPUCount, &reason, &item.ReservedAt, &releasedAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return ReservationRecord{}, err
	}
	item.RunID = nullString(runID)
	item.Reason = nullString(reason)
	item.ReleasedAt = nullableInt64Ptr(releasedAt)
	return item, nil
}

func scanComputeTaskRecord(scanner interface{ Scan(dest ...any) error }) (ComputeTaskRecord, error) {
	var item ComputeTaskRecord
	var nodeID, externalJobID, currentStep, errorCode, errorMessage, createdBy, poolID, queueID sql.NullString
	var queuedAt, scheduledAt, startedAt, finishedAt, deletedAt sql.NullInt64
	if err := scanner.Scan(
		&item.ID, &item.Name, &item.TemplateID, &item.TaskType, &nodeID, &item.Status, &item.Priority, &item.Image, &item.CommandJSON,
		&item.EnvJSON, &item.ParametersJSON, &item.ResourceRequestJSON, &item.ScheduleResultJSON, &item.RunnerType,
		&externalJobID, &item.ProgressPercent, &currentStep, &errorCode, &errorMessage,
		&createdBy, &item.CreatedAt, &item.UpdatedAt, &queuedAt, &scheduledAt, &startedAt, &finishedAt,
		&deletedAt, &poolID, &item.SchedulingMode, &queueID,
	); err != nil {
		return ComputeTaskRecord{}, err
	}
	item.NodeID = nullString(nodeID)
	item.ExternalJobID = nullString(externalJobID)
	item.CurrentStep = nullString(currentStep)
	item.ErrorCode = nullString(errorCode)
	item.ErrorMessage = nullString(errorMessage)
	item.CreatedBy = nullString(createdBy)
	item.QueuedAt = nullableInt64Ptr(queuedAt)
	item.ScheduledAt = nullableInt64Ptr(scheduledAt)
	item.StartedAt = nullableInt64Ptr(startedAt)
	item.FinishedAt = nullableInt64Ptr(finishedAt)
	item.DeletedAt = nullableInt64Ptr(deletedAt)
	item.PoolID = nullString(poolID)
	item.QueueID = nullString(queueID)
	return item, nil
}

func scanComputeTaskRunRecord(scanner interface{ Scan(dest ...any) error }) (ComputeTaskRunRecord, error) {
	var item ComputeTaskRunRecord
	var externalJobID, nodeID, errorCode, errorMessage sql.NullString
	var startedAt, finishedAt sql.NullInt64
	if err := scanner.Scan(
		&item.ID,
		&item.TaskID,
		&item.Attempt,
		&item.Status,
		&item.RunnerType,
		&externalJobID,
		&nodeID,
		&startedAt,
		&finishedAt,
		&item.ResultJSON,
		&errorCode,
		&errorMessage,
		&item.CreatedAt,
	); err != nil {
		return ComputeTaskRunRecord{}, err
	}
	item.ExternalJobID = nullString(externalJobID)
	item.NodeID = nullString(nodeID)
	item.StartedAt = nullableInt64Ptr(startedAt)
	item.FinishedAt = nullableInt64Ptr(finishedAt)
	item.ErrorCode = nullString(errorCode)
	item.ErrorMessage = nullString(errorMessage)
	return item, nil
}

func scanComputeTaskEventRecord(scanner interface{ Scan(dest ...any) error }) (ComputeTaskEventRecord, error) {
	var item ComputeTaskEventRecord
	var runID sql.NullString
	if err := scanner.Scan(
		&item.ID,
		&item.TaskID,
		&runID,
		&item.Severity,
		&item.Reason,
		&item.Message,
		&item.PayloadJSON,
		&item.CreatedAt,
	); err != nil {
		return ComputeTaskEventRecord{}, err
	}
	item.RunID = nullString(runID)
	return item, nil
}

func scanComputeTaskLogRecord(scanner interface{ Scan(dest ...any) error }) (ComputeTaskLogRecord, error) {
	var item ComputeTaskLogRecord
	var runID sql.NullString
	if err := scanner.Scan(
		&item.ID,
		&item.TaskID,
		&runID,
		&item.Source,
		&item.Message,
		&item.CreatedAt,
	); err != nil {
		return ComputeTaskLogRecord{}, err
	}
	item.RunID = nullString(runID)
	return item, nil
}

func nullString(value sql.NullString) string {
	if value.Valid {
		return value.String
	}
	return ""
}

func nullableInt64Ptr(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	result := value.Int64
	return &result
}
