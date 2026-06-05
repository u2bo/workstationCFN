package iam

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestUpdateManagedUserProfileAndRoleRevokesSessionsOnlyWhenRoleChanges(t *testing.T) {
	sqlDB := newIAMManagementTestDB(t)
	seedIAMUser(t, sqlDB, "usr_1", "operator", "role_operator", 3)
	seedIAMSession(t, sqlDB, "sess_1", "usr_1", 0)

	err := UpdateManagedUserProfileAndRole(context.Background(), sqlDB, UpdateManagedUserProfileAndRoleRequest{
		UserID:      "usr_1",
		DisplayName: "Operator One",
		Description: "ops",
		RoleCode:    "viewer",
		RoleID:      "role_viewer",
		RoleChanged: true,
		RevokedAt:   2000,
		UpdatedAt:   2000,
	})
	if err != nil {
		t.Fatalf("update user profile and role: %v", err)
	}

	assertIAMUserRole(t, sqlDB, "usr_1", "viewer", "role_viewer", 4)
	assertIAMSessionRevokedAt(t, sqlDB, "sess_1", 2000)

	seedIAMSession(t, sqlDB, "sess_2", "usr_1", 0)
	err = UpdateManagedUserProfileAndRole(context.Background(), sqlDB, UpdateManagedUserProfileAndRoleRequest{
		UserID:      "usr_1",
		DisplayName: "Operator Renamed",
		Description: "still ops",
		RoleCode:    "viewer",
		RoleID:      "role_viewer",
		RoleChanged: false,
		RevokedAt:   3000,
		UpdatedAt:   3000,
	})
	if err != nil {
		t.Fatalf("update user profile without role change: %v", err)
	}

	assertIAMUserRole(t, sqlDB, "usr_1", "viewer", "role_viewer", 4)
	assertIAMSessionRevokedAt(t, sqlDB, "sess_2", 0)
}

func TestResetManagedUserPasswordBumpsTokenVersionAndRevokesSessions(t *testing.T) {
	sqlDB := newIAMManagementTestDB(t)
	seedIAMUser(t, sqlDB, "usr_1", "viewer", "role_viewer", 5)
	seedIAMSession(t, sqlDB, "sess_1", "usr_1", 0)

	err := ResetManagedUserPassword(context.Background(), sqlDB, ResetManagedUserPasswordRequest{
		UserID:       "usr_1",
		PasswordHash: "hash:new",
		ChangedAt:    4000,
		UpdatedAt:    4000,
	})
	if err != nil {
		t.Fatalf("reset managed user password: %v", err)
	}

	var passwordHash string
	var passwordChangedAt, tokenVersion int64
	if err := sqlDB.QueryRow(`SELECT password_hash, password_changed_at, token_version FROM users WHERE id = ?`, "usr_1").Scan(&passwordHash, &passwordChangedAt, &tokenVersion); err != nil {
		t.Fatalf("query user password fields: %v", err)
	}
	if passwordHash != "hash:new" || passwordChangedAt != 4000 || tokenVersion != 6 {
		t.Fatalf("unexpected password reset fields: hash=%q changed_at=%d token_version=%d", passwordHash, passwordChangedAt, tokenVersion)
	}
	assertIAMSessionRevokedAt(t, sqlDB, "sess_1", 4000)
}

func TestUpdateManagedUserStatusRevokesSessionsOnlyWhenRequested(t *testing.T) {
	sqlDB := newIAMManagementTestDB(t)
	seedIAMUser(t, sqlDB, "usr_1", "viewer", "role_viewer", 7)
	seedIAMSession(t, sqlDB, "sess_1", "usr_1", 0)

	if err := UpdateManagedUserStatus(context.Background(), sqlDB, UpdateManagedUserStatusRequest{UserID: "usr_1", Status: "disabled", RevokeSessions: true, RevokedAt: 5000, UpdatedAt: 5000}); err != nil {
		t.Fatalf("disable managed user: %v", err)
	}
	assertIAMUserStatus(t, sqlDB, "usr_1", "disabled", 8)
	assertIAMSessionRevokedAt(t, sqlDB, "sess_1", 5000)

	seedIAMSession(t, sqlDB, "sess_2", "usr_1", 0)
	if err := UpdateManagedUserStatus(context.Background(), sqlDB, UpdateManagedUserStatusRequest{UserID: "usr_1", Status: "active", RevokeSessions: false, RevokedAt: 6000, UpdatedAt: 6000}); err != nil {
		t.Fatalf("enable managed user: %v", err)
	}
	assertIAMUserStatus(t, sqlDB, "usr_1", "active", 8)
	assertIAMSessionRevokedAt(t, sqlDB, "sess_2", 0)
}

