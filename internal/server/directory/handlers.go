package directory

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"workstation-cfn/internal/server/httpapi"
	serveriam "workstation-cfn/internal/server/iam"
	"workstation-cfn/internal/server/shared"
)

type Handlers struct {
	Store          *Store
	DirectoryAuth  AuthService
	SessionAuth    serveriam.AuthService
	CookieConfig   serveriam.RefreshCookieConfig
	RandomID       func(prefix string) (string, error)
	AuditRecorder  shared.AuditRecorder
	LoginProviders LoginProviderLister
}

type loginOptionsResponse struct {
	LocalEnabled       bool                  `json:"local_enabled"`
	LDAPEnabled        bool                  `json:"ldap_enabled"`
	LDAPLabel          string                `json:"ldap_label"`
	DefaultLoginMethod string                `json:"default_login_method"`
	Providers          []LoginProviderOption `json:"providers"`
}

type LoginProviderOption struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Label     string `json:"label"`
	LoginMode string `json:"login_mode"`
	Default   bool   `json:"default,omitempty"`
}

type LoginProviderLister interface {
	ListLoginProviders(ctx context.Context) ([]LoginProviderOption, error)
}

type settingsPayload struct {
	Enabled              bool   `json:"enabled"`
	LoginLabel           string `json:"login_label"`
	DefaultLoginMethod   string `json:"default_login_method"`
	ServerURL            string `json:"server_url"`
	StartTLSEnabled      bool   `json:"start_tls_enabled"`
	TLSSkipVerify        bool   `json:"tls_skip_verify"`
	BindDN               string `json:"bind_dn"`
	BindPassword         string `json:"bind_password,omitempty"`
	BindPasswordSet      bool   `json:"bind_password_set"`
	UserBaseDN           string `json:"user_base_dn"`
	UserFilter           string `json:"user_filter"`
	UsernameAttribute    string `json:"username_attribute"`
	DisplayNameAttribute string `json:"display_name_attribute"`
	EmailAttribute       string `json:"email_attribute"`
	GroupBaseDN          string `json:"group_base_dn"`
	GroupFilter          string `json:"group_filter"`
	GroupNameAttribute   string `json:"group_name_attribute"`
	GroupMemberAttribute string `json:"group_member_attribute"`
	DefaultRoleID        string `json:"default_role_id"`
}

type roleMappingPayload struct {
	ID             string `json:"id"`
	GroupMatchType string `json:"group_match_type"`
	GroupValue     string `json:"group_value"`
	RoleID         string `json:"role_id"`
	Priority       int64  `json:"priority"`
	Enabled        bool   `json:"enabled"`
}

func (h Handlers) RegisterPublicRoutes(mux *http.ServeMux) {
	if mux == nil {
		return
	}
	mux.HandleFunc("/api/v1/auth/login-options", h.HandleLoginOptions)
	mux.HandleFunc("/api/v1/auth/ldap-login", h.HandleLDAPLogin)
}

func (h Handlers) HandleLoginOptions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeDirectoryError(w, methodNotAllowed())
		return
	}
	settings, err := h.settings(r)
	if err != nil {
		writeDirectoryError(w, err)
		return
	}
	providers, err := h.loginProviders(r)
	if err != nil {
		writeDirectoryError(w, err)
		return
	}
	defaultMethod := settings.DefaultLoginMethod
	for _, provider := range providers {
		if provider.Default {
			defaultMethod = "provider"
			break
		}
	}
	httpapi.WriteJSON(w, http.StatusOK, loginOptionsResponse{
		LocalEnabled:       true,
		LDAPEnabled:        settings.Enabled,
		LDAPLabel:          settings.LoginLabel,
		DefaultLoginMethod: defaultMethod,
		Providers:          providers,
	})
}

