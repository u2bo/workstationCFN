package identity

import (
	"bytes"
	"compress/flate"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	crewjamsaml "github.com/crewjam/saml"

	db "workstation-cfn/internal/db"
)

const samlRequestSecretPrefix = "saml:"

var (
	ErrSAMLStateNotFound     = errors.New("saml login state not found")
	ErrSAMLStateConsumed     = errors.New("saml login state consumed")
	ErrSAMLStateExpired      = errors.New("saml login state expired")
	ErrSAMLRequestIDMismatch = errors.New("saml request id mismatch")
)

type SAMLService struct {
	Store            *Store
	PublicBaseURL    string
	StateTTL         time.Duration
	ExchangeTTL      time.Duration
	NowMillis        func(context.Context) int64
	RandomString     func(int) (string, error)
	RandomID         func(prefix string) (string, error)
	ResponseVerifier SAMLResponseVerifier
}

type SAMLACSRequest struct {
	ProviderID   string
	SAMLResponse string
	RelayState   string
	ClientIP     string
	UserAgent    string
}

type SAMLVerifyRequest struct {
	Provider          Provider
	Config            SAMLConfig
	RawBase64Response string
	RequestID         string
	ACSURL            string
}

type VerifiedSAMLResponse struct {
	RequestID     string
	Claims        ExternalIdentityClaims
	RawAttributes map[string]any
}

type SAMLResponseVerifier interface {
	VerifySAMLResponse(ctx context.Context, req SAMLVerifyRequest) (VerifiedSAMLResponse, error)
}

func (s SAMLService) AuthorizeURL(ctx context.Context, providerID string, req AuthorizeRequest) (AuthorizeResponse, error) {
	if s.Store == nil {
		return AuthorizeResponse{}, ErrProviderUnavailable
	}
	provider, err := s.Store.GetProvider(ctx, providerID)
	if err != nil {
		return AuthorizeResponse{}, err
	}
	if provider.Type != ProviderTypeSAML || !provider.Enabled {
		return AuthorizeResponse{}, ErrProviderUnavailable
	}
	config := s.normalizeConfig(provider.ID, provider.SAML)
	if strings.TrimSpace(config.IDPSSOURL) == "" {
		return AuthorizeResponse{}, ValidationError{Field: "idp_sso_url", Reason: "is required"}
	}
	if strings.TrimSpace(config.IDPCertificate) == "" {
		return AuthorizeResponse{}, ValidationError{Field: "idp_certificate", Reason: "is required"}
	}
	state, err := s.randomString(32)
	if err != nil {
		return AuthorizeResponse{}, err
	}
	requestID, err := s.randomString(32)
	if err != nil {
		return AuthorizeResponse{}, err
	}
	txID, err := s.randomString(16)
	if err != nil {
		return AuthorizeResponse{}, err
	}
	requestSecret, err := encodeSAMLRequestID(s.Store, requestID)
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
		NonceHash:          hashOpaque(requestID),
		PkceVerifierSecret: requestSecret,
		RedirectAfterLogin: req.RedirectAfterLogin,
		ExpiresAt:          nowMillis + ttl.Milliseconds(),
		ClientIp:           req.ClientIP,
		UserAgent:          req.UserAgent,
		CreatedAt:          nowMillis,
	}); err != nil {
		return AuthorizeResponse{}, err
	}
	authnRequest, err := buildSAMLAuthnRequestXML(config, requestID, time.UnixMilli(nowMillis).UTC())
	if err != nil {
		return AuthorizeResponse{}, err
	}
	encodedRequest, err := deflateAndBase64(authnRequest)
	if err != nil {
		return AuthorizeResponse{}, err
	}
	redirectURL, err := url.Parse(config.IDPSSOURL)
	if err != nil {
		return AuthorizeResponse{}, ValidationError{Field: "idp_sso_url", Reason: "is invalid"}
	}
	query := redirectURL.Query()
	query.Set("SAMLRequest", encodedRequest)
	query.Set("RelayState", state)
	redirectURL.RawQuery = query.Encode()
	return AuthorizeResponse{AuthorizeURL: redirectURL.String(), State: state}, nil
}

