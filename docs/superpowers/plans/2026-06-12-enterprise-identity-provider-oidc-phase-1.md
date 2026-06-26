# Enterprise Identity Provider OIDC Phase 1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. User has requested no subagents for this project thread, so do not use subagent-driven development unless the user later changes that instruction. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the Phase 1 enterprise identity provider capability: unified IdP management, OIDC SSO login, shadow-user provisioning, role mapping, and login-page redirect entry.

**Architecture:** Add a focused `internal/server/identity` module that owns IdP configuration, OIDC authorization flow, mapping evaluation, login transactions, and exchange-code handoff. IAM remains the only module that creates platform JWT + refresh sessions and enforces permissions. Frontend adds a system-management IdP page and extends the login page to consume provider-based login options while keeping local admin login and existing LDAP paths intact.

**Tech Stack:** Go, SQLite, sqlc, goose migrations, `github.com/coreos/go-oidc/v3/oidc`, `golang.org/x/oauth2`, React, Ant Design, TanStack Query, Node test runner.

---

## Scope Notes

This plan implements the P0/P1 boundary from `docs/superpowers/specs/2026-06-12-enterprise-identity-provider-design.md`.

Included:

- Unified identity provider data model.
- OIDC provider configuration and management API.
- OIDC discovery and connection test.
- OIDC authorize URL generation with `state`, `nonce`, and PKCE.
- OIDC callback handling and platform login exchange code.
- Shadow-user creation/update using existing user source fields from LDAP migration.
- OIDC claim/group to platform role mapping.
- Login page redirect-style provider button.
- Frontend IdP list/detail page for OIDC.
- Audit events for provider configuration and external login.

Not included:

- SAML.
- Generic OAuth2 without OIDC.
- Multiple active enterprise IdPs in one login page beyond one OIDC plus existing LDAP compatibility.
- SCIM sync.
- MFA or conditional access.
- Removing the existing LDAP/AD `directory` module.

## Existing Boundaries To Respect

- IAM owns platform sessions, JWT, refresh tokens, users, roles, permissions, and route authorization.
- `internal/server/directory` remains the LDAP/AD implementation for now.
- New IdP code should live under `internal/server/identity`.
- DB queries live in `internal/db/queries/*.sql`, generated code in `internal/db/*.sql.go`.
- Migrations live in `migrations`; current latest migration is `0022_directory_ldap.sql`.
- Frontend API client lives in `frontend/src/api/client.ts`.
- Frontend route/menu configuration lives in `frontend/src/app-shell-config.ts` and `frontend/src/App.tsx`.
- Current LDAP settings page lives in `frontend/src/pages/DirectorySettingsPage.tsx`; do not break it during Phase 1.

## Files To Create

- `migrations/0023_identity_providers.sql`
- `internal/db/queries/identity.sql`
- `internal/server/identity/models.go`
- `internal/server/identity/store.go`
- `internal/server/identity/store_test.go`
- `internal/server/identity/secret.go`
- `internal/server/identity/secret_test.go`
- `internal/server/identity/mapping.go`
- `internal/server/identity/mapping_test.go`
- `internal/server/identity/oidc_service.go`
- `internal/server/identity/oidc_service_test.go`
- `internal/server/identity/login_flow.go`
- `internal/server/identity/login_flow_test.go`
- `internal/server/identity/handlers.go`
- `internal/server/identity/handlers_test.go`
- `cmd/workstation-server/identity_adapter.go`
- `frontend/src/pages/IdentityProvidersPage.tsx`
- `frontend/src/pages/identity-providers-page.test.cjs`
- `frontend/src/pages/AuthCallbackPage.tsx`
- `frontend/src/pages/auth-callback-page.test.cjs`
- `frontend/src/api/identity-client.test.cjs`

## Files To Modify

- `go.mod`
- `go.sum`
- `sqlc.yaml`
- `internal/db/querier.go` and generated files after sqlc.
- `internal/server/app/auth_runtime.go`
- `internal/server/app/config.go`
- `internal/server/iam/codes.go`
- `internal/server/iam/builtin_roles.go`
- `internal/server/iam/route_permissions.go`
- `internal/server/iam/handlers.go`
- `internal/server/iam/handlers_test.go`
- `internal/server/iam/audit_helpers.go`
- `internal/server/directory/handlers.go`
- `cmd/workstation-server/app_factory.go`
- `cmd/workstation-server/app_state.go`
- `cmd/workstation-server/routes_adapter.go`
- `cmd/workstation-server/permissions.go`
- `frontend/src/types.ts`
- `frontend/src/api/client.ts`
- `frontend/src/pages/AuthPage.tsx`
- `frontend/src/pages/auth-page-error.test.cjs`
- `frontend/src/app-shell-config.ts`
- `frontend/src/app-shell-config.test.mjs`
- `frontend/src/App.tsx`
- `package.json`

## Task 1: Database Schema And sqlc Queries

**Files:**
- Create: `migrations/0023_identity_providers.sql`
- Create: `internal/db/queries/identity.sql`
- Modify: `sqlc.yaml` only if query file discovery is not already glob-based.
- Generated: `internal/db/identity.sql.go`, `internal/db/models.go`, `internal/db/querier.go`

