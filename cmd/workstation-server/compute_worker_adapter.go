package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	servercompute "workstation-cfn/internal/server/compute"
)

func (a *app) computeWorkerLifecycle() servercompute.WorkerLifecycle {
	return servercompute.WorkerLifecycle{
		DB:          a.sqlDB,
		Runner:      a.computeRunner,
		ProcessTask: a.processComputeTaskNowOnly,
		Now: func(ctx context.Context) int64 {
			return contextNow(ctx)
		},
		WriteEvent: func(ctx context.Context, taskID, runID, severity, reason, message string, payload map[string]any) error {
			return a.insertComputeTaskEvent(ctx, taskID, runID, severity, reason, message, payload)
		},
		WriteLog: func(ctx context.Context, taskID, runID, source, message string) error {
			return a.insertComputeTaskLog(ctx, taskID, runID, source, message)
		},
	}
}

func (a *app) refreshComputeTasksOnce(ctx context.Context) error {
	return a.computeWorkerLifecycle().RefreshTasksOnce(ctx)
}

func (a *app) scheduleQueuedComputeTasksOnce(ctx context.Context, limit int64) error {
	return a.computeWorkerLifecycle().ScheduleQueuedTasksOnce(ctx, limit)
}

func (a *app) releaseTerminalComputeTaskReservations(ctx context.Context) error {
	return servercompute.ReleaseTerminalComputeTaskReservations(ctx, a.sqlDB, contextNow(ctx))
}

func (a *app) releaseComputeTaskReservations(ctx context.Context, taskID, reason string) error {
	return servercompute.ReleaseComputeTaskReservationsForTask(ctx, a.sqlDB, taskID, reason, contextNow(ctx))
}

func (a *app) recoverTimedOutComputeTasks(ctx context.Context) error {
	config, err := a.computeSchedulerConfig(ctx)
	if err != nil {
		return err
	}
	return a.computeWorkerLifecycle().RecoverTimedOutTasks(ctx, config)
}

func (a *app) releaseOrphanComputeTaskReservations(ctx context.Context) error {
	config, err := a.computeSchedulerConfig(ctx)
	if err != nil {
		return err
	}
	return a.computeWorkerLifecycle().ReleaseOrphanReservations(ctx, config)
}

func (a *app) computeTaskMutations() servercompute.TaskMutations {
	return servercompute.NewTaskMutations(a.newComputeTaskMutationsConfig())
}

func (a *app) newComputeTaskMutationsConfig() servercompute.TaskMutationsConfig {
	return servercompute.TaskMutationsConfig{
		DB:     a.sqlDB,
		Runner: a.computeRunner,
		Now: func(ctx context.Context) int64 {
			return contextNow(ctx)
		},
		NewID: func(prefix string) string {
			return mustID(prefix)
		},
	}
}

func (a *app) retryComputeTask(ctx context.Context, taskID string, req computeTaskRetryRequest) (map[string]any, error) {
	if err := a.computeTaskMutations().RetryTask(ctx, taskID, servercompute.TaskRetryRequest(req)); err != nil {
		return nil, computeTaskMutationHTTPError(err)
	}
	return a.computeTaskDetail(ctx, taskID)
}

func (a *app) cancelComputeTask(ctx context.Context, taskID string) (map[string]any, error) {
	if err := a.computeTaskMutations().CancelTask(ctx, taskID); err != nil {
		return nil, computeTaskMutationHTTPError(err)
	}
	return a.computeTaskDetail(ctx, taskID)
}

func computeTaskMutationHTTPError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return httpError{status: http.StatusNotFound, code: "NOT_FOUND", message: "compute task not found"}
	}
	var validationErr servercompute.RequestValidationError
	if !errors.As(err, &validationErr) {
		return err
	}
	status := http.StatusBadRequest
	switch validationErr.Code {
	case "NOT_FOUND":
		status = http.StatusNotFound
	case "TASK_RUNNING", "TASK_FINISHED":
		status = http.StatusConflict
	}
	return httpError{status: status, code: validationErr.Code, message: validationErr.Message}
}

func (a *app) computeTaskProcessor() servercompute.TaskProcessor {
	return servercompute.NewTaskProcessor(a.newComputeTaskProcessorConfig())
}

