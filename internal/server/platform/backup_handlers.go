package platform

import (
	"database/sql"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"workstation-cfn/internal/server/httpapi"
	"workstation-cfn/internal/server/shared"
)

type BackupHandlers struct {
	Service        BackupService
	RestoreService RestoreService
	AuditRecorder  shared.AuditRecorder
}

func (h BackupHandlers) HandleOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeInstallMethodNotAllowed(w)
		return
	}
	overview, err := h.Service.Overview(r.Context())
	if err != nil {
		writeBackupError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, BackupOverviewResponse{Overview: overview})
}

func (h BackupHandlers) HandleBackupPolicy(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		policy, err := h.Service.Policy(r.Context())
		if err != nil {
			writeBackupError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, BackupPolicyResponse{Policy: policy})
	case http.MethodPatch:
		var patch BackupPolicyPatch
		if !httpapi.DecodeJSON(w, r, &patch) {
			return
		}
		actor := platformAuditActor(r)
		policy, err := h.Service.UpdatePolicy(r.Context(), patch, firstNonEmptyBackupActor(actor.UserID, actor.Username, "platform_admin"))
		if err != nil {
			writeBackupError(w, err)
			return
		}
		if err := h.recordAudit(r, backupPolicyAuditEvent(policy)); err != nil {
			writeBackupError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, BackupPolicyResponse{Policy: policy})
	default:
		writeInstallMethodNotAllowed(w)
	}
}

func (h BackupHandlers) HandleBackups(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		page, pageSize := httpapi.PageParams(r, defaultBackupPageSize)
		jobs, err := h.Service.List(r.Context(), int(page), int(pageSize))
		if err != nil {
			writeBackupError(w, err)
			return
		}
		httpapi.WriteJSON(w, http.StatusOK, BackupJobListResponse{Jobs: jobs})
	case http.MethodPost:
		actor := platformAuditActor(r)
		job, err := h.Service.CreateManualBackup(r.Context(), firstNonEmptyBackupActor(actor.UserID, actor.Username, "platform_admin"))
		if err != nil {
			writeBackupError(w, err)
			return
		}
		if err := h.recordAudit(r, backupAuditEvent("create", job)); err != nil {
			writeBackupError(w, err)
			return
		}
		httpapi.WriteJSONStatus(w, http.StatusCreated, BackupJobResponse{Job: job})
	default:
		writeInstallMethodNotAllowed(w)
	}
}

func (h BackupHandlers) HandleBackupDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeInstallMethodNotAllowed(w)
		return
	}
	id, err := backupIDFromRequestPath(r, "")
	if err != nil {
		writeBackupError(w, err)
		return
	}
	job, err := h.Service.Detail(r.Context(), id)
	if err != nil {
		writeBackupError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, BackupJobResponse{Job: job})
}

func (h BackupHandlers) HandleBackupDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeInstallMethodNotAllowed(w)
		return
	}
	id, err := backupIDFromRequestPath(r, "/download")
	if err != nil {
		writeBackupError(w, err)
		return
	}
	job, err := h.Service.Detail(r.Context(), id)
	if err != nil {
		writeBackupError(w, err)
		return
	}
	download, err := h.Service.Download(r.Context(), id)
	if err != nil {
		writeBackupError(w, err)
		return
	}
	if err := h.recordAudit(r, backupAuditEvent("download", job)); err != nil {
		writeBackupError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": download.FileName}))
	w.Header().Set("Content-Length", strconv.FormatInt(download.SizeBytes, 10))
	http.ServeFile(w, r, download.FilePath)
}