- [ ] **Step 1: Write the failing structure test**

Add static assertions to a new or existing project structure test, preferably `scripts/project-structure.test.cjs`, checking:

```js
assert.ok(fs.existsSync("migrations/0023_identity_providers.sql"));
assert.ok(fs.existsSync("internal/db/queries/identity.sql"));
assert.ok(fs.existsSync("internal/server/identity"));
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `node --test scripts/project-structure.test.cjs`

Expected: FAIL because the migration and query file do not exist yet.

- [ ] **Step 3: Create migration**

Create `migrations/0023_identity_providers.sql`.

Required schema:

```sql
CREATE TABLE IF NOT EXISTS identity_providers (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  provider_type TEXT NOT NULL,
  enabled INTEGER NOT NULL DEFAULT 0,
  login_label TEXT NOT NULL,
  default_login INTEGER NOT NULL DEFAULT 0,
  default_role_id TEXT NOT NULL DEFAULT '',
  config_json TEXT NOT NULL DEFAULT '{}',
  secret_ref TEXT NOT NULL DEFAULT '',
  last_test_status TEXT NOT NULL DEFAULT '',
  last_test_message TEXT NOT NULL DEFAULT '',
  last_test_at INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  updated_by TEXT NOT NULL DEFAULT '',
  CHECK (provider_type IN ('oidc', 'ldap', 'oauth2', 'saml'))
);

CREATE INDEX IF NOT EXISTS idx_identity_providers_enabled
ON identity_providers(provider_type, enabled);

CREATE UNIQUE INDEX IF NOT EXISTS idx_identity_providers_default_login
ON identity_providers(default_login)
WHERE default_login = 1;

