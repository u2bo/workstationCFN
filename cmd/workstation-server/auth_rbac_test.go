package main

import (
	"database/sql"
	"net/http"
	"path/filepath"
	"testing"

	dbq "workstation-cfn/internal/db"
	serveriam "workstation-cfn/internal/server/iam"
)

func TestNewAppAppliesAuthRbacSchemaMigrations(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	for _, table := range []string{"roles", "role_permissions"} {
		if !tableExists(t, app.sqlDB, table) {
			t.Fatalf("expected table %q to exist after migrations", table)
		}
	}

	for _, column := range []string{"display_name", "role_id", "status", "token_version", "password_changed_at", "description", "is_system"} {
		if !columnExists(t, app.sqlDB, "users", column) {
			t.Fatalf("expected users.%s to exist after migrations", column)
		}
	}

	for _, column := range []string{"last_used_at", "user_agent", "ip_address"} {
		if !columnExists(t, app.sqlDB, "sessions", column) {
			t.Fatalf("expected sessions.%s to exist after migrations", column)
		}
	}
}

func TestNewAppCanRestartAfterApplyingAuthRbacMigrations(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")

	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("first new app: %v", err)
	}
	_ = app.Close()

	app, err = newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("second new app should reuse existing database without migration errors: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
}

func TestBuiltinRolesSeededOnStartup(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	type roleRow struct {
		ID                string
		Code              string
		IsBuiltin         int64
		Status            string
		PermissionVersion int64
	}

	rows, err := app.sqlDB.Query(`SELECT id, code, is_builtin, status, permission_version FROM roles ORDER BY code`)
	if err != nil {
		t.Fatalf("query roles: %v", err)
	}
	defer rows.Close()

	var roles []roleRow
	for rows.Next() {
		var role roleRow
		if err := rows.Scan(&role.ID, &role.Code, &role.IsBuiltin, &role.Status, &role.PermissionVersion); err != nil {
			t.Fatalf("scan role: %v", err)
		}
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate roles: %v", err)
	}
	if len(roles) != 3 {
		t.Fatalf("expected 3 builtin roles, got %d (%+v)", len(roles), roles)
	}

	want := map[string]string{
		"admin":    "role_admin",
		"operator": "role_operator",
		"viewer":   "role_viewer",
	}
	for _, role := range roles {
		if want[role.Code] != role.ID {
			t.Fatalf("unexpected role identity for %s: %+v", role.Code, role)
		}
		if role.IsBuiltin != 1 {
			t.Fatalf("expected %s to be builtin, got %+v", role.Code, role)
		}
		if role.Status != "active" {
			t.Fatalf("expected %s active, got %+v", role.Code, role)
		}
		if role.PermissionVersion != 1 {
			t.Fatalf("expected %s permission version 1, got %+v", role.Code, role)
		}
	}

	var adminPermCount int64
	if err := app.sqlDB.QueryRow(`SELECT COUNT(*) FROM role_permissions WHERE role_id = ?`, "role_admin").Scan(&adminPermCount); err != nil {
		t.Fatalf("count admin permissions: %v", err)
	}
	if adminPermCount != int64(len(serveriam.PermissionCatalog())) {
		t.Fatalf("expected admin to have %d permissions, got %d", len(serveriam.PermissionCatalog()), adminPermCount)
	}
}

func TestBuiltinRolesAreReadableThroughQueries(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	role, err := app.queries.GetRoleByCode(contextBackground(), "admin")
	if err != nil {
		t.Fatalf("get admin role by code: %v", err)
	}
	if role.ID != "role_admin" || role.IsBuiltin != 1 {
		t.Fatalf("unexpected admin role: %+v", role)
	}

	perms, err := app.queries.ListRolePermissions(contextBackground(), role.ID)
	if err != nil {
		t.Fatalf("list admin permissions: %v", err)
	}
	if len(perms) != len(serveriam.PermissionCatalog()) {
		t.Fatalf("expected %d admin permissions, got %d", len(serveriam.PermissionCatalog()), len(perms))
	}
}

