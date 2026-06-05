-- name: ListComputeQuotaPolicies :many
SELECT id, name, description, subject_type, subject_id, scope_type, queue_id, pool_id,
       max_active_tasks, max_queued_tasks, max_gpu_count, max_npu_count, max_cpu_milli, max_memory_bytes,
       status, created_by, created_at, updated_at, deleted_at
FROM compute_quota_policies
WHERE deleted_at IS NULL
ORDER BY updated_at DESC, created_at DESC;

-- name: GetComputeQuotaPolicy :one
SELECT id, name, description, subject_type, subject_id, scope_type, queue_id, pool_id,
       max_active_tasks, max_queued_tasks, max_gpu_count, max_npu_count, max_cpu_milli, max_memory_bytes,
       status, created_by, created_at, updated_at, deleted_at
FROM compute_quota_policies
WHERE id = ? AND deleted_at IS NULL;

-- name: ListActiveComputeQuotaPoliciesForUser :many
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
ORDER BY CASE scope_type WHEN 'global' THEN 0 WHEN 'queue' THEN 1 ELSE 2 END, updated_at DESC;

-- name: CreateComputeQuotaPolicy :exec
INSERT INTO compute_quota_policies (
  id, name, description, subject_type, subject_id, scope_type, queue_id, pool_id,
  max_active_tasks, max_queued_tasks, max_gpu_count, max_npu_count, max_cpu_milli, max_memory_bytes,
  status, created_by, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateComputeQuotaPolicy :exec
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
WHERE id = ? AND deleted_at IS NULL;

-- name: SoftDeleteComputeQuotaPolicy :exec
UPDATE compute_quota_policies
SET deleted_at = ?, updated_at = ?
WHERE id = ? AND deleted_at IS NULL;

-- name: CountQueuedComputeTasksByUserScope :one
SELECT COUNT(*) AS count
FROM compute_tasks
WHERE deleted_at IS NULL
  AND status = 'queued'
  AND created_by = ?
  AND (? = '' OR queue_id = ?)
  AND (? = '' OR pool_id = ?);

-- name: SumActiveComputeReservationsByUserScope :one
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
  AND (? = '' OR t.pool_id = ?);

-- name: ListQuotaBlockedComputeTasks :many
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
LIMIT ?;
