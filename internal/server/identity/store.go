package identity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	db "workstation-cfn/internal/db"
)

var (
	ErrValidation   = errors.New("identity provider validation failed")
	ErrAccessDenied = errors.New("identity provider access denied")
)

type ValidationError struct {
	Field  string
	Reason string
}

func (e ValidationError) Error() string {
	if e.Field == "" {
		return ErrValidation.Error()
	}
	if e.Reason == "" {
		return fmt.Sprintf("%s: %s", ErrValidation.Error(), e.Field)
	}
	return fmt.Sprintf("%s: %s %s", ErrValidation.Error(), e.Field, e.Reason)
}

func (e ValidationError) Is(target error) bool {
	return target == ErrValidation
}

type Store struct {
	q     *db.Queries
	sqlDB *sql.DB
	codec SecretCodec
	now   func(context.Context) int64
}

func NewStore(sqlDB *sql.DB, codec SecretCodec, now func(context.Context) int64) *Store {
	if codec == nil {
		codec = NewAESGCMSecretCodec("")
	}
	if now == nil {
		now = func(context.Context) int64 { return 0 }
	}
	return &Store{q: db.New(sqlDB), sqlDB: sqlDB, codec: codec, now: now}
}

func (s *Store) ListProviders(ctx context.Context) ([]Provider, error) {
	rows, err := s.q.ListIdentityProviders(ctx)
	if err != nil {
		return nil, err
	}
	providers := make([]Provider, 0, len(rows))
	for _, row := range rows {
		provider, err := providerFromDB(row)
		if err != nil {
			return nil, err
		}
		providers = append(providers, provider)
	}
	return providers, nil
}

func (s *Store) ListEnabledLoginProviders(ctx context.Context) ([]Provider, error) {
	rows, err := s.q.ListEnabledLoginIdentityProviders(ctx)
	if err != nil {
		return nil, err
	}
	providers := make([]Provider, 0, len(rows))
	for _, row := range rows {
		provider, err := providerFromDB(row)
		if err != nil {
			return nil, err
		}
		providers = append(providers, provider)
	}
	return providers, nil
}

func (s *Store) GetProvider(ctx context.Context, id string) (Provider, error) {
	row, err := s.q.GetIdentityProvider(ctx, strings.TrimSpace(id))
	if err != nil {
		return Provider{}, err
	}
	return providerFromDB(row)
}

