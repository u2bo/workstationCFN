package main

import (
	"context"

	servercompute "workstation-cfn/internal/server/compute"
)

func (a *app) computeTaskHandlers() servercompute.TaskHandlers {
	return servercompute.TaskHandlers{
		DB:            a.sqlDB,
		AuditRecorder: a.auditRecorder(),
		ListTemplates: func() ([]map[string]any, error) {
			rows, err := servercompute.ListComputeTaskTemplates(a.sqlDB)
			if err != nil {
				return nil, err
			}
			items := make([]map[string]any, 0, len(rows))
			for _, row := range rows {
				items = append(items, servercompute.ComputeTaskTemplateResponseFromRecord(row))
			}
			return items, nil
		},
		Overview: func(ctx context.Context) (map[string]any, error) {
			return a.computeTasksOverview(ctx)
		},
		Validate: func(ctx context.Context, req servercompute.TaskRequest) (any, error) {
			return a.validateComputeTask(ctx, computeTaskRequest(req))
		},
		ListTasks: func(page, pageSize int) ([]map[string]any, error) {
			return a.listComputeTasks(page, pageSize)
		},
		CreateTask: func(ctx context.Context, actorID string, req servercompute.TaskRequest) (map[string]any, error) {
			return a.createComputeTask(ctx, computeTaskRequest(req), apiUser{ID: actorID})
		},
		GetTask: func(ctx context.Context, taskID string) (map[string]any, error) {
			return a.computeTaskDetail(ctx, taskID)
		},
		DeleteTask: func(ctx context.Context, taskID string) error {
			return servercompute.SoftDeleteComputeTask(ctx, a.sqlDB, taskID, contextNow(ctx))
		},
		Logs: func(ctx context.Context, taskID string, tail int) ([]map[string]any, error) {
			return a.computeTaskLogs(ctx, taskID, tail)
		},
		CancelTask: func(ctx context.Context, taskID string) (map[string]any, error) {
			return a.cancelComputeTask(ctx, taskID)
		},
		UpdateTaskPriority: func(ctx context.Context, taskID string, req servercompute.TaskPriorityRequest) (map[string]any, error) {
			return a.updateComputeTaskPriority(ctx, taskID, computeTaskPriorityRequest(req))
		},
		RetryTask: func(ctx context.Context, taskID string, req servercompute.TaskRetryRequest) (map[string]any, error) {
			return a.retryComputeTask(ctx, taskID, computeTaskRetryRequest(req))
		},
	}
}

func (a *app) computeTaskRead() servercompute.TaskRead {
	return servercompute.TaskRead{
		DB:          a.sqlDB,
		RuntimeRead: a.computeTaskRuntimeRead(),
		NowMillis: func() int64 {
			return contextNow(context.Background())
		},
		QueueMap: func(row servercompute.QueueRecord) map[string]any {
			return map[string]any{
				"id":               row.ID,
				"name":             row.Name,
				"description":      row.Description,
				"status":           row.Status,
				"priority":         row.Priority,
				"max_active_tasks": row.MaxActiveTasks,
				"compute_pool_id":  row.ComputePoolID,
				"is_default":       row.IsDefault,
				"created_at":       iso(row.CreatedAt),
				"updated_at":       iso(row.UpdatedAt),
			}
		},
		TemplateMap: func(row servercompute.ComputeTaskTemplateRecord) map[string]any {
			return servercompute.ComputeTaskTemplateResponseFromRecord(row)
		},
		NodeMap: func(ctx context.Context, nodeID string) (map[string]any, error) {
			node, err := a.nodeDetail(nodeID)
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"id":        node.ID,
				"name":      node.Name,
				"node_type": node.NodeType,
				"node_role": node.NodeRole,
				"status":    node.Status,
			}, nil
		},
		PoolMap: computePoolFromStoreRow,
	}
}

func (a *app) listComputeTasks(page, pageSize int) ([]map[string]any, error) {
	return a.computeTaskRead().List(contextBackground(), page, pageSize)
}

func (a *app) computeTaskDetail(ctx context.Context, taskID string) (map[string]any, error) {
	return a.computeTaskRead().Detail(ctx, taskID)
}

func (a *app) computeTaskFromRow(row servercompute.ComputeTaskRecord, detail bool) map[string]any {
	return a.computeTaskRead().FromRecord(context.Background(), row, detail)
}

func (a *app) computeTasksOverview(ctx context.Context) (map[string]any, error) {
	return servercompute.TaskOverviewRead{
		DB: a.sqlDB,
		SchedulerConfig: func(ctx context.Context) (servercompute.SchedulerConfig, error) {
			return a.computeSchedulerConfig(ctx)
		},
		ActiveTaskCount: func(ctx context.Context) (int64, error) {
			return a.countActiveComputeTasks(ctx)
		},
		RecentTaskMap: func(row servercompute.ComputeTaskRecord) map[string]any {
			return a.computeTaskFromRow(row, false)
		},
	}.Overview(ctx, 5)
}

