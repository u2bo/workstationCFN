package compute

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

type WorkerLifecycle struct {
	DB          *sql.DB
	Runner      JobRunner
	ProcessTask func(context.Context, string) error
	Now         func(context.Context) int64
	WriteEvent  func(context.Context, string, string, string, string, string, map[string]any) error
	WriteLog    func(context.Context, string, string, string, string) error
}

func (w WorkerLifecycle) RefreshTasksOnce(ctx context.Context) error {
	rows, err := ListRefreshableComputeTasks(w.DB, w.runnerType(), 100)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if err := w.refreshTask(ctx, row); err != nil {
			return err
		}
	}
	return ReleaseTerminalComputeTaskReservations(ctx, w.DB, w.now(ctx))
}

func (w WorkerLifecycle) ScheduleQueuedTasksOnce(ctx context.Context, limit int64) error {
	if limit <= 0 {
		limit = 10
	}
	queues, err := ListComputeQueuesForScheduling(w.DB)
	if err != nil {
		return err
	}
	remaining := limit
	for _, queue := range queues {
		if remaining <= 0 {
			return nil
		}
		rows, err := ListQueuedTasksForQueue(w.DB, w.runnerType(), queue.ID, remaining)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if err := w.processTask(ctx, row.ID); err != nil {
				return err
			}
			remaining--
			if remaining <= 0 {
				return nil
			}
		}
	}
	return nil
}

func (w WorkerLifecycle) RecoverTimedOutTasks(ctx context.Context, config SchedulerConfig) error {
	now := w.now(ctx)
	if config.QueuedTimeoutSeconds > 0 {
		rows, err := ListTimedOutQueuedComputeTasks(w.DB, now-config.QueuedTimeoutSeconds*1000, 100)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if err := w.markQueuedTaskTimedOut(ctx, row); err != nil {
				return err
			}
		}
	}
	if config.SchedulingTimeoutSeconds > 0 {
		rows, err := ListTimedOutSchedulingComputeTasks(w.DB, now-config.SchedulingTimeoutSeconds*1000, 100)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if err := w.failTimedOutTask(ctx, row, "SCHEDULING_TIMEOUT"); err != nil {
				return err
			}
		}
	}
	if config.RunningTimeoutSeconds > 0 {
		rows, err := ListTimedOutRunningComputeTasks(w.DB, now-config.RunningTimeoutSeconds*1000, 100)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if err := w.failTimedOutTask(ctx, row, "RUNNING_TIMEOUT"); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w WorkerLifecycle) ReleaseOrphanReservations(ctx context.Context, config SchedulerConfig) error {
	graceSeconds := config.OrphanReservationGraceSeconds
	if graceSeconds <= 0 {
		graceSeconds = DefaultSchedulerConfig().OrphanReservationGraceSeconds
	}
	now := w.now(ctx)
	return ReleaseOrphanComputeTaskReservations(ctx, w.DB, now, now-graceSeconds*1000)
}

func (w WorkerLifecycle) refreshTask(ctx context.Context, row ComputeTaskRecord) error {
	if row.ExternalJobID == "" {
		return nil
	}
	run, ok := w.latestActiveRun(ctx, row.ID, row.ExternalJobID)
	if !ok {
		return nil
	}
	result := w.Runner.Refresh(ctx, row.ExternalJobID)
	if result.ExternalJobID == "" {
		result.ExternalJobID = row.ExternalJobID
	}
	for _, line := range result.Logs {
		if err := w.writeLog(ctx, row.ID, run.ID, "runner", line); err != nil {
			return err
		}
	}
	outcome := NormalizeRunOutcome(runResultFromRunnerResult(result), row.Status)
	if outcome.Progress < row.ProgressPercent && !outcome.Terminal {
		outcome.Progress = row.ProgressPercent
	}
	now := w.now(ctx)
	var finishedAt *int64
	if outcome.Terminal {
		finishedAt = workerInt64Ptr(now)
	}
	resultJSON, err := marshalJSONObject(FirstMap(result.Result))
	if err != nil {
		return err
	}
	if err := CompleteComputeTaskRun(ctx, w.DB, CompleteComputeTaskRunRequest{
		RunID:         run.ID,
		Status:        outcome.Status,
		ExternalJobID: result.ExternalJobID,
		FinishedAt:    finishedAt,
		ResultJSON:    resultJSON,
		ErrorCode:     result.ErrorCode,
		ErrorMessage:  result.ErrorMessage,
	}); err != nil {
		return err
	}
	if err := UpdateComputeTaskState(ctx, w.DB, UpdateComputeTaskStateRequest{
		TaskID:             row.ID,
		Status:             outcome.Status,
		ProgressPercent:    outcome.Progress,
		CurrentStep:        outcome.Step,
		ScheduleResultJSON: row.ScheduleResultJSON,
		ExternalJobID:      result.ExternalJobID,
		ErrorCode:          result.ErrorCode,
		ErrorMessage:       result.ErrorMessage,
		UpdatedAt:          now,
		ScheduledAt:        row.ScheduledAt,
		StartedAt:          row.StartedAt,
		FinishedAt:         finishedAt,
	}); err != nil {
		return err
	}
	if outcome.Terminal {
		severity := "info"
		message := "compute task completed"
		if outcome.Status != "succeeded" {
			severity = "error"
			message = firstNonEmpty(result.ErrorMessage, "compute task failed")
		}
		if err := w.writeEvent(ctx, row.ID, run.ID, severity, outcome.Status, message, map[string]any{"result": result.Result}); err != nil {
			return err
		}
		if err := ReleaseComputeTaskReservationsForTask(ctx, w.DB, row.ID, outcome.Status, now); err != nil {
			return err
		}
	}
	return nil
}

