package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	serveriam "workstation-cfn/internal/server/iam"
)

type managedUserPayload struct {
	ID          string   `json:"id"`
	Username    string   `json:"username"`
	DisplayName string   `json:"display_name"`
	Description string   `json:"description"`
	RoleID      string   `json:"role_id"`
	RoleCode    string   `json:"role_code"`
	RoleName    string   `json:"role_name"`
	Status      string   `json:"status"`
	Permissions []string `json:"permissions"`
	IsSystem    bool     `json:"is_system"`
}

type managedRolePayload struct {
	ID                string   `json:"id"`
	Code              string   `json:"code"`
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	IsBuiltin         bool     `json:"is_builtin"`
	Status            string   `json:"status"`
	PermissionVersion int64    `json:"permission_version"`
	Permissions       []string `json:"permissions"`
}

func TestAdminCanCreateAndUpdateUser(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	adminToken := bootstrapAdmin(t, handler)

	var created managedUserPayload
	postJSON(t, handler, "/api/v1/users", adminToken, map[string]any{
		"username":     "alice",
		"display_name": "Alice Ops",
		"description":  "Primary operations user",
		"password":     "ChangeMe123!",
		"role_id":      "role_operator",
	}, http.StatusCreated, &created)
	if created.ID == "" || created.RoleID != "role_operator" || created.RoleCode != "operator" || created.Description != "Primary operations user" {
		t.Fatalf("unexpected created user: %+v", created)
	}

	var listed []managedUserPayload
	getJSON(t, handler, "/api/v1/users", adminToken, &listed)
	found := false
	for _, user := range listed {
		if user.ID == created.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected created user in list, got %+v", listed)
	}

	var updated managedUserPayload
	patchJSON(t, handler, "/api/v1/users/"+created.ID, adminToken, map[string]any{
		"display_name": "Alice Viewer",
		"description":  "Read-only fallback user",
		"role_id":      "role_viewer",
	}, http.StatusOK, &updated)
	if updated.DisplayName != "Alice Viewer" || updated.RoleID != "role_viewer" || updated.RoleCode != "viewer" || updated.Description != "Read-only fallback user" {
		t.Fatalf("unexpected updated user: %+v", updated)
	}

	var fetched managedUserPayload
	getJSON(t, handler, "/api/v1/users/"+created.ID, adminToken, &fetched)
	if fetched.DisplayName != "Alice Viewer" || fetched.RoleID != "role_viewer" || fetched.Description != "Read-only fallback user" {
		t.Fatalf("expected fetched user to reflect update, got %+v", fetched)
	}
}

func TestDisableResetPasswordAndLogoutAllInvalidateUserSessions(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	admin := bootstrapAuthSession(t, handler)
	var created managedUserPayload
	postJSON(t, handler, "/api/v1/users", admin.AccessToken, map[string]any{
		"username":     "bob",
		"display_name": "Bob Ops",
		"password":     "ChangeMe123!",
		"role_id":      "role_operator",
	}, http.StatusCreated, &created)

	operator := loginAuthSession(t, handler, "bob", "ChangeMe123!")
	postJSON(t, handler, "/api/v1/users/"+created.ID+"/logout-all", admin.AccessToken, map[string]any{}, http.StatusOK, nil)
	assertUnauthorized(t, request(t, handler, "/api/v1/auth/me", http.MethodGet, operator.AccessToken, nil))
	assertUnauthorized(t, requestWithCookies(t, handler, "/api/v1/auth/refresh", http.MethodPost, "", []*http.Cookie{operator.RefreshCookie}, []byte(`{}`)))

	operator = loginAuthSession(t, handler, "bob", "ChangeMe123!")
	postJSON(t, handler, "/api/v1/users/"+created.ID+"/reset-password", admin.AccessToken, map[string]any{
		"password": "NewPass123!",
	}, http.StatusOK, nil)
	assertUnauthorized(t, request(t, handler, "/api/v1/auth/me", http.MethodGet, operator.AccessToken, nil))
	assertUnauthorized(t, requestWithCookies(t, handler, "/api/v1/auth/refresh", http.MethodPost, "", []*http.Cookie{operator.RefreshCookie}, []byte(`{}`)))
	assertUnauthorized(t, request(t, handler, "/api/v1/auth/login", http.MethodPost, "", []byte(`{"username":"bob","password":"ChangeMe123!"}`)))

	operator = loginAuthSession(t, handler, "bob", "NewPass123!")
	postJSON(t, handler, "/api/v1/users/"+created.ID+"/disable", admin.AccessToken, map[string]any{}, http.StatusOK, nil)
	assertUnauthorized(t, request(t, handler, "/api/v1/auth/me", http.MethodGet, operator.AccessToken, nil))
	assertUnauthorized(t, request(t, handler, "/api/v1/auth/login", http.MethodPost, "", []byte(`{"username":"bob","password":"NewPass123!"}`)))

	postJSON(t, handler, "/api/v1/users/"+created.ID+"/enable", admin.AccessToken, map[string]any{}, http.StatusOK, nil)
	operator = loginAuthSession(t, handler, "bob", "NewPass123!")
	if operator.AccessToken == "" {
		t.Fatal("expected re-enabled user to log in")
	}
}

