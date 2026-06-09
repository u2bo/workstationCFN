package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	dbq "workstation-cfn/internal/db"
	servercompute "workstation-cfn/internal/server/compute"
	serveriam "workstation-cfn/internal/server/iam"
)

type computeQuotaUsage = servercompute.QuotaUsage

func (a *app) computeQuotaHandlers() servercompute.QuotaHandlers {
	return servercompute.QuotaHandlers{
		AuditRecorder: a.auditRecorder(),
		ListQuotas: func(ctx context.Context) (map[string]any, error) {
			item, err := a.listComputeQuotas(ctx)
			if err != nil {
				return nil, computeQuotaAPIError(err)
			}
			return item, nil
		},
		CreateQuota: func(ctx context.Context, actorID string, req servercompute.QuotaRequest) (map[string]any, error) {
			item, err := a.createComputeQuota(ctx, computeQuotaRequestFromDomain(req), apiUser{ID: actorID})
			if err != nil {
				return nil, computeQuotaAPIError(err)
			}
			return item, nil
		},
		GetQuota: func(ctx context.Context, quotaID string) (map[string]any, error) {
			item, err := a.computeQuotaDetail(ctx, quotaID)
			if err != nil {
				return nil, computeQuotaAPIError(err)
			}
			return item, nil
		},
		UpdateQuota: func(ctx context.Context, quotaID string, req servercompute.QuotaRequest) (map[string]any, error) {
			item, err := a.updateComputeQuota(ctx, quotaID, computeQuotaRequestFromDomain(req))
			if err != nil {
				return nil, computeQuotaAPIError(err)
			}
			return item, nil
		},
		DeleteQuota: func(ctx context.Context, quotaID string) error {
			return computeQuotaAPIError(a.deleteComputeQuota(ctx, quotaID))
		},
	}
}

func (a *app) computeQuotaReader() servercompute.QuotaReader {
	return servercompute.QuotaReader{
		DB: a.sqlDB,
		ResolveSubjectName: func(ctx context.Context, subjectID string) (string, error) {
			user, err := serveriam.GetUserSummary(a.sqlDB, subjectID)
			if err != nil {
				return "", err
			}
			return firstNonEmpty(user.DisplayName, user.Username), nil
		},
		TaskResponse: func(row servercompute.ComputeTaskRecord) map[string]any {
			return a.computeTaskFromRow(row, false)
		},
	}
}

func (a *app) listComputeQuotas(ctx context.Context) (map[string]any, error) {
	return a.computeQuotaReader().List(ctx)
}

func (a *app) computeQuotaDetail(ctx context.Context, id string) (map[string]any, error) {
	return a.computeQuotaReader().Detail(ctx, id)
}

func (a *app) computeQuotaManagement() servercompute.QuotaManagement {
	return servercompute.QuotaManagement{
		DB: a.sqlDB,
		Now: func(ctx context.Context) int64 {
			return contextNow(ctx)
		},
		NewID: func(prefix string) string {
			return mustID(prefix)
		},
		Detail: a.computeQuotaDetail,
		SubjectExists: func(ctx context.Context, subjectID string) (bool, error) {
			return a.quotaSubjectExists(ctx, subjectID)
		},
	}
}

func (a *app) createComputeQuota(ctx context.Context, req computeQuotaRequest, user apiUser) (map[string]any, error) {
	return a.computeQuotaManagement().CreateQuota(ctx, computeQuotaRequestToDomain(req), user.ID)
}

func (a *app) updateComputeQuota(ctx context.Context, id string, req computeQuotaRequest) (map[string]any, error) {
	return a.computeQuotaManagement().UpdateQuota(ctx, id, computeQuotaRequestToDomain(req))
}

func (a *app) deleteComputeQuota(ctx context.Context, id string) error {
	return a.computeQuotaManagement().DeleteQuota(ctx, id)
}

func (a *app) computeQuotaAvailability() servercompute.QuotaAvailability {
	return servercompute.QuotaAvailability{
		DB: a.sqlDB,
		ResolveSubjectName: func(ctx context.Context, subjectID string) (string, error) {
			user, err := serveriam.GetUserSummary(a.sqlDB, subjectID)
			if err != nil {
				return "", err
			}
			return firstNonEmpty(user.DisplayName, user.Username), nil
		},
	}
}