func (h BackupHandlers) HandleBackupDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeInstallMethodNotAllowed(w)
		return
	}
	id, err := backupIDFromRequestPath(r, "")
	if err != nil {
		writeBackupError(w, err)
		return
	}
	job, err := h.Service.Detail(r.Context(), id)
	if err != nil {
		writeBackupError(w, err)
		return
	}
	if err := h.Service.Delete(r.Context(), id); err != nil {
		writeBackupError(w, err)
		return
	}
	if err := h.recordAudit(r, backupAuditEvent("delete", job)); err != nil {
		writeBackupError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h BackupHandlers) HandleRestoreUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeInstallMethodNotAllowed(w)
		return
	}
	maxUploadBytes := EffectiveRestoreUploadLimit(h.RestoreService.Limits)
	if maxBodyBytes := EffectiveRestoreUploadHTTPBodyLimit(h.RestoreService.Limits); maxBodyBytes > 0 {
		if r.ContentLength > maxBodyBytes {
			err := RestoreValidationError{Message: fmt.Sprintf("restore upload size exceeds limit %d", maxUploadBytes)}
			if auditErr := h.recordAudit(r, restoreUploadAuditEvent(RestoreUpload{}, shared.AuditResultFailure, err.Error())); auditErr != nil {
				writeBackupError(w, auditErr)
				return
			}
			writeBackupError(w, err)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		auditErr := h.recordAudit(r, restoreUploadAuditEvent(RestoreUpload{}, shared.AuditResultFailure, err.Error()))
		if auditErr != nil {
			writeBackupError(w, auditErr)
			return
		}
		writeBackupError(w, RestoreValidationError{Message: "restore upload file is required", Cause: err})
		return
	}
	defer file.Close()

	upload, err := h.RestoreService.Upload(r.Context(), header.Filename, file)
	if err != nil {
		auditErr := h.recordAudit(r, restoreUploadAuditEvent(upload, shared.AuditResultFailure, err.Error()))
		if auditErr != nil {
			writeBackupError(w, auditErr)
			return
		}
		writeBackupError(w, err)
		return
	}
	if err := h.recordAudit(r, restoreUploadAuditEvent(upload, shared.AuditResultSuccess, "")); err != nil {
		writeBackupError(w, err)
		return
	}
	httpapi.WriteJSONStatus(w, http.StatusCreated, RestoreUploadResponse{Upload: upload})
}

func (h BackupHandlers) HandleRestoreValidate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeInstallMethodNotAllowed(w)
		return
	}
	var req RestorePackageRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	actor := platformAuditActor(r)
	job, err := h.RestoreService.Validate(r.Context(), req.UploadReference(), firstNonEmptyBackupActor(actor.UserID, actor.Username, "platform_admin"))
	if err != nil {
		if auditErr := h.recordAudit(r, restoreJobAuditEvent("validate", job, shared.AuditResultFailure, err.Error())); auditErr != nil {
			writeBackupError(w, auditErr)
			return
		}
		writeBackupError(w, err)
		return
	}
	if err := h.recordAudit(r, restoreJobAuditEvent("validate", job, shared.AuditResultSuccess, "")); err != nil {
		writeBackupError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, RestoreJobResponse{Job: job})
}

func (h BackupHandlers) HandleRestoreDryRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeInstallMethodNotAllowed(w)
		return
	}
	var req RestorePackageRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	actor := platformAuditActor(r)
	job, err := h.RestoreService.DryRun(r.Context(), req.UploadReference(), firstNonEmptyBackupActor(actor.UserID, actor.Username, "platform_admin"))
	if err != nil {
		if auditErr := h.recordAudit(r, restoreJobAuditEvent("dry_run", job, shared.AuditResultFailure, err.Error())); auditErr != nil {
			writeBackupError(w, auditErr)
			return
		}
		writeBackupError(w, err)
		return
	}
	if err := h.recordAudit(r, restoreJobAuditEvent("dry_run", job, shared.AuditResultSuccess, "")); err != nil {
		writeBackupError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, RestoreJobResponse{Job: job})
}

func (h BackupHandlers) HandleRestoreExecute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeInstallMethodNotAllowed(w)
		return
	}
	var req RestorePackageRequest
	if !httpapi.DecodeJSON(w, r, &req) {
		return
	}
	actor := platformAuditActor(r)
	job, err := h.RestoreService.ExecuteCurrentRestore(r.Context(), req.UploadReference(), firstNonEmptyBackupActor(actor.UserID, actor.Username, "platform_admin"))
	if err != nil {
		if auditErr := h.recordAudit(r, restoreJobAuditEvent("execute", job, shared.AuditResultFailure, err.Error())); auditErr != nil {
			writeBackupError(w, auditErr)
			return
		}
		writeBackupError(w, err)
		return
	}
	if err := h.recordAudit(r, restoreJobAuditEvent("execute", job, shared.AuditResultSuccess, "")); err != nil {
		writeBackupError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, RestoreJobResponse{Job: job})
}

