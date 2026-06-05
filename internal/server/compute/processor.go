package compute

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type TaskProcessRequest struct {
	TemplateID      string
	QueueID         string
	NodeID          string
	PoolID          string
	SchedulingMode  string
	Parameters      map[string]any
	ResourceRequest map[string]any
}

type TaskQuotaCheck struct {
	Available bool
	Blocked   bool
	Code      string
	Reason    string
	Details   map[string]any
}

type TaskProcessor struct {
	DB *sql.DB

	Runner       JobRunner
	Now          func(context.Context) int64
	NewID        func(string) string
	WriteEvent   func(context.Context, string, string, string, string, string, map[string]any) error
	WriteLog     func(context.Context, string, string, string, string) error
	Detail       func(context.Context, string) (map[string]any, error)
	NodeSelector func(string) string

	NormalizeRequest            func(context.Context, TaskProcessRequest) (TaskProcessRequest, error)
	PreviewSchedule             func(context.Context, TaskProcessRequest, ComputeTaskTemplateRecord, map[string]any, map[string]any) (SchedulePreview, error)
	QueueGovernanceAvailability func(context.Context, string) (bool, map[string]any, error)
	QuotaAvailability           func(context.Context, ComputeTaskRecord, ResourceRequest, string, string) (TaskQuotaCheck, error)
	GovernanceAvailability      func(context.Context, string) (bool, map[string]any, error)
	PoolGovernanceAvailability  func(context.Context, string) (bool, map[string]any, error)
	ReservationAvailability     func(context.Context, string, ResourceRequest) (bool, map[string]any, error)
}

type TaskProcessorConfig struct {
	DB *sql.DB

	Runner       JobRunner
	Now          func(context.Context) int64
	NewID        func(string) string
	WriteEvent   func(context.Context, string, string, string, string, string, map[string]any) error
	WriteLog     func(context.Context, string, string, string, string) error
	Detail       func(context.Context, string) (map[string]any, error)
	NodeSelector func(string) string

	NormalizeRequest            func(context.Context, TaskProcessRequest) (TaskProcessRequest, error)
	PreviewSchedule             func(context.Context, TaskProcessRequest, ComputeTaskTemplateRecord, map[string]any, map[string]any) (SchedulePreview, error)
	QueueGovernanceAvailability func(context.Context, string) (bool, map[string]any, error)
	QuotaAvailability           func(context.Context, ComputeTaskRecord, ResourceRequest, string, string) (TaskQuotaCheck, error)
	GovernanceAvailability      func(context.Context, string) (bool, map[string]any, error)
	PoolGovernanceAvailability  func(context.Context, string) (bool, map[string]any, error)
	ReservationAvailability     func(context.Context, string, ResourceRequest) (bool, map[string]any, error)
}

func NewTaskProcessor(config TaskProcessorConfig) TaskProcessor {
	processor := TaskProcessor{
		DB:                          config.DB,
		Runner:                      config.Runner,
		Now:                         config.Now,
		NewID:                       config.NewID,
		WriteEvent:                  config.WriteEvent,
		WriteLog:                    config.WriteLog,
		Detail:                      config.Detail,
		NodeSelector:                config.NodeSelector,
		NormalizeRequest:            config.NormalizeRequest,
		PreviewSchedule:             config.PreviewSchedule,
		QueueGovernanceAvailability: config.QueueGovernanceAvailability,
		QuotaAvailability:           config.QuotaAvailability,
		GovernanceAvailability:      config.GovernanceAvailability,
		PoolGovernanceAvailability:  config.PoolGovernanceAvailability,
		ReservationAvailability:     config.ReservationAvailability,
	}
	if processor.NormalizeRequest == nil && processor.DB != nil {
		processor.NormalizeRequest = NormalizeTaskProcessRequestWithDB(processor.DB)
	}
	return processor
}