func TestCannotDisableOrDemoteLastActiveAdmin(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	var bootstrap struct {
		User apiUser `json:"user"`
	}
	postJSON(t, handler, "/api/v1/auth/bootstrap", "", map[string]string{
		"username": "admin",
		"password": "ChangeMe123!",
	}, http.StatusCreated, &bootstrap)
	adminToken := loginAccessToken(t, handler, "admin", "ChangeMe123!")

	res := request(t, handler, "/api/v1/users/"+bootstrap.User.ID+"/disable", http.MethodPost, adminToken, []byte(`{}`))
	if res.Code != http.StatusConflict {
		t.Fatalf("expected disabling last admin to conflict, got %d body=%s", res.Code, res.Body.String())
	}

	res = request(t, handler, "/api/v1/users/"+bootstrap.User.ID, http.MethodPatch, adminToken, []byte(`{"role_id":"role_operator"}`))
	if res.Code != http.StatusConflict {
		t.Fatalf("expected demoting last admin to conflict, got %d body=%s", res.Code, res.Body.String())
	}
}

func TestSystemAdminCannotBeEditedOrDeleted(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	var bootstrap struct {
		User apiUser `json:"user"`
	}
	postJSON(t, handler, "/api/v1/auth/bootstrap", "", map[string]string{
		"username": "admin",
		"password": "ChangeMe123!",
	}, http.StatusCreated, &bootstrap)
	adminToken := loginAccessToken(t, handler, "admin", "ChangeMe123!")

	for _, req := range []struct {
		name   string
		method string
		path   string
		body   []byte
	}{
		{
			name:   "patch",
			method: http.MethodPatch,
			path:   "/api/v1/users/" + bootstrap.User.ID,
			body:   []byte(`{"display_name":"Changed Admin","description":"Changed"}`),
		},
		{
			name:   "reset-password",
			method: http.MethodPost,
			path:   "/api/v1/users/" + bootstrap.User.ID + "/reset-password",
			body:   []byte(`{"password":"AnotherPass123!"}`),
		},
		{
			name:   "disable",
			method: http.MethodPost,
			path:   "/api/v1/users/" + bootstrap.User.ID + "/disable",
			body:   []byte(`{}`),
		},
		{
			name:   "delete",
			method: http.MethodDelete,
			path:   "/api/v1/users/" + bootstrap.User.ID,
		},
	} {
		res := request(t, handler, req.path, req.method, adminToken, req.body)
		if res.Code != http.StatusConflict {
			t.Fatalf("%s expected conflict, got %d body=%s", req.name, res.Code, res.Body.String())
		}
	}
}

