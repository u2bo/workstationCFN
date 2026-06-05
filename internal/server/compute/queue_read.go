package compute

import (
	"context"
	"database/sql"
)

type QueueRead struct {
	DB           *sql.DB
	TaskResponse func(ComputeTaskRecord) map[string]any
}

func (r QueueRead) List(ctx context.Context) (map[string]any, error) {
	rows, err := ListComputeQueues(r.DB)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	summary := map[string]any{"total": int64(len(rows)), "active": int64(0), "paused": int64(0)}
	for _, row := range rows {
		item, err := r.summary(ctx, row)
		if err != nil {
			return nil, err
		}
		summary[row.Status] = intValue(summary[row.Status]) + 1
		items = append(items, item)
	}
	return map[string]any{"items": items, "summary": summary}, nil
}

func (r QueueRead) Detail(ctx context.Context, queueID string) (map[string]any, error) {
	row, err := GetComputeQueue(r.DB, queueID)
	if err != nil {
		return nil, err
	}
	item, err := r.summary(ctx, row)
	if err != nil {
		return nil, err
	}
	waitingSummary, err := ComputeQueueWaitingReasonSummary(r.DB, row.ID)
	if err != nil {
		return nil, err
	}
	item["waiting_reason_summary"] = waitingSummary
	item["queued_tasks"] = r.tasksByStatus(row.ID, "queued", 20)
	item["active_tasks"] = r.activeTasks(row.ID, 20)
	item["recent_failed_tasks"] = r.tasksByStatus(row.ID, "failed", 10)
	item["recent_succeeded_tasks"] = r.tasksByStatus(row.ID, "succeeded", 10)
	return item, nil
}

func (r QueueRead) summary(_ context.Context, row QueueRecord) (map[string]any, error) {
	item := queueResponseFromRow(row)
	statusRows, err := ComputeQueueTaskStatusSummary(r.DB, row.ID)
	if err != nil {
		return nil, err
	}
	for status, count := range statusRows {
		item[status+"_task_count"] = count
	}
	for _, key := range []string{"queued_task_count", "scheduling_task_count", "pulling_task_count", "running_task_count", "failed_task_count", "succeeded_task_count", "canceled_task_count", "blocked_task_count"} {
		if _, ok := item[key]; !ok {
			item[key] = int64(0)
		}
	}
	item["active_task_count"] = intValue(item["scheduling_task_count"]) + intValue(item["pulling_task_count"]) + intValue(item["running_task_count"])
	reservations, err := ListActiveReservationsForQueue(r.DB, row.ID)
	if err != nil {
		return nil, err
	}
	item["reservation_summary"] = ReservationCollectionSummary(reservations)
	if row.ComputePoolID != "" {
		if name, ok, err := ComputePoolName(r.DB, row.ComputePoolID); err == nil && ok {
			item["pool_name"] = name
		}
	}
	return item, nil
}

func (r QueueRead) tasksByStatus(queueID, status string, limit int64) []map[string]any {
	rows, err := ListTasksByQueueAndStatus(r.DB, queueID, status, limit)
	if err != nil {
		return []map[string]any{}
	}
	return r.taskItems(rows)
}

func (r QueueRead) activeTasks(queueID string, limit int64) []map[string]any {
	rows, err := ListActiveTasksByQueue(r.DB, queueID, limit)
	if err != nil {
		return []map[string]any{}
	}
	return r.taskItems(rows)
}

func (r QueueRead) taskItems(rows []ComputeTaskRecord) []map[string]any {
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, r.taskResponse(row))
	}
	return items
}

func (r QueueRead) taskResponse(row ComputeTaskRecord) map[string]any {
	if r.TaskResponse != nil {
		return r.TaskResponse(row)
	}
	return map[string]any{"id": row.ID, "status": row.Status}
}

func queueResponseFromRow(row QueueRecord) map[string]any {
	return map[string]any{
		"id":               row.ID,
		"name":             row.Name,
		"description":      row.Description,
		"status":           row.Status,
		"priority":         row.Priority,
		"max_active_tasks": row.MaxActiveTasks,
		"compute_pool_id":  row.ComputePoolID,
		"is_default":       row.IsDefault,
		"created_at":       isoMillis(row.CreatedAt),
		"updated_at":       isoMillis(row.UpdatedAt),
	}
}