func (s SAMLService) HandleACS(ctx context.Context, req SAMLACSRequest) (CallbackResult, error) {
	if s.Store == nil {
		return CallbackResult{}, ErrProviderUnavailable
	}
	relayState := strings.TrimSpace(req.RelayState)
	rawResponse := strings.TrimSpace(req.SAMLResponse)
	if relayState == "" {
		return CallbackResult{}, ValidationError{Field: "relay_state", Reason: "is required"}
	}
	if rawResponse == "" {
		return CallbackResult{}, ValidationError{Field: "saml_response", Reason: "is required"}
	}
	nowMillis := s.now(ctx)
	tx, err := s.Store.q.GetIdentityLoginTransactionByState(ctx, hashOpaque(relayState))
	if errors.Is(err, sql.ErrNoRows) {
		return CallbackResult{}, ErrSAMLStateNotFound
	}
	if err != nil {
		return CallbackResult{}, err
	}
	if tx.ConsumedAt > 0 {
		return CallbackResult{}, ErrSAMLStateConsumed
	}
	if tx.ExpiresAt <= nowMillis {
		return CallbackResult{}, ErrSAMLStateExpired
	}
	provider, err := s.Store.GetProvider(ctx, tx.ProviderID)
	if err != nil {
		return CallbackResult{}, err
	}
	if provider.Type != ProviderTypeSAML || !provider.Enabled {
		return CallbackResult{}, ErrProviderUnavailable
	}
	if providerID := strings.TrimSpace(req.ProviderID); providerID != "" && providerID != provider.ID {
		return CallbackResult{}, ErrProviderUnavailable
	}
	config := s.normalizeConfig(provider.ID, provider.SAML)
	requestID, err := decodeSAMLRequestID(s.Store, tx.PkceVerifierSecret)
	if err != nil {
		return CallbackResult{}, fmt.Errorf("%w: decode saml request id", ErrProviderUnavailable)
	}
	if strings.TrimSpace(requestID) == "" || hashOpaque(requestID) != tx.NonceHash {
		return CallbackResult{}, ErrSAMLRequestIDMismatch
	}
	verified, err := s.responseVerifier().VerifySAMLResponse(ctx, SAMLVerifyRequest{
		Provider:          provider,
		Config:            config,
		RawBase64Response: rawResponse,
		RequestID:         requestID,
		ACSURL:            config.ACSURL,
	})
	if err != nil {
		return CallbackResult{}, fmt.Errorf("%w: verify saml response", ErrProviderUnavailable)
	}
	if strings.TrimSpace(verified.RequestID) != requestID {
		return CallbackResult{}, ErrSAMLRequestIDMismatch
	}
	if verified.Claims.RawClaims == nil {
		verified.Claims.RawClaims = verified.RawAttributes
	}
	if strings.TrimSpace(verified.Claims.Subject) == "" {
		return CallbackResult{}, ValidationError{Field: "subject", Reason: "is required"}
	}
	role, err := ResolveRole(ctx, s.Store, provider.ID, verified.Claims, provider.DefaultRoleID)
	if err != nil {
		return CallbackResult{}, err
	}
	userID, err := s.Store.UpsertExternalShadowUser(ctx, ExternalShadowUser{
		ProviderID:      provider.ID,
		ProviderType:    ProviderTypeSAML,
		ExternalSubject: verified.Claims.Subject,
		Username:        verified.Claims.Username,
		DisplayName:     verified.Claims.DisplayName,
		Email:           verified.Claims.Email,
		RoleID:          role.ID,
		RoleCode:        role.Code,
	}, s.randomID)
	if err != nil {
		return CallbackResult{}, err
	}
	flow := LoginFlowService{
		Store:        s.Store,
		ExchangeTTL:  s.ExchangeTTL,
		NowMillis:    s.NowMillis,
		RandomString: s.RandomString,
	}
	exchangeCode, err := flow.CreateExchange(ctx, ExchangeRequest{
		UserID:          userID,
		ProviderID:      provider.ID,
		ExternalSubject: verified.Claims.Subject,
		ClientIP:        req.ClientIP,
		UserAgent:       req.UserAgent,
	})
	if err != nil {
		return CallbackResult{}, err
	}
	if err := s.Store.q.ConsumeIdentityLoginTransaction(ctx, db.ConsumeIdentityLoginTransactionParams{
		ConsumedAt: nowMillis,
		ID:         tx.ID,
	}); err != nil {
		return CallbackResult{}, err
	}
	redirectAfterLogin := strings.TrimSpace(tx.RedirectAfterLogin)
	if redirectAfterLogin == "" {
		redirectAfterLogin = "#/dashboard"
	}
	return CallbackResult{ExchangeCode: exchangeCode, RedirectAfterLogin: redirectAfterLogin}, nil
}