func TestAdminCanDeleteUser(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	adminToken := bootstrapAdmin(t, handler)

	var created managedUserPayload
	postJSON(t, handler, "/api/v1/users", adminToken, map[string]any{
		"username":     "erin",
		"display_name": "Erin Ops",
		"description":  "Disposable user",
		"password":     "ChangeMe123!",
		"role_id":      "role_operator",
	}, http.StatusCreated, &created)

	res := request(t, handler, "/api/v1/users/"+created.ID, http.MethodDelete, adminToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected user delete ok, got %d body=%s", res.Code, res.Body.String())
	}

	res = request(t, handler, "/api/v1/users/"+created.ID, http.MethodGet, adminToken, nil)
	if res.Code != http.StatusNotFound {
		t.Fatalf("expected deleted user detail 404, got %d body=%s", res.Code, res.Body.String())
	}

	var listed []managedUserPayload
	getJSON(t, handler, "/api/v1/users", adminToken, &listed)
	for _, user := range listed {
		if user.ID == created.ID {
			t.Fatalf("deleted user should not appear in list: %+v", listed)
		}
	}

	res = request(t, handler, "/api/v1/auth/login", http.MethodPost, "", []byte(`{"username":"erin","password":"ChangeMe123!"}`))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected deleted user login to fail, got %d body=%s", res.Code, res.Body.String())
	}
}

func TestPermissionCatalogAndBuiltinRolesVisible(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	adminToken := bootstrapAdmin(t, handler)

	var permissions []string
	getJSON(t, handler, "/api/v1/permission-catalog", adminToken, &permissions)
	if len(permissions) != len(serveriam.PermissionCatalog()) {
		t.Fatalf("expected full permission catalog, got %+v", permissions)
	}
	if !containsString(permissions, "topology:view") {
		t.Fatalf("expected topology:view in permission catalog, got %+v", permissions)
	}

	var roles []managedRolePayload
	getJSON(t, handler, "/api/v1/roles", adminToken, &roles)
	if len(roles) < 3 {
		t.Fatalf("expected builtin roles, got %+v", roles)
	}
	adminFound := false
	for _, role := range roles {
		if role.Code == "admin" {
			adminFound = true
			if !role.IsBuiltin || len(role.Permissions) != len(serveriam.PermissionCatalog()) {
				t.Fatalf("unexpected builtin admin role payload: %+v", role)
			}
		}
		if role.Code == "admin" || role.Code == "operator" || role.Code == "viewer" {
			if !containsString(role.Permissions, "topology:view") {
				t.Fatalf("expected builtin role %s to include topology:view, got %+v", role.Code, role.Permissions)
			}
		}
	}
	if !adminFound {
		t.Fatalf("expected admin role in list, got %+v", roles)
	}
}

func TestCustomRoleCanBeCreatedClonedAndUpdated(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	adminToken := bootstrapAdmin(t, handler)

	var created managedRolePayload
	postJSON(t, handler, "/api/v1/roles", adminToken, map[string]any{
		"code":        "ops_lite",
		"name":        "Ops Lite",
		"description": "Limited operator role",
		"permissions": []string{permDashboardView, permNodesView},
	}, http.StatusCreated, &created)
	if created.ID == "" || created.IsBuiltin || len(created.Permissions) != 2 {
		t.Fatalf("unexpected created role: %+v", created)
	}

	var cloned managedRolePayload
	postJSON(t, handler, "/api/v1/roles/"+created.ID+"/clone", adminToken, map[string]any{
		"code": "ops_clone",
		"name": "Ops Clone",
	}, http.StatusCreated, &cloned)
	if cloned.ID == "" || cloned.Code != "ops_clone" || len(cloned.Permissions) != len(created.Permissions) {
		t.Fatalf("unexpected cloned role: %+v", cloned)
	}

	var updated managedRolePayload
	patchJSON(t, handler, "/api/v1/roles/"+cloned.ID, adminToken, map[string]any{
		"name":        "Ops Clone Updated",
		"description": "Updated clone",
		"permissions": []string{permDashboardView, permNodesView, permServicesView},
		"status":      "disabled",
	}, http.StatusOK, &updated)
	if updated.Name != "Ops Clone Updated" || updated.Status != "disabled" || len(updated.Permissions) != 3 {
		t.Fatalf("unexpected updated role: %+v", updated)
	}

	var fetched managedRolePayload
	getJSON(t, handler, "/api/v1/roles/"+cloned.ID, adminToken, &fetched)
	if fetched.Status != "disabled" || len(fetched.Permissions) != 3 {
		t.Fatalf("expected fetched role to reflect update, got %+v", fetched)
	}
}

