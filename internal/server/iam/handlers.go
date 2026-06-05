package iam

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"workstation-cfn/internal/server/httpapi"
)

type Handlers struct {
	DB           *sql.DB
	AuthService  AuthService
	PasswordHash func(string) string
	CookieConfig RefreshCookieConfig
}

func (h Handlers) RegisterRoutes(mux *http.ServeMux) {
	if mux == nil {
		return
	}
	mux.HandleFunc("/api/v1/auth/bootstrap", h.handleBootstrap)
	mux.HandleFunc("/api/v1/auth/login", h.handleLogin)
	mux.HandleFunc("/api/v1/auth/refresh", h.handleRefresh)
	mux.HandleFunc("/api/v1/auth/logout", h.WithAuth(h.handleLogout))
	mux.HandleFunc("/api/v1/auth/logout-all", h.WithAuth(h.handleLogoutAll))
	mux.HandleFunc("/api/v1/auth/me", h.WithAuth(h.handleMe))
}

func (h Handlers) WithAuth(next func(http.ResponseWriter, *http.Request, AuthUser)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := BearerToken(r)
		if token == "" {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "missing access token"})
			return
		}
		user, err := h.AuthService.AuthenticateAccessToken(r.Context(), token)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		next(w, r, user)
	}
}

func (h Handlers) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	switch r.Method {
	case http.MethodGet:
		count, err := CountUsers(ctx, h.DB)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"initialized": count > 0})
	case http.MethodPost:
		count, err := CountUsers(ctx, h.DB)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		if count > 0 {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusConflict, Code: "ALREADY_INITIALIZED", Message: "administrator already initialized"})
			return
		}
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		if req.Username == "" {
			req.Username = "admin"
		}
		if req.Password == "" {
			req.Password = "ChangeMe123!"
		}
		bundle, err := h.createUserAndSession(ctx, req.Username, req.Password, r)
		if err != nil {
			httpapi.WriteError(w, err)
			return
		}
		h.setRefreshCookie(w, bundle.RefreshToken)
		httpapi.WriteJSONStatus(w, http.StatusCreated, bundle.Response)
	default:
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
	}
}

func (h Handlers) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}

	row, err := GetUserByUsername(r.Context(), h.DB, req.Username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "invalid username or password"})
			return
		}
		httpapi.WriteError(w, err)
		return
	}
	if row.PasswordHash != h.passwordHashValue(req.Password) {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "invalid username or password"})
		return
	}
	if row.Status != "active" || (row.RoleStatus != "" && row.RoleStatus != "active") {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "user is disabled"})
		return
	}

	bundle, err := h.AuthService.CreateSession(r.Context(), row.ID, r)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	h.setRefreshCookie(w, bundle.RefreshToken)
	httpapi.WriteJSON(w, http.StatusOK, bundle.Response)
}

func (h Handlers) handleRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	refreshToken, err := ReadRefreshCookie(r)
	if err != nil {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "refresh token missing"})
		return
	}
	session, err := GetSessionByTokenHash(r.Context(), h.DB, h.AuthService.hashValue(refreshToken), h.AuthService.now(r.Context()))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "refresh token invalid"})
			return
		}
		httpapi.WriteError(w, err)
		return
	}

	bundle, err := h.AuthService.RotateSession(r.Context(), session, r)
	if err != nil {
		httpapi.WriteError(w, err)
		return
	}
	h.setRefreshCookie(w, bundle.RefreshToken)
	httpapi.WriteJSON(w, http.StatusOK, bundle.Response)
}

func (h Handlers) handleLogout(w http.ResponseWriter, r *http.Request, user AuthUser) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if user.SessionID == "" {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "session missing"})
		return
	}
	if err := RevokeSessionByID(r.Context(), h.DB, user.SessionID, h.AuthService.now(r.Context())); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	h.clearRefreshCookie(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h Handlers) handleLogoutAll(w http.ResponseWriter, r *http.Request, user AuthUser) {
	if r.Method != http.MethodPost {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"})
		return
	}
	if err := h.AuthService.RevokeAllSessionsAndBumpUser(r.Context(), user.ID); err != nil {
		httpapi.WriteError(w, err)
		return
	}
	h.clearRefreshCookie(w)
	httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h Handlers) handleMe(w http.ResponseWriter, r *http.Request, user AuthUser) {
	httpapi.WriteJSON(w, http.StatusOK, user)
}

func (h Handlers) createUserAndSession(ctx context.Context, username, password string, r *http.Request) (SessionBundle, error) {
	now := h.AuthService.now(ctx)
	userID, err := h.AuthService.randomID("usr")
	if err != nil {
		return SessionBundle{}, err
	}
	if err := CreateUser(ctx, h.DB, CreateUserRequest{
		ID:                userID,
		Username:          username,
		PasswordHash:      h.passwordHashValue(password),
		Role:              "admin",
		DisplayName:       username,
		Description:       "系统默认管理员",
		RoleID:            "role_admin",
		IsSystem:          true,
		Status:            "active",
		TokenVersion:      1,
		PasswordChangedAt: now,
		CreatedAt:         now,
		UpdatedAt:         now,
	}); err != nil {
		return SessionBundle{}, err
	}
	return h.AuthService.CreateSession(ctx, userID, r)
}

func (h Handlers) setRefreshCookie(w http.ResponseWriter, token string) {
	SetRefreshCookie(w, h.CookieConfig, token)
}

func (h Handlers) clearRefreshCookie(w http.ResponseWriter) {
	ClearRefreshCookie(w, h.CookieConfig)
}

func (h Handlers) passwordHashValue(value string) string {
	if h.PasswordHash == nil {
		return value
	}
	return h.PasswordHash(value)
}

func BearerToken(r *http.Request) string {
	header := r.Header.Get("authorization")
	if strings.HasPrefix(strings.ToLower(header), "bearer ") {
		return strings.TrimSpace(header[7:])
	}
	return ""
}
