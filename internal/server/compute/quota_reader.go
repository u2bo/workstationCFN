package compute

import (
	"context"
	"database/sql"

	dbq "workstation-cfn/internal/db"
)

type QuotaReader struct {
	DB *sql.DB

	ResolveSubjectName func(context.Context, string) (string, error)
	TaskResponse       func(ComputeTaskRecord) map[string]any
}

func (r QuotaReader) List(ctx context.Context) (map[string]any, error) {
	rows, err := ListComputeQuotaPolicies(r.DB)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	summary := map[string]any{
		"total":         int64(len(rows)),
		"active":        int64(0),
		"disabled":      int64(0),
		"blocked_tasks": int64(0),
	}
	for _, row := range rows {
		item, err := r.FromDBRow(ctx, QuotaPolicyRecordToDB(row), false)
		if err != nil {
			return nil, err
		}
		summary[row.Status] = intValue(summary[row.Status]) + 1
		items = append(items, item)
	}
	return map[string]any{"items": items, "summary": summary}, nil
}

func (r QuotaReader) Detail(ctx context.Context, quotaID string) (map[string]any, error) {
	row, err := GetComputeQuotaPolicy(r.DB, quotaID)
	if err != nil {
		return nil, err
	}
	return r.FromDBRow(ctx, QuotaPolicyRecordToDB(row), true)
}

func (r QuotaReader) FromDBRow(ctx context.Context, row dbq.ComputeQuotaPolicy, detail bool) (map[string]any, error) {
	usage, err := r.usageForPolicy(row)
	if err != nil {
		return nil, err
	}
	limits := DBQuotaPolicyLimits(row)
	item := map[string]any{
		"id":               row.ID,
		"name":             row.Name,
		"description":      row.Description,
		"subject_type":     row.SubjectType,
		"subject_id":       row.SubjectID,
		"scope_type":       row.ScopeType,
		"queue_id":         nullableString(dbNullString(row.QueueID)),
		"pool_id":          nullableString(dbNullString(row.PoolID)),
		"status":           row.Status,
		"created_by":       nullableString(dbNullString(row.CreatedBy)),
		"created_at":       isoMillis(row.CreatedAt),
		"updated_at":       isoMillis(row.UpdatedAt),
		"limits":           limits,
		"usage":            QuotaUsageMap(usage),
		"remaining":        QuotaRemainingMap(limits, usage),
		"max_active_tasks": NullInt64Value(row.MaxActiveTasks),
		"max_queued_tasks": NullInt64Value(row.MaxQueuedTasks),
		"max_gpu_count":    NullInt64Value(row.MaxGpuCount),
		"max_npu_count":    NullInt64Value(row.MaxNpuCount),
		"max_cpu_milli":    NullInt64Value(row.MaxCpuMilli),
		"max_memory_bytes": NullInt64Value(row.MaxMemoryBytes),
	}
	r.attachSubjectName(ctx, item, row)
	r.attachScopeNames(item, row)
	if detail {
		blocked, err := r.blockedTasks(row)
		if err != nil {
			return nil, err
		}
		item["blocked_tasks"] = blocked
	}
	return item, nil
}

func (r QuotaReader) usageForPolicy(row dbq.ComputeQuotaPolicy) (QuotaUsage, error) {
	queueScope, poolScope := DBQuotaScopeIDs(row)
	return ComputeQuotaUsageForUserScope(r.DB, row.SubjectID, queueScope, poolScope)
}

func (r QuotaReader) blockedTasks(row dbq.ComputeQuotaPolicy) ([]map[string]any, error) {
	queueScope, poolScope := DBQuotaScopeIDs(row)
	rows, err := ListQuotaBlockedComputeTasks(r.DB, row.SubjectID, queueScope, poolScope, 20)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, task := range rows {
		item := map[string]any{"id": task.ID, "status": task.Status}
		if r.TaskResponse != nil {
			item = r.TaskResponse(task)
		}
		item["blocked_by"] = task.ErrorCode
		items = append(items, item)
	}
	return items, nil
}

func (r QuotaReader) attachSubjectName(ctx context.Context, item map[string]any, row dbq.ComputeQuotaPolicy) {
	if r.ResolveSubjectName == nil {
		return
	}
	name, err := r.ResolveSubjectName(ctx, row.SubjectID)
	if err != nil {
		item["warning"] = firstNonEmpty(stringValue(item["warning"]), "quota subject user lookup failed")
		return
	}
	if name != "" {
		item["subject_name"] = name
	}
}

func (r QuotaReader) attachScopeNames(item map[string]any, row dbq.ComputeQuotaPolicy) {
	if row.QueueID.Valid {
		queue, err := GetComputeQueue(r.DB, row.QueueID.String)
		if err != nil {
			item["warning"] = firstNonEmpty(stringValue(item["warning"]), "quota queue lookup failed")
		} else {
			item["queue_name"] = queue.Name
		}
	}
	if row.PoolID.Valid {
		pool, err := GetComputePool(r.DB, row.PoolID.String)
		if err != nil {
			item["warning"] = firstNonEmpty(stringValue(item["warning"]), "quota pool lookup failed")
		} else {
			item["pool_name"] = pool.Name
		}
	}
}
