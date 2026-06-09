package observability

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestAuditRecorderStoresRedactedEventsAndListFilters(t *testing.T) {
	sqlDB := newAuditStoreTestDB(t)
	recorder := DBAuditRecorder{
		DB:        sqlDB,
		NowMillis: func(context.Context) int64 { return 2000 },
		NewID:     func(prefix string) (string, error) { return prefix + "_1", nil },
	}
	actor := AuditActorContext{
		RequestID:   "req_1",
		UserID:      "usr_1",
		Username:    "operator01",
		DisplayName: "Operator",
		RoleCode:    "operator",
		ClientType:  AuditClientWebConsole,
		UserAgent:   "Mozilla",
		IPAddress:   "10.0.0.8",
	}

	ctx := ContextWithAuditActor(context.Background(), actor)
	err := recorder.Record(ctx, AuditEventInput{
		Module:     "users",
		Action:     "create",
		ObjectType: "user",
		ObjectID:   "usr_2",
		ObjectName: "alice",
		Result:     AuditResultSuccess,
		ChangeSummary: map[string]any{
			"username": "alice",
			"password": "plain",
			"nested": map[string]any{
				"refresh_token": "secret-token",
				"status":        "active",
			},
		},
		Metadata: map[string]any{"source": "unit-test"},
	})
	if err != nil {
		t.Fatalf("record audit event: %v", err)
	}

	page, err := ListAuditEvents(context.Background(), sqlDB, AuditEventFilter{
		Module:     "users",
		Result:     AuditResultSuccess,
		ClientType: AuditClientWebConsole,
		Keyword:    "alice",
		Page:       1,
		PageSize:   10,
	})
	if err != nil {
		t.Fatalf("list audit events: %v", err)
	}
	if page.Total != 1 || len(page.Items) != 1 {
		t.Fatalf("unexpected audit page: %+v", page)
	}
	got := page.Items[0]
	if got.ID != "aud_1" || got.ClientName != "Web 控制台" || got.ActorUsername != "operator01" {
		t.Fatalf("unexpected audit item: %+v", got)
	}
	if got.ChangeSummary["password"] != "***" {
		t.Fatalf("password was not redacted in stored change summary: %+v", got.ChangeSummary)
	}
	nested := got.ChangeSummary["nested"].(map[string]any)
	if nested["refresh_token"] != "***" || nested["status"] != "active" {
		t.Fatalf("nested sensitive fields were not redacted: %+v", nested)
	}

	detail, ok, err := GetAuditEvent(context.Background(), sqlDB, "aud_1")
	if err != nil || !ok {
		t.Fatalf("get audit event ok=%v err=%v", ok, err)
	}
	if detail.Metadata["source"] != "unit-test" || detail.RequestID != "req_1" {
		t.Fatalf("unexpected audit detail: %+v", detail)
	}
}

func TestCreateAuditEventRejectsInvalidResult(t *testing.T) {
	sqlDB := newAuditStoreTestDB(t)

	_, err := CreateAuditEvent(context.Background(), sqlDB, AuditEventCreateRequest{
		NewID:     "aud_bad",
		NowMillis: 2000,
		EventInput: AuditEventInput{
			Module:     "users",
			Action:     "create",
			ObjectType: "user",
			Result:     "ok",
		},
	})
	if err == nil {
		t.Fatal("expected invalid audit result to be rejected")
	}
}

func newAuditStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE audit_events (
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
)`); err != nil {
		t.Fatalf("create audit events table: %v", err)
	}
	return sqlDB
}