func TestBuiltinRoleSeedAddsNewPermissionsAndInvalidatesStaleTokens(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}

	if _, err := app.sqlDB.Exec(`DELETE FROM role_permissions WHERE permission_code LIKE 'queues:%'`); err != nil {
		t.Fatalf("simulate old builtin role permissions: %v", err)
	}
	if _, err := app.sqlDB.Exec(`UPDATE roles SET permission_version = 1 WHERE is_builtin = 1`); err != nil {
		t.Fatalf("reset builtin role versions: %v", err)
	}

	handler := controlPlaneHandler(app)
	var setup struct {
		User        apiUser `json:"user"`
		AccessToken string  `json:"access_token"`
	}
	postJSON(t, handler, "/api/v1/auth/bootstrap", "", map[string]string{
		"username": "admin",
		"password": "ChangeMe123!",
	}, http.StatusCreated, &setup)
	if permissionListHas(setup.User.Permissions, permQueuesView) {
		t.Fatalf("expected old token snapshot to lack queue permissions, got %+v", setup.User.Permissions)
	}
	oldToken := setup.AccessToken

	if err := app.Close(); err != nil {
		t.Fatalf("close first app: %v", err)
	}

	app, err = newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("reopen app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler = controlPlaneHandler(app)

	for roleID, wantPermissions := range map[string][]string{
		"role_admin":    {permQueuesView, permQueuesCreate, permQueuesUpdate, permQueuesDelete, permQueuesPause, permQueuesOperateTasks},
		"role_operator": {permQueuesView, permQueuesCreate, permQueuesUpdate, permQueuesPause, permQueuesOperateTasks},
		"role_viewer":   {permQueuesView},
	} {
		for _, permissionCode := range wantPermissions {
			var count int
			if err := app.sqlDB.QueryRow(`SELECT COUNT(*) FROM role_permissions WHERE role_id = ? AND permission_code = ?`, roleID, permissionCode).Scan(&count); err != nil {
				t.Fatalf("query %s %s permission: %v", roleID, permissionCode, err)
			}
			if count != 1 {
				t.Fatalf("expected %s to have %s after builtin role sync, got %d", roleID, permissionCode, count)
			}
		}

		var version int64
		if err := app.sqlDB.QueryRow(`SELECT permission_version FROM roles WHERE id = ?`, roleID).Scan(&version); err != nil {
			t.Fatalf("query %s version: %v", roleID, err)
		}
		if version != 2 {
			t.Fatalf("expected %s permission version to bump to 2 after permission sync, got %d", roleID, version)
		}
	}

	res := request(t, handler, "/api/v1/auth/me", http.MethodGet, oldToken, nil)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected stale access token rejected after builtin role permission sync, got %d body=%s", res.Code, res.Body.String())
	}

	var login authResponse
	postJSON(t, handler, "/api/v1/auth/login", "", map[string]string{
		"username": "admin",
		"password": "ChangeMe123!",
	}, http.StatusOK, &login)
	if !permissionListHas(login.User.Permissions, permQueuesView) {
		t.Fatalf("expected fresh login to include queue permissions, got %+v", login.User.Permissions)
	}
}

func TestViewerCannotJoinDeleteOrDeploy(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	createManagedUserForTest(t, app, "viewer1", "ChangeMe123!", "viewer")
	viewerToken := loginAccessToken(t, handler, "viewer1", "ChangeMe123!")

	res := request(t, handler, "/api/v1/dashboard/overview", http.MethodGet, viewerToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected viewer to access dashboard, got %d body=%s", res.Code, res.Body.String())
	}

	body := []byte(`{"name":"blocked","expires_in_minutes":60}`)
	res = request(t, handler, "/api/v1/nodes/join-token", http.MethodPost, viewerToken, body)
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected viewer join-token forbidden, got %d body=%s", res.Code, res.Body.String())
	}

	res = request(t, handler, "/api/v1/nodes/"+registered.NodeID, http.MethodDelete, viewerToken, nil)
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected viewer node delete forbidden, got %d body=%s", res.Code, res.Body.String())
	}

	res = request(t, handler, "/api/v1/services", http.MethodPost, viewerToken, []byte(`{
		"template_id":"tpl_ollama",
		"node_id":"`+registered.NodeID+`",
		"parameters":{"name":"ollama-viewer","image":"ollama/ollama:latest","port":31434,"data_dir":"/data/ollama"}
	}`))
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected viewer deploy forbidden, got %d body=%s", res.Code, res.Body.String())
	}

	var created struct {
		ServiceID string `json:"service_id"`
	}
	postJSON(t, handler, "/api/v1/services", adminToken, map[string]any{
		"template_id": "tpl_ollama",
		"node_id":     registered.NodeID,
		"parameters": map[string]any{
			"name":       "ollama-admin",
			"image":      "ollama/ollama:latest",
			"port":       31434,
			"model_name": "llama3.1:8b",
			"data_dir":   "/data/ollama",
		},
	}, http.StatusCreated, &created)
	if created.ServiceID == "" {
		t.Fatal("expected admin-created service id")
	}

	res = request(t, handler, "/api/v1/services/"+created.ServiceID, http.MethodDelete, viewerToken, nil)
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected viewer service delete forbidden, got %d body=%s", res.Code, res.Body.String())
	}

	res = request(t, handler, "/api/v1/nodes/discovery/candidates", http.MethodGet, viewerToken, nil)
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected viewer discovery list forbidden, got %d body=%s", res.Code, res.Body.String())
	}

	res = request(t, handler, "/api/v1/nodes/"+registered.NodeID+"/isolate", http.MethodPost, viewerToken, []byte(`{"reason":"blocked"}`))
	if res.Code != http.StatusForbidden {
		t.Fatalf("expected viewer isolate forbidden, got %d body=%s", res.Code, res.Body.String())
	}

	var deniedCount int
	if err := app.sqlDB.QueryRow(`SELECT COUNT(*) FROM audit_events WHERE module = 'auth' AND action = 'access_denied' AND result = 'denied' AND actor_username = ?`, "viewer1").Scan(&deniedCount); err != nil {
		t.Fatalf("query access denied audit events: %v", err)
	}
	if deniedCount < 6 {
		t.Fatalf("expected viewer access denials to be audited, got %d", deniedCount)
	}
}

