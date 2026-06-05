-- name: ListServiceInstances :many
SELECT id, name, template_id, template_type, node_id, status, desired_status, image,
       version, ports_json, volumes_json, env_json, parameters_json, access_url,
       namespace, workload_kind, workload_name, service_name, health_status,
       last_error, created_by, created_at, updated_at, deleted_at, pool_id, scheduling_mode
FROM service_instances
WHERE deleted_at IS NULL
ORDER BY created_at DESC;

-- name: GetServiceInstance :one
SELECT id, name, template_id, template_type, node_id, status, desired_status, image,
       version, ports_json, volumes_json, env_json, parameters_json, access_url,
       namespace, workload_kind, workload_name, service_name, health_status,
       last_error, created_by, created_at, updated_at, deleted_at, pool_id, scheduling_mode
FROM service_instances
WHERE id = ? AND deleted_at IS NULL;

-- name: InsertDeployTask :exec
INSERT INTO deploy_tasks (id, type, target_type, target_id, status, progress_percent, current_step, request_json, created_by, created_at, started_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListDeployTasks :many
SELECT id, type, target_type, target_id, status, progress_percent, current_step,
       request_json, result_json, error_code, error_message, created_by,
       created_at, started_at, finished_at
FROM deploy_tasks
ORDER BY created_at DESC
LIMIT ?;

-- name: GetDeployTask :one
SELECT id, type, target_type, target_id, status, progress_percent, current_step,
       request_json, result_json, error_code, error_message, created_by,
       created_at, started_at, finished_at
FROM deploy_tasks
WHERE id = ?;
