package platform

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInstallStateReturnsUninitialized(t *testing.T) {
	handlers := installHandlersForTest(t, passedInstallPreflight())
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/install/state", nil)

	handlers.HandleState(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d want %d body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	var envelope struct {
		Data struct {
			Initialized     bool   `json:"initialized"`
			Status          string `json:"status"`
			RecommendedStep string `json:"recommended_step"`
		} `json:"data"`
	}
	decodePlatformEnvelope(t, recorder, &envelope)
	if envelope.Data.Initialized || envelope.Data.Status != "uninitialized" || envelope.Data.RecommendedStep != "preflight" {
		t.Fatalf("unexpected install state: %+v", envelope.Data)
	}
}

func TestInstallValidateConfigRejectsReadonlyPatch(t *testing.T) {
	handlers := installHandlersForTest(t, passedInstallPreflight())
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/install/validate-config", bytes.NewBufferString(`{
		"config": {"database_path": "/tmp/other.db"}
	}`))
	req.Header.Set("Content-Type", "application/json")

	handlers.HandleValidateConfig(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status=%d want %d body=%s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
	assertPlatformErrorCode(t, recorder, "VALIDATION_FAILED")
}

func TestInstallCompleteRejectsBlockedPreflight(t *testing.T) {
	admin := &recordingAdminBootstrapper{}
	handlers := installHandlersForTest(t, PreflightReport{
		Status: CheckBlocked,
		Checks: []PreflightCheck{
			{Key: "k3s_required", Severity: CheckBlocked, Message: "k3s unavailable"},
		},
	})
	handlers.Admin = admin
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/install/complete", bytes.NewBufferString(`{
		"admin": {"password": "StrongPass123!"}
	}`))
	req.Header.Set("Content-Type", "application/json")

	handlers.HandleComplete(recorder, req)

	if recorder.Code != http.StatusConflict {
		t.Fatalf("status=%d want %d body=%s", recorder.Code, http.StatusConflict, recorder.Body.String())
	}
	if admin.called {
		t.Fatalf("admin bootstrapper should not be called when preflight is blocked")
	}
	assertPlatformErrorCode(t, recorder, "PREFLIGHT_BLOCKED")
}

func TestInstallCompleteRejectsAlreadyInitialized(t *testing.T) {
	handlers := installHandlersForTest(t, passedInstallPreflight())
	if _, err := EnsureInstallation(context.Background(), handlers.SQLDB, 1000); err != nil {
		t.Fatalf("ensure install: %v", err)
	}
	if err := CompleteInstallation(context.Background(), handlers.SQLDB, CompleteInstallationStoreRequest{
		AdminUserID: "usr_admin",
		ActorID:     "usr_admin",
		NowMillis:   2000,
	}); err != nil {
		t.Fatalf("complete install seed: %v", err)
	}
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/install/complete", bytes.NewBufferString(`{
		"admin": {"password": "StrongPass123!"}
	}`))
	req.Header.Set("Content-Type", "application/json")

	handlers.HandleComplete(recorder, req)

	if recorder.Code != http.StatusConflict {
		t.Fatalf("status=%d want %d body=%s", recorder.Code, http.StatusConflict, recorder.Body.String())
	}
	assertPlatformErrorCode(t, recorder, "ALREADY_INITIALIZED")
}

func TestInstallCompleteCreatesAdminThroughCallback(t *testing.T) {
	admin := &recordingAdminBootstrapper{result: InitialAdminResult{UserID: "usr_admin", Username: "admin"}}
	handlers := installHandlersForTest(t, passedInstallPreflight())
	handlers.Admin = admin
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/install/complete", bytes.NewBufferString(`{
		"config": {"public_base_url": "http://10.1.1.10:63382"},
		"admin": {"password": "StrongPass123!", "display_name": "Platform Admin"}
	}`))
	req.Header.Set("Content-Type", "application/json")

	handlers.HandleComplete(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status=%d want %d body=%s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	if !admin.called || admin.req.Username != "admin" || admin.req.Password != "StrongPass123!" || admin.req.DisplayName != "Platform Admin" {
		t.Fatalf("unexpected admin bootstrap call: called=%v req=%+v", admin.called, admin.req)
	}
	installation, err := EnsureInstallation(context.Background(), handlers.SQLDB, 4000)
	if err != nil {
		t.Fatalf("read installation: %v", err)
	}
	if installation.Status != InstallationInitialized || installation.AdminUserID != "usr_admin" {
		t.Fatalf("expected initialized installation, got %+v", installation)
	}
	items, err := ListServerConfig(context.Background(), handlers.SQLDB)
	if err != nil {
		t.Fatalf("list config: %v", err)
	}
	if got := findServerConfigItem(t, items, "public_base_url"); got.Value != "http://10.1.1.10:63382" {
		t.Fatalf("expected patched public_base_url, got %+v", got)
	}
}

type recordingAdminBootstrapper struct {
	called bool
	req    InitialAdminRequest
	result InitialAdminResult
	err    error
}

func (b *recordingAdminBootstrapper) CreateInitialAdmin(ctx context.Context, req InitialAdminRequest) (InitialAdminResult, error) {
	b.called = true
	b.req = req
	return b.result, b.err
}

func installHandlersForTest(t *testing.T, report PreflightReport) InstallHandlers {
	t.Helper()
	sqlDB := newInstallHandlerTestDB(t)
	return InstallHandlers{
		SQLDB: sqlDB,
		Env:   installStoreTestRuntimeEnvironment(),
		Preflight: func(context.Context, RuntimeEnvironment) PreflightReport {
			return report
		},
		Admin: &recordingAdminBootstrapper{result: InitialAdminResult{UserID: "usr_admin", Username: "admin"}},
		NowMillis: func(context.Context) int64 {
			return 3000
		},
	}
}

func newInstallHandlerTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB := newInstallStoreTestDB(t)
	if _, err := sqlDB.Exec(`
CREATE TABLE platform_preflight_reports (
  id TEXT PRIMARY KEY,
  trigger TEXT NOT NULL,
  status TEXT NOT NULL,
  summary TEXT NOT NULL,
  checks_json TEXT NOT NULL,
  config_snapshot_json TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  created_by TEXT
);`); err != nil {
		t.Fatalf("create preflight reports: %v", err)
	}
	return sqlDB
}

func passedInstallPreflight() PreflightReport {
	return PreflightReport{
		Status:  CheckPassed,
		Summary: "all checks passed",
		Checks:  []PreflightCheck{{Key: "data_dir_writable", Severity: CheckPassed, Message: "ok"}},
	}
}

func decodePlatformEnvelope(t *testing.T, recorder *httptest.ResponseRecorder, out any) {
	t.Helper()
	if err := json.Unmarshal(recorder.Body.Bytes(), out); err != nil {
		t.Fatalf("decode envelope: %v body=%s", err, recorder.Body.String())
	}
}

func assertPlatformErrorCode(t *testing.T, recorder *httptest.ResponseRecorder, code string) {
	t.Helper()
	var envelope struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	decodePlatformEnvelope(t, recorder, &envelope)
	if envelope.Error.Code != code {
		t.Fatalf("error code=%q want %q body=%s", envelope.Error.Code, code, recorder.Body.String())
	}
}
