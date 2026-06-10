-- +goose Up
-- +goose NO TRANSACTION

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

-- +goose Down
DROP INDEX IF EXISTS idx_directory_role_mappings_priority;
DROP TABLE IF EXISTS directory_role_mappings;
DROP TABLE IF EXISTS directory_settings;
DROP INDEX IF EXISTS idx_users_source_external_dn;
DROP INDEX IF EXISTS idx_users_source_external_id;
