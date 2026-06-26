package identity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	gooidc "github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	db "workstation-cfn/internal/db"
)

var (
	ErrOIDCStateNotFound = errors.New("oidc login state not found")
	ErrOIDCStateConsumed = errors.New("oidc login state consumed")
	ErrOIDCStateExpired  = errors.New("oidc login state expired")
	ErrOIDCNonceMismatch = errors.New("oidc login nonce mismatch")
	ErrShadowUserLocked  = errors.New("identity provider shadow user disabled")
)

type CallbackRequest struct {
	State     string
	Code      string
	ClientIP  string
	UserAgent string
}

type CallbackResult struct {
	ExchangeCode       string
	RedirectAfterLogin string
}

type OIDCCodeExchangeRequest struct {
	Provider     Provider
	Config       OIDCConfig
	Code         string
	PKCEVerifier string
	ClientSecret string
	RedirectURI  string
}

type OIDCTokenSet struct {
	IDToken  string
	UserInfo map[string]any
}

type OIDCVerifyRequest struct {
	Provider   Provider
	Config     OIDCConfig
	RawIDToken string
}

type VerifiedOIDCClaims struct {
	Nonce     string
	RawClaims map[string]any
}

type OIDCCodeExchanger interface {
	ExchangeOIDCCode(ctx context.Context, req OIDCCodeExchangeRequest) (OIDCTokenSet, error)
}

type OIDCClaimsVerifier interface {
	VerifyOIDCClaims(ctx context.Context, req OIDCVerifyRequest) (VerifiedOIDCClaims, error)
}

func (s OIDCService) HandleCallback(ctx context.Context, req CallbackRequest) (CallbackResult, error) {
	if s.Store == nil {
		return CallbackResult{}, ErrProviderUnavailable
	}
	state := strings.TrimSpace(req.State)
	code := strings.TrimSpace(req.Code)
	if state == "" || code == "" {
		return CallbackResult{}, ValidationError{Field: "state", Reason: "and code are required"}
	}
	nowMillis := s.now(ctx)
	tx, err := s.Store.q.GetIdentityLoginTransactionByState(ctx, hashOpaque(state))
	if errors.Is(err, sql.ErrNoRows) {
		return CallbackResult{}, ErrOIDCStateNotFound
	}
	if err != nil {
		return CallbackResult{}, err
	}
	if tx.ConsumedAt > 0 {
		return CallbackResult{}, ErrOIDCStateConsumed
	}
	if tx.ExpiresAt <= nowMillis {
		return CallbackResult{}, ErrOIDCStateExpired
	}
	provider, err := s.Store.GetProvider(ctx, tx.ProviderID)
	if err != nil {
		return CallbackResult{}, err
	}
	if provider.Type != ProviderTypeOIDC || !provider.Enabled {
		return CallbackResult{}, ErrProviderUnavailable
	}
	config := normalizeOIDCConfig(provider.OIDC)
	verifier, err := s.Store.codec.Decode(tx.PkceVerifierSecret)
	if err != nil {
		return CallbackResult{}, err
	}
	clientSecret, err := s.Store.DecodeClientSecret(ctx, provider.ID)
	if err != nil {
		return CallbackResult{}, err
	}
	exchangeCtx, cancelExchange := s.withTimeout(ctx)
	defer cancelExchange()
	tokens, err := s.codeExchanger().ExchangeOIDCCode(exchangeCtx, OIDCCodeExchangeRequest{
		Provider:     provider,
		Config:       config,
		Code:         code,
		PKCEVerifier: verifier,
		ClientSecret: clientSecret,
		RedirectURI:  s.redirectURI(),
	})
	if err != nil {
		return CallbackResult{}, fmt.Errorf("%w: exchange oidc code", ErrProviderUnavailable)
	}
	if strings.TrimSpace(tokens.IDToken) == "" {
		return CallbackResult{}, ValidationError{Field: "id_token", Reason: "is required"}
	}
	verifyCtx, cancelVerify := s.withTimeout(ctx)
	defer cancelVerify()
	verified, err := s.claimsVerifier().VerifyOIDCClaims(verifyCtx, OIDCVerifyRequest{
		Provider:   provider,
		Config:     config,
		RawIDToken: tokens.IDToken,
	})
	if err != nil {
		return CallbackResult{}, fmt.Errorf("%w: verify oidc id token", ErrProviderUnavailable)
	}
	if strings.TrimSpace(verified.Nonce) == "" || hashOpaque(verified.Nonce) != tx.NonceHash {
		return CallbackResult{}, ErrOIDCNonceMismatch
	}
	claims, err := externalClaimsFromOIDC(config, verified.RawClaims, tokens.UserInfo)
	if err != nil {
		return CallbackResult{}, err
	}
	role, err := ResolveRole(ctx, s.Store, provider.ID, claims, provider.DefaultRoleID)
	if err != nil {
		return CallbackResult{}, err
	}
	userID, err := s.Store.UpsertExternalShadowUser(ctx, ExternalShadowUser{
		ProviderID:      provider.ID,
		ProviderType:    ProviderTypeOIDC,
		ExternalSubject: claims.Subject,
		Username:        claims.Username,
		DisplayName:     claims.DisplayName,
		Email:           claims.Email,
		RoleID:          role.ID,
		RoleCode:        role.Code,
	}, s.randomID)
	if err != nil {
		return CallbackResult{}, err
	}
	flow := LoginFlowService{
		Store:        s.Store,
		ExchangeTTL:  s.ExchangeTTL,
		NowMillis:    s.NowMillis,
		RandomString: s.RandomString,
	}
	exchangeCode, err := flow.CreateExchange(ctx, ExchangeRequest{
		UserID:          userID,
		ProviderID:      provider.ID,
		ExternalSubject: claims.Subject,
		ClientIP:        req.ClientIP,
		UserAgent:       req.UserAgent,
	})
	if err != nil {
		return CallbackResult{}, err
	}
	if err := s.Store.q.ConsumeIdentityLoginTransaction(ctx, db.ConsumeIdentityLoginTransactionParams{
		ConsumedAt: nowMillis,
		ID:         tx.ID,
	}); err != nil {
		return CallbackResult{}, err
	}
	redirectAfterLogin := strings.TrimSpace(tx.RedirectAfterLogin)
	if redirectAfterLogin == "" {
		redirectAfterLogin = "#/dashboard"
	}
	return CallbackResult{ExchangeCode: exchangeCode, RedirectAfterLogin: redirectAfterLogin}, nil
}

