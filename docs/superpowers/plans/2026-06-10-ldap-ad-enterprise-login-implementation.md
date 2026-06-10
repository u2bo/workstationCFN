# LDAP/AD Enterprise Login Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. User has requested no subagents for this project thread, so do not use subagent-driven development unless the user later changes that instruction. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add LDAP/AD enterprise directory login while keeping local account login as a recovery path and preserving the existing JWT + refresh token + RBAC model.

**Architecture:** Add a focused `internal/server/directory` module that owns LDAP/AD configuration, role mapping, LDAP authentication, and shadow-user provisioning. IAM remains the only module that creates platform sessions and verifies permissions. Frontend adds a login-method switch and a system-management page for enterprise account configuration.

**Tech Stack:** Go, SQLite, sqlc, goose migrations, `github.com/go-ldap/ldap/v3`, React, Ant Design, TanStack Query, Node test runner.

---

## Scope Notes

This plan implements the P0 scope from `docs/superpowers/specs/2026-06-10-ldap-ad-enterprise-login-design.md`.

Implementation refinement from the spec:

- Add a public `GET /api/v1/auth/login-options` endpoint so the login page can know whether enterprise login is enabled without requiring an access token.
- Keep `POST /api/v1/auth/ldap-login` public, same as local login.
- Keep all management APIs under authenticated RBAC.

This plan intentionally does not implement:

- SAML/OIDC SSO.
- Multi-directory sources.
- Scheduled full LDAP sync.
- Nested group recursion.
- Production KMS/Vault integration.

## Existing Boundaries To Respect

- IAM code lives in `internal/server/iam`.
- App runtime wiring lives in `internal/server/app` and `cmd/workstation-server/*_adapter.go`.
- DB queries live in `internal/db/queries/*.sql`, generated code in `internal/db/*.sql.go`.
- Migrations live in `migrations`.
- Frontend API client lives in `frontend/src/api/client.ts`.
- Frontend route/menu configuration lives in `frontend/src/app-shell-config.ts` and `frontend/src/App.tsx`.
- User and role pages live in `frontend/src/pages/UsersPage.tsx` and `frontend/src/pages/RolesPage.tsx`.

## Files To Create

- `migrations/0022_directory_ldap.sql`
- `internal/db/queries/directory.sql`
- `internal/server/directory/models.go`
- `internal/server/directory/filter.go`
- `internal/server/directory/filter_test.go`
- `internal/server/directory/secret.go`
- `internal/server/directory/secret_test.go`
- `internal/server/directory/store.go`
- `internal/server/directory/store_test.go`
- `internal/server/directory/ldap_client.go`
- `internal/server/directory/fake_ldap_test.go`
- `internal/server/directory/auth_service.go`
- `internal/server/directory/auth_service_test.go`
- `internal/server/directory/handlers.go`
- `internal/server/directory/handlers_test.go`
- `cmd/workstation-server/directory_adapter.go`
- `frontend/src/pages/DirectorySettingsPage.tsx`
- `frontend/src/pages/directory-settings-page.test.cjs`

## Files To Modify

- `go.mod`
- `go.sum`
- `internal/db/queries/auth.sql`
- `internal/server/iam/codes.go`
- `internal/server/iam/builtin_roles.go`
- `internal/server/iam/permissions.go`
- `internal/server/iam/route_permissions.go`
- `internal/server/iam/user_handlers.go`
- `internal/server/iam/user_handler_helpers.go`
- `internal/server/iam/handlers.go`
- `internal/server/iam/handlers_test.go`
- `internal/server/app/auth_runtime.go`
- `internal/server/app/config.go`
- `cmd/workstation-server/app_factory.go`
- `cmd/workstation-server/app_state.go`
- `cmd/workstation-server/routes_adapter.go`
- `cmd/workstation-server/permissions.go`
- `frontend/src/types.ts`
- `frontend/src/api/client.ts`
- `frontend/src/pages/AuthPage.tsx`
- `frontend/src/pages/auth-page-error.test.cjs`
- `frontend/src/pages/UsersPage.tsx`
- `frontend/src/app-shell-config.ts`
- `frontend/src/app-shell-config.test.mjs`
- `frontend/src/App.tsx`
- `package.json` only if a new focused frontend test is added to the global `npm test` command.

## Task 1: Database Schema And sqlc Queries

**Files:**
- Create: `migrations/0022_directory_ldap.sql`
- Create: `internal/db/queries/directory.sql`
- Modify: `internal/db/queries/auth.sql`
- Generated after sqlc: `internal/db/directory.sql.go`, `internal/db/auth.sql.go`, `internal/db/models.go`, `internal/db/querier.go`

