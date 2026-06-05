package compute

import (
	"context"
	"database/sql"
)

type TaskOverviewRead struct {
	DB              *sql.DB
	SchedulerConfig func(context.Context) (SchedulerConfig, error)
	ActiveTaskCount func(context.Context) (int64, error)
	RecentTaskMap   func(ComputeTaskRecord) map[string]any
}

func (r TaskOverviewRead) Overview(ctx context.Context, recentLimit int) (map[string]any, error) {
	summary := map[string]any{
		"total":     int64(0),
		"queued":    int64(0),
		"running":   int64(0),
		"succeeded": int64(0),
		"failed":    int64(0),
		"blocked":   int64(0),
		"canceled":  int64(0),
	}
	statusSummary, err := ComputeTaskStatusSummary(r.DB)
	if err != nil {
		return nil, err
	}
	for status, count := range statusSummary {
		summary[status] = count
	}

	recentRows, err := ListComputeTasks(r.DB, int64(recentLimit), 0)
	if err != nil {
		return nil, err
	}
	recent := make([]map[string]any, 0, len(recentRows))
	for _, row := range recentRows {
		if r.RecentTaskMap != nil {
			recent = append(recent, r.RecentTaskMap(row))
			continue
		}
		recent = append(recent, map[string]any{"id": row.ID, "status": row.Status})
	}

	reservationSummary := map[string]any{
		"reserved_cpu_milli":    int64(0),
		"reserved_memory_bytes": int64(0),
		"reserved_gpu_count":    int64(0),
		"reserved_npu_count":    int64(0),
	}
	if reservations, err := ListActiveReservations(r.DB); err == nil {
		collection := ReservationCollectionSummary(reservations)
		reservationSummary["reserved_cpu_milli"] = collection["reserved_cpu_milli"]
		reservationSummary["reserved_memory_bytes"] = collection["reserved_memory_bytes"]
		reservationSummary["reserved_gpu_count"] = collection["reserved_gpu_count"]
		reservationSummary["reserved_npu_count"] = collection["reserved_npu_count"]
	}

	waitingReasonSummary, err := ComputeTaskWaitingReasonSummary(r.DB)
	if err != nil {
		return nil, err
	}

	config := DefaultSchedulerConfig()
	if r.SchedulerConfig != nil {
		config, err = r.SchedulerConfig(ctx)
		if err != nil {
			return nil, err
		}
	}
	activeCount, err := CountActiveComputeTasks(r.DB)
	if r.ActiveTaskCount != nil {
		activeCount, err = r.ActiveTaskCount(ctx)
	}
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"summary":                summary,
		"reservation_summary":    reservationSummary,
		"waiting_reason_summary": waitingReasonSummary,
		"scheduler_config": map[string]any{
			"max_active_tasks":                 config.MaxActiveTasks,
			"max_active_tasks_per_node":        config.MaxActiveTasksPerNode,
			"queued_timeout_seconds":           config.QueuedTimeoutSeconds,
			"scheduling_timeout_seconds":       config.SchedulingTimeoutSeconds,
			"running_timeout_seconds":          config.RunningTimeoutSeconds,
			"orphan_reservation_grace_seconds": config.OrphanReservationGraceSeconds,
		},
		"active_task_summary": map[string]any{
			"global_active_count": activeCount,
		},
		"timeout_summary": map[string]any{
			"queued_timeout_count":     0,
			"scheduling_timeout_count": 0,
			"running_timeout_count":    0,
		},
		"recent_tasks": recent,
	}, nil
}
