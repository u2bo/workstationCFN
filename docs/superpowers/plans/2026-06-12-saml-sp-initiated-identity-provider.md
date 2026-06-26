# SAML SP-Initiated Identity Provider Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. The user explicitly asked not to use subagents in this project thread, so do not use subagent-driven development unless the user later changes that instruction. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add SAML 2.0 SP-Initiated enterprise login to the existing unified identity provider system.

**Architecture:** Extend the existing `internal/server/identity` module instead of creating a parallel auth system. SAML providers reuse `identity_providers`, role mappings, login transactions, exchange codes, audit, local RBAC, and platform JWT/refresh sessions. Protocol details live behind `SAMLService`; HTTP handlers only dispatch by provider type.

**Tech Stack:** Go, SQLite/sqlc/goose, `github.com/crewjam/saml`, React, Ant Design, TanStack Query, Node test runner, Vite.

---

## Scope

Included:

- SAML provider config model.
- SP metadata generation.
- IdP metadata XML parsing and connection test.
- SP-Initiated AuthnRequest URL generation using HTTP-Redirect binding.
- ACS callback handling using POSTed `SAMLResponse` and `RelayState`.
- SAML claims extraction to existing `ExternalIdentityClaims`.
- Shared external shadow user upsert for OIDC and SAML.
- Login page SAML redirect provider button through existing `login-options`.
- Frontend IdP management page support for OIDC/SAML type switch.
- Tests and build verification.

Not included:

- IdP-Initiated login.
- Single Logout.
- Encrypted Assertion.
- Signed AuthnRequest.
- SP private key / signing certificate management.
- SAML metadata signing.
- Multi-certificate advanced rollover UI.

## Existing Boundaries To Respect

- IAM remains the only module that creates platform JWT/refresh sessions.
- `identity` owns IdP config, protocol login flows, mapping, shadow-user provisioning, and exchange-code handoff.
- Handlers must not hand-roll XML signature verification. Use a SAML library wrapper.
- Existing OIDC behavior must remain compatible.
- Existing LDAP compatibility fields in `login-options` must remain.
- Do not log or audit raw SAMLResponse or Assertion XML.

## Files To Create

- `internal/server/identity/saml_model.go`
- `internal/server/identity/saml_metadata.go`
- `internal/server/identity/saml_metadata_test.go`
- `internal/server/identity/saml_service.go`
- `internal/server/identity/saml_service_test.go`
- `internal/server/identity/external_shadow_user.go`
- `internal/server/identity/external_shadow_user_test.go`
- `docs/runbooks/identity-provider-saml-smoke-test.md`

## Files To Modify

- `go.mod`
- `go.sum`
- `internal/server/identity/models.go`
- `internal/server/identity/store.go`
- `internal/server/identity/store_test.go`
- `internal/server/identity/oidc_callback.go`
- `internal/server/identity/shadow_user.go`
- `internal/server/identity/handlers.go`
- `internal/server/identity/handlers_test.go`
- `cmd/workstation-server/identity_adapter.go`
- `frontend/src/types.ts`
- `frontend/src/api/client.ts`
- `frontend/src/api/identity-client.test.cjs`
- `frontend/src/pages/IdentityProvidersPage.tsx`
- `frontend/src/pages/identity-providers-page.test.cjs`
- `frontend/src/pages/auth-page-error.test.cjs`
- `frontend/src/app-shell-config.test.mjs` only if menu copy changes.
- `package.json` if new frontend tests are not already included by root script.

## Task 1: Add SAML Config Model And Store Serialization

**Files:**
- Create: `internal/server/identity/saml_model.go`
- Modify: `internal/server/identity/models.go`
- Modify: `internal/server/identity/store.go`
- Modify: `internal/server/identity/store_test.go`

- [ ] **Step 1: Write failing store test**

Add a test to `internal/server/identity/store_test.go`:

