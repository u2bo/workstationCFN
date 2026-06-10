package directory

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func TestAuthServiceRejectsDisabledDirectoryLogin(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)
	service := newDirectoryAuthServiceTestService(store, fakeDirectoryClient{})

	_, err := service.Authenticate(context.Background(), LoginRequest{Username: "alice", Password: "secret"})
	if !errors.Is(err, ErrDirectoryUnavailable) {
		t.Fatalf("disabled directory err=%v, want ErrDirectoryUnavailable", err)
	}
}

func TestAuthServiceRejectsSearchAndBindFailures(t *testing.T) {
	for _, tc := range []struct {
		name      string
		clientErr error
		wantErr   error
	}{
		{name: "not found", clientErr: ErrLDAPUserNotFound, wantErr: ErrInvalidCredentials},
		{name: "multiple users", clientErr: ErrLDAPMultipleUsers, wantErr: ErrInvalidCredentials},
		{name: "bad password", clientErr: ErrInvalidCredentials, wantErr: ErrInvalidCredentials},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, _ := newDirectoryStoreTestStore(t)
			enableDirectorySettingsForAuthTest(t, store, "role_operator")
			client := fakeDirectoryClient{
				user: UserEntry{
					ExternalID:       "guid-alice",
					DN:               "CN=Alice,OU=Users,DC=example,DC=com",
					Username:         "alice",
					DisplayName:      "Alice",
					Email:            "alice@example.com",
					PrimaryGroupName: "Operators",
				},
				searchErr: tc.clientErr,
			}
			if tc.name == "bad password" {
				client.searchErr = nil
				client.authErr = tc.clientErr
			}
			service := newDirectoryAuthServiceTestService(store, client)

			_, err := service.Authenticate(context.Background(), LoginRequest{Username: "alice", Password: "secret"})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("authenticate err=%v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestAuthServiceMapsLowestPriorityGroupRole(t *testing.T) {
	store, sqlDB := newDirectoryStoreTestStore(t)
	enableDirectorySettingsForAuthTest(t, store, "")
	createDirectoryAuthTestRole(t, sqlDB, "role_viewer", "viewer", "active")
	createDirectoryAuthTestMapping(t, store, "map_viewer", "name", "Viewers", "role_viewer", 30)
	createDirectoryAuthTestMapping(t, store, "map_admin", "name", "Admins", "role_admin", 10)
	service := newDirectoryAuthServiceTestService(store, fakeDirectoryClient{
		user: UserEntry{
			ExternalID:  "guid-alice",
			DN:          "CN=Alice,OU=Users,DC=example,DC=com",
			Username:    "alice",
			DisplayName: "Alice",
			Email:       "alice@example.com",
		},
		groups: []GroupEntry{
			{DN: "CN=Viewers,OU=Groups,DC=example,DC=com", Name: "Viewers"},
			{DN: "CN=Admins,OU=Groups,DC=example,DC=com", Name: "Admins"},
		},
	})

	result, err := service.Authenticate(context.Background(), LoginRequest{Username: "alice", Password: "secret"})
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if result.RoleID != "role_admin" || result.RoleCode != "admin" {
		t.Fatalf("mapped role=%s/%s, want role_admin/admin", result.RoleID, result.RoleCode)
	}
}

func TestAuthServiceUsesDefaultRoleWhenNoGroupMappingMatches(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)
	enableDirectorySettingsForAuthTest(t, store, "role_operator")
	service := newDirectoryAuthServiceTestService(store, fakeDirectoryClient{
		user: UserEntry{
			ExternalID:  "guid-bob",
			DN:          "CN=Bob,OU=Users,DC=example,DC=com",
			Username:    "bob",
			DisplayName: "Bob",
		},
		groups: []GroupEntry{{DN: "CN=Unmapped,OU=Groups,DC=example,DC=com", Name: "Unmapped"}},
	})

	result, err := service.Authenticate(context.Background(), LoginRequest{Username: "bob", Password: "secret"})
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if result.RoleID != "role_operator" || result.RoleCode != "operator" {
		t.Fatalf("default role=%s/%s, want role_operator/operator", result.RoleID, result.RoleCode)
	}
}

func TestAuthServicePassesDecodedBindPasswordToClient(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)
	enableDirectorySettingsForAuthTest(t, store, "role_operator")
	client := &capturingDirectoryClient{
		fakeDirectoryClient: fakeDirectoryClient{
			user: UserEntry{
				ExternalID: "guid-alice",
				DN:         "CN=Alice,OU=Users,DC=example,DC=com",
				Username:   "alice",
			},
		},
	}
	service := newDirectoryAuthServiceTestService(store, client)

	if _, err := service.Authenticate(context.Background(), LoginRequest{Username: "alice", Password: "secret"}); err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if client.searchSettings.BindPassword != "bind-password" || client.authSettings.BindPassword != "bind-password" || client.groupSettings.BindPassword != "bind-password" {
		t.Fatalf("expected decoded bind password in internal client settings, got search=%q auth=%q groups=%q", client.searchSettings.BindPassword, client.authSettings.BindPassword, client.groupSettings.BindPassword)
	}
	loaded, err := store.GetSettings(context.Background())
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if loaded.BindPassword != "" || !loaded.BindPasswordSet {
		t.Fatalf("public settings should still mask bind password: %+v", loaded)
	}
}

