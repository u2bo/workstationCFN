package platform

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServerStatusIncludesRuntimeAndK3s(t *testing.T) {
	handlers := serverStatusHandlersForTest(t)
	if err := SeedDefaultServerConfig(context.Background(), handlers.SQLDB, DefaultServerConfig(handlers.Env), "system", 1000); err != nil {
		t.Fatalf("seed config: %v", err)
	}
	if _, err := PatchServerConfig(context.Background(), handlers.SQLDB, map[string]string{"logs_dir": "/data/new-logs"}, "usr_admin", 2000); err != nil {
		t.Fatalf("patch config: %v", err)
	}
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/platform/server-status", nil)

	handlers.HandleServerStatus(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d want %d body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var envelope struct {
		Data ServerStatusResponse `json:"data"`
	}
	decodePlatformEnvelope(t, recorder, &envelope)
	if envelope.Data.Version != "v-test" || envelope.Data.RuntimeMode != "docker" || envelope.Data.UptimeSeconds != 2 {
		t.Fatalf("unexpected runtime status: %+v", envelope.Data)
	}
	if !envelope.Data.HasPendingRestart {
		t.Fatalf("expected pending restart flag, got %+v", envelope.Data)
	}
	if envelope.Data.K3s["status"] != "ready" {
		t.Fatalf("expected ready k3s status, got %+v", envelope.Data.K3s)
	}
}

func TestServerConfigPatchStoresPendingRestart(t *testing.T) {
	handlers := serverStatusHandlersForTest(t)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/platform/server-config", bytes.NewBufferString(`{
		"values": {"logs_dir": "/data/new-logs"}
	}`))
	req.Header.Set("Content-Type", "application/json")

	handlers.HandleServerConfig(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d want %d body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var envelope struct {
		Data []ServerConfigItem `json:"data"`
	}
	decodePlatformEnvelope(t, recorder, &envelope)
	logsDir := findServerConfigItem(t, envelope.Data, "logs_dir")
	if logsDir.Value != handlers.Env.LogsDir || logsDir.PendingValue != "/data/new-logs" {
		t.Fatalf("expected pending logs_dir value, got %+v", logsDir)
	}
}

func TestServerConfigPatchRejectsReadonlyKey(t *testing.T) {
	handlers := serverStatusHandlersForTest(t)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/platform/server-config", bytes.NewBufferString(`{
		"values": {"database_path": "/tmp/other.db"}
	}`))
	req.Header.Set("Content-Type", "application/json")

	handlers.HandleServerConfig(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status=%d want %d body=%s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
	assertPlatformErrorCode(t, recorder, "VALIDATION_FAILED")
}

func TestPreflightReportIsPersistedForManualTrigger(t *testing.T) {
	handlers := serverStatusHandlersForTest(t)
	handlers.Preflight = func(context.Context, RuntimeEnvironment) PreflightReport {
		return PreflightReport{
			Status:  CheckWarning,
			Summary: "1 warning",
			Checks:  []PreflightCheck{{Key: "public_base_url", Severity: CheckWarning, Message: "unreachable"}},
		}
	}
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/platform/server-preflight", bytes.NewBufferString(`{}`))

	handlers.HandleServerPreflight(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d want %d body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	reports, err := ListPreflightReports(context.Background(), handlers.SQLDB, 20, 0)
	if err != nil {
		t.Fatalf("list reports: %v", err)
	}
	if len(reports) != 1 || reports[0].Trigger != "manual" || reports[0].Status != CheckWarning || reports[0].Checks[0].Key != "public_base_url" {
		t.Fatalf("unexpected persisted reports: %+v", reports)
	}
}

func TestListPreflightReportsReturnsNewestFirst(t *testing.T) {
	handlers := serverStatusHandlersForTest(t)
	if err := InsertPreflightReport(context.Background(), handlers.SQLDB, SavePreflightReportRequest{
		ID:                 "pfr_old",
		Trigger:            "manual",
		Report:             PreflightReport{Status: CheckPassed, Summary: "old", Checks: []PreflightCheck{}},
		ConfigSnapshotJSON: "[]",
		CreatedAtMillis:    1000,
		CreatedBy:          "usr_admin",
	}); err != nil {
		t.Fatalf("insert old report: %v", err)
	}
	if err := InsertPreflightReport(context.Background(), handlers.SQLDB, SavePreflightReportRequest{
		ID:                 "pfr_new",
		Trigger:            "manual",
		Report:             PreflightReport{Status: CheckBlocked, Summary: "new", Checks: []PreflightCheck{}},
		ConfigSnapshotJSON: "[]",
		CreatedAtMillis:    2000,
		CreatedBy:          "usr_admin",
	}); err != nil {
		t.Fatalf("insert new report: %v", err)
	}
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/platform/server-preflight/reports", nil)

	handlers.HandleServerPreflightReports(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d want %d body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var envelope struct {
		Data struct {
			Items []PreflightReportRecord `json:"items"`
		} `json:"data"`
	}
	decodePlatformEnvelope(t, recorder, &envelope)
	if len(envelope.Data.Items) != 2 || envelope.Data.Items[0].ID != "pfr_new" || envelope.Data.Items[1].ID != "pfr_old" {
		t.Fatalf("expected newest reports first, got %+v", envelope.Data.Items)
	}
}

func serverStatusHandlersForTest(t *testing.T) Handlers {
	t.Helper()
	sqlDB := newInstallHandlerTestDB(t)
	return Handlers{
		SQLDB:           sqlDB,
		Env:             installStoreTestRuntimeEnvironment(),
		Version:         "v-test",
		StartedAtMillis: 1000,
		NowMillis: func(context.Context) int64 {
			return 3000
		},
		NewID: func(prefix string) (string, error) {
			return prefix + "_id", nil
		},
		K3sStatus: func(context.Context, RuntimeEnvironment) map[string]any {
			return map[string]any{"status": "ready", "server": "https://127.0.0.1:6443"}
		},
		Preflight: func(context.Context, RuntimeEnvironment) PreflightReport {
			return passedInstallPreflight()
		},
		Components: func(context.Context, RuntimeEnvironment) []ComponentStatus {
			return []ComponentStatus{{Key: "k3s", Name: "k3s", Status: "available", Required: true}}
		},
	}
}
