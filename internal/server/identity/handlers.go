package identity

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"workstation-cfn/internal/server/httpapi"
	serveriam "workstation-cfn/internal/server/iam"
	"workstation-cfn/internal/server/shared"
)

const (
	auditModuleIdentity = "identity"
	auditModuleAuth     = "auth"
)

type Handlers struct {
	Store         *Store
	OIDC          OIDCService
	SAML          SAMLService
	LoginFlow     LoginFlowService
	SessionAuth   serveriam.AuthService
	CookieConfig  serveriam.RefreshCookieConfig
	RandomID      func(prefix string) (string, error)
	AuditRecorder shared.AuditRecorder
}

type providerPayload struct {
	ID              string       `json:"id"`
	Name            string       `json:"name"`
	Type            string       `json:"type"`
	ProviderType    string       `json:"provider_type,omitempty"`
	Enabled         bool         `json:"enabled"`
	LoginLabel      string       `json:"login_label"`
	DefaultLogin    bool         `json:"default_login"`
	DefaultRoleID   string       `json:"default_role_id"`
	OIDC            OIDCConfig   `json:"oidc"`
	SAML            SAMLConfig   `json:"saml"`
	ClientSecret    string       `json:"client_secret,omitempty"`
	ClientSecretSet bool         `json:"client_secret_set"`
	LastTestStatus  string       `json:"last_test_status"`
	LastTestMessage string       `json:"last_test_message"`
	LastTestAt      int64        `json:"last_test_at"`
	CreatedAt       int64        `json:"created_at"`
	UpdatedAt       int64        `json:"updated_at"`
	UpdatedBy       string       `json:"updated_by"`
	Mappings        []mapPayload `json:"mappings,omitempty"`
}