func TestAuthServiceRejectsWhenNoRoleCanBeResolved(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)
	enableDirectorySettingsForAuthTest(t, store, "")
	service := newDirectoryAuthServiceTestService(store, fakeDirectoryClient{
		user: UserEntry{
			ExternalID: "guid-bob",
			DN:         "CN=Bob,OU=Users,DC=example,DC=com",
			Username:   "bob",
		},
	})

	_, err := service.Authenticate(context.Background(), LoginRequest{Username: "bob", Password: "secret"})
	if !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("authenticate err=%v, want ErrAccessDenied", err)
	}
}

func TestAuthServiceRejectsDisabledShadowUserAndRole(t *testing.T) {
	t.Run("disabled shadow user", func(t *testing.T) {
		store, sqlDB := newDirectoryStoreTestStore(t)
		enableDirectorySettingsForAuthTest(t, store, "role_operator")
		seedDirectoryAuthShadowUser(t, sqlDB, "usr_disabled", "guid-alice", "disabled", "role_operator")
		service := newDirectoryAuthServiceTestService(store, fakeDirectoryClient{
			user: UserEntry{
				ExternalID: "guid-alice",
				DN:         "CN=Alice,OU=Users,DC=example,DC=com",
				Username:   "alice",
			},
		})

		_, err := service.Authenticate(context.Background(), LoginRequest{Username: "alice", Password: "secret"})
		if !errors.Is(err, ErrShadowUserDisabled) {
			t.Fatalf("authenticate err=%v, want ErrShadowUserDisabled", err)
		}
	})

	t.Run("disabled mapped role", func(t *testing.T) {
		store, sqlDB := newDirectoryStoreTestStore(t)
		enableDirectorySettingsForAuthTest(t, store, "role_operator")
		if _, err := sqlDB.Exec(`UPDATE roles SET status = 'disabled' WHERE id = 'role_operator'`); err != nil {
			t.Fatalf("disable role: %v", err)
		}
		service := newDirectoryAuthServiceTestService(store, fakeDirectoryClient{
			user: UserEntry{
				ExternalID: "guid-bob",
				DN:         "CN=Bob,OU=Users,DC=example,DC=com",
				Username:   "bob",
			},
		})

		_, err := service.Authenticate(context.Background(), LoginRequest{Username: "bob", Password: "secret"})
		if !errors.Is(err, ErrAccessDenied) {
			t.Fatalf("authenticate err=%v, want ErrAccessDenied", err)
		}
	})
}

func TestAuthServiceCreatesAndUpdatesShadowUser(t *testing.T) {
	store, sqlDB := newDirectoryStoreTestStore(t)
	enableDirectorySettingsForAuthTest(t, store, "role_operator")
	client := fakeDirectoryClient{
		user: UserEntry{
			ExternalID:  "guid-alice",
			DN:          "CN=Alice,OU=Users,DC=example,DC=com",
			Username:    "alice",
			DisplayName: "Alice",
			Email:       "alice@example.com",
		},
	}
	service := newDirectoryAuthServiceTestService(store, client)

	first, err := service.Authenticate(context.Background(), LoginRequest{Username: "alice", Password: "secret"})
	if err != nil {
		t.Fatalf("first authenticate: %v", err)
	}
	if first.UserID == "" || first.ExternalID != "guid-alice" || first.UserDN != "CN=Alice,OU=Users,DC=example,DC=com" {
		t.Fatalf("unexpected first result: %+v", first)
	}
	assertDirectoryAuthUserRow(t, sqlDB, "guid-alice", "alice", "Alice", "alice@example.com", "role_operator", 1700000000000)

	service.Client = fakeDirectoryClient{
		user: UserEntry{
			ExternalID:  "guid-alice",
			DN:          "CN=Alice Renamed,OU=Users,DC=example,DC=com",
			Username:    "alice.renamed",
			DisplayName: "Alice Renamed",
			Email:       "alice.renamed@example.com",
		},
	}
	second, err := service.Authenticate(context.Background(), LoginRequest{Username: "alice.renamed", Password: "secret"})
	if err != nil {
		t.Fatalf("second authenticate: %v", err)
	}
	if second.UserID != first.UserID {
		t.Fatalf("shadow user id changed: first=%s second=%s", first.UserID, second.UserID)
	}
	assertDirectoryAuthUserRow(t, sqlDB, "guid-alice", "alice.renamed", "Alice Renamed", "alice.renamed@example.com", "role_operator", 1700000000000)
}

type fakeDirectoryClient struct {
	user      UserEntry
	groups    []GroupEntry
	searchErr error
	authErr   error
	groupsErr error
}

type capturingDirectoryClient struct {
	fakeDirectoryClient
	searchSettings Settings
	authSettings   Settings
	groupSettings  Settings
}