- [ ] **Step 1: Write migration**

Create `migrations/0022_directory_ldap.sql`.

Required schema:

```sql
ALTER TABLE users ADD COLUMN source TEXT NOT NULL DEFAULT 'local';
ALTER TABLE users ADD COLUMN external_id TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN external_dn TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN external_username TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN email TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN last_directory_login_at INTEGER NOT NULL DEFAULT 0;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_source_external_id
ON users(source, external_id)
WHERE external_id != '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_source_external_dn
ON users(source, external_dn)
WHERE external_dn != '';

CREATE TABLE IF NOT EXISTS directory_settings (
  id TEXT PRIMARY KEY,
  enabled INTEGER NOT NULL DEFAULT 0,
  login_label TEXT NOT NULL DEFAULT '企业账号登录',
  default_login_method TEXT NOT NULL DEFAULT 'local',
  server_url TEXT NOT NULL DEFAULT '',
  start_tls_enabled INTEGER NOT NULL DEFAULT 0,
  tls_skip_verify INTEGER NOT NULL DEFAULT 0,
  bind_dn TEXT NOT NULL DEFAULT '',
  bind_password_secret TEXT NOT NULL DEFAULT '',
  user_base_dn TEXT NOT NULL DEFAULT '',
  user_filter TEXT NOT NULL DEFAULT '(&(objectClass=user)(sAMAccountName={username}))',
  username_attribute TEXT NOT NULL DEFAULT 'sAMAccountName',
  display_name_attribute TEXT NOT NULL DEFAULT 'displayName',
  email_attribute TEXT NOT NULL DEFAULT 'mail',
  group_base_dn TEXT NOT NULL DEFAULT '',
  group_filter TEXT NOT NULL DEFAULT '(&(objectClass=group)(member={user_dn}))',
  group_name_attribute TEXT NOT NULL DEFAULT 'cn',
  group_member_attribute TEXT NOT NULL DEFAULT 'member',
  default_role_id TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  CHECK (default_login_method IN ('local', 'ldap'))
);

INSERT INTO directory_settings (id, created_at, updated_at)
SELECT 'default', 0, 0
WHERE NOT EXISTS (SELECT 1 FROM directory_settings WHERE id = 'default');

CREATE TABLE IF NOT EXISTS directory_role_mappings (
  id TEXT PRIMARY KEY,
  group_match_type TEXT NOT NULL,
  group_value TEXT NOT NULL,
  role_id TEXT NOT NULL,
  priority INTEGER NOT NULL DEFAULT 100,
  enabled INTEGER NOT NULL DEFAULT 1,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  UNIQUE(group_match_type, group_value),
  CHECK (group_match_type IN ('dn', 'name')),
  FOREIGN KEY(role_id) REFERENCES roles(id)
);

CREATE INDEX IF NOT EXISTS idx_directory_role_mappings_priority
ON directory_role_mappings(enabled, priority);
```

- [ ] **Step 2: Write sqlc queries**

Create `internal/db/queries/directory.sql` with:

```sql
-- name: GetDirectorySettings :one
SELECT * FROM directory_settings WHERE id = 'default';

-- name: UpsertDirectorySettings :exec
INSERT INTO directory_settings (
  id, enabled, login_label, default_login_method, server_url, start_tls_enabled,
  tls_skip_verify, bind_dn, bind_password_secret, user_base_dn, user_filter,
  username_attribute, display_name_attribute, email_attribute, group_base_dn,
  group_filter, group_name_attribute, group_member_attribute, default_role_id,
  created_at, updated_at
) VALUES (
  'default', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
)
ON CONFLICT(id) DO UPDATE SET
  enabled = excluded.enabled,
  login_label = excluded.login_label,
  default_login_method = excluded.default_login_method,
  server_url = excluded.server_url,
  start_tls_enabled = excluded.start_tls_enabled,
  tls_skip_verify = excluded.tls_skip_verify,
  bind_dn = excluded.bind_dn,
  bind_password_secret = excluded.bind_password_secret,
  user_base_dn = excluded.user_base_dn,
  user_filter = excluded.user_filter,
  username_attribute = excluded.username_attribute,
  display_name_attribute = excluded.display_name_attribute,
  email_attribute = excluded.email_attribute,
  group_base_dn = excluded.group_base_dn,
  group_filter = excluded.group_filter,
  group_name_attribute = excluded.group_name_attribute,
  group_member_attribute = excluded.group_member_attribute,
  default_role_id = excluded.default_role_id,
  updated_at = excluded.updated_at;

-- name: ListDirectoryRoleMappings :many
SELECT * FROM directory_role_mappings
ORDER BY priority ASC, created_at ASC;

-- name: ListEnabledDirectoryRoleMappings :many
SELECT * FROM directory_role_mappings
WHERE enabled = 1
ORDER BY priority ASC, created_at ASC;

-- name: GetDirectoryRoleMapping :one
SELECT * FROM directory_role_mappings WHERE id = ?;

-- name: CreateDirectoryRoleMapping :exec
INSERT INTO directory_role_mappings (
  id, group_match_type, group_value, role_id, priority, enabled, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateDirectoryRoleMapping :exec
UPDATE directory_role_mappings
SET group_match_type = ?, group_value = ?, role_id = ?, priority = ?, enabled = ?, updated_at = ?
WHERE id = ?;

-- name: DeleteDirectoryRoleMapping :exec
DELETE FROM directory_role_mappings WHERE id = ?;
```