func TestDeleteManagedUserDeletesSessionsAndUser(t *testing.T) {
	sqlDB := newIAMManagementTestDB(t)
	seedIAMUser(t, sqlDB, "usr_1", "viewer", "role_viewer", 1)
	seedIAMSession(t, sqlDB, "sess_1", "usr_1", 0)

	if err := DeleteManagedUser(context.Background(), sqlDB, "usr_1"); err != nil {
		t.Fatalf("delete managed user: %v", err)
	}
	assertIAMTableCount(t, sqlDB, "users", "id", "usr_1", 0)
	assertIAMTableCount(t, sqlDB, "sessions", "user_id", "usr_1", 0)
}

func TestCreateUserRoleAndSessionManagementOperations(t *testing.T) {
	sqlDB := newIAMManagementTestDB(t)

	if err := CreateRole(context.Background(), sqlDB, CreateRoleRequest{
		ID:                "role_ops",
		Code:              "ops",
		Name:              "Operations",
		Description:       "ops role",
		IsBuiltin:         false,
		Status:            "active",
		PermissionVersion: 1,
		CreatedAt:         1000,
		UpdatedAt:         1000,
	}); err != nil {
		t.Fatalf("create role: %v", err)
	}
	assertIAMRoleVersion(t, sqlDB, "role_ops", "Operations", 1)

	if err := CreateUser(context.Background(), sqlDB, CreateUserRequest{
		ID:                "usr_1",
		Username:          "alice",
		PasswordHash:      "hash:password",
		Role:              "ops",
		DisplayName:       "Alice",
		Description:       "operator",
		RoleID:            "role_ops",
		IsSystem:          true,
		Status:            "active",
		TokenVersion:      1,
		PasswordChangedAt: 1100,
		CreatedAt:         1100,
		UpdatedAt:         1100,
	}); err != nil {
		t.Fatalf("create user: %v", err)
	}
	assertIAMUserRole(t, sqlDB, "usr_1", "ops", "role_ops", 1)

	if err := CreateSession(context.Background(), sqlDB, CreateSessionRequest{
		ID:         "ses_1",
		UserID:     "usr_1",
		TokenHash:  "hash:one",
		ExpiresAt:  5000,
		CreatedAt:  1200,
		LastUsedAt: 1200,
		UserAgent:  "ua",
		IPAddress:  "127.0.0.1",
	}); err != nil {
		t.Fatalf("create session: %v", err)
	}
	assertIAMSessionTokenHash(t, sqlDB, "ses_1", "hash:one", 5000, 1200, 0)

	if err := RotateSessionToken(context.Background(), sqlDB, RotateSessionTokenRequest{
		SessionID:  "ses_1",
		TokenHash:  "hash:two",
		ExpiresAt:  6000,
		LastUsedAt: 1300,
		UserAgent:  "ua2",
		IPAddress:  "127.0.0.2",
	}); err != nil {
		t.Fatalf("rotate session: %v", err)
	}
	assertIAMSessionTokenHash(t, sqlDB, "ses_1", "hash:two", 6000, 1300, 0)

	if err := RevokeSessionByID(context.Background(), sqlDB, "ses_1", 1400); err != nil {
		t.Fatalf("revoke session: %v", err)
	}
	assertIAMSessionRevokedAt(t, sqlDB, "ses_1", 1400)

	if err := UpdateUserLastLogin(context.Background(), sqlDB, "usr_1", 1500); err != nil {
		t.Fatalf("update user last login: %v", err)
	}
	assertIAMUserLastLogin(t, sqlDB, "usr_1", 1500)
}

