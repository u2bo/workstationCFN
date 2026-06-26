package identity

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	db "workstation-cfn/internal/db"
	serverapp "workstation-cfn/internal/server/app"
	serveriam "workstation-cfn/internal/server/iam"
	"workstation-cfn/internal/server/shared"
)

func TestHandlersCreateAndListProviders(t *testing.T) {
	store := newIdentityTestStore(t)
	audit := &identityAuditCapture{}
	handlers := Handlers{
		Store: store,
		RandomID: func(prefix string) (string, error) {
			return "idp_generated", nil
		},
		AuditRecorder: audit,
	}
	actor := shared.AuditActor{UserID: "usr_admin", Username: "admin", RoleCode: "admin"}

	create := identityAuditRequest(http.MethodPost, "/api/v1/identity-providers", `{
		"name":"Team AI",
		"type":"oidc",
		"enabled":true,
		"login_label":"Team AI 登录",
		"default_login":true,
		"default_role_id":"role_viewer",
		"client_secret":"client-secret",
		"oidc":{"issuer_url":"https://team-ai.example.com","client_id":"workstation-cfn"}
	}`, actor)
	createRecorder := httptest.NewRecorder()
	handlers.HandleProviders(createRecorder, create)
	if createRecorder.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", createRecorder.Code, createRecorder.Body.String())
	}
	var created struct {
		Data providerPayload `json:"data"`
	}
	decodeIdentityHandlerEnvelope(t, createRecorder, &created)
	if created.Data.ID != "idp_generated" || created.Data.ClientSecret != "" || !created.Data.ClientSecretSet {
		t.Fatalf("unexpected created provider: %+v", created.Data)
	}

	list := httptest.NewRequest(http.MethodGet, "/api/v1/identity-providers", nil)
	listRecorder := httptest.NewRecorder()
	handlers.HandleProviders(listRecorder, list)
	if listRecorder.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listRecorder.Code, listRecorder.Body.String())
	}
	var listed struct {
		Data []providerPayload `json:"data"`
	}
	decodeIdentityHandlerEnvelope(t, listRecorder, &listed)
	if len(listed.Data) != 1 || listed.Data[0].ID != "idp_generated" {
		t.Fatalf("unexpected provider list: %+v", listed.Data)
	}
	if len(audit.events) != 1 || audit.events[0].Module != "identity" || audit.events[0].Action != "create_provider" {
		t.Fatalf("unexpected audit events: %+v", audit.events)
	}
	assertIdentityAuditDoesNotContain(t, audit.events[0], "client-secret")
}

