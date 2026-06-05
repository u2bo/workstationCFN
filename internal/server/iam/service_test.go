package iam

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	serverapp "workstation-cfn/internal/server/app"

	_ "modernc.org/sqlite"
)

func TestAuthServiceCreateAndAuthenticateSessionRoundTrip(t *testing.T) {
	sqlDB := newIAMServiceTestDB(t)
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
	if err := CreateUser(ctx, sqlDB, CreateUserRequest{
		ID:                "usr_1",
		Username:          "alice",
		PasswordHash:      "hash:password",
		Role:              "admin",
		DisplayName:       "Alice",
		RoleID:            "role_admin",
		Status:            "active",
		TokenVersion:      3,
		PasswordChangedAt: 1000,
		CreatedAt:         1000,
		UpdatedAt:         1000,
	}); err != nil {
		t.Fatalf("create user: %v", err)
	}

	service := AuthService{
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

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	req.RemoteAddr = "192.168.0.20:8080"
	req.Header.Set("User-Agent", "auth-service-test")
	bundle, err := service.CreateSession(ctx, "usr_1", req)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if bundle.RefreshToken != "rfr_token" || bundle.SessionID != "ses_session" || bundle.Response.AccessToken == "" {
		t.Fatalf("unexpected session bundle: %+v", bundle)
	}
	if bundle.Response.User.ID != "usr_1" || bundle.Response.User.RoleCode != "admin" || bundle.Response.User.SessionID != "ses_session" {
		t.Fatalf("unexpected auth user: %+v", bundle.Response.User)
	}
	if bundle.Response.ExpiresIn != int64((15 * time.Minute).Seconds()) {
		t.Fatalf("expires_in=%d, want %d", bundle.Response.ExpiresIn, int64((15 * time.Minute).Seconds()))
	}

	session, err := GetSessionByTokenHash(ctx, sqlDB, "hash:rfr_token", 1699999999000)
	if err != nil {
		t.Fatalf("get session by token hash: %v", err)
	}
	if session.ID != "ses_session" || session.IPAddress != "192.168.0.20" || session.UserAgent != "auth-service-test" {
		t.Fatalf("unexpected session record: %+v", session)
	}

	authenticated, err := service.AuthenticateAccessToken(ctx, bundle.Response.AccessToken)
	if err != nil {
		t.Fatalf("authenticate access token: %v", err)
	}
	if authenticated.ID != "usr_1" || authenticated.SessionID != "ses_session" {
		t.Fatalf("unexpected authenticated user: %+v", authenticated)
	}
	if len(authenticated.Permissions) != 2 {
		t.Fatalf("permissions=%v, want 2", authenticated.Permissions)
	}
}

func newIAMServiceTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "iam.db")
	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := serverapp.ConfigureSQLite(sqlDB); err != nil {
		t.Fatalf("configure sqlite: %v", err)
	}
	repoRoot, err := serverapp.FindRepoRoot()
	if err != nil {
		t.Fatalf("find repo root: %v", err)
	}
	if err := serverapp.RunMigrations(sqlDB, repoRoot); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	return sqlDB
}
