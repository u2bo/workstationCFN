package compute

import (
	"context"
	"database/sql"
)

type TaskRuntimeRead struct {
	DB *sql.DB
}

func (r TaskRuntimeRead) TaskEvents(taskID string) []map[string]any {
	rows, err := ListComputeTaskEvents(r.DB, taskID)
	if err != nil {
		return []map[string]any{}
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, map[string]any{
			"id":         row.ID,
			"task_id":    row.TaskID,
			"run_id":     row.RunID,
			"severity":   row.Severity,
			"reason":     row.Reason,
			"message":    row.Message,
			"payload":    JSONAny(row.PayloadJSON, map[string]any{}),
			"created_at": isoMillis(row.CreatedAt),
		})
	}
	return items
}

func (r TaskRuntimeRead) TaskRuns(taskID string) []map[string]any {
	rows, err := ListComputeTaskRuns(r.DB, taskID)
	if err != nil {
		return []map[string]any{}
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, map[string]any{
			"id":              row.ID,
			"task_id":         row.TaskID,
			"attempt":         row.Attempt,
			"status":          row.Status,
			"runner_type":     row.RunnerType,
			"external_job_id": row.ExternalJobID,
			"node_id":         row.NodeID,
			"started_at":      isoMillisPtr(row.StartedAt),
			"finished_at":     isoMillisPtr(row.FinishedAt),
			"result":          JSONAny(row.ResultJSON, map[string]any{}),
			"error_code":      nullableString(row.ErrorCode),
			"error_message":   nullableString(row.ErrorMessage),
			"created_at":      isoMillis(row.CreatedAt),
		})
	}
	return items
}

func (r TaskRuntimeRead) TaskLogs(ctx context.Context, taskID string, tail int) ([]map[string]any, error) {
	if _, err := GetComputeTask(r.DB, taskID); err != nil {
		return nil, err
	}
	rows, err := ListComputeTaskLogs(r.DB, taskID, int64(tail))
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for i := len(rows) - 1; i >= 0; i-- {
		row := rows[i]
		items = append(items, map[string]any{
			"id":         row.ID,
			"task_id":    row.TaskID,
			"run_id":     row.RunID,
			"source":     row.Source,
			"message":    row.Message,
			"created_at": isoMillis(row.CreatedAt),
		})
	}
	return items, nil
}