```go
func TestStoreCreatesAndLoadsSAMLProvider(t *testing.T) {
	ctx := context.Background()
	store := newIdentityTestStore(t)
	created, err := store.CreateProvider(ctx, Provider{
		ID:            "idp_saml_team_ai",
		Name:          "Team AI SAML",
		Type:          ProviderTypeSAML,
		Enabled:       true,
		LoginLabel:    "Team AI SAML 登录",
		DefaultRoleID: "role_viewer",
		SAML: SAMLConfig{
			IDPMetadataXML:         sampleSAMLMetadataXML(),
			UsernameAttribute:     "uid",
			GroupsAttribute:       "groups",
			RequireSignedAssertion: true,
		},
	})
	if err != nil {
		t.Fatalf("create saml provider: %v", err)
	}
	loaded, err := store.GetProvider(ctx, created.ID)
	if err != nil {
		t.Fatalf("load saml provider: %v", err)
	}
	if loaded.Type != ProviderTypeSAML || loaded.SAML.UsernameAttribute != "uid" || !loaded.SAML.RequireSignedAssertion {
		t.Fatalf("unexpected saml provider: %+v", loaded)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/server/identity -count=1`

Expected: FAIL because `Provider.SAML`, `SAMLConfig`, and SAML config serialization do not exist.

- [ ] **Step 3: Add SAMLConfig model**

Create `internal/server/identity/saml_model.go`:

```go
package identity

type SAMLConfig struct {
	SPEntityID             string `json:"sp_entity_id"`
	ACSURL                 string `json:"acs_url"`
	IDPMetadataURL         string `json:"idp_metadata_url"`
	IDPMetadataXML         string `json:"idp_metadata_xml"`
	IDPEntityID            string `json:"idp_entity_id"`
	IDPSSOURL              string `json:"idp_sso_url"`
	IDPCertificate         string `json:"idp_certificate"`
	NameIDFormat           string `json:"name_id_format"`
	SubjectAttribute       string `json:"subject_attribute"`
	UsernameAttribute      string `json:"username_attribute"`
	DisplayNameAttribute   string `json:"display_name_attribute"`
	EmailAttribute         string `json:"email_attribute"`
	GroupsAttribute        string `json:"groups_attribute"`
	RequireSignedResponse  bool   `json:"require_signed_response"`
	RequireSignedAssertion bool   `json:"require_signed_assertion"`
	ClockSkewSeconds       int    `json:"clock_skew_seconds"`
}
```

- [ ] **Step 4: Extend Provider**

Modify `internal/server/identity/models.go`:

```go
type Provider struct {
	// existing fields...
	OIDC OIDCConfig
	SAML SAMLConfig
	// existing fields...
}
```

- [ ] **Step 5: Add provider config envelope**

Modify `store.go` so `config_json` can contain both OIDC and SAML without losing compatibility:

```go
type providerConfigJSON struct {
	OIDC OIDCConfig `json:"oidc,omitempty"`
	SAML SAMLConfig `json:"saml,omitempty"`
}
```

Backward compatibility rule:

- Existing OIDC rows currently store raw OIDC JSON.
- `unmarshalProviderConfig` must first try the envelope form.
- If envelope fields are empty, fall back to raw OIDC config.

- [ ] **Step 6: Implement normalization**

Add:

```go
func normalizeSAMLConfig(config SAMLConfig) SAMLConfig
```

Defaults:

- `NameIDFormat`: `urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified`
- `UsernameAttribute`: `uid`
- `DisplayNameAttribute`: `displayName`
- `EmailAttribute`: `mail`
- `GroupsAttribute`: `groups`
- `RequireSignedAssertion`: true
- `ClockSkewSeconds`: 120

- [ ] **Step 7: Update validation**

Modify `validateProvider`:

- OIDC keeps existing issuer/client id validation.
- SAML accepts either `IDPMetadataXML` or enough parsed fields:
  - `IDPSSOURL`
  - `IDPCertificate`
- If both metadata and parsed fields are empty, return `ValidationError{Field: "saml_metadata", Reason: "is required"}`.

- [ ] **Step 8: Run package tests**

Run: `go test ./internal/server/identity -count=1`

Expected: PASS.

- [ ] **Step 9: Commit**

```bash
git add internal/server/identity
git commit -m "feat: add saml provider config model"
```

## Task 2: Extract Common External Shadow User Upsert

**Files:**
- Create: `internal/server/identity/external_shadow_user.go`
- Create: `internal/server/identity/external_shadow_user_test.go`
- Modify: `internal/server/identity/oidc_callback.go`
- Modify: `internal/server/identity/shadow_user.go`

- [ ] **Step 1: Write failing tests**

Create `internal/server/identity/external_shadow_user_test.go`.

Test cases:

