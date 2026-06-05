package iam

import (
	"context"
	"database/sql"
)

type UpdateManagedUserProfileAndRoleRequest struct {
	UserID      string
	DisplayName string
	Description string
	RoleCode    string
	RoleID      string
	RoleChanged bool
	RevokedAt   int64
	UpdatedAt   int64
}

type ResetManagedUserPasswordRequest struct {
	UserID       string
	PasswordHash string
	ChangedAt    int64
	UpdatedAt    int64
}

type UpdateManagedUserStatusRequest struct {
	UserID         string
	Status         string
	RevokeSessions bool
	RevokedAt      int64
	UpdatedAt      int64
}

type UpdateManagedRoleRequest struct {
	RoleID            string
	Name              string
	Description       string
	Status            string
	PermissionVersion int64
	Permissions       []string
	UpdatedAt         int64
}

type CreateUserRequest struct {
	ID                string
	Username          string
	PasswordHash      string
	Role              string
	DisplayName       string
	Description       string
	RoleID            string
	IsSystem          bool
	Status            string
	TokenVersion      int64
	PasswordChangedAt int64
	CreatedAt         int64
	UpdatedAt         int64
}

type CreateRoleRequest struct {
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

type CreateSessionRequest struct {
	ID         string
	UserID     string
	TokenHash  string
	ExpiresAt  int64
	CreatedAt  int64
	LastUsedAt int64
	UserAgent  string
	IPAddress  string
}

type RotateSessionTokenRequest struct {
	SessionID  string
	TokenHash  string
	ExpiresAt  int64
	LastUsedAt int64
	UserAgent  string
	IPAddress  string
}

func CreateUser(ctx context.Context, sqlDB *sql.DB, req CreateUserRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
INSERT INTO users (
  id, username, password_hash, role, display_name, description, role_id, is_system,
  status, token_version, password_changed_at, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.ID,
		req.Username,
		req.PasswordHash,
		req.Role,
		sqlNullableString(req.DisplayName),
		sqlNullableString(req.Description),
		sqlNullableString(req.RoleID),
		boolInt(req.IsSystem),
		req.Status,
		req.TokenVersion,
		sqlNullableInt(req.PasswordChangedAt, req.PasswordChangedAt > 0),
		req.CreatedAt,
		req.UpdatedAt,
	)
	return err
}

func CreateRole(ctx context.Context, sqlDB *sql.DB, req CreateRoleRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
INSERT INTO roles (id, code, name, description, is_builtin, status, permission_version, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.ID,
		req.Code,
		req.Name,
		sqlNullableString(req.Description),
		boolInt(req.IsBuiltin),
		req.Status,
		req.PermissionVersion,
		req.CreatedAt,
		req.UpdatedAt,
	)
	return err
}

func CreateSession(ctx context.Context, sqlDB *sql.DB, req CreateSessionRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at, last_used_at, user_agent, ip_address)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		req.ID,
		req.UserID,
		req.TokenHash,
		req.ExpiresAt,
		req.CreatedAt,
		sqlNullableInt(req.LastUsedAt, req.LastUsedAt > 0),
		sqlNullableString(req.UserAgent),
		sqlNullableString(req.IPAddress),
	)
	return err
}

func RotateSessionToken(ctx context.Context, sqlDB *sql.DB, req RotateSessionTokenRequest) error {
	_, err := sqlDB.ExecContext(ctx, `
UPDATE sessions
SET token_hash = ?,
    expires_at = ?,
    last_used_at = ?,
    user_agent = ?,
    ip_address = ?,
    revoked_at = NULL
WHERE id = ?`,
		req.TokenHash,
		req.ExpiresAt,
		sqlNullableInt(req.LastUsedAt, req.LastUsedAt > 0),
		sqlNullableString(req.UserAgent),
		sqlNullableString(req.IPAddress),
		req.SessionID,
	)
	return err
}

func RevokeSessionByID(ctx context.Context, sqlDB *sql.DB, sessionID string, revokedAt int64) error {
	_, err := sqlDB.ExecContext(ctx, `UPDATE sessions SET revoked_at = ? WHERE id = ?`, sqlNullableInt(revokedAt, revokedAt > 0), sessionID)
	return err
}

func UpdateUserLastLogin(ctx context.Context, sqlDB *sql.DB, userID string, now int64) error {
	_, err := sqlDB.ExecContext(ctx, `UPDATE users SET last_login_at = ?, updated_at = ? WHERE id = ?`, sqlNullableInt(now, true), now, userID)
	return err
}

