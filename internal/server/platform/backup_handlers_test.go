package platform

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func TestBackupHandlersRestoreUploadRejectsNonWSBAK(t *testing.T) {
	handlers, _, recorder := newBackupHandlersForTest(t, "restore_handler_upload_reject")
	body, contentType := multipartRestoreUpload(t, "backup.zip", []byte("not a backup"))
	req := backupHandlerRequestWithBody(http.MethodPost, "/api/v1/platform/restore/upload", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()

	handlers.HandleRestoreUpload(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request for non-.wsbak upload, status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(recorder.events) != 1 {
		t.Fatalf("expected upload failure audit event, got %+v", recorder.events)
	}
	event := recorder.events[0]
	if event.Module != "platform_config" || event.ObjectType != "restore" || event.Action != "upload" || event.Result != shared.AuditResultFailure {
		t.Fatalf("unexpected restore upload audit event: %+v", event)
	}
}

func TestBackupHandlersRestoreUploadRejectsDefaultLimitBeforeMultipartParse(t *testing.T) {
	handlers, _, _ := newBackupHandlersForTest(t, "restore_handler_upload_default_limit")
	if handlers.RestoreService.Limits.MaxUploadBytes != 0 {
		t.Fatalf("test requires default restore upload limit path, got %+v", handlers.RestoreService.Limits)
	}
	body, contentType := multipartRestoreUpload(t, "backup.wsbak", []byte("small backup package bytes"))
	req := backupHandlerRequestWithBody(http.MethodPost, "/api/v1/platform/restore/upload", body)
	req.Header.Set("Content-Type", contentType)
	req.ContentLength = defaultRestoreMaxUploadBytes + 1024*1024 + 1
	rec := httptest.NewRecorder()

	handlers.HandleRestoreUpload(rec, req)

	if rec.Code == http.StatusCreated {
		t.Fatalf("expected oversized default-limit upload to be rejected before service upload, body=%s", rec.Body.String())
	}
	entries, err := os.ReadDir(handlers.RestoreService.UploadDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("read restore upload dir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("oversized request should not create restore upload files, got %+v", entries)
	}
}

func TestBackupHandlersRestoreUploadResponseUsesOpaqueReference(t *testing.T) {
	handlers, _, _ := newBackupHandlersForTest(t, "restore_handler_upload_ref")
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_handler_upload_ref",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	})
	upload := restoreUploadViaHandler(t, handlers, archive)

	if _, ok := upload["file_path"]; ok {
		t.Fatalf("restore upload response must not expose server file_path: %+v", upload)
	}
	ref, _ := upload["uploaded_file_ref"].(string)
	if strings.TrimSpace(ref) == "" {
		t.Fatalf("restore upload response should include uploaded_file_ref, got %+v", upload)
	}
	if filepath.IsAbs(ref) || strings.Contains(ref, "/") || strings.Contains(ref, `\`) {
		t.Fatalf("restore upload reference must not be a path, got %q", ref)
	}
	uploadID, _ := upload["upload_id"].(string)
	if strings.TrimSpace(uploadID) == "" {
		t.Fatalf("restore upload response should include upload_id, got %+v", upload)
	}
}

func TestBackupHandlersRestoreValidateDryRunAcceptUploadedFileReference(t *testing.T) {
	handlers, _, _ := newBackupHandlersForTest(t, "restore_handler_uploaded_ref")
	archive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_handler_uploaded_ref",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	})
	upload := restoreUploadViaHandler(t, handlers, archive)
	ref, _ := upload["uploaded_file_ref"].(string)
	if strings.TrimSpace(ref) == "" {
		t.Fatalf("expected uploaded_file_ref from upload response, got %+v", upload)
	}

	validateRec := httptest.NewRecorder()
	handlers.HandleRestoreValidate(validateRec, backupJSONHandlerRequest(http.MethodPost, "/api/v1/platform/restore/validate", map[string]string{"uploaded_file_ref": ref}))
	if validateRec.Code != http.StatusOK {
		t.Fatalf("validate with uploaded file reference status=%d body=%s", validateRec.Code, validateRec.Body.String())
	}

	dryRunRec := httptest.NewRecorder()
	handlers.HandleRestoreDryRun(dryRunRec, backupJSONHandlerRequest(http.MethodPost, "/api/v1/platform/restore/dry-run", map[string]string{"uploaded_file_ref": ref}))
	if dryRunRec.Code != http.StatusOK {
		t.Fatalf("dry-run with uploaded file reference status=%d body=%s", dryRunRec.Code, dryRunRec.Body.String())
	}
}

func TestBackupHandlersRestoreValidateDryRunRecordAuditWithoutRawPackageContent(t *testing.T) {
	handlers, _, recorder := newBackupHandlersForTest(t, "restore_handler_audit")
	validArchive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_handler_valid",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	})
	newerSchemaArchive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_handler_invalid_schema",
		SchemaVersion:       21,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	})
	validRef := stageRestorePackageRefForTest(t, handlers.RestoreService, validArchive)
	newerSchemaRef := stageRestorePackageRefForTest(t, handlers.RestoreService, newerSchemaArchive)

	validateRec := httptest.NewRecorder()
	handlers.HandleRestoreValidate(validateRec, backupJSONHandlerRequest(http.MethodPost, "/api/v1/platform/restore/validate", map[string]string{"package_path": validRef}))
	if validateRec.Code != http.StatusOK {
		t.Fatalf("validate status=%d body=%s", validateRec.Code, validateRec.Body.String())
	}

	dryRunRec := httptest.NewRecorder()
	handlers.HandleRestoreDryRun(dryRunRec, backupJSONHandlerRequest(http.MethodPost, "/api/v1/platform/restore/dry-run", map[string]string{"package_path": validRef}))
	if dryRunRec.Code != http.StatusOK {
		t.Fatalf("dry-run status=%d body=%s", dryRunRec.Code, dryRunRec.Body.String())
	}

	failedValidateRec := httptest.NewRecorder()
	handlers.HandleRestoreValidate(failedValidateRec, backupJSONHandlerRequest(http.MethodPost, "/api/v1/platform/restore/validate", map[string]string{"package_path": newerSchemaRef}))
	if failedValidateRec.Code != http.StatusBadRequest {
		t.Fatalf("failed validate status=%d body=%s", failedValidateRec.Code, failedValidateRec.Body.String())
	}

	if len(recorder.events) != 3 {
		t.Fatalf("expected validate/dry-run/failure audit events, got %+v", recorder.events)
	}
	want := []struct {
		action string
		result string
	}{
		{action: "validate", result: shared.AuditResultSuccess},
		{action: "dry_run", result: shared.AuditResultSuccess},
		{action: "validate", result: shared.AuditResultFailure},
	}
	for i, item := range want {
		event := recorder.events[i]
		if event.Module != "platform_config" || event.ObjectType != "restore" || event.Action != item.action || event.Result != item.result {
			t.Fatalf("unexpected restore audit event %d: %+v", i, event)
		}
		for _, forbidden := range []string{"manifest", "manifest_json", "checksums", "checksum_json", "precheck_report", "backup_package"} {
			if event.Metadata[forbidden] != nil {
				t.Fatalf("restore audit metadata must not include raw package/report content: %+v", event.Metadata)
			}
		}
	}
}

func TestBackupHandlersRestoreJobsReturnRecords(t *testing.T) {
	handlers, _, _ := newBackupHandlersForTest(t, "restore_handler_jobs")
	ctx := context.Background()
	validateArchive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_handler_jobs_validate",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database"},
	})
	dryRunArchive := buildRestorePackage(t, BackupManifest{
		FormatVersion:       BackupFormatVersion,
		BackupID:            "backup_handler_jobs_dry_run",
		SchemaVersion:       20,
		SourcePublicBaseURL: "https://workstation.test",
		BackupScope:         []string{"database", "templates"},
	})
	validateRef := stageRestorePackageRefForTest(t, handlers.RestoreService, validateArchive)
	dryRunRef := stageRestorePackageRefForTest(t, handlers.RestoreService, dryRunArchive)
	validateJob, err := handlers.RestoreService.Validate(ctx, validateRef, "user_admin")
	if err != nil {
		t.Fatalf("validate restore package: %v", err)
	}
	dryRunJob, err := handlers.RestoreService.DryRun(ctx, dryRunRef, "user_admin")
	if err != nil {
		t.Fatalf("dry run restore package: %v", err)
	}

	listRec := httptest.NewRecorder()
	handlers.HandleRestoreJobs(listRec, backupHandlerRequest(http.MethodGet, "/api/v1/platform/restore-jobs?page=1&page_size=20"))
	if listRec.Code != http.StatusOK {
		t.Fatalf("restore jobs status=%d body=%s", listRec.Code, listRec.Body.String())
	}
	var listBody RestoreJobListResponse
	decodeBackupHandlerData(t, listRec, &listBody)
	if listBody.Jobs.Total != 2 || len(listBody.Jobs.Items) != 2 || listBody.Jobs.Items[0].ID != dryRunJob.ID {
		t.Fatalf("unexpected restore job list: %+v", listBody.Jobs)
	}

	detailRec := httptest.NewRecorder()
	handlers.HandleRestoreJobDetail(detailRec, backupHandlerRequest(http.MethodGet, "/api/v1/platform/restore-jobs/"+validateJob.ID))
	if detailRec.Code != http.StatusOK {
		t.Fatalf("restore job detail status=%d body=%s", detailRec.Code, detailRec.Body.String())
	}
	var detailBody RestoreJobResponse
	decodeBackupHandlerData(t, detailRec, &detailBody)
	if detailBody.Job.ID != validateJob.ID || detailBody.Job.PrecheckReport.Manifest == nil || detailBody.Job.PrecheckReport.Manifest.BackupID != "backup_handler_jobs_validate" {
		t.Fatalf("unexpected restore job detail: %+v", detailBody.Job)
	}
}

func newBackupHandlersForTest(t *testing.T, id string) (BackupHandlers, BackupStore, *platformAuditCapture) {
	t.Helper()
	ctx := context.Background()
	sqlDB := newBackupStoreTestDB(t)
	store := NewBackupStore(sqlDB)
	configureBackupServicePolicy(t, ctx, store)
	recorder := &platformAuditCapture{}
	env := RuntimeEnvironment{PublicBaseURL: "https://workstation.test", DataDir: t.TempDir(), KubeconfigPath: filepath.Join(t.TempDir(), "missing-kubeconfig.yaml")}
	service := BackupService{
		Store:          store,
		SQLDB:          sqlDB,
		Env:            env,
		PackageBuilder: BackupPackageBuilder{WorkDir: t.TempDir()},
		NowMillis:      fixedBackupClock(5000, 5100, 5200, 5300, 5400),
		NewID:          fixedBackupID(id),
		SnapshotSQLite: SnapshotSQLite,
	}
	restoreService := RestoreService{
		Store:     store,
		Env:       env,
		UploadDir: filepath.Join(t.TempDir(), "restore-uploads"),
		Prechecker: RestorePrechecker{
			Env: env,
			CurrentSchemaVersion: func(context.Context) (int64, error) {
				return 20, nil
			},
		},
		NowMillis: fixedBackupClock(6000, 6100, 6200, 6300, 6400, 6500, 6600),
		NewID:     sequentialRestoreID(id),
	}
	return BackupHandlers{
		Service:        service,
		RestoreService: restoreService,
		AuditRecorder:  recorder,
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
	return backupHandlerRequestWithBody(method, target, nil)
}

func backupHandlerRequestWithBody(method string, target string, body *bytes.Buffer) *http.Request {
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		reader = bytes.NewReader(body.Bytes())
	}
	req := httptest.NewRequest(method, target, reader)
	actor := shared.AuditActor{UserID: "user_admin", Username: "admin", ClientType: shared.AuditClientWebConsole, ClientName: shared.AuditClientWebConsoleName}
	req = req.WithContext(shared.ContextWithAuditActor(req.Context(), actor))
	req.Header.Set("X-Workstation-Client", shared.AuditClientWebConsole)
	return req
}

func backupJSONHandlerRequest(method string, target string, payload any) *http.Request {
	raw, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	req := backupHandlerRequestWithBody(method, target, bytes.NewBuffer(raw))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func multipartRestoreUpload(t *testing.T, fileName string, content []byte) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		t.Fatalf("create multipart file: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write multipart file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	return body, writer.FormDataContentType()
}

func restoreUploadViaHandler(t *testing.T, handlers BackupHandlers, archive string) map[string]any {
	t.Helper()
	content, err := os.ReadFile(archive)
	if err != nil {
		t.Fatalf("read restore package: %v", err)
	}
	body, contentType := multipartRestoreUpload(t, filepath.Base(archive), content)
	req := backupHandlerRequestWithBody(http.MethodPost, "/api/v1/platform/restore/upload", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()

	handlers.HandleRestoreUpload(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("restore upload status=%d body=%s", rec.Code, rec.Body.String())
	}
	var response struct {
		Upload map[string]any `json:"upload"`
	}
	decodeBackupHandlerData(t, rec, &response)
	if len(response.Upload) == 0 {
		t.Fatalf("expected restore upload response, got %s", rec.Body.String())
	}
	return response.Upload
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