```go
func TestStoreUpsertsExternalShadowUserForOIDCAndSAML(t *testing.T)
func TestStoreExternalShadowUserDoesNotOverwriteLocalAdmin(t *testing.T)
func TestStoreExternalShadowUserRejectsDisabledShadowUser(t *testing.T)
```

Expected assertions:

- OIDC user source is `oidc:idp_oidc`.
- SAML user source is `saml:idp_saml`.
- Local `admin` username collision becomes `admin@idp_saml`.
- Existing disabled shadow user returns `ErrShadowUserLocked`.

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/server/identity -count=1`

Expected: FAIL because `ExternalShadowUser` / `UpsertExternalShadowUser` do not exist.

- [ ] **Step 3: Implement common model**

Create:

```go
type ExternalShadowUser struct {
	ProviderID      string
	ProviderType    ProviderType
	ExternalSubject string
	Username        string
	DisplayName     string
	Email           string
	RoleID          string
	RoleCode        string
}
```

- [ ] **Step 4: Implement common upsert**

Move logic from `UpsertOIDCShadowUser` into:

```go
func (s *Store) UpsertExternalShadowUser(ctx context.Context, user ExternalShadowUser, randomID func(prefix string) (string, error)) (string, error)
```

Source format:

```go
func providerUserSourceForType(providerType ProviderType, providerID string) string {
	return string(providerType) + ":" + strings.TrimSpace(providerID)
}
```

- [ ] **Step 5: Preserve OIDC compatibility wrapper**

Keep `UpsertOIDCShadowUser` as a thin wrapper or update OIDC callback directly. Prefer direct update and remove duplicate OIDC-only source logic if no tests rely on it.

- [ ] **Step 6: Update OIDC callback**

Modify `oidc_callback.go`:

```go
userID, err := s.Store.UpsertExternalShadowUser(ctx, ExternalShadowUser{
	ProviderID: provider.ID,
	ProviderType: ProviderTypeOIDC,
	ExternalSubject: claims.Subject,
	...
}, s.randomID)
```

- [ ] **Step 7: Run package tests**

Run: `go test ./internal/server/identity -count=1`

Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add internal/server/identity
git commit -m "refactor: share external shadow user upsert"
```

## Task 3: Add SAML Metadata Parsing And SP Metadata Generation

**Files:**
- Create: `internal/server/identity/saml_metadata.go`
- Create: `internal/server/identity/saml_metadata_test.go`
- Modify: `go.mod`
- Modify: `go.sum`

- [ ] **Step 1: Add dependency**

Run:

```bash
go get github.com/crewjam/saml
```

Expected: `go.mod` and `go.sum` update.

- [ ] **Step 2: Write failing metadata tests**

Create `saml_metadata_test.go`:

```go
func TestParseSAMLMetadataExtractsEntityIDSSOURLAndCertificate(t *testing.T)
func TestSAMLSPMetadataContainsEntityIDAndACS(t *testing.T)
```

Use a minimal test metadata XML with:

- `EntityDescriptor entityID="https://idp.example.com/metadata"`
- `SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect"`
- one signing certificate.

- [ ] **Step 3: Run tests to verify failure**

Run: `go test ./internal/server/identity -count=1`

Expected: FAIL because parser/generator functions do not exist.

- [ ] **Step 4: Implement metadata parser**

Create:

```go
type ParsedSAMLMetadata struct {
	EntityID    string
	SSOURL      string
	Certificate string
}

func ParseSAMLMetadata(rawXML string) (ParsedSAMLMetadata, error)
```

Implementation may use `encoding/xml` for metadata extraction, but signature validation must not be hand-rolled here. This parser only extracts config values.

- [ ] **Step 5: Implement SP URL helpers**

Add:

```go
func samlACSURL(publicBaseURL, providerID string) string
func samlMetadataURL(publicBaseURL, providerID string) string
func samlDefaultSPEntityID(publicBaseURL, providerID string) string
```

- [ ] **Step 6: Implement SP metadata generator**

Add:

```go
func BuildSAMLSPMetadata(config SAMLConfig) (string, error)
```

Minimum XML:

- `EntityDescriptor`
- `SPSSODescriptor`
- `AssertionConsumerService`
- `NameIDFormat`

- [ ] **Step 7: Run package tests**

