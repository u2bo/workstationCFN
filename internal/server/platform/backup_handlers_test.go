package platform

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"workstation-cfn/internal/server/shared"
)

func TestBackupHandlersCreateBackupReturnsCreatedJob(t *testing.T) {
	handlers, _, _ := newBackupHandlersForTest(t, "backup_handler_create")
	req := backupHandlerRequest(http.MethodPost, "/api/v1/platform/backups")
	rec := httptest.NewRecorder()

	handlers.HandleBackups(rec, req)

	if rec.Code != http.StatusCreated && rec.Code != http.StatusAccepted {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body BackupJobResponse
	decodeBackupHandlerData(t, rec, &body)
	if body.Job.ID != "backup_handler_create" || body.Job.Status != JobSucceeded {
		t.Fatalf("unexpected created backup job: %+v", body.Job)
	}
	if _, err := os.Stat(body.Job.BackupFilePath); err != nil {
		t.Fatalf("expected backup file to exist: %v", err)
	}
}

func TestBackupHandlersListBackupsReturnsPagedList(t *testing.T) {
	handlers, _, _ := newBackupHandlersForTest(t, "backup_handler_list")
	created := createBackupViaService(t, handlers.Service, "backup_handler_list")
	req := backupHandlerRequest(http.MethodGet, "/api/v1/platform/backups?page=1&page_size=1")
	rec := httptest.NewRecorder()

	handlers.HandleBackups(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body BackupJobListResponse
	decodeBackupHandlerData(t, rec, &body)
	if body.Jobs.Total != 1 || len(body.Jobs.Items) != 1 || body.Jobs.Items[0].ID != created.ID {
		t.Fatalf("unexpected list response: %+v", body.Jobs)
	}
}

func TestBackupHandlersGetBackupDetailReturnsJob(t *testing.T) {
	handlers, _, _ := newBackupHandlersForTest(t, "backup_handler_detail")
	created := createBackupViaService(t, handlers.Service, "backup_handler_detail")
	req := backupHandlerRequest(http.MethodGet, "/api/v1/platform/backups/"+created.ID)
	rec := httptest.NewRecorder()

	handlers.HandleBackupDetail(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body BackupJobResponse
	decodeBackupHandlerData(t, rec, &body)
	if body.Job.ID != created.ID || body.Job.BackupFilePath == "" {
		t.Fatalf("unexpected detail response: %+v", body.Job)
	}
}

func TestBackupHandlersDownloadSendsBackupFile(t *testing.T) {
	handlers, _, _ := newBackupHandlersForTest(t, "backup_handler_download")
	created := createBackupViaService(t, handlers.Service, "backup_handler_download")
	req := backupHandlerRequest(http.MethodGet, "/api/v1/platform/backups/"+created.ID+"/download")
	rec := httptest.NewRecorder()

	handlers.HandleBackupDownload(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() == 0 {
		t.Fatal("expected download body")
	}
	if disposition := rec.Header().Get("Content-Disposition"); !strings.Contains(disposition, created.BackupFileName) {
		t.Fatalf("expected content disposition to contain file name %q, got %q", created.BackupFileName, disposition)
	}
}

func TestBackupHandlersDeleteRemovesBackup(t *testing.T) {
	handlers, store, _ := newBackupHandlersForTest(t, "backup_handler_delete")
	created := createBackupViaService(t, handlers.Service, "backup_handler_delete")
	req := backupHandlerRequest(http.MethodDelete, "/api/v1/platform/backups/"+created.ID)
	rec := httptest.NewRecorder()

	handlers.HandleBackupDelete(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(created.BackupFilePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected backup file removed, stat err=%v", err)
	}
	if _, err := store.GetBackupJob(context.Background(), created.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected metadata removed, got %v", err)
	}
}

func TestBackupHandlersOverviewReturnsPolicyAndLatestBackup(t *testing.T) {
	handlers, _, _ := newBackupHandlersForTest(t, "backup_handler_overview")
	created := createBackupViaService(t, handlers.Service, "backup_handler_overview")
	req := backupHandlerRequest(http.MethodGet, "/api/v1/platform/backups/overview")
	rec := httptest.NewRecorder()

	handlers.HandleOverview(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body BackupOverviewResponse
	decodeBackupHandlerData(t, rec, &body)
	if body.Overview.LatestJob == nil || body.Overview.LatestJob.ID != created.ID {
		t.Fatalf("unexpected overview latest job: %+v", body.Overview)
	}
	if strings.TrimSpace(body.Overview.Policy.BackupDir) == "" {
		t.Fatalf("expected policy state in overview: %+v", body.Overview.Policy)
	}
}

func TestBackupHandlersRecordCreateDownloadDeleteAudit(t *testing.T) {
	handlers, _, recorder := newBackupHandlersForTest(t, "backup_handler_audit")
	createRec := httptest.NewRecorder()
	handlers.HandleBackups(createRec, backupHandlerRequest(http.MethodPost, "/api/v1/platform/backups"))
	if createRec.Code != http.StatusCreated && createRec.Code != http.StatusAccepted {
		t.Fatalf("create status=%d body=%s", createRec.Code, createRec.Body.String())
	}
	var created BackupJobResponse
	decodeBackupHandlerData(t, createRec, &created)

	downloadRec := httptest.NewRecorder()
	handlers.HandleBackupDownload(downloadRec, backupHandlerRequest(http.MethodGet, "/api/v1/platform/backups/"+created.Job.ID+"/download"))
	if downloadRec.Code != http.StatusOK {
		t.Fatalf("download status=%d body=%s", downloadRec.Code, downloadRec.Body.String())
	}

	deleteRec := httptest.NewRecorder()
	handlers.HandleBackupDelete(deleteRec, backupHandlerRequest(http.MethodDelete, "/api/v1/platform/backups/"+created.Job.ID))
	if deleteRec.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", deleteRec.Code, deleteRec.Body.String())
	}

	if len(recorder.events) != 3 {
		t.Fatalf("expected create/download/delete audit events, got %+v", recorder.events)
	}
	for i, action := range []string{"create", "download", "delete"} {
		event := recorder.events[i]
		if event.Module != "platform_config" || event.ObjectType != "backup" || event.Action != action || event.Result != shared.AuditResultSuccess {
			t.Fatalf("unexpected audit event %d: %+v", i, event)
		}
		if event.Metadata["manifest"] != nil || event.Metadata["checksums"] != nil {
			t.Fatalf("backup audit metadata must not include sensitive manifest/checksums: %+v", event.Metadata)
		}
	}
}

func newBackupHandlersForTest(t *testing.T, id string) (BackupHandlers, BackupStore, *platformAuditCapture) {
	t.Helper()
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	configureBackupServicePolicy(t, ctx, store)
	recorder := &platformAuditCapture{}
	service := BackupService{
		Store:          store,
		SQLDB:          sqlDB,
		Env:            RuntimeEnvironment{PublicBaseURL: "https://workstation.test", DataDir: t.TempDir()},
		PackageBuilder: BackupPackageBuilder{WorkDir: t.TempDir()},
		NowMillis:      fixedBackupClock(5000, 5100, 5200, 5300, 5400),
		NewID:          fixedBackupID(id),
		SnapshotSQLite: SnapshotSQLite,
	}
	return BackupHandlers{
		Service:       service,
		AuditRecorder: recorder,
	}, store, recorder
}

func createBackupViaService(t *testing.T, service BackupService, id string) BackupJob {
	t.Helper()
	service.NewID = fixedBackupID(id)
	job, err := service.CreateManualBackup(context.Background(), "user_admin")
	if err != nil {
		t.Fatalf("create backup via service: %v", err)
	}
	return job
}

func backupHandlerRequest(method string, target string) *http.Request {
	req := httptest.NewRequest(method, target, nil)
	actor := shared.AuditActor{UserID: "user_admin", Username: "admin", ClientType: shared.AuditClientWebConsole, ClientName: shared.AuditClientWebConsoleName}
	req = req.WithContext(shared.ContextWithAuditActor(req.Context(), actor))
	req.Header.Set("X-Workstation-Client", shared.AuditClientWebConsole)
	return req
}

func decodeBackupHandlerData(t *testing.T, rec *httptest.ResponseRecorder, out any) {
	t.Helper()
	var envelope struct {
		Data  json.RawMessage `json:"data"`
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response envelope: %v body=%s", err, rec.Body.String())
	}
	if envelope.Error != nil {
		t.Fatalf("unexpected error response: %+v", envelope.Error)
	}
	if err := json.Unmarshal(envelope.Data, out); err != nil {
		t.Fatalf("decode response data: %v body=%s", err, rec.Body.String())
	}
}
