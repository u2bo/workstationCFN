-- name: CreateAuditEvent :exec
INSERT INTO audit_events (
  id, event_time, request_id, actor_user_id, actor_username, actor_display_name, actor_role_code,
  client_type, client_name, user_agent, ip_address, module, action, object_type, object_id,
  object_name, result, failure_reason, change_summary_json, metadata_json, created_at
) VALUES (
  ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
);

-- name: GetAuditEvent :one
SELECT id, event_time, request_id, actor_user_id, actor_username, actor_display_name, actor_role_code,
       client_type, client_name, user_agent, ip_address, module, action, object_type, object_id,
       object_name, result, failure_reason, change_summary_json, metadata_json, created_at
FROM audit_events
WHERE id = ?;

-- name: ListRecentAuditEvents :many
SELECT id, event_time, request_id, actor_user_id, actor_username, actor_display_name, actor_role_code,
       client_type, client_name, user_agent, ip_address, module, action, object_type, object_id,
       object_name, result, failure_reason, change_summary_json, metadata_json, created_at
FROM audit_events
ORDER BY event_time DESC
LIMIT ? OFFSET ?;

-- name: CountAuditEvents :one
SELECT COUNT(*)
FROM audit_events;