func (w WorkerLifecycle) markQueuedTaskTimedOut(ctx context.Context, row ComputeTaskRecord) error {
	now := w.now(ctx)
	if err := UpdateComputeTaskState(ctx, w.DB, UpdateComputeTaskStateRequest{
		TaskID:             row.ID,
		Status:             "queued",
		ProgressPercent:    row.ProgressPercent,
		CurrentStep:        "waiting too long in queue",
		ScheduleResultJSON: row.ScheduleResultJSON,
		ExternalJobID:      row.ExternalJobID,
		ErrorCode:          "QUEUED_TIMEOUT",
		ErrorMessage:       "queued timeout reached",
		UpdatedAt:          now,
		ScheduledAt:        row.ScheduledAt,
		StartedAt:          row.StartedAt,
		FinishedAt:         row.FinishedAt,
	}); err != nil {
		return err
	}
	return w.writeEvent(ctx, row.ID, "", "warning", "QUEUED_TIMEOUT", "compute task has waited in queue longer than configured timeout", map[string]any{})
}

func (w WorkerLifecycle) failTimedOutTask(ctx context.Context, row ComputeTaskRecord, code string) error {
	now := w.now(ctx)
	message := TimeoutMessage(code)
	runID := ""
	if row.ExternalJobID != "" {
		cancelResult := w.Runner.Cancel(ctx, row.ExternalJobID)
		if run, ok := w.latestActiveRun(ctx, row.ID, row.ExternalJobID); ok {
			runID = run.ID
			for _, line := range cancelResult.Logs {
				if err := w.writeLog(ctx, row.ID, run.ID, "runner", line); err != nil {
					return err
				}
			}
			resultJSON, err := marshalJSONObject(FirstMap(cancelResult.Result))
			if err != nil {
				return err
			}
			if err := CompleteComputeTaskRun(ctx, w.DB, CompleteComputeTaskRunRequest{
				RunID:         run.ID,
				Status:        "failed",
				ExternalJobID: row.ExternalJobID,
				FinishedAt:    workerInt64Ptr(now),
				ResultJSON:    resultJSON,
				ErrorCode:     code,
				ErrorMessage:  message,
			}); err != nil {
				return err
			}
		}
	}
	if err := ReleaseComputeTaskReservationsForTask(ctx, w.DB, row.ID, code, now); err != nil {
		return err
	}
	if err := UpdateComputeTaskState(ctx, w.DB, UpdateComputeTaskStateRequest{
		TaskID:             row.ID,
		Status:             "failed",
		ProgressPercent:    100,
		CurrentStep:        message,
		ScheduleResultJSON: row.ScheduleResultJSON,
		ExternalJobID:      row.ExternalJobID,
		ErrorCode:          code,
		ErrorMessage:       message,
		UpdatedAt:          now,
		ScheduledAt:        row.ScheduledAt,
		StartedAt:          row.StartedAt,
		FinishedAt:         workerInt64Ptr(now),
	}); err != nil {
		return err
	}
	if err := w.writeLog(ctx, row.ID, runID, "scheduler", message); err != nil {
		return err
	}
	return w.writeEvent(ctx, row.ID, runID, "error", code, message, map[string]any{})
}

func (w WorkerLifecycle) latestActiveRun(ctx context.Context, taskID, externalJobID string) (ComputeTaskRunRecord, bool) {
	return latestActiveComputeTaskRun(w.DB, taskID, externalJobID)
}

func (w WorkerLifecycle) runnerType() string {
	if w.Runner == nil {
		return ""
	}
	return w.Runner.RunnerType()
}

func (w WorkerLifecycle) processTask(ctx context.Context, taskID string) error {
	if w.ProcessTask == nil {
		return nil
	}
	return w.ProcessTask(ctx, taskID)
}

func (w WorkerLifecycle) now(ctx context.Context) int64 {
	if w.Now != nil {
		return w.Now(ctx)
	}
	return time.Now().UnixMilli()
}

func runResultFromRunnerResult(result RunnerResult) RunResult {
	return RunResult{
		OK:           result.OK,
		Status:       result.Status,
		Progress:     result.Progress,
		CurrentStep:  result.CurrentStep,
		Terminal:     result.Terminal,
		ErrorMessage: result.ErrorMessage,
	}
}

func marshalJSONObject(value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func workerInt64Ptr(value int64) *int64 {
	return &value
}

func (w WorkerLifecycle) writeEvent(ctx context.Context, taskID, runID, severity, reason, message string, payload map[string]any) error {
	if w.WriteEvent == nil {
		return nil
	}
	return w.WriteEvent(ctx, taskID, runID, severity, reason, message, payload)
}

func (w WorkerLifecycle) writeLog(ctx context.Context, taskID, runID, source, message string) error {
	if w.WriteLog == nil {
		return nil
	}
	return w.WriteLog(ctx, taskID, runID, source, message)
}
