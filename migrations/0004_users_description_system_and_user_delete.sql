-- +goose Up
-- +goose NO TRANSACTION

ALTER TABLE users ADD COLUMN description TEXT;
ALTER TABLE users ADD COLUMN is_system INTEGER NOT NULL DEFAULT 0;

UPDATE users
SET is_system = CASE
  WHEN id = (
    SELECT id
    FROM users
    WHERE role_id = 'role_admin' OR role = 'admin'
    ORDER BY created_at ASC
    LIMIT 1
  ) THEN 1
  ELSE 0
END;

CREATE INDEX IF NOT EXISTS idx_users_is_system ON users(is_system);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_single_system_admin ON users(is_system) WHERE is_system = 1;

-- +goose Down
DROP INDEX IF EXISTS idx_users_single_system_admin;
DROP INDEX IF EXISTS idx_users_is_system;
