package iam

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHandlersWithAuthRejectsMissingAccessToken(t *testing.T) {
	handlers := Handlers{}
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)

	handlers.WithAuth(func(w http.ResponseWriter, r *http.Request, user AuthUser) {
		t.Fatal("expected request without token to be rejected")
	})(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d, want %d body=%s", recorder.Code, http.StatusUnauthorized, recorder.Body.String())
	}
}

func TestHandlersWithAuthAuthenticatesAccessToken(t *testing.T) {
	sqlDB := newIAMServiceTestDB(t)
	ctx := context.Background()
	seedIAMHandlersAdminRole(t, sqlDB)
	seedIAMHandlersUser(t, sqlDB, CreateUserRequest{
		ID:                "usr_1",
		Username:          "alice",
		PasswordHash:      "hash:password",
		Role:              "admin",
		DisplayName:       "Alice",
		RoleID:            "role_admin",
		Status:            "active",
		TokenVersion:      2,
		PasswordChangedAt: 1000,
		CreatedAt:         1000,
		UpdatedAt:         1000,
	})
	service := newIAMTestAuthService(sqlDB)
	sessionReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	sessionReq.RemoteAddr = "192.168.0.5:9000"
	bundle, err := service.CreateSession(ctx, "usr_1", sessionReq)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	handlers := Handlers{AuthService: service}
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+bundle.Response.AccessToken)

	handlers.WithAuth(func(w http.ResponseWriter, r *http.Request, user AuthUser) {
		if user.ID != "usr_1" {
			t.Fatalf("user.id=%q, want usr_1", user.ID)
		}
		if user.SessionID == "" {
			t.Fatal("expected authenticated session id")
		}
		w.WriteHeader(http.StatusNoContent)
	})(recorder, req)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status=%d, want %d body=%s", recorder.Code, http.StatusNoContent, recorder.Body.String())
	}
}

func TestHandlersRegisterRoutesBootstrapFlow(t *testing.T) {
	sqlDB := newIAMServiceTestDB(t)
	seedIAMHandlersAdminRole(t, sqlDB)
	handlers := Handlers{
		DB:           sqlDB,
		AuthService:  newIAMTestAuthService(sqlDB),
		PasswordHash: func(value string) string { return "hash:" + value },
		CookieConfig: RefreshCookieConfig{SameSite: http.SameSiteLaxMode, RefreshTokenTTL: 7 * 24 * time.Hour},
	}
	mux := http.NewServeMux()
	handlers.RegisterRoutes(mux)

	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/bootstrap", nil)
	getRecorder := httptest.NewRecorder()
	mux.ServeHTTP(getRecorder, getReq)
	if getRecorder.Code != http.StatusOK {
		t.Fatalf("bootstrap GET status=%d, want %d body=%s", getRecorder.Code, http.StatusOK, getRecorder.Body.String())
	}
	var getEnvelope struct {
		Data struct {
			Initialized bool `json:"initialized"`
		} `json:"data"`
	}
	decodeIAMEnvelope(t, getRecorder, &getEnvelope)
	if getEnvelope.Data.Initialized {
		t.Fatal("expected bootstrap GET to report uninitialized instance")
	}

	postBody := bytes.NewBufferString(`{"username":"admin","password":"ChangeMe123!"}`)
	postReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/bootstrap", postBody)
	postReq.Header.Set("Content-Type", "application/json")
	postRecorder := httptest.NewRecorder()
	mux.ServeHTTP(postRecorder, postReq)
	if postRecorder.Code != http.StatusCreated {
		t.Fatalf("bootstrap POST status=%d, want %d body=%s", postRecorder.Code, http.StatusCreated, postRecorder.Body.String())
	}
	if len(postRecorder.Result().Cookies()) == 0 {
		t.Fatal("expected bootstrap POST to set refresh cookie")
	}
	var postEnvelope struct {
		Data struct {
			AccessToken string `json:"access_token"`
			User        struct {
				ID       string `json:"id"`
				Username string `json:"username"`
			} `json:"user"`
		} `json:"data"`
	}
	decodeIAMEnvelope(t, postRecorder, &postEnvelope)
	if postEnvelope.Data.AccessToken == "" {
		t.Fatal("expected bootstrap POST to return access token")
	}
	if postEnvelope.Data.User.ID == "" || postEnvelope.Data.User.Username != "admin" {
		t.Fatalf("unexpected bootstrap user payload: %+v", postEnvelope.Data.User)
	}
}