func TestHandlersAuthorizeURLIsPublic(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	if _, err := store.CreateProvider(ctx, Provider{
		ID:         "idp_team_ai",
		Name:       "Team AI",
		Type:       ProviderTypeOIDC,
		Enabled:    true,
		LoginLabel: "Team AI",
		OIDC:       minimalOIDCConfig(),
	}); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	handlers := Handlers{
		OIDC: OIDCService{
			Store:         store,
			PublicBaseURL: "https://console.example.com",
			NowMillis:     func(context.Context) int64 { return 1_000 },
			RandomString:  sequentialRandom("state-1", "nonce-1", "verifier-1", "tx-1"),
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/idp/idp_team_ai/authorize-url?redirect_after_login=%23/dashboard", nil)
	recorder := httptest.NewRecorder()
	handlers.HandleAuthorizeURL(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("authorize status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Data struct {
			AuthorizeURL string `json:"authorize_url"`
		} `json:"data"`
	}
	decodeIdentityHandlerEnvelope(t, recorder, &envelope)
	if envelope.Data.AuthorizeURL == "" || !bytes.Contains([]byte(envelope.Data.AuthorizeURL), []byte("state=state-1")) {
		t.Fatalf("unexpected authorize url: %+v", envelope.Data)
	}
}

func TestHandlersAuthorizeURLDispatchesSAMLProvider(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	if _, err := store.CreateProvider(ctx, Provider{
		ID:         "idp_saml_team_ai",
		Name:       "Team AI SAML",
		Type:       ProviderTypeSAML,
		Enabled:    true,
		LoginLabel: "Team AI SAML",
		SAML:       SAMLConfig{IDPSSOURL: "https://idp.example.com/sso", IDPCertificate: "MIIB"},
	}); err != nil {
		t.Fatalf("create saml provider: %v", err)
	}
	handlers := Handlers{
		Store: store,
		SAML: SAMLService{
			Store:         store,
			PublicBaseURL: "https://console.example.com",
			NowMillis:     func(context.Context) int64 { return 1_000 },
			RandomString:  sequentialRandom("state-1", "request-id-1", "tx-saml-1"),
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/idp/idp_saml_team_ai/authorize-url?redirect_after_login=%23/dashboard", nil)
	recorder := httptest.NewRecorder()
	handlers.HandleAuthorizeURL(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("authorize status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Data struct {
			AuthorizeURL string `json:"authorize_url"`
		} `json:"data"`
	}
	decodeIdentityHandlerEnvelope(t, recorder, &envelope)
	if envelope.Data.AuthorizeURL == "" || !bytes.Contains([]byte(envelope.Data.AuthorizeURL), []byte("SAMLRequest=")) || !bytes.Contains([]byte(envelope.Data.AuthorizeURL), []byte("RelayState=state-1")) {
		t.Fatalf("unexpected saml authorize url: %+v", envelope.Data)
	}
}

func TestHandlersOIDCCallbackRejectsMissingStateOrCode(t *testing.T) {
	handlers := Handlers{}
	for _, target := range []string{
		"/api/v1/auth/oidc/callback?code=auth-code",
		"/api/v1/auth/oidc/callback?state=state-1",
	} {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		recorder := httptest.NewRecorder()
		handlers.HandleOIDCCallback(recorder, req)
		if recorder.Code != http.StatusFound {
			t.Fatalf("%s status=%d body=%s", target, recorder.Code, recorder.Body.String())
		}
		location := recorder.Header().Get("Location")
		if location == "" || !bytes.Contains([]byte(location), []byte("external_login_error")) {
			t.Fatalf("%s redirect location=%q", target, location)
		}
	}
}

func TestHandlersSAMLACSRejectsMissingRelayStateOrResponse(t *testing.T) {
	handlers := Handlers{}
	for _, body := range []string{
		"SAMLResponse=raw-response",
		"RelayState=state-1",
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/saml/acs/idp_saml_team_ai", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		recorder := httptest.NewRecorder()
		handlers.HandleSAMLACS(recorder, req)
		if recorder.Code != http.StatusFound {
			t.Fatalf("%s status=%d body=%s", body, recorder.Code, recorder.Body.String())
		}
		location := recorder.Header().Get("Location")
		if location == "" || !bytes.Contains([]byte(location), []byte("external_login_error")) {
			t.Fatalf("%s redirect location=%q", body, location)
		}
	}
}

func TestHandlersSAMLMetadataReturnsXML(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	if _, err := store.CreateProvider(ctx, Provider{
		ID:         "idp_saml_team_ai",
		Name:       "Team AI SAML",
		Type:       ProviderTypeSAML,
		Enabled:    true,
		LoginLabel: "Team AI SAML",
		SAML:       SAMLConfig{IDPSSOURL: "https://idp.example.com/sso", IDPCertificate: "MIIB"},
	}); err != nil {
		t.Fatalf("create saml provider: %v", err)
	}
	handlers := Handlers{
		Store: store,
		SAML:  SAMLService{Store: store, PublicBaseURL: "https://console.example.com"},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/saml/metadata/idp_saml_team_ai", nil)
	recorder := httptest.NewRecorder()
	handlers.HandleSAMLMetadata(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("metadata status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); !bytes.Contains([]byte(got), []byte("application/samlmetadata+xml")) {
		t.Fatalf("content-type=%q", got)
	}
	if body := recorder.Body.String(); !bytes.Contains([]byte(body), []byte("EntityDescriptor")) || !bytes.Contains([]byte(body), []byte("/api/v1/auth/saml/acs/idp_saml_team_ai")) {
		t.Fatalf("unexpected metadata body: %s", body)
	}
}

func TestHandlersCreateAndReturnSAMLProviderConfig(t *testing.T) {
	store := newIdentityTestStore(t)
	handlers := Handlers{
		Store: store,
		RandomID: func(prefix string) (string, error) {
			return "idp_saml_generated", nil
		},
	}
	create := httptest.NewRequest(http.MethodPost, "/api/v1/identity-providers", bytes.NewBufferString(`{
		"name":"Team AI SAML",
		"type":"saml",
		"enabled":true,
		"login_label":"Team AI SAML 登录",
		"default_role_id":"role_viewer",
		"saml":{
			"idp_metadata_xml":"`+jsonEscapeForTest(sampleSAMLMetadataXML())+`",
			"username_attribute":"uid",
			"groups_attribute":"groups"
		}
	}`))
	create.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handlers.HandleProviders(recorder, create)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Data providerPayload `json:"data"`
	}
	decodeIdentityHandlerEnvelope(t, recorder, &envelope)
	if envelope.Data.Type != "saml" || envelope.Data.SAML.UsernameAttribute != "uid" || envelope.Data.SAML.IDPMetadataXML == "" {
		t.Fatalf("unexpected saml provider payload: %+v", envelope.Data)
	}
}

func TestHandlersTestConnectionSupportsSAMLMetadata(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	if _, err := store.CreateProvider(ctx, Provider{
		ID:         "idp_saml_team_ai",
		Name:       "Team AI SAML",
		Type:       ProviderTypeSAML,
		Enabled:    true,
		LoginLabel: "Team AI SAML",
		SAML:       SAMLConfig{IDPMetadataXML: sampleSAMLMetadataXML()},
	}); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	handlers := Handlers{Store: store}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/identity-providers/idp_saml_team_ai/test-connection", bytes.NewBufferString(`{}`))
	recorder := httptest.NewRecorder()
	handlers.HandleTestConnection(recorder, req, "idp_saml_team_ai")
	if recorder.Code != http.StatusOK {
		t.Fatalf("test connection status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	loaded, err := store.GetProvider(ctx, "idp_saml_team_ai")
	if err != nil {
		t.Fatalf("load provider: %v", err)
	}
	if loaded.LastTestStatus != "success" || loaded.LastTestMessage == "" {
		t.Fatalf("unexpected test status: %+v", loaded)
	}
}

func TestHandlersExchangeCreatesPlatformSession(t *testing.T) {
	ctx := context.Background()
	sqlDB := newIdentityHandlerFullDB(t)
	store := NewStore(sqlDB, NewAESGCMSecretCodec("identity-secret"), func(context.Context) int64 { return 1_000 })
	if _, err := store.CreateProvider(ctx, Provider{
		ID:         "idp_team_ai",
		Name:       "Team AI",
		Type:       ProviderTypeOIDC,
		Enabled:    true,
		LoginLabel: "Team AI",
		OIDC:       minimalOIDCConfig(),
	}); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	userID := seedIdentityHandlerUser(t, sqlDB)
	flow := LoginFlowService{
		Store:        store,
		ExchangeTTL:  2 * time.Minute,
		NowMillis:    func(context.Context) int64 { return 1_000 },
		RandomString: sequentialRandom("exchange-code", "exchange-id"),
	}
	code, err := flow.CreateExchange(ctx, ExchangeRequest{UserID: userID, ProviderID: "idp_team_ai", ExternalSubject: "sub-1"})
	if err != nil {
		t.Fatalf("create exchange: %v", err)
	}
	handlers := Handlers{
		LoginFlow: flow,
		SessionAuth: serveriam.AuthService{
			DB:              sqlDB,
			TokenConfig:     serveriam.TokenConfig{JWTSecret: []byte("secret-123"), JWTIssuer: "workstation-cfn", AccessTokenTTL: 15 * time.Minute},
			RefreshTokenTTL: 7 * 24 * time.Hour,
			NowMillis:       func(context.Context) int64 { return 1_000 },
			RandomToken:     func(prefix string) (string, error) { return prefix + "_token", nil },
			RandomID:        func(prefix string) (string, error) { return prefix + "_session", nil },
			Hash:            func(value string) string { return "hash:" + value },
		},
		CookieConfig: serveriam.RefreshCookieConfig{SameSite: http.SameSiteLaxMode, RefreshTokenTTL: 7 * 24 * time.Hour},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/idp/exchange", bytes.NewBufferString(`{"code":"`+code+`"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handlers.HandleExchange(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("exchange status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if len(recorder.Result().Cookies()) == 0 {
		t.Fatal("expected refresh cookie")
	}
	var envelope struct {
		Data serveriam.AuthResponse `json:"data"`
	}
	decodeIdentityHandlerEnvelope(t, recorder, &envelope)
	if envelope.Data.AccessToken == "" || envelope.Data.User.Username != "oidc-user" || envelope.Data.User.RoleCode != "viewer" {
		t.Fatalf("unexpected auth response: %+v", envelope.Data)
	}
}

func newIdentityHandlerFullDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "identity-handler.db"))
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
	if err := serveriam.SeedBuiltinRoles(sqlDB, serveriam.BuiltinRoles()); err != nil {
		t.Fatalf("seed builtin roles: %v", err)
	}
	return sqlDB
}

func seedIdentityHandlerUser(t *testing.T, sqlDB *sql.DB) string {
	t.Helper()
	queries := db.New(sqlDB)
	userID := "usr_oidc"
	err := queries.CreateUser(context.Background(), db.CreateUserParams{
		ID:                userID,
		Username:          "oidc-user",
		PasswordHash:      "identity-managed",
		Role:              "viewer",
		DisplayName:       sql.NullString{String: "OIDC User", Valid: true},
		Description:       sql.NullString{},
		RoleID:            sql.NullString{String: "role_viewer", Valid: true},
		IsSystem:          0,
		Status:            "active",
		TokenVersion:      1,
		PasswordChangedAt: sql.NullInt64{},
		CreatedAt:         1_000,
		UpdatedAt:         1_000,
	})
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return userID
}

func identityAuditRequest(method, path, body string, actor shared.AuditActor) *http.Request {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	return req.WithContext(shared.ContextWithAuditActor(req.Context(), actor))
}

func decodeIdentityHandlerEnvelope(t *testing.T, recorder *httptest.ResponseRecorder, out any) {
	t.Helper()
	if err := json.Unmarshal(recorder.Body.Bytes(), out); err != nil {
		t.Fatalf("decode envelope: %v body=%s", err, recorder.Body.String())
	}
}

type identityAuditCapture struct {
	actors []shared.AuditActor
	events []shared.AuditEvent
}

func (c *identityAuditCapture) RecordAudit(ctx context.Context, actor shared.AuditActor, event shared.AuditEvent) error {
	c.actors = append(c.actors, actor)
	c.events = append(c.events, event)
	return nil
}

func assertIdentityAuditDoesNotContain(t *testing.T, event shared.AuditEvent, forbidden ...string) {
	t.Helper()
	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal audit event: %v", err)
	}
	for _, term := range forbidden {
		if bytes.Contains(bytes.ToLower(payload), bytes.ToLower([]byte(term))) {
			t.Fatalf("audit event leaked %q: %s", term, string(payload))
		}
	}
}

func jsonEscapeForTest(value string) string {
	payload, _ := json.Marshal(value)
	return string(payload[1 : len(payload)-1])
}
