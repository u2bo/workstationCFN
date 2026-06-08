package compute

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

type TaskSubmission struct {
	DB *sql.DB

	Now            func(context.Context) int64
	NewID          func(string) string
	RunnerType     func() string
	Detail         func(context.Context, string) (map[string]any, error)
	DefaultCommand func(string, map[string]any) []string

	NormalizeRequest func(context.Context, TaskRequest) (TaskRequest, error)
	PrepareRequest   func(context.Context, TaskRequest) (ComputeTaskTemplateRecord, map[string]any, map[string]any, error)
	PreviewSchedule  func(context.Context, TaskRequest, ComputeTaskTemplateRecord, map[string]any, map[string]any) (SchedulePreview, error)
}

type TaskSubmissionConfig struct {
	DB *sql.DB

	Now             func(context.Context) int64
	NewID           func(string) string
	RunnerType      func() string
	Detail          func(context.Context, string) (map[string]any, error)
	DefaultCommand  func(string, map[string]any) []string
	PreviewSchedule func(context.Context, TaskRequest, ComputeTaskTemplateRecord, map[string]any, map[string]any) (SchedulePreview, error)

	NormalizeRequest func(context.Context, TaskRequest) (TaskRequest, error)
	PrepareRequest   func(context.Context, TaskRequest) (ComputeTaskTemplateRecord, map[string]any, map[string]any, error)
}

func NewTaskSubmission(config TaskSubmissionConfig) TaskSubmission {
	submission := TaskSubmission{
		DB:               config.DB,
		Now:              config.Now,
		NewID:            config.NewID,
		RunnerType:       config.RunnerType,
		Detail:           config.Detail,
		DefaultCommand:   config.DefaultCommand,
		PreviewSchedule:  config.PreviewSchedule,
		NormalizeRequest: config.NormalizeRequest,
		PrepareRequest:   config.PrepareRequest,
	}
	if submission.NormalizeRequest == nil && submission.DB != nil {
		submission.NormalizeRequest = func(ctx context.Context, req TaskRequest) (TaskRequest, error) {
			return NormalizeTaskRequest(ctx, submission.DB, req)
		}
	}
	if submission.PrepareRequest == nil && submission.DB != nil {
		submission.PrepareRequest = func(_ context.Context, req TaskRequest) (ComputeTaskTemplateRecord, map[string]any, map[string]any, error) {
			return PrepareTaskRequest(submission.DB, req)
		}
	}
	return submission
}

func (s TaskSubmission) CreateTask(ctx context.Context, req TaskRequest, actorID string) (map[string]any, error) {
	normalized, err := s.normalizeRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	template, params, resourceRequest, err := s.prepareRequest(ctx, normalized)
	if err != nil {
		return nil, err
	}
	preview, err := s.previewSchedule(ctx, normalized, template, params, resourceRequest)
	if err != nil {
		return nil, err
	}
	if !preview.Feasible {
		if preview.PoolAdmission != nil && !preview.PoolAdmission.Allowed {
			return nil, RequestValidationError{Code: preview.PoolAdmission.ReasonCode, Message: preview.PoolAdmission.Message}
		}
		return nil, RequestValidationError{Code: "NO_FEASIBLE_NODE", Message: preview.Reason}
	}
	nodeID := stringValue(preview.SelectedNode["id"])
	now := s.now(ctx)
	taskID := s.nextID("ctask")
	name := firstNonEmpty(strings.TrimSpace(normalized.Name), stringValue(params["name"]), template.Name+" "+taskID)
	image := firstNonEmpty(strings.TrimSpace(normalized.Image), template.DefaultImage)
	command := normalized.Command
	if len(command) == 0 {
		command = s.defaultCommand(template.Type, params)
	}
	priority := normalized.Priority
	if priority <= 0 {
		priority = 50
	}
	if err := CreateComputeTask(ctx, s.DB, SaveComputeTaskRequest{
		ID:                  taskID,
		Name:                name,
		TemplateID:          template.ID,
		TaskType:            template.Type,
		NodeID:              nodeID,
		Status:              "queued",
		Priority:            priority,
		Image:               image,
		CommandJSON:         mustMarshalJSON(command),
		EnvJSON:             mustMarshalJSON(normalized.Env),
		ParametersJSON:      mustMarshalJSON(params),
		ResourceRequestJSON: mustMarshalJSON(resourceRequest),
		ScheduleResultJSON:  mustMarshalJSON(preview),
		RunnerType:          s.runnerType(),
		ProgressPercent:     0,
		CurrentStep:         "queued",
		CreatedBy:           actorID,
		CreatedAt:           now,
		QueuedAt:            now,
		PoolID:              normalized.PoolID,
		SchedulingMode:      normalized.SchedulingMode,
		QueueID:             normalized.QueueID,
	}); err != nil {
		return nil, err
	}
	_ = TaskMutations{DB: s.DB, Now: s.Now, NewID: s.NewID}.writeEvent(ctx, taskID, "", "info", "queued", "compute task queued", map[string]any{"node_id": nodeID})
	return s.detail(ctx, taskID)
}

