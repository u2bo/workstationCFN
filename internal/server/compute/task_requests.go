package compute

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

func NormalizeTaskRequest(_ context.Context, sqlDB *sql.DB, req TaskRequest) (TaskRequest, error) {
	req.QueueID = strings.TrimSpace(req.QueueID)
	req.NodeID = strings.TrimSpace(req.NodeID)
	req.PoolID = strings.TrimSpace(req.PoolID)

	queue, err := ResolveTaskQueue(sqlDB, req.QueueID)
	if err != nil {
		return req, err
	}
	req.QueueID = queue.ID

	if queue.ComputePoolID != "" && req.PoolID != "" && req.PoolID != queue.ComputePoolID {
		return req, RequestValidationError{Code: "QUEUE_POOL_CONFLICT", Message: "task compute pool conflicts with selected queue"}
	}
	if queue.ComputePoolID != "" {
		queuePoolID := queue.ComputePoolID
		if req.NodeID != "" {
			pool, err := GetComputePoolForNode(sqlDB, req.NodeID)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return req, RequestValidationError{Code: "QUEUE_POOL_CONFLICT", Message: "selected node is outside the queue compute pool"}
				}
				return req, err
			}
			if pool.ID != queuePoolID {
				return req, RequestValidationError{Code: "QUEUE_POOL_CONFLICT", Message: "selected node is outside the queue compute pool"}
			}
		}
		if req.PoolID == "" && req.NodeID == "" {
			req.PoolID = queuePoolID
		}
	}

	req.SchedulingMode = NormalizeSchedulingMode(req.SchedulingMode, req.NodeID, req.PoolID)
	switch req.SchedulingMode {
	case "auto":
		req.NodeID = ""
		req.PoolID = ""
	case "node":
		req.PoolID = ""
		if req.NodeID == "" {
			return req, RequestValidationError{Code: "VALIDATION_ERROR", Message: "node_id is required for node scheduling"}
		}
	case "pool":
		req.NodeID = ""
		if req.PoolID == "" {
			return req, RequestValidationError{Code: "VALIDATION_ERROR", Message: "pool_id is required for pool scheduling"}
		}
		pool, err := GetComputePool(sqlDB, req.PoolID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return req, RequestValidationError{Code: "NOT_FOUND", Message: "compute pool not found"}
			}
			return req, err
		}
		if pool.Status != "active" {
			return req, RequestValidationError{Code: "POOL_NOT_ACTIVE", Message: "compute pool is not active"}
		}
	default:
		return req, RequestValidationError{Code: "VALIDATION_ERROR", Message: "invalid scheduling_mode"}
	}

	return req, nil
}

func NormalizeTaskRequestWithDB(sqlDB *sql.DB) func(context.Context, TaskRequest) (TaskRequest, error) {
	return func(ctx context.Context, req TaskRequest) (TaskRequest, error) {
		return NormalizeTaskRequest(ctx, sqlDB, req)
	}
}

func PrepareTaskRequestWithDB(sqlDB *sql.DB) func(context.Context, TaskRequest) (ComputeTaskTemplateRecord, map[string]any, map[string]any, error) {
	return func(_ context.Context, req TaskRequest) (ComputeTaskTemplateRecord, map[string]any, map[string]any, error) {
		return PrepareTaskRequest(sqlDB, req)
	}
}

func NormalizeTaskProcessRequestWithDB(sqlDB *sql.DB) func(context.Context, TaskProcessRequest) (TaskProcessRequest, error) {
	return func(ctx context.Context, req TaskProcessRequest) (TaskProcessRequest, error) {
		normalized, err := NormalizeTaskRequest(ctx, sqlDB, TaskRequest{
			TemplateID:      req.TemplateID,
			QueueID:         req.QueueID,
			NodeID:          req.NodeID,
			PoolID:          req.PoolID,
			SchedulingMode:  req.SchedulingMode,
			Parameters:      req.Parameters,
			ResourceRequest: req.ResourceRequest,
		})
		if err != nil {
			return TaskProcessRequest{}, err
		}
		return TaskProcessRequest{
			TemplateID:      normalized.TemplateID,
			QueueID:         normalized.QueueID,
			NodeID:          normalized.NodeID,
			PoolID:          normalized.PoolID,
			SchedulingMode:  normalized.SchedulingMode,
			Parameters:      normalized.Parameters,
			ResourceRequest: normalized.ResourceRequest,
		}, nil
	}
}

