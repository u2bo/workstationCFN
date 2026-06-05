package compute

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type TaskMutations struct {
	DB     *sql.DB
	Runner JobRunner
	Now    func(context.Context) int64
	NewID  func(string) string
}

type TaskMutationsConfig struct {
	DB     *sql.DB
	Runner JobRunner
	Now    func(context.Context) int64
	NewID  func(string) string
}

func NewTaskMutations(config TaskMutationsConfig) TaskMutations {
	return TaskMutations{
		DB:     config.DB,
		Runner: config.Runner,
		Now:    config.Now,
		NewID:  config.NewID,
	}
}

func (m TaskMutations) RetryTask(ctx context.Context, taskID string, req TaskRetryRequest) error {
	task, err := GetComputeTask(m.DB, taskID)
	if err != nil {
		return err
	}
	if task.Status == "running" || task.Status == "scheduling" {
		return RequestValidationError{Code: "TASK_RUNNING", Message: "running task cannot be retried"}
	}
	parameters := mergeTaskRequestMaps(JSONMap(task.ParametersJSON), req.Parameters)
	parametersJSON, err := marshalJSONObject(parameters)
	if err != nil {
		return err
	}
	if err := UpdateComputeTaskParametersForRetry(ctx, m.DB, taskID, parametersJSON, m.now(ctx)); err != nil {
		return err
	}
	return m.writeEvent(ctx, taskID, "", "info", "retry", "compute task retry requested", map[string]any{})
}

func (m TaskMutations) CancelTask(ctx context.Context, taskID string) error {
	task, err := GetComputeTask(m.DB, taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RequestValidationError{Code: "NOT_FOUND", Message: "compute task not found"}
		}
		return err
	}
	if task.Status == "succeeded" || task.Status == "failed" || task.Status == "canceled" {
		return RequestValidationError{Code: "TASK_FINISHED", Message: "finished task cannot be canceled"}
	}
	now := m.now(ctx)
	if task.ExternalJobID != "" && m.Runner != nil {
		cancelResult := m.Runner.Cancel(ctx, task.ExternalJobID)
		if run, ok := latestActiveComputeTaskRun(m.DB, taskID, task.ExternalJobID); ok {
			for _, line := range cancelResult.Logs {
				if err := m.writeLog(ctx, taskID, run.ID, "runner", line); err != nil {
					return err
				}
			}
			resultJSON, err := marshalJSONObject(FirstMap(cancelResult.Result))
			if err != nil {
				return err
			}
			if err := CompleteComputeTaskRun(ctx, m.DB, CompleteComputeTaskRunRequest{
				RunID:         run.ID,
				Status:        "canceled",
				ExternalJobID: firstNonEmpty(cancelResult.ExternalJobID, task.ExternalJobID),
				FinishedAt:    workerInt64Ptr(now),
				ResultJSON:    resultJSON,
				ErrorCode:     "CANCELED",
				ErrorMessage:  "task canceled by user",
			}); err != nil {
				return err
			}
		}
	}
	if err := ReleaseComputeTaskReservationsForTask(ctx, m.DB, taskID, "canceled", now); err != nil {
		return err
	}
	if err := UpdateComputeTaskState(ctx, m.DB, UpdateComputeTaskStateRequest{
		TaskID:             taskID,
		Status:             "canceled",
		ProgressPercent:    task.ProgressPercent,
		CurrentStep:        "canceled",
		ScheduleResultJSON: task.ScheduleResultJSON,
		ExternalJobID:      task.ExternalJobID,
		ErrorCode:          "CANCELED",
		ErrorMessage:       "task canceled by user",
		UpdatedAt:          now,
		ScheduledAt:        task.ScheduledAt,
		StartedAt:          task.StartedAt,
		FinishedAt:         workerInt64Ptr(now),
	}); err != nil {
		return err
	}
	return m.writeEvent(ctx, taskID, "", "warning", "canceled", "compute task canceled", map[string]any{})
}

func latestActiveComputeTaskRun(sqlDB *sql.DB, taskID, externalJobID string) (ComputeTaskRunRecord, bool) {
	runs, err := ListComputeTaskRuns(sqlDB, taskID)
	if err != nil {
		return ComputeTaskRunRecord{}, false
	}
	for _, run := range runs {
		if !RunRefreshable(run.Status) {
			continue
		}
		if externalJobID != "" && run.ExternalJobID != "" && run.ExternalJobID != externalJobID {
			continue
		}
		return run, true
	}
	for _, run := range runs {
		if RunRefreshable(run.Status) {
			return run, true
		}
	}
	return ComputeTaskRunRecord{}, false
}

func (m TaskMutations) now(ctx context.Context) int64 {
	if m.Now != nil {
		return m.Now(ctx)
	}
	return time.Now().UnixMilli()
}

func (m TaskMutations) nextID(prefix string) string {
	if m.NewID != nil {
		return m.NewID(prefix)
	}
	return prefix
}

func (m TaskMutations) writeEvent(ctx context.Context, taskID, runID, severity, reason, message string, payload map[string]any) error {
	payloadJSON, err := marshalJSONObject(payload)
	if err != nil {
		return err
	}
	return InsertComputeTaskEvent(ctx, m.DB, InsertComputeTaskEventRequest{
		ID:          m.nextID("cevt"),
		TaskID:      taskID,
		RunID:       runID,
		Severity:    severity,
		Reason:      reason,
		Message:     message,
		PayloadJSON: payloadJSON,
		CreatedAt:   m.now(ctx),
	})
}

func (m TaskMutations) writeLog(ctx context.Context, taskID, runID, source, message string) error {
	return InsertComputeTaskLog(ctx, m.DB, InsertComputeTaskLogRequest{
		ID:        m.nextID("clog"),
		TaskID:    taskID,
		RunID:     runID,
		Source:    source,
		Message:   message,
		CreatedAt: m.now(ctx),
	})
}
