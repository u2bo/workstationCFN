-- name: GetComputeQueue :one
SELECT id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at
FROM compute_queues
WHERE id = ?;

-- name: GetDefaultComputeQueue :one
SELECT id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at
FROM compute_queues
WHERE is_default = 1
LIMIT 1;

-- name: ListComputeQueues :many
SELECT id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at
FROM compute_queues
ORDER BY is_default DESC, priority DESC, updated_at ASC, name ASC;

-- name: ListActiveComputeQueues :many
SELECT id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at
FROM compute_queues
WHERE status = 'active'
ORDER BY priority DESC, updated_at ASC, name ASC;

-- name: ListComputeQueuesForScheduling :many
SELECT id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at
FROM compute_queues
ORDER BY priority DESC, updated_at ASC, name ASC;

-- name: CreateComputeQueue :exec
INSERT INTO compute_queues (
  id, name, description, status, priority, max_active_tasks, compute_pool_id, is_default, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateComputeQueue :exec
UPDATE compute_queues
SET name = ?,
    description = ?,
    status = ?,
    priority = ?,
    max_active_tasks = ?,
    compute_pool_id = ?,
    updated_at = ?
WHERE id = ?;

-- name: DeleteComputeQueue :exec
DELETE FROM compute_queues
WHERE id = ? AND is_default = 0;

-- name: CountComputeTasksByQueue :one
SELECT COUNT(*) AS count
FROM compute_tasks
WHERE deleted_at IS NULL AND queue_id = ?;

-- name: CountActiveComputeTasksByQueue :one
SELECT COUNT(*) AS count
FROM compute_tasks
WHERE deleted_at IS NULL
  AND queue_id = ?
  AND status IN ('scheduling', 'pulling', 'running');

-- name: ComputeQueueTaskStatusSummary :many
SELECT status, COUNT(*) AS count
FROM compute_tasks
WHERE deleted_at IS NULL AND queue_id = ?
GROUP BY status;

-- name: ComputeQueueWaitingReasonSummary :many
SELECT COALESCE(error_code, 'UNKNOWN') AS reason, COUNT(*) AS count
FROM compute_tasks
WHERE deleted_at IS NULL
  AND queue_id = ?
  AND status = 'queued'
  AND error_code IS NOT NULL
GROUP BY COALESCE(error_code, 'UNKNOWN');

-- name: ListComputeTasksByQueueAndStatus :many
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
LIMIT ?;

-- name: ListActiveComputeTasksByQueue :many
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
LIMIT ?;

-- name: ListActiveComputeReservationsForQueue :many
SELECT r.id, r.task_id, r.run_id, r.node_id, r.status, r.cpu_milli, r.memory_bytes, r.gpu_count, r.npu_count,
       r.reason, r.reserved_at, r.released_at, r.created_at, r.updated_at
FROM compute_task_reservations r
JOIN compute_tasks t ON t.id = r.task_id
WHERE t.queue_id = ? AND t.deleted_at IS NULL AND r.status = 'active'
ORDER BY r.reserved_at ASC;
