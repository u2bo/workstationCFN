package iam

import (
	"context"
	"database/sql"
)

type UserRecord struct {
	ID                   string
	Username             string
	PasswordHash         string
	Role                 string
	DisplayName          string
	Description          string
	RoleID               string
	IsSystem             bool
	Status               string
	TokenVersion         int64
	PasswordChangedAt    *int64
	CreatedAt            int64
	UpdatedAt            int64
	LastLoginAt          *int64
	Source               string
	ExternalID           string
	ExternalDN           string
	ExternalUsername     string
	Email                string
	LastDirectoryLoginAt int64
}

type UserSummaryRecord struct {
	ID          string
	Username    string
	DisplayName string
	Status      string
}

type RoleRecord struct {
	ID                string
	Code              string
	Name              string
	Description       string
	IsBuiltin         bool
	Status            string
	PermissionVersion int64
	CreatedAt         int64
	UpdatedAt         int64
}

type RolePermissionRecord struct {
	RoleID         string
	PermissionCode string
	CreatedAt      int64
}

type SessionRecord struct {
	ID         string
	UserID     string
	TokenHash  string
	ExpiresAt  int64
	CreatedAt  int64
	RevokedAt  *int64
	LastUsedAt *int64
	UserAgent  string
	IPAddress  string
}

type LoginUserRecord struct {
	UserRecord
	RoleCode              string
	RolePermissionVersion *int64
	RoleStatus            string
}

type ManagedUserRecord struct {
	User        UserRecord
	Role        *RoleRecord
	Permissions []string
}

type ManagedRoleRecord struct {
	Role        RoleRecord
	Permissions []string
}

func CountUsers(ctx context.Context, sqlDB *sql.DB) (int64, error) {
	var count int64
	err := sqlDB.QueryRowContext(ctx, `SELECT COUNT(*) AS count FROM users`).Scan(&count)
	return count, err
}

func GetUserSummary(sqlDB *sql.DB, userID string) (UserSummaryRecord, error) {
	var item UserSummaryRecord
	var displayName sql.NullString
	err := sqlDB.QueryRow(`
SELECT id, username, display_name, status
FROM users
WHERE id = ?
`, userID).Scan(&item.ID, &item.Username, &displayName, &item.Status)
	if err != nil {
		return UserSummaryRecord{}, err
	}
	item.DisplayName = nullString(displayName)
	return item, nil
}

func GetUser(ctx context.Context, sqlDB *sql.DB, userID string) (UserRecord, error) {
	row := sqlDB.QueryRowContext(ctx, `
SELECT id, username, password_hash, role, display_name, description, role_id, is_system,
       status, token_version, password_changed_at, created_at, updated_at, last_login_at,
       source, external_id, external_dn, external_username, email, last_directory_login_at
FROM users
WHERE id = ?
`, userID)
	return scanUserRecord(row)
}

func GetUserByUsername(ctx context.Context, sqlDB *sql.DB, username string) (LoginUserRecord, error) {
	var item LoginUserRecord
	var displayName, description, roleID, roleCode, roleStatus sql.NullString
	var passwordChangedAt, lastLoginAt, rolePermissionVersion sql.NullInt64
	var isSystem int64
	err := sqlDB.QueryRowContext(ctx, `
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
WHERE users.username = ?
`, username).Scan(
		&item.ID,
		&item.Username,
		&item.PasswordHash,
		&item.Role,
		&displayName,
		&description,
		&roleID,
		&isSystem,
		&item.Status,
		&item.TokenVersion,
		&passwordChangedAt,
		&item.CreatedAt,
		&item.UpdatedAt,
		&lastLoginAt,
		&item.Source,
		&item.ExternalID,
		&item.ExternalDN,
		&item.ExternalUsername,
		&item.Email,
		&item.LastDirectoryLoginAt,
		&roleCode,
		&rolePermissionVersion,
		&roleStatus,
	)
	if err != nil {
		return LoginUserRecord{}, err
	}
	item.DisplayName = nullString(displayName)
	item.Description = nullString(description)
	item.RoleID = nullString(roleID)
	item.IsSystem = isSystem == 1
	item.PasswordChangedAt = nullableInt64Ptr(passwordChangedAt)
	item.LastLoginAt = nullableInt64Ptr(lastLoginAt)
	item.RoleCode = nullString(roleCode)
	item.RolePermissionVersion = nullableInt64Ptr(rolePermissionVersion)
	item.RoleStatus = nullString(roleStatus)
	return item, nil
}

