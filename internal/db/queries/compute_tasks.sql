-- name: ListComputeTaskTemplates :many
SELECT id, name, type, version, description, default_image, parameters_schema_json,
       default_values_json, resource_requirements_json, enabled, created_at, updated_at
FROM compute_task_templates
WHERE enabled = 1
ORDER BY id ASC;

-- name: GetComputeTaskTemplate :one
SELECT id, name, type, version, description, default_image, parameters_schema_json,
       default_values_json, resource_requirements_json, enabled, created_at, updated_at
FROM compute_task_templates
WHERE id = ? AND enabled = 1;

-- name: CreateComputeTask :exec
INSERT INTO compute_tasks (
  id, name, template_id, task_type, node_id, status, priority, image,
  command_json, env_json, parameters_json, resource_request_json, schedule_result_json,
  runner_type, external_job_id, progress_percent, current_step, error_code, error_message,
  created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
  pool_id, scheduling_mode, queue_id
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListComputeTasks :many
SELECT id, name, template_id, task_type, node_id, status, priority, image, command_json,
       env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
       external_job_id, progress_percent, current_step, error_code, error_message,
       created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
       deleted_at, pool_id, scheduling_mode, queue_id
FROM compute_tasks
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT ? OFFSET ?;

-- name: ListRefreshableComputeTasks :many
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
LIMIT ?;

-- name: ListQueuedComputeTasks :many
SELECT id, name, template_id, task_type, node_id, status, priority, image, command_json,
       env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
       external_job_id, progress_percent, current_step, error_code, error_message,
       created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
       deleted_at, pool_id, scheduling_mode, queue_id
FROM compute_tasks
WHERE deleted_at IS NULL
  AND runner_type = ?
  AND status = 'queued'
ORDER BY priority DESC, queued_at ASC, created_at ASC
LIMIT ?;

-- name: ListQueuedComputeTasksForQueue :many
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
LIMIT ?;

-- name: CountQueuedComputeTasksBefore :one
SELECT COUNT(*) AS count
FROM compute_tasks
WHERE deleted_at IS NULL
  AND status = 'queued'
  AND (
    priority > ?
    OR (priority = ? AND COALESCE(queued_at, created_at) < ?)
    OR (priority = ? AND COALESCE(queued_at, created_at) = ? AND id < ?)
  );

-- name: CountQueuedComputeTasksBeforeInQueue :one
SELECT COUNT(*) AS count
FROM compute_tasks
WHERE deleted_at IS NULL
  AND status = 'queued'
  AND queue_id = ?
  AND (
    priority > ?
    OR (priority = ? AND COALESCE(queued_at, created_at) < ?)
    OR (priority = ? AND COALESCE(queued_at, created_at) = ? AND id < ?)
  );

-- name: CountComputeTasks :one
SELECT COUNT(*) AS count
FROM compute_tasks
WHERE deleted_at IS NULL;

-- name: CountActiveComputeTasks :one
SELECT COUNT(*) AS count
FROM compute_tasks
WHERE deleted_at IS NULL
  AND status IN ('scheduling', 'pulling', 'running');

-- name: CountActiveComputeTasksByNode :one
SELECT COUNT(*) AS count
FROM compute_tasks
WHERE deleted_at IS NULL
  AND node_id = ?
  AND status IN ('scheduling', 'pulling', 'running');

-- name: GetComputeTask :one
SELECT id, name, template_id, task_type, node_id, status, priority, image, command_json,
       env_json, parameters_json, resource_request_json, schedule_result_json, runner_type,
       external_job_id, progress_percent, current_step, error_code, error_message,
       created_by, created_at, updated_at, queued_at, scheduled_at, started_at, finished_at,
       deleted_at, pool_id, scheduling_mode, queue_id
FROM compute_tasks
WHERE id = ? AND deleted_at IS NULL;

-- name: UpdateComputeTaskPriority :exec
UPDATE compute_tasks
SET priority = ?, updated_at = ?
WHERE id = ? AND deleted_at IS NULL AND status = 'queued';

-- name: UpdateComputeTaskState :exec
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
WHERE id = ?;

-- name: UpdateComputeTaskParametersForRetry :exec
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
WHERE id = ? AND deleted_at IS NULL;

-- name: SoftDeleteComputeTask :exec
UPDATE compute_tasks
SET deleted_at = ?, updated_at = ?
WHERE id = ? AND deleted_at IS NULL;

-- name: CreateComputeTaskRun :exec
INSERT INTO compute_task_runs (
  id, task_id, attempt, status, runner_type, external_job_id, node_id,
  started_at, finished_at, result_json, error_code, error_message, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: CompleteComputeTaskRun :exec
UPDATE compute_task_runs
SET status = ?, external_job_id = ?, finished_at = ?, result_json = ?, error_code = ?, error_message = ?
WHERE id = ?;

-- name: CountComputeTaskRuns :one
SELECT COUNT(*) AS count
FROM compute_task_runs
WHERE task_id = ?;

-- name: ListComputeTaskRuns :many
SELECT id, task_id, attempt, status, runner_type, external_job_id, node_id,
       started_at, finished_at, result_json, error_code, error_message, created_at
FROM compute_task_runs
WHERE task_id = ?
ORDER BY attempt DESC;

-- name: InsertComputeTaskEvent :exec
INSERT INTO compute_task_events (id, task_id, run_id, severity, reason, message, payload_json, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListComputeTaskEvents :many
SELECT id, task_id, run_id, severity, reason, message, payload_json, created_at
FROM compute_task_events
WHERE task_id = ?
ORDER BY created_at ASC;

-- name: InsertComputeTaskLog :exec
INSERT INTO compute_task_logs (id, task_id, run_id, source, message, created_at)
VALUES (?, ?, ?, ?, ?, ?);

-- name: ListComputeTaskLogs :many
SELECT id, task_id, run_id, source, message, created_at
FROM compute_task_logs
WHERE task_id = ?
ORDER BY created_at DESC
LIMIT ?;

-- name: CreateComputeTaskReservation :exec
INSERT INTO compute_task_reservations (
  id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count,
  reason, reserved_at, released_at, created_at, updated_at
) VALUES (?, ?, ?, ?, 'active', ?, ?, ?, ?, ?, ?, NULL, ?, ?);

-- name: BindComputeTaskReservationRun :exec
UPDATE compute_task_reservations
SET run_id = ?, updated_at = ?
WHERE id = ? AND status = 'active';

-- name: GetActiveComputeTaskReservation :one
SELECT id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count,
       reason, reserved_at, released_at, created_at, updated_at
FROM compute_task_reservations
WHERE task_id = ? AND status = 'active'
LIMIT 1;

-- name: ListComputeTaskReservations :many
SELECT id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count,
       reason, reserved_at, released_at, created_at, updated_at
FROM compute_task_reservations
WHERE task_id = ?
ORDER BY created_at DESC;

-- name: ListActiveComputeReservations :many
SELECT id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count,
       reason, reserved_at, released_at, created_at, updated_at
FROM compute_task_reservations
WHERE status = 'active'
ORDER BY reserved_at ASC;

-- name: ListActiveComputeReservationsForNode :many
SELECT id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count,
       reason, reserved_at, released_at, created_at, updated_at
FROM compute_task_reservations
WHERE node_id = ? AND status = 'active'
ORDER BY reserved_at ASC;

-- name: ListRecentReleasedComputeReservations :many
SELECT id, task_id, run_id, node_id, status, cpu_milli, memory_bytes, gpu_count, npu_count,
       reason, reserved_at, released_at, created_at, updated_at
FROM compute_task_reservations
WHERE status = 'released'
ORDER BY COALESCE(released_at, updated_at) DESC
LIMIT ?;

-- name: SumActiveComputeReservationsByNode :one
SELECT
  COALESCE(SUM(cpu_milli), 0) AS cpu_milli,
  COALESCE(SUM(memory_bytes), 0) AS memory_bytes,
  COALESCE(SUM(gpu_count), 0) AS gpu_count,
  COALESCE(SUM(npu_count), 0) AS npu_count
FROM compute_task_reservations
WHERE node_id = ? AND status = 'active';

-- name: ReleaseComputeTaskReservationsForTask :exec
UPDATE compute_task_reservations
SET status = 'released',
    reason = ?,
    released_at = ?,
    updated_at = ?
WHERE task_id = ? AND status = 'active';

-- name: ReleaseTerminalComputeTaskReservations :exec
UPDATE compute_task_reservations
SET status = 'released',
    reason = 'terminal task',
    released_at = ?,
    updated_at = ?
WHERE status = 'active'
  AND task_id IN (
    SELECT id FROM compute_tasks
    WHERE status IN ('succeeded', 'failed', 'canceled') OR deleted_at IS NOT NULL
  );

-- name: ListTimedOutQueuedComputeTasks :many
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
LIMIT ?;

-- name: ListTimedOutSchedulingComputeTasks :many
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
LIMIT ?;

-- name: ListTimedOutRunningComputeTasks :many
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
LIMIT ?;

-- name: ReleaseOrphanComputeTaskReservations :exec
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
  );
