package directory

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	serveriam "workstation-cfn/internal/server/iam"
	"workstation-cfn/internal/server/shared"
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

func TestHandlersLoginOptionsIncludesIdentityProvidersWithoutDroppingLDAPFields(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)
	enableDirectorySettingsForAuthTest(t, store, "role_operator")
	handlers := Handlers{
		Store: store,
		LoginProviders: staticLoginProviderLister{
			items: []LoginProviderOption{
				{ID: "idp_team_ai", Type: "oidc", Label: "Team AI", LoginMode: "redirect", Default: true},
			},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/login-options", nil)
	recorder := httptest.NewRecorder()
	handlers.HandleLoginOptions(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Data struct {
			LocalEnabled       bool                  `json:"local_enabled"`
			LDAPEnabled        bool                  `json:"ldap_enabled"`
			LDAPLabel          string                `json:"ldap_label"`
			DefaultLoginMethod string                `json:"default_login_method"`
			Providers          []LoginProviderOption `json:"providers"`
		} `json:"data"`
	}
	decodeDirectoryHandlerEnvelope(t, recorder, &envelope)
	if !envelope.Data.LocalEnabled || !envelope.Data.LDAPEnabled || envelope.Data.LDAPLabel == "" {
		t.Fatalf("ldap compatibility fields missing: %+v", envelope.Data)
	}
	if envelope.Data.DefaultLoginMethod != "provider" {
		t.Fatalf("default login method=%q, want provider", envelope.Data.DefaultLoginMethod)
	}
	if len(envelope.Data.Providers) != 1 || envelope.Data.Providers[0].ID != "idp_team_ai" || envelope.Data.Providers[0].LoginMode != "redirect" {
		t.Fatalf("unexpected providers: %+v", envelope.Data.Providers)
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

func TestHandlersLDAPLoginRecordsSuccessAudit(t *testing.T) {
	store, sqlDB := newDirectoryStoreTestStore(t)
	enableDirectorySettingsForAuthTest(t, store, "role_operator")
	createDirectoryAuthTestMapping(t, store, "map_admins", "name", "Admins", "role_admin", 10)
	audit := &directoryAuditCapture{}
	handlers := Handlers{
		Store: store,
		DirectoryAuth: newDirectoryAuthServiceTestService(store, fakeDirectoryClient{
			user: UserEntry{
				ExternalID:  "guid-alice",
				DN:          "CN=Alice,OU=Users,DC=example,DC=com",
				Username:    "alice",
				DisplayName: "Alice",
				Email:       "alice@example.com",
			},
			groups: []GroupEntry{
				{DN: "CN=Admins,OU=Groups,DC=example,DC=com", Name: "Admins"},
				{DN: "CN=Ops,OU=Groups,DC=example,DC=com", Name: "Ops"},
			},
		}),
		SessionAuth:   newDirectoryHandlerIAMAuthService(sqlDB),
		AuditRecorder: audit,
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/ldap-login", bytes.NewBufferString(`{"username":"alice","password":"login-password"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "audit-browser")
	req.RemoteAddr = "10.0.0.12:53000"
	recorder := httptest.NewRecorder()
	handlers.HandleLDAPLogin(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if len(audit.events) != 1 {
		t.Fatalf("expected one audit event, got %+v", audit.events)
	}
	event := audit.events[0]
	actor := audit.actors[0]
	if event.Module != "auth" || event.Action != "ldap_login" || event.Result != shared.AuditResultSuccess {
		t.Fatalf("unexpected ldap login audit event: %+v", event)
	}
	if actor.UserID == "" || actor.Username != "alice" || actor.IPAddress != "10.0.0.12" || actor.UserAgent != "audit-browser" {
		t.Fatalf("unexpected ldap login audit actor: %+v", actor)
	}
	if event.Metadata["source"] != "ldap" || event.Metadata["client_ip"] != "10.0.0.12" || event.Metadata["user_agent"] != "audit-browser" {
		t.Fatalf("unexpected ldap login audit metadata: %+v", event.Metadata)
	}
	if event.Metadata["user_dn"] != "CN=Alice,OU=Users,DC=example,DC=com" || event.Metadata["mapped_role_id"] != "role_admin" {
		t.Fatalf("unexpected ldap identity metadata: %+v", event.Metadata)
	}
	groups, ok := event.Metadata["groups"].([]string)
	if !ok || len(groups) != 2 || groups[0] != "Admins" || groups[1] != "Ops" {
		t.Fatalf("unexpected group metadata: %#v", event.Metadata["groups"])
	}
	assertDirectoryAuditDoesNotContain(t, event, "login-password", "bind-password", "refresh_token", "access_token")
}

func TestHandlersLDAPLoginRecordsFailureAuditWithoutPassword(t *testing.T) {
	store, sqlDB := newDirectoryStoreTestStore(t)
	enableDirectorySettingsForAuthTest(t, store, "role_operator")
	audit := &directoryAuditCapture{}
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
		SessionAuth:   newDirectoryHandlerIAMAuthService(sqlDB),
		AuditRecorder: audit,
		CookieConfig:  serveriam.RefreshCookieConfig{SameSite: http.SameSiteLaxMode},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/ldap-login", bytes.NewBufferString(`{"username":"alice","password":"bad-password"}`))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "10.0.0.13:53000"
	recorder := httptest.NewRecorder()
	handlers.HandleLDAPLogin(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if len(audit.events) != 1 {
		t.Fatalf("expected one audit event, got %+v", audit.events)
	}
	event := audit.events[0]
	if event.Module != "auth" || event.Action != "ldap_login" || event.Result != shared.AuditResultFailure {
		t.Fatalf("unexpected ldap login failure audit: %+v", event)
	}
	if event.FailureReason == "" || event.Metadata["source"] != "ldap" || event.Metadata["username"] != "alice" {
		t.Fatalf("unexpected ldap login failure metadata: %+v", event)
	}
	assertDirectoryAuditDoesNotContain(t, event, "bad-password", "bind-password", "refresh_token", "access_token")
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

func TestHandlersSettingsUpdateRecordsRedactedAudit(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)
	audit := &directoryAuditCapture{}
	handlers := Handlers{Store: store, AuditRecorder: audit}
	actor := shared.AuditActor{UserID: "usr_admin", Username: "admin", RoleCode: "admin"}
	req := directoryAuditRequest(http.MethodPut, "/api/v1/directory/settings", `{
		"enabled":true,
		"login_label":"Enterprise",
		"default_login_method":"ldap",
		"server_url":"ldap://ad.example.com:389",
		"bind_dn":"CN=svc,OU=Users,DC=example,DC=com",
		"bind_password":"new-bind-password",
		"user_base_dn":"OU=Users,DC=example,DC=com",
		"user_filter":"(&(objectClass=user)(sAMAccountName={username}))",
		"username_attribute":"sAMAccountName",
		"display_name_attribute":"displayName",
		"email_attribute":"mail",
		"group_base_dn":"OU=Groups,DC=example,DC=com",
		"group_filter":"(&(objectClass=group)(member={user_dn}))",
		"group_name_attribute":"cn",
		"group_member_attribute":"member",
		"default_role_id":"role_operator"
	}`, actor)
	recorder := httptest.NewRecorder()
	handlers.HandleSettings(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if len(audit.events) != 1 {
		t.Fatalf("expected one audit event, got %+v", audit.events)
	}
	event := audit.events[0]
	if event.Module != "directory" || event.Action != "update_settings" || event.Result != shared.AuditResultSuccess {
		t.Fatalf("unexpected settings audit event: %+v", event)
	}
	if event.ChangeSummary["bind_password_changed"] != true || event.ChangeSummary["enabled"] != true {
		t.Fatalf("unexpected settings audit summary: %+v", event.ChangeSummary)
	}
	assertDirectoryAuditDoesNotContain(t, event, "new-bind-password", "bind_password\":\"", "bind_password_secret")
}

func TestHandlersDirectoryTestsRecordAuditWithoutPasswords(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)
	enableDirectorySettingsForAuthTest(t, store, "role_operator")
	audit := &directoryAuditCapture{}
	handlers := Handlers{
		Store: store,
		DirectoryAuth: newDirectoryAuthServiceTestService(store, fakeDirectoryClient{
			user: UserEntry{
				ExternalID:  "guid-audited",
				DN:          "CN=Audited,OU=Users,DC=example,DC=com",
				Username:    "audited",
				DisplayName: "Audited User",
			},
			groups: []GroupEntry{{DN: "CN=Ops,OU=Groups,DC=example,DC=com", Name: "Ops"}},
		}),
		AuditRecorder: audit,
	}
	actor := shared.AuditActor{UserID: "usr_admin", Username: "admin", RoleCode: "admin"}

	connectionReq := directoryAuditRequest(http.MethodPost, "/api/v1/directory/test-connection", `{}`, actor)
	connectionRecorder := httptest.NewRecorder()
	handlers.HandleTestConnection(connectionRecorder, connectionReq)
	if connectionRecorder.Code != http.StatusOK {
		t.Fatalf("test connection status=%d body=%s", connectionRecorder.Code, connectionRecorder.Body.String())
	}

	loginReq := directoryAuditRequest(http.MethodPost, "/api/v1/directory/test-login", `{"username":"audited","password":"test-login-password"}`, actor)
	loginRecorder := httptest.NewRecorder()
	handlers.HandleTestLogin(loginRecorder, loginReq)
	if loginRecorder.Code != http.StatusOK {
		t.Fatalf("test login status=%d body=%s", loginRecorder.Code, loginRecorder.Body.String())
	}

	if len(audit.events) != 2 {
		t.Fatalf("expected two audit events, got %+v", audit.events)
	}
	if audit.events[0].Module != "directory" || audit.events[0].Action != "test_connection" || audit.events[0].Result != shared.AuditResultSuccess {
		t.Fatalf("unexpected test connection audit event: %+v", audit.events[0])
	}
	if audit.events[1].Module != "directory" || audit.events[1].Action != "test_login" || audit.events[1].Result != shared.AuditResultSuccess {
		t.Fatalf("unexpected test login audit event: %+v", audit.events[1])
	}
	if audit.events[1].Metadata["user_dn"] != "CN=Audited,OU=Users,DC=example,DC=com" || audit.events[1].Metadata["mapped_role_id"] != "role_operator" {
		t.Fatalf("unexpected test login audit metadata: %+v", audit.events[1].Metadata)
	}
	for _, event := range audit.events {
		assertDirectoryAuditDoesNotContain(t, event, "bind-password", "test-login-password", "bind_password", "password")
	}
}

func TestHandlersRoleMappingsRecordAudit(t *testing.T) {
	store, _ := newDirectoryStoreTestStore(t)
	audit := &directoryAuditCapture{}
	handlers := Handlers{
		Store:         store,
		AuditRecorder: audit,
		RandomID: func(prefix string) (string, error) {
			return "dir_map_1", nil
		},
	}
	actor := shared.AuditActor{UserID: "usr_admin", Username: "admin", RoleCode: "admin"}

	createReq := directoryAuditRequest(http.MethodPost, "/api/v1/directory/role-mappings", `{"group_match_type":"name","group_value":"Admins","role_id":"role_admin","priority":10,"enabled":true}`, actor)
	createRecorder := httptest.NewRecorder()
	handlers.HandleRoleMappings(createRecorder, createReq)
	if createRecorder.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", createRecorder.Code, createRecorder.Body.String())
	}

	updateReq := directoryAuditRequest(http.MethodPatch, "/api/v1/directory/role-mappings/dir_map_1", `{"group_match_type":"dn","group_value":"CN=Ops,OU=Groups,DC=example,DC=com","role_id":"role_operator","priority":20,"enabled":true}`, actor)
	updateRecorder := httptest.NewRecorder()
	handlers.HandleRoleMappingRoute(updateRecorder, updateReq)
	if updateRecorder.Code != http.StatusOK {
		t.Fatalf("update status=%d body=%s", updateRecorder.Code, updateRecorder.Body.String())
	}

	deleteReq := directoryAuditRequest(http.MethodDelete, "/api/v1/directory/role-mappings/dir_map_1", ``, actor)
	deleteRecorder := httptest.NewRecorder()
	handlers.HandleRoleMappingRoute(deleteRecorder, deleteReq)
	if deleteRecorder.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", deleteRecorder.Code, deleteRecorder.Body.String())
	}

	if len(audit.events) != 3 {
		t.Fatalf("expected three audit events, got %+v", audit.events)
	}
	for i, action := range []string{"create_role_mapping", "update_role_mapping", "delete_role_mapping"} {
		event := audit.events[i]
		if event.Module != "directory" || event.Action != action || event.Result != shared.AuditResultSuccess || event.ObjectID != "dir_map_1" {
			t.Fatalf("unexpected role mapping audit event %d: %+v", i, event)
		}
		if event.Metadata["group_value"] == "" || event.Metadata["role_id"] == "" {
			t.Fatalf("role mapping audit metadata missing group or role: %+v", event.Metadata)
		}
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

func directoryAuditRequest(method, path, body string, actor shared.AuditActor) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req.WithContext(shared.ContextWithAuditActor(req.Context(), actor))
}

func decodeDirectoryHandlerEnvelope(t *testing.T, recorder *httptest.ResponseRecorder, out any) {
	t.Helper()
	if err := json.Unmarshal(recorder.Body.Bytes(), out); err != nil {
		t.Fatalf("decode envelope: %v body=%s", err, recorder.Body.String())
	}
}

type directoryAuditCapture struct {
	actors []shared.AuditActor
	events []shared.AuditEvent
}

type staticLoginProviderLister struct {
	items []LoginProviderOption
}

func (l staticLoginProviderLister) ListLoginProviders(context.Context) ([]LoginProviderOption, error) {
	return l.items, nil
}

func (c *directoryAuditCapture) RecordAudit(ctx context.Context, actor shared.AuditActor, event shared.AuditEvent) error {
	c.actors = append(c.actors, actor)
	c.events = append(c.events, event)
	return nil
}

func assertDirectoryAuditDoesNotContain(t *testing.T, event shared.AuditEvent, forbidden ...string) {
	t.Helper()
	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal audit event: %v", err)
	}
	text := strings.ToLower(string(payload))
	for _, term := range forbidden {
		if strings.Contains(text, strings.ToLower(term)) {
			t.Fatalf("audit event leaked %q: %s", term, string(payload))
		}
	}
}