func ListUsers(ctx context.Context, sqlDB *sql.DB) ([]UserRecord, error) {
	rows, err := sqlDB.QueryContext(ctx, `
SELECT id, username, password_hash, role, display_name, description, role_id, is_system,
       status, token_version, password_changed_at, created_at, updated_at, last_login_at,
       source, external_id, external_dn, external_username, email, last_directory_login_at
FROM users
ORDER BY created_at DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []UserRecord{}
	for rows.Next() {
		item, err := scanUserRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func ListUsersByRoleID(ctx context.Context, sqlDB *sql.DB, roleID string) ([]UserRecord, error) {
	rows, err := sqlDB.QueryContext(ctx, `
SELECT id, username, password_hash, role, display_name, description, role_id, is_system,
       status, token_version, password_changed_at, created_at, updated_at, last_login_at,
       source, external_id, external_dn, external_username, email, last_directory_login_at
FROM users
WHERE role_id = ?
ORDER BY created_at DESC
`, sqlNullableString(roleID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []UserRecord{}
	for rows.Next() {
		item, err := scanUserRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func CountUsersByRoleIDAndStatus(ctx context.Context, sqlDB *sql.DB, roleID, status string) (int64, error) {
	var count int64
	err := sqlDB.QueryRowContext(ctx, `
SELECT COUNT(*) AS count
FROM users
WHERE role_id = ? AND status = ?
`, sqlNullableString(roleID), status).Scan(&count)
	return count, err
}

func GetRole(ctx context.Context, sqlDB *sql.DB, roleID string) (RoleRecord, error) {
	row := sqlDB.QueryRowContext(ctx, `
SELECT id, code, name, description, is_builtin, status, permission_version, created_at, updated_at
FROM roles
WHERE id = ?
`, roleID)
	return scanRoleRecord(row)
}

func ListRoles(ctx context.Context, sqlDB *sql.DB) ([]RoleRecord, error) {
	rows, err := sqlDB.QueryContext(ctx, `
SELECT id, code, name, description, is_builtin, status, permission_version, created_at, updated_at
FROM roles
ORDER BY is_builtin DESC, code ASC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []RoleRecord{}
	for rows.Next() {
		item, err := scanRoleRecord(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func ListRolePermissions(ctx context.Context, sqlDB *sql.DB, roleID string) ([]RolePermissionRecord, error) {
	rows, err := sqlDB.QueryContext(ctx, `
SELECT role_id, permission_code, created_at
FROM role_permissions
WHERE role_id = ?
ORDER BY permission_code ASC
`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []RolePermissionRecord{}
	for rows.Next() {
		var item RolePermissionRecord
		if err := rows.Scan(&item.RoleID, &item.PermissionCode, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func ManagedUserByID(ctx context.Context, sqlDB *sql.DB, userID string) (ManagedUserRecord, error) {
	user, err := GetUser(ctx, sqlDB, userID)
	if err != nil {
		return ManagedUserRecord{}, err
	}
	record := ManagedUserRecord{User: user, Permissions: []string{}}
	if user.RoleID == "" {
		return record, nil
	}
	role, err := GetRole(ctx, sqlDB, user.RoleID)
	if err != nil {
		return ManagedUserRecord{}, err
	}
	perms, err := ListRolePermissions(ctx, sqlDB, role.ID)
	if err != nil {
		return ManagedUserRecord{}, err
	}
	record.Role = &role
	record.Permissions = permissionCodes(perms)
	return record, nil
}

func ManagedRoleByID(ctx context.Context, sqlDB *sql.DB, roleID string) (ManagedRoleRecord, error) {
	role, err := GetRole(ctx, sqlDB, roleID)
	if err != nil {
		return ManagedRoleRecord{}, err
	}
	perms, err := ListRolePermissions(ctx, sqlDB, roleID)
	if err != nil {
		return ManagedRoleRecord{}, err
	}
	return ManagedRoleRecord{Role: role, Permissions: permissionCodes(perms)}, nil
}

func GetSessionByID(ctx context.Context, sqlDB *sql.DB, sessionID string) (SessionRecord, error) {
	row := sqlDB.QueryRowContext(ctx, `
SELECT id, user_id, token_hash, expires_at, created_at, revoked_at, last_used_at, user_agent, ip_address
FROM sessions
WHERE id = ?
`, sessionID)
	return scanSessionRecord(row)
}

func GetSessionByTokenHash(ctx context.Context, sqlDB *sql.DB, tokenHash string, nowMillis int64) (SessionRecord, error) {
	row := sqlDB.QueryRowContext(ctx, `
SELECT id, user_id, token_hash, expires_at, created_at, revoked_at, last_used_at, user_agent, ip_address
FROM sessions
WHERE token_hash = ?
  AND expires_at > ?
  AND revoked_at IS NULL
`, tokenHash, nowMillis)
	return scanSessionRecord(row)
}

func scanUserRecord(scanner interface{ Scan(dest ...any) error }) (UserRecord, error) {
	var item UserRecord
	var displayName, description, roleID sql.NullString
	var passwordChangedAt, lastLoginAt sql.NullInt64
	var isSystem int64
	if err := scanner.Scan(
		&item.ID,
		&item.Username,
		&item.PasswordHash,
		&item.Role,
		&displayName,
		&description,
		&roleID,
		&isSystem,
		&item.Status,
		&item.TokenVersion,
		&passwordChangedAt,
		&item.CreatedAt,
		&item.UpdatedAt,
		&lastLoginAt,
		&item.Source,
		&item.ExternalID,
		&item.ExternalDN,
		&item.ExternalUsername,
		&item.Email,
		&item.LastDirectoryLoginAt,
	); err != nil {
		return UserRecord{}, err
	}
	item.DisplayName = nullString(displayName)
	item.Description = nullString(description)
	item.RoleID = nullString(roleID)
	item.IsSystem = isSystem == 1
	item.PasswordChangedAt = nullableInt64Ptr(passwordChangedAt)
	item.LastLoginAt = nullableInt64Ptr(lastLoginAt)
	if item.Source == "" {
		item.Source = "local"
	}
	return item, nil
}

func scanRoleRecord(scanner interface{ Scan(dest ...any) error }) (RoleRecord, error) {
	var item RoleRecord
	var description sql.NullString
	var isBuiltin int64
	if err := scanner.Scan(&item.ID, &item.Code, &item.Name, &description, &isBuiltin, &item.Status, &item.PermissionVersion, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return RoleRecord{}, err
	}
	item.Description = nullString(description)
	item.IsBuiltin = isBuiltin == 1
	return item, nil
}

func scanSessionRecord(scanner interface{ Scan(dest ...any) error }) (SessionRecord, error) {
	var item SessionRecord
	var revokedAt, lastUsedAt sql.NullInt64
	var userAgent, ipAddress sql.NullString
	if err := scanner.Scan(&item.ID, &item.UserID, &item.TokenHash, &item.ExpiresAt, &item.CreatedAt, &revokedAt, &lastUsedAt, &userAgent, &ipAddress); err != nil {
		return SessionRecord{}, err
	}
	item.RevokedAt = nullableInt64Ptr(revokedAt)
	item.LastUsedAt = nullableInt64Ptr(lastUsedAt)
	item.UserAgent = nullString(userAgent)
	item.IPAddress = nullString(ipAddress)
	return item, nil
}

func permissionCodes(perms []RolePermissionRecord) []string {
	codes := make([]string, 0, len(perms))
	for _, perm := range perms {
		codes = append(codes, perm.PermissionCode)
	}
	return codes
}

func nullString(value sql.NullString) string {
	if value.Valid {
		return value.String
	}
	return ""
}

func nullableInt64Ptr(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	result := value.Int64
	return &result
}
