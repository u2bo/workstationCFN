package app

import (
	"net/http"
	"testing"
	"time"
)

func TestResolveAuthRuntimeDefaults(t *testing.T) {
	auth := ResolveAuthRuntime(AuthRuntimeConfig{})

	if auth.JWTSecret != "workstation-cfn-dev-secret" {
		t.Fatalf("jwt secret=%q", auth.JWTSecret)
	}
	if auth.DirectorySecret != "workstation-cfn-directory-dev-secret" {
		t.Fatalf("directory secret=%q", auth.DirectorySecret)
	}
	if auth.DirectorySecret == auth.JWTSecret {
		t.Fatal("directory secret must be isolated from jwt secret")
	}
	if auth.JWTIssuer != "workstation-cfn" {
		t.Fatalf("jwt issuer=%q", auth.JWTIssuer)
	}
	if auth.AccessTokenTTL != 15*time.Minute {
		t.Fatalf("access ttl=%v", auth.AccessTokenTTL)
	}
	if auth.RefreshTokenTTL != 7*24*time.Hour {
		t.Fatalf("refresh ttl=%v", auth.RefreshTokenTTL)
	}
	if auth.CookieSameSite != http.SameSiteLaxMode {
		t.Fatalf("same-site=%v", auth.CookieSameSite)
	}
	if auth.CookieSecure {
		t.Fatal("expected secure cookie default false")
	}
}

func TestResolveAuthRuntimePreservesExplicitValues(t *testing.T) {
	auth := ResolveAuthRuntime(AuthRuntimeConfig{
		JWTSecret:       "secret-1",
		DirectorySecret: "directory-secret-1",
		JWTIssuer:       "issuer-1",
		AccessTokenTTL:  30 * time.Minute,
		RefreshTokenTTL: 12 * time.Hour,
		CookieSecure:    true,
		CookieSameSite:  http.SameSiteStrictMode,
	})

	if auth.JWTSecret != "secret-1" || auth.JWTIssuer != "issuer-1" {
		t.Fatalf("unexpected auth identity: %+v", auth)
	}
	if auth.DirectorySecret != "directory-secret-1" {
		t.Fatalf("unexpected directory secret: %+v", auth)
	}
	if auth.AccessTokenTTL != 30*time.Minute || auth.RefreshTokenTTL != 12*time.Hour {
		t.Fatalf("unexpected auth ttls: %+v", auth)
	}
	if !auth.CookieSecure || auth.CookieSameSite != http.SameSiteStrictMode {
		t.Fatalf("unexpected cookie config: %+v", auth)
	}
}
