package iam

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestSeedBuiltinRolesInsertsAndSynchronizesPermissions(t *testing.T) {
	sqlDB := newRoleSeedTestDB(t)
	roles := []BuiltinRoleSeed{
		{ID: "role_admin", Code: "admin", Name: "管理员", Description: "all permissions", Permissions: []string{"nodes:view", "services:view"}},
		{ID: "role_viewer", Code: "viewer", Name: "只读", Description: "read only", Permissions: []string{"nodes:view"}},
	}

	if err := SeedBuiltinRoles(sqlDB, roles); err != nil {
		t.Fatalf("seed roles: %v", err)
	}
	assertRoleVersion(t, sqlDB, "role_admin", 1)
	assertPermissionCount(t, sqlDB, "role_admin", 2)

	if _, err := sqlDB.Exec(`DELETE FROM role_permissions WHERE role_id = ? AND permission_code = ?`, "role_admin", "services:view"); err != nil {
		t.Fatalf("delete permission: %v", err)
	}
	if _, err := sqlDB.Exec(`UPDATE roles SET permission_version = 1 WHERE id = ?`, "role_admin"); err != nil {
		t.Fatalf("reset version: %v", err)
	}

	if err := SeedBuiltinRoles(sqlDB, roles); err != nil {
		t.Fatalf("resync roles: %v", err)
	}
	assertRoleVersion(t, sqlDB, "role_admin", 2)
	assertPermissionCount(t, sqlDB, "role_admin", 2)

	if err := SeedBuiltinRoles(sqlDB, roles); err != nil {
		t.Fatalf("stable seed roles: %v", err)
	}
	assertRoleVersion(t, sqlDB, "role_admin", 2)
}

func TestBuiltinRolesExposePermissionCatalog(t *testing.T) {
	catalog := PermissionCatalog()
	if len(catalog) == 0 {
		t.Fatal("expected non-empty permission catalog")
	}
	if !stringSliceContains(catalog, PermissionAuditView) || !stringSliceContains(catalog, PermissionAuditExport) {
		t.Fatalf("permission catalog should include audit permissions, got %+v", catalog)
	}

	roles := BuiltinRoles()
	if len(roles) != 3 {
		t.Fatalf("builtin roles=%d, want 3", len(roles))
	}

	var admin BuiltinRoleSeed
	for _, role := range roles {
		if role.Code == "admin" {
			admin = role
			break
		}
	}
	if admin.ID != "role_admin" {
		t.Fatalf("admin role id=%q, want role_admin", admin.ID)
	}
	if !SameStringSet(admin.Permissions, catalog) {
		t.Fatalf("admin permissions=%v, want catalog %v", admin.Permissions, catalog)
	}

	rolePermissions := map[string][]string{}
	for _, role := range roles {
		rolePermissions[role.Code] = role.Permissions
	}
	if !stringSliceContains(rolePermissions["operator"], PermissionAuditView) {
		t.Fatalf("operator should include %s, got %+v", PermissionAuditView, rolePermissions["operator"])
	}
	if stringSliceContains(rolePermissions["operator"], PermissionAuditExport) {
		t.Fatalf("operator should not include %s, got %+v", PermissionAuditExport, rolePermissions["operator"])
	}
	if stringSliceContains(rolePermissions["viewer"], PermissionAuditView) || stringSliceContains(rolePermissions["viewer"], PermissionAuditExport) {
		t.Fatalf("viewer should not include audit permissions, got %+v", rolePermissions["viewer"])
	}
}

func TestBuiltinRolesExposeBackupPermissions(t *testing.T) {
	catalog := PermissionCatalog()
	for _, permission := range []string{
		PermissionBackupView,
		PermissionBackupCreate,
		PermissionBackupDownload,
		PermissionBackupDelete,
		PermissionBackupRestore,
		PermissionBackupPolicyUpdate,
	} {
		if !stringSliceContains(catalog, permission) {
			t.Fatalf("catalog missing %s", permission)
		}
	}
	roles := BuiltinRoles()
	permissionsByRole := map[string][]string{}
	for _, role := range roles {
		permissionsByRole[role.Code] = role.Permissions
	}
	if !stringSliceContains(permissionsByRole["admin"], PermissionBackupRestore) {
		t.Fatalf("admin should have backup restore permission")
	}
	if !stringSliceContains(permissionsByRole["operator"], PermissionBackupCreate) {
		t.Fatalf("operator should be able to create backups")
	}
	if stringSliceContains(permissionsByRole["viewer"], PermissionBackupView) {
		t.Fatalf("viewer should not get backup permissions by default")
	}
}

func TestBuiltinRolesExposeIdentityProviderPermissions(t *testing.T) {
	catalog := PermissionCatalog()
	for _, permission := range []string{
		PermissionIdentityProviderView,
		PermissionIdentityProviderManage,
		PermissionIdentityProviderTest,
	} {
		if !stringSliceContains(catalog, permission) {
			t.Fatalf("catalog missing %s", permission)
		}
	}
	roles := BuiltinRoles()
	permissionsByRole := map[string][]string{}
	for _, role := range roles {
		permissionsByRole[role.Code] = role.Permissions
	}
	if !stringSliceContains(permissionsByRole["admin"], PermissionIdentityProviderManage) {
		t.Fatalf("admin should manage identity providers")
	}
	if stringSliceContains(permissionsByRole["operator"], PermissionIdentityProviderView) ||
		stringSliceContains(permissionsByRole["operator"], PermissionIdentityProviderManage) ||
		stringSliceContains(permissionsByRole["viewer"], PermissionIdentityProviderView) {
		t.Fatalf("operator/viewer should not get identity provider permissions by default")
	}
}

func stringSliceContains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func newRoleSeedTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`
CREATE TABLE roles (
  id TEXT PRIMARY KEY,
  code TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  description TEXT,
  is_builtin INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'active',
  permission_version INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE TABLE role_permissions (
  role_id TEXT NOT NULL,
  permission_code TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (role_id, permission_code)
)`); err != nil {
		t.Fatalf("create role tables: %v", err)
	}
	return sqlDB
}

func assertRoleVersion(t *testing.T, sqlDB *sql.DB, roleID string, want int64) {
	t.Helper()
	var got int64
	if err := sqlDB.QueryRow(`SELECT permission_version FROM roles WHERE id = ?`, roleID).Scan(&got); err != nil {
		t.Fatalf("query role version: %v", err)
	}
	if got != want {
		t.Fatalf("role %s version=%d, want %d", roleID, got, want)
	}
}

func assertPermissionCount(t *testing.T, sqlDB *sql.DB, roleID string, want int64) {
	t.Helper()
	var got int64
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM role_permissions WHERE role_id = ?`, roleID).Scan(&got); err != nil {
		t.Fatalf("count role permissions: %v", err)
	}
	if got != want {
		t.Fatalf("role %s permission count=%d, want %d", roleID, got, want)
	}
}