func (a *app) newComputeTaskProcessorConfig() servercompute.TaskProcessorConfig {
	return servercompute.TaskProcessorConfig{
		DB:               a.sqlDB,
		Runner:           a.computeRunner,
		NormalizeRequest: servercompute.NormalizeTaskProcessRequestWithDB(a.sqlDB),
		PreviewSchedule: func(ctx context.Context, req servercompute.TaskProcessRequest, template servercompute.ComputeTaskTemplateRecord, parameters, resourceRequest map[string]any) (servercompute.SchedulePreview, error) {
			return a.previewComputeSchedule(ctx, computeTaskRequest{
				TemplateID:      req.TemplateID,
				QueueID:         req.QueueID,
				NodeID:          req.NodeID,
				PoolID:          req.PoolID,
				SchedulingMode:  req.SchedulingMode,
				Parameters:      req.Parameters,
				ResourceRequest: req.ResourceRequest,
			}, template, parameters, resourceRequest)
		},
		QueueGovernanceAvailability: a.computeQueueGovernanceAvailability,
		QuotaAvailability:           a.computeQuotaAvailabilityForTask,
		GovernanceAvailability:      a.computeGovernanceAvailability,
		PoolGovernanceAvailability:  a.computePoolGovernanceAvailability,
		ReservationAvailability: func(ctx context.Context, nodeID string, req servercompute.ResourceRequest) (bool, map[string]any, error) {
			return a.computeReservationAvailability(ctx, nodeID, computeResourceRequestFromInternal(req))
		},
		Detail:       a.computeTaskDetail,
		NodeSelector: a.computeTaskNodeSelector,
		Now: func(ctx context.Context) int64 {
			return contextNow(ctx)
		},
		NewID: func(prefix string) string {
			return mustID(prefix)
		},
		WriteEvent: func(ctx context.Context, taskID, runID, severity, reason, message string, payload map[string]any) error {
			return a.insertComputeTaskEvent(ctx, taskID, runID, severity, reason, message, payload)
		},
		WriteLog: func(ctx context.Context, taskID, runID, source, message string) error {
			return a.insertComputeTaskLog(ctx, taskID, runID, source, message)
		},
	}
}

func (a *app) processComputeTaskNow(ctx context.Context, taskID string) (map[string]any, error) {
	return a.computeTaskProcessor().ProcessTaskNow(ctx, taskID)
}

func (a *app) computeTaskNodeSelector(nodeID string) string {
	nodeID = strings.TrimSpace(nodeID)
	if nodeID == "" {
		return ""
	}
	node, err := a.nodeDetail(nodeID)
	if err != nil {
		return nodeID
	}
	return servercompute.TaskNodeSelectorForNode(servercompute.NodeSelectorRecord{
		NodeID:          nodeID,
		SchedulerStatus: node.SchedulerStatus,
		K3sNodeName:     node.K8sNodeName,
		Hostname:        node.Hostname,
		Name:            node.Name,
	})
}

func (a *app) processComputeTaskNowOnly(ctx context.Context, taskID string) error {
	_, err := a.processComputeTaskNow(ctx, taskID)
	return err
}

func computeResourceRequestFromInternal(req servercompute.ResourceRequest) computeResourceRequest {
	return computeResourceRequest{
		DeviceType:  req.DeviceType,
		CPUMilli:    req.CPUMilli,
		MemoryBytes: req.MemoryBytes,
		GPUCount:    req.GPUCount,
		NPUCount:    req.NPUCount,
	}
}

func (a *app) insertComputeTaskEvent(ctx context.Context, taskID, runID, severity, reason, message string, payload map[string]any) error {
	return servercompute.InsertComputeTaskEvent(ctx, a.sqlDB, servercompute.InsertComputeTaskEventRequest{
		ID:          mustID("cevt"),
		TaskID:      taskID,
		RunID:       runID,
		Severity:    severity,
		Reason:      reason,
		Message:     message,
		PayloadJSON: mustJSON(payload),
		CreatedAt:   contextNow(ctx),
	})
}

func (a *app) insertComputeTaskLog(ctx context.Context, taskID, runID, source, message string) error {
	return servercompute.InsertComputeTaskLog(ctx, a.sqlDB, servercompute.InsertComputeTaskLogRequest{
		ID:        mustID("clog"),
		TaskID:    taskID,
		RunID:     runID,
		Source:    source,
		Message:   message,
		CreatedAt: contextNow(ctx),
	})
}

func (a *app) computeTaskRuntimeRead() servercompute.TaskRuntimeRead {
	return servercompute.TaskRuntimeRead{DB: a.sqlDB}
}

func (a *app) computeTaskEvents(taskID string) []map[string]any {
	return a.computeTaskRuntimeRead().TaskEvents(taskID)
}

func (a *app) computeTaskRuns(taskID string) []map[string]any {
	return a.computeTaskRuntimeRead().TaskRuns(taskID)
}

func (a *app) computeTaskLogs(ctx context.Context, taskID string, tail int) ([]map[string]any, error) {
	return a.computeTaskRuntimeRead().TaskLogs(ctx, taskID, tail)
}