- [ ] **Step 3: Extend auth queries for shadow users**

Modify `internal/db/queries/auth.sql`:

- Include `users.source`, `users.external_id`, `users.external_dn`, `users.external_username`, `users.email`, `users.last_directory_login_at` in `GetUserByUsername`.
- Add `GetUserByExternalIdentity`.
- Add `CreateDirectoryUser`.
- Add `UpdateDirectoryUserFromLogin`.

Skeleton:

```sql
-- name: GetUserByExternalIdentity :one
SELECT
  users.id,
  users.username,
  users.password_hash,
  users.role,
  users.display_name,
  users.description,
  users.role_id,
  users.is_system,
  users.status,
  users.token_version,
  users.password_changed_at,
  users.created_at,
  users.updated_at,
  users.last_login_at,
  users.source,
  users.external_id,
  users.external_dn,
  users.external_username,
  users.email,
  users.last_directory_login_at,
  roles.code AS role_code,
  roles.permission_version AS role_permission_version,
  roles.status AS role_status
FROM users
LEFT JOIN roles ON roles.id = users.role_id
WHERE users.source = 'ldap'
  AND users.external_id = ?;
```

- [ ] **Step 4: Run sqlc**

Run:

```powershell
npm run sqlc:generate
```

Expected: command exits 0 and generated Go files update.

- [ ] **Step 5: Run DB-focused tests**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./internal/db ./internal/server/iam -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 6: Commit**

```powershell
git add migrations/0022_directory_ldap.sql internal/db/queries/directory.sql internal/db/queries/auth.sql internal/db/*.go
git commit -m "feat: add directory login database schema"
```

## Task 2: IAM Permissions And Local Login Guard

**Files:**
- Modify: `internal/server/iam/codes.go`
- Modify: `internal/server/iam/builtin_roles.go`
- Modify: `internal/server/iam/permissions.go`
- Modify: `internal/server/iam/route_permissions.go`
- Modify: `internal/server/iam/handlers.go`
- Modify: `internal/server/iam/handlers_test.go`
- Modify: `internal/server/iam/user_handlers.go`
- Modify: `internal/server/iam/user_handler_helpers.go`

- [ ] **Step 1: Add failing tests for local login rejecting LDAP users**

Add tests in `internal/server/iam/handlers_test.go`:

```go
func TestLocalLoginRejectsDirectoryUser(t *testing.T) {
    // create user with source='ldap' and a password_hash placeholder
    // POST /api/v1/auth/login with matching username/password
    // expect 401 and no refresh cookie
}
```

Expected failure before implementation: login succeeds or source field is unavailable.

- [ ] **Step 2: Add directory permissions**

Add constants:

```go
const (
    PermissionDirectoryView   = "directory:view"
    PermissionDirectoryManage = "directory:manage"
    PermissionDirectoryTest   = "directory:test"
)
```

Add all three to `PermissionCatalog()` and admin role only.

- [ ] **Step 3: Register route permissions**

Add route permission mappings:

```go
"/api/v1/directory/settings":       PermissionDirectoryView or PermissionDirectoryManage by method
"/api/v1/directory/role-mappings":  PermissionDirectoryView or PermissionDirectoryManage by method
"/api/v1/directory/test-connection": PermissionDirectoryTest
"/api/v1/directory/test-login":      PermissionDirectoryTest
```

If the current route permission helper is path-only, add method-aware handling only inside that helper, not inside each handler.

- [ ] **Step 4: Guard local login**

In `handleLogin`, after loading the user row, reject `row.Source != "local"` with the same user-facing error as invalid credentials:

```go
if row.Source != "" && row.Source != "local" {
    record login failure with reason "directory user cannot use local login"
    return 401 UNAUTHORIZED "invalid username or password"
}
```