func (s SAMLService) normalizeConfig(providerID string, config SAMLConfig) SAMLConfig {
	config = normalizeSAMLConfig(config)
	if strings.TrimSpace(config.ACSURL) == "" {
		config.ACSURL = samlACSURL(s.PublicBaseURL, providerID)
	}
	if strings.TrimSpace(config.SPEntityID) == "" {
		config.SPEntityID = samlDefaultSPEntityID(s.PublicBaseURL, providerID)
	}
	return config
}

func (s SAMLService) now(ctx context.Context) int64 {
	if s.NowMillis != nil {
		return s.NowMillis(ctx)
	}
	return time.Now().UnixMilli()
}

func (s SAMLService) randomString(size int) (string, error) {
	if s.RandomString != nil {
		return s.RandomString(size)
	}
	return randomURLSafeString(size)
}

func (s SAMLService) randomID(prefix string) (string, error) {
	if s.RandomID != nil {
		return s.RandomID(prefix)
	}
	return randomURLSafeString(16)
}

func (s SAMLService) responseVerifier() SAMLResponseVerifier {
	if s.ResponseVerifier != nil {
		return s.ResponseVerifier
	}
	return crewjamSAMLResponseVerifier{}
}

func encodeSAMLRequestID(store *Store, requestID string) (string, error) {
	return store.codec.Encode(samlRequestSecretPrefix + strings.TrimSpace(requestID))
}

func decodeSAMLRequestID(store *Store, secret string) (string, error) {
	value, err := store.codec.Decode(secret)
	if err != nil {
		return "", err
	}
	return strings.TrimPrefix(value, samlRequestSecretPrefix), nil
}

type samlAuthnRequestXML struct {
	XMLName                     xml.Name         `xml:"samlp:AuthnRequest"`
	XmlnsSAMLProtocol           string           `xml:"xmlns:samlp,attr"`
	XmlnsSAMLAssertion          string           `xml:"xmlns:saml,attr"`
	ID                          string           `xml:"ID,attr"`
	Version                     string           `xml:"Version,attr"`
	IssueInstant                string           `xml:"IssueInstant,attr"`
	Destination                 string           `xml:"Destination,attr"`
	AssertionConsumerServiceURL string           `xml:"AssertionConsumerServiceURL,attr"`
	ProtocolBinding             string           `xml:"ProtocolBinding,attr"`
	Issuer                      samlIssuerXML    `xml:"saml:Issuer"`
	NameIDPolicy                samlNameIDPolicy `xml:"samlp:NameIDPolicy"`
}

type samlIssuerXML struct {
	Value string `xml:",chardata"`
}

type samlNameIDPolicy struct {
	Format      string `xml:"Format,attr"`
	AllowCreate bool   `xml:"AllowCreate,attr"`
}

func buildSAMLAuthnRequestXML(config SAMLConfig, requestID string, issueInstant time.Time) ([]byte, error) {
	payload := samlAuthnRequestXML{
		XmlnsSAMLProtocol:           "urn:oasis:names:tc:SAML:2.0:protocol",
		XmlnsSAMLAssertion:          "urn:oasis:names:tc:SAML:2.0:assertion",
		ID:                          requestID,
		Version:                     "2.0",
		IssueInstant:                issueInstant.Format(time.RFC3339),
		Destination:                 config.IDPSSOURL,
		AssertionConsumerServiceURL: config.ACSURL,
		ProtocolBinding:             samlHTTPPostBinding,
		Issuer:                      samlIssuerXML{Value: config.SPEntityID},
		NameIDPolicy:                samlNameIDPolicy{Format: config.NameIDFormat, AllowCreate: true},
	}
	return xml.Marshal(payload)
}