func (h Handlers) HandleLDAPLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeDirectoryError(w, methodNotAllowed())
		return
	}
	var req LoginRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	result, err := h.DirectoryAuth.Authenticate(r.Context(), req)
	if err != nil {
		if auditErr := h.recordAudit(r, ldapLoginFailureAuditEvent(r, req.Username, err)); auditErr != nil {
			writeDirectoryError(w, auditErr)
			return
		}
		writeDirectoryError(w, err)
		return
	}
	bundle, err := h.SessionAuth.CreateSession(r.Context(), result.UserID, r)
	if err != nil {
		if auditErr := h.recordAudit(r, ldapLoginFailureAuditEvent(r, req.Username, err)); auditErr != nil {
			writeDirectoryError(w, auditErr)
			return
		}
		writeDirectoryError(w, err)
		return
	}
	if auditErr := h.recordAuditWithActor(r, directoryAuditActorFromAuthUser(r, bundle.Response.User), ldapLoginSuccessAuditEvent(r, result, bundle.SessionID)); auditErr != nil {
		writeDirectoryError(w, auditErr)
		return
	}
	serveriam.SetRefreshCookie(w, h.CookieConfig, bundle.RefreshToken)
	httpapi.WriteJSON(w, http.StatusOK, bundle.Response)
}

func (h Handlers) HandleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		settings, err := h.settings(r)
		if err != nil {
			writeDirectoryError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, settingsResponse(settings))
	case http.MethodPut:
		var req settingsPayload
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		settings, err := h.Store.SaveSettings(r.Context(), settingsFromPayload(req))
		if err != nil {
			writeDirectoryError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, directorySettingsAuditEvent(settings, req)); auditErr != nil {
			writeDirectoryError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, settingsResponse(settings))
	default:
		writeDirectoryError(w, methodNotAllowed())
	}
}

func (h Handlers) HandleTestConnection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeDirectoryError(w, methodNotAllowed())
		return
	}
	settings, err := h.settingsWithBindPassword(r)
	if err != nil {
		writeDirectoryError(w, err)
		return
	}
	if h.DirectoryAuth.Client == nil {
		if auditErr := h.recordAudit(r, directoryTestConnectionAuditEvent(settings, shared.AuditResultFailure, safeDirectoryFailureReason(ErrDirectoryUnavailable))); auditErr != nil {
			writeDirectoryError(w, auditErr)
			return
		}
		writeDirectoryError(w, ErrDirectoryUnavailable)
		return
	}
	if err := h.DirectoryAuth.Client.TestConnection(r.Context(), settings); err != nil {
		if auditErr := h.recordAudit(r, directoryTestConnectionAuditEvent(settings, shared.AuditResultFailure, safeDirectoryFailureReason(err))); auditErr != nil {
			writeDirectoryError(w, auditErr)
			return
		}
		writeDirectoryError(w, err)
		return
	}
	if auditErr := h.recordAudit(r, directoryTestConnectionAuditEvent(settings, shared.AuditResultSuccess, "")); auditErr != nil {
		writeDirectoryError(w, auditErr)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "connection succeeded"})
}

func (h Handlers) HandleTestLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeDirectoryError(w, methodNotAllowed())
		return
	}
	var req LoginRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	result, err := h.DirectoryAuth.Authenticate(r.Context(), req)
	if err != nil {
		if auditErr := h.recordAudit(r, directoryTestLoginFailureAuditEvent(req.Username, err)); auditErr != nil {
			writeDirectoryError(w, auditErr)
			return
		}
		writeDirectoryError(w, err)
		return
	}
	if auditErr := h.recordAudit(r, directoryTestLoginSuccessAuditEvent(result)); auditErr != nil {
		writeDirectoryError(w, auditErr)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"username":        result.Username,
		"display_name":    result.DisplayName,
		"email":           result.Email,
		"user_dn":         result.UserDN,
		"groups":          result.Groups,
		"role_id":         result.RoleID,
		"role_code":       result.RoleCode,
		"matched_mapping": result.MatchedMappingID,
	})
}