Run: `go test ./internal/server/identity -count=1`

Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add go.mod go.sum internal/server/identity/saml_metadata.go internal/server/identity/saml_metadata_test.go
git commit -m "feat: add saml metadata support"
```

## Task 4: Implement SAML AuthnRequest Generation

**Files:**
- Create: `internal/server/identity/saml_service.go`
- Create/Modify: `internal/server/identity/saml_service_test.go`
- Modify: `cmd/workstation-server/identity_adapter.go`

- [ ] **Step 1: Write failing AuthnRequest test**

Create `saml_service_test.go`:

```go
func TestSAMLServiceAuthorizeURLCreatesTransactionAndRedirectURL(t *testing.T)
```

Expected:

- result URL contains `SAMLRequest`.
- result URL contains `RelayState=state-1`.
- transaction is stored with hashed relay state.
- transaction stores request id in a reusable field. If no dedicated DB column exists, store it encrypted in `pkce_verifier_secret` as `saml:<request_id>` or add a small helper wrapper documented in code.

- [ ] **Step 2: Run test to verify failure**

Run: `go test ./internal/server/identity -count=1`

Expected: FAIL because `SAMLService.AuthorizeURL` does not exist.

- [ ] **Step 3: Implement SAMLService skeleton**

Add:

```go
type SAMLService struct {
	Store         *Store
	PublicBaseURL string
	StateTTL      time.Duration
	NowMillis     func(context.Context) int64
	RandomString  func(int) (string, error)
	RandomID      func(prefix string) (string, error)
}
```

- [ ] **Step 4: Implement AuthorizeURL**

Responsibilities:

- Load provider.
- Ensure type `saml` and enabled.
- Normalize SAML config with generated SP URLs.
- Generate `state`, `request_id`, `tx_id`.
- Save login transaction:
  - `state_hash = hashOpaque(state)`
  - `nonce_hash = hashOpaque(request_id)`
  - `pkce_verifier_secret = encrypted("saml:"+request_id)` for diagnosable protocol separation.
- Build redirect URL to `IDPSSOURL`.

- [ ] **Step 5: Build AuthnRequest**

Use `crewjam/saml` if practical. If minimal XML construction is needed for AuthnRequest only, keep it isolated and tested; do not use it for response signature validation.

AuthnRequest must include:

- ID
- Version `2.0`
- IssueInstant
- Destination
- AssertionConsumerServiceURL
- ProtocolBinding `HTTP-POST`
- Issuer
- NameIDPolicy

Encode for HTTP-Redirect binding:

- raw deflate
- base64
- URL query

- [ ] **Step 6: Run package tests**

Run: `go test ./internal/server/identity -count=1`

Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add internal/server/identity/saml_service.go internal/server/identity/saml_service_test.go cmd/workstation-server/identity_adapter.go
git commit -m "feat: generate saml authn request"
```

## Task 5: Implement SAML ACS Callback

**Files:**
- Modify: `internal/server/identity/saml_service.go`
- Modify: `internal/server/identity/saml_service_test.go`
- Modify: `internal/server/identity/handlers.go`
- Modify: `internal/server/identity/handlers_test.go`

- [ ] **Step 1: Write failing ACS success test**

Add:

```go
func TestSAMLServiceACSCreatesShadowUserAndExchangeCode(t *testing.T)
```

Use injected verifier/parser interface so the unit test does not need real signed XML:

```go
type SAMLResponseVerifier interface {
	VerifySAMLResponse(ctx context.Context, req SAMLVerifyRequest) (VerifiedSAMLResponse, error)
}
```

Fake verifier returns:

- RequestID matching stored request id.
- Subject `sub-1`.
- Username `alice`.
- DisplayName `Alice`.
- Email `alice@example.com`.
- Groups `[]string{"team-ai-users"}`.

Assert:

- exchange code created.
- user source `saml:idp_saml_team_ai`.
- role `role_viewer`.
- transaction consumed.

- [ ] **Step 2: Run test to verify failure**

Run: `go test ./internal/server/identity -count=1`

Expected: FAIL because ACS handler/service logic does not exist.

- [ ] **Step 3: Add ACS request/result types**

```go
type SAMLACSRequest struct {
	SAMLResponse string
	RelayState   string
	ClientIP     string
	UserAgent    string
}

type SAMLVerifyRequest struct {
	Provider  Provider
	Config    SAMLConfig
	RawBase64Response string
	RequestID string
	ACSURL    string
}

type VerifiedSAMLResponse struct {
	RequestID string
	Claims    ExternalIdentityClaims
	RawAttributes map[string]any
}
```