func UpdateManagedUserProfileAndRole(ctx context.Context, sqlDB *sql.DB, req UpdateManagedUserProfileAndRoleRequest) (err error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.ExecContext(ctx, `
UPDATE users
SET display_name = ?, description = ?, role = ?, role_id = ?, updated_at = ?
WHERE id = ?`,
		sqlNullableString(req.DisplayName), sqlNullableString(req.Description), req.RoleCode, sqlNullableString(req.RoleID), req.UpdatedAt, req.UserID,
	); err != nil {
		return err
	}
	if req.RoleChanged {
		if _, err = tx.ExecContext(ctx, `UPDATE users SET token_version = token_version + 1 WHERE id = ?`, req.UserID); err != nil {
			return err
		}
		if err = revokeActiveSessionsByUser(ctx, tx, req.UserID, req.RevokedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func ResetManagedUserPassword(ctx context.Context, sqlDB *sql.DB, req ResetManagedUserPasswordRequest) (err error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.ExecContext(ctx, `
UPDATE users
SET password_hash = ?, password_changed_at = ?, token_version = token_version + 1, updated_at = ?
WHERE id = ?`,
		req.PasswordHash, sql.NullInt64{Int64: req.ChangedAt, Valid: true}, req.UpdatedAt, req.UserID,
	); err != nil {
		return err
	}
	if err = revokeActiveSessionsByUser(ctx, tx, req.UserID, req.ChangedAt); err != nil {
		return err
	}
	return tx.Commit()
}

func UpdateManagedUserStatus(ctx context.Context, sqlDB *sql.DB, req UpdateManagedUserStatusRequest) (err error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if req.RevokeSessions {
		if _, err = tx.ExecContext(ctx, `UPDATE users SET status = ?, token_version = token_version + 1, updated_at = ? WHERE id = ?`, req.Status, req.UpdatedAt, req.UserID); err != nil {
			return err
		}
		if err = revokeActiveSessionsByUser(ctx, tx, req.UserID, req.RevokedAt); err != nil {
			return err
		}
	} else {
		if _, err = tx.ExecContext(ctx, `UPDATE users SET status = ?, updated_at = ? WHERE id = ?`, req.Status, req.UpdatedAt, req.UserID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func DeleteManagedUser(ctx context.Context, sqlDB *sql.DB, userID string) (err error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func RevokeAllSessionsAndBumpUser(ctx context.Context, sqlDB *sql.DB, userID string, revokedAt int64) (err error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if err = revokeActiveSessionsByUser(ctx, tx, userID, revokedAt); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE users SET token_version = token_version + 1, updated_at = ? WHERE id = ?`, revokedAt, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func UpdateManagedRole(ctx context.Context, sqlDB *sql.DB, req UpdateManagedRoleRequest) (err error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.ExecContext(ctx, `
UPDATE roles
SET name = ?, description = ?, status = ?, permission_version = ?, updated_at = ?
WHERE id = ?`,
		req.Name, sqlNullableString(req.Description), req.Status, req.PermissionVersion, req.UpdatedAt, req.RoleID,
	); err != nil {
		return err
	}
	if err = replaceRolePermissions(ctx, tx, req.RoleID, req.Permissions, req.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

func DeleteManagedRole(ctx context.Context, sqlDB *sql.DB, roleID string) (err error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err = tx.ExecContext(ctx, `DELETE FROM role_permissions WHERE role_id = ?`, roleID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM roles WHERE id = ?`, roleID); err != nil {
		return err
	}
	return tx.Commit()
}

func ReplaceRolePermissions(ctx context.Context, sqlDB *sql.DB, roleID string, permissions []string, createdAt int64) (err error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if err = replaceRolePermissions(ctx, tx, roleID, permissions, createdAt); err != nil {
		return err
	}
	return tx.Commit()
}

func replaceRolePermissions(ctx context.Context, tx *sql.Tx, roleID string, permissions []string, createdAt int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM role_permissions WHERE role_id = ?`, roleID); err != nil {
		return err
	}
	for _, permission := range permissions {
		if _, err := tx.ExecContext(ctx, `INSERT INTO role_permissions (role_id, permission_code, created_at) VALUES (?, ?, ?)`, roleID, permission, createdAt); err != nil {
			return err
		}
	}
	return nil
}

func revokeActiveSessionsByUser(ctx context.Context, tx *sql.Tx, userID string, revokedAt int64) error {
	_, err := tx.ExecContext(ctx, `UPDATE sessions SET revoked_at = ? WHERE user_id = ? AND revoked_at IS NULL`, sql.NullInt64{Int64: revokedAt, Valid: true}, userID)
	return err
}

func sqlNullableString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func sqlNullableInt(value int64, valid bool) sql.NullInt64 {
	return sql.NullInt64{Int64: value, Valid: valid}
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}
