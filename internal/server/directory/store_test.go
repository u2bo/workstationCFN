package directory

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	serverapp "workstation-cfn/internal/server/app"
)

func TestStoreReadsDefaultSettings(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)

	settings, err := store.GetSettings(context.Background())
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}

	if settings.Enabled {
		t.Fatal("expected directory login disabled by default")
	}
	if settings.LoginLabel != "\u4f01\u4e1a\u8d26\u53f7\u767b\u5f55" {
		t.Fatalf("login label=%q", settings.LoginLabel)
	}
	if settings.DefaultLoginMethod != "local" {
		t.Fatalf("default login method=%q", settings.DefaultLoginMethod)
	}
	if settings.UserFilter != "(&(objectClass=user)(sAMAccountName={username}))" {
		t.Fatalf("unexpected user filter: %q", settings.UserFilter)
	}
	if settings.BindPassword != "" || settings.BindPasswordSet {
		t.Fatalf("default settings should not expose or mark bind password: %+v", settings)
	}
}

func TestStoreSavesSettingsWithEncodedBindPassword(t *testing.T) {
	store, sqlDB := newDirectoryStoreTestStore(t)
	ctx := context.Background()

	saved, err := store.SaveSettings(ctx, Settings{
		Enabled:              true,
		LoginLabel:           "\u4f01\u4e1a\u8d26\u53f7",
		DefaultLoginMethod:   "ldap",
		ServerURL:            "ldap://ad.example.com:389",
		StartTLSEnabled:      true,
		TLSSkipVerify:        true,
		BindDN:               "CN=svc,OU=Users,DC=example,DC=com",
		BindPassword:         "bind-password",
		UserBaseDN:           "OU=Users,DC=example,DC=com",
		UserFilter:           "(&(objectClass=user)(sAMAccountName={username}))",
		UsernameAttribute:    "sAMAccountName",
		DisplayNameAttribute: "displayName",
		EmailAttribute:       "mail",
		GroupBaseDN:          "OU=Groups,DC=example,DC=com",
		GroupFilter:          "(&(objectClass=group)(member={user_dn}))",
		GroupNameAttribute:   "cn",
		GroupMemberAttribute: "member",
		DefaultRoleID:        "role_operator",
	})
	if err != nil {
		t.Fatalf("save settings: %v", err)
	}

	if saved.BindPassword != "" {
		t.Fatalf("saved settings exposed bind password: %q", saved.BindPassword)
	}
	if !saved.BindPasswordSet {
		t.Fatal("expected saved settings to report bind password is set")
	}

	var storedSecret string
	if err := sqlDB.QueryRowContext(ctx, `SELECT bind_password_secret FROM directory_settings WHERE id = 'default'`).Scan(&storedSecret); err != nil {
		t.Fatalf("query stored secret: %v", err)
	}
	if storedSecret == "" || storedSecret == "bind-password" {
		t.Fatalf("stored secret was not encoded: %q", storedSecret)
	}
	decoded, err := store.DecodeBindPassword(ctx)
	if err != nil {
		t.Fatalf("decode bind password: %v", err)
	}
	if decoded != "bind-password" {
		t.Fatalf("decoded bind password=%q", decoded)
	}

	loaded, err := store.GetSettings(ctx)
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if loaded.BindPassword != "" || !loaded.BindPasswordSet {
		t.Fatalf("loaded settings should mask bind password: %+v", loaded)
	}
}

func TestStorePreservesExistingBindPasswordWhenBlank(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)
	ctx := context.Background()
	_, err := store.SaveSettings(ctx, validDirectorySettings(func(settings *Settings) {
		settings.BindPassword = "old-password"
	}))
	if err != nil {
		t.Fatalf("save initial settings: %v", err)
	}

	_, err = store.SaveSettings(ctx, validDirectorySettings(func(settings *Settings) {
		settings.BindDN = "CN=svc2,OU=Users,DC=example,DC=com"
		settings.BindPassword = ""
	}))
	if err != nil {
		t.Fatalf("save settings preserving secret: %v", err)
	}

	decoded, err := store.DecodeBindPassword(ctx)
	if err != nil {
		t.Fatalf("decode preserved password: %v", err)
	}
	if decoded != "old-password" {
		t.Fatalf("decoded preserved password=%q", decoded)
	}
}

