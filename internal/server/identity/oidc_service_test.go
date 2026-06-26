package identity

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestOIDCServiceAuthorizeURLStoresHashedStateNonceAndEncryptedPKCE(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	if _, err := store.CreateProvider(ctx, Provider{
		ID:         "idp_team_ai",
		Name:       "Team AI",
		Type:       ProviderTypeOIDC,
		Enabled:    true,
		LoginLabel: "Team AI",
		OIDC: OIDCConfig{
			IssuerURL:        "https://team-ai.example.com",
			ClientID:         "workstation-cfn",
			AuthorizationURL: "https://team-ai.example.com/oauth2/authorize",
		},
		ClientSecret: "secret",
	}); err != nil {
		t.Fatalf("create provider: %v", err)
	}

	service := OIDCService{
		Store:         store,
		PublicBaseURL: "https://console.example.com/base/",
		StateTTL:      5 * time.Minute,
		NowMillis:     func(context.Context) int64 { return 1_000 },
		RandomString:  sequentialRandom("state-1", "nonce-1", "verifier-1", "tx-1"),
	}
	resp, err := service.AuthorizeURL(ctx, "idp_team_ai", AuthorizeRequest{RedirectAfterLogin: "#/dashboard", ClientIP: "10.0.0.1", UserAgent: "test"})
	if err != nil {
		t.Fatalf("authorize URL: %v", err)
	}
	if resp.State != "state-1" {
		t.Fatalf("state=%q", resp.State)
	}
	parsed, err := url.Parse(resp.AuthorizeURL)
	if err != nil {
		t.Fatalf("parse authorize URL: %v", err)
	}
	query := parsed.Query()
	if query.Get("client_id") != "workstation-cfn" {
		t.Fatalf("client_id=%q", query.Get("client_id"))
	}
	if query.Get("redirect_uri") != "https://console.example.com/base/api/v1/auth/oidc/callback" {
		t.Fatalf("redirect_uri=%q", query.Get("redirect_uri"))
	}
	if query.Get("scope") != "openid profile email" {
		t.Fatalf("scope=%q", query.Get("scope"))
	}
	if query.Get("nonce") != "nonce-1" {
		t.Fatalf("nonce=%q", query.Get("nonce"))
	}
	if query.Get("code_challenge_method") != "S256" || query.Get("code_challenge") == "" {
		t.Fatalf("missing PKCE params: %s", resp.AuthorizeURL)
	}

	var stateHash, nonceHash, pkceSecret string
	if err := store.sqlDB.QueryRow(`SELECT state_hash, nonce_hash, pkce_verifier_secret FROM identity_login_transactions WHERE id = ?`, "tx-1").Scan(&stateHash, &nonceHash, &pkceSecret); err != nil {
		t.Fatalf("query transaction: %v", err)
	}
	if stateHash == "state-1" || nonceHash == "nonce-1" || !strings.HasPrefix(pkceSecret, secretVersionPrefix) {
		t.Fatalf("transaction should store hashed state/nonce and encrypted PKCE, got state=%q nonce=%q pkce=%q", stateHash, nonceHash, pkceSecret)
	}
	verifier, err := store.codec.Decode(pkceSecret)
	if err != nil {
		t.Fatalf("decode PKCE: %v", err)
	}
	if verifier != "verifier-1" {
		t.Fatalf("verifier=%q", verifier)
	}
}

func TestOIDCServiceRejectsDisabledProvider(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	if _, err := store.CreateProvider(ctx, Provider{ID: "idp_disabled", Name: "Disabled", Type: ProviderTypeOIDC, LoginLabel: "Disabled", OIDC: minimalOIDCConfig()}); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	service := OIDCService{Store: store, PublicBaseURL: "https://console.example.com"}
	if _, err := service.AuthorizeURL(ctx, "idp_disabled", AuthorizeRequest{}); err == nil {
		t.Fatal("expected disabled provider to be rejected")
	}
}

