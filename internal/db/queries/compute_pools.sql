-- name: GetComputePool :one
SELECT id, name, description, pool_type, status, max_active_tasks, labels_json,
       schedulable, maintenance_enabled, maintenance_starts_at, maintenance_ends_at,
       allowed_task_types_json, default_queue_id, admission_rules_json, resource_mapping_json,
       created_by, created_at, updated_at
FROM compute_pools
WHERE id = ?;

-- name: ListComputePools :many
SELECT id, name, description, pool_type, status, max_active_tasks, labels_json,
       schedulable, maintenance_enabled, maintenance_starts_at, maintenance_ends_at,
       allowed_task_types_json, default_queue_id, admission_rules_json, resource_mapping_json,
       created_by, created_at, updated_at
FROM compute_pools
ORDER BY created_at ASC, name ASC;

-- name: CreateComputePool :exec
INSERT INTO compute_pools (
  id, name, description, pool_type, status, max_active_tasks, labels_json,
  schedulable, maintenance_enabled, maintenance_starts_at, maintenance_ends_at,
  allowed_task_types_json, default_queue_id, admission_rules_json, resource_mapping_json,
  created_by, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateComputePool :exec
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
WHERE id = ?;

-- name: DeleteComputePool :exec
DELETE FROM compute_pools
WHERE id = ?;

-- name: ListComputePoolNodes :many
SELECT n.id, n.name, n.hostname, n.ip, n.os, n.os_version, n.arch, n.node_type, n.node_role, n.status, n.labels_json,
       n.k8s_node_name, n.k8s_ready, n.agent_version, n.agent_online, n.agent_token_hash,
       n.last_heartbeat_at, n.joined_at, n.scheduling_state, n.isolation_reason, n.isolated_at,
       n.isolated_by, n.created_at, n.updated_at
FROM compute_pool_nodes cpn
JOIN nodes n ON n.id = cpn.node_id
WHERE cpn.pool_id = ?
ORDER BY n.name ASC;

-- name: GetComputePoolForNode :one
SELECT cp.id, cp.name, cp.description, cp.pool_type, cp.status, cp.max_active_tasks, cp.labels_json,
       cp.schedulable, cp.maintenance_enabled, cp.maintenance_starts_at, cp.maintenance_ends_at,
       cp.allowed_task_types_json, cp.default_queue_id, cp.admission_rules_json, cp.resource_mapping_json,
       cp.created_by, cp.created_at, cp.updated_at
FROM compute_pool_nodes cpn
JOIN compute_pools cp ON cp.id = cpn.pool_id
WHERE cpn.node_id = ?;

-- name: CountComputePoolNodes :one
SELECT COUNT(*) FROM compute_pool_nodes WHERE pool_id = ?;

-- name: UpsertComputePoolNode :exec
INSERT INTO compute_pool_nodes (pool_id, node_id, created_at)
VALUES (?, ?, ?)
ON CONFLICT(node_id) DO UPDATE SET pool_id = excluded.pool_id, created_at = excluded.created_at;

-- name: RemoveComputePoolNode :exec
DELETE FROM compute_pool_nodes
WHERE pool_id = ? AND node_id = ?;

-- name: RemoveAllComputePoolNodes :exec
DELETE FROM compute_pool_nodes
WHERE pool_id = ?;