func (a *app) computeQuotaAvailabilityForTask(ctx context.Context, task servercompute.ComputeTaskRecord, resource servercompute.ResourceRequest, queueID, poolID string) (servercompute.TaskQuotaCheck, error) {
	return a.computeQuotaAvailability().CheckTask(ctx, task, resource, queueID, poolID)
}

func (a *app) quotaSubjectExists(_ context.Context, subjectID string) (bool, error) {
	if _, err := serveriam.GetUserSummary(a.sqlDB, subjectID); err != nil {
		return false, err
	}
	return true, nil
}

func computeQuotaPolicyCheck(row dbq.ComputeQuotaPolicy, usage computeQuotaUsage, resource computeResourceRequest) map[string]any {
	return servercompute.QuotaPolicyCheck(servercompute.DBQuotaPolicyToQuotaPolicy(row), usage, servercompute.ResourceRequest{
		DeviceType:  resource.DeviceType,
		CPUMilli:    resource.CPUMilli,
		MemoryBytes: resource.MemoryBytes,
		GPUCount:    resource.GPUCount,
		NPUCount:    resource.NPUCount,
	})
}

func computeQuotaRequestToDomain(req computeQuotaRequest) servercompute.QuotaRequest {
	return servercompute.QuotaRequest{
		Name:           req.Name,
		Description:    req.Description,
		SubjectType:    req.SubjectType,
		SubjectID:      req.SubjectID,
		ScopeType:      req.ScopeType,
		QueueID:        req.QueueID,
		PoolID:         req.PoolID,
		MaxActiveTasks: req.MaxActiveTasks,
		MaxQueuedTasks: req.MaxQueuedTasks,
		MaxGPUCount:    req.MaxGPUCount,
		MaxNPUCount:    req.MaxNPUCount,
		MaxCPUMilli:    req.MaxCPUMilli,
		MaxMemoryBytes: req.MaxMemoryBytes,
		Status:         req.Status,
	}
}

func computeQuotaRequestFromDomain(req servercompute.QuotaRequest) computeQuotaRequest {
	return computeQuotaRequest{
		Name:           req.Name,
		Description:    req.Description,
		SubjectType:    req.SubjectType,
		SubjectID:      req.SubjectID,
		ScopeType:      req.ScopeType,
		QueueID:        req.QueueID,
		PoolID:         req.PoolID,
		MaxActiveTasks: req.MaxActiveTasks,
		MaxQueuedTasks: req.MaxQueuedTasks,
		MaxGPUCount:    req.MaxGPUCount,
		MaxNPUCount:    req.MaxNPUCount,
		MaxCPUMilli:    req.MaxCPUMilli,
		MaxMemoryBytes: req.MaxMemoryBytes,
		Status:         req.Status,
	}
}

func computeRequestValidationHTTPError(err error) error {
	var validationErr servercompute.RequestValidationError
	if errors.As(err, &validationErr) {
		code := validationErr.Code
		if code == "" {
			code = "VALIDATION_FAILED"
		}
		return httpError{status: http.StatusBadRequest, code: code, message: validationErr.Message}
	}
	return httpError{status: http.StatusBadRequest, code: "VALIDATION_FAILED", message: err.Error()}
}

func computeQuotaHTTPError(err error) error {
	if err == nil {
		return nil
	}
	var validationErr servercompute.RequestValidationError
	if errors.As(err, &validationErr) {
		status := http.StatusBadRequest
		switch validationErr.Code {
		case "NOT_FOUND":
			status = http.StatusNotFound
		case "QUOTA_POLICY_CONFLICT":
			status = http.StatusConflict
		}
		return httpError{status: status, code: validationErr.Code, message: validationErr.Message}
	}
	var apiErr httpError
	if errors.As(err, &apiErr) {
		return apiErr
	}
	if errors.Is(err, sql.ErrNoRows) {
		return httpError{status: http.StatusNotFound, code: "QUOTA_POLICY_NOT_FOUND", message: "compute quota policy not found"}
	}
	if strings.Contains(strings.ToLower(err.Error()), "unique") {
		return httpError{status: http.StatusConflict, code: "QUOTA_POLICY_CONFLICT", message: "active quota policy already exists for subject and scope"}
	}
	return err
}