func TestHandlersLocalLoginRejectsDirectoryUser(t *testing.T) {
	sqlDB := newIAMServiceTestDB(t)
	seedIAMHandlersAdminRole(t, sqlDB)
	seedIAMHandlersUser(t, sqlDB, CreateUserRequest{
		ID:                "usr_ldap",
		Username:          "ldap-user",
		PasswordHash:      "hash:password",
		Role:              "admin",
		DisplayName:       "LDAP User",
		RoleID:            "role_admin",
		Status:            "active",
		TokenVersion:      1,
		PasswordChangedAt: 1000,
		CreatedAt:         1000,
		UpdatedAt:         1000,
	})
	markIAMHandlerUserAsDirectory(t, sqlDB, "usr_ldap")
	handlers := Handlers{
		DB:           sqlDB,
		AuthService:  newIAMTestAuthService(sqlDB),
		PasswordHash: func(value string) string { return "hash:" + value },
		CookieConfig: RefreshCookieConfig{SameSite: http.SameSiteLaxMode, RefreshTokenTTL: 7 * 24 * time.Hour},
	}
	mux := http.NewServeMux()
	handlers.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"ldap-user","password":"password"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d, want %d body=%s", recorder.Code, http.StatusUnauthorized, recorder.Body.String())
	}
	if cookies := recorder.Result().Cookies(); len(cookies) != 0 {
		t.Fatalf("expected no refresh cookie for rejected LDAP local login, got %d", len(cookies))
	}
}

func TestUserHandlersRejectsDirectoryUserPasswordReset(t *testing.T) {
	sqlDB := newIAMServiceTestDB(t)
	seedIAMHandlersAdminRole(t, sqlDB)
	seedIAMHandlersUser(t, sqlDB, CreateUserRequest{
		ID:                "usr_ldap",
		Username:          "ldap-user",
		PasswordHash:      "hash:old",
		Role:              "admin",
		DisplayName:       "LDAP User",
		RoleID:            "role_admin",
		Status:            "active",
		TokenVersion:      1,
		PasswordChangedAt: 1000,
		CreatedAt:         1000,
		UpdatedAt:         1000,
	})
	markIAMHandlerUserAsDirectory(t, sqlDB, "usr_ldap")
	users := UserHandlers{
		DB:           sqlDB,
		AuthService:  newIAMTestAuthService(sqlDB),
		NowMillis:    func(context.Context) int64 { return 2000 },
		PasswordHash: func(value string) string { return "hash:" + value },
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users/usr_ldap/reset-password", bytes.NewBufferString(`{"password":"NewSecret123!"}`))
	recorder := httptest.NewRecorder()
	users.HandleUserRoute(recorder, req, AuthUser{ID: "admin", Username: "admin", RoleID: "role_admin", RoleCode: "admin"})

	if recorder.Code != http.StatusConflict {
		t.Fatalf("status=%d, want %d body=%s", recorder.Code, http.StatusConflict, recorder.Body.String())
	}
	var passwordHash string
	if err := sqlDB.QueryRow(`SELECT password_hash FROM users WHERE id = ?`, "usr_ldap").Scan(&passwordHash); err != nil {
		t.Fatalf("query password hash: %v", err)
	}
	if passwordHash != "hash:old" {
		t.Fatalf("password hash changed for LDAP user: %q", passwordHash)
	}
}

func TestUserHandlersListUsersIncludesDirectoryProfileFields(t *testing.T) {
	sqlDB := newIAMServiceTestDB(t)
	seedIAMHandlersAdminRole(t, sqlDB)
	seedIAMHandlersUser(t, sqlDB, CreateUserRequest{
		ID:                "usr_ldap",
		Username:          "ldap-user",
		PasswordHash:      "hash:old",
		Role:              "admin",
		DisplayName:       "LDAP User",
		RoleID:            "role_admin",
		Status:            "active",
		TokenVersion:      1,
		PasswordChangedAt: 1000,
		CreatedAt:         1000,
		UpdatedAt:         1000,
	})
	markIAMHandlerUserAsDirectory(t, sqlDB, "usr_ldap")
	users := UserHandlers{DB: sqlDB, AuthService: newIAMTestAuthService(sqlDB)}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	recorder := httptest.NewRecorder()
	users.HandleUsers(recorder, req, AuthUser{ID: "admin", Username: "admin", RoleID: "role_admin", RoleCode: "admin"})

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d, want %d body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var envelope struct {
		Data []map[string]any `json:"data"`
	}
	decodeIAMEnvelope(t, recorder, &envelope)
	if len(envelope.Data) != 1 {
		t.Fatalf("expected one user, got %+v", envelope.Data)
	}
	user := envelope.Data[0]
	if user["source"] != "ldap" {
		t.Fatalf("source=%v, want ldap in payload %+v", user["source"], user)
	}
	if user["external_username"] != "usr_ldap" || user["external_dn"] != "CN=usr_ldap,OU=Users,DC=example,DC=com" {
		t.Fatalf("unexpected external identity fields: %+v", user)
	}
	if user["email"] != "usr_ldap@example.com" {
		t.Fatalf("email=%v, want usr_ldap@example.com", user["email"])
	}
	if user["last_directory_login_at"] != float64(3000) {
		t.Fatalf("last_directory_login_at=%v, want 3000", user["last_directory_login_at"])
	}
}

func TestHandlersCreateInitialAdminCreatesSystemAdminWithoutSession(t *testing.T) {
	sqlDB := newIAMServiceTestDB(t)
	seedIAMHandlersAdminRole(t, sqlDB)
	handlers := Handlers{
		DB:           sqlDB,
		AuthService:  newIAMTestAuthService(sqlDB),
		PasswordHash: func(value string) string { return "hash:" + value },
	}

	result, err := handlers.CreateInitialAdmin(context.Background(), InitialAdminRequest{
		Username:    "admin",
		Password:    "StrongPass123!",
		DisplayName: "Platform Admin",
		Description: "created during install",
	})
	if err != nil {
		t.Fatalf("create initial admin: %v", err)
	}
	if result.UserID == "" || result.Username != "admin" {
		t.Fatalf("unexpected initial admin result: %+v", result)
	}

	row, err := GetUser(context.Background(), sqlDB, result.UserID)
	if err != nil {
		t.Fatalf("get created admin: %v", err)
	}
	if row.PasswordHash != "hash:StrongPass123!" || row.RoleID != "role_admin" || !row.IsSystem {
		t.Fatalf("unexpected created admin row: %+v", row)
	}
	if row.DisplayName != "Platform Admin" || row.Description != "created during install" {
		t.Fatalf("unexpected profile fields: display=%q description=%q", row.DisplayName, row.Description)
	}
	var sessionCount int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&sessionCount); err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if sessionCount != 0 {
		t.Fatalf("expected CreateInitialAdmin not to create sessions, got %d", sessionCount)
	}
}