func (p TaskProcessor) ProcessTaskNow(ctx context.Context, taskID string) (map[string]any, error) {
	taskRecord, err := GetComputeTask(p.DB, taskID)
	if err != nil {
		return nil, err
	}
	if taskRecord.Status != "queued" {
		return p.detail(ctx, taskID)
	}
	templateRecord, err := GetComputeTaskTemplate(p.DB, taskRecord.TemplateID)
	if err != nil {
		return nil, err
	}

	parameters := JSONMap(taskRecord.ParametersJSON)
	resourceRequest := JSONMap(taskRecord.ResourceRequestJSON)
	req := TaskProcessRequest{
		TemplateID:      taskRecord.TemplateID,
		QueueID:         taskRecord.QueueID,
		PoolID:          taskRecord.PoolID,
		SchedulingMode:  taskRecord.SchedulingMode,
		Parameters:      parameters,
		ResourceRequest: resourceRequest,
	}
	if taskRecord.SchedulingMode == "node" {
		req.NodeID = taskRecord.NodeID
	}
	req, err = p.normalizeRequest(ctx, req)
	if err != nil {
		return nil, err
	}

	preview, err := p.previewSchedule(ctx, req, templateRecord, parameters, resourceRequest)
	if err != nil {
		return nil, err
	}
	now := p.now(ctx)
	if !preview.Feasible {
		if err := UpdateComputeTaskState(ctx, p.DB, UpdateComputeTaskStateRequest{
			TaskID:             taskID,
			Status:             "blocked",
			ProgressPercent:    0,
			CurrentStep:        "blocked by scheduling",
			ScheduleResultJSON: mustMarshalJSON(map[string]any{"schedule": preview}),
			ErrorCode:          "NO_FEASIBLE_NODE",
			ErrorMessage:       preview.Reason,
			UpdatedAt:          now,
			ScheduledAt:        taskRecord.ScheduledAt,
			StartedAt:          taskRecord.StartedAt,
			FinishedAt:         taskRecord.FinishedAt,
		}); err != nil {
			return nil, err
		}
		_ = p.writeEvent(ctx, taskID, "", "warning", "blocked", preview.Reason, map[string]any{"schedule": preview})
		return p.detail(ctx, taskID)
	}

	nodeID := stringValue(preview.SelectedNode["id"])
	queueAvailable, queueCheck, err := p.queueGovernanceAvailability(ctx, req.QueueID)
	if err != nil {
		return nil, err
	}
	if !queueAvailable {
		blockedBy := firstNonEmpty(stringValue(queueCheck["blocked_by"]), "QUEUE_CONCURRENCY_LIMIT")
		waitReason := firstNonEmpty(stringValue(queueCheck["reason"]), "queue is unavailable")
		if err := UpdateComputeTaskState(ctx, p.DB, UpdateComputeTaskStateRequest{
			TaskID:             taskID,
			Status:             "queued",
			ProgressPercent:    0,
			CurrentStep:        "waiting for queue: " + waitReason,
			ScheduleResultJSON: mustMarshalJSON(map[string]any{"schedule": preview, "queue": queueCheck}),
			ErrorCode:          blockedBy,
			ErrorMessage:       waitReason,
			UpdatedAt:          now,
			ScheduledAt:        taskRecord.ScheduledAt,
			StartedAt:          taskRecord.StartedAt,
			FinishedAt:         taskRecord.FinishedAt,
		}); err != nil {
			return nil, err
		}
		_ = p.writeEvent(ctx, taskID, "", "info", "queue_waiting", waitReason, map[string]any{"queue": queueCheck})
		return p.detail(ctx, taskID)
	}

	resource := ParseResourceRequest(resourceRequest)
	quotaPoolID := firstNonEmpty(req.PoolID, stringValue(preview.SelectedNode["pool_id"]))
	quotaCheck, err := p.quotaAvailability(ctx, taskRecord, resource, req.QueueID, quotaPoolID)
	if err != nil {
		waitReason := firstNonEmpty(quotaCheck.Reason, "quota check failed")
		if err := UpdateComputeTaskState(ctx, p.DB, UpdateComputeTaskStateRequest{
			TaskID:             taskID,
			Status:             "queued",
			ProgressPercent:    0,
			CurrentStep:        "waiting for quota check: " + waitReason,
			ScheduleResultJSON: mustMarshalJSON(map[string]any{"schedule": preview, "queue": queueCheck, "quota": quotaCheck.Details}),
			ErrorCode:          "QUOTA_CHECK_ERROR",
			ErrorMessage:       waitReason,
			UpdatedAt:          now,
			ScheduledAt:        taskRecord.ScheduledAt,
			StartedAt:          taskRecord.StartedAt,
			FinishedAt:         taskRecord.FinishedAt,
		}); err != nil {
			return nil, err
		}
		_ = p.writeEvent(ctx, taskID, "", "warning", "quota_check_error", waitReason, map[string]any{"quota": quotaCheck.Details})
		return p.detail(ctx, taskID)
	}
	if !quotaCheck.Available {
		status := "queued"
		reason := "quota_waiting"
		currentStep := "waiting for quota: "
		if quotaCheck.Blocked {
			status = "blocked"
			reason = "quota_blocked"
			currentStep = "blocked by quota: "
		}
		waitReason := firstNonEmpty(quotaCheck.Reason, "quota unavailable")
		if err := UpdateComputeTaskState(ctx, p.DB, UpdateComputeTaskStateRequest{
			TaskID:             taskID,
			Status:             status,
			ProgressPercent:    0,
			CurrentStep:        currentStep + waitReason,
			ScheduleResultJSON: mustMarshalJSON(map[string]any{"schedule": preview, "queue": queueCheck, "quota": quotaCheck.Details}),
			ErrorCode:          quotaCheck.Code,
			ErrorMessage:       waitReason,
			UpdatedAt:          now,
			ScheduledAt:        taskRecord.ScheduledAt,
			StartedAt:          taskRecord.StartedAt,
			FinishedAt:         taskRecord.FinishedAt,
		}); err != nil {
			return nil, err
		}
		_ = p.writeEvent(ctx, taskID, "", "info", reason, waitReason, map[string]any{"quota": quotaCheck.Details})
		return p.detail(ctx, taskID)
	}

	governanceAvailable, governanceCheck, err := p.governanceAvailability(ctx, nodeID)
	if err != nil {
		return nil, err
	}
	if !governanceAvailable {
		blockedBy := firstNonEmpty(stringValue(governanceCheck["blocked_by"]), "CONCURRENCY_LIMIT")
		waitReason := firstNonEmpty(stringValue(governanceCheck["reason"]), "concurrency limit reached")
		if err := UpdateComputeTaskState(ctx, p.DB, UpdateComputeTaskStateRequest{
			TaskID:             taskID,
			Status:             "queued",
			ProgressPercent:    0,
			CurrentStep:        "waiting for concurrency slot: " + waitReason,
			ScheduleResultJSON: mustMarshalJSON(map[string]any{"schedule": preview, "queue": queueCheck, "quota": quotaCheck.Details, "governance": governanceCheck}),
			ErrorCode:          blockedBy,
			ErrorMessage:       waitReason,
			UpdatedAt:          now,
			ScheduledAt:        taskRecord.ScheduledAt,
			StartedAt:          taskRecord.StartedAt,
			FinishedAt:         taskRecord.FinishedAt,
		}); err != nil {
			return nil, err
		}
		_ = p.writeEvent(ctx, taskID, "", "info", "queue_waiting", waitReason, map[string]any{"queue": queueCheck, "governance": governanceCheck})
		return p.detail(ctx, taskID)
	}

	if taskRecord.SchedulingMode == "pool" && taskRecord.PoolID != "" {
		poolAvailable, poolCheck, err := p.poolGovernanceAvailability(ctx, taskRecord.PoolID)
		if err != nil {
			return nil, err
		}
		governanceCheck["pool"] = poolCheck
		if !poolAvailable {
			waitReason := firstNonEmpty(stringValue(poolCheck["reason"]), "compute pool concurrency limit reached")
			if err := UpdateComputeTaskState(ctx, p.DB, UpdateComputeTaskStateRequest{
				TaskID:             taskID,
				Status:             "queued",
				ProgressPercent:    0,
				CurrentStep:        "waiting for compute pool slot: " + waitReason,
				ScheduleResultJSON: mustMarshalJSON(map[string]any{"schedule": preview, "queue": queueCheck, "quota": quotaCheck.Details, "governance": governanceCheck}),
				ErrorCode:          "POOL_CONCURRENCY_LIMIT",
				ErrorMessage:       waitReason,
				UpdatedAt:          now,
				ScheduledAt:        taskRecord.ScheduledAt,
				StartedAt:          taskRecord.StartedAt,
				FinishedAt:         taskRecord.FinishedAt,
			}); err != nil {
				return nil, err
			}
			_ = p.writeEvent(ctx, taskID, "", "info", "queue_waiting", waitReason, map[string]any{"queue": queueCheck, "governance": governanceCheck})
			return p.detail(ctx, taskID)
		}
	}

	resourcesAvailable, resourceCheck, err := p.reservationAvailability(ctx, nodeID, resource)
	if err != nil {
		return nil, err
	}
	if !resourcesAvailable {
		preview.Checks = append(preview.Checks, map[string]any{
			"name":    "resources.available",
			"ok":      false,
			"reason":  "resources available",
			"message": stringValue(resourceCheck["reason"]),
		})
		waitReason := firstNonEmpty(stringValue(resourceCheck["reason"]), "insufficient resources")
		if err := UpdateComputeTaskState(ctx, p.DB, UpdateComputeTaskStateRequest{
			TaskID:             taskID,
			Status:             "queued",
			ProgressPercent:    0,
			CurrentStep:        "waiting for resources: " + waitReason,
			ScheduleResultJSON: mustMarshalJSON(map[string]any{"schedule": preview, "queue": queueCheck, "quota": quotaCheck.Details, "resources": resourceCheck, "governance": governanceCheck}),
			ErrorCode:          "INSUFFICIENT_RESOURCES",
			ErrorMessage:       waitReason,
			UpdatedAt:          now,
			ScheduledAt:        taskRecord.ScheduledAt,
			StartedAt:          taskRecord.StartedAt,
			FinishedAt:         taskRecord.FinishedAt,
		}); err != nil {
			return nil, err
		}
		_ = p.writeEvent(ctx, taskID, "", "info", "queue_waiting", waitReason, map[string]any{"queue": queueCheck, "resources": resourceCheck})
		return p.detail(ctx, taskID)
	}

	attempt, err := CountComputeTaskRuns(p.DB, taskID)
	if err != nil {
		return nil, err
	}
	attempt++
	runID := p.newID("crun")
	reservationID := p.newID("cres")
	startedAt := p.now(ctx)
	scheduleResultJSON := mustMarshalJSON(map[string]any{"schedule": preview, "queue": queueCheck, "quota": quotaCheck.Details, "resources": resourceCheck, "governance": governanceCheck})
	started, err := StartQueuedComputeTaskRun(ctx, p.DB, StartQueuedComputeTaskRunRequest{
		TaskID:             taskID,
		RunID:              runID,
		ReservationID:      reservationID,
		NodeID:             nodeID,
		CPUMilli:           resource.CPUMilli,
		MemoryBytes:        resource.MemoryBytes,
		GPUCount:           resource.GPUCount,
		NPUCount:           resource.NPUCount,
		Attempt:            attempt,
		RunnerType:         p.runnerType(),
		ScheduleResultJSON: scheduleResultJSON,
		StartedAt:          startedAt,
	})
	if err != nil {
		return nil, err
	}
	if !started {
		return p.detail(ctx, taskID)
	}

	_ = p.writeEvent(ctx, taskID, runID, "info", "reservation_created", "compute task resources reserved", map[string]any{"reservation_id": reservationID, "resources": resourceCheck})
	_ = p.writeEvent(ctx, taskID, runID, "info", "running", "compute task started", map[string]any{"attempt": attempt})
	_ = p.writeLog(ctx, taskID, runID, "runner", "compute task started")

	result := p.submit(ctx, RunSpec{
		TaskID:          taskRecord.ID,
		RunID:           runID,
		Attempt:         attempt,
		Name:            taskRecord.Name,
		TemplateID:      taskRecord.TemplateID,
		TaskType:        taskRecord.TaskType,
		NodeID:          nodeID,
		NodeSelector:    p.nodeSelector(nodeID),
		Image:           taskRecord.Image,
		Command:         CommandFromJSON(taskRecord.CommandJSON),
		Env:             JSONMap(taskRecord.EnvJSON),
		Parameters:      parameters,
		ResourceRequest: resourceRequest,
	})
	for _, line := range result.Logs {
		_ = p.writeLog(ctx, taskID, runID, "runner", line)
	}

	outcome := NormalizeRunOutcome(runResultFromRunnerResult(result), "running")
	var finishedAt *int64
	if outcome.Terminal {
		value := p.now(ctx)
		finishedAt = &value
	}
	resultJSON, err := marshalJSONObject(FirstMap(result.Result))
	if err != nil {
		return nil, err
	}
	if err := CompleteComputeTaskRun(ctx, p.DB, CompleteComputeTaskRunRequest{
		RunID:         runID,
		Status:        outcome.Status,
		ExternalJobID: result.ExternalJobID,
		FinishedAt:    finishedAt,
		ResultJSON:    resultJSON,
		ErrorCode:     result.ErrorCode,
		ErrorMessage:  result.ErrorMessage,
	}); err != nil {
		return nil, err
	}
	if err := UpdateComputeTaskState(ctx, p.DB, UpdateComputeTaskStateRequest{
		TaskID:             taskID,
		Status:             outcome.Status,
		ProgressPercent:    outcome.Progress,
		CurrentStep:        outcome.Step,
		ScheduleResultJSON: scheduleResultJSON,
		ExternalJobID:      result.ExternalJobID,
		ErrorCode:          result.ErrorCode,
		ErrorMessage:       result.ErrorMessage,
		UpdatedAt:          p.now(ctx),
		ScheduledAt:        &startedAt,
		StartedAt:          &startedAt,
		FinishedAt:         finishedAt,
	}); err != nil {
		return nil, err
	}
	_ = p.writeEvent(ctx, taskID, runID, outcome.EventSeverity, outcome.EventReason, outcome.EventMessage, map[string]any{"result": result.Result})
	if outcome.Terminal {
		_ = ReleaseComputeTaskReservationsForTask(ctx, p.DB, taskID, outcome.Status, p.now(ctx))
	}
	return p.detail(ctx, taskID)
}

