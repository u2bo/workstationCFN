package observability

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"workstation-cfn/internal/server/iam"
)

func TestHandleAuditEventsListsAndReturnsDetail(t *testing.T) {
	sqlDB := newAuditStoreTestDB(t)
	seedAuditHandlerEvent(t, sqlDB, "aud_1", 3000, "users", "create", "alice")
	seedAuditHandlerEvent(t, sqlDB, "aud_2", 2000, "nodes", "delete", "node-1")
	handlers := Handlers{DB: sqlDB}
	actor := iam.AuthUser{ID: "usr_admin", Username: "admin", RoleCode: "admin"}

	listRecorder := httptest.NewRecorder()
	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/audit-events?module=users&page=1&page_size=10", nil)
	handlers.HandleAuditEvents(listRecorder, listReq, actor)
	if listRecorder.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", listRecorder.Code, listRecorder.Body.String())
	}
	listPayload := decodeAuditHandlerEnvelope(t, listRecorder)
	data := listPayload["data"].(map[string]any)
	items := data["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("expected one audit event, got %+v", data)
	}
	item := items[0].(map[string]any)
	if item["id"] != "aud_1" || item["object_name"] != "alice" || item["event_time"] == "" {
		t.Fatalf("unexpected audit list item: %+v", item)
	}

	detailRecorder := httptest.NewRecorder()
	detailReq := httptest.NewRequest(http.MethodGet, "/api/v1/audit-events/aud_1", nil)
	handlers.HandleAuditEventRoute(detailRecorder, detailReq, actor)
	if detailRecorder.Code != http.StatusOK {
		t.Fatalf("detail status=%d body=%s", detailRecorder.Code, detailRecorder.Body.String())
	}
	detailPayload := decodeAuditHandlerEnvelope(t, detailRecorder)
	detail := detailPayload["data"].(map[string]any)
	if detail["id"] != "aud_1" || detail["change_summary"] == nil || detail["metadata"] == nil {
		t.Fatalf("unexpected audit detail: %+v", detail)
	}
}

func TestHandleAuditEventsExportCSVWritesBOMAndRecordsExportEvent(t *testing.T) {
	sqlDB := newAuditStoreTestDB(t)
	seedAuditHandlerEvent(t, sqlDB, "aud_1", 3000, "users", "create", "alice")
	handlers := Handlers{
		DB:                    sqlDB,
		NowMillis:             func(context.Context) int64 { return 4000 },
		NewID:                 func(prefix string) string { return prefix + "_export" },
		AuditExportPermission: "audit:export",
	}
	actor := iam.AuthUser{
		ID:          "usr_admin",
		Username:    "admin",
		DisplayName: "Admin",
		RoleCode:    "admin",
		Permissions: []string{"audit:export"},
	}

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/audit-events/export.csv?module=users", nil)
	req.RemoteAddr = "10.0.0.8:52100"
	req.Header.Set("X-Workstation-Client", "web_console")
	handlers.HandleAuditEventsExportCSV(recorder, req, actor)

	if recorder.Code != http.StatusOK {
		t.Fatalf("export status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	body := recorder.Body.String()
	if !strings.HasPrefix(body, "\ufeff") {
		t.Fatalf("csv should start with UTF-8 BOM, got %q", body[:min(len(body), 8)])
	}
	if !strings.Contains(body, "事件时间") || !strings.Contains(body, "alice") {
		t.Fatalf("csv should include Chinese header and exported row, got %s", body)
	}

	page, err := ListAuditEvents(context.Background(), sqlDB, AuditEventFilter{Module: "audit", Action: "export", Result: AuditResultSuccess})
	if err != nil {
		t.Fatalf("list export audit event: %v", err)
	}
	if page.Total != 1 || page.Items[0].ActorUsername != "admin" || page.Items[0].ClientType != AuditClientWebConsole {
		t.Fatalf("expected export audit event, got %+v", page)
	}
}

func TestHandleAuditEventsExportCSVRejectsMissingPermission(t *testing.T) {
	sqlDB := newAuditStoreTestDB(t)
	handlers := Handlers{DB: sqlDB, AuditExportPermission: "audit:export"}
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/audit-events/export.csv", nil)

	handlers.HandleAuditEventsExportCSV(recorder, req, iam.AuthUser{ID: "usr_viewer", Permissions: []string{"audit:view"}})

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected forbidden, got status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func seedAuditHandlerEvent(t *testing.T, sqlDB *sql.DB, id string, eventTime int64, module string, action string, objectName string) {
	t.Helper()
	if _, err := CreateAuditEvent(context.Background(), sqlDB, AuditEventCreateRequest{
		NewID:     id,
		NowMillis: eventTime,
		Actor: AuditActorContext{
			UserID:     "usr_admin",
			Username:   "admin",
			ClientType: AuditClientAPIClient,
		},
		EventInput: AuditEventInput{
			Module:        module,
			Action:        action,
			ObjectType:    strings.TrimSuffix(module, "s"),
			ObjectID:      objectName,
			ObjectName:    objectName,
			Result:        AuditResultSuccess,
			ChangeSummary: map[string]any{"name": objectName},
			Metadata:      map[string]any{"seed": true},
		},
	}); err != nil {
		t.Fatalf("seed audit event: %v", err)
	}
}

func decodeAuditHandlerEnvelope(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v body=%s", err, recorder.Body.String())
	}
	return payload
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
