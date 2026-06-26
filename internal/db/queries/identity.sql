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
