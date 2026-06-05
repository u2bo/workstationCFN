-- name: GetPlatformSetting :one
SELECT key, value_json, updated_by, created_at, updated_at
FROM platform_settings
WHERE key = ?;

-- name: UpsertPlatformSetting :exec
INSERT INTO platform_settings (key, value_json, updated_by, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(key) DO UPDATE SET
  value_json = excluded.value_json,
  updated_by = excluded.updated_by,
  updated_at = excluded.updated_at;