func deflateAndBase64(payload []byte) (string, error) {
	var compressed bytes.Buffer
	writer, err := flate.NewWriter(&compressed, flate.DefaultCompression)
	if err != nil {
		return "", err
	}
	if _, err := writer.Write(payload); err != nil {
		_ = writer.Close()
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(compressed.Bytes()), nil
}

type crewjamSAMLResponseVerifier struct{}

func (crewjamSAMLResponseVerifier) VerifySAMLResponse(ctx context.Context, req SAMLVerifyRequest) (VerifiedSAMLResponse, error) {
	config := normalizeSAMLConfig(req.Config)
	acsURL, err := url.Parse(strings.TrimSpace(firstNonEmpty(config.ACSURL, req.ACSURL)))
	if err != nil || acsURL.Scheme == "" || acsURL.Host == "" {
		return VerifiedSAMLResponse{}, ValidationError{Field: "acs_url", Reason: "is invalid"}
	}
	metadataURL, err := samlServiceProviderMetadataURL(req.Provider.ID, config)
	if err != nil {
		return VerifiedSAMLResponse{}, err
	}
	idpMetadata, err := samlIDPMetadataForConfig(config)
	if err != nil {
		return VerifiedSAMLResponse{}, err
	}
	serviceProvider := crewjamsaml.ServiceProvider{
		EntityID:    config.SPEntityID,
		MetadataURL: *metadataURL,
		AcsURL:      *acsURL,
		IDPMetadata: idpMetadata,
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, acsURL.String(), strings.NewReader(""))
	if err != nil {
		return VerifiedSAMLResponse{}, err
	}
	httpReq.PostForm = url.Values{"SAMLResponse": {strings.TrimSpace(req.RawBase64Response)}}
	assertion, err := serviceProvider.ParseResponse(httpReq, []string{strings.TrimSpace(req.RequestID)})
	if err != nil {
		return VerifiedSAMLResponse{}, err
	}
	requestID := samlRequestIDFromAssertion(assertion)
	if requestID == "" {
		requestID = strings.TrimSpace(req.RequestID)
	}
	claims, err := externalClaimsFromSAML(config, assertion)
	if err != nil {
		return VerifiedSAMLResponse{}, err
	}
	return VerifiedSAMLResponse{RequestID: requestID, Claims: claims, RawAttributes: claims.RawClaims}, nil
}

func samlServiceProviderMetadataURL(providerID string, config SAMLConfig) (*url.URL, error) {
	if parsed, err := url.Parse(strings.TrimSpace(config.SPEntityID)); err == nil && parsed.Scheme != "" && parsed.Host != "" {
		return parsed, nil
	}
	acsURL, err := url.Parse(strings.TrimSpace(config.ACSURL))
	if err != nil || acsURL.Scheme == "" || acsURL.Host == "" {
		return nil, ValidationError{Field: "acs_url", Reason: "is invalid"}
	}
	return url.Parse(strings.TrimRight(acsURL.Scheme+"://"+acsURL.Host, "/") + "/api/v1/auth/saml/metadata/" + strings.TrimSpace(providerID))
}

func samlIDPMetadataForConfig(config SAMLConfig) (*crewjamsaml.EntityDescriptor, error) {
	if strings.TrimSpace(config.IDPMetadataXML) != "" {
		var metadata crewjamsaml.EntityDescriptor
		if err := xml.Unmarshal([]byte(config.IDPMetadataXML), &metadata); err != nil {
			return nil, fmt.Errorf("%w: parse saml metadata", ErrValidation)
		}
		return &metadata, nil
	}
	if strings.TrimSpace(config.IDPEntityID) == "" {
		return nil, ValidationError{Field: "idp_entity_id", Reason: "is required"}
	}
	if strings.TrimSpace(config.IDPSSOURL) == "" {
		return nil, ValidationError{Field: "idp_sso_url", Reason: "is required"}
	}
	if strings.TrimSpace(config.IDPCertificate) == "" {
		return nil, ValidationError{Field: "idp_certificate", Reason: "is required"}
	}
	return &crewjamsaml.EntityDescriptor{
		EntityID: config.IDPEntityID,
		IDPSSODescriptors: []crewjamsaml.IDPSSODescriptor{
			{
				SSODescriptor: crewjamsaml.SSODescriptor{
					RoleDescriptor: crewjamsaml.RoleDescriptor{
						ProtocolSupportEnumeration: "urn:oasis:names:tc:SAML:2.0:protocol",
						KeyDescriptors: []crewjamsaml.KeyDescriptor{
							{
								Use: "signing",
								KeyInfo: crewjamsaml.KeyInfo{
									X509Data: crewjamsaml.X509Data{
										X509Certificates: []crewjamsaml.X509Certificate{{Data: strings.Join(strings.Fields(config.IDPCertificate), "")}},
									},
								},
							},
						},
					},
				},
				SingleSignOnServices: []crewjamsaml.Endpoint{
					{Binding: samlHTTPRedirectBinding, Location: config.IDPSSOURL},
					{Binding: samlHTTPPostBinding, Location: config.IDPSSOURL},
				},
			},
		},
	}, nil
}

func externalClaimsFromSAML(config SAMLConfig, assertion *crewjamsaml.Assertion) (ExternalIdentityClaims, error) {
	if assertion == nil {
		return ExternalIdentityClaims{}, ValidationError{Field: "saml_assertion", Reason: "is required"}
	}
	rawAttributes := samlAssertionAttributes(assertion)
	subject := firstClaimString(rawAttributes, config.SubjectAttribute)
	if subject == "" && assertion.Subject != nil && assertion.Subject.NameID != nil {
		subject = strings.TrimSpace(assertion.Subject.NameID.Value)
	}
	if subject == "" {
		return ExternalIdentityClaims{}, ValidationError{Field: "subject", Reason: "is required"}
	}
	username := firstClaimString(rawAttributes, config.UsernameAttribute)
	if username == "" {
		username = subject
	}
	displayName := firstClaimString(rawAttributes, config.DisplayNameAttribute)
	if displayName == "" {
		displayName = username
	}
	return ExternalIdentityClaims{
		Subject:     subject,
		Username:    username,
		DisplayName: displayName,
		Email:       firstClaimString(rawAttributes, config.EmailAttribute),
		Groups:      anyStrings(rawAttributes[config.GroupsAttribute]),
		RawClaims:   rawAttributes,
	}, nil
}

func samlAssertionAttributes(assertion *crewjamsaml.Assertion) map[string]any {
	rawAttributes := map[string]any{}
	for _, statement := range assertion.AttributeStatements {
		for _, attribute := range statement.Attributes {
			values := make([]string, 0, len(attribute.Values))
			for _, value := range attribute.Values {
				if text := strings.TrimSpace(value.Value); text != "" {
					values = append(values, text)
				}
			}
			if len(values) == 0 {
				continue
			}
			putSAMLAttributeValues(rawAttributes, attribute.Name, values)
			putSAMLAttributeValues(rawAttributes, attribute.FriendlyName, values)
		}
	}
	return rawAttributes
}

func putSAMLAttributeValues(rawAttributes map[string]any, key string, values []string) {
	key = strings.TrimSpace(key)
	if key == "" || len(values) == 0 {
		return
	}
	if len(values) == 1 {
		rawAttributes[key] = values[0]
		return
	}
	rawAttributes[key] = values
}

func samlRequestIDFromAssertion(assertion *crewjamsaml.Assertion) string {
	if assertion == nil || assertion.Subject == nil {
		return ""
	}
	for _, confirmation := range assertion.Subject.SubjectConfirmations {
		if confirmation.SubjectConfirmationData == nil {
			continue
		}
		if requestID := strings.TrimSpace(confirmation.SubjectConfirmationData.InResponseTo); requestID != "" {
			return requestID
		}
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