func (p TaskProcessor) normalizeRequest(ctx context.Context, req TaskProcessRequest) (TaskProcessRequest, error) {
	if p.NormalizeRequest == nil {
		return req, nil
	}
	return p.NormalizeRequest(ctx, req)
}

func (p TaskProcessor) previewSchedule(ctx context.Context, req TaskProcessRequest, template ComputeTaskTemplateRecord, parameters, resourceRequest map[string]any) (SchedulePreview, error) {
	if p.PreviewSchedule == nil {
		return SchedulePreview{}, errors.New("compute task preview is not configured")
	}
	return p.PreviewSchedule(ctx, req, template, parameters, resourceRequest)
}

func (p TaskProcessor) queueGovernanceAvailability(ctx context.Context, queueID string) (bool, map[string]any, error) {
	if p.QueueGovernanceAvailability == nil {
		return true, map[string]any{"result": "passing"}, nil
	}
	return p.QueueGovernanceAvailability(ctx, queueID)
}

func (p TaskProcessor) quotaAvailability(ctx context.Context, task ComputeTaskRecord, resource ResourceRequest, queueID, poolID string) (TaskQuotaCheck, error) {
	if p.QuotaAvailability == nil {
		return TaskQuotaCheck{Available: true, Details: map[string]any{"result": "passing"}}, nil
	}
	return p.QuotaAvailability(ctx, task, resource, queueID, poolID)
}

