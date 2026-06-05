-- name: ListNodes :many
SELECT id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json,
       k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash,
       last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at,
       isolated_by, created_at, updated_at
FROM nodes
ORDER BY created_at DESC;

-- name: GetNode :one
SELECT id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json,
       k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash,
       last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at,
       isolated_by, created_at, updated_at
FROM nodes
WHERE id = ?;

-- name: CreateNode :exec
INSERT INTO nodes (
  id, name, hostname, ip, os, os_version, arch, node_type, node_role, status, labels_json,
  k8s_node_name, k8s_ready, agent_version, agent_online, agent_token_hash,
  last_heartbeat_at, joined_at, scheduling_state, isolation_reason, isolated_at,
  isolated_by, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateNodeLabels :exec
UPDATE nodes
SET labels_json = ?, updated_at = ?
WHERE id = ?;

-- name: DeleteNode :exec
DELETE FROM nodes
WHERE id = ?;

-- name: InsertRegistrationToken :exec
INSERT INTO agent_registration_tokens (id, token_hash, name, expires_at, max_uses, created_by, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: GetRegistrationTokenByHash :one
SELECT id, token_hash, name, expires_at, used_count, max_uses, created_by, created_at, revoked_at
FROM agent_registration_tokens
WHERE token_hash = ?;

-- name: ConsumeRegistrationToken :exec
UPDATE agent_registration_tokens
SET used_count = used_count + 1
WHERE id = ?;