func (h BackupHandlers) HandleRestoreJobs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeInstallMethodNotAllowed(w)
		return
	}
	page, pageSize := httpapi.PageParams(r, defaultBackupPageSize)
	jobs, err := h.RestoreService.List(r.Context(), int(page), int(pageSize))
	if err != nil {
		writeBackupError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, RestoreJobListResponse{Jobs: jobs})
}

func (h BackupHandlers) HandleRestoreJobDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeInstallMethodNotAllowed(w)
		return
	}
	id, err := restoreJobIDFromRequestPath(r)
	if err != nil {
		writeBackupError(w, err)
		return
	}
	job, err := h.RestoreService.Detail(r.Context(), id)
	if err != nil {
		writeBackupError(w, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, RestoreJobResponse{Job: job})
}

func (h BackupHandlers) recordAudit(r *http.Request, event shared.AuditEvent) error {
	if h.AuditRecorder == nil {
		return nil
	}
	return h.AuditRecorder.RecordAudit(r.Context(), platformAuditActor(r), normalizePlatformAuditEvent(event))
}

func backupAuditEvent(action string, job BackupJob) shared.AuditEvent {
	return shared.AuditEvent{
		Module:     "platform_config",
		Action:     action,
		ObjectType: "backup",
		ObjectID:   job.ID,
		ObjectName: job.BackupFileName,
		Result:     shared.AuditResultSuccess,
		ChangeSummary: map[string]any{
			"status": job.Status,
		},
		Metadata: map[string]any{
			"backup_file_name":  job.BackupFileName,
			"backup_size_bytes": job.BackupSizeBytes,
			"job_type":          job.JobType,
		},
	}
}

func restoreUploadAuditEvent(upload RestoreUpload, result string, failureReason string) shared.AuditEvent {
	event := shared.AuditEvent{
		Module:     "platform_config",
		Action:     "upload",
		ObjectType: "restore",
		ObjectID:   upload.FileName,
		ObjectName: upload.FileName,
		Result:     result,
		ChangeSummary: map[string]any{
			"status": result,
		},
		Metadata: map[string]any{
			"file_name":  upload.FileName,
			"size_bytes": upload.SizeBytes,
		},
	}
	if failureReason != "" {
		event.ChangeSummary["failure_reason"] = failureReason
	}
	return event
}

func restoreJobAuditEvent(action string, job RestoreJob, result string, failureReason string) shared.AuditEvent {
	event := shared.AuditEvent{
		Module:     "platform_config",
		Action:     action,
		ObjectType: "restore",
		ObjectID:   job.ID,
		ObjectName: job.ID,
		Result:     result,
		ChangeSummary: map[string]any{
			"status": job.Status,
		},
		Metadata: map[string]any{
			"job_type":           job.JobType,
			"uploaded_file_name": filepath.Base(job.UploadedFilePath),
			"warning_count":      len(job.PrecheckReport.Warnings),
		},
	}
	if job.PrecheckReport.Manifest != nil {
		event.Metadata["backup_id"] = job.PrecheckReport.Manifest.BackupID
		event.Metadata["schema_version"] = job.PrecheckReport.Manifest.SchemaVersion
	}
	if failureReason != "" {
		event.ChangeSummary["failure_reason"] = failureReason
	}
	return event
}

