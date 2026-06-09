package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	servercompute "workstation-cfn/internal/server/compute"
)

func (a *app) computeQueueHandlers() servercompute.QueueHandlers {
	return servercompute.QueueHandlers{
		AuditRecorder: a.auditRecorder(),
		ListQueues: func(ctx context.Context) (map[string]any, error) {
			return a.listComputeQueues(ctx)
		},
		CreateQueue: func(ctx context.Context, req servercompute.QueueRequest) (map[string]any, error) {
			item, err := a.createComputeQueue(ctx, computeQueueRequestFromDomain(req))
			if err != nil {
				return nil, computeQueueAPIError(err)
			}
			return item, nil
		},
		GetQueue: func(ctx context.Context, queueID string) (map[string]any, error) {
			item, err := a.computeQueueDetail(ctx, queueID)
			if err != nil {
				return nil, computeQueueAPIError(err)
			}
			return item, nil
		},
		UpdateQueue: func(ctx context.Context, queueID string, req servercompute.QueueRequest) (map[string]any, error) {
			item, err := a.updateComputeQueue(ctx, queueID, computeQueueRequestFromDomain(req))
			if err != nil {
				return nil, computeQueueAPIError(err)
			}
			return item, nil
		},
		SetQueueStatus: func(ctx context.Context, queueID, status string) (map[string]any, error) {
			item, err := a.setComputeQueueStatus(ctx, queueID, status)
			if err != nil {
				return nil, computeQueueAPIError(err)
			}
			return item, nil
		},
		DeleteQueue: func(ctx context.Context, queueID string) error {
			return computeQueueAPIError(a.deleteComputeQueue(ctx, queueID))
		},
	}
}

func (a *app) computeQueueRead() servercompute.QueueRead {
	return servercompute.QueueRead{
		DB: a.sqlDB,
		TaskResponse: func(row servercompute.ComputeTaskRecord) map[string]any {
			return a.computeTaskFromRow(row, false)
		},
	}
}

func (a *app) listComputeQueues(ctx context.Context) (map[string]any, error) {
	return a.computeQueueRead().List(ctx)
}

func (a *app) computeQueueDetail(ctx context.Context, queueID string) (map[string]any, error) {
	return a.computeQueueRead().Detail(ctx, queueID)
}

func (a *app) computeQueueManagement() servercompute.QueueManagement {
	return servercompute.QueueManagement{
		DB: a.sqlDB,
		Now: func(ctx context.Context) int64 {
			return contextNow(ctx)
		},
		NewID: func(prefix string) string {
			return mustID(prefix)
		},
		Detail: func(ctx context.Context, id string) (map[string]any, error) {
			return a.computeQueueDetail(ctx, id)
		},
	}
}

func (a *app) createComputeQueue(ctx context.Context, req computeQueueRequest) (map[string]any, error) {
	return a.computeQueueManagement().CreateQueue(ctx, computeQueueRequestToDomain(req))
}

func (a *app) updateComputeQueue(ctx context.Context, id string, req computeQueueRequest) (map[string]any, error) {
	return a.computeQueueManagement().UpdateQueue(ctx, id, computeQueueRequestToDomain(req))
}

func (a *app) setComputeQueueStatus(ctx context.Context, id, status string) (map[string]any, error) {
	return a.computeQueueManagement().SetQueueStatus(ctx, id, status)
}

func (a *app) deleteComputeQueue(ctx context.Context, id string) error {
	return a.computeQueueManagement().DeleteQueue(ctx, id)
}

func computeQueueHTTPError(err error) error {
	if err == nil {
		return nil
	}
	var apiErr httpError
	if errors.As(err, &apiErr) {
		return apiErr
	}
	if errors.Is(err, sql.ErrNoRows) {
		return httpError{status: http.StatusNotFound, code: "NOT_FOUND", message: "compute queue not found"}
	}
	var validationErr servercompute.RequestValidationError
	if !errors.As(err, &validationErr) {
		return err
	}
	status := http.StatusBadRequest
	switch validationErr.Code {
	case "NOT_FOUND":
		status = http.StatusNotFound
	case "DEFAULT_QUEUE_PROTECTED":
		status = http.StatusBadRequest
	case "QUEUE_EMPTY_REQUIRED":
		status = http.StatusConflict
	}
	code := validationErr.Code
	if code == "" {
		code = "VALIDATION_FAILED"
	}
	return httpError{status: status, code: code, message: validationErr.Message}
}
