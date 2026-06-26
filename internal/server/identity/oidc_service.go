package identity

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"

	db "workstation-cfn/internal/db"
)

var ErrProviderUnavailable = errors.New("identity provider unavailable")

type AuthorizeRequest struct {
	RedirectAfterLogin string
	ClientIP           string
	UserAgent          string
}

type AuthorizeResponse struct {
	AuthorizeURL string
	State        string
}

type OIDCService struct {
	Store          *Store
	PublicBaseURL  string
	StateTTL       time.Duration
	ExchangeTTL    time.Duration
	HTTPTimeout    time.Duration
	NowMillis      func(context.Context) int64
	RandomString   func(int) (string, error)
	RandomID       func(prefix string) (string, error)
	TokenExchanger OIDCCodeExchanger
	ClaimsVerifier OIDCClaimsVerifier
}

func (s OIDCService) AuthorizeURL(ctx context.Context, providerID string, req AuthorizeRequest) (AuthorizeResponse, error) {
	if s.Store == nil {
		return AuthorizeResponse{}, ErrProviderUnavailable
	}
	provider, err := s.Store.GetProvider(ctx, providerID)
	if err != nil {
		return AuthorizeResponse{}, err
	}
	if provider.Type != ProviderTypeOIDC || !provider.Enabled {
		return AuthorizeResponse{}, ErrProviderUnavailable
	}
	config := normalizeOIDCConfig(provider.OIDC)
	authURL := config.AuthorizationURL
	if strings.TrimSpace(authURL) == "" {
		authURL = strings.TrimRight(config.IssuerURL, "/") + "/oauth2/authorize"
	}
	state, err := s.randomString(32)
	if err != nil {
		return AuthorizeResponse{}, err
	}
	nonce, err := s.randomString(32)
	if err != nil {
		return AuthorizeResponse{}, err
	}
	verifier, err := s.randomString(48)
	if err != nil {
		return AuthorizeResponse{}, err
	}
	txID, err := s.randomString(16)
	if err != nil {
		return AuthorizeResponse{}, err
	}
	encodedVerifier, err := s.Store.codec.Encode(verifier)
	if err != nil {
		return AuthorizeResponse{}, err
	}
	nowMillis := s.now(ctx)
	ttl := s.StateTTL
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	if err := s.Store.q.CreateIdentityLoginTransaction(ctx, db.CreateIdentityLoginTransactionParams{
		ID:                 txID,
		ProviderID:         provider.ID,
		StateHash:          hashOpaque(state),
		NonceHash:          hashOpaque(nonce),
		PkceVerifierSecret: encodedVerifier,
		RedirectAfterLogin: req.RedirectAfterLogin,
		ExpiresAt:          nowMillis + ttl.Milliseconds(),
		ClientIp:           req.ClientIP,
		UserAgent:          req.UserAgent,
		CreatedAt:          nowMillis,
	}); err != nil {
		return AuthorizeResponse{}, err
	}
	oauthConfig := oauth2.Config{
		ClientID:    config.ClientID,
		Endpoint:    oauth2.Endpoint{AuthURL: authURL},
		RedirectURL: s.redirectURI(),
		Scopes:      config.Scopes,
	}
	authorizeURL := oauthConfig.AuthCodeURL(
		state,
		oauth2.SetAuthURLParam("nonce", nonce),
		oauth2.SetAuthURLParam("code_challenge", pkceChallenge(verifier)),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
	)
	return AuthorizeResponse{AuthorizeURL: authorizeURL, State: state}, nil
}

func (s OIDCService) redirectURI() string {
	base := strings.TrimRight(s.PublicBaseURL, "/")
	if base == "" {
		base = "http://localhost:63382"
	}
	return base + "/api/v1/auth/oidc/callback"
}

func (s OIDCService) now(ctx context.Context) int64 {
	if s.NowMillis != nil {
		return s.NowMillis(ctx)
	}
	return time.Now().UnixMilli()
}

func (s OIDCService) randomString(size int) (string, error) {
	if s.RandomString != nil {
		return s.RandomString(size)
	}
	return randomURLSafeString(size)
}

func pkceChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func callbackBaseURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return strings.TrimRight(parsed.String(), "/")
}