func TestUpdateManagedRoleReplacesPermissionsAtomically(t *testing.T) {
	sqlDB := newIAMManagementTestDB(t)
	seedIAMRole(t, sqlDB, "role_ops", "ops", "Ops", 2)
	seedIAMRolePermission(t, sqlDB, "role_ops", "nodes:view")
	seedIAMRolePermission(t, sqlDB, "role_ops", "services:view")

	err := UpdateManagedRole(context.Background(), sqlDB, UpdateManagedRoleRequest{
		RoleID:            "role_ops",
		Name:              "Operations",
		Description:       "daily operations",
		Status:            "active",
		PermissionVersion: 3,
		Permissions:       []string{"nodes:view", "tasks:create"},
		UpdatedAt:         7000,
	})
	if err != nil {
		t.Fatalf("update managed role: %v", err)
	}

	assertIAMRoleVersion(t, sqlDB, "role_ops", "Operations", 3)
	assertIAMRolePermissions(t, sqlDB, "role_ops", []string{"nodes:view", "tasks:create"})
}

func TestDeleteManagedRoleDeletesPermissionsAndRole(t *testing.T) {
	sqlDB := newIAMManagementTestDB(t)
	seedIAMRole(t, sqlDB, "role_ops", "ops", "Ops", 1)
	seedIAMRolePermission(t, sqlDB, "role_ops", "nodes:view")

	if err := DeleteManagedRole(context.Background(), sqlDB, "role_ops"); err != nil {
		t.Fatalf("delete managed role: %v", err)
	}
	assertIAMTableCount(t, sqlDB, "role_permissions", "role_id", "role_ops", 0)
	assertIAMTableCount(t, sqlDB, "roles", "id", "role_ops", 0)
}

func newIAMManagementTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	createIAMTestSchema(t, sqlDB)
	return sqlDB
}

func seedIAMUser(t *testing.T, sqlDB *sql.DB, userID, roleCode, roleID string, tokenVersion int64) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO users (id, username, password_hash, role, role_id, status, token_version, created_at, updated_at) VALUES (?, ?, 'hash:old', ?, ?, 'active', ?, 1000, 1000)`, userID, userID, roleCode, roleID, tokenVersion); err != nil {
		t.Fatalf("seed iam user: %v", err)
	}
}

func seedIAMSession(t *testing.T, sqlDB *sql.DB, sessionID, userID string, revokedAt int64) {
	t.Helper()
	var value any
	if revokedAt > 0 {
		value = revokedAt
	}
	if _, err := sqlDB.Exec(`INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at, revoked_at) VALUES (?, ?, ?, 9999, 1000, ?)`, sessionID, userID, sessionID, value); err != nil {
		t.Fatalf("seed iam session: %v", err)
	}
}

func seedIAMRole(t *testing.T, sqlDB *sql.DB, roleID, code, name string, version int64) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO roles (id, code, name, permission_version, created_at, updated_at) VALUES (?, ?, ?, ?, 1000, 1000)`, roleID, code, name, version); err != nil {
		t.Fatalf("seed iam role: %v", err)
	}
}