func (s OIDCService) codeExchanger() OIDCCodeExchanger {
	if s.TokenExchanger != nil {
		return s.TokenExchanger
	}
	return oauth2CodeExchanger{}
}

func (s OIDCService) claimsVerifier() OIDCClaimsVerifier {
	if s.ClaimsVerifier != nil {
		return s.ClaimsVerifier
	}
	return goOIDCClaimsVerifier{}
}

func (s OIDCService) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	timeout := s.HTTPTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return context.WithTimeout(ctx, timeout)
}

func (s OIDCService) randomID(prefix string) (string, error) {
	if s.RandomID != nil {
		return s.RandomID(prefix)
	}
	return randomURLSafeString(16)
}

type oauth2CodeExchanger struct{}

func (oauth2CodeExchanger) ExchangeOIDCCode(ctx context.Context, req OIDCCodeExchangeRequest) (OIDCTokenSet, error) {
	config := normalizeOIDCConfig(req.Config)
	tokenURL := strings.TrimSpace(config.TokenURL)
	if tokenURL == "" {
		tokenURL = strings.TrimRight(config.IssuerURL, "/") + "/oauth2/token"
	}
	oauthConfig := oauth2.Config{
		ClientID:     config.ClientID,
		ClientSecret: req.ClientSecret,
		Endpoint: oauth2.Endpoint{
			AuthURL:  config.AuthorizationURL,
			TokenURL: tokenURL,
		},
		RedirectURL: req.RedirectURI,
		Scopes:      config.Scopes,
	}
	token, err := oauthConfig.Exchange(ctx, req.Code, oauth2.SetAuthURLParam("code_verifier", req.PKCEVerifier))
	if err != nil {
		return OIDCTokenSet{}, err
	}
	rawIDToken, _ := token.Extra("id_token").(string)
	userInfo, err := fetchOIDCUserInfo(ctx, config.UserInfoURL, token.AccessToken)
	if err != nil {
		return OIDCTokenSet{}, err
	}
	return OIDCTokenSet{IDToken: rawIDToken, UserInfo: userInfo}, nil
}

type goOIDCClaimsVerifier struct{}

func (goOIDCClaimsVerifier) VerifyOIDCClaims(ctx context.Context, req OIDCVerifyRequest) (VerifiedOIDCClaims, error) {
	provider, err := gooidc.NewProvider(ctx, req.Config.IssuerURL)
	if err != nil {
		return VerifiedOIDCClaims{}, err
	}
	idToken, err := provider.Verifier(&gooidc.Config{ClientID: req.Config.ClientID}).Verify(ctx, req.RawIDToken)
	if err != nil {
		return VerifiedOIDCClaims{}, err
	}
	rawClaims := map[string]any{}
	if err := idToken.Claims(&rawClaims); err != nil {
		return VerifiedOIDCClaims{}, err
	}
	return VerifiedOIDCClaims{Nonce: idToken.Nonce, RawClaims: rawClaims}, nil
}

func fetchOIDCUserInfo(ctx context.Context, rawURL, accessToken string) (map[string]any, error) {
	if strings.TrimSpace(rawURL) == "" || strings.TrimSpace(accessToken) == "" {
		return nil, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("userinfo status %d", resp.StatusCode)
	}
	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func externalClaimsFromOIDC(config OIDCConfig, idTokenClaims, userInfo map[string]any) (ExternalIdentityClaims, error) {
	merged := map[string]any{}
	for key, value := range userInfo {
		merged[key] = value
	}
	for key, value := range idTokenClaims {
		merged[key] = value
	}
	subject := firstClaimString(merged, config.SubjectClaim)
	if subject == "" {
		return ExternalIdentityClaims{}, ValidationError{Field: config.SubjectClaim, Reason: "is required"}
	}
	username := firstClaimString(merged, config.UsernameClaim)
	if username == "" {
		username = subject
	}
	displayName := firstClaimString(merged, config.DisplayNameClaim)
	if displayName == "" {
		displayName = username
	}
	return ExternalIdentityClaims{
		Subject:     subject,
		Username:    username,
		DisplayName: displayName,
		Email:       firstClaimString(merged, config.EmailClaim),
		Groups:      anyStrings(merged[config.GroupsClaim]),
		RawClaims:   merged,
	}, nil
}

func firstClaimString(claims map[string]any, key string) string {
	if claims == nil {
		return ""
	}
	values := anyStrings(claims[key])
	if len(values) == 0 {
		return ""
	}
	return strings.TrimSpace(values[0])
}
