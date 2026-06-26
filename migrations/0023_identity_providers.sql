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
