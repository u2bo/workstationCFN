-- name: CountUsers :one
SELECT COUNT(*) AS count
FROM users;

-- name: GetUserByUsername :one
SELECT
  users.id,
  users.username,
  users.password_hash,
  users.role,
  users.display_name,
  users.description,
  users.role_id,
  users.is_system,
  users.status,
  users.token_version,
  users.password_changed_at,
  users.created_at,
  users.updated_at,
  users.last_login_at,
  users.source,
  users.external_id,
  users.external_dn,
  users.external_username,
  users.email,
  users.last_directory_login_at,
  roles.code AS role_code,
  roles.permission_version AS role_permission_version,
  roles.status AS role_status
FROM users
LEFT JOIN roles ON roles.id = users.role_id
WHERE users.username = ?;

-- name: GetUserByExternalIdentity :one
SELECT
  users.id,
  users.username,
  users.password_hash,
  users.role,
  users.display_name,
  users.description,
  users.role_id,
  users.is_system,
  users.status,
  users.token_version,
  users.password_changed_at,
  users.created_at,
  users.updated_at,
  users.last_login_at,
  users.source,
  users.external_id,
  users.external_dn,
  users.external_username,
  users.email,
  users.last_directory_login_at,
  roles.code AS role_code,
  roles.permission_version AS role_permission_version,
  roles.status AS role_status
FROM users
LEFT JOIN roles ON roles.id = users.role_id
WHERE users.source = 'ldap'
  AND users.external_id = ?;

-- name: CreateUser :exec
INSERT INTO users (
  id,
  username,
  password_hash,
  role,
  display_name,
  description,
  role_id,
  is_system,
  status,
  token_version,
  password_changed_at,
  created_at,
  updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: CreateDirectoryUser :exec
INSERT INTO users (
  id,
  username,
  password_hash,
  role,
  display_name,
  description,
  role_id,
  is_system,
  status,
  token_version,
  password_changed_at,
  created_at,
  updated_at,
  last_login_at,
  source,
  external_id,
  external_dn,
  external_username,
  email,
  last_directory_login_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'ldap', ?, ?, ?, ?, ?);

-- name: UpdateDirectoryUserFromLogin :exec
UPDATE users
SET username = ?,
    display_name = ?,
    role = ?,
    role_id = ?,
    external_dn = ?,
    external_username = ?,
    email = ?,
    last_login_at = ?,
    last_directory_login_at = ?,
    updated_at = ?
WHERE source = 'ldap'
  AND external_id = ?;

-- name: CreateSession :exec
INSERT INTO sessions (
  id,
  user_id,
  token_hash,
  expires_at,
  created_at,
  last_used_at,
  user_agent,
  ip_address
) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetUserBySessionTokenHash :one
SELECT users.id, users.username, users.role, users.created_at, users.updated_at, users.last_login_at
FROM sessions
JOIN users ON users.id = sessions.user_id
WHERE sessions.token_hash = ?
  AND sessions.expires_at > ?
  AND sessions.revoked_at IS NULL;

-- name: GetSessionByID :one
SELECT id, user_id, token_hash, expires_at, created_at, revoked_at, last_used_at, user_agent, ip_address
FROM sessions
WHERE id = ?;

-- name: GetSessionByTokenHash :one
SELECT id, user_id, token_hash, expires_at, created_at, revoked_at, last_used_at, user_agent, ip_address
FROM sessions
WHERE token_hash = ?
  AND expires_at > ?
  AND revoked_at IS NULL;

-- name: RotateSessionToken :exec
UPDATE sessions
SET token_hash = ?,
    expires_at = ?,
    last_used_at = ?,
    user_agent = ?,
    ip_address = ?,
    revoked_at = NULL
WHERE id = ?;

-- name: RevokeSessionByID :exec
UPDATE sessions
SET revoked_at = ?
WHERE id = ?;

-- name: RevokeAllSessionsByUserID :exec
UPDATE sessions
SET revoked_at = ?
WHERE user_id = ?
  AND revoked_at IS NULL;

-- name: UpdateUserLastLogin :exec
UPDATE users
SET last_login_at = ?, updated_at = ?
WHERE id = ?;
