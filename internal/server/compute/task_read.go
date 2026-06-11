package compute

import (
	"context"
	"database/sql"
	"time"
)

func (r TaskRead) List(ctx context.Context, page, pageSize int) ([]map[string]any, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	rows, err := ListComputeTasks(r.DB, int64(pageSize), int64((page-1)*pageSize))
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, r.FromRecord(ctx, row, false))
	}
	return items, nil
}

type TaskRead struct {
	DB          *sql.DB
	RuntimeRead TaskRuntimeRead
	NowMillis   func() int64
	QueueMap    func(QueueRecord) map[string]any
	TemplateMap func(ComputeTaskTemplateRecord) map[string]any
	NodeMap     func(context.Context, string) (map[string]any, error)
	PoolMap     func(ComputePoolRecord) map[string]any
}

func (r TaskRead) Detail(ctx context.Context, taskID string) (map[string]any, error) {
	row, err := GetComputeTask(r.DB, taskID)
	if err != nil {
		return nil, err
	}
	return r.FromRecord(ctx, row, true), nil
}

func (r TaskRead) FromRecord(ctx context.Context, row ComputeTaskRecord, detail bool) map[string]any {
	item := map[string]any{
		"id":               row.ID,
		"name":             row.Name,
		"template_id":      row.TemplateID,
		"task_type":        row.TaskType,
		"node_id":          row.NodeID,
		"pool_id":          row.PoolID,
		"scheduling_mode":  row.SchedulingMode,
		"queue_id":         row.QueueID,
		"status":           row.Status,
		"priority":         row.Priority,
		"image":            row.Image,
		"command":          JSONAny(row.CommandJSON, []any{}),
		"env":              JSONAny(row.EnvJSON, map[string]any{}),
		"parameters":       JSONAny(row.ParametersJSON, map[string]any{}),
		"resource_request": JSONAny(row.ResourceRequestJSON, map[string]any{}),
		"schedule_result":  JSONAny(row.ScheduleResultJSON, map[string]any{}),
		"runner_type":      row.RunnerType,
		"external_job_id":  row.ExternalJobID,
		"progress_percent": row.ProgressPercent,
		"current_step":     row.CurrentStep,
		"error_code":       row.ErrorCode,
		"error_message":    row.ErrorMessage,
		"created_by":       row.CreatedBy,
		"created_at":       isoMillis(row.CreatedAt),
		"updated_at":       isoMillis(row.UpdatedAt),
		"queued_at":        isoMillisPtr(row.QueuedAt),
		"scheduled_at":     isoMillisPtr(row.ScheduledAt),
		"started_at":       isoMillisPtr(row.StartedAt),
		"finished_at":      isoMillisPtr(row.FinishedAt),
	}
	if row.Status == "queued" {
		item["queue_position"] = r.queuePosition(row)
		item["queue_wait_seconds"] = QueueWaitSeconds(r.nowMillis(), pointerInt64Value(row.QueuedAt), row.QueuedAt != nil)
	}
	item["eta"] = r.eta(row)
	if row.QueueID != "" {
		if queue, err := GetComputeQueue(r.DB, row.QueueID); err == nil {
			item["queue_name"] = queue.Name
			item["queue_status"] = queue.Status
			if r.QueueMap != nil {
				item["queue"] = r.QueueMap(queue)
			}
		}
	}
	if reservation, ok := r.activeReservation(row.ID); ok {
		item["reservation"] = ReservationResponseFromRecord(reservation)
		item["reservation_summary"] = ReservationSummary(reservationFromRecord(reservation))
	} else if reservations := r.taskReservations(row.ID); len(reservations) > 0 {
		item["reservation_summary"] = ReservationSummaryMap(reservations[0])
	}
	if template, err := GetComputeTaskTemplate(r.DB, row.TemplateID); err == nil {
		item["template_name"] = template.Name
		if r.TemplateMap != nil {
			item["template"] = r.TemplateMap(template)
		}
	}
	if row.NodeID != "" && r.NodeMap != nil {
		if node, err := r.NodeMap(ctx, row.NodeID); err == nil {
			item["node"] = node
		}
	}
	if row.PoolID != "" {
		if pool, err := GetComputePool(r.DB, row.PoolID); err == nil {
			item["pool_name"] = pool.Name
			if r.PoolMap != nil {
				item["pool"] = r.PoolMap(pool)
			}
		}
	}
	if detail {
		item["runs"] = r.runtimeRead().TaskRuns(row.ID)
		item["events"] = r.runtimeRead().TaskEvents(row.ID)
		item["reservations"] = r.taskReservations(row.ID)
	}
	return item
}

func (r TaskRead) queuePosition(row ComputeTaskRecord) int64 {
	queuedAt := QueuePositionAnchor(row.CreatedAt, pointerInt64Value(row.QueuedAt), row.QueuedAt != nil)
	if row.QueueID != "" {
		count, err := CountQueuedComputeTasksBefore(r.DB, QueuePositionRequest{
			QueueID:  row.QueueID,
			Priority: row.Priority,
			QueuedAt: queuedAt,
			TaskID:   row.ID,
		})
		if err == nil {
			return count + 1
		}
	}
	count, err := CountQueuedComputeTasksBefore(r.DB, QueuePositionRequest{
		Priority: row.Priority,
		QueuedAt: queuedAt,
		TaskID:   row.ID,
	})
	if err != nil {
		return 0
	}
	return count + 1
}

func (r TaskRead) activeReservation(taskID string) (ReservationRecord, bool) {
	row, err := GetActiveComputeTaskReservation(r.DB, taskID)
	return row, err == nil
}

func (r TaskRead) taskReservations(taskID string) []map[string]any {
	rows, err := ListComputeTaskReservations(r.DB, taskID)
	if err != nil {
		return []map[string]any{}
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, ReservationResponseFromRecord(row))
	}
	return items
}

func (r TaskRead) runtimeRead() TaskRuntimeRead {
	if r.RuntimeRead.DB != nil {
		return r.RuntimeRead
	}
	return TaskRuntimeRead{DB: r.DB}
}

func (r TaskRead) nowMillis() int64 {
	if r.NowMillis != nil {
		return r.NowMillis()
	}
	return time.Now().UnixMilli()
}

func (r TaskRead) eta(row ComputeTaskRecord) map[string]any {
	return ETAEstimator{
		DB:        r.DB,
		NowMillis: r.nowMillis,
	}.Estimate(row).Map()
}

func reservationFromRecord(record ReservationRecord) Reservation {
	return Reservation{
		CPUMilli:    record.CPUMilli,
		MemoryBytes: record.MemoryBytes,
		GPUCount:    record.GPUCount,
		NPUCount:    record.NPUCount,
		Status:      record.Status,
	}
}

func pointerInt64Value(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}