- [ ] **Step 4: Implement HandleACS with fake-verifier-friendly path**

Responsibilities:

- Validate relay state and response exist.
- Load transaction by `hashOpaque(RelayState)`.
- Reject missing/expired/consumed.
- Load provider and normalize config.
- Decode request id from transaction.
- Call verifier.
- Validate returned RequestID matches transaction request id.
- Resolve role.
- Upsert external shadow user with `ProviderTypeSAML`.
- Create exchange code.
- Mark transaction consumed.
- Return `CallbackResult`.

- [ ] **Step 5: Implement production verifier wrapper**

Use `crewjam/saml` or a focused wrapper around it. The wrapper must validate:

- signature requirements from config
- IdP certificate
- audience
- destination/recipient
- time window with clock skew
- InResponseTo

If a library limitation prevents a check, fail closed and document the gap in code.

- [ ] **Step 6: Add handler route**

Modify `Handlers.RegisterPublicRoutes`:

```go
mux.HandleFunc("/api/v1/auth/saml/acs/", h.HandleSAMLACS)
mux.HandleFunc("/api/v1/auth/saml/metadata/", h.HandleSAMLMetadata)
```

Add handlers:

- `HandleSAMLACS`
- `HandleSAMLMetadata`

ACS success redirects to:

```text
/#/auth/callback?code=<exchange_code>
```

- [ ] **Step 7: Add handler tests**

Add tests:

- `TestHandlersSAMLACSRejectsMissingRelayStateOrResponse`
- `TestHandlersSAMLMetadataReturnsXML`

- [ ] **Step 8: Run package tests**

Run: `go test ./internal/server/identity -count=1`

Expected: PASS.

- [ ] **Step 9: Commit**

```bash
git add internal/server/identity
git commit -m "feat: handle saml acs callback"
```

## Task 6: Dispatch Provider Type In Public Auth Routes

**Files:**
- Modify: `internal/server/identity/handlers.go`
- Modify: `internal/server/identity/handlers_test.go`
- Modify: `cmd/workstation-server/identity_adapter.go`
- Modify: `internal/server/directory/handlers_test.go`

- [ ] **Step 1: Write failing dispatch test**

Add:

```go
func TestHandlersAuthorizeURLDispatchesSAMLProvider(t *testing.T)
```

Expected:

- SAML provider returns URL containing `SAMLRequest`.
- OIDC provider still returns OIDC URL.

- [ ] **Step 2: Run test to verify failure**

Run: `go test ./internal/server/identity -count=1`

Expected: FAIL because `HandleAuthorizeURL` always uses OIDC service.

- [ ] **Step 3: Extend Handlers**

Add:

```go
SAML SAMLService
```

Add `samlService()` helper mirroring `oidcService()`.

- [ ] **Step 4: Implement dispatch**

In `HandleAuthorizeURL`:

- Parse provider ID.
- Load provider once.
- Switch on provider type:
  - `oidc`: `OIDC.AuthorizeURL`
  - `saml`: `SAML.AuthorizeURL`
  - default: unsupported

Keep response shape unchanged.

- [ ] **Step 5: Wire app adapter**

Modify `cmd/workstation-server/identity_adapter.go` to initialize `SAMLService`.

- [ ] **Step 6: Verify LDAP login options compatibility**

Run:

```bash
go test ./internal/server/directory ./internal/server/identity -count=1
```

Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add internal/server/identity cmd/workstation-server/identity_adapter.go internal/server/directory/handlers_test.go
git commit -m "feat: route saml login through identity provider"
```

## Task 7: Extend Test Connection For SAML

**Files:**
- Modify: `internal/server/identity/handlers.go`
- Modify: `internal/server/identity/handlers_test.go`
- Modify: `internal/server/identity/saml_metadata.go`

- [ ] **Step 1: Write failing test connection test**

Add:

```go
func TestHandlersTestConnectionSupportsSAMLMetadata(t *testing.T)
```

Expected:

- SAML provider with valid metadata returns OK.
- `last_test_status = success`.
- Invalid metadata returns bad request and `last_test_status = failed`.

- [ ] **Step 2: Run test to verify failure**

Run: `go test ./internal/server/identity -count=1`

Expected: FAIL because `HandleTestConnection` only supports OIDC.

- [ ] **Step 3: Implement SAML test path**

In `HandleTestConnection`:

- If OIDC, preserve existing behavior.
- If SAML:
  - parse metadata XML when present.
  - update provider parsed fields if needed, or only validate in P0.
  - require SSO URL and certificate.
  - write meaningful test message.

- [ ] **Step 4: Run package tests**

Run: `go test ./internal/server/identity -count=1`

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/server/identity
git commit -m "feat: validate saml provider connection"
```