Do not reveal to the user that the account exists as an LDAP user.

- [ ] **Step 5: Guard local password reset**

In user reset-password handler, reject LDAP users:

```go
if user.Source == "ldap" {
    return 409 DIRECTORY_USER_PASSWORD_MANAGED_EXTERNALLY
}
```

Also hide or reject password reset for LDAP users in helper-level validation.

- [ ] **Step 6: Run IAM tests**

Run:

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./internal/server/iam -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 7: Commit**

```powershell
git add internal/server/iam
git commit -m "feat: add directory permissions and local login guard"
```

## Task 3: Directory Store, Secrets, And Validation

**Files:**
- Create: `internal/server/directory/models.go`
- Create: `internal/server/directory/secret.go`
- Create: `internal/server/directory/secret_test.go`
- Create: `internal/server/directory/store.go`
- Create: `internal/server/directory/store_test.go`
- Modify: `internal/server/app/auth_runtime.go`
- Modify: `internal/server/app/config.go`
- Modify: `cmd/workstation-server/app_factory.go`

- [ ] **Step 1: Write tests for secret handling**

In `secret_test.go`, assert:

- Encoding then decoding returns original bind password.
- Empty password remains empty.
- Decoding malformed secret returns an error.
- Encoded output does not contain the plaintext password.

- [ ] **Step 2: Implement minimal secret codec**

Create a small `SecretCodec` interface:

```go
type SecretCodec interface {
    Encode(plain string) (string, error)
    Decode(secret string) (string, error)
}
```

P0 implementation:

- Derive a 32-byte key from `WORKSTATION_DIRECTORY_SECRET` using SHA-256.
- Use AES-GCM.
- Store as `v1:<base64 nonce+ciphertext>`.

Do not log plaintext or encoded secrets in handlers.

- [ ] **Step 3: Write store tests**

In `store_test.go`, cover:

- Default settings row can be read.
- Saving settings stores an encoded bind secret.
- Reading settings returns a masked response and can decode internally.
- Role mappings list by priority.
- Duplicate group mapping returns conflict.

- [ ] **Step 4: Implement models and store**

Model types:

```go
type Settings struct {
    Enabled bool
    LoginLabel string
    DefaultLoginMethod string
    ServerURL string
    StartTLSEnabled bool
    TLSSkipVerify bool
    BindDN string
    BindPassword string
    UserBaseDN string
    UserFilter string
    UsernameAttribute string
    DisplayNameAttribute string
    EmailAttribute string
    GroupBaseDN string
    GroupFilter string
    GroupNameAttribute string
    GroupMemberAttribute string
    DefaultRoleID string
}

type RoleMapping struct {
    ID string
    GroupMatchType string
    GroupValue string
    RoleID string
    Priority int64
    Enabled bool
}
```

Validation rules:

- `DefaultLoginMethod` must be `local` or `ldap`.
- If `Enabled`, require `ServerURL`, `BindDN`, `UserBaseDN`, `UserFilter`.
- `GroupMatchType` must be `dn` or `name`.
- `Priority` must be positive.
- `RoleID` must reference an active role when creating/updating mapping.

- [ ] **Step 5: Wire directory secret into runtime**

Add a dedicated directory encryption secret instead of reusing the JWT secret.

Configuration:

```text
WORKSTATION_DIRECTORY_SECRET
```

Rules:

- Production deployments should set `WORKSTATION_DIRECTORY_SECRET`.
- Development may fallback to a deterministic dev secret, matching the current local-dev posture for JWT.
- Rotating JWT secret must not make existing LDAP bind password secrets unreadable.
- Keep the secret isolated behind `directory.SecretCodec` so it can later switch to KMS/Vault without touching handlers.

- [ ] **Step 6: Run tests**

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./internal/server/directory -run 'Secret|Store' -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 7: Commit**

```powershell
git add internal/server/directory internal/server/app/auth_runtime.go cmd/workstation-server/app_factory.go
git commit -m "feat: add directory settings store"
```

## Task 4: LDAP Client Adapter And Authentication Service

**Files:**
- Modify: `go.mod`
- Modify: `go.sum`
- Create: `internal/server/directory/filter.go`
- Create: `internal/server/directory/filter_test.go`
- Create: `internal/server/directory/ldap_client.go`
- Create: `internal/server/directory/fake_ldap_test.go`
- Create: `internal/server/directory/auth_service.go`
- Create: `internal/server/directory/auth_service_test.go`

- [ ] **Step 1: Add LDAP dependency**

Run:

