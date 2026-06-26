package identity

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSAMLServiceAuthorizeURLCreatesTransactionAndRedirectURL(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	if _, err := store.CreateProvider(ctx, Provider{
		ID:         "idp_saml_team_ai",
		Name:       "Team AI SAML",
		Type:       ProviderTypeSAML,
		Enabled:    true,
		LoginLabel: "Team AI SAML",
		SAML: SAMLConfig{
			IDPSSOURL:      "https://idp.example.com/sso",
			IDPCertificate: "MIIB",
		},
	}); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	service := SAMLService{
		Store:         store,
		PublicBaseURL: "https://console.example.com",
		StateTTL:      5 * time.Minute,
		NowMillis:     func(context.Context) int64 { return 1_000 },
		RandomString:  sequentialRandom("state-1", "request-id-1", "tx-saml-1"),
	}

	resp, err := service.AuthorizeURL(ctx, "idp_saml_team_ai", AuthorizeRequest{RedirectAfterLogin: "#/dashboard"})
	if err != nil {
		t.Fatalf("authorize url: %v", err)
	}
	if resp.State != "state-1" {
		t.Fatalf("state=%q", resp.State)
	}
	parsed, err := url.Parse(resp.AuthorizeURL)
	if err != nil {
		t.Fatalf("parse authorize URL: %v", err)
	}
	if parsed.Scheme != "https" || parsed.Host != "idp.example.com" || parsed.Path != "/sso" {
		t.Fatalf("unexpected destination: %s", resp.AuthorizeURL)
	}
	query := parsed.Query()
	if query.Get("RelayState") != "state-1" || query.Get("SAMLRequest") == "" {
		t.Fatalf("missing SAMLRequest/RelayState: %s", resp.AuthorizeURL)
	}
	var stateHash, nonceHash, requestSecret, redirectAfterLogin string
	if err := store.sqlDB.QueryRow(`SELECT state_hash, nonce_hash, pkce_verifier_secret, redirect_after_login FROM identity_login_transactions WHERE id = ?`, "tx-saml-1").Scan(&stateHash, &nonceHash, &requestSecret, &redirectAfterLogin); err != nil {
		t.Fatalf("query transaction: %v", err)
	}
	if stateHash == "state-1" || nonceHash == "request-id-1" || !strings.HasPrefix(requestSecret, secretVersionPrefix) || redirectAfterLogin != "#/dashboard" {
		t.Fatalf("unexpected transaction state=%q nonce=%q secret=%q redirect=%q", stateHash, nonceHash, requestSecret, redirectAfterLogin)
	}
	requestID, err := decodeSAMLRequestID(store, requestSecret)
	if err != nil {
		t.Fatalf("decode request id: %v", err)
	}
	if requestID != "request-id-1" {
		t.Fatalf("request id=%q", requestID)
	}
}

func TestSAMLServiceACSCreatesShadowUserAndExchangeCode(t *testing.T) {
	ctx := context.Background()
	sqlDB := newIdentityHandlerFullDB(t)
	store := NewStore(sqlDB, NewAESGCMSecretCodec("identity-secret"), func(context.Context) int64 { return 1_000 })
	if _, err := store.CreateProvider(ctx, Provider{
		ID:            "idp_saml_team_ai",
		Name:          "Team AI SAML",
		Type:          ProviderTypeSAML,
		Enabled:       true,
		LoginLabel:    "Team AI SAML",
		DefaultRoleID: "role_viewer",
		SAML: SAMLConfig{
			IDPSSOURL:      "https://idp.example.com/sso",
			IDPCertificate: "MIIB",
		},
	}); err != nil {
		t.Fatalf("create provider: %v", err)
	}
	service := SAMLService{
		Store:         store,
		PublicBaseURL: "https://console.example.com",
		StateTTL:      5 * time.Minute,
		NowMillis:     func(context.Context) int64 { return 1_000 },
		RandomString:  sequentialRandom("state-1", "request-id-1", "tx-saml-1", "exchange-code", "exchange-id"),
		RandomID:      func(prefix string) (string, error) { return "usr_saml", nil },
		ResponseVerifier: fakeSAMLResponseVerifier{
			t:             t,
			wantRequestID: "request-id-1",
			wantResponse:  "raw-saml-response",
			verified: VerifiedSAMLResponse{
				RequestID: "request-id-1",
				Claims: ExternalIdentityClaims{
					Subject:     "sub-1",
					Username:    "alice",
					DisplayName: "Alice",
					Email:       "alice@example.com",
					Groups:      []string{"team-ai-users"},
					RawClaims:   map[string]any{"groups": []string{"team-ai-users"}},
				},
			},
		},
	}
	if _, err := service.AuthorizeURL(ctx, "idp_saml_team_ai", AuthorizeRequest{RedirectAfterLogin: "#/dashboard"}); err != nil {
		t.Fatalf("authorize url: %v", err)
	}

	result, err := service.HandleACS(ctx, SAMLACSRequest{
		SAMLResponse: "raw-saml-response",
		RelayState:   "state-1",
		ClientIP:     "10.0.0.1",
		UserAgent:    "browser",
	})
	if err != nil {
		t.Fatalf("handle acs: %v", err)
	}
	if result.ExchangeCode != "exchange-code" || result.RedirectAfterLogin != "#/dashboard" {
		t.Fatalf("unexpected acs result: %+v", result)
	}

	exchange, err := LoginFlowService{Store: store, NowMillis: func(context.Context) int64 { return 1_000 }}.ConsumeExchange(ctx, result.ExchangeCode)
	if err != nil {
		t.Fatalf("consume exchange: %v", err)
	}
	if exchange.UserID != "usr_saml" || exchange.ProviderID != "idp_saml_team_ai" || exchange.ExternalSubject != "sub-1" {
		t.Fatalf("unexpected exchange: %+v", exchange)
	}

	var source, externalID, username, roleID string
	if err := sqlDB.QueryRow(`SELECT source, external_id, username, role_id FROM users WHERE id = ?`, "usr_saml").Scan(&source, &externalID, &username, &roleID); err != nil {
		t.Fatalf("query shadow user: %v", err)
	}
	if source != "saml:idp_saml_team_ai" || externalID != "sub-1" || username != "alice" || roleID != "role_viewer" {
		t.Fatalf("unexpected shadow user source=%q external=%q username=%q role=%q", source, externalID, username, roleID)
	}

	var consumedAt int64
	if err := sqlDB.QueryRow(`SELECT consumed_at FROM identity_login_transactions WHERE id = ?`, "tx-saml-1").Scan(&consumedAt); err != nil {
		t.Fatalf("query consumed transaction: %v", err)
	}
	if consumedAt == 0 {
		t.Fatal("expected saml login transaction to be consumed")
	}
}

type fakeSAMLResponseVerifier struct {
	t             *testing.T
	wantRequestID string
	wantResponse  string
	verified      VerifiedSAMLResponse
}

func (f fakeSAMLResponseVerifier) VerifySAMLResponse(ctx context.Context, req SAMLVerifyRequest) (VerifiedSAMLResponse, error) {
	f.t.Helper()
	if req.RequestID != f.wantRequestID || req.RawBase64Response != f.wantResponse {
		f.t.Fatalf("unexpected saml verify request: %+v", req)
	}
	if req.Config.ACSURL != "https://console.example.com/api/v1/auth/saml/acs/idp_saml_team_ai" {
		f.t.Fatalf("acs url=%q", req.Config.ACSURL)
	}
	return f.verified, nil
}