func (p TaskProcessor) governanceAvailability(ctx context.Context, nodeID string) (bool, map[string]any, error) {
	if p.GovernanceAvailability == nil {
		return true, map[string]any{"result": "passing"}, nil
	}
	return p.GovernanceAvailability(ctx, nodeID)
}

func (p TaskProcessor) poolGovernanceAvailability(ctx context.Context, poolID string) (bool, map[string]any, error) {
	if p.PoolGovernanceAvailability == nil {
		return true, map[string]any{"result": "passing"}, nil
	}
	return p.PoolGovernanceAvailability(ctx, poolID)
}

func (p TaskProcessor) reservationAvailability(ctx context.Context, nodeID string, req ResourceRequest) (bool, map[string]any, error) {
	if p.ReservationAvailability == nil {
		return true, map[string]any{"result": "passing"}, nil
	}
	return p.ReservationAvailability(ctx, nodeID, req)
}

func (p TaskProcessor) detail(ctx context.Context, taskID string) (map[string]any, error) {
	if p.Detail == nil {
		return map[string]any{"id": taskID}, nil
	}
	return p.Detail(ctx, taskID)
}

func (p TaskProcessor) nodeSelector(nodeID string) string {
	if p.NodeSelector == nil {
		return nodeID
	}
	return p.NodeSelector(nodeID)
}

