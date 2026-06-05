package topology

import (
	"context"
	"database/sql"

	servercompute "workstation-cfn/internal/server/compute"
	serverobservability "workstation-cfn/internal/server/observability"
	serverservices "workstation-cfn/internal/server/services"
	servershared "workstation-cfn/internal/server/shared"
)

type Read struct {
	DB *sql.DB

	PoolItem    func(context.Context, servercompute.ComputePoolRecord) (map[string]any, error)
	QueueItem   func(context.Context, servercompute.QueueRecord) (map[string]any, error)
	QuotaItem   func(context.Context, servercompute.QuotaPolicyRecord) (map[string]any, error)
	NodeItem    func(context.Context, servercompute.ComputePoolNodeRecord) (map[string]any, error)
	ServiceItem func(context.Context, string) (map[string]any, error)
	TaskItem    func(servercompute.ComputeTaskRecord) map[string]any
}

func (r Read) LoadPools(ctx context.Context) ([]map[string]any, error) {
	rows, err := servercompute.ListComputePools(r.DB)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		item, err := r.poolItem(ctx, row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r Read) LoadQueues(ctx context.Context) ([]map[string]any, error) {
	rows, err := servercompute.ListComputeQueues(r.DB)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		item, err := r.queueItem(ctx, row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r Read) LoadQuotaPolicies(ctx context.Context) ([]map[string]any, error) {
	rows, err := servercompute.ListComputeQuotaPolicies(r.DB)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		item, err := r.quotaItem(ctx, row)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r Read) LoadNodes(ctx context.Context) ([]map[string]any, error) {
	rows, err := servercompute.ListComputeNodes(r.DB)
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

func (r Read) LoadServices(ctx context.Context) ([]map[string]any, error) {
	serviceIDs, err := serverservices.ListServiceIDs(r.DB)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(serviceIDs))
	for _, serviceID := range serviceIDs {
		item, err := r.serviceItem(ctx, serviceID)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r Read) LoadTasks(_ context.Context) ([]map[string]any, error) {
	rows, err := servercompute.ListComputeTasks(r.DB, 500, 0)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, r.taskItem(row))
	}
	return items, nil
}

func (r Read) LoadReservations(_ context.Context) ([]map[string]any, error) {
	records, err := servercompute.ListActiveReservations(r.DB)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(records))
	for _, record := range records {
		items = append(items, map[string]any{
			"id":           record.ID,
			"task_id":      record.TaskID,
			"run_id":       record.RunID,
			"node_id":      record.NodeID,
			"status":       record.Status,
			"cpu_milli":    record.CPUMilli,
			"memory_bytes": record.MemoryBytes,
			"gpu_count":    record.GPUCount,
			"npu_count":    record.NPUCount,
			"reason":       record.Reason,
			"reserved_at":  servershared.ISO(record.ReservedAt),
			"released_at":  TimePtr(record.ReleasedAt),
			"created_at":   servershared.ISO(record.CreatedAt),
			"updated_at":   servershared.ISO(record.UpdatedAt),
		})
	}
	return items, nil
}

func (r Read) LoadAlerts(_ context.Context) ([]map[string]any, error) {
	records, err := serverobservability.ListUnresolvedAlerts(r.DB)
	if err != nil {
		return nil, err
	}
	return ObjectsToMaps(serverobservability.AlertResponsesFromRecords(records))
}

func (r Read) poolItem(ctx context.Context, row servercompute.ComputePoolRecord) (map[string]any, error) {
	if r.PoolItem != nil {
		return r.PoolItem(ctx, row)
	}
	return map[string]any{"id": row.ID}, nil
}

func (r Read) queueItem(ctx context.Context, row servercompute.QueueRecord) (map[string]any, error) {
	if r.QueueItem != nil {
		return r.QueueItem(ctx, row)
	}
	return map[string]any{"id": row.ID}, nil
}

func (r Read) quotaItem(ctx context.Context, row servercompute.QuotaPolicyRecord) (map[string]any, error) {
	if r.QuotaItem != nil {
		return r.QuotaItem(ctx, row)
	}
	return map[string]any{"id": row.ID}, nil
}

func (r Read) nodeItem(ctx context.Context, row servercompute.ComputePoolNodeRecord) (map[string]any, error) {
	if r.NodeItem != nil {
		return r.NodeItem(ctx, row)
	}
	return map[string]any{"id": row.ID}, nil
}

func (r Read) serviceItem(ctx context.Context, serviceID string) (map[string]any, error) {
	if r.ServiceItem != nil {
		return r.ServiceItem(ctx, serviceID)
	}
	return map[string]any{"id": serviceID}, nil
}

func (r Read) taskItem(row servercompute.ComputeTaskRecord) map[string]any {
	if r.TaskItem != nil {
		return r.TaskItem(row)
	}
	return map[string]any{"id": row.ID}
}