func TestStoreListsRoleMappingsByPriority(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)
	ctx := context.Background()
	if err := store.CreateRoleMapping(ctx, RoleMapping{
		ID:             "map_late",
		GroupMatchType: "name",
		GroupValue:     "Ops",
		RoleID:         "role_operator",
		Priority:       50,
		Enabled:        true,
	}); err != nil {
		t.Fatalf("create late mapping: %v", err)
	}
	if err := store.CreateRoleMapping(ctx, RoleMapping{
		ID:             "map_early",
		GroupMatchType: "name",
		GroupValue:     "Admins",
		RoleID:         "role_admin",
		Priority:       10,
		Enabled:        true,
	}); err != nil {
		t.Fatalf("create early mapping: %v", err)
	}

	mappings, err := store.ListRoleMappings(ctx)
	if err != nil {
		t.Fatalf("list role mappings: %v", err)
	}
	if len(mappings) != 2 {
		t.Fatalf("mapping count=%d, want 2", len(mappings))
	}
	if mappings[0].ID != "map_early" || mappings[1].ID != "map_late" {
		t.Fatalf("mappings not sorted by priority: %+v", mappings)
	}
}

func TestStoreRejectsDuplicateRoleMapping(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)
	ctx := context.Background()
	mapping := RoleMapping{
		ID:             "map_1",
		GroupMatchType: "dn",
		GroupValue:     "CN=Admins,OU=Groups,DC=example,DC=com",
		RoleID:         "role_admin",
		Priority:       10,
		Enabled:        true,
	}
	if err := store.CreateRoleMapping(ctx, mapping); err != nil {
		t.Fatalf("create mapping: %v", err)
	}

	mapping.ID = "map_2"
	err := store.CreateRoleMapping(ctx, mapping)
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate mapping err=%v, want ErrConflict", err)
	}
}

func TestStoreValidatesSettingsAndRoleMappings(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)
	ctx := context.Background()

	_, err := store.SaveSettings(ctx, validDirectorySettings(func(settings *Settings) {
		settings.DefaultLoginMethod = "sso"
	}))
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("invalid default login method err=%v, want ErrValidation", err)
	}

	err = store.CreateRoleMapping(ctx, RoleMapping{
		ID:             "map_invalid_role",
		GroupMatchType: "name",
		GroupValue:     "Admins",
		RoleID:         "role_missing",
		Priority:       10,
		Enabled:        true,
	})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("invalid role mapping role err=%v, want ErrValidation", err)
	}
}

func newDirectoryStoreTestStore(t *testing.T) (*Store, *sql.DB) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "directory-test.db")
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := serverapp.ConfigureSQLite(sqlDB); err != nil {
		t.Fatalf("configure sqlite: %v", err)
	}
	if err := serverapp.RunRepoMigrations(sqlDB); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	seedDirectoryStoreRole(t, sqlDB, "role_admin", "admin", "active")
	seedDirectoryStoreRole(t, sqlDB, "role_operator", "operator", "active")
	return NewStore(sqlDB, NewAESGCMSecretCodec("directory-secret"), func(context.Context) int64 {
		return 1700000000000
	}), sqlDB
}

func seedDirectoryStoreRole(t *testing.T, sqlDB *sql.DB, id, code, status string) {
	t.Helper()
	_, err := sqlDB.Exec(`
INSERT INTO roles (id, code, name, description, is_builtin, status, permission_version, created_at, updated_at)
VALUES (?, ?, ?, '', 0, ?, 1, 1000, 1000)`,
		id,
		code,
		code,
		status,
	)
	if err != nil {
		t.Fatalf("seed role %s: %v", id, err)
	}
}

func validDirectorySettings(mutators ...func(*Settings)) Settings {
	settings := Settings{
		Enabled:              true,
		LoginLabel:           "\u4f01\u4e1a\u8d26\u53f7",
		DefaultLoginMethod:   "ldap",
		ServerURL:            "ldap://ad.example.com:389",
		BindDN:               "CN=svc,OU=Users,DC=example,DC=com",
		BindPassword:         "bind-password",
		UserBaseDN:           "OU=Users,DC=example,DC=com",
		UserFilter:           "(&(objectClass=user)(sAMAccountName={username}))",
		UsernameAttribute:    "sAMAccountName",
		DisplayNameAttribute: "displayName",
		EmailAttribute:       "mail",
		GroupBaseDN:          "OU=Groups,DC=example,DC=com",
		GroupFilter:          "(&(objectClass=group)(member={user_dn}))",
		GroupNameAttribute:   "cn",
		GroupMemberAttribute: "member",
		DefaultRoleID:        "role_operator",
	}
	for _, mutate := range mutators {
		mutate(&settings)
	}
	return settings
}