func (p TaskProcessor) writeEvent(ctx context.Context, taskID, runID, severity, reason, message string, payload map[string]any) error {
	if p.WriteEvent == nil {
		return nil
	}
	return p.WriteEvent(ctx, taskID, runID, severity, reason, message, payload)
}

func (p TaskProcessor) writeLog(ctx context.Context, taskID, runID, source, message string) error {
	if p.WriteLog == nil {
		return nil
	}
	return p.WriteLog(ctx, taskID, runID, source, message)
}

func (p TaskProcessor) now(ctx context.Context) int64 {
	if p.Now != nil {
		return p.Now(ctx)
	}
	return time.Now().UnixMilli()
}

func (p TaskProcessor) newID(prefix string) string {
	if p.NewID != nil {
		return p.NewID(prefix)
	}
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

func (p TaskProcessor) runnerType() string {
	if p.Runner == nil {
		return ""
	}
	return p.Runner.RunnerType()
}

func (p TaskProcessor) submit(ctx context.Context, spec RunSpec) RunnerResult {
	if p.Runner == nil {
		return RunnerResult{OK: false, Status: "failed", Terminal: true, ErrorCode: "RUNNER_NOT_CONFIGURED", ErrorMessage: "compute runner is not configured"}
	}
	return p.Runner.Submit(ctx, spec)
}

func mustMarshalJSON(value any) string {
	raw, err := marshalJSONObject(value)
	if err != nil {
		panic(err)
	}
	return raw
}