func (s *Store) CreateProvider(ctx context.Context, provider Provider) (Provider, error) {
	provider = normalizeProvider(provider)
	if err := s.validateProvider(ctx, provider); err != nil {
		return Provider{}, err
	}
	configJSON, err := marshalProviderConfig(provider)
	if err != nil {
		return Provider{}, err
	}
	nowMillis := s.now(ctx)
	secretRef := ""
	if provider.ClientSecret != "" {
		secretRef = clientSecretRef(provider.ID)
	}
	tx, err := s.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return Provider{}, err
	}
	defer rollbackUnlessDone(tx, &err)
	q := s.q.WithTx(tx)
	if provider.DefaultLogin {
		if err = q.ClearDefaultIdentityProviders(ctx, provider.ID); err != nil {
			return Provider{}, err
		}
	}
	if err = q.CreateIdentityProvider(ctx, db.CreateIdentityProviderParams{
		ID:            provider.ID,
		Name:          provider.Name,
		ProviderType:  string(provider.Type),
		Enabled:       boolInt(provider.Enabled),
		LoginLabel:    provider.LoginLabel,
		DefaultLogin:  boolInt(provider.DefaultLogin),
		DefaultRoleID: provider.DefaultRoleID,
		ConfigJson:    configJSON,
		SecretRef:     secretRef,
		CreatedAt:     nowMillis,
		UpdatedAt:     nowMillis,
		UpdatedBy:     provider.UpdatedBy,
	}); err != nil {
		return Provider{}, err
	}
	if provider.ClientSecret != "" {
		if err = s.upsertSecret(ctx, q, provider.ID, "client_secret", provider.ClientSecret, nowMillis); err != nil {
			return Provider{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return Provider{}, err
	}
	return s.GetProvider(ctx, provider.ID)
}

func (s *Store) UpdateProvider(ctx context.Context, provider Provider) (Provider, error) {
	provider = normalizeProvider(provider)
	if err := s.validateProvider(ctx, provider); err != nil {
		return Provider{}, err
	}
	current, err := s.q.GetIdentityProvider(ctx, provider.ID)
	if err != nil {
		return Provider{}, err
	}
	configJSON, err := marshalProviderConfig(provider)
	if err != nil {
		return Provider{}, err
	}
	nowMillis := s.now(ctx)
	secretRef := current.SecretRef
	if provider.ClientSecret != "" && secretRef == "" {
		secretRef = clientSecretRef(provider.ID)
	}
	tx, err := s.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return Provider{}, err
	}
	defer rollbackUnlessDone(tx, &err)
	q := s.q.WithTx(tx)
	if provider.DefaultLogin {
		if err = q.ClearDefaultIdentityProviders(ctx, provider.ID); err != nil {
			return Provider{}, err
		}
	}
	if err = q.UpdateIdentityProvider(ctx, db.UpdateIdentityProviderParams{
		Name:          provider.Name,
		Enabled:       boolInt(provider.Enabled),
		LoginLabel:    provider.LoginLabel,
		DefaultLogin:  boolInt(provider.DefaultLogin),
		DefaultRoleID: provider.DefaultRoleID,
		ConfigJson:    configJSON,
		SecretRef:     secretRef,
		UpdatedAt:     nowMillis,
		UpdatedBy:     provider.UpdatedBy,
		ID:            provider.ID,
	}); err != nil {
		return Provider{}, err
	}
	if provider.ClientSecret != "" {
		if err = s.upsertSecret(ctx, q, provider.ID, "client_secret", provider.ClientSecret, nowMillis); err != nil {
			return Provider{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return Provider{}, err
	}
	return s.GetProvider(ctx, provider.ID)
}

func (s *Store) DeleteProvider(ctx context.Context, providerID string) error {
	providerID = strings.TrimSpace(providerID)
	if providerID == "" {
		return ValidationError{Field: "id", Reason: "is required"}
	}
	inUse, err := s.providerShadowUserCount(ctx, providerID)
	if err != nil {
		return err
	}
	if inUse > 0 {
		return fmt.Errorf("%w: provider has shadow users; disable it instead", ErrValidation)
	}
	return s.q.DeleteIdentityProvider(ctx, providerID)
}

func (s *Store) UpdateProviderTestStatus(ctx context.Context, providerID, status, message string) error {
	nowMillis := s.now(ctx)
	return s.q.UpdateIdentityProviderTestStatus(ctx, db.UpdateIdentityProviderTestStatusParams{
		LastTestStatus:  strings.TrimSpace(status),
		LastTestMessage: strings.TrimSpace(message),
		LastTestAt:      nowMillis,
		UpdatedAt:       nowMillis,
		ID:              strings.TrimSpace(providerID),
	})
}

func (s *Store) DecodeClientSecret(ctx context.Context, providerID string) (string, error) {
	row, err := s.q.GetIdentityProviderSecret(ctx, db.GetIdentityProviderSecretParams{ProviderID: providerID, SecretType: "client_secret"})
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return s.codec.Decode(row.Ciphertext)
}

func (s *Store) ListMappings(ctx context.Context, providerID string) ([]RoleMapping, error) {
	rows, err := s.q.ListIdentityProviderMappings(ctx, strings.TrimSpace(providerID))
	if err != nil {
		return nil, err
	}
	return roleMappingsFromDB(rows), nil
}

func (s *Store) ListEnabledMappings(ctx context.Context, providerID string) ([]RoleMapping, error) {
	rows, err := s.q.ListEnabledIdentityProviderMappings(ctx, strings.TrimSpace(providerID))
	if err != nil {
		return nil, err
	}
	return roleMappingsFromDB(rows), nil
}

func (s *Store) GetMapping(ctx context.Context, providerID, mappingID string) (RoleMapping, error) {
	mappings, err := s.ListMappings(ctx, providerID)
	if err != nil {
		return RoleMapping{}, err
	}
	for _, mapping := range mappings {
		if mapping.ID == strings.TrimSpace(mappingID) {
			return mapping, nil
		}
	}
	return RoleMapping{}, sql.ErrNoRows
}

func (s *Store) CreateMapping(ctx context.Context, mapping RoleMapping) error {
	mapping = normalizeRoleMapping(mapping)
	if err := s.validateRoleMapping(ctx, mapping); err != nil {
		return err
	}
	nowMillis := s.now(ctx)
	return s.q.CreateIdentityProviderMapping(ctx, db.CreateIdentityProviderMappingParams{
		ID:          mapping.ID,
		ProviderID:  mapping.ProviderID,
		MappingType: mapping.MappingType,
		SourceKey:   mapping.SourceKey,
		MatchType:   mapping.MatchType,
		MatchValue:  mapping.MatchValue,
		RoleID:      mapping.RoleID,
		Priority:    mapping.Priority,
		Enabled:     boolInt(mapping.Enabled),
		CreatedAt:   nowMillis,
		UpdatedAt:   nowMillis,
	})
}

func (s *Store) UpdateMapping(ctx context.Context, mapping RoleMapping) error {
	mapping = normalizeRoleMapping(mapping)
	if err := s.validateRoleMapping(ctx, mapping); err != nil {
		return err
	}
	return s.q.UpdateIdentityProviderMapping(ctx, db.UpdateIdentityProviderMappingParams{
		MappingType: mapping.MappingType,
		SourceKey:   mapping.SourceKey,
		MatchType:   mapping.MatchType,
		MatchValue:  mapping.MatchValue,
		RoleID:      mapping.RoleID,
		Priority:    mapping.Priority,
		Enabled:     boolInt(mapping.Enabled),
		UpdatedAt:   s.now(ctx),
		ID:          mapping.ID,
		ProviderID:  mapping.ProviderID,
	})
}

func (s *Store) DeleteMapping(ctx context.Context, providerID, mappingID string) error {
	return s.q.DeleteIdentityProviderMapping(ctx, db.DeleteIdentityProviderMappingParams{ID: mappingID, ProviderID: providerID})
}

func (s *Store) providerShadowUserCount(ctx context.Context, providerID string) (int64, error) {
	source := providerUserSource(providerID)
	var count int64
	err := s.sqlDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE source = ?`, source).Scan(&count)
	return count, err
}

func (s *Store) upsertSecret(ctx context.Context, q *db.Queries, providerID, secretType, plain string, nowMillis int64) error {
	encoded, err := s.codec.Encode(plain)
	if err != nil {
		return err
	}
	return q.UpsertIdentityProviderSecret(ctx, db.UpsertIdentityProviderSecretParams{
		ID:         providerID + "_" + secretType,
		ProviderID: providerID,
		SecretType: secretType,
		Ciphertext: encoded,
		CreatedAt:  nowMillis,
		UpdatedAt:  nowMillis,
	})
}

func (s *Store) validateProvider(ctx context.Context, provider Provider) error {
	if provider.ID == "" {
		return ValidationError{Field: "id", Reason: "is required"}
	}
	if provider.Name == "" {
		return ValidationError{Field: "name", Reason: "is required"}
	}
	if provider.LoginLabel == "" {
		return ValidationError{Field: "login_label", Reason: "is required"}
	}
	switch provider.Type {
	case ProviderTypeOIDC:
		if provider.OIDC.IssuerURL == "" {
			return ValidationError{Field: "issuer_url", Reason: "is required"}
		}
		if provider.OIDC.ClientID == "" {
			return ValidationError{Field: "client_id", Reason: "is required"}
		}
	case ProviderTypeSAML:
		if provider.SAML.IDPMetadataXML == "" && (provider.SAML.IDPSSOURL == "" || provider.SAML.IDPCertificate == "") {
			return ValidationError{Field: "saml_metadata", Reason: "is required"}
		}
	case ProviderTypeLDAP, ProviderTypeOAuth2:
	default:
		return ValidationError{Field: "provider_type", Reason: "is invalid"}
	}
	if provider.DefaultRoleID != "" {
		active, err := s.activeRole(ctx, provider.DefaultRoleID)
		if err != nil {
			return err
		}
		if active.ID == "" {
			return ValidationError{Field: "default_role_id", Reason: "must reference an active role"}
		}
	}
	return nil
}

func (s *Store) validateRoleMapping(ctx context.Context, mapping RoleMapping) error {
	if mapping.ID == "" {
		return ValidationError{Field: "id", Reason: "is required"}
	}
	if mapping.ProviderID == "" {
		return ValidationError{Field: "provider_id", Reason: "is required"}
	}
	switch mapping.MappingType {
	case "group", "claim", "attribute":
	default:
		return ValidationError{Field: "mapping_type", Reason: "is invalid"}
	}
	if mapping.SourceKey == "" {
		return ValidationError{Field: "source_key", Reason: "is required"}
	}
	switch mapping.MatchType {
	case "equals", "contains", "regex":
	default:
		return ValidationError{Field: "match_type", Reason: "is invalid"}
	}
	if mapping.MatchValue == "" {
		return ValidationError{Field: "match_value", Reason: "is required"}
	}
	if mapping.Priority <= 0 {
		return ValidationError{Field: "priority", Reason: "must be positive"}
	}
	role, err := s.activeRole(ctx, mapping.RoleID)
	if err != nil {
		return err
	}
	if role.ID == "" {
		return ValidationError{Field: "role_id", Reason: "must reference an active role"}
	}
	return nil
}

func (s *Store) activeRole(ctx context.Context, roleID string) (ResolvedRole, error) {
	var role ResolvedRole
	err := s.sqlDB.QueryRowContext(ctx, `SELECT id, code FROM roles WHERE id = ? AND status = 'active'`, strings.TrimSpace(roleID)).Scan(&role.ID, &role.Code)
	if errors.Is(err, sql.ErrNoRows) {
		return ResolvedRole{}, nil
	}
	if err != nil {
		return ResolvedRole{}, err
	}
	return role, nil
}

func normalizeProvider(provider Provider) Provider {
	provider.ID = strings.TrimSpace(provider.ID)
	provider.Name = strings.TrimSpace(provider.Name)
	provider.LoginLabel = defaultString(provider.LoginLabel, provider.Name)
	provider.DefaultRoleID = strings.TrimSpace(provider.DefaultRoleID)
	provider.UpdatedBy = strings.TrimSpace(provider.UpdatedBy)
	provider.OIDC = normalizeOIDCConfig(provider.OIDC)
	provider.SAML = normalizeSAMLConfig(provider.SAML)
	return provider
}

func normalizeOIDCConfig(config OIDCConfig) OIDCConfig {
	config.IssuerURL = strings.TrimSpace(config.IssuerURL)
	config.ClientID = strings.TrimSpace(config.ClientID)
	config.AuthorizationURL = strings.TrimSpace(config.AuthorizationURL)
	config.TokenURL = strings.TrimSpace(config.TokenURL)
	config.UserInfoURL = strings.TrimSpace(config.UserInfoURL)
	config.JWKSURL = strings.TrimSpace(config.JWKSURL)
	config.SubjectClaim = defaultString(config.SubjectClaim, "sub")
	config.UsernameClaim = defaultString(config.UsernameClaim, "preferred_username")
	config.DisplayNameClaim = defaultString(config.DisplayNameClaim, "name")
	config.EmailClaim = defaultString(config.EmailClaim, "email")
	config.GroupsClaim = defaultString(config.GroupsClaim, "groups")
	if len(config.Scopes) == 0 {
		config.Scopes = []string{"openid", "profile", "email"}
	}
	return config
}

func normalizeSAMLConfig(config SAMLConfig) SAMLConfig {
	config.SPEntityID = strings.TrimSpace(config.SPEntityID)
	config.ACSURL = strings.TrimSpace(config.ACSURL)
	config.IDPMetadataURL = strings.TrimSpace(config.IDPMetadataURL)
	config.IDPMetadataXML = strings.TrimSpace(config.IDPMetadataXML)
	config.IDPEntityID = strings.TrimSpace(config.IDPEntityID)
	config.IDPSSOURL = strings.TrimSpace(config.IDPSSOURL)
	config.IDPCertificate = strings.TrimSpace(config.IDPCertificate)
	config.NameIDFormat = defaultString(config.NameIDFormat, "urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified")
	config.SubjectAttribute = strings.TrimSpace(config.SubjectAttribute)
	config.UsernameAttribute = defaultString(config.UsernameAttribute, "uid")
	config.DisplayNameAttribute = defaultString(config.DisplayNameAttribute, "displayName")
	config.EmailAttribute = defaultString(config.EmailAttribute, "mail")
	config.GroupsAttribute = defaultString(config.GroupsAttribute, "groups")
	if config.ClockSkewSeconds <= 0 {
		config.ClockSkewSeconds = 120
	}
	return config
}

func normalizeRoleMapping(mapping RoleMapping) RoleMapping {
	mapping.ID = strings.TrimSpace(mapping.ID)
	mapping.ProviderID = strings.TrimSpace(mapping.ProviderID)
	mapping.MappingType = strings.TrimSpace(mapping.MappingType)
	mapping.SourceKey = defaultString(mapping.SourceKey, "groups")
	mapping.MatchType = defaultString(mapping.MatchType, "equals")
	mapping.MatchValue = strings.TrimSpace(mapping.MatchValue)
	mapping.RoleID = strings.TrimSpace(mapping.RoleID)
	if mapping.Priority <= 0 {
		mapping.Priority = 100
	}
	return mapping
}

func providerFromDB(row db.IdentityProvider) (Provider, error) {
	oidcConfig, samlConfig, err := unmarshalProviderConfig(row.ConfigJson, ProviderType(row.ProviderType))
	if err != nil {
		return Provider{}, err
	}
	return Provider{
		ID:              row.ID,
		Name:            row.Name,
		Type:            ProviderType(row.ProviderType),
		Enabled:         row.Enabled != 0,
		LoginLabel:      row.LoginLabel,
		DefaultLogin:    row.DefaultLogin != 0,
		DefaultRoleID:   row.DefaultRoleID,
		OIDC:            oidcConfig,
		SAML:            samlConfig,
		ClientSecretSet: row.SecretRef != "",
		LastTestStatus:  row.LastTestStatus,
		LastTestMessage: row.LastTestMessage,
		LastTestAt:      row.LastTestAt,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
		UpdatedBy:       row.UpdatedBy,
	}, nil
}

func roleMappingsFromDB(rows []db.IdentityProviderMapping) []RoleMapping {
	mappings := make([]RoleMapping, 0, len(rows))
	for _, row := range rows {
		mappings = append(mappings, RoleMapping{
			ID:          row.ID,
			ProviderID:  row.ProviderID,
			MappingType: row.MappingType,
			SourceKey:   row.SourceKey,
			MatchType:   row.MatchType,
			MatchValue:  row.MatchValue,
			RoleID:      row.RoleID,
			Priority:    row.Priority,
			Enabled:     row.Enabled != 0,
			CreatedAt:   row.CreatedAt,
			UpdatedAt:   row.UpdatedAt,
		})
	}
	return mappings
}

type providerConfigJSON struct {
	OIDC OIDCConfig `json:"oidc,omitempty"`
	SAML SAMLConfig `json:"saml,omitempty"`
}

func marshalProviderConfig(provider Provider) (string, error) {
	config := providerConfigJSON{}
	switch provider.Type {
	case ProviderTypeSAML:
		config.SAML = normalizeSAMLConfig(provider.SAML)
	default:
		config.OIDC = normalizeOIDCConfig(provider.OIDC)
	}
	payload, err := json.Marshal(config)
	if err != nil {
		return "", err
	}
	return string(payload), nil
}

func unmarshalProviderConfig(raw string, providerType ProviderType) (OIDCConfig, SAMLConfig, error) {
	if strings.TrimSpace(raw) == "" {
		return normalizeOIDCConfig(OIDCConfig{}), normalizeSAMLConfig(SAMLConfig{}), nil
	}
	var envelope providerConfigJSON
	if err := json.Unmarshal([]byte(raw), &envelope); err != nil {
		return OIDCConfig{}, SAMLConfig{}, err
	}
	if providerType == ProviderTypeSAML {
		return normalizeOIDCConfig(envelope.OIDC), normalizeSAMLConfig(envelope.SAML), nil
	}
	if envelope.OIDC.IssuerURL != "" || envelope.OIDC.ClientID != "" {
		return normalizeOIDCConfig(envelope.OIDC), normalizeSAMLConfig(envelope.SAML), nil
	}
	var legacyOIDC OIDCConfig
	if err := json.Unmarshal([]byte(raw), &legacyOIDC); err != nil {
		return OIDCConfig{}, SAMLConfig{}, err
	}
	return normalizeOIDCConfig(legacyOIDC), normalizeSAMLConfig(envelope.SAML), nil
}

func rollbackUnlessDone(tx *sql.Tx, err *error) {
	if *err != nil {
		_ = tx.Rollback()
	}
}

func clientSecretRef(providerID string) string {
	return providerID + ":client_secret"
}

func providerUserSource(providerID string) string {
	return "oidc:" + strings.TrimSpace(providerID)
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}