func seedIAMRolePermission(t *testing.T, sqlDB *sql.DB, roleID, permissionCode string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO role_permissions (role_id, permission_code, created_at) VALUES (?, ?, 1000)`, roleID, permissionCode); err != nil {
		t.Fatalf("seed role permission: %v", err)
	}
}

func assertIAMUserRole(t *testing.T, sqlDB *sql.DB, userID, wantRoleCode, wantRoleID string, wantTokenVersion int64) {
	t.Helper()
	var roleCode, roleID string
	var tokenVersion int64
	if err := sqlDB.QueryRow(`SELECT role, role_id, token_version FROM users WHERE id = ?`, userID).Scan(&roleCode, &roleID, &tokenVersion); err != nil {
		t.Fatalf("query iam user role: %v", err)
	}
	if roleCode != wantRoleCode || roleID != wantRoleID || tokenVersion != wantTokenVersion {
		t.Fatalf("unexpected user role state: role=%q role_id=%q token_version=%d", roleCode, roleID, tokenVersion)
	}
}

func assertIAMUserStatus(t *testing.T, sqlDB *sql.DB, userID, wantStatus string, wantTokenVersion int64) {
	t.Helper()
	var status string
	var tokenVersion int64
	if err := sqlDB.QueryRow(`SELECT status, token_version FROM users WHERE id = ?`, userID).Scan(&status, &tokenVersion); err != nil {
		t.Fatalf("query iam user status: %v", err)
	}
	if status != wantStatus || tokenVersion != wantTokenVersion {
		t.Fatalf("unexpected user status state: status=%q token_version=%d", status, tokenVersion)
	}
}

func assertIAMSessionRevokedAt(t *testing.T, sqlDB *sql.DB, sessionID string, want int64) {
	t.Helper()
	var revokedAt sql.NullInt64
	if err := sqlDB.QueryRow(`SELECT revoked_at FROM sessions WHERE id = ?`, sessionID).Scan(&revokedAt); err != nil {
		t.Fatalf("query session revoked_at: %v", err)
	}
	got := int64(0)
	if revokedAt.Valid {
		got = revokedAt.Int64
	}
	if got != want {
		t.Fatalf("session %s revoked_at=%d, want %d", sessionID, got, want)
	}
}

func assertIAMSessionTokenHash(t *testing.T, sqlDB *sql.DB, sessionID, wantHash string, wantExpiresAt, wantLastUsedAt, wantRevokedAt int64) {
	t.Helper()
	var tokenHash string
	var expiresAt int64
	var lastUsedAt, revokedAt sql.NullInt64
	if err := sqlDB.QueryRow(`SELECT token_hash, expires_at, last_used_at, revoked_at FROM sessions WHERE id = ?`, sessionID).Scan(&tokenHash, &expiresAt, &lastUsedAt, &revokedAt); err != nil {
		t.Fatalf("query session token fields: %v", err)
	}
	gotRevokedAt := int64(0)
	if revokedAt.Valid {
		gotRevokedAt = revokedAt.Int64
	}
	if tokenHash != wantHash || expiresAt != wantExpiresAt || !lastUsedAt.Valid || lastUsedAt.Int64 != wantLastUsedAt || gotRevokedAt != wantRevokedAt {
		t.Fatalf("unexpected session token fields: token_hash=%q expires_at=%d last_used_at=%v revoked_at=%d", tokenHash, expiresAt, lastUsedAt, gotRevokedAt)
	}
}

func assertIAMUserLastLogin(t *testing.T, sqlDB *sql.DB, userID string, want int64) {
	t.Helper()
	var lastLoginAt sql.NullInt64
	if err := sqlDB.QueryRow(`SELECT last_login_at FROM users WHERE id = ?`, userID).Scan(&lastLoginAt); err != nil {
		t.Fatalf("query user last login: %v", err)
	}
	if !lastLoginAt.Valid || lastLoginAt.Int64 != want {
		t.Fatalf("last_login_at=%v, want %d", lastLoginAt, want)
	}
}

func assertIAMRoleVersion(t *testing.T, sqlDB *sql.DB, roleID, wantName string, wantVersion int64) {
	t.Helper()
	var name string
	var version int64
	if err := sqlDB.QueryRow(`SELECT name, permission_version FROM roles WHERE id = ?`, roleID).Scan(&name, &version); err != nil {
		t.Fatalf("query role version: %v", err)
	}
	if name != wantName || version != wantVersion {
		t.Fatalf("unexpected role state: name=%q version=%d", name, version)
	}
}

func assertIAMRolePermissions(t *testing.T, sqlDB *sql.DB, roleID string, want []string) {
	t.Helper()
	rows, err := sqlDB.Query(`SELECT permission_code FROM role_permissions WHERE role_id = ? ORDER BY permission_code ASC`, roleID)
	if err != nil {
		t.Fatalf("query role permissions: %v", err)
	}
	defer rows.Close()
	got := []string{}
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			t.Fatalf("scan role permission: %v", err)
		}
		got = append(got, code)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate role permissions: %v", err)
	}
	if !SameStringSet(got, want) {
		t.Fatalf("role permissions=%v, want %v", got, want)
	}
}

func assertIAMTableCount(t *testing.T, sqlDB *sql.DB, table, column, value string, want int64) {
	t.Helper()
	var got int64
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM `+table+` WHERE `+column+` = ?`, value).Scan(&got); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	if got != want {
		t.Fatalf("%s count=%d, want %d", table, got, want)
	}
}