func TestHandlersCreateInitialAdminRejectsExistingUsers(t *testing.T) {
	sqlDB := newIAMServiceTestDB(t)
	seedIAMHandlersAdminRole(t, sqlDB)
	seedIAMHandlersUser(t, sqlDB, CreateUserRequest{
		ID:                "usr_existing",
		Username:          "admin",
		PasswordHash:      "hash:old",
		Role:              "admin",
		DisplayName:       "Admin",
		RoleID:            "role_admin",
		Status:            "active",
		TokenVersion:      1,
		PasswordChangedAt: 1000,
		CreatedAt:         1000,
		UpdatedAt:         1000,
	})
	handlers := Handlers{DB: sqlDB, AuthService: newIAMTestAuthService(sqlDB)}

	_, err := handlers.CreateInitialAdmin(context.Background(), InitialAdminRequest{
		Username: "admin",
		Password: "StrongPass123!",
	})
	if err == nil {
		t.Fatalf("expected existing user conflict")
	}
}

func newIAMTestAuthService(sqlDB *sql.DB) AuthService {
	return AuthService{
		DB:              sqlDB,
		TokenConfig:     TokenConfig{JWTSecret: []byte("secret-123"), JWTIssuer: "workstation-cfn", AccessTokenTTL: 15 * time.Minute},
		RefreshTokenTTL: 7 * 24 * time.Hour,
		NowMillis: func(context.Context) int64 {
			return 1700000000000
		},
		RandomToken: func(prefix string) (string, error) {
			return prefix + "_token", nil
		},
		RandomID: func(prefix string) (string, error) {
			return prefix + "_session", nil
		},
		Hash: func(value string) string {
			return "hash:" + value
		},
	}
}

func seedIAMHandlersAdminRole(t *testing.T, sqlDB *sql.DB) {
	t.Helper()
	ctx := context.Background()
	if err := CreateRole(ctx, sqlDB, CreateRoleRequest{
		ID:                "role_admin",
		Code:              "admin",
		Name:              "Admin",
		Status:            "active",
		PermissionVersion: 7,
		CreatedAt:         1000,
		UpdatedAt:         1000,
	}); err != nil {
		t.Fatalf("create role: %v", err)
	}
	if err := ReplaceRolePermissions(ctx, sqlDB, "role_admin", []string{"dashboard:view", "nodes:view"}, 1000); err != nil {
		t.Fatalf("replace role permissions: %v", err)
	}
}

func seedIAMHandlersUser(t *testing.T, sqlDB *sql.DB, req CreateUserRequest) {
	t.Helper()
	if err := CreateUser(context.Background(), sqlDB, req); err != nil {
		t.Fatalf("create user: %v", err)
	}
}

func markIAMHandlerUserAsDirectory(t *testing.T, sqlDB *sql.DB, userID string) {
	t.Helper()
	if _, err := sqlDB.Exec(`
UPDATE users
SET source = 'ldap',
    external_id = ?,
    external_dn = ?,
    external_username = ?,
    email = ?,
    last_directory_login_at = ?
WHERE id = ?`,
		"external-"+userID,
		"CN="+userID+",OU=Users,DC=example,DC=com",
		userID,
		userID+"@example.com",
		3000,
		userID,
	); err != nil {
		t.Fatalf("mark user as directory: %v", err)
	}
}

func decodeIAMEnvelope(t *testing.T, recorder *httptest.ResponseRecorder, out any) {
	t.Helper()
	if err := json.Unmarshal(recorder.Body.Bytes(), out); err != nil {
		t.Fatalf("decode envelope: %v body=%s", err, recorder.Body.String())
	}
}