```powershell
powershell -ExecutionPolicy Bypass -Command "D:\AppGallery\Software\go\bin\go.exe get github.com/go-ldap/ldap/v3"
```

Expected: `go.mod` and `go.sum` update.

- [ ] **Step 2: Test LDAP filter escaping**

In `filter_test.go`, assert:

```go
EscapeFilterValue(`a*b(c)\`+"\x00") == `a\2ab\28c\29\5c\00`
```

Also test replacement for `{username}` and `{user_dn}` refuses unknown placeholders.

- [ ] **Step 3: Implement filter helpers**

Functions:

```go
func EscapeFilterValue(value string) string
func ApplyFilterTemplate(template string, values map[string]string) (string, error)
```

Rules:

- Escape all external input.
- Require all placeholders in template to exist in `values`.
- Do not silently leave `{username}` unreplaced.

- [ ] **Step 4: Define LDAP client interface**

In `ldap_client.go`:

```go
type Client interface {
    SearchUser(ctx context.Context, settings Settings, username string) (UserEntry, error)
    AuthenticateUser(ctx context.Context, settings Settings, userDN string, password string) error
    ListGroups(ctx context.Context, settings Settings, userDN string) ([]GroupEntry, error)
    TestConnection(ctx context.Context, settings Settings) error
}
```

Use `go-ldap/ldap/v3` only in the production implementation. Tests should use a fake client.

- [ ] **Step 5: Write auth service tests**

In `auth_service_test.go`, cover:

- LDAP disabled returns unavailable.
- User search zero result fails.
- User search multiple result fails.
- User password bind failure fails.
- Group mapping selects the lowest priority matching role.
- No group mapping uses default role.
- No mapping and no default role fails.
- Disabled shadow user fails.
- Disabled mapped role fails.
- Successful login creates a shadow user and returns user ID.
- Subsequent login updates display name, email, DN, groups, role and last directory login time.

- [ ] **Step 6: Implement auth service**

Core method:

```go
func (s AuthService) Authenticate(ctx context.Context, req LoginRequest) (LoginResult, error)
```

Responsibilities:

- Load settings and mappings.
- Search user.
- Bind as user.
- Load groups.
- Resolve role.
- Create or update shadow user.
- Return platform user ID and audit metadata.

Do not create JWT sessions here. Session creation remains IAM's responsibility.

- [ ] **Step 7: Run directory auth tests**

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./internal/server/directory -run 'Filter|AuthService' -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 8: Commit**

```powershell
git add go.mod go.sum internal/server/directory
git commit -m "feat: add LDAP authentication service"
```

## Task 5: Directory HTTP Handlers And Route Wiring

**Files:**
- Create: `internal/server/directory/handlers.go`
- Create: `internal/server/directory/handlers_test.go`
- Create: `cmd/workstation-server/directory_adapter.go`
- Modify: `cmd/workstation-server/app_state.go`
- Modify: `cmd/workstation-server/routes_adapter.go`
- Modify: `cmd/workstation-server/permissions.go`
- Modify: `internal/server/iam/handlers.go`

- [ ] **Step 1: Write handler tests**

Tests:

- `GET /api/v1/auth/login-options` is public and returns `{local_enabled:true, ldap_enabled:false}` by default.
- `POST /api/v1/auth/ldap-login` is public and returns 401 on invalid credentials.
- Successful LDAP login sets refresh cookie and returns access token.
- `GET /api/v1/directory/settings` requires `directory:view`.
- `PUT /api/v1/directory/settings` requires `directory:manage`.
- `POST /api/v1/directory/test-connection` does not expose bind password.
- `POST /api/v1/directory/test-login` does not create refresh session.
- Role mapping CRUD requires `directory:manage`.

- [ ] **Step 2: Implement handlers**

Use response envelope conventions already used in existing handlers.

Public endpoints:

```text
GET  /api/v1/auth/login-options
POST /api/v1/auth/ldap-login
```

Protected endpoints:

```text
GET    /api/v1/directory/settings
PUT    /api/v1/directory/settings
POST   /api/v1/directory/test-connection
POST   /api/v1/directory/test-login
GET    /api/v1/directory/role-mappings
POST   /api/v1/directory/role-mappings
PATCH  /api/v1/directory/role-mappings/:id
DELETE /api/v1/directory/role-mappings/:id
```

The LDAP login handler should:

1. Call `directory.AuthService.Authenticate`.
2. Call existing IAM `AuthService.CreateSession`.
3. Set refresh cookie using existing cookie helper.
4. Write audit event with `source=ldap`.
5. Return the same auth response shape as local login.

- [ ] **Step 3: Wire routes**

