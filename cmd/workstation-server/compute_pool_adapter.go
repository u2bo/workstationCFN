package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	dbq "workstation-cfn/internal/db"
	servercompute "workstation-cfn/internal/server/compute"
	servershared "workstation-cfn/internal/server/shared"
	servertopology "workstation-cfn/internal/server/topology"
)

func (a *app) computePoolHandlers() servercompute.PoolHandlers {
	membership := a.computePoolMembership()
	return servercompute.PoolHandlers{
		ListPools: func(ctx context.Context) (map[string]any, error) {
			item, err := a.listComputePools(ctx)
			if err != nil {
				return nil, computePoolAPIError(err)
			}
			return item, nil
		},
		CreatePool: func(ctx context.Context, actorID string, req servercompute.PoolRequest) (map[string]any, error) {
			item, err := a.createComputePool(ctx, computePoolRequestFromDomain(req), apiUser{ID: actorID})
			if err != nil {
				return nil, computePoolAPIError(err)
			}
			return item, nil
		},
		GetPool: func(ctx context.Context, poolID string) (map[string]any, error) {
			item, err := a.computePoolDetail(ctx, poolID)
			if err != nil {
				return nil, computePoolAPIError(err)
			}
			return item, nil
		},
		UpdatePool: func(ctx context.Context, poolID string, req servercompute.PoolRequest) (map[string]any, error) {
			item, err := a.updateComputePool(ctx, poolID, computePoolRequestFromDomain(req))
			if err != nil {
				return nil, computePoolAPIError(err)
			}
			return item, nil
		},
		DeletePool: func(ctx context.Context, poolID string) error {
			return computePoolAPIError(a.deleteComputePool(ctx, poolID))
		},
		ListPoolNodes: func(ctx context.Context, poolID string) ([]any, error) {
			nodes, err := a.computePoolNodes(ctx, poolID)
			if err != nil {
				return nil, computePoolAPIError(err)
			}
			items := make([]any, 0, len(nodes))
			for _, node := range nodes {
				items = append(items, node)
			}
			return items, nil
		},
		ReplacePoolNodes: func(ctx context.Context, poolID string, nodeIDs []string) (map[string]any, error) {
			item, err := membership.ReplaceNodes(ctx, poolID, nodeIDs)
			if err != nil {
				return nil, computePoolAPIError(err)
			}
			return item, nil
		},
		AddNode: func(ctx context.Context, poolID, nodeID string) (map[string]any, error) {
			item, err := membership.AddNode(ctx, poolID, nodeID)
			if err != nil {
				return nil, computePoolAPIError(err)
			}
			return item, nil
		},
		RemoveNode: func(ctx context.Context, poolID, nodeID string) (map[string]any, error) {
			item, err := membership.RemoveNode(ctx, poolID, nodeID)
			if err != nil {
				return nil, computePoolAPIError(err)
			}
			return item, nil
		},
	}
}

func (a *app) computePoolRead() servercompute.PoolRead {
	k3s := a.k3sChecker()
	return servercompute.PoolRead{
		DB:              a.sqlDB,
		PoolItem:        computePoolFromStoreRow,
		ResourceSummary: a.computePoolResourceSummary,
		NodeItem: func(_ context.Context, row servercompute.ComputePoolNodeRecord) (map[string]any, error) {
			node, err := a.enrichNode(servercompute.ComputePoolNodeRecordToNodeRecord(row), false, k3s)
			if err != nil {
				return nil, err
			}
			return servertopology.ObjectMap(node)
		},
		TaskItem: func(row servercompute.ComputeTaskRecord) map[string]any {
			return a.computeTaskFromRow(row, false)
		},
		Health: computePoolHealth,
		Admission: func(ctx context.Context, row servercompute.ComputePoolRecord, taskType string) (servercompute.PoolAdmissionResult, error) {
			defaultQueueExists := true
			if strings.TrimSpace(row.DefaultQueueID) != "" {
				queue, err := servercompute.GetComputeQueue(a.sqlDB, row.DefaultQueueID)
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return servercompute.PoolAdmissionResult{}, err
				}
				defaultQueueExists = err == nil && queue.Status == "active"
			}
			return servercompute.EvaluatePoolAdmission(servercompute.PoolAdmissionInput{
				Pool:               servercompute.PoolAdmissionPoolFromRecord(row),
				TaskType:           taskType,
				DefaultQueueExists: defaultQueueExists,
				Now:                time.UnixMilli(contextNow(ctx)),
			}), nil
		},
	}
}

func (a *app) listComputePools(ctx context.Context) (map[string]any, error) {
	return a.computePoolRead().List(ctx)
}

func (a *app) computePoolDetail(ctx context.Context, poolID string) (map[string]any, error) {
	return a.computePoolRead().Detail(ctx, poolID)
}

