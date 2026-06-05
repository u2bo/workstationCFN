package iam

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRefreshCookieLifecycle(t *testing.T) {
	cfg := RefreshCookieConfig{
		Secure:          true,
		SameSite:        http.SameSiteStrictMode,
		RefreshTokenTTL: 2 * time.Hour,
	}

	rec := httptest.NewRecorder()
	SetRefreshCookie(rec, cfg, "token-123")
	res := rec.Result()
	defer res.Body.Close()

	cookies := res.Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies=%d, want 1", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != RefreshCookieName || cookie.Value != "token-123" {
		t.Fatalf("unexpected refresh cookie: %+v", cookie)
	}
	if cookie.Path != "/api/v1/auth" || !cookie.HttpOnly || !cookie.Secure {
		t.Fatalf("unexpected cookie flags: %+v", cookie)
	}
	if cookie.SameSite != http.SameSiteStrictMode || cookie.MaxAge != int((2*time.Hour).Seconds()) {
		t.Fatalf("unexpected cookie options: %+v", cookie)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	req.AddCookie(cookie)
	refreshToken, err := ReadRefreshCookie(req)
	if err != nil {
		t.Fatalf("read refresh cookie: %v", err)
	}
	if refreshToken != "token-123" {
		t.Fatalf("refresh token=%q, want token-123", refreshToken)
	}

	clearRec := httptest.NewRecorder()
	ClearRefreshCookie(clearRec, cfg)
	clearRes := clearRec.Result()
	defer clearRes.Body.Close()
	cleared := clearRes.Cookies()[0]
	if cleared.Name != RefreshCookieName || cleared.MaxAge != -1 || cleared.Value != "" {
		t.Fatalf("unexpected cleared cookie: %+v", cleared)
	}
}

func TestReadRefreshCookieRejectsMissingOrEmptyCookie(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	if _, err := ReadRefreshCookie(req); err == nil {
		t.Fatal("expected missing refresh cookie error")
	}

	req.AddCookie(&http.Cookie{Name: RefreshCookieName, Value: ""})
	if _, err := ReadRefreshCookie(req); err == nil {
		t.Fatal("expected empty refresh cookie error")
	}
}

func TestAccessTokenMintAndParseRoundTrip(t *testing.T) {
	cfg := TokenConfig{
		JWTSecret:      []byte("secret-123"),
		JWTIssuer:      "workstation-cfn",
		AccessTokenTTL: 15 * time.Minute,
	}

	token, err := MintAccessToken(cfg, AccessTokenSubject{
		UserID:       "usr_1",
		SessionID:    "ses_1",
		RoleID:       "role_admin",
		RoleCode:     "admin",
		Permissions:  []string{"dashboard:view", "nodes:view"},
		UserVersion:  3,
		RoleVersion:  7,
		IssuedAtUnix: 1700000000,
	})
	if err != nil {
		t.Fatalf("mint access token: %v", err)
	}

	claims, err := ParseAccessToken(cfg, token)
	if err != nil {
		t.Fatalf("parse access token: %v", err)
	}
	if claims.Subject != "usr_1" || claims.SessionID != "ses_1" || claims.RoleID != "role_admin" || claims.RoleCode != "admin" {
		t.Fatalf("unexpected claims identity: %+v", claims)
	}
	if len(claims.Permissions) != 2 || claims.UserVersion != 3 || claims.RoleVersion != 7 {
		t.Fatalf("unexpected claims permissions/version: %+v", claims)
	}
	if claims.IssuedAt != 1700000000 || claims.ExpiresAt != 1700000000+int64((15*time.Minute).Seconds()) {
		t.Fatalf("unexpected claims timing: %+v", claims)
	}
}

func TestParseAccessTokenRejectsTamperedTokenAndWrongIssuer(t *testing.T) {
	cfg := TokenConfig{
		JWTSecret:      []byte("secret-123"),
		JWTIssuer:      "workstation-cfn",
		AccessTokenTTL: 5 * time.Minute,
	}
	token, err := MintAccessToken(cfg, AccessTokenSubject{
		UserID:       "usr_1",
		SessionID:    "ses_1",
		RoleID:       "role_admin",
		RoleCode:     "admin",
		UserVersion:  1,
		RoleVersion:  1,
		IssuedAtUnix: 1700000000,
	})
	if err != nil {
		t.Fatalf("mint access token: %v", err)
	}

	if _, err := ParseAccessToken(TokenConfig{
		JWTSecret:      []byte("secret-123"),
		JWTIssuer:      "unexpected",
		AccessTokenTTL: 5 * time.Minute,
	}, token); err == nil {
		t.Fatal("expected wrong issuer parse error")
	}

	tampered := token[:len(token)-1] + "x"
	if _, err := ParseAccessToken(cfg, tampered); err == nil {
		t.Fatal("expected tampered token parse error")
	}
}

func TestClientIPPrefersForwardedHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.10, 10.0.0.2")
	req.RemoteAddr = "192.168.0.20:8080"
	if got := ClientIP(req); got != "203.0.113.10" {
		t.Fatalf("client ip=%q, want forwarded ip", got)
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "192.168.0.20:8080"
	if got := ClientIP(req); got != "192.168.0.20" {
		t.Fatalf("client ip=%q, want remote host", got)
	}
}