type mapPayload struct {
	ID          string `json:"id"`
	ProviderID  string `json:"provider_id"`
	MappingType string `json:"mapping_type"`
	SourceKey   string `json:"source_key"`
	MatchType   string `json:"match_type"`
	MatchValue  string `json:"match_value"`
	RoleID      string `json:"role_id"`
	Priority    int64  `json:"priority"`
	Enabled     bool   `json:"enabled"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

func (h Handlers) RegisterPublicRoutes(mux *http.ServeMux) {
	if mux == nil {
		return
	}
	mux.HandleFunc("/api/v1/auth/idp/exchange", h.HandleExchange)
	mux.HandleFunc("/api/v1/auth/idp/", h.HandleAuthorizeURL)
	mux.HandleFunc("/api/v1/auth/oidc/callback", h.HandleOIDCCallback)
	mux.HandleFunc("/api/v1/auth/saml/acs/", h.HandleSAMLACS)
	mux.HandleFunc("/api/v1/auth/saml/metadata/", h.HandleSAMLMetadata)
}

func (h Handlers) HandleProviders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		providers, err := h.store().ListProviders(r.Context())
		if err != nil {
			writeIdentityError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, providerPayloads(providers))
	case http.MethodPost:
		var req providerPayload
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		provider := providerFromPayload(req)
		if provider.ID == "" {
			id, err := h.randomID("idp")
			if err != nil {
				writeIdentityError(w, err)
				return
			}
			provider.ID = id
		}
		provider.UpdatedBy = identityAuditActorFromRequest(r).Username
		created, err := h.store().CreateProvider(r.Context(), provider)
		if err != nil {
			writeIdentityError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, identityProviderAuditEvent("create_provider", created)); auditErr != nil {
			writeIdentityError(w, auditErr)
			return
		}
		httpapi.WriteJSONStatus(w, http.StatusCreated, providerPayloadFromModel(created))
	default:
		writeIdentityError(w, methodNotAllowed())
	}
}

func (h Handlers) HandleProviderRoute(w http.ResponseWriter, r *http.Request) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/identity-providers/"), "/")
	if rest == "" {
		writeIdentityError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "identity provider route not found"})
		return
	}
	parts := strings.Split(rest, "/")
	providerID := strings.TrimSpace(parts[0])
	switch {
	case len(parts) == 2 && parts[1] == "test-connection":
		h.HandleTestConnection(w, r, providerID)
	case len(parts) == 2 && parts[1] == "mappings":
		h.handleMappings(w, r, providerID)
	case len(parts) == 3 && parts[1] == "mappings":
		h.handleMappingRoute(w, r, providerID, parts[2])
	case len(parts) == 1:
		h.handleProvider(w, r, providerID)
	default:
		writeIdentityError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "identity provider route not found"})
	}
}

func (h Handlers) HandleTestConnection(w http.ResponseWriter, r *http.Request, providerID string) {
	if r.Method != http.MethodPost {
		writeIdentityError(w, methodNotAllowed())
		return
	}
	provider, err := h.store().GetProvider(r.Context(), providerID)
	if err != nil {
		writeIdentityError(w, err)
		return
	}
	status, message := "success", "configuration is valid"
	switch provider.Type {
	case ProviderTypeOIDC:
	case ProviderTypeSAML:
		config := normalizeSAMLConfig(provider.SAML)
		if config.IDPMetadataXML != "" {
			parsed, parseErr := ParseSAMLMetadata(config.IDPMetadataXML)
			if parseErr != nil {
				status, message = "failed", "SAML metadata is invalid"
			} else {
				message = "SAML metadata is valid: " + parsed.EntityID
			}
		} else if config.IDPSSOURL == "" || config.IDPCertificate == "" || config.IDPEntityID == "" {
			status, message = "failed", "SAML entity ID, SSO URL, and certificate are required"
		} else {
			message = "SAML configuration is valid"
		}
	default:
		status, message = "failed", "identity provider type is not supported"
	}
	if err := h.store().UpdateProviderTestStatus(r.Context(), provider.ID, status, message); err != nil {
		writeIdentityError(w, err)
		return
	}
	result := shared.AuditResultSuccess
	if status != "success" {
		result = shared.AuditResultFailure
	}
	if auditErr := h.recordAudit(r, identityTestAuditEvent(provider, result, message)); auditErr != nil {
		writeIdentityError(w, auditErr)
		return
	}
	if status != "success" {
		writeIdentityError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: message})
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "status": status, "message": message})
}

func (h Handlers) HandleAuthorizeURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeIdentityError(w, methodNotAllowed())
		return
	}
	providerID := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/auth/idp/"), "/")
	providerID = strings.TrimSuffix(providerID, "/authorize-url")
	providerID = strings.Trim(providerID, "/")
	if providerID == "" || strings.Contains(providerID, "/") {
		writeIdentityError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "identity provider not found"})
		return
	}
	store := h.providerStore()
	if store == nil {
		writeIdentityError(w, ErrProviderUnavailable)
		return
	}
	provider, err := store.GetProvider(r.Context(), providerID)
	if err != nil {
		writeIdentityError(w, err)
		return
	}
	request := AuthorizeRequest{
		RedirectAfterLogin: r.URL.Query().Get("redirect_after_login"),
		ClientIP:           serveriam.ClientIP(r),
		UserAgent:          r.UserAgent(),
	}
	var resp AuthorizeResponse
	switch provider.Type {
	case ProviderTypeOIDC:
		resp, err = h.oidcService().AuthorizeURL(r.Context(), providerID, request)
	case ProviderTypeSAML:
		resp, err = h.samlService().AuthorizeURL(r.Context(), providerID, request)
	default:
		err = ErrProviderUnavailable
	}
	if err != nil {
		writeIdentityError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]string{"authorize_url": resp.AuthorizeURL})
}

func (h Handlers) HandleOIDCCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeIdentityError(w, methodNotAllowed())
		return
	}
	state := strings.TrimSpace(r.URL.Query().Get("state"))
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if state == "" || code == "" {
		h.redirectExternalLoginError(w, r, "missing oidc state or code")
		return
	}
	result, err := h.oidcService().HandleCallback(r.Context(), CallbackRequest{
		State:     state,
		Code:      code,
		ClientIP:  serveriam.ClientIP(r),
		UserAgent: r.UserAgent(),
	})
	if err != nil {
		if auditErr := h.recordAudit(r, identityLoginFailureAuditEvent(err)); auditErr != nil {
			writeIdentityError(w, auditErr)
			return
		}
		h.redirectExternalLoginError(w, r, safeIdentityFailureReason(err))
		return
	}
	target := "/#/auth/callback?code=" + url.QueryEscape(result.ExchangeCode)
	if strings.TrimSpace(result.RedirectAfterLogin) != "" {
		target += "&redirect_after_login=" + url.QueryEscape(result.RedirectAfterLogin)
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (h Handlers) HandleSAMLACS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeIdentityError(w, methodNotAllowed())
		return
	}
	providerID := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/auth/saml/acs/"), "/")
	if providerID == "" || strings.Contains(providerID, "/") {
		h.redirectExternalLoginError(w, r, "identity provider unavailable")
		return
	}
	if err := r.ParseForm(); err != nil {
		h.redirectExternalLoginError(w, r, "identity provider request validation failed")
		return
	}
	relayState := strings.TrimSpace(r.PostForm.Get("RelayState"))
	samlResponse := strings.TrimSpace(r.PostForm.Get("SAMLResponse"))
	if relayState == "" || samlResponse == "" {
		h.redirectExternalLoginError(w, r, "missing saml relay state or response")
		return
	}
	result, err := h.samlService().HandleACS(r.Context(), SAMLACSRequest{
		ProviderID:   providerID,
		SAMLResponse: samlResponse,
		RelayState:   relayState,
		ClientIP:     serveriam.ClientIP(r),
		UserAgent:    r.UserAgent(),
	})
	if err != nil {
		if auditErr := h.recordAudit(r, identityLoginFailureAuditEvent(err)); auditErr != nil {
			writeIdentityError(w, auditErr)
			return
		}
		h.redirectExternalLoginError(w, r, safeIdentityFailureReason(err))
		return
	}
	target := "/#/auth/callback?code=" + url.QueryEscape(result.ExchangeCode)
	if strings.TrimSpace(result.RedirectAfterLogin) != "" {
		target += "&redirect_after_login=" + url.QueryEscape(result.RedirectAfterLogin)
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (h Handlers) HandleSAMLMetadata(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeIdentityError(w, methodNotAllowed())
		return
	}
	providerID := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/auth/saml/metadata/"), "/")
	if providerID == "" || strings.Contains(providerID, "/") {
		writeIdentityError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "identity provider not found"})
		return
	}
	store := h.providerStore()
	if store == nil {
		writeIdentityError(w, ErrProviderUnavailable)
		return
	}
	provider, err := store.GetProvider(r.Context(), providerID)
	if err != nil {
		writeIdentityError(w, err)
		return
	}
	if provider.Type != ProviderTypeSAML || !provider.Enabled {
		writeIdentityError(w, ErrProviderUnavailable)
		return
	}
	config := h.samlService().normalizeConfig(provider.ID, provider.SAML)
	metadata, err := BuildSAMLSPMetadata(config)
	if err != nil {
		writeIdentityError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/samlmetadata+xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(metadata))
}

func (h Handlers) HandleExchange(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeIdentityError(w, methodNotAllowed())
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	req.Code = strings.TrimSpace(req.Code)
	if req.Code == "" {
		writeIdentityError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: "code is required"})
		return
	}
	result, err := h.loginFlow().ConsumeExchange(r.Context(), req.Code)
	if err != nil {
		if auditErr := h.recordAudit(r, identityLoginFailureAuditEvent(err)); auditErr != nil {
			writeIdentityError(w, auditErr)
			return
		}
		writeIdentityError(w, err)
		return
	}
	bundle, err := h.SessionAuth.CreateSession(r.Context(), result.UserID, r)
	if err != nil {
		if auditErr := h.recordAudit(r, identityLoginFailureAuditEvent(err)); auditErr != nil {
			writeIdentityError(w, auditErr)
			return
		}
		writeIdentityError(w, err)
		return
	}
	if auditErr := h.recordAuditWithActor(r, identityAuditActorFromAuthUser(r, bundle.Response.User), identityLoginSuccessAuditEvent(result, bundle.SessionID)); auditErr != nil {
		writeIdentityError(w, auditErr)
		return
	}
	serveriam.SetRefreshCookie(w, h.CookieConfig, bundle.RefreshToken)
	httpapi.WriteJSON(w, http.StatusOK, bundle.Response)
}

func (h Handlers) handleProvider(w http.ResponseWriter, r *http.Request, providerID string) {
	switch r.Method {
	case http.MethodGet:
		provider, err := h.store().GetProvider(r.Context(), providerID)
		if err != nil {
			writeIdentityError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, providerPayloadFromModel(provider))
	case http.MethodPatch:
		var req providerPayload
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		req.ID = providerID
		provider := providerFromPayload(req)
		provider.UpdatedBy = identityAuditActorFromRequest(r).Username
		updated, err := h.store().UpdateProvider(r.Context(), provider)
		if err != nil {
			writeIdentityError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, identityProviderAuditEvent("update_provider", updated)); auditErr != nil {
			writeIdentityError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, providerPayloadFromModel(updated))
	case http.MethodDelete:
		provider, err := h.store().GetProvider(r.Context(), providerID)
		if err != nil {
			writeIdentityError(w, err)
			return
		}
		if err := h.store().DeleteProvider(r.Context(), providerID); err != nil {
			writeIdentityError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, identityProviderAuditEvent("delete_provider", provider)); auditErr != nil {
			writeIdentityError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		writeIdentityError(w, methodNotAllowed())
	}
}

func (h Handlers) handleMappings(w http.ResponseWriter, r *http.Request, providerID string) {
	switch r.Method {
	case http.MethodGet:
		mappings, err := h.store().ListMappings(r.Context(), providerID)
		if err != nil {
			writeIdentityError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, mappingPayloads(mappings))
	case http.MethodPost:
		var req mapPayload
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		if strings.TrimSpace(req.ID) == "" {
			id, err := h.randomID("idp_map")
			if err != nil {
				writeIdentityError(w, err)
				return
			}
			req.ID = id
		}
		req.ProviderID = providerID
		mapping := mappingFromPayload(req)
		if err := h.store().CreateMapping(r.Context(), mapping); err != nil {
			writeIdentityError(w, err)
			return
		}
		created, err := h.store().GetMapping(r.Context(), providerID, mapping.ID)
		if err != nil {
			writeIdentityError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, identityMappingAuditEvent("create_mapping", created)); auditErr != nil {
			writeIdentityError(w, auditErr)
			return
		}
		httpapi.WriteJSONStatus(w, http.StatusCreated, mappingPayloadFromModel(created))
	default:
		writeIdentityError(w, methodNotAllowed())
	}
}

func (h Handlers) handleMappingRoute(w http.ResponseWriter, r *http.Request, providerID, mappingID string) {
	switch r.Method {
	case http.MethodPatch:
		var req mapPayload
		if !httpapi.DecodeJSON(w, r, &req) {
			return
		}
		req.ID = mappingID
		req.ProviderID = providerID
		mapping := mappingFromPayload(req)
		if err := h.store().UpdateMapping(r.Context(), mapping); err != nil {
			writeIdentityError(w, err)
			return
		}
		updated, err := h.store().GetMapping(r.Context(), providerID, mappingID)
		if err != nil {
			writeIdentityError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, identityMappingAuditEvent("update_mapping", updated)); auditErr != nil {
			writeIdentityError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, mappingPayloadFromModel(updated))
	case http.MethodDelete:
		mapping, err := h.store().GetMapping(r.Context(), providerID, mappingID)
		if err != nil {
			writeIdentityError(w, err)
			return
		}
		if err := h.store().DeleteMapping(r.Context(), providerID, mappingID); err != nil {
			writeIdentityError(w, err)
			return
		}
		if auditErr := h.recordAudit(r, identityMappingAuditEvent("delete_mapping", mapping)); auditErr != nil {
			writeIdentityError(w, auditErr)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		writeIdentityError(w, methodNotAllowed())
	}
}

func (h Handlers) redirectExternalLoginError(w http.ResponseWriter, r *http.Request, message string) {
	target := "/#/login?external_login_error=" + url.QueryEscape(message)
	http.Redirect(w, r, target, http.StatusFound)
}

func (h Handlers) store() *Store {
	return h.Store
}

func (h Handlers) oidcService() OIDCService {
	service := h.OIDC
	if service.Store == nil {
		service.Store = h.Store
	}
	return service
}

func (h Handlers) samlService() SAMLService {
	service := h.SAML
	if service.Store == nil {
		service.Store = h.Store
	}
	return service
}

func (h Handlers) providerStore() *Store {
	if h.Store != nil {
		return h.Store
	}
	if h.OIDC.Store != nil {
		return h.OIDC.Store
	}
	return h.SAML.Store
}

func (h Handlers) loginFlow() LoginFlowService {
	flow := h.LoginFlow
	if flow.Store == nil {
		flow.Store = h.Store
	}
	return flow
}

func (h Handlers) randomID(prefix string) (string, error) {
	if h.RandomID != nil {
		return h.RandomID(prefix)
	}
	return randomURLSafeString(16)
}

func providerFromPayload(req providerPayload) Provider {
	providerType := strings.TrimSpace(req.Type)
	if providerType == "" {
		providerType = strings.TrimSpace(req.ProviderType)
	}
	return Provider{
		ID:            strings.TrimSpace(req.ID),
		Name:          strings.TrimSpace(req.Name),
		Type:          ProviderType(providerType),
		Enabled:       req.Enabled,
		LoginLabel:    strings.TrimSpace(req.LoginLabel),
		DefaultLogin:  req.DefaultLogin,
		DefaultRoleID: strings.TrimSpace(req.DefaultRoleID),
		OIDC:          req.OIDC,
		SAML:          req.SAML,
		ClientSecret:  req.ClientSecret,
	}
}

func providerPayloads(providers []Provider) []providerPayload {
	items := make([]providerPayload, 0, len(providers))
	for _, provider := range providers {
		items = append(items, providerPayloadFromModel(provider))
	}
	return items
}

func providerPayloadFromModel(provider Provider) providerPayload {
	return providerPayload{
		ID:              provider.ID,
		Name:            provider.Name,
		Type:            string(provider.Type),
		ProviderType:    string(provider.Type),
		Enabled:         provider.Enabled,
		LoginLabel:      provider.LoginLabel,
		DefaultLogin:    provider.DefaultLogin,
		DefaultRoleID:   provider.DefaultRoleID,
		OIDC:            provider.OIDC,
		SAML:            provider.SAML,
		ClientSecretSet: provider.ClientSecretSet,
		LastTestStatus:  provider.LastTestStatus,
		LastTestMessage: provider.LastTestMessage,
		LastTestAt:      provider.LastTestAt,
		CreatedAt:       provider.CreatedAt,
		UpdatedAt:       provider.UpdatedAt,
		UpdatedBy:       provider.UpdatedBy,
	}
}

func mappingFromPayload(req mapPayload) RoleMapping {
	return RoleMapping{
		ID:          strings.TrimSpace(req.ID),
		ProviderID:  strings.TrimSpace(req.ProviderID),
		MappingType: strings.TrimSpace(req.MappingType),
		SourceKey:   strings.TrimSpace(req.SourceKey),
		MatchType:   strings.TrimSpace(req.MatchType),
		MatchValue:  strings.TrimSpace(req.MatchValue),
		RoleID:      strings.TrimSpace(req.RoleID),
		Priority:    req.Priority,
		Enabled:     req.Enabled,
	}
}

func mappingPayloads(mappings []RoleMapping) []mapPayload {
	items := make([]mapPayload, 0, len(mappings))
	for _, mapping := range mappings {
		items = append(items, mappingPayloadFromModel(mapping))
	}
	return items
}

func mappingPayloadFromModel(mapping RoleMapping) mapPayload {
	return mapPayload{
		ID:          mapping.ID,
		ProviderID:  mapping.ProviderID,
		MappingType: mapping.MappingType,
		SourceKey:   mapping.SourceKey,
		MatchType:   mapping.MatchType,
		MatchValue:  mapping.MatchValue,
		RoleID:      mapping.RoleID,
		Priority:    mapping.Priority,
		Enabled:     mapping.Enabled,
		CreatedAt:   mapping.CreatedAt,
		UpdatedAt:   mapping.UpdatedAt,
	}
}

func (h Handlers) recordAudit(r *http.Request, event shared.AuditEvent) error {
	if h.AuditRecorder == nil {
		return nil
	}
	return h.AuditRecorder.RecordAudit(r.Context(), identityAuditActorFromRequest(r), normalizeIdentityAuditEvent(event))
}

func (h Handlers) recordAuditWithActor(r *http.Request, actor shared.AuditActor, event shared.AuditEvent) error {
	if h.AuditRecorder == nil {
		return nil
	}
	return h.AuditRecorder.RecordAudit(r.Context(), actor, normalizeIdentityAuditEvent(event))
}

func identityAuditActorFromRequest(r *http.Request) shared.AuditActor {
	return shared.AuditActorFromContextOrRequest(r.Context(), r, shared.AuditRequestOptions{})
}

func identityAuditActorFromAuthUser(r *http.Request, user serveriam.AuthUser) shared.AuditActor {
	actor := shared.AuditActorFromRequest(r, shared.AuditRequestOptions{})
	actor.UserID = user.ID
	actor.Username = user.Username
	actor.DisplayName = user.DisplayName
	actor.RoleCode = user.RoleCode
	return actor
}

func normalizeIdentityAuditEvent(event shared.AuditEvent) shared.AuditEvent {
	if event.Result == "" {
		event.Result = shared.AuditResultSuccess
	}
	if event.ChangeSummary == nil {
		event.ChangeSummary = map[string]any{}
	}
	if event.Metadata == nil {
		event.Metadata = map[string]any{}
	}
	return event
}

func identityProviderAuditEvent(action string, provider Provider) shared.AuditEvent {
	return shared.AuditEvent{
		Module:     auditModuleIdentity,
		Action:     action,
		ObjectType: "identity_provider",
		ObjectID:   provider.ID,
		ObjectName: provider.Name,
		Result:     shared.AuditResultSuccess,
		ChangeSummary: map[string]any{
			"name":            provider.Name,
			"type":            provider.Type,
			"enabled":         provider.Enabled,
			"login_label":     provider.LoginLabel,
			"default_login":   provider.DefaultLogin,
			"default_role_id": provider.DefaultRoleID,
			"client_secret":   provider.ClientSecretSet,
		},
	}
}

func identityTestAuditEvent(provider Provider, result string, message string) shared.AuditEvent {
	metadata := map[string]any{
		"type": provider.Type,
	}
	switch provider.Type {
	case ProviderTypeSAML:
		metadata["idp_entity_id"] = provider.SAML.IDPEntityID
		metadata["idp_metadata_url"] = provider.SAML.IDPMetadataURL
	default:
		metadata["issuer_url"] = provider.OIDC.IssuerURL
	}
	event := shared.AuditEvent{
		Module:     auditModuleIdentity,
		Action:     "test_connection",
		ObjectType: "identity_provider",
		ObjectID:   provider.ID,
		ObjectName: provider.Name,
		Result:     result,
		Metadata:   metadata,
	}
	if result != shared.AuditResultSuccess {
		event.FailureReason = message
	}
	return event
}

func identityMappingAuditEvent(action string, mapping RoleMapping) shared.AuditEvent {
	return shared.AuditEvent{
		Module:     auditModuleIdentity,
		Action:     action,
		ObjectType: "identity_provider_mapping",
		ObjectID:   mapping.ID,
		ObjectName: mapping.MatchValue,
		Result:     shared.AuditResultSuccess,
		ChangeSummary: map[string]any{
			"provider_id":  mapping.ProviderID,
			"mapping_type": mapping.MappingType,
			"source_key":   mapping.SourceKey,
			"match_type":   mapping.MatchType,
			"match_value":  mapping.MatchValue,
			"role_id":      mapping.RoleID,
			"priority":     mapping.Priority,
			"enabled":      mapping.Enabled,
		},
	}
}

func identityLoginSuccessAuditEvent(result ExchangeResult, sessionID string) shared.AuditEvent {
	return shared.AuditEvent{
		Module:     auditModuleAuth,
		Action:     "identity_login",
		ObjectType: "user",
		ObjectID:   result.UserID,
		Result:     shared.AuditResultSuccess,
		Metadata: map[string]any{
			"source":           "identity_provider",
			"provider_id":      result.ProviderID,
			"external_subject": result.ExternalSubject,
			"session_id":       sessionID,
		},
	}
}

func identityLoginFailureAuditEvent(err error) shared.AuditEvent {
	return shared.AuditEvent{
		Module:        auditModuleAuth,
		Action:        "identity_login",
		ObjectType:    "user",
		Result:        shared.AuditResultFailure,
		FailureReason: safeIdentityFailureReason(err),
		Metadata: map[string]any{
			"source": "identity_provider",
		},
	}
}

func safeIdentityFailureReason(err error) string {
	switch {
	case errors.Is(err, ErrExchangeExpired):
		return "identity login exchange expired"
	case errors.Is(err, ErrExchangeConsumed):
		return "identity login exchange consumed"
	case errors.Is(err, ErrExchangeNotFound):
		return "identity login exchange not found"
	case errors.Is(err, ErrProviderUnavailable):
		return "identity provider unavailable"
	case errors.Is(err, ErrValidation):
		return "identity provider request validation failed"
	case errors.Is(err, ErrSAMLStateExpired):
		return "saml login state expired"
	case errors.Is(err, ErrSAMLStateConsumed):
		return "saml login state consumed"
	case errors.Is(err, ErrSAMLStateNotFound):
		return "saml login state not found"
	case errors.Is(err, ErrSAMLRequestIDMismatch):
		return "saml request validation failed"
	default:
		return "identity provider login failed"
	}
}

func writeIdentityError(w http.ResponseWriter, err error) {
	httpapi.WriteError(w, identityHTTPError(err))
}

func identityHTTPError(err error) error {
	if err == nil {
		return nil
	}
	var httpErr httpapi.HTTPError
	if errors.As(err, &httpErr) {
		return err
	}
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return httpapi.HTTPError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "identity provider resource not found"}
	case errors.Is(err, ErrValidation):
		return httpapi.HTTPError{Status: http.StatusBadRequest, Code: "VALIDATION_FAILED", Message: err.Error()}
	case errors.Is(err, ErrProviderUnavailable):
		return httpapi.HTTPError{Status: http.StatusServiceUnavailable, Code: "IDENTITY_PROVIDER_UNAVAILABLE", Message: "identity provider is unavailable"}
	case errors.Is(err, ErrExchangeExpired):
		return httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "IDENTITY_EXCHANGE_EXPIRED", Message: "identity login code expired"}
	case errors.Is(err, ErrExchangeConsumed):
		return httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "IDENTITY_EXCHANGE_CONSUMED", Message: "identity login code already used"}
	case errors.Is(err, ErrExchangeNotFound):
		return httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "IDENTITY_EXCHANGE_NOT_FOUND", Message: "identity login code invalid"}
	case errors.Is(err, ErrSAMLStateExpired):
		return httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "SAML_STATE_EXPIRED", Message: "saml login state expired"}
	case errors.Is(err, ErrSAMLStateConsumed):
		return httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "SAML_STATE_CONSUMED", Message: "saml login state already used"}
	case errors.Is(err, ErrSAMLStateNotFound), errors.Is(err, ErrSAMLRequestIDMismatch):
		return httpapi.HTTPError{Status: http.StatusUnauthorized, Code: "SAML_STATE_INVALID", Message: "saml login state invalid"}
	default:
		return fmt.Errorf("identity handler: %w", err)
	}
}

func methodNotAllowed() httpapi.HTTPError {
	return httpapi.HTTPError{Status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED", Message: "method not allowed"}
}
