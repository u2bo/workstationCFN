-- name: GetDirectorySettings :one
SELECT
  id,
  enabled,
  login_label,
  default_login_method,
  server_url,
  start_tls_enabled,
  tls_skip_verify,
  bind_dn,
  bind_password_secret,
  user_base_dn,
  user_filter,
  username_attribute,
  display_name_attribute,
  email_attribute,
  group_base_dn,
  group_filter,
  group_name_attribute,
  group_member_attribute,
  default_role_id,
  created_at,
  updated_at
FROM directory_settings
WHERE id = 'default';

-- name: UpsertDirectorySettings :exec
INSERT INTO directory_settings (
  id,
  enabled,
  login_label,
  default_login_method,
  server_url,
  start_tls_enabled,
  tls_skip_verify,
  bind_dn,
  bind_password_secret,
  user_base_dn,
  user_filter,
  username_attribute,
  display_name_attribute,
  email_attribute,
  group_base_dn,
  group_filter,
  group_name_attribute,
  group_member_attribute,
  default_role_id,
  created_at,
  updated_at
) VALUES (
  'default',
  ?,
  ?,
  ?,
  ?,
  ?,
  ?,
  ?,
  ?,
  ?,
  ?,
  ?,
  ?,
  ?,
  ?,
  ?,
  ?,
  ?,
  ?,
  ?,
  ?
)
ON CONFLICT(id) DO UPDATE SET
  enabled = excluded.enabled,
  login_label = excluded.login_label,
  default_login_method = excluded.default_login_method,
  server_url = excluded.server_url,
  start_tls_enabled = excluded.start_tls_enabled,
  tls_skip_verify = excluded.tls_skip_verify,
  bind_dn = excluded.bind_dn,
  bind_password_secret = excluded.bind_password_secret,
  user_base_dn = excluded.user_base_dn,
  user_filter = excluded.user_filter,
  username_attribute = excluded.username_attribute,
  display_name_attribute = excluded.display_name_attribute,
  email_attribute = excluded.email_attribute,
  group_base_dn = excluded.group_base_dn,
  group_filter = excluded.group_filter,
  group_name_attribute = excluded.group_name_attribute,
  group_member_attribute = excluded.group_member_attribute,
  default_role_id = excluded.default_role_id,
  updated_at = excluded.updated_at;

-- name: ListDirectoryRoleMappings :many
SELECT
  id,
  group_match_type,
  group_value,
  role_id,
  priority,
  enabled,
  created_at,
  updated_at
FROM directory_role_mappings
ORDER BY priority ASC, created_at ASC;

-- name: ListEnabledDirectoryRoleMappings :many
SELECT
  id,
  group_match_type,
  group_value,
  role_id,
  priority,
  enabled,
  created_at,
  updated_at
FROM directory_role_mappings
WHERE enabled = 1
ORDER BY priority ASC, created_at ASC;

-- name: GetDirectoryRoleMapping :one
SELECT
  id,
  group_match_type,
  group_value,
  role_id,
  priority,
  enabled,
  created_at,
  updated_at
FROM directory_role_mappings
WHERE id = ?;

-- name: CreateDirectoryRoleMapping :exec
INSERT INTO directory_role_mappings (
  id,
  group_match_type,
  group_value,
  role_id,
  priority,
  enabled,
  created_at,
  updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateDirectoryRoleMapping :exec
UPDATE directory_role_mappings
SET group_match_type = ?,
    group_value = ?,
    role_id = ?,
    priority = ?,
    enabled = ?,
    updated_at = ?
WHERE id = ?;

-- name: DeleteDirectoryRoleMapping :exec
DELETE FROM directory_role_mappings
WHERE id = ?;