CREATE TABLE IF NOT EXISTS identity_provider_secrets (
  id TEXT PRIMARY KEY,
  provider_id TEXT NOT NULL,
  secret_type TEXT NOT NULL,
  ciphertext TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  FOREIGN KEY(provider_id) REFERENCES identity_providers(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_identity_provider_secrets_type
ON identity_provider_secrets(provider_id, secret_type);

CREATE TABLE IF NOT EXISTS identity_provider_mappings (
  id TEXT PRIMARY KEY,
  provider_id TEXT NOT NULL,
  mapping_type TEXT NOT NULL,
  source_key TEXT NOT NULL,
  match_type TEXT NOT NULL,
  match_value TEXT NOT NULL,
  role_id TEXT NOT NULL,
  priority INTEGER NOT NULL DEFAULT 100,
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  CHECK (mapping_type IN ('group', 'claim', 'attribute')),
  CHECK (match_type IN ('equals', 'contains', 'regex')),
  FOREIGN KEY(provider_id) REFERENCES identity_providers(id) ON DELETE CASCADE,
  FOREIGN KEY(role_id) REFERENCES roles(id)
);

CREATE INDEX IF NOT EXISTS idx_identity_provider_mappings_priority
ON identity_provider_mappings(provider_id, enabled, priority, created_at);

CREATE TABLE IF NOT EXISTS identity_login_transactions (
  id TEXT PRIMARY KEY,
  provider_id TEXT NOT NULL,
  state_hash TEXT NOT NULL,
  nonce_hash TEXT NOT NULL,
  pkce_verifier_secret TEXT NOT NULL,
  redirect_after_login TEXT NOT NULL DEFAULT '',
  expires_at INTEGER NOT NULL,
  consumed_at INTEGER NOT NULL DEFAULT 0,
  client_ip TEXT NOT NULL DEFAULT '',
  user_agent TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  FOREIGN KEY(provider_id) REFERENCES identity_providers(id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_identity_login_transactions_state
ON identity_login_transactions(state_hash);

CREATE TABLE IF NOT EXISTS identity_login_exchanges (
  id TEXT PRIMARY KEY,
  code_hash TEXT NOT NULL,
  user_id TEXT NOT NULL,
  provider_id TEXT NOT NULL,
  external_subject TEXT NOT NULL,
  expires_at INTEGER NOT NULL,
  consumed_at INTEGER NOT NULL DEFAULT 0,
  client_ip TEXT NOT NULL DEFAULT '',
  user_agent TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  FOREIGN KEY(user_id) REFERENCES users(id),
  FOREIGN KEY(provider_id) REFERENCES identity_providers(id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_identity_login_exchanges_code
ON identity_login_exchanges(code_hash);
```

- [ ] **Step 4: Create sqlc query file**

Create `internal/db/queries/identity.sql` with queries for:

```sql
-- name: ListIdentityProviders :many
SELECT * FROM identity_providers ORDER BY created_at DESC;

-- name: ListEnabledLoginIdentityProviders :many
SELECT * FROM identity_providers
WHERE enabled = 1 AND provider_type IN ('oidc', 'saml', 'oauth2')
ORDER BY default_login DESC, created_at ASC;

-- name: GetIdentityProvider :one
SELECT * FROM identity_providers WHERE id = ?;

-- name: CreateIdentityProvider :exec
INSERT INTO identity_providers (
  id, name, provider_type, enabled, login_label, default_login,
  default_role_id, config_json, secret_ref, created_at, updated_at, updated_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateIdentityProvider :exec
UPDATE identity_providers
SET name = ?, enabled = ?, login_label = ?, default_login = ?,
    default_role_id = ?, config_json = ?, secret_ref = ?,
    updated_at = ?, updated_by = ?
WHERE id = ?;

-- name: UpdateIdentityProviderTestStatus :exec
UPDATE identity_providers
SET last_test_status = ?, last_test_message = ?, last_test_at = ?, updated_at = ?
WHERE id = ?;

-- name: DeleteIdentityProvider :exec
DELETE FROM identity_providers WHERE id = ?;

-- name: ClearDefaultIdentityProviders :exec
UPDATE identity_providers SET default_login = 0 WHERE default_login = 1 AND id != ?;

-- name: UpsertIdentityProviderSecret :exec
INSERT INTO identity_provider_secrets (id, provider_id, secret_type, ciphertext, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(provider_id, secret_type) DO UPDATE SET
  ciphertext = excluded.ciphertext,
  updated_at = excluded.updated_at;

-- name: GetIdentityProviderSecret :one
SELECT * FROM identity_provider_secrets WHERE provider_id = ? AND secret_type = ?;

-- name: ListIdentityProviderMappings :many
SELECT * FROM identity_provider_mappings
WHERE provider_id = ?
ORDER BY priority ASC, created_at ASC;

-- name: ListEnabledIdentityProviderMappings :many
SELECT * FROM identity_provider_mappings
WHERE provider_id = ? AND enabled = 1
ORDER BY priority ASC, created_at ASC;

-- name: CreateIdentityProviderMapping :exec
INSERT INTO identity_provider_mappings (
  id, provider_id, mapping_type, source_key, match_type, match_value,
  role_id, priority, enabled, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateIdentityProviderMapping :exec
UPDATE identity_provider_mappings
SET mapping_type = ?, source_key = ?, match_type = ?, match_value = ?,
    role_id = ?, priority = ?, enabled = ?, updated_at = ?
WHERE id = ? AND provider_id = ?;

-- name: DeleteIdentityProviderMapping :exec
DELETE FROM identity_provider_mappings WHERE id = ? AND provider_id = ?;

-- name: CreateIdentityLoginTransaction :exec
INSERT INTO identity_login_transactions (
  id, provider_id, state_hash, nonce_hash, pkce_verifier_secret,
  redirect_after_login, expires_at, client_ip, user_agent, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetIdentityLoginTransactionByState :one
SELECT * FROM identity_login_transactions WHERE state_hash = ?;

-- name: ConsumeIdentityLoginTransaction :exec
UPDATE identity_login_transactions SET consumed_at = ? WHERE id = ? AND consumed_at = 0;

-- name: CreateIdentityLoginExchange :exec
INSERT INTO identity_login_exchanges (
  id, code_hash, user_id, provider_id, external_subject,
  expires_at, client_ip, user_agent, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetIdentityLoginExchangeByCode :one
SELECT * FROM identity_login_exchanges WHERE code_hash = ?;

-- name: ConsumeIdentityLoginExchange :exec
UPDATE identity_login_exchanges SET consumed_at = ? WHERE id = ? AND consumed_at = 0;
```

- [ ] **Step 5: Generate sqlc code**

Run: `npm run sqlc:generate`

Expected: generated `internal/db/identity.sql.go` and model/query updates.

- [ ] **Step 6: Run DB/query compile check**

Run: `go test ./internal/db -count=1`

Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add migrations/0023_identity_providers.sql internal/db/queries/identity.sql internal/db/*.go scripts/project-structure.test.cjs
git commit -m "feat: add identity provider schema"
```

## Task 2: IAM Permissions And Login Options Contract

**Files:**
- Modify: `internal/server/iam/codes.go`
- Modify: `internal/server/iam/builtin_roles.go`
- Modify: `internal/server/iam/route_permissions.go`
- Modify: `internal/server/iam/handlers.go`
- Modify: `internal/server/iam/handlers_test.go`
- Modify: `frontend/src/app-shell-config.ts`
- Modify: `frontend/src/app-shell-config.test.mjs`
- Modify: `frontend/src/types.ts`

- [ ] **Step 1: Write failing permission tests**

Extend `internal/server/iam/permissions_test.go` or `builtin_roles_test.go` to assert:

```go
want := []string{
  iam.PermissionIdentityProviderView,
  iam.PermissionIdentityProviderManage,
  iam.PermissionIdentityProviderTest,
}
```

Expected behavior:

- Admin has all three permissions.
- Operator and viewer do not have them by default.
- Route permissions include `/api/v1/identity-providers`.

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/server/iam -count=1`

Expected: FAIL because constants/routes do not exist.

- [ ] **Step 3: Add permission constants**

Add to `internal/server/iam/codes.go`:

```go
PermissionIdentityProviderView   = "identity_provider:view"
PermissionIdentityProviderManage = "identity_provider:manage"
PermissionIdentityProviderTest   = "identity_provider:test"
```

- [ ] **Step 4: Add admin permissions**

Modify `internal/server/iam/builtin_roles.go` so admin includes all identity provider permissions.

- [ ] **Step 5: Add route permission mapping**

Modify `internal/server/iam/route_permissions.go`:

```go
{Method: "GET", Pattern: "/api/v1/identity-providers", Permission: PermissionIdentityProviderView}
{Method: "POST", Pattern: "/api/v1/identity-providers", Permission: PermissionIdentityProviderManage}
{Method: "GET", Pattern: "/api/v1/identity-providers/", Permission: PermissionIdentityProviderView}
{Method: "PATCH", Pattern: "/api/v1/identity-providers/", Permission: PermissionIdentityProviderManage}
{Method: "DELETE", Pattern: "/api/v1/identity-providers/", Permission: PermissionIdentityProviderManage}
```

For nested test/mapping routes, use the existing route-permission matching style in the file.

- [ ] **Step 6: Extend frontend permission constants and menu test**

In `frontend/src/app-shell-config.ts`, add:

```ts
identityProviderView: "identity_provider:view",
```

Update system menu label:

- Keep `#/system/directory` for existing LDAP page during transition.
- Add `#/system/identity-providers` as “身份提供商”.
- Put “身份提供商” before “企业账号” if both are visible.

- [ ] **Step 7: Run permission and menu tests**

Run:

```bash
go test ./internal/server/iam -count=1
node --test frontend/src/app-shell-config.test.mjs
```

Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add internal/server/iam frontend/src/app-shell-config.ts frontend/src/app-shell-config.test.mjs frontend/src/types.ts
git commit -m "feat: add identity provider permissions"
```

## Task 3: Identity Provider Store, Models, Secrets, And Mapping

**Files:**
- Create: `internal/server/identity/models.go`
- Create: `internal/server/identity/store.go`
- Create: `internal/server/identity/store_test.go`
- Create: `internal/server/identity/secret.go`
- Create: `internal/server/identity/secret_test.go`
- Create: `internal/server/identity/mapping.go`
- Create: `internal/server/identity/mapping_test.go`

- [ ] **Step 1: Write failing store tests**

Create `internal/server/identity/store_test.go`.

Cover:

- Create/list/get/update OIDC provider.
- Saving client secret does not return secret plaintext.
- Default login provider is unique.
- Mapping list orders by priority then created time.

- [ ] **Step 2: Write failing mapping tests**

Create `internal/server/identity/mapping_test.go`.

Cases:

```go
claims := ExternalIdentityClaims{
  Subject: "sub-1",
  Username: "zhangsan",
  Email: "zhangsan@example.com",
  Groups: []string{"team-ai-admins", "gpu-ops"},
  RawClaims: map[string]any{"department": "AI Lab"},
}
```

Expected:

- group equals maps to admin/operator role.
- group contains maps to role.
- first priority wins.
- no mapping returns default role if configured.
- no mapping and no default role returns access denied.

- [ ] **Step 3: Run tests to verify failure**

Run: `go test ./internal/server/identity -count=1`

Expected: FAIL because package and functions do not exist.

- [ ] **Step 4: Implement models**

Create `internal/server/identity/models.go` with:

```go
type ProviderType string

const (
  ProviderTypeOIDC ProviderType = "oidc"
  ProviderTypeLDAP ProviderType = "ldap"
)

type OIDCConfig struct {
  IssuerURL          string   `json:"issuer_url"`
  ClientID           string   `json:"client_id"`
  Scopes             []string `json:"scopes"`
  AuthorizationURL   string   `json:"authorization_url"`
  TokenURL           string   `json:"token_url"`
  UserInfoURL        string   `json:"userinfo_url"`
  JWKSURL            string   `json:"jwks_url"`
  SubjectClaim       string   `json:"subject_claim"`
  UsernameClaim      string   `json:"username_claim"`
  DisplayNameClaim   string   `json:"display_name_claim"`
  EmailClaim         string   `json:"email_claim"`
  GroupsClaim        string   `json:"groups_claim"`
  AllowUnverifiedEmail bool   `json:"allow_unverified_email"`
}

type ExternalIdentityClaims struct {
  Subject     string
  Username    string
  DisplayName string
  Email       string
  Groups      []string
  RawClaims   map[string]any
}
```

- [ ] **Step 5: Implement secret encryption**

Reuse the existing `internal/server/directory/secret.go` pattern, but keep the new code in `internal/server/identity/secret.go` to avoid coupling IdP secrets to LDAP naming.

Do not store client secret plaintext in `config_json`.

- [ ] **Step 6: Implement store**

Store responsibilities:

- Marshal/unmarshal OIDC config JSON.
- Save client secret using `identity_provider_secrets`.
- Hide secret plaintext on read.
- Manage default-login uniqueness inside a transaction.
- Convert sqlc rows to API-safe models.

- [ ] **Step 7: Implement mapping evaluator**

Implement one public function:

```go
func ResolveRole(ctx context.Context, store Store, providerID string, claims ExternalIdentityClaims, defaultRoleID string) (ResolvedRole, error)
```

Rules:

- Query enabled mappings for provider.
- Evaluate in priority order.
- P0 supports `equals` and `contains`.
- `regex` may be rejected with clear validation error until implemented.
- Validate target role is active.

- [ ] **Step 8: Run package tests**

Run: `go test ./internal/server/identity -count=1`

Expected: PASS.

- [ ] **Step 9: Commit**

```bash
git add internal/server/identity
git commit -m "feat: add identity provider store and mapping"
```

## Task 4: OIDC Service And Login Flow

**Files:**
- Modify: `go.mod`
- Modify: `go.sum`
- Create: `internal/server/identity/oidc_service.go`
- Create: `internal/server/identity/oidc_service_test.go`
- Create: `internal/server/identity/login_flow.go`
- Create: `internal/server/identity/login_flow_test.go`
- Modify: `internal/server/app/auth_runtime.go`
- Modify: `internal/server/app/config.go`

- [ ] **Step 1: Add dependency test expectation**

Document in `oidc_service_test.go` that OIDC validation must use an injected verifier/client, not hand-rolled JWT parsing in handlers.

- [ ] **Step 2: Add dependencies**

Run:

```bash
go get github.com/coreos/go-oidc/v3/oidc golang.org/x/oauth2
```

Expected: `go.mod` and `go.sum` update.

- [ ] **Step 3: Write failing OIDC config/default tests**

Create tests for:

- Empty scopes become `openid profile email`.
- Missing issuer/client ID fails validation.
- Callback URL is built from `WORKSTATION_PUBLIC_BASE_URL`.
- State and nonce are random and hashed before storage.
- PKCE verifier is stored encrypted.

- [ ] **Step 4: Implement runtime config**

Extend auth/app runtime:

```go
type AuthRuntimeConfig struct {
  // existing fields...
  IdentitySecret string
  PublicBaseURL string
  OIDCStateTTL time.Duration
  IdPHTTPTimeout time.Duration
}
```

Defaults:

- `IdentitySecret`: dev fallback only.
- `OIDCStateTTL`: 5 minutes.
- `IdPHTTPTimeout`: 10 seconds.

- [ ] **Step 5: Implement authorize URL generation**

Implement:

```go
func (s OIDCService) AuthorizeURL(ctx context.Context, providerID string, req AuthorizeRequest) (AuthorizeResponse, error)
```

Responsibilities:

- Load provider.
- Validate provider type is `oidc` and enabled.
- Generate state, nonce, PKCE verifier.
- Store transaction with hashes.
- Build authorization URL with scopes, redirect URI, state, nonce, code challenge.

- [ ] **Step 6: Implement callback processing**

Implement:

```go
func (s OIDCService) HandleCallback(ctx context.Context, req CallbackRequest) (CallbackResult, error)
```

Responsibilities:

- Hash and look up state.
- Reject expired or consumed state.
- Exchange authorization code for token.
- Verify ID Token with `go-oidc`.
- Validate nonce.
- Load UserInfo if configured/needed.
- Extract subject, username, display name, email, and groups.
- Resolve role using mapping evaluator.
- Create/update shadow user with `source='oidc'`.
- Create short-lived login exchange code.
- Mark transaction consumed.

- [ ] **Step 7: Implement exchange consumption**

Implement:

```go
func (s LoginFlowService) ConsumeExchange(ctx context.Context, code string) (userID string, err error)
```

Rules:

- Code is opaque; only hash stored.
- Code expires quickly, recommended 2 minutes.
- Code is single-use.
- After consumption, IAM handler creates platform JWT + refresh token.

- [ ] **Step 8: Run OIDC service tests**

Run: `go test ./internal/server/identity -count=1`

Expected: PASS.

- [ ] **Step 9: Commit**

```bash
git add go.mod go.sum internal/server/app internal/server/identity
git commit -m "feat: implement oidc identity login flow"
```

## Task 5: HTTP Handlers, App Wiring, And Audit

**Files:**
- Create: `internal/server/identity/handlers.go`
- Create: `internal/server/identity/handlers_test.go`
- Create: `cmd/workstation-server/identity_adapter.go`
- Modify: `cmd/workstation-server/app_factory.go`
- Modify: `cmd/workstation-server/app_state.go`
- Modify: `cmd/workstation-server/routes_adapter.go`
- Modify: `cmd/workstation-server/permissions.go`
- Modify: `internal/server/iam/handlers.go`
- Modify: `internal/server/iam/handlers_test.go`
- Modify: `internal/server/iam/audit_helpers.go`

- [ ] **Step 1: Write failing handler tests**

Create `internal/server/identity/handlers_test.go`.

Cover:

- `GET /api/v1/identity-providers` requires view permission.
- `POST /api/v1/identity-providers` requires manage permission.
- `POST /api/v1/identity-providers/{id}/test-connection` requires test permission.
- `GET /api/v1/auth/idp/{id}/authorize-url` is public.
- OIDC callback rejects missing state/code.
- Exchange endpoint consumes code and returns standard auth response.

- [ ] **Step 2: Run tests to verify failure**

Run:

```bash
go test ./internal/server/identity ./internal/server/iam -count=1
```

Expected: FAIL because handlers/routes are not wired.

- [ ] **Step 3: Implement management handlers**

Routes:

```text
GET    /api/v1/identity-providers
POST   /api/v1/identity-providers
GET    /api/v1/identity-providers/{id}
PATCH  /api/v1/identity-providers/{id}
DELETE /api/v1/identity-providers/{id}
POST   /api/v1/identity-providers/{id}/test-connection
GET    /api/v1/identity-providers/{id}/mappings
POST   /api/v1/identity-providers/{id}/mappings
PATCH  /api/v1/identity-providers/{id}/mappings/{mapping_id}
DELETE /api/v1/identity-providers/{id}/mappings/{mapping_id}
```

P0 delete behavior:

- Allow delete only when provider has no known shadow users.
- Otherwise return validation error recommending disable.

- [ ] **Step 4: Implement public login handlers**

Routes:

```text
GET  /api/v1/auth/idp/{provider_id}/authorize-url
GET  /api/v1/auth/oidc/callback
POST /api/v1/auth/idp/exchange
```

Callback response:

- Do not put access token in URL.
- Redirect to `/#/auth/callback?code=<login_exchange_code>` on success.
- Redirect to `/#/login?external_login_error=...` on failure.

- [ ] **Step 5: Extend IAM exchange endpoint**

The exchange endpoint should call IAM session creation code already used by local and LDAP login, so all returned auth payloads stay consistent:

```json
{
  "user": {},
  "access_token": "platform-jwt",
  "expires_in": 900
}
```

- [ ] **Step 6: Add audit events**

Audit:

- Provider created/updated/enabled/disabled/tested.
- Mapping created/updated/deleted.
- External login succeeded/failed.

Include access client via existing `x-workstation-client` convention.

- [ ] **Step 7: Wire app factory and routes**

Add `cmd/workstation-server/identity_adapter.go` following the existing `directory_adapter.go` pattern.

Wire:

- Store.
- Secret codec.
- OIDC service.
- Handler registration.
- Public routes before auth middleware where needed.

- [ ] **Step 8: Run backend tests**

Run:

```bash
go test ./internal/server/identity ./internal/server/iam ./internal/server/app -count=1
```

Expected: PASS.

- [ ] **Step 9: Commit**

```bash
git add internal/server/identity internal/server/iam cmd/workstation-server internal/server/app
git commit -m "feat: expose identity provider oidc APIs"
```

## Task 6: Login Options And Frontend Auth Flow

**Files:**
- Modify: `frontend/src/types.ts`
- Modify: `frontend/src/api/client.ts`
- Modify: `frontend/src/api/identity-client.test.cjs`
- Modify: `frontend/src/pages/AuthPage.tsx`
- Modify: `frontend/src/pages/auth-page-error.test.cjs`
- Create: `frontend/src/pages/AuthCallbackPage.tsx`
- Create: `frontend/src/pages/auth-callback-page.test.cjs`
- Modify: `frontend/src/App.tsx`

- [ ] **Step 1: Write failing API/client tests**

Create `frontend/src/api/identity-client.test.cjs`.

Assert `frontend/src/api/client.ts` exposes:

- `identityProviders`
- `createIdentityProvider`
- `updateIdentityProvider`
- `testIdentityProviderConnection`
- `identityProviderMappings`
- `createIdentityProviderMapping`
- `idpAuthorizeUrl`
- `exchangeIdentityLogin`

- [ ] **Step 2: Write failing auth-page tests**

Extend `frontend/src/pages/auth-page-error.test.cjs` to assert:

- `LoginOptions` supports `providers`.
- Redirect provider renders a button using provider label.
- Clicking redirect provider calls `apiClient.idpAuthorizeUrl`.
- LDAP password-style login remains supported.
- Local login remains available.

- [ ] **Step 3: Write failing callback-page test**

Create `frontend/src/pages/auth-callback-page.test.cjs` asserting:

- Page reads `code` from hash query.
- Calls `apiClient.exchangeIdentityLogin`.
- On success calls `setSession`.
- On error navigates back to login with visible error.

- [ ] **Step 4: Run failing frontend tests**

Run:

```bash
node --test frontend/src/api/identity-client.test.cjs frontend/src/pages/auth-page-error.test.cjs frontend/src/pages/auth-callback-page.test.cjs
```

Expected: FAIL.

- [ ] **Step 5: Extend types and API client**

Add types:

```ts
export interface LoginProviderOption {
  id: string;
  type: "oidc" | "ldap" | "oauth2" | "saml";
  label: string;
  login_mode: "redirect" | "password";
  default?: boolean;
}

export interface LoginOptions {
  local_enabled: boolean;
  ldap_enabled?: boolean;
  ldap_label?: string;
  default_login_method: "local" | "ldap" | "provider";
  providers?: LoginProviderOption[];
}
```

Add API methods:

```ts
idpAuthorizeUrl: (providerId: string) =>
  request<{ authorize_url: string }>(`/api/v1/auth/idp/${providerId}/authorize-url`, { auth: false }),
exchangeIdentityLogin: (payload: { code: string }) =>
  request<AuthResponse>("/api/v1/auth/idp/exchange", { method: "POST", auth: false, body: JSON.stringify(payload) }),
```

- [ ] **Step 6: Update AuthPage**

Behavior:

- Render local segmented tab.
- Render redirect providers as buttons.
- Keep LDAP password form for existing `ldap_enabled`.
- On redirect button click, fetch authorize URL and set `window.location.href`.
- Show errors from `external_login_error` query if present.

- [ ] **Step 7: Add AuthCallbackPage**

`AuthCallbackPage` responsibilities:

- Show loading state.
- Parse `code`.
- Call exchange.
- Store session.
- Navigate to `#/dashboard`.
- Show error and provide back-to-login button on failure.

- [ ] **Step 8: Wire route**

In `frontend/src/App.tsx`, public route:

```tsx
if (hash.startsWith("#/auth/callback")) {
  return <AuthCallbackPage navigate={navigate} />;
}
```

This route must be available before authenticated shell rendering.

- [ ] **Step 9: Run frontend auth tests**

Run:

```bash
node --test frontend/src/api/identity-client.test.cjs frontend/src/pages/auth-page-error.test.cjs frontend/src/pages/auth-callback-page.test.cjs
```

Expected: PASS.

- [ ] **Step 10: Commit**

```bash
git add frontend/src/types.ts frontend/src/api/client.ts frontend/src/api/identity-client.test.cjs frontend/src/pages/AuthPage.tsx frontend/src/pages/AuthCallbackPage.tsx frontend/src/pages/*.test.cjs frontend/src/App.tsx
git commit -m "feat: add oidc login entry"
```

## Task 7: Identity Providers Frontend Management Page

**Files:**
- Create: `frontend/src/pages/IdentityProvidersPage.tsx`
- Create: `frontend/src/pages/identity-providers-page.test.cjs`
- Modify: `frontend/src/app-shell-config.ts`
- Modify: `frontend/src/app-shell-config.test.mjs`
- Modify: `frontend/src/App.tsx`
- Modify: `frontend/src/styles/theme.css` only if page needs small layout classes.
- Modify: `package.json`

- [ ] **Step 1: Write failing page test**

Create `frontend/src/pages/identity-providers-page.test.cjs`.

Assert page includes:

- “身份提供商”
- “新建 OIDC”
- “Issuer URL”
- “Client ID”
- “Client Secret”
- “Redirect URI”
- “读取 Discovery”
- “测试连接”
- “角色映射”
- `apiClient.identityProviders`
- `apiClient.createIdentityProvider`
- `apiClient.updateIdentityProvider`
- `apiClient.testIdentityProviderConnection`

- [ ] **Step 2: Run failing page test**

Run: `node --test frontend/src/pages/identity-providers-page.test.cjs`

Expected: FAIL.

- [ ] **Step 3: Implement page**

Page sections:

1. Metric/header summary:
   - total providers
   - enabled providers
   - latest test status
2. Provider table:
   - name
   - type
   - enabled
   - login label
   - default role
   - last test status
   - operations
3. OIDC drawer/modal:
   - basic info
   - OIDC config
   - claim mapping
   - client secret input with “leave blank to keep existing”
   - readonly redirect URI
4. Mapping editor:
   - mapping type
   - source key
   - match type
   - match value
   - role
   - priority
   - enabled

Design constraints:

- Use current square enterprise style.
- No nested cards.
- Use table fixed operation column.
- Long URLs use ellipsis + tooltip.

- [ ] **Step 4: Wire menu and route**

Route:

```text
#/system/identity-providers
```

Menu:

```text
系统管理
  身份提供商
  企业账号
  用户管理
  角色管理
```

Keep `企业账号` for existing LDAP page during transition.

- [ ] **Step 5: Add tests to root package test command**

Modify `package.json` root test script to include:

```text
frontend/src/pages/identity-providers-page.test.cjs
frontend/src/api/identity-client.test.cjs
frontend/src/pages/auth-callback-page.test.cjs
```

- [ ] **Step 6: Run frontend tests**

Run:

```bash
node --test frontend/src/pages/identity-providers-page.test.cjs frontend/src/app-shell-config.test.mjs frontend/frontend-architecture.test.cjs
```

Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add frontend/src/pages/IdentityProvidersPage.tsx frontend/src/pages/identity-providers-page.test.cjs frontend/src/app-shell-config.ts frontend/src/App.tsx frontend/src/styles/theme.css package.json
git commit -m "feat: add identity provider management page"
```

## Task 8: Backend/Frontend Contract And End-To-End Smoke Path

**Files:**
- Modify as needed from previous tasks.
- Add focused integration/smoke docs if useful: `docs/runbooks/identity-provider-oidc-smoke-test.md`

- [ ] **Step 1: Write static acceptance test**

Add to `scripts/acceptance.static.test.cjs`:

- OIDC provider APIs exist in API client.
- Route `#/system/identity-providers` is wired.
- Public auth callback route is wired.
- Backend route permission includes identity provider management routes.

- [ ] **Step 2: Run static acceptance test and verify failure**

Run: `node --test scripts/acceptance.static.test.cjs`

Expected: FAIL before wiring is complete.

- [ ] **Step 3: Add OIDC smoke runbook**

Create `docs/runbooks/identity-provider-oidc-smoke-test.md`.

Include:

- Required Public Base URL.
- Example Keycloak/Team AI-style OIDC fields.
- Redirect URI copy step.
- Role mapping setup.
- Login test.
- Failure checklist for callback URL, client secret, issuer, group claim.

- [ ] **Step 4: Run backend tests**

Run:

```bash
go test ./internal/server/identity ./internal/server/iam ./internal/server/directory ./internal/server/app -count=1
```

Expected: PASS.

- [ ] **Step 5: Run frontend tests**

Run:

```bash
node --test frontend/src/api/identity-client.test.cjs frontend/src/pages/auth-page-error.test.cjs frontend/src/pages/auth-callback-page.test.cjs frontend/src/pages/identity-providers-page.test.cjs frontend/src/app-shell-config.test.mjs frontend/frontend-architecture.test.cjs
```

Expected: PASS.

- [ ] **Step 6: Run full project static tests**

Run: `npm test`

Expected: PASS.

- [ ] **Step 7: Build frontend**

Run: `npm run build --prefix frontend`

Expected: PASS. Vite chunk-size warnings are acceptable if no errors occur.

- [ ] **Step 8: Optional local server smoke**

Run: `npm run dev:background`

Then verify:

```powershell
Invoke-WebRequest -Uri 'http://localhost:63382/api/v1/auth/login-options' -UseBasicParsing -TimeoutSec 8
```

Expected:

- HTTP 200.
- JSON includes `local_enabled`.
- JSON includes `providers` array, possibly empty.

- [ ] **Step 9: Commit**

```bash
git add scripts/acceptance.static.test.cjs docs/runbooks/identity-provider-oidc-smoke-test.md
git commit -m "test: add oidc identity provider acceptance checks"
```

## Task 9: Migration Compatibility With Existing LDAP/AD

**Files:**
- Modify: `internal/server/directory/handlers.go`
- Modify: `internal/server/iam/handlers.go`
- Modify: `frontend/src/pages/DirectorySettingsPage.tsx`
- Modify: `frontend/src/pages/directory-settings-page.test.cjs`

- [ ] **Step 1: Write compatibility tests**

Add tests asserting:

- Existing `GET /api/v1/auth/login-options` still returns `ldap_enabled` and `ldap_label`.
- New `providers` array can coexist with old LDAP fields.
- Existing LDAP login still calls `/api/v1/auth/ldap-login`.
- Existing Directory Settings page still renders.

- [ ] **Step 2: Run compatibility tests**

Run:

```bash
go test ./internal/server/directory ./internal/server/iam -count=1
node --test frontend/src/pages/directory-settings-page.test.cjs frontend/src/pages/auth-page-error.test.cjs
```

Expected: PASS.

- [ ] **Step 3: Keep LDAP implementation as adapter**

Do not migrate LDAP tables or delete LDAP routes in Phase 1.

Only adjust login options response to include a normalized provider-like entry if needed:

```json
{
  "id": "ldap-default",
  "type": "ldap",
  "label": "企业账号",
  "login_mode": "password"
}
```

But keep existing `ldap_enabled` for backward compatibility.

- [ ] **Step 4: Commit**

```bash
git add internal/server/directory internal/server/iam frontend/src/pages/DirectorySettingsPage.tsx frontend/src/pages/directory-settings-page.test.cjs
git commit -m "fix: keep ldap login compatible with idp options"
```

## Final Verification Checklist

- [ ] `npm run sqlc:generate`
- [ ] `go test ./internal/server/identity ./internal/server/iam ./internal/server/directory ./internal/server/app -count=1`
- [ ] `npm test`
- [ ] `npm run build --prefix frontend`
- [ ] `git diff --check`
- [ ] Manual smoke: login options endpoint returns `providers`.
- [ ] Manual smoke: identity provider page opens for admin.
- [ ] Manual smoke: OIDC redirect URL generation works with a test provider.
- [ ] Manual smoke: local admin login still works.
- [ ] Manual smoke: LDAP login page path still visible when LDAP is enabled.

## Implementation Order

Recommended order:

1. Task 1 database schema.
2. Task 2 permissions and menu contract.
3. Task 3 store/mapping foundation.
4. Task 4 OIDC service.
5. Task 5 handlers and app wiring.
6. Task 6 login UI flow.
7. Task 7 management page.
8. Task 9 LDAP compatibility.
9. Task 8 final smoke and acceptance.

Task 8 is listed before Task 9 in detailed sections because it defines the full smoke path, but execute LDAP compatibility before final full verification.

## Risks To Watch During Implementation

- Do not store external tokens, client secret, user password, or SAML/OIDC assertion text in logs or audit details.
- Do not put platform access token in URL during OIDC callback.
- Do not allow external IdP to overwrite local `admin`.
- Do not remove existing LDAP/AD APIs in Phase 1.
- Do not grant identity provider management permissions to non-admin built-in roles by default.
- Do not hand-roll ID Token signature validation; use the OIDC library.
- Keep `source + external_id` stable for shadow users, or repeated logins will create duplicate users.

## Execution Handoff

Plan complete when this document is saved and reviewed locally. User preference in this thread is mainline execution without subagents, so implementation should use `superpowers:executing-plans` in this same session unless the user explicitly asks for subagent-driven work.