Create `cmd/workstation-server/directory_adapter.go` to instantiate directory handlers from `app`.

Modify `controlPlaneHandler` to include directory route bindings in `serverapp.BuildControlPlaneHandler`.

Do not add directory logic into unrelated adapter files.

- [ ] **Step 4: Run route tests**

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./cmd/workstation-server ./internal/server/directory -run 'Directory|LoginOptions|LDAP' -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 5: Commit**

```powershell
git add internal/server/directory cmd/workstation-server internal/server/iam/handlers.go
git commit -m "feat: expose directory login APIs"
```

## Task 6: Audit Integration

**Files:**
- Modify: `internal/server/iam/audit_helpers.go`
- Modify: `internal/server/iam/audit_handlers_test.go`
- Modify: `internal/server/directory/handlers.go`
- Modify: `internal/server/directory/handlers_test.go`
- Modify: `frontend/src/pages/AuditEventsPage.tsx` only if extra filters are added.

- [ ] **Step 1: Add audit tests**

Cover:

- LDAP login success audit event includes `source=ldap`, `client_ip`, `user_agent`, `user_dn`, `groups`, `mapped_role_id`.
- LDAP login failure audit event includes safe failure reason but no password.
- Directory setting update audit event redacts bind password.
- Role mapping update/delete audit events include group value and role ID.

- [ ] **Step 2: Implement audit metadata**

Use existing shared audit recorder. Metadata keys:

```go
map[string]any{
    "source": "ldap",
    "client_ip": clientIP,
    "user_agent": userAgent,
    "user_dn": userDN,
    "groups": groupNames,
    "mapped_role_id": roleID,
}
```

Never include:

- Login password.
- Bind password.
- Refresh token.
- JWT.

- [ ] **Step 3: Run audit tests**

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./internal/server/directory ./internal/server/iam -run 'Audit|LDAP' -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 4: Commit**

```powershell
git add internal/server/directory internal/server/iam
git commit -m "feat: audit directory login operations"
```

## Task 7: Frontend Types And API Client

**Files:**
- Modify: `frontend/src/types.ts`
- Modify: `frontend/src/api/client.ts`

- [ ] **Step 1: Add frontend types**

Add types:

```ts
export interface LoginOptions {
  local_enabled: boolean;
  ldap_enabled: boolean;
  ldap_label: string;
  default_login_method: "local" | "ldap";
}

export interface DirectorySettings {
  enabled: boolean;
  login_label: string;
  default_login_method: "local" | "ldap";
  server_url: string;
  start_tls_enabled: boolean;
  tls_skip_verify: boolean;
  bind_dn: string;
  bind_password_set: boolean;
  user_base_dn: string;
  user_filter: string;
  username_attribute: string;
  display_name_attribute: string;
  email_attribute: string;
  group_base_dn: string;
  group_filter: string;
  group_name_attribute: string;
  group_member_attribute: string;
  default_role_id: string;
}

export interface DirectoryRoleMapping {
  id: string;
  group_match_type: "dn" | "name";
  group_value: string;
  role_id: string;
  priority: number;
  enabled: boolean;
}
```

Extend `ApiUser` / `ManagedUser`:

- `source`
- `external_dn`
- `external_username`
- `email`
- `last_directory_login_at`

- [ ] **Step 2: Add API client methods**

Add:

```ts
loginOptions: () => request<LoginOptions>("/api/v1/auth/login-options", { auth: false }),
ldapLogin: (payload: { username: string; password: string }) =>
  request<AuthResponse>("/api/v1/auth/ldap-login", { method: "POST", auth: false, body: JSON.stringify(payload) }),
directorySettings: () => request<DirectorySettings>("/api/v1/directory/settings"),
updateDirectorySettings: (payload: Partial<DirectorySettings> & { bind_password?: string }) =>
  request<DirectorySettings>("/api/v1/directory/settings", { method: "PUT", body: JSON.stringify(payload) }),
testDirectoryConnection: () => request<{ ok: boolean; message: string }>("/api/v1/directory/test-connection", { method: "POST", body: "{}" }),
testDirectoryLogin: (payload: { username: string; password: string }) =>
  request<DirectoryLoginTestResult>("/api/v1/directory/test-login", { method: "POST", body: JSON.stringify(payload) }),
directoryRoleMappings: () => request<DirectoryRoleMapping[]>("/api/v1/directory/role-mappings"),
createDirectoryRoleMapping: (...),
updateDirectoryRoleMapping: (...),
deleteDirectoryRoleMapping: (...)
```

- [ ] **Step 3: Run typecheck**

```powershell
npm run frontend:typecheck
```