func (h Handlers) HandleRoleMappings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		mappings, err := h.Store.ListRoleMappings(r.Context())
		if err != nil {
			writeDirectoryError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, roleMappingResponses(mappings))
	case http.MethodPost:
		var req roleMappingPayload
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		if strings.TrimSpace(req.ID) == "" {
			id, err := h.randomID("dir_map")
			if err != nil {
				writeDirectoryError(w, err)
				return
			}
			req.ID = id
		}
		if err := h.Store.CreateRoleMapping(r.Context(), roleMappingFromPayload(req)); err != nil {
			writeDirectoryError(w, err)
			return
		}
		mapping, err := h.Store.GetRoleMapping(r.Context(), req.ID)
		if err != nil {
			writeDirectoryError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, directoryRoleMappingAuditEvent("create_role_mapping", mapping)); auditErr != nil {
			writeDirectoryError(w, auditErr)
			return
		}
		httpapi.WriteJSONStatus(w, http.StatusCreated, roleMappingResponse(mapping))
	default:
		writeDirectoryError(w, methodNotAllowed())
	}
}

func (h Handlers) HandleRoleMappingRoute(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/api/v1/directory/role-mappings/"))
	if id == "" {
		writeDirectoryError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "role mapping not found"})
		return
	}
	switch r.Method {
	case http.MethodPatch:
		var req roleMappingPayload
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		req.ID = id
		if err := h.Store.UpdateRoleMapping(r.Context(), roleMappingFromPayload(req)); err != nil {
			writeDirectoryError(w, err)
			return
		}
		mapping, err := h.Store.GetRoleMapping(r.Context(), id)
		if err != nil {
			writeDirectoryError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, directoryRoleMappingAuditEvent("update_role_mapping", mapping)); auditErr != nil {
			writeDirectoryError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case http.MethodDelete:
		mapping, err := h.Store.GetRoleMapping(r.Context(), id)
		if err != nil {
			writeDirectoryError(w, err)
			return
		}
		if err := h.Store.DeleteRoleMapping(r.Context(), id); err != nil {
			writeDirectoryError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, directoryRoleMappingAuditEvent("delete_role_mapping", mapping)); auditErr != nil {
			writeDirectoryError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		writeDirectoryError(w, methodNotAllowed())
	}
}

func (h Handlers) settings(r *http.Request) (Settings, error) {
	if h.Store == nil {
		return Settings{}, ErrDirectoryUnavailable
	}
	return h.Store.GetSettings(r.Context())
}

func (h Handlers) settingsWithBindPassword(r *http.Request) (Settings, error) {
	settings, err := h.settings(r)
	if err != nil {
		return Settings{}, err
	}
	bindPassword, err := h.Store.DecodeBindPassword(r.Context())
	if err != nil {
		return Settings{}, err
	}
	settings.BindPassword = bindPassword
	return settings, nil
}

func (h Handlers) loginProviders(r *http.Request) ([]LoginProviderOption, error) {
	if h.LoginProviders == nil {
		return []LoginProviderOption{}, nil
	}
	return h.LoginProviders.ListLoginProviders(r.Context())
}

func (h Handlers) randomID(prefix string) (string, error) {
	if h.RandomID != nil {
		return h.RandomID(prefix)
	}
	return prefix + "_generated", nil
}

func settingsResponse(settings Settings) settingsPayload {
	settings.BindPassword = ""
	return settingsPayload{
		Enabled:              settings.Enabled,
		LoginLabel:           settings.LoginLabel,
		DefaultLoginMethod:   settings.DefaultLoginMethod,
		ServerURL:            settings.ServerURL,
		StartTLSEnabled:      settings.StartTLSEnabled,
		TLSSkipVerify:        settings.TLSSkipVerify,
		BindDN:               settings.BindDN,
		BindPasswordSet:      settings.BindPasswordSet,
		UserBaseDN:           settings.UserBaseDN,
		UserFilter:           settings.UserFilter,
		UsernameAttribute:    settings.UsernameAttribute,
		DisplayNameAttribute: settings.DisplayNameAttribute,
		EmailAttribute:       settings.EmailAttribute,
		GroupBaseDN:          settings.GroupBaseDN,
		GroupFilter:          settings.GroupFilter,
		GroupNameAttribute:   settings.GroupNameAttribute,
		GroupMemberAttribute: settings.GroupMemberAttribute,
		DefaultRoleID:        settings.DefaultRoleID,
	}
}

func settingsFromPayload(req settingsPayload) Settings {
	return Settings{
		Enabled:              req.Enabled,
		LoginLabel:           req.LoginLabel,
		DefaultLoginMethod:   req.DefaultLoginMethod,
		ServerURL:            req.ServerURL,
		StartTLSEnabled:      req.StartTLSEnabled,
		TLSSkipVerify:        req.TLSSkipVerify,
		BindDN:               req.BindDN,
		BindPassword:         req.BindPassword,
		UserBaseDN:           req.UserBaseDN,
		UserFilter:           req.UserFilter,
		UsernameAttribute:    req.UsernameAttribute,
		DisplayNameAttribute: req.DisplayNameAttribute,
		EmailAttribute:       req.EmailAttribute,
		GroupBaseDN:          req.GroupBaseDN,
		GroupFilter:          req.GroupFilter,
		GroupNameAttribute:   req.GroupNameAttribute,
		GroupMemberAttribute: req.GroupMemberAttribute,
		DefaultRoleID:        req.DefaultRoleID,
	}
}

func roleMappingFromPayload(req roleMappingPayload) RoleMapping {
	return RoleMapping{
		ID:             req.ID,
		GroupMatchType: req.GroupMatchType,
		GroupValue:     req.GroupValue,
		RoleID:         req.RoleID,
		Priority:       req.Priority,
		Enabled:        req.Enabled,
	}
}

func roleMappingResponses(mappings []RoleMapping) []roleMappingPayload {
	responses := make([]roleMappingPayload, 0, len(mappings))
	for _, mapping := range mappings {
		responses = append(responses, roleMappingResponse(mapping))
	}
	return responses
}

func roleMappingResponse(mapping RoleMapping) roleMappingPayload {
	return roleMappingPayload{
		ID:             mapping.ID,
		GroupMatchType: mapping.GroupMatchType,
		GroupValue:     mapping.GroupValue,
		RoleID:         mapping.RoleID,
		Priority:       mapping.Priority,
		Enabled:        mapping.Enabled,
	}
}

func writeDirectoryError(w http.ResponseWriter, err error) {
	httpapi.WriteError(w, directoryHTTPError(err))
}

func directoryHTTPError(err error) error {
	if err == nil {
		return nil
	}
	var httpErr httpapi.HTTPError
	if errors.As(err, &httpErr) {
		return err
	}
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "directory resource not found"}
	case errors.Is(err, ErrInvalidCredentials):
		return httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "invalid username or password"}
	case errors.Is(err, ErrShadowUserDisabled):
		return httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "UNAUTHORIZED", Message: "user is disabled"}
	case errors.Is(err, ErrAccessDenied):
		return httpapi.HTTPError{Status: http.StatusForbidden, Code: "FORBIDDEN", Message: "directory access denied"}
	case errors.Is(err, ErrDirectoryUnavailable):
		return httpapi.HTTPError{Status: http.StatusServiceUnavailable, Code: "DIRECTORY_UNAVAILABLE", Message: "directory login is unavailable"}
	case errors.Is(err, ErrValidation):
		return httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: err.Error()}
	case errors.Is(err, ErrConflict):
		return httpapi.HTTPError{Status: http.StatusConflict, Code: "CONFLICT", Message: err.Error()}
	default:
		return err
	}
}

func methodNotAllowed() httpapi.HTTPError {
	return httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"}
}
