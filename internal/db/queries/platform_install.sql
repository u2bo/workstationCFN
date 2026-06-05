-- name: GetPlatformInstallation :one
SELECT id, status, initialized_at, initialized_by, install_mode, admin_user_id,
       last_preflight_status, last_preflight_at, created_at, updated_at
FROM platform_installation
WHERE id = ?;

-- name: UpsertPlatformInstallation :exec
INSERT INTO platform_installation (
  id, status, initialized_at, initialized_by, install_mode, admin_user_id,
  last_preflight_status, last_preflight_at, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  status = excluded.status,
  initialized_at = excluded.initialized_at,
  initialized_by = excluded.initialized_by,
  install_mode = excluded.install_mode,
  admin_user_id = excluded.admin_user_id,
  last_preflight_status = excluded.last_preflight_status,
  last_preflight_at = excluded.last_preflight_at,
  updated_at = excluded.updated_at;

-- name: ListPlatformServerConfig :many
SELECT key, value, pending_value, value_type, scope, editable, requires_restart,
       description, updated_at, updated_by
FROM platform_server_config
ORDER BY scope, key;

-- name: GetPlatformServerConfig :one
SELECT key, value, pending_value, value_type, scope, editable, requires_restart,
       description, updated_at, updated_by
FROM platform_server_config
WHERE key = ?;

-- name: UpsertPlatformServerConfig :exec
INSERT INTO platform_server_config (
  key, value, pending_value, value_type, scope, editable, requires_restart,
  description, updated_at, updated_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(key) DO UPDATE SET
  value = excluded.value,
  pending_value = excluded.pending_value,
  value_type = excluded.value_type,
  scope = excluded.scope,
  editable = excluded.editable,
  requires_restart = excluded.requires_restart,
  description = excluded.description,
  updated_at = excluded.updated_at,
  updated_by = excluded.updated_by;

-- name: InsertPlatformPreflightReport :exec
INSERT INTO platform_preflight_reports (
  id, trigger, status, summary, checks_json, config_snapshot_json, created_at, created_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListPlatformPreflightReports :many
SELECT id, trigger, status, summary, checks_json, config_snapshot_json, created_at, created_by
FROM platform_preflight_reports
ORDER BY created_at DESC
LIMIT ? OFFSET ?;
