-- name: ListRoles :many
SELECT id, code, name, description, is_builtin, status, permission_version, created_at, updated_at
FROM roles
ORDER BY is_builtin DESC, code ASC;

-- name: GetRole :one
SELECT id, code, name, description, is_builtin, status, permission_version, created_at, updated_at
FROM roles
WHERE id = ?;

-- name: GetRoleByCode :one
SELECT id, code, name, description, is_builtin, status, permission_version, created_at, updated_at
FROM roles
WHERE code = ?;

-- name: ListRolePermissions :many
SELECT role_id, permission_code, created_at
FROM role_permissions
WHERE role_id = ?
ORDER BY permission_code ASC;

-- name: CreateRole :exec
INSERT INTO roles (id, code, name, description, is_builtin, status, permission_version, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: DeleteRolePermissions :exec
DELETE FROM role_permissions
WHERE role_id = ?;

-- name: InsertRolePermission :exec
INSERT INTO role_permissions (role_id, permission_code, created_at)
VALUES (?, ?, ?);

-- name: ListUsers :many
SELECT id, username, password_hash, role, display_name, description, role_id, is_system, status, token_version, password_changed_at, created_at, updated_at, last_login_at
FROM users
ORDER BY created_at DESC;

-- name: GetUser :one
SELECT id, username, password_hash, role, display_name, description, role_id, is_system, status, token_version, password_changed_at, created_at, updated_at, last_login_at
FROM users
WHERE id = ?;

-- name: CountUsersByRoleIDAndStatus :one
SELECT COUNT(*) AS count
FROM users
WHERE role_id = ? AND status = ?;

-- name: ListUsersByRoleID :many
SELECT id, username, password_hash, role, display_name, description, role_id, is_system, status, token_version, password_changed_at, created_at, updated_at, last_login_at
FROM users
WHERE role_id = ?
ORDER BY created_at DESC;