Expected: PASS.

- [ ] **Step 4: Commit**

```powershell
git add frontend/src/types.ts frontend/src/api/client.ts
git commit -m "feat: add directory frontend API types"
```

## Task 8: Login Page With Local/Enterprise Switch

**Files:**
- Modify: `frontend/src/pages/AuthPage.tsx`
- Modify: `frontend/src/pages/auth-page-error.test.cjs`

- [ ] **Step 1: Add failing frontend tests**

Extend `auth-page-error.test.cjs` or create a focused login switch test:

- LDAP disabled: no enterprise login switch.
- LDAP enabled: segmented control shows local and enterprise login.
- Default login method `ldap`: enterprise form selected by default.
- Enterprise login failure shows error.
- Local setup mode never shows enterprise login.

- [ ] **Step 2: Fetch login options**

In `AuthPage` login mode:

- Use `apiClient.loginOptions()`.
- If request fails, fall back to local-only display with a visible non-blocking warning only if useful.
- Setup mode should not call login options.

- [ ] **Step 3: Render switch**

Use Ant Design `Segmented` or `Radio.Group`:

- `本地账号`
- LDAP label from API, default `企业账号`

The selected method controls which API is called:

- local -> `apiClient.login`
- ldap -> `apiClient.ldapLogin`

- [ ] **Step 4: Error messages**

Local 401:

```text
账号或密码不正确，请检查后重试。
```

LDAP 401:

```text
企业账号或密码错误，请检查后重试。
```

LDAP unavailable:

```text
企业账号登录暂不可用，请联系管理员。
```

- [ ] **Step 5: Run frontend tests**

```powershell
node --experimental-transform-types --test frontend/src/pages/auth-page-error.test.cjs
npm run frontend:typecheck
```

Expected: PASS.

- [ ] **Step 6: Commit**

```powershell
git add frontend/src/pages/AuthPage.tsx frontend/src/pages/auth-page-error.test.cjs
git commit -m "feat: add enterprise login switch"
```

## Task 9: Directory Settings Page

**Files:**
- Create: `frontend/src/pages/DirectorySettingsPage.tsx`
- Create: `frontend/src/pages/directory-settings-page.test.cjs`
- Modify: `frontend/src/app-shell-config.ts`
- Modify: `frontend/src/app-shell-config.test.mjs`
- Modify: `frontend/src/App.tsx`
- Modify: `frontend/src/utils/permissions.ts`
- Modify: `package.json` if adding test to default `npm test`

- [ ] **Step 1: Add permissions to frontend catalog**

Add:

```ts
directoryView: "directory:view",
directoryManage: "directory:manage",
directoryTest: "directory:test"
```

- [ ] **Step 2: Add menu item**

Under `系统管理`, add:

```ts
{ key: "directory-settings", icon: "directory", label: "企业账号", route: "#/system/directory" }
```

Only show when user has `directory:view`.

- [ ] **Step 3: Add route**

In `App.tsx`, import `DirectorySettingsPage` and add:

```tsx
if (hash === "#/system/directory") {
  return hasPermission(user, permissionCodes.directoryView)
    ? <DirectorySettingsPage />
    : <AccessDenied navigate={navigate} user={user} />;
}
```

- [ ] **Step 4: Implement page layout**

Use current platform style:

- Squared corners.
- Ant Design cards/forms/tables.
- Fixed table operation column.
- No marketing-style hero content.

Sections:

- Enable/default login method.
- Connection settings.
- Bind account.
- User search.
- Group search.
- Default role.
- Role mappings table.
- Test connection drawer/modal.
- Test login drawer/modal.

- [ ] **Step 5: Form validation**

Required when enabled:

- `server_url`
- `bind_dn`
- `user_base_dn`
- `user_filter`
- `group_base_dn`
- `group_filter`

Warn when:

- `tls_skip_verify` is enabled.
- LDAP enabled but no default role and no mappings.

- [ ] **Step 6: Role mappings**

Table columns:

- Match type.
- Group value with ellipsis + tooltip.
- Role.
- Priority.
- Enabled.
- Actions.

Actions:

- Create.
- Edit.
- Delete.

- [ ] **Step 7: Tests**

Cover:

- Menu includes enterprise account item for `directory:view`.
- Menu hides it without permission.
- Required validation blocks save.
- Bind password is not displayed after loading settings.
- Role mapping table renders long DN with truncation.

- [ ] **Step 8: Run frontend checks**

```powershell
node --experimental-transform-types --test frontend/src/pages/directory-settings-page.test.cjs frontend/src/app-shell-config.test.mjs
npm run frontend:typecheck
```