## Task 8: Extend Frontend Types And API Contract

**Files:**
- Modify: `frontend/src/types.ts`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/api/identity-client.test.cjs`

- [ ] **Step 1: Write failing frontend API/type test**

Update `frontend/src/api/identity-client.test.cjs` to assert:

- `IdentityProvider` supports type `"saml"`.
- `IdentityProviderSAMLConfig` exists.
- API client exposes any new SAML metadata helper if added.

- [ ] **Step 2: Run test to verify failure**

Run:

```bash
node --test frontend/src/api/identity-client.test.cjs
```

Expected: FAIL until types are extended.

- [ ] **Step 3: Extend types**

Add:

```ts
export interface IdentityProviderSAMLConfig {
  sp_entity_id?: string;
  acs_url?: string;
  idp_metadata_url?: string;
  idp_metadata_xml?: string;
  idp_entity_id?: string;
  idp_sso_url?: string;
  idp_certificate?: string;
  name_id_format?: string;
  subject_attribute?: string;
  username_attribute?: string;
  display_name_attribute?: string;
  email_attribute?: string;
  groups_attribute?: string;
  require_signed_response?: boolean;
  require_signed_assertion?: boolean;
  clock_skew_seconds?: number;
}
```

Extend `IdentityProvider.type` union and `IdentityProvider.saml`.

- [ ] **Step 4: Run frontend API test**

Run:

```bash
node --test frontend/src/api/identity-client.test.cjs
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/types.ts frontend/src/api/client.ts frontend/src/api/identity-client.test.cjs
git commit -m "feat: expose saml identity provider types"
```

## Task 9: Extend Identity Providers Page For SAML

**Files:**
- Modify: `frontend/src/pages/IdentityProvidersPage.tsx`
- Modify: `frontend/src/pages/identity-providers-page.test.cjs`

- [ ] **Step 1: Write failing page test**

Update `identity-providers-page.test.cjs` to assert page includes:

- `新建身份提供商`
- provider type selector with `OIDC` and `SAML`
- `SP Entity ID`
- `ACS URL`
- `SP Metadata URL`
- `IdP Metadata URL`
- `IdP Metadata XML`
- `IdP SSO URL`
- `IdP Certificate`
- `Require Signed Assertion`
- SAML payload uses `type: "saml"` and `saml` config.

- [ ] **Step 2: Run test to verify failure**

Run:

```bash
node --test frontend/src/pages/identity-providers-page.test.cjs
```

Expected: FAIL until page supports SAML fields.

- [ ] **Step 3: Add provider type state**

Extend form values:

```ts
type provider_type: "oidc" | "saml"
```

When editing provider, infer type from `provider.type`.

- [ ] **Step 4: Split form sections**

Keep existing OIDC fields visible only for OIDC.

Add SAML fields visible only for SAML:

- SP Entity ID
- ACS URL
- SP Metadata URL
- IdP Metadata URL
- IdP Metadata XML
- IdP Entity ID
- IdP SSO URL
- IdP Certificate
- NameID Format
- Subject Attribute
- Username Attribute
- Display Name Attribute
- Email Attribute
- Groups Attribute
- Require Signed Response
- Require Signed Assertion
- Clock Skew Seconds

- [ ] **Step 5: Update payload builder**

If `provider_type === "saml"` return:

```ts
{
  type: "saml",
  name,
  enabled,
  login_label,
  default_login,
  default_role_id,
  saml: { ... }
}
```

- [ ] **Step 6: Update list table**

Provider type column already displays uppercase type. Ensure SAML rows render.

- [ ] **Step 7: Run page tests**

Run:

```bash
node --test frontend/src/pages/identity-providers-page.test.cjs frontend/src/api/identity-client.test.cjs
```

Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add frontend/src/pages/IdentityProvidersPage.tsx frontend/src/pages/identity-providers-page.test.cjs
git commit -m "feat: add saml provider configuration UI"
```