func (s TaskSubmission) UpdateTaskPriority(ctx context.Context, taskID string, req TaskPriorityRequest) (map[string]any, error) {
	if err := ValidateTaskPriority(req.Priority); err != nil {
		return nil, err
	}
	row, err := GetComputeTask(s.DB, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, RequestValidationError{Code: "NOT_FOUND", Message: "compute task not found"}
		}
		return nil, err
	}
	if row.Status != "queued" {
		return nil, RequestValidationError{Code: "TASK_NOT_QUEUED", Message: "only queued task priority can be updated"}
	}
	if err := UpdateComputeTaskPriority(ctx, s.DB, taskID, req.Priority, s.now(ctx)); err != nil {
		return nil, err
	}
	_ = TaskMutations{DB: s.DB, Now: s.Now, NewID: s.NewID}.writeEvent(ctx, taskID, "", "info", "priority_updated", "compute task priority updated", map[string]any{"priority": req.Priority})
	return s.detail(ctx, taskID)
}

func (s TaskSubmission) normalizeRequest(ctx context.Context, req TaskRequest) (TaskRequest, error) {
	if s.NormalizeRequest == nil {
		return req, nil
	}
	return s.NormalizeRequest(ctx, req)
}

func (s TaskSubmission) prepareRequest(ctx context.Context, req TaskRequest) (ComputeTaskTemplateRecord, map[string]any, map[string]any, error) {
	if s.PrepareRequest == nil {
		return ComputeTaskTemplateRecord{}, nil, nil, nil
	}
	return s.PrepareRequest(ctx, req)
}

func (s TaskSubmission) previewSchedule(ctx context.Context, req TaskRequest, template ComputeTaskTemplateRecord, params, resourceRequest map[string]any) (SchedulePreview, error) {
	if s.PreviewSchedule == nil {
		return SchedulePreview{}, nil
	}
	return s.PreviewSchedule(ctx, req, template, params, resourceRequest)
}

func (s TaskSubmission) defaultCommand(templateType string, params map[string]any) []string {
	if s.DefaultCommand == nil {
		return nil
	}
	return s.DefaultCommand(templateType, params)
}

func (s TaskSubmission) detail(ctx context.Context, taskID string) (map[string]any, error) {
	if s.Detail == nil {
		return map[string]any{"id": taskID}, nil
	}
	return s.Detail(ctx, taskID)
}

func (s TaskSubmission) runnerType() string {
	if s.RunnerType == nil {
		return ""
	}
	return s.RunnerType()
}

func (s TaskSubmission) nextID(prefix string) string {
	if s.NewID != nil {
		return s.NewID(prefix)
	}
	return prefix
}

func (s TaskSubmission) now(ctx context.Context) int64 {
	if s.Now != nil {
		return s.Now(ctx)
	}
	return time.Now().UnixMilli()
}