func (c *capturingDirectoryClient) SearchUser(ctx context.Context, settings Settings, username string) (UserEntry, error) {
	c.searchSettings = settings
	return c.fakeDirectoryClient.SearchUser(ctx, settings, username)
}

func (c *capturingDirectoryClient) AuthenticateUser(ctx context.Context, settings Settings, userDN string, password string) error {
	c.authSettings = settings
	return c.fakeDirectoryClient.AuthenticateUser(ctx, settings, userDN, password)
}

func (c *capturingDirectoryClient) ListGroups(ctx context.Context, settings Settings, userDN string) ([]GroupEntry, error) {
	c.groupSettings = settings
	return c.fakeDirectoryClient.ListGroups(ctx, settings, userDN)
}

func (c fakeDirectoryClient) SearchUser(context.Context, Settings, string) (UserEntry, error) {
	return c.user, c.searchErr
}

func (c fakeDirectoryClient) AuthenticateUser(context.Context, Settings, string, string) error {
	return c.authErr
}

func (c fakeDirectoryClient) ListGroups(context.Context, Settings, string) ([]GroupEntry, error) {
	return c.groups, c.groupsErr
}

func (c fakeDirectoryClient) TestConnection(context.Context, Settings) error {
	return nil
}

func newDirectoryAuthServiceTestService(store *Store, client Client) AuthService {
	return AuthService{
		Store:  store,
		DB:     store.sqlDB,
		Client: client,
		NowMillis: func(context.Context) int64 {
			return 1700000000000
		},
		RandomID: func(prefix string) (string, error) {
			return prefix + "_generated", nil
		},
	}
}

func enableDirectorySettingsForAuthTest(t *testing.T, store *Store, defaultRoleID string) {
	t.Helper()
	_, err := store.SaveSettings(context.Background(), validDirectorySettings(func(settings *Settings) {
		settings.DefaultRoleID = defaultRoleID
	}))
	if err != nil {
		t.Fatalf("enable directory settings: %v", err)
	}
}

func createDirectoryAuthTestRole(t *testing.T, sqlDB *sql.DB, id, code, status string) {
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
		t.Fatalf("create auth test role %s: %v", id, err)
	}
}

func createDirectoryAuthTestMapping(t *testing.T, store *Store, id, matchType, groupValue, roleID string, priority int64) {
	t.Helper()
	if err := store.CreateRoleMapping(context.Background(), RoleMapping{
		ID:             id,
		GroupMatchType: matchType,
		GroupValue:     groupValue,
		RoleID:         roleID,
		Priority:       priority,
		Enabled:        true,
	}); err != nil {
		t.Fatalf("create role mapping %s: %v", id, err)
	}
}

func seedDirectoryAuthShadowUser(t *testing.T, sqlDB *sql.DB, id, externalID, status, roleID string) {
	t.Helper()
	roleCode := directoryAuthTestRoleCode(t, sqlDB, roleID)
	_, err := sqlDB.Exec(`
INSERT INTO users (
  id, username, password_hash, role, display_name, description, role_id, is_system,
  status, token_version, password_changed_at, created_at, updated_at, last_login_at,
  source, external_id, external_dn, external_username, email, last_directory_login_at
) VALUES (?, ?, 'directory-managed', ?, ?, '', ?, 0, ?, 1, NULL, 1000, 1000, NULL, 'ldap', ?, ?, ?, '', 0)`,
		id,
		"shadow-"+externalID,
		roleCode,
		"Shadow "+externalID,
		roleID,
		status,
		externalID,
		"CN="+externalID+",OU=Users,DC=example,DC=com",
		"shadow-"+externalID,
	)
	if err != nil {
		t.Fatalf("seed shadow user: %v", err)
	}
}

func assertDirectoryAuthUserRow(t *testing.T, sqlDB *sql.DB, externalID, username, displayName, email, roleID string, lastDirectoryLoginAt int64) {
	t.Helper()
	var got struct {
		id                   string
		username             string
		displayName          sql.NullString
		email                string
		roleID               sql.NullString
		source               string
		lastDirectoryLoginAt int64
	}
	err := sqlDB.QueryRow(`
SELECT id, username, display_name, email, role_id, source, last_directory_login_at
FROM users
WHERE external_id = ?`,
		externalID,
	).Scan(&got.id, &got.username, &got.displayName, &got.email, &got.roleID, &got.source, &got.lastDirectoryLoginAt)
	if err != nil {
		t.Fatalf("query shadow user: %v", err)
	}
	if got.username != username || got.displayName.String != displayName || got.email != email || got.roleID.String != roleID || got.source != "ldap" || got.lastDirectoryLoginAt != lastDirectoryLoginAt {
		t.Fatalf("unexpected shadow user row: %+v", got)
	}
}

func directoryAuthTestRoleCode(t *testing.T, sqlDB *sql.DB, roleID string) string {
	t.Helper()
	var code string
	if err := sqlDB.QueryRow(`SELECT code FROM roles WHERE id = ?`, roleID).Scan(&code); err != nil {
		t.Fatalf("query role code %s: %v", roleID, err)
	}
	return code
}
