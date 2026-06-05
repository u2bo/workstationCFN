package iam

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

const RefreshCookieName = "workstation_refresh_token"

type RefreshCookieConfig struct {
	Secure          bool
	SameSite        http.SameSite
	RefreshTokenTTL time.Duration
}

type TokenConfig struct {
	JWTSecret      []byte
	JWTIssuer      string
	AccessTokenTTL time.Duration
}

type AccessTokenSubject struct {
	UserID       string
	SessionID    string
	RoleID       string
	RoleCode     string
	Permissions  []string
	UserVersion  int64
	RoleVersion  int64
	IssuedAtUnix int64
}

type AccessTokenClaims struct {
	Subject     string   `json:"sub"`
	SessionID   string   `json:"sid"`
	RoleID      string   `json:"role_id"`
	RoleCode    string   `json:"role_code"`
	Permissions []string `json:"perms"`
	UserVersion int64    `json:"uv"`
	RoleVersion int64    `json:"rv"`
	IssuedAt    int64    `json:"iat"`
	ExpiresAt   int64    `json:"exp"`
	Type        string   `json:"typ"`
	Issuer      string   `json:"iss"`
}

func SetRefreshCookie(w http.ResponseWriter, cfg RefreshCookieConfig, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     RefreshCookieName,
		Value:    token,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		SameSite: cfg.SameSite,
		Secure:   cfg.Secure,
		MaxAge:   int(cfg.RefreshTokenTTL.Seconds()),
	})
}

func ClearRefreshCookie(w http.ResponseWriter, cfg RefreshCookieConfig) {
	http.SetCookie(w, &http.Cookie{
		Name:     RefreshCookieName,
		Value:    "",
		Path:     "/api/v1/auth",
		HttpOnly: true,
		SameSite: cfg.SameSite,
		Secure:   cfg.Secure,
		MaxAge:   -1,
	})
}

func ReadRefreshCookie(r *http.Request) (string, error) {
	cookie, err := r.Cookie(RefreshCookieName)
	if err != nil {
		return "", err
	}
	if cookie.Value == "" {
		return "", fmt.Errorf("refresh cookie empty")
	}
	return cookie.Value, nil
}

func MintAccessToken(cfg TokenConfig, subject AccessTokenSubject) (string, error) {
	claims := AccessTokenClaims{
		Subject:     subject.UserID,
		SessionID:   subject.SessionID,
		RoleID:      subject.RoleID,
		RoleCode:    subject.RoleCode,
		Permissions: append([]string(nil), subject.Permissions...),
		UserVersion: subject.UserVersion,
		RoleVersion: subject.RoleVersion,
		IssuedAt:    subject.IssuedAtUnix,
		ExpiresAt:   subject.IssuedAtUnix + int64(cfg.AccessTokenTTL.Seconds()),
		Type:        "access",
		Issuer:      cfg.JWTIssuer,
	}

	headerRaw, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	claimsRaw, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	encodedHeader := base64.RawURLEncoding.EncodeToString(headerRaw)
	encodedClaims := base64.RawURLEncoding.EncodeToString(claimsRaw)
	unsigned := encodedHeader + "." + encodedClaims
	mac := hmac.New(sha256.New, cfg.JWTSecret)
	_, _ = mac.Write([]byte(unsigned))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return unsigned + "." + signature, nil
}

func ParseAccessToken(cfg TokenConfig, token string) (AccessTokenClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return AccessTokenClaims{}, fmt.Errorf("invalid jwt segment count")
	}
	unsigned := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, cfg.JWTSecret)
	_, _ = mac.Write([]byte(unsigned))
	expected := mac.Sum(nil)
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return AccessTokenClaims{}, err
	}
	if !hmac.Equal(signature, expected) {
		return AccessTokenClaims{}, fmt.Errorf("jwt signature mismatch")
	}

	var header struct {
		Algorithm string `json:"alg"`
		Type      string `json:"typ"`
	}
	headerRaw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return AccessTokenClaims{}, err
	}
	if err := json.Unmarshal(headerRaw, &header); err != nil {
		return AccessTokenClaims{}, err
	}
	if header.Algorithm != "HS256" {
		return AccessTokenClaims{}, fmt.Errorf("unsupported jwt alg")
	}

	payloadRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return AccessTokenClaims{}, err
	}
	var claims AccessTokenClaims
	if err := json.Unmarshal(payloadRaw, &claims); err != nil {
		return AccessTokenClaims{}, err
	}
	if claims.Issuer != cfg.JWTIssuer {
		return AccessTokenClaims{}, fmt.Errorf("unexpected issuer")
	}
	return claims, nil
}

func ClientIP(r *http.Request) string {
	forwarded := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-For"), ",")[0])
	if forwarded != "" {
		return forwarded
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}
