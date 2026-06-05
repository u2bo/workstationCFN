package iam

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"workstation-cfn/internal/server/httpapi"
)

type AuthUser struct {
	ID          string   `json:"id"`
	Username    string   `json:"username"`
	DisplayName string   `json:"display_name"`
	Role        string   `json:"role"`
	RoleID      string   `json:"role_id"`
	RoleCode    string   `json:"role_code"`
	Permissions []string `json:"permissions"`
	Status      string   `json:"status,omitempty"`
	SessionID   string   `json:"session_id,omitempty"`
}

type AuthResponse struct {
	User        AuthUser `json:"user"`
	AccessToken string   `json:"access_token"`
	ExpiresIn   int64    `json:"expires_in"`
}

type SessionBundle struct {
	Response     AuthResponse
	RefreshToken string
	SessionID    string
}

type AuthService struct {
	DB              *sql.DB
	TokenConfig     TokenConfig
	RefreshTokenTTL time.Duration
	NowMillis       func(context.Context) int64
	RandomToken     func(string) (string, error)
	RandomID        func(string) (string, error)
	Hash            func(string) string
}

type authSnapshot struct {
	User        AuthUser
	UserVersion int64
	RoleVersion int64
	RoleStatus  string
}

func (s AuthService) CreateSession(ctx context.Context, userID string, r *http.Request) (SessionBundle, error) {
	snapshot, err := s.loadAuthSnapshot(ctx, userID)
	if err != nil {
		return SessionBundle{}, err
	}
	if snapshot.User.Status != "active" {
		return SessionBundle{}, unauthorized("user is disabled")
	}
	if snapshot.RoleStatus != "active" {
		return SessionBundle{}, unauthorized("role is disabled")
	}

	now := s.now(ctx)
	refreshToken, err := s.randomToken("rfr")
	if err != nil {
		return SessionBundle{}, err
	}
	sessionID, err := s.randomID("ses")
	if err != nil {
		return SessionBundle{}, err
	}
	if err := CreateSession(ctx, s.DB, CreateSessionRequest{
		ID:         sessionID,
		UserID:     userID,
		TokenHash:  s.hashValue(refreshToken),
		ExpiresAt:  now + s.RefreshTokenTTL.Milliseconds(),
		CreatedAt:  now,
		LastUsedAt: now,
		UserAgent:  r.UserAgent(),
		IPAddress:  ClientIP(r),
	}); err != nil {
		return SessionBundle{}, err
	}
	if err := UpdateUserLastLogin(ctx, s.DB, userID, now); err != nil {
		return SessionBundle{}, err
	}
	return s.bundleFromSnapshot(snapshot, refreshToken, sessionID, now)
}

func (s AuthService) RotateSession(ctx context.Context, session SessionRecord, r *http.Request) (SessionBundle, error) {
	snapshot, err := s.loadAuthSnapshot(ctx, session.UserID)
	if err != nil {
		return SessionBundle{}, err
	}
	if snapshot.User.Status != "active" {
		return SessionBundle{}, unauthorized("user is disabled")
	}
	if snapshot.RoleStatus != "active" {
		return SessionBundle{}, unauthorized("role is disabled")
	}

	now := s.now(ctx)
	refreshToken, err := s.randomToken("rfr")
	if err != nil {
		return SessionBundle{}, err
	}
	if err := RotateSessionToken(ctx, s.DB, RotateSessionTokenRequest{
		SessionID:  session.ID,
		TokenHash:  s.hashValue(refreshToken),
		ExpiresAt:  now + s.RefreshTokenTTL.Milliseconds(),
		LastUsedAt: now,
		UserAgent:  r.UserAgent(),
		IPAddress:  ClientIP(r),
	}); err != nil {
		return SessionBundle{}, err
	}
	return s.bundleFromSnapshot(snapshot, refreshToken, session.ID, now)
}