func (a *app) computePoolNodes(ctx context.Context, poolID string) ([]map[string]any, error) {
	return a.computePoolRead().Nodes(ctx, poolID)
}

func (a *app) computePoolManagement() servercompute.PoolManagement {
	return servercompute.PoolManagement{
		DB: a.sqlDB,
		Now: func(ctx context.Context) int64 {
			return contextNow(ctx)
		},
		NewID: func(prefix string) string {
			return mustID(prefix)
		},
		Detail: func(ctx context.Context, id string) (map[string]any, error) {
			return a.computePoolDetail(ctx, id)
		},
		DeleteReferences: a.computePoolDeleteReferences,
	}
}

func (a *app) createComputePool(ctx context.Context, req computePoolRequest, user apiUser) (map[string]any, error) {
	return a.computePoolManagement().CreatePool(ctx, computePoolRequestToDomain(req), user.ID)
}

func (a *app) updateComputePool(ctx context.Context, id string, req computePoolRequest) (map[string]any, error) {
	return a.computePoolManagement().UpdatePool(ctx, id, computePoolRequestToDomain(req))
}

func (a *app) deleteComputePool(ctx context.Context, id string) error {
	return a.computePoolManagement().DeletePool(ctx, id)
}

func (a *app) computePoolMembership() servercompute.PoolMembership {
	return servercompute.PoolMembership{
		DB: a.sqlDB,
		Now: func(ctx context.Context) int64 {
			return contextNow(ctx)
		},
		Detail: func(ctx context.Context, poolID string) (map[string]any, error) {
			return a.computePoolDetail(ctx, poolID)
		},
	}
}

func (a *app) computePoolDeleteReferences(ctx context.Context, poolID string) (computePoolDeleteReferences, error) {
	return a.computePoolGovernanceRuntime().DeleteReferences(ctx, poolID)
}

func (a *app) countActiveComputeTasksByPool(ctx context.Context, poolID string) (int64, error) {
	return a.computePoolGovernanceRuntime().CountActiveTasks(ctx, poolID)
}

func (a *app) computePoolGovernanceAvailability(ctx context.Context, poolID string) (bool, map[string]any, error) {
	return a.computePoolGovernanceRuntime().Availability(ctx, poolID)
}

func (a *app) ensureNodeInDefaultComputePool(ctx context.Context, nodeID string) error {
	return a.computePoolGovernanceRuntime().EnsureNodeInDefaultPool(ctx, nodeID)
}

func (a *app) computePoolGovernanceRuntime() servercompute.PoolGovernanceRuntime {
	return servercompute.NewDBPoolGovernanceRuntime(a.sqlDB, contextNow)
}

func (a *app) computePoolResourceSummary(ctx context.Context, poolID string) (map[string]any, error) {
	nodes, err := a.computePoolNodes(ctx, poolID)
	if err != nil {
		return nil, err
	}
	return a.computePoolResourceSummaryRuntime().Summarize(ctx, poolID, computePoolResourceSummaryNodesFromMaps(nodes))
}

func (a *app) computePoolResourceSummaryRuntime() servercompute.PoolResourceSummaryRuntime {
	return servercompute.NewDBPoolResourceSummaryRuntime(
		func(ctx context.Context, poolID string) (int64, error) {
			return servercompute.CountActiveTasksForPool(a.sqlDB, poolID)
		},
		a.computeNodeCapacity,
		a.activeComputeReservationUsage,
	)
}

func computePoolResourceSummaryNodesFromMaps(nodes []map[string]any) []servercompute.PoolResourceSummaryNode {
	items := make([]servercompute.PoolResourceSummaryNode, 0, len(nodes))
	for _, node := range nodes {
		items = append(items, servercompute.DerivePoolResourceSummaryNode(
			servershared.StringValue(node["id"]),
			servershared.StringValue(node["status"]),
			servershared.StringValue(node["scheduling_state"]),
			servershared.StringValue(node["node_role"]),
			servercompute.BoolValue(node["k8s_ready"]),
			mapValue(node["scheduler_status"]),
		))
	}
	return items
}

func computePoolFromStoreRow(row servercompute.ComputePoolRecord) map[string]any {
	return map[string]any{
		"id":                    row.ID,
		"name":                  row.Name,
		"description":           row.Description,
		"pool_type":             row.PoolType,
		"status":                row.Status,
		"max_active_tasks":      intPtrValue(row.MaxActiveTasks),
		"labels":                servercompute.JSONAny(row.LabelsJSON, map[string]any{}),
		"schedulable":           row.Schedulable,
		"maintenance_enabled":   row.MaintenanceEnabled,
		"maintenance_starts_at": nullableText(row.MaintenanceStartsAt),
		"maintenance_ends_at":   nullableText(row.MaintenanceEndsAt),
		"allowed_task_types":    servercompute.JSONAny(row.AllowedTaskTypesJSON, []any{}),
		"default_queue_id":      nullableText(row.DefaultQueueID),
		"admission_rules":       servercompute.JSONAny(row.AdmissionRulesJSON, map[string]any{}),
		"resource_mapping":      servercompute.JSONAny(row.ResourceMappingJSON, map[string]any{}),
		"created_by":            row.CreatedBy,
		"created_at":            iso(row.CreatedAt),
		"updated_at":            iso(row.UpdatedAt),
	}
}