func TestOIDCServiceCallbackCreatesShadowUserAndExchangeCode(t *testing.T) {
	ctx := context.Background()
	sqlDB := newIdentityHandlerFullDB(t)
	store := NewStore(sqlDB, NewAESGCMSecretCodec("identity-secret"), func(context.Context) int64 { return 1_000 })
	if _, err := store.CreateProvider(ctx, Provider{
		ID:            "idp_team_ai",
		Name:          "Team AI",
		Type:          ProviderTypeOIDC,
		Enabled:       true,
		LoginLabel:    "Team AI",
		DefaultRoleID: "role_viewer",
		OIDC: OIDCConfig{
			IssuerURL:        "https://team-ai.example.com",
			ClientID:         "workstation-cfn",
			AuthorizationURL: "https://team-ai.example.com/oauth2/authorize",
			TokenURL:         "https://team-ai.example.com/oauth2/token",
		},
		ClientSecret: "client-secret",
	}); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	service := OIDCService{
		Store:         store,
		PublicBaseURL: "https://console.example.com",
		NowMillis:     func(context.Context) int64 { return 1_000 },
		RandomString:  sequentialRandom("state-1", "nonce-1", "verifier-1", "tx-1", "exchange-code", "exchange-id"),
		RandomID:      func(prefix string) (string, error) { return "usr_oidc", nil },
		TokenExchanger: fakeTokenExchanger{
			t:              t,
			wantCode:       "auth-code",
			wantVerifier:   "verifier-1",
			wantSecret:     "client-secret",
			returnIDToken:  "raw-id-token",
			returnUserInfo: map[string]any{"email": "alice@example.com"},
		},
		ClaimsVerifier: fakeClaimsVerifier{
			t:              t,
			wantRawIDToken: "raw-id-token",
			claims: VerifiedOIDCClaims{
				Nonce: "nonce-1",
				RawClaims: map[string]any{
					"sub":                "sub-1",
					"preferred_username": "alice",
					"name":               "Alice",
					"email":              "alice@example.com",
					"groups":             []any{"team-ai-users"},
				},
			},
		},
	}
	if _, err := service.AuthorizeURL(ctx, "idp_team_ai", AuthorizeRequest{RedirectAfterLogin: "#/dashboard"}); err != nil {
		t.Fatalf("authorize url: %v", err)
	}

	result, err := service.HandleCallback(ctx, CallbackRequest{State: "state-1", Code: "auth-code", ClientIP: "10.0.0.1", UserAgent: "browser"})
	if err != nil {
		t.Fatalf("handle callback: %v", err)
	}
	if result.ExchangeCode != "exchange-code" || result.RedirectAfterLogin != "#/dashboard" {
		t.Fatalf("unexpected callback result: %+v", result)
	}

	exchange, err := LoginFlowService{Store: store, NowMillis: func(context.Context) int64 { return 1_000 }}.ConsumeExchange(ctx, result.ExchangeCode)
	if err != nil {
		t.Fatalf("consume exchange: %v", err)
	}
	if exchange.UserID != "usr_oidc" || exchange.ProviderID != "idp_team_ai" || exchange.ExternalSubject != "sub-1" {
		t.Fatalf("unexpected exchange: %+v", exchange)
	}

	var source, externalID, username, roleID string
	if err := sqlDB.QueryRow(`SELECT source, external_id, username, role_id FROM users WHERE id = ?`, "usr_oidc").Scan(&source, &externalID, &username, &roleID); err != nil {
		t.Fatalf("query shadow user: %v", err)
	}
	if source != "oidc:idp_team_ai" || externalID != "sub-1" || username != "alice" || roleID != "role_viewer" {
		t.Fatalf("unexpected shadow user source=%q external=%q username=%q role=%q", source, externalID, username, roleID)
	}
}

func sequentialRandom(values ...string) func(int) (string, error) {
	index := 0
	return func(int) (string, error) {
		if index >= len(values) {
			return values[len(values)-1], nil
		}
		value := values[index]
		index++
		return value, nil
	}
}

type fakeTokenExchanger struct {
	t              *testing.T
	wantCode       string
	wantVerifier   string
	wantSecret     string
	returnIDToken  string
	returnUserInfo map[string]any
}

func (f fakeTokenExchanger) ExchangeOIDCCode(ctx context.Context, req OIDCCodeExchangeRequest) (OIDCTokenSet, error) {
	f.t.Helper()
	if req.Code != f.wantCode || req.PKCEVerifier != f.wantVerifier || req.ClientSecret != f.wantSecret {
		f.t.Fatalf("unexpected exchange request: %+v", req)
	}
	return OIDCTokenSet{IDToken: f.returnIDToken, UserInfo: f.returnUserInfo}, nil
}

type fakeClaimsVerifier struct {
	t              *testing.T
	wantRawIDToken string
	claims         VerifiedOIDCClaims
}

func (f fakeClaimsVerifier) VerifyOIDCClaims(ctx context.Context, req OIDCVerifyRequest) (VerifiedOIDCClaims, error) {
	f.t.Helper()
	if req.RawIDToken != f.wantRawIDToken {
		f.t.Fatalf("raw id token=%q", req.RawIDToken)
	}
	return f.claims, nil
}