func TestDisabledCustomRoleBlocksLoginAndRefresh(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	adminToken := bootstrapAdmin(t, handler)

	var role managedRolePayload
	postJSON(t, handler, "/api/v1/roles", adminToken, map[string]any{
		"code":        "temp_ops",
		"name":        "Temp Ops",
		"description": "Temporary role",
		"permissions": []string{permDashboardView, permNodesView},
	}, http.StatusCreated, &role)

	var user managedUserPayload
	postJSON(t, handler, "/api/v1/users", adminToken, map[string]any{
		"username":     "carol",
		"display_name": "Carol",
		"password":     "ChangeMe123!",
		"role_id":      role.ID,
	}, http.StatusCreated, &user)

	session := loginAuthSession(t, handler, "carol", "ChangeMe123!")
	patchJSON(t, handler, "/api/v1/roles/"+role.ID, adminToken, map[string]any{
		"status":      "disabled",
		"permissions": role.Permissions,
	}, http.StatusOK, nil)

	assertUnauthorized(t, request(t, handler, "/api/v1/auth/me", http.MethodGet, session.AccessToken, nil))
	assertUnauthorized(t, request(t, handler, "/api/v1/auth/login", http.MethodPost, "", []byte(`{"username":"carol","password":"ChangeMe123!"}`)))
	assertUnauthorized(t, requestWithCookies(t, handler, "/api/v1/auth/refresh", http.MethodPost, "", []*http.Cookie{session.RefreshCookie}, []byte(`{}`)))
}

func TestBuiltinRoleCannotBeEditedOrDeleted(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	adminToken := bootstrapAdmin(t, handler)

	res := request(t, handler, "/api/v1/roles/role_admin", http.MethodPatch, adminToken, []byte(`{"name":"Changed","permissions":["dashboard:view"]}`))
	if res.Code != http.StatusConflict {
		t.Fatalf("expected builtin role update blocked, got %d body=%s", res.Code, res.Body.String())
	}

	res = request(t, handler, "/api/v1/roles/role_admin", http.MethodDelete, adminToken, nil)
	if res.Code != http.StatusConflict {
		t.Fatalf("expected builtin role delete blocked, got %d body=%s", res.Code, res.Body.String())
	}
}

func TestRoleInUseCannotBeDeleted(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)

	adminToken := bootstrapAdmin(t, handler)

	var role managedRolePayload
	postJSON(t, handler, "/api/v1/roles", adminToken, map[string]any{
		"code":        "used_role",
		"name":        "Used Role",
		"description": "Role in use",
		"permissions": []string{permDashboardView},
	}, http.StatusCreated, &role)

	postJSON(t, handler, "/api/v1/users", adminToken, map[string]any{
		"username":     "dave",
		"display_name": "Dave",
		"password":     "ChangeMe123!",
		"role_id":      role.ID,
	}, http.StatusCreated, nil)

	res := request(t, handler, "/api/v1/roles/"+role.ID, http.MethodDelete, adminToken, nil)
	if res.Code != http.StatusConflict {
		t.Fatalf("expected role in use delete blocked, got %d body=%s", res.Code, res.Body.String())
	}
}

type authSessionForTest struct {
	AccessToken   string
	RefreshCookie *http.Cookie
}

func bootstrapAuthSession(t *testing.T, handler http.Handler) authSessionForTest {
	t.Helper()
	var setup struct {
		AccessToken string `json:"access_token"`
	}
	res := postJSONResponse(t, handler, "/api/v1/auth/bootstrap", "", nil, map[string]string{
		"username": "admin",
		"password": "ChangeMe123!",
	}, http.StatusCreated, &setup)
	return authSessionForTest{
		AccessToken:   setup.AccessToken,
		RefreshCookie: findCookie(t, res.Result().Cookies(), refreshCookieName),
	}
}

func loginAuthSession(t *testing.T, handler http.Handler, username, password string) authSessionForTest {
	t.Helper()
	var login struct {
		AccessToken string `json:"access_token"`
	}
	res := postJSONResponse(t, handler, "/api/v1/auth/login", "", nil, map[string]string{
		"username": username,
		"password": password,
	}, http.StatusOK, &login)
	return authSessionForTest{
		AccessToken:   login.AccessToken,
		RefreshCookie: findCookie(t, res.Result().Cookies(), refreshCookieName),
	}
}

func assertUnauthorized(t *testing.T, res *httptest.ResponseRecorder) {
	t.Helper()
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized, got %d body=%s", res.Code, res.Body.String())
	}
}

func containsString(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