func PrepareTaskRequest(sqlDB *sql.DB, req TaskRequest) (ComputeTaskTemplateRecord, map[string]any, map[string]any, error) {
	templateID := strings.TrimSpace(req.TemplateID)
	if templateID == "" {
		return ComputeTaskTemplateRecord{}, nil, nil, RequestValidationError{Code: "VALIDATION_ERROR", Message: "template_id is required"}
	}
	template, err := GetComputeTaskTemplate(sqlDB, templateID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ComputeTaskTemplateRecord{}, nil, nil, RequestValidationError{Code: "NOT_FOUND", Message: "compute task template not found"}
		}
		return ComputeTaskTemplateRecord{}, nil, nil, err
	}
	params := mergeTaskRequestMaps(JSONMap(template.DefaultValuesJSON), req.Parameters)
	resourceRequest := mergeTaskRequestMaps(JSONMap(template.ResourceRequirementsJSON), req.ResourceRequest)
	resourceRequest, err = ApplyTaskGPUResourceMapping(sqlDB, req, resourceRequest)
	if err != nil {
		return ComputeTaskTemplateRecord{}, nil, nil, err
	}
	return template, params, resourceRequest, nil
}

func ApplyTaskGPUResourceMapping(sqlDB *sql.DB, req TaskRequest, resourceRequest map[string]any) (map[string]any, error) {
	if TaskGPUCount(resourceRequest) <= 0 || taskResourceNameIsExplicit(resourceRequest) {
		return resourceRequest, nil
	}
	poolID := strings.TrimSpace(req.PoolID)
	if poolID == "" && strings.TrimSpace(req.NodeID) != "" {
		pool, err := GetComputePoolForNode(sqlDB, req.NodeID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return resourceRequest, nil
			}
			return nil, err
		}
		poolID = pool.ID
	}
	if poolID == "" {
		return resourceRequest, nil
	}
	pool, err := GetComputePool(sqlDB, poolID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return resourceRequest, nil
		}
		return nil, err
	}
	name := strings.TrimSpace(stringValue(JSONMap(pool.ResourceMappingJSON)["gpu_runtime_resource_name"]))
	if name == "" {
		return resourceRequest, nil
	}
	next := mergeTaskRequestMaps(resourceRequest, map[string]any{"gpu_runtime_resource_name": name})
	return next, nil
}

func taskResourceNameIsExplicit(resourceRequest map[string]any) bool {
	for _, key := range []string{"gpu_runtime_resource_name", "runtime_resource_name", "resource_name"} {
		if strings.TrimSpace(stringValue(resourceRequest[key])) != "" {
			return true
		}
	}
	return false
}

func ResolveTaskQueue(sqlDB *sql.DB, queueID string) (QueueRecord, error) {
	if strings.TrimSpace(queueID) == "" {
		queue, err := GetDefaultComputeQueue(sqlDB)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return QueueRecord{}, RequestValidationError{Code: "DEFAULT_QUEUE_MISSING", Message: "default compute queue is missing"}
			}
			return QueueRecord{}, err
		}
		return queue, nil
	}
	queue, err := GetComputeQueue(sqlDB, queueID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return QueueRecord{}, RequestValidationError{Code: "QUEUE_NOT_FOUND", Message: "compute queue not found"}
		}
		return QueueRecord{}, err
	}
	return queue, nil
}

func mergeTaskRequestMaps(base, override map[string]any) map[string]any {
	result := map[string]any{}
	for key, value := range base {
		result[key] = value
	}
	for key, value := range override {
		result[key] = value
	}
	return result
}