func TestAccessTokenRejectedAfterUserOrRoleVersionChanges(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	_ = bootstrapAdmin(t, handler)
	userID := createManagedUserForTest(t, app, "operator1", "ChangeMe123!", "operator")
	operatorToken := loginAccessToken(t, handler, "operator1", "ChangeMe123!")

	res := request(t, handler, "/api/v1/auth/me", http.MethodGet, operatorToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected initial token valid, got %d body=%s", res.Code, res.Body.String())
	}

	if _, err := app.sqlDB.Exec(`UPDATE users SET token_version = token_version + 1 WHERE id = ?`, userID); err != nil {
		t.Fatalf("bump user token_version: %v", err)
	}
	res = request(t, handler, "/api/v1/auth/me", http.MethodGet, operatorToken, nil)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected old token rejected after user version change, got %d body=%s", res.Code, res.Body.String())
	}

	operatorToken = loginAccessToken(t, handler, "operator1", "ChangeMe123!")
	if _, err := app.sqlDB.Exec(`UPDATE roles SET permission_version = permission_version + 1 WHERE id = ?`, "role_operator"); err != nil {
		t.Fatalf("bump role permission_version: %v", err)
	}
	res = request(t, handler, "/api/v1/auth/me", http.MethodGet, operatorToken, nil)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected old token rejected after role version change, got %d body=%s", res.Code, res.Body.String())
	}
}

func tableExists(t *testing.T, db *sql.DB, table string) bool {
	t.Helper()
	var name string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&name)
	if err == sql.ErrNoRows {
		return false
	}
	if err != nil {
		t.Fatalf("query sqlite_master for %s: %v", table, err)
	}
	return true
}

func columnExists(t *testing.T, db *sql.DB, table, column string) bool {
	t.Helper()
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		t.Fatalf("pragma table_info(%s): %v", table, err)
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name, typ string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			t.Fatalf("scan table_info(%s): %v", table, err)
		}
		if name == column {
			return true
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate table_info(%s): %v", table, err)
	}
	return false
}

func createManagedUserForTest(t *testing.T, app *app, username, password, roleCode string) string {
	t.Helper()
	role, err := app.queries.GetRoleByCode(contextBackground(), roleCode)
	if err != nil {
		t.Fatalf("get role %s: %v", roleCode, err)
	}
	userID, err := randomID("usr")
	if err != nil {
		t.Fatalf("random user id: %v", err)
	}
	now := contextNow(contextBackground())
	err = app.queries.CreateUser(contextBackground(), dbq.CreateUserParams{
		ID:                userID,
		Username:          username,
		PasswordHash:      passwordHash(password),
		Role:              roleCode,
		DisplayName:       sqlNullString(username),
		Description:       sqlNullString(""),
		RoleID:            sqlNullString(role.ID),
		Status:            "active",
		IsSystem:          0,
		TokenVersion:      1,
		PasswordChangedAt: sqlNullInt(now, true),
		CreatedAt:         now,
		UpdatedAt:         now,
	})
	if err != nil {
		t.Fatalf("create managed user: %v", err)
	}
	return userID
}

func loginAccessToken(t *testing.T, handler http.Handler, username, password string) string {
	t.Helper()
	var login struct {
		AccessToken string `json:"access_token"`
	}
	postJSON(t, handler, "/api/v1/auth/login", "", map[string]string{
		"username": username,
		"password": password,
	}, http.StatusOK, &login)
	if login.AccessToken == "" {
		t.Fatalf("expected access token for %s", username)
	}
	return login.AccessToken
}

func permissionListHas(permissions []string, want string) bool {
	for _, permissionCode := range permissions {
		if permissionCode == want {
			return true
		}
	}
	return false
}