func computePoolFromRow(row dbq.ComputePool) map[string]any {
	return map[string]any{
		"id":                    row.ID,
		"name":                  row.Name,
		"description":           row.Description,
		"pool_type":             row.PoolType,
		"status":                row.Status,
		"max_active_tasks":      nullInt(row.MaxActiveTasks),
		"labels":                servercompute.JSONAny(row.LabelsJson, map[string]any{}),
		"schedulable":           row.Schedulable != 0,
		"maintenance_enabled":   row.MaintenanceEnabled != 0,
		"maintenance_starts_at": servershared.NullStringValue(row.MaintenanceStartsAt),
		"maintenance_ends_at":   servershared.NullStringValue(row.MaintenanceEndsAt),
		"allowed_task_types":    servercompute.JSONAny(row.AllowedTaskTypesJson, []any{}),
		"default_queue_id":      servershared.NullStringValue(row.DefaultQueueID),
		"admission_rules":       servercompute.JSONAny(row.AdmissionRulesJson, map[string]any{}),
		"resource_mapping":      servercompute.JSONAny(row.ResourceMappingJson, map[string]any{}),
		"created_by":            servershared.NullStringValue(row.CreatedBy),
		"created_at":            iso(row.CreatedAt),
		"updated_at":            iso(row.UpdatedAt),
	}
}

func computePoolRequestToDomain(req computePoolRequest) servercompute.PoolRequest {
	return servercompute.PoolRequest{
		Name:                req.Name,
		Description:         req.Description,
		PoolType:            req.PoolType,
		Status:              req.Status,
		MaxActiveTasks:      req.MaxActiveTasks,
		Labels:              req.Labels,
		Schedulable:         req.Schedulable,
		MaintenanceEnabled:  req.MaintenanceEnabled,
		MaintenanceStartsAt: req.MaintenanceStartsAt,
		MaintenanceEndsAt:   req.MaintenanceEndsAt,
		AllowedTaskTypes:    req.AllowedTaskTypes,
		DefaultQueueID:      req.DefaultQueueID,
		AdmissionRules:      req.AdmissionRules,
		ResourceMapping:     req.ResourceMapping,
	}
}

func computePoolRequestFromDomain(req servercompute.PoolRequest) computePoolRequest {
	return computePoolRequest{
		Name:                req.Name,
		Description:         req.Description,
		PoolType:            req.PoolType,
		Status:              req.Status,
		MaxActiveTasks:      req.MaxActiveTasks,
		Labels:              req.Labels,
		Schedulable:         req.Schedulable,
		MaintenanceEnabled:  req.MaintenanceEnabled,
		MaintenanceStartsAt: req.MaintenanceStartsAt,
		MaintenanceEndsAt:   req.MaintenanceEndsAt,
		AllowedTaskTypes:    req.AllowedTaskTypes,
		DefaultQueueID:      req.DefaultQueueID,
		AdmissionRules:      req.AdmissionRules,
		ResourceMapping:     req.ResourceMapping,
	}
}

func intPtrValue(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableText(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func computePoolHealth(pool map[string]any) string {
	return servercompute.PoolHealth(pool)
}

func computePoolHTTPError(err error) error {
	if err == nil {
		return nil
	}
	var apiErr httpError
	if errors.As(err, &apiErr) {
		return apiErr
	}
	if errors.Is(err, sql.ErrNoRows) {
		return httpError{status: http.StatusNotFound, code: "NOT_FOUND", message: "compute pool not found"}
	}
	var validationErr servercompute.RequestValidationError
	if !errors.As(err, &validationErr) {
		return err
	}
	status := http.StatusBadRequest
	switch validationErr.Code {
	case "NOT_FOUND":
		status = http.StatusNotFound
	case servercompute.PoolGuardPoolNotEmpty, servercompute.PoolGuardPoolInUseByQueue, servercompute.PoolGuardPoolInUseByService, servercompute.PoolGuardPoolInUseByTask,
		servercompute.PoolGuardPoolNotActive, servercompute.PoolGuardNodeHasReservation:
		status = http.StatusConflict
	case servercompute.PoolGuardControlPlaneNode:
		status = http.StatusBadRequest
	}
	code := validationErr.Code
	if code == "" {
		code = "VALIDATION_FAILED"
	}
	return httpError{status: status, code: code, message: validationErr.Message}
}
