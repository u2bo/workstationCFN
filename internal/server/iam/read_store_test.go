package iam

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestIAMReadStoreReturnsManagedUsersRolesAndSessions(t *testing.T) {
	sqlDB := newIAMReadStoreTestDB(t)
	seedIAMReadRole(t, sqlDB, "role_admin", "admin", "Administrator", true, 3)
	seedIAMReadRolePermission(t, sqlDB, "role_admin", "nodes:view")
	seedIAMReadRolePermission(t, sqlDB, "role_admin", "services:deploy")
	seedIAMReadUser(t, sqlDB, "usr_1", "alice", "role_admin", true, 1000)
	seedIAMReadSession(t, sqlDB, "ses_1", "usr_1", "hash:old", 3000, 1000)

	count, err := CountUsers(context.Background(), sqlDB)
	if err != nil {
		t.Fatalf("count users: %v", err)
	}
	if count != 1 {
		t.Fatalf("count users=%d, want 1", count)
	}

	login, err := GetUserByUsername(context.Background(), sqlDB, "alice")
	if err != nil {
		t.Fatalf("get login user: %v", err)
	}
	if login.ID != "usr_1" || login.RoleCode != "admin" || login.RoleStatus != "active" || login.RolePermissionVersion == nil || *login.RolePermissionVersion != 3 {
		t.Fatalf("unexpected login user: %+v", login)
	}
	if login.Source != "local" {
		t.Fatalf("login source=%q, want local", login.Source)
	}

	managedUser, err := ManagedUserByID(context.Background(), sqlDB, "usr_1")
	if err != nil {
		t.Fatalf("managed user: %v", err)
	}
	if managedUser.Role == nil || managedUser.Role.Code != "admin" || !SameStringSet(managedUser.Permissions, []string{"nodes:view", "services:deploy"}) {
		t.Fatalf("unexpected managed user: %+v", managedUser)
	}

	summary, err := GetUserSummary(sqlDB, "usr_1")
	if err != nil {
		t.Fatalf("get user summary: %v", err)
	}
	if summary.ID != "usr_1" || summary.Username != "alice" || summary.DisplayName != "alice" || summary.Status != "active" {
		t.Fatalf("unexpected user summary: %+v", summary)
	}

	managedRole, err := ManagedRoleByID(context.Background(), sqlDB, "role_admin")
	if err != nil {
		t.Fatalf("managed role: %v", err)
	}
	if !managedRole.Role.IsBuiltin || managedRole.Role.PermissionVersion != 3 || !SameStringSet(managedRole.Permissions, []string{"nodes:view", "services:deploy"}) {
		t.Fatalf("unexpected managed role: %+v", managedRole)
	}

	session, err := GetSessionByTokenHash(context.Background(), sqlDB, "hash:old", 2000)
	if err != nil {
		t.Fatalf("get session by token hash: %v", err)
	}
	if session.ID != "ses_1" || session.UserID != "usr_1" || session.LastUsedAt == nil || *session.LastUsedAt != 1000 {
		t.Fatalf("unexpected session: %+v", session)
	}
}

func newIAMReadStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	createIAMTestSchema(t, sqlDB)
	return sqlDB
}

func createIAMTestSchema(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	schema := []string{
		`CREATE TABLE users (
			id TEXT PRIMARY KEY,
			username TEXT NOT NULL,
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL,
			display_name TEXT,
			description TEXT,
			role_id TEXT,
			is_system INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			token_version INTEGER NOT NULL DEFAULT 1,
			password_changed_at INTEGER,
			created_at INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL DEFAULT 0,
			last_login_at INTEGER,
			source TEXT NOT NULL DEFAULT 'local',
			external_id TEXT NOT NULL DEFAULT '',
			external_dn TEXT NOT NULL DEFAULT '',
			external_username TEXT NOT NULL DEFAULT '',
			email TEXT NOT NULL DEFAULT '',
			last_directory_login_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE sessions (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			token_hash TEXT NOT NULL DEFAULT '',
			expires_at INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL DEFAULT 0,
			revoked_at INTEGER,
			last_used_at INTEGER,
			user_agent TEXT,
			ip_address TEXT
		)`,
		`CREATE TABLE roles (
			id TEXT PRIMARY KEY,
			code TEXT NOT NULL,
			name TEXT NOT NULL,
			description TEXT,
			is_builtin INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			permission_version INTEGER NOT NULL DEFAULT 1,
			created_at INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE role_permissions (
			role_id TEXT NOT NULL,
			permission_code TEXT NOT NULL,
			created_at INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (role_id, permission_code)
		)`,
	}
	for _, stmt := range schema {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create iam table: %v", err)
		}
	}
}

func seedIAMReadUser(t *testing.T, sqlDB *sql.DB, userID, username, roleID string, isSystem bool, createdAt int64) {
	t.Helper()
	if _, err := sqlDB.Exec(`
INSERT INTO users (
  id, username, password_hash, role, display_name, description, role_id, is_system,
  status, token_version, password_changed_at, created_at, updated_at, last_login_at
) VALUES (?, ?, 'hash:password', 'admin', ?, 'desc', ?, ?, 'active', 2, 900, ?, ?, NULL)`,
		userID,
		username,
		username,
		roleID,
		boolInt(isSystem),
		createdAt,
		createdAt,
	); err != nil {
		t.Fatalf("seed iam read user: %v", err)
	}
}

func seedIAMReadRole(t *testing.T, sqlDB *sql.DB, roleID, code, name string, isBuiltin bool, permissionVersion int64) {
	t.Helper()
	if _, err := sqlDB.Exec(`
INSERT INTO roles (id, code, name, description, is_builtin, status, permission_version, created_at, updated_at)
VALUES (?, ?, ?, 'role desc', ?, 'active', ?, 100, 100)`,
		roleID,
		code,
		name,
		boolInt(isBuiltin),
		permissionVersion,
	); err != nil {
		t.Fatalf("seed iam read role: %v", err)
	}
}

func seedIAMReadRolePermission(t *testing.T, sqlDB *sql.DB, roleID, permissionCode string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO role_permissions (role_id, permission_code, created_at) VALUES (?, ?, 100)`, roleID, permissionCode); err != nil {
		t.Fatalf("seed iam read role permission: %v", err)
	}
}

func seedIAMReadSession(t *testing.T, sqlDB *sql.DB, sessionID, userID, tokenHash string, expiresAt, lastUsedAt int64) {
	t.Helper()
	if _, err := sqlDB.Exec(`
INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at, revoked_at, last_used_at, user_agent, ip_address)
VALUES (?, ?, ?, ?, 1000, NULL, ?, 'agent', '127.0.0.1')`,
		sessionID,
		userID,
		tokenHash,
		expiresAt,
		lastUsedAt,
	); err != nil {
		t.Fatalf("seed iam read session: %v", err)
	}
}