## Task 10: Login Options And Auth Page SAML Compatibility

**Files:**
- Modify: `internal/server/directory/handlers_test.go`
- Modify: `frontend/src/pages/auth-page-error.test.cjs`
- Modify: `frontend/src/pages/AuthPage.tsx` only if tests show needed.

- [ ] **Step 1: Write compatibility tests**

Backend:

```go
func TestLoginOptionsIncludesSAMLRedirectProvider(t *testing.T)
```

Frontend:

- Auth page renders SAML redirect provider label.
- Clicking it calls `idpAuthorizeUrl` same as OIDC.

- [ ] **Step 2: Run tests**

Run:

```bash
go test ./internal/server/directory ./internal/server/identity -count=1
node --test frontend/src/pages/auth-page-error.test.cjs
```

Expected: PASS if existing generic provider logic already handles SAML; otherwise implement minimal fix.

- [ ] **Step 3: Implement only if needed**

If frontend filters provider types too narrowly, change to accept any `login_mode === "redirect"` provider.

- [ ] **Step 4: Commit**

```bash
git add internal/server/directory/handlers_test.go frontend/src/pages/auth-page-error.test.cjs frontend/src/pages/AuthPage.tsx
git commit -m "test: cover saml login option"
```

## Task 11: Add SAML Smoke Test Runbook

**Files:**
- Create: `docs/runbooks/identity-provider-saml-smoke-test.md`

- [ ] **Step 1: Draft runbook**

Include:

- Public Base URL requirement.
- SP Entity ID.
- ACS URL.
- SP Metadata URL.
- Example Keycloak SAML client settings.
- IdP metadata import.
- Role mapping example.
- Login test.
- Failure checklist.

- [ ] **Step 2: Static check**

Run:

```bash
Select-String -Path docs/runbooks/identity-provider-saml-smoke-test.md -Pattern 'ACS URL','SP Entity ID','Keycloak','RelayState','SAMLResponse'
```

Expected: all terms present.

- [ ] **Step 3: Commit**

```bash
git add docs/runbooks/identity-provider-saml-smoke-test.md
git commit -m "docs: add saml identity provider smoke runbook"
```

## Task 12: Final Verification

**Files:**
- All changed files.

- [ ] **Step 1: Run backend identity tests**

Run:

```bash
go test ./internal/server/identity -count=1
```

Expected: PASS.

- [ ] **Step 2: Run related backend tests**

Run:

```bash
go test ./internal/server/directory ./internal/server/identity ./internal/server/iam ./internal/server/app ./cmd/workstation-server -count=1
```

Expected: PASS.

- [ ] **Step 3: Run frontend targeted tests**

Run:

```bash
node --test frontend/src/api/identity-client.test.cjs frontend/src/pages/auth-page-error.test.cjs frontend/src/pages/auth-callback-page.test.cjs frontend/src/pages/identity-providers-page.test.cjs frontend/src/app-shell-config.test.mjs
```

Expected: PASS.

- [ ] **Step 4: Run root test script**

Run:

```bash
npm test
```

Expected: PASS.

- [ ] **Step 5: Build frontend**

Run:

```bash
npm run build --prefix frontend
```

Expected: PASS. Vite chunk-size warnings are acceptable if there are no errors.

- [ ] **Step 6: Diff check**

Run:

```bash
git diff --check
```

Expected: no whitespace errors. Windows LF/CRLF warnings are acceptable.

- [ ] **Step 7: Optional local server smoke**

Run:

```bash
npm run dev:background
Invoke-WebRequest -Uri 'http://localhost:63382/api/v1/auth/login-options' -UseBasicParsing -TimeoutSec 8
```

Expected:

- HTTP 200.
- JSON includes `local_enabled`.
- JSON includes `providers` array.

## Execution Notes

- Follow TDD strictly: write failing test, verify failure, implement, verify pass.
- Keep commits task-sized if the user asks for commits; otherwise leave changes unstaged.
- Do not use subagents unless the user explicitly changes the “主线继续任务” instruction.
- Do not hand-roll SAML signature verification in handlers.
- Do not record raw SAMLResponse or Assertion XML.
- Preserve OIDC and LDAP behavior while adding SAML.