Expected: PASS.

- [ ] **Step 9: Commit**

```powershell
git add frontend/src/pages/DirectorySettingsPage.tsx frontend/src/pages/directory-settings-page.test.cjs frontend/src/app-shell-config.ts frontend/src/app-shell-config.test.mjs frontend/src/App.tsx frontend/src/utils/permissions.ts package.json
git commit -m "feat: add enterprise account settings page"
```

## Task 10: Users Page LDAP Shadow User Adaptation

**Files:**
- Modify: `frontend/src/pages/UsersPage.tsx`
- Add or modify: `frontend/src/pages/users-page.test.cjs` if it exists; otherwise add focused static test.
- Modify: `internal/server/iam/user_handlers.go`
- Modify: `internal/server/iam/user_handlers_test.go`

- [ ] **Step 1: Backend tests**

Cover:

- `DELETE /api/v1/users/:id` rejects LDAP shadow user or requires disabled-only lifecycle based on final handler policy.
- `POST /api/v1/users/:id/reset-password` rejects LDAP user.
- User list includes `source`, `external_username`, `email`, `last_directory_login_at`.

- [ ] **Step 2: Frontend rendering**

User table additions:

- Account source tag: `本地` / `企业目录`.
- Email column if space allows.
- Disable reset password action for LDAP users.
- In detail/edit drawer, show:
  - External username.
  - External DN.
  - Email.
  - Last directory login time.

- [ ] **Step 3: Tests**

Cover:

- LDAP user does not render reset-password action.
- LDAP source tag renders.
- Long DN is truncated with tooltip.

- [ ] **Step 4: Run checks**

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./internal/server/iam -run 'User|Directory|Password' -count=1 -timeout=60s
npm run frontend:typecheck
```

Expected: PASS.

- [ ] **Step 5: Commit**

```powershell
git add internal/server/iam frontend/src/pages/UsersPage.tsx frontend/src/pages/*users*test*
git commit -m "feat: adapt users page for directory accounts"
```

## Task 11: End-To-End Integration And Packaging Checks

**Files:**
- Modify tests only as needed.
- No production code unless failures expose real gaps.

- [ ] **Step 1: Run targeted Go tests**

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./internal/server/directory ./internal/server/iam ./cmd/workstation-server -run 'Directory|LDAP|Auth|Route|User' -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 2: Run full Go tests**

```powershell
powershell -ExecutionPolicy Bypass -File scripts/go-env.ps1 test ./... -count=1 -timeout=60s
```

Expected: PASS.

- [ ] **Step 3: Run frontend checks**

```powershell
npm run frontend:typecheck
npm test
npm run frontend:build
```

Expected:

- Typecheck passes.
- Static tests pass.
- Build exits 0. Existing Vite chunk warning is acceptable if unchanged.

- [ ] **Step 4: Smoke test manually**

Start server:

```powershell
npm run dev:background
```

Smoke requests:

```powershell
Invoke-WebRequest -UseBasicParsing http://localhost:63382/api/v1/auth/login-options
```

Expected:

- 200 response.
- `local_enabled` is true.
- LDAP disabled by default unless configured.

Manual browser checks:

- Login page still supports local admin login.
- Enterprise login switch appears only after enabling LDAP.
- System management shows 企业账号 only for admin.

- [ ] **Step 5: Commit verification-only test updates**

If any test snapshots/static tests changed:

```powershell
git add <test files>
git commit -m "test: cover directory login integration"
```

## Final Acceptance Checklist

- [ ] Local login still works.
- [ ] Local bootstrap/setup still works.
- [ ] Login page can switch local/enterprise after LDAP is enabled.
- [ ] LDAP login creates or updates a shadow user.
- [ ] LDAP users cannot use local password login.
- [ ] LDAP users cannot reset local password.
- [ ] LDAP group mapping selects a platform role.
- [ ] Default role works when no group mapping is matched.
- [ ] No default role plus no mapping blocks login.
- [ ] Shadow user disable blocks LDAP login.
- [ ] Existing JWT + refresh token flow works after LDAP login.
- [ ] Audit log records login source and client.
- [ ] Bind password is never returned to frontend.
- [ ] Local admin can still log in when LDAP config is broken.
- [ ] Full Go test suite passes.
- [ ] Frontend typecheck, tests, and build pass.

## Execution Recommendation

Because this touches authentication, RBAC, migrations, and frontend login, execute one task at a time with a commit after each task. Do not bundle frontend and backend changes in one large commit unless a task explicitly requires both.

Given the current user instruction, implementation should use mainline inline execution with checkpoints, not subagents.