func backupPolicyAuditEvent(policy BackupPolicy) shared.AuditEvent {
	return shared.AuditEvent{
		Module:     "platform_config",
		Action:     "update",
		ObjectType: "backup_policy",
		ObjectID:   policy.ID,
		ObjectName: policy.ID,
		Result:     shared.AuditResultSuccess,
		ChangeSummary: map[string]any{
			"enabled":       policy.Enabled,
			"schedule_type": policy.ScheduleType,
		},
		Metadata: map[string]any{
			"schedule_time":          policy.ScheduleTime,
			"schedule_weekday":       policy.ScheduleWeekday,
			"retention_count":        policy.RetentionCount,
			"retention_days":         policy.RetentionDays,
			"capacity_warning_bytes": policy.CapacityWarningBytes,
		},
	}
}

func backupIDFromRequestPath(r *http.Request, suffix string) (string, error) {
	raw := strings.TrimPrefix(r.URL.Path, "/api/v1/platform/backups/")
	if raw == r.URL.Path {
		return "", httpapi.HTTPError{Status: http.StatusBadRequest, Code: "INVALID_BACKUP_ID", Message: "backup id is required"}
	}
	if suffix != "" {
		if !strings.HasSuffix(raw, suffix) {
			return "", httpapi.HTTPError{Status: http.StatusBadRequest, Code: "INVALID_BACKUP_ID", Message: "backup id is required"}
		}
		raw = strings.TrimSuffix(raw, suffix)
	}
	id, err := url.PathUnescape(strings.Trim(raw, "/"))
	if err != nil {
		return "", httpapi.HTTPError{Status: http.StatusBadRequest, Code: "INVALID_BACKUP_ID", Message: "backup id is invalid"}
	}
	if strings.TrimSpace(id) == "" || strings.Contains(id, "/") || strings.Contains(id, `\`) {
		return "", httpapi.HTTPError{Status: http.StatusBadRequest, Code: "INVALID_BACKUP_ID", Message: "backup id is required"}
	}
	return id, nil
}

func restoreJobIDFromRequestPath(r *http.Request) (string, error) {
	raw := strings.TrimPrefix(r.URL.Path, "/api/v1/platform/restore-jobs/")
	if raw == r.URL.Path {
		return "", httpapi.HTTPError{Status: http.StatusBadRequest, Code: "INVALID_RESTORE_JOB_ID", Message: "restore job id is required"}
	}
	id, err := url.PathUnescape(strings.Trim(raw, "/"))
	if err != nil {
		return "", httpapi.HTTPError{Status: http.StatusBadRequest, Code: "INVALID_RESTORE_JOB_ID", Message: "restore job id is invalid"}
	}
	if strings.TrimSpace(id) == "" || strings.Contains(id, "/") || strings.Contains(id, `\`) {
		return "", httpapi.HTTPError{Status: http.StatusBadRequest, Code: "INVALID_RESTORE_JOB_ID", Message: "restore job id is required"}
	}
	return id, nil
}

func writeBackupError(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusNotFound, Code: "BACKUP_NOT_FOUND", Message: "backup not found"})
		return
	}
	var restoreValidationErr RestoreValidationError
	if errors.As(err, &restoreValidationErr) {
		httpapi.WriteError(w, httpapi.HTTPError{Status: http.StatusBadRequest, Code: "RESTORE_PRECHECK_FAILED", Message: restoreValidationErr.Error()})
		return
	}
	var validationErr BackupPolicyValidationError
	if errors.As(err, &validationErr) {
		httpapi.WriteError(w, httpapi.HTTPError{
			Status:  http.StatusBadRequest,
			Code:    "BACKUP_POLICY_INVALID",
			Message: validationErr.Error(),
			Details: map[string]any{"fields": validationErr.Fields},
		})
		return
	}
	var executionErr RestoreExecutionError
	if errors.As(err, &executionErr) {
		status := http.StatusConflict
		if executionErr.Code == "MAINTENANCE_LOCK_ACTIVE" {
			status = http.StatusServiceUnavailable
		}
		if executionErr.Code == RestoreMaintenanceLockRequiredCode {
			status = http.StatusInternalServerError
		}
		httpapi.WriteError(w, httpapi.HTTPError{Status: status, Code: executionErr.Code, Message: executionErr.Error()})
		return
	}
	httpapi.WriteError(w, err)
}

func firstNonEmptyBackupActor(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
