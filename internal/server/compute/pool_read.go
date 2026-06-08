package compute

import (
	"context"
	"database/sql"
	"time"
)

type PoolRead struct {
	DB *sql.DB

	PoolItem        func(ComputePoolRecord) map[string]any
	ResourceSummary func(context.Context, string) (map[string]any, error)
	NodeItem        func(context.Context, ComputePoolNodeRecord) (map[string]any, error)
	TaskItem        func(ComputeTaskRecord) map[string]any
	Health          func(map[string]any) string
	Admission       func(context.Context, ComputePoolRecord, string) (PoolAdmissionResult, error)
	Now             func(context.Context) time.Time
}

func (r PoolRead) List(ctx context.Context) (map[string]any, error) {
	rows, err := ListComputePools(r.DB)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	summary := map[string]any{
		"total":       int64(len(rows)),
		"active":      int64(0),
		"disabled":    int64(0),
		"maintenance": int64(0),
		"node_count":  int64(0),
	}
	for _, row := range rows {
		item, err := r.summary(ctx, row)
		if err != nil {
			return nil, err
		}
		summary[row.Status] = intValue(summary[row.Status]) + 1
		summary["node_count"] = intValue(summary["node_count"]) + intValue(item["node_count"])
		items = append(items, item)
	}
	return map[string]any{"items": items, "summary": summary}, nil
}

func (r PoolRead) Detail(ctx context.Context, poolID string) (map[string]any, error) {
	row, err := GetComputePool(r.DB, poolID)
	if err != nil {
		return nil, err
	}
	item, err := r.summary(ctx, row)
	if err != nil {
		return nil, err
	}
	nodes, err := r.Nodes(ctx, poolID)
	if err != nil {
		return nil, err
	}
	item["nodes"] = nodes
	reservations, err := r.reservations(poolID)
	if err != nil {
		return nil, err
	}
	item["reservations"] = reservations
	tasks, err := r.tasks(poolID, 20)
	if err != nil {
		return nil, err
	}
	item["tasks"] = tasks
	return item, nil
}

func (r PoolRead) Nodes(ctx context.Context, poolID string) ([]map[string]any, error) {
	return r.nodes(ctx, poolID)
}

func (r PoolRead) summary(ctx context.Context, row ComputePoolRecord) (map[string]any, error) {
	item := r.poolItem(row)
	resource, err := r.resourceSummary(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	for key, value := range resource {
		item[key] = value
	}
	admission, err := r.admission(ctx, row, "")
	if err != nil {
		return nil, err
	}
	item["admission_status"] = admission
	if r.Health != nil {
		item["health"] = r.Health(item)
	}
	return item, nil
}

func (r PoolRead) nodes(ctx context.Context, poolID string) ([]map[string]any, error) {
	rows, err := ListComputePoolNodes(r.DB, poolID)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		item, err := r.nodeItem(ctx, row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r PoolRead) reservations(poolID string) ([]map[string]any, error) {
	rows, err := ListActiveReservationsForPool(r.DB, poolID)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, ReservationResponseFromRecord(row))
	}
	return items, nil
}

func (r PoolRead) tasks(poolID string, limit int) ([]map[string]any, error) {
	rows, err := ListRecentTasksForPool(r.DB, poolID, limit)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, r.taskItem(row))
	}
	return items, nil
}

func (r PoolRead) poolItem(row ComputePoolRecord) map[string]any {
	if r.PoolItem != nil {
		return r.PoolItem(row)
	}
	return PoolMap(row)
}

func (r PoolRead) resourceSummary(ctx context.Context, poolID string) (map[string]any, error) {
	if r.ResourceSummary == nil {
		return map[string]any{}, nil
	}
	return r.ResourceSummary(ctx, poolID)
}

func (r PoolRead) nodeItem(ctx context.Context, row ComputePoolNodeRecord) (map[string]any, error) {
	if r.NodeItem != nil {
		return r.NodeItem(ctx, row)
	}
	return map[string]any{"id": row.ID}, nil
}

func (r PoolRead) taskItem(row ComputeTaskRecord) map[string]any {
	if r.TaskItem != nil {
		return r.TaskItem(row)
	}
	return map[string]any{"id": row.ID, "status": row.Status}
}

func (r PoolRead) admission(ctx context.Context, row ComputePoolRecord, taskType string) (PoolAdmissionResult, error) {
	if r.Admission != nil {
		return r.Admission(ctx, row, taskType)
	}
	defaultQueueExists := true
	return EvaluatePoolAdmission(PoolAdmissionInput{
		Pool:               PoolAdmissionPoolFromRecord(row),
		TaskType:           taskType,
		DefaultQueueExists: defaultQueueExists,
		Now:                r.now(ctx),
	}), nil
}

func (r PoolRead) now(ctx context.Context) time.Time {
	if r.Now != nil {
		return r.Now(ctx)
	}
	return time.Now()
}
