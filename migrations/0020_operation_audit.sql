CREATE TABLE IF NOT EXISTS audit_events (
  id TEXT PRIMARY KEY,
  event_time INTEGER NOT NULL,
  request_id TEXT,
  actor_user_id TEXT,
  actor_username TEXT,
  actor_display_name TEXT,
  actor_role_code TEXT,
  client_type TEXT NOT NULL,
  client_name TEXT NOT NULL,
  user_agent TEXT,
  ip_address TEXT,
  module TEXT NOT NULL,
  action TEXT NOT NULL,
  object_type TEXT NOT NULL,
  object_id TEXT,
  object_name TEXT,
  result TEXT NOT NULL,
  failure_reason TEXT,
  change_summary_json TEXT NOT NULL DEFAULT '{}',
  metadata_json TEXT NOT NULL DEFAULT '{}',
  created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_events_time
  ON audit_events(event_time DESC);

CREATE INDEX IF NOT EXISTS idx_audit_events_actor_time
  ON audit_events(actor_user_id, event_time DESC);

CREATE INDEX IF NOT EXISTS idx_audit_events_module_action_time
  ON audit_events(module, action, event_time DESC);

CREATE INDEX IF NOT EXISTS idx_audit_events_object_time
  ON audit_events(object_type, object_id, event_time DESC);

CREATE INDEX IF NOT EXISTS idx_audit_events_result_time
  ON audit_events(result, event_time DESC);

CREATE INDEX IF NOT EXISTS idx_audit_events_client_time
  ON audit_events(client_type, event_time DESC);
