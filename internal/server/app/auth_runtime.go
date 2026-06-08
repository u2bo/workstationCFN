package app

import (
	"net/http"
	"time"
)

type AuthRuntimeConfig struct {
	JWTSecret       string
	JWTIssuer       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	CookieSecure    bool
	CookieSameSite  http.SameSite
}

type AuthRuntime struct {
	JWTSecret       string
	JWTIssuer       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	CookieSecure    bool
	CookieSameSite  http.SameSite
}

func ResolveAuthRuntime(config AuthRuntimeConfig) AuthRuntime {
	jwtSecret := config.JWTSecret
	if jwtSecret == "" {
		jwtSecret = "workstation-cfn-dev-secret"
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
	sameSite := config.CookieSameSite
	if sameSite == 0 {
		sameSite = http.SameSiteLaxMode
	}
	return AuthRuntime{
		JWTSecret:       jwtSecret,
		JWTIssuer:       jwtIssuer,
		AccessTokenTTL:  accessTokenTTL,
		RefreshTokenTTL: refreshTokenTTL,
		CookieSecure:    config.CookieSecure,
		CookieSameSite:  sameSite,
	}
}
