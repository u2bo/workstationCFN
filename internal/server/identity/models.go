package identity

type ProviderType string

const (
	ProviderTypeOIDC   ProviderType = "oidc"
	ProviderTypeLDAP   ProviderType = "ldap"
	ProviderTypeOAuth2 ProviderType = "oauth2"
	ProviderTypeSAML   ProviderType = "saml"
)

type Provider struct {
	ID              string
	Name            string
	Type            ProviderType
	Enabled         bool
	LoginLabel      string
	DefaultLogin    bool
	DefaultRoleID   string
	OIDC            OIDCConfig
	SAML            SAMLConfig
	ClientSecret    string
	ClientSecretSet bool
	LastTestStatus  string
	LastTestMessage string
	LastTestAt      int64
	CreatedAt       int64
	UpdatedAt       int64
	UpdatedBy       string
}

type OIDCConfig struct {
	IssuerURL            string   `json:"issuer_url"`
	ClientID             string   `json:"client_id"`
	Scopes               []string `json:"scopes"`
	AuthorizationURL     string   `json:"authorization_url"`
	TokenURL             string   `json:"token_url"`
	UserInfoURL          string   `json:"userinfo_url"`
	JWKSURL              string   `json:"jwks_url"`
	SubjectClaim         string   `json:"subject_claim"`
	UsernameClaim        string   `json:"username_claim"`
	DisplayNameClaim     string   `json:"display_name_claim"`
	EmailClaim           string   `json:"email_claim"`
	GroupsClaim          string   `json:"groups_claim"`
	AllowUnverifiedEmail bool     `json:"allow_unverified_email"`
}

type RoleMapping struct {
	ID          string
	ProviderID  string
	MappingType string
	SourceKey   string
	MatchType   string
	MatchValue  string
	RoleID      string
	Priority    int64
	Enabled     bool
	CreatedAt   int64
	UpdatedAt   int64
}

type ExternalIdentityClaims struct {
	Subject     string
	Username    string
	DisplayName string
	Email       string
	Groups      []string
	RawClaims   map[string]any
}

type ResolvedRole struct {
	ID        string
	Code      string
	MappingID string
}
