package app

import (
	"net/http"
	"time"
)

type AuthRuntimeConfig struct {
	JWTSecret       string
	DirectorySecret string
	IdentitySecret  string
	JWTIssuer       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	PublicBaseURL   string
	OIDCStateTTL    time.Duration
	IdPHTTPTimeout  time.Duration
	CookieSecure    bool
	CookieSameSite  http.SameSite
}

type AuthRuntime struct {
	JWTSecret       string
	DirectorySecret string
	IdentitySecret  string
	JWTIssuer       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	PublicBaseURL   string
	OIDCStateTTL    time.Duration
	IdPHTTPTimeout  time.Duration
	CookieSecure    bool
	CookieSameSite  http.SameSite
}

func ResolveAuthRuntime(config AuthRuntimeConfig) AuthRuntime {
	jwtSecret := config.JWTSecret
	if jwtSecret == "" {
		jwtSecret = "workstation-cfn-dev-secret"
	}
	directorySecret := config.DirectorySecret
	if directorySecret == "" {
		directorySecret = "workstation-cfn-directory-dev-secret"
	}
	identitySecret := config.IdentitySecret
	if identitySecret == "" {
		identitySecret = "workstation-cfn-identity-dev-secret"
	}
	jwtIssuer := config.JWTIssuer
	if jwtIssuer == "" {
		jwtIssuer = "workstation-cfn"
	}
	accessTokenTTL := config.AccessTokenTTL
	if accessTokenTTL <= 0 {
		accessTokenTTL = 15 * time.Minute
	}
	refreshTokenTTL := config.RefreshTokenTTL
	if refreshTokenTTL <= 0 {
		refreshTokenTTL = 7 * 24 * time.Hour
	}
	oidcStateTTL := config.OIDCStateTTL
	if oidcStateTTL <= 0 {
		oidcStateTTL = 5 * time.Minute
	}
	idpHTTPTimeout := config.IdPHTTPTimeout
	if idpHTTPTimeout <= 0 {
		idpHTTPTimeout = 10 * time.Second
	}
	sameSite := config.CookieSameSite
	if sameSite == 0 {
		sameSite = http.SameSiteLaxMode
	}
	return AuthRuntime{
		JWTSecret:       jwtSecret,
		DirectorySecret: directorySecret,
		IdentitySecret:  identitySecret,
		JWTIssuer:       jwtIssuer,
		AccessTokenTTL:  accessTokenTTL,
		RefreshTokenTTL: refreshTokenTTL,
		PublicBaseURL:   config.PublicBaseURL,
		OIDCStateTTL:    oidcStateTTL,
		IdPHTTPTimeout:  idpHTTPTimeout,
		CookieSecure:    config.CookieSecure,
		CookieSameSite:  sameSite,
	}
}