func (s AuthService) AuthenticateAccessToken(ctx context.Context, token string) (AuthUser, error) {
	claims, err := ParseAccessToken(s.TokenConfig, token)
	if err != nil {
		return AuthUser{}, unauthorized("invalid access token")
	}
	nowSec := s.now(ctx) / 1000
	if claims.Type != "access" || claims.ExpiresAt <= nowSec {
		return AuthUser{}, unauthorized("access token expired")
	}

	session, err := GetSessionByID(ctx, s.DB, claims.SessionID)
	if err != nil {
		if err == sql.ErrNoRows {
			return AuthUser{}, unauthorized("session not found")
		}
		return AuthUser{}, err
	}
	if session.UserID != claims.Subject || session.RevokedAt != nil || session.ExpiresAt <= s.now(ctx) {
		return AuthUser{}, unauthorized("session expired")
	}

	snapshot, err := s.loadAuthSnapshot(ctx, claims.Subject)
	if err != nil {
		if err == sql.ErrNoRows {
			return AuthUser{}, unauthorized("user not found")
		}
		return AuthUser{}, err
	}
	userRow, err := GetUser(ctx, s.DB, claims.Subject)
	if err != nil {
		return AuthUser{}, err
	}
	roleRow, err := GetRole(ctx, s.DB, snapshot.User.RoleID)
	if err != nil {
		return AuthUser{}, err
	}
	if userRow.Status != "active" || roleRow.Status != "active" {
		return AuthUser{}, unauthorized("user or role disabled")
	}
	if userRow.TokenVersion != claims.UserVersion ||
		roleRow.PermissionVersion != claims.RoleVersion ||
		snapshot.User.RoleID != claims.RoleID ||
		snapshot.User.RoleCode != claims.RoleCode {
		return AuthUser{}, unauthorized("access token stale")
	}

	snapshot.User.SessionID = session.ID
	if len(claims.Permissions) > 0 {
		snapshot.User.Permissions = claims.Permissions
	}
	return snapshot.User, nil
}

func (s AuthService) RevokeAllSessionsAndBumpUser(ctx context.Context, userID string) error {
	return RevokeAllSessionsAndBumpUser(ctx, s.DB, userID, s.now(ctx))
}

func (s AuthService) loadAuthSnapshot(ctx context.Context, userID string) (authSnapshot, error) {
	userRow, err := GetUser(ctx, s.DB, userID)
	if err != nil {
		return authSnapshot{}, err
	}
	if userRow.RoleID == "" {
		return authSnapshot{}, unauthorized("user role is missing")
	}

	roleRow, err := GetRole(ctx, s.DB, userRow.RoleID)
	if err != nil {
		return authSnapshot{}, err
	}
	perms, err := ListRolePermissions(ctx, s.DB, roleRow.ID)
	if err != nil {
		return authSnapshot{}, err
	}

	roleCode := firstNonEmpty(roleRow.Code, userRow.Role)
	displayName := firstNonEmpty(userRow.DisplayName, userRow.Username)
	return authSnapshot{
		User: AuthUser{
			ID:          userRow.ID,
			Username:    userRow.Username,
			DisplayName: displayName,
			Role:        roleCode,
			RoleID:      roleRow.ID,
			RoleCode:    roleCode,
			Permissions: permissionCodes(perms),
			Status:      userRow.Status,
		},
		UserVersion: userRow.TokenVersion,
		RoleVersion: roleRow.PermissionVersion,
		RoleStatus:  roleRow.Status,
	}, nil
}

func (s AuthService) bundleFromSnapshot(snapshot authSnapshot, refreshToken, sessionID string, nowMillis int64) (SessionBundle, error) {
	accessToken, err := MintAccessToken(s.TokenConfig, AccessTokenSubject{
		UserID:       snapshot.User.ID,
		SessionID:    sessionID,
		RoleID:       snapshot.User.RoleID,
		RoleCode:     snapshot.User.RoleCode,
		Permissions:  snapshot.User.Permissions,
		UserVersion:  snapshot.UserVersion,
		RoleVersion:  snapshot.RoleVersion,
		IssuedAtUnix: nowMillis / 1000,
	})
	if err != nil {
		return SessionBundle{}, err
	}

	snapshot.User.SessionID = sessionID
	return SessionBundle{
		Response: AuthResponse{
			User:        snapshot.User,
			AccessToken: accessToken,
			ExpiresIn:   int64(s.TokenConfig.AccessTokenTTL.Seconds()),
		},
		RefreshToken: refreshToken,
		SessionID:    sessionID,
	}, nil
}

func (s AuthService) now(ctx context.Context) int64 {
	if s.NowMillis != nil {
		return s.NowMillis(ctx)
	}
	return time.Now().UnixMilli()
}

func (s AuthService) randomToken(prefix string) (string, error) {
	if s.RandomToken == nil {
		return "", fmt.Errorf("auth service random token generator is required")
	}
	return s.RandomToken(prefix)
}

func (s AuthService) randomID(prefix string) (string, error) {
	if s.RandomID == nil {
		return "", fmt.Errorf("auth service random id generator is required")
	}
	return s.RandomID(prefix)
}

func (s AuthService) hashValue(value string) string {
	if s.Hash == nil {
		return value
	}
	return s.Hash(value)
}

func unauthorized(message string) error {
	return httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: message}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
