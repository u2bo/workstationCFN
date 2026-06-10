package directory

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	serveriam "workstation-cfn/internal/server/iam"
)

func TestHandlersLoginOptionsDefault(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)
	handlers := Handlers{Store: store}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/login-options", nil)
	recorder := httptest.NewRecorder()
	handlers.HandleLoginOptions(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Data struct {
			LocalEnabled       bool   `json:"local_enabled"`
			LDAPEnabled        bool   `json:"ldap_enabled"`
			LDAPLabel          string `json:"ldap_label"`
			DefaultLoginMethod string `json:"default_login_method"`
		} `json:"data"`
	}
	decodeDirectoryHandlerEnvelope(t, recorder, &envelope)
	if !envelope.Data.LocalEnabled || envelope.Data.LDAPEnabled || envelope.Data.DefaultLoginMethod != "local" {
		t.Fatalf("unexpected login options: %+v", envelope.Data)
	}
	if envelope.Data.LDAPLabel != "\u4f01\u4e1a\u8d26\u53f7\u767b\u5f55" {
		t.Fatalf("ldap label=%q", envelope.Data.LDAPLabel)
	}
}

func TestHandlersLDAPLoginCreatesPlatformSession(t *testing.T) {
	store, sqlDB := newDirectoryStoreTestStore(t)
	enableDirectorySettingsForAuthTest(t, store, "role_operator")
	handlers := Handlers{
		Store: store,
		DirectoryAuth: newDirectoryAuthServiceTestService(store, fakeDirectoryClient{
			user: UserEntry{
				ExternalID:  "guid-alice",
				DN:          "CN=Alice,OU=Users,DC=example,DC=com",
				Username:    "alice",
				DisplayName: "Alice",
			},
		}),
		SessionAuth: newDirectoryHandlerIAMAuthService(sqlDB),
		CookieConfig: serveriam.RefreshCookieConfig{
			SameSite:        http.SameSiteLaxMode,
			RefreshTokenTTL: 7 * 24 * time.Hour,
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/ldap-login", bytes.NewBufferString(`{"username":"alice","password":"secret"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handlers.HandleLDAPLogin(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if len(recorder.Result().Cookies()) == 0 {
		t.Fatal("expected ldap login to set refresh cookie")
	}
	var envelope struct {
		Data struct {
			AccessToken string `json:"access_token"`
			User        struct {
				Username string `json:"username"`
				RoleCode string `json:"role_code"`
			} `json:"user"`
		} `json:"data"`
	}
	decodeDirectoryHandlerEnvelope(t, recorder, &envelope)
	if envelope.Data.AccessToken == "" || envelope.Data.User.Username != "alice" || envelope.Data.User.RoleCode != "operator" {
		t.Fatalf("unexpected auth response: %+v", envelope.Data)
	}
}

func TestHandlersLDAPLoginFailureDoesNotSetCookie(t *testing.T) {
	store, sqlDB := newDirectoryStoreTestStore(t)
	enableDirectorySettingsForAuthTest(t, store, "role_operator")
	handlers := Handlers{
		Store: store,
		DirectoryAuth: newDirectoryAuthServiceTestService(store, fakeDirectoryClient{
			user: UserEntry{
				ExternalID: "guid-alice",
				DN:         "CN=Alice,OU=Users,DC=example,DC=com",
				Username:   "alice",
			},
			authErr: ErrInvalidCredentials,
		}),
		SessionAuth: newDirectoryHandlerIAMAuthService(sqlDB),
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/ldap-login", bytes.NewBufferString(`{"username":"alice","password":"bad"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handlers.HandleLDAPLogin(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if len(recorder.Result().Cookies()) != 0 {
		t.Fatal("expected no cookie on failed ldap login")
	}
}

func TestHandlersSettingsMasksBindPassword(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)
	enableDirectorySettingsForAuthTest(t, store, "role_operator")
	handlers := Handlers{Store: store}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/directory/settings", nil)
	recorder := httptest.NewRecorder()
	handlers.HandleSettings(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var raw map[string]any
	decodeDirectoryHandlerEnvelope(t, recorder, &raw)
	data := raw["data"].(map[string]any)
	if _, ok := data["bind_password"]; ok {
		t.Fatalf("settings response leaked bind_password: %s", recorder.Body.String())
	}
	if data["bind_password_set"] != true {
		t.Fatalf("bind_password_set=%v, want true", data["bind_password_set"])
	}
}

func newDirectoryHandlerIAMAuthService(sqlDB *sql.DB) serveriam.AuthService {
	return serveriam.AuthService{
		DB:              sqlDB,
		TokenConfig:     serveriam.TokenConfig{JWTSecret: []byte("secret-123"), JWTIssuer: "workstation-cfn", AccessTokenTTL: 15 * time.Minute},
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

func decodeDirectoryHandlerEnvelope(t *testing.T, recorder *httptest.ResponseRecorder, out any) {
	t.Helper()
	if err := json.Unmarshal(recorder.Body.Bytes(), out); err != nil {
		t.Fatalf("decode envelope: %v body=%s", err, recorder.Body.String())
	}
}