func (a *app) prepareComputeTaskRequest(ctx context.Context, req computeTaskRequest) (servercompute.ComputeTaskTemplateRecord, map[string]any, map[string]any, error) {
	_ = ctx
	templateRecord, params, resourceRequest, err := servercompute.PrepareTaskRequest(a.sqlDB, servercompute.TaskRequest(req))
	if err != nil {
		return servercompute.ComputeTaskTemplateRecord{}, nil, nil, servercompute.TaskRequestAPIError(err)
	}
	return templateRecord, params, resourceRequest, nil
}

func (a *app) normalizeComputeTaskRequest(ctx context.Context, req computeTaskRequest) (computeTaskRequest, error) {
	normalized, err := servercompute.NormalizeTaskRequest(ctx, a.sqlDB, servercompute.TaskRequest(req))
	if err != nil {
		return req, servercompute.TaskRequestAPIError(err)
	}
	return computeTaskRequest(normalized), nil
}

func (a *app) computeQueueForRequest(_ context.Context, queueID string) (servercompute.QueueRecord, error) {
	queue, err := servercompute.ResolveTaskQueue(a.sqlDB, queueID)
	if err != nil {
		return servercompute.QueueRecord{}, servercompute.TaskRequestAPIError(err)
	}
	return queue, nil
}

func (a *app) validateComputeTask(ctx context.Context, req computeTaskRequest) (any, error) {
	normalized, err := a.normalizeComputeTaskRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	template, params, resourceRequest, err := a.prepareComputeTaskRequest(ctx, normalized)
	if err != nil {
		return nil, err
	}
	return a.previewComputeSchedule(ctx, normalized, template, params, resourceRequest)
}

func (a *app) computeTaskSubmission() servercompute.TaskSubmission {
	return servercompute.NewTaskSubmission(servercompute.TaskSubmissionConfig{
		DB: a.sqlDB,
		RunnerType: func() string {
			return a.computeRunner.RunnerType()
		},
		Now: func(ctx context.Context) int64 {
			return contextNow(ctx)
		},
		NewID: func(prefix string) string {
			return mustID(prefix)
		},
		Detail: func(ctx context.Context, taskID string) (map[string]any, error) {
			return a.computeTaskDetail(ctx, taskID)
		},
		DefaultCommand:   servercompute.DefaultTaskCommand,
		NormalizeRequest: servercompute.NormalizeTaskRequestWithDB(a.sqlDB),
		PrepareRequest:   servercompute.PrepareTaskRequestWithDB(a.sqlDB),
		PreviewSchedule: func(ctx context.Context, req servercompute.TaskRequest, template servercompute.ComputeTaskTemplateRecord, params, resourceRequest map[string]any) (servercompute.SchedulePreview, error) {
			return a.previewComputeSchedule(ctx, computeTaskRequest(req), template, params, resourceRequest)
		},
	})
}

func (a *app) createComputeTask(ctx context.Context, req computeTaskRequest, user apiUser) (map[string]any, error) {
	task, err := a.computeTaskSubmission().CreateTask(ctx, servercompute.TaskRequest(req), user.ID)
	if err != nil {
		return nil, servercompute.TaskSubmissionAPIError(err)
	}
	return task, nil
}

func (a *app) updateComputeTaskPriority(ctx context.Context, taskID string, req computeTaskPriorityRequest) (map[string]any, error) {
	task, err := a.computeTaskSubmission().UpdateTaskPriority(ctx, taskID, servercompute.TaskPriorityRequest(req))
	if err != nil {
		return nil, servercompute.TaskSubmissionAPIError(err)
	}
	return task, nil
}

func computeTaskReservationFromStore(record servercompute.ReservationRecord) map[string]any {
	var releasedAt any
	if record.ReleasedAt != nil {
		releasedAt = iso(*record.ReleasedAt)
	}
	return map[string]any{
		"id":           record.ID,
		"task_id":      record.TaskID,
		"run_id":       record.RunID,
		"node_id":      record.NodeID,
		"status":       record.Status,
		"cpu_milli":    record.CPUMilli,
		"memory_bytes": record.MemoryBytes,
		"gpu_count":    record.GPUCount,
		"npu_count":    record.NPUCount,
		"reason":       record.Reason,
		"reserved_at":  iso(record.ReservedAt),
		"released_at":  releasedAt,
		"created_at":   iso(record.CreatedAt),
		"updated_at":   iso(record.UpdatedAt),
	}
}
