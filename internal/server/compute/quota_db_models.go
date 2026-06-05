package compute

import (
	"database/sql"

	dbq "workstation-cfn/internal/db"
	servershared "workstation-cfn/internal/server/shared"
)

func QuotaPolicyRecordToDB(record QuotaPolicyRecord) dbq.ComputeQuotaPolicy {
	return dbq.ComputeQuotaPolicy{
		ID:             record.ID,
		Name:           record.Name,
		Description:    record.Description,
		SubjectType:    record.SubjectType,
		SubjectID:      record.SubjectID,
		ScopeType:      record.ScopeType,
		QueueID:        servershared.SQLNullString(record.QueueID),
		PoolID:         servershared.SQLNullString(record.PoolID),
		MaxActiveTasks: Int64PtrToNull(record.MaxActiveTasks),
		MaxQueuedTasks: Int64PtrToNull(record.MaxQueuedTasks),
		MaxGpuCount:    Int64PtrToNull(record.MaxGPUCount),
		MaxNpuCount:    Int64PtrToNull(record.MaxNPUCount),
		MaxCpuMilli:    Int64PtrToNull(record.MaxCPUMilli),
		MaxMemoryBytes: Int64PtrToNull(record.MaxMemoryBytes),
		Status:         record.Status,
		CreatedBy:      servershared.SQLNullString(record.CreatedBy),
		CreatedAt:      record.CreatedAt,
		UpdatedAt:      record.UpdatedAt,
		DeletedAt:      Int64PtrToNull(record.DeletedAt),
	}
}

func DBQuotaPolicyLimits(row dbq.ComputeQuotaPolicy) map[string]any {
	return QuotaLimits(DBQuotaPolicyToQuotaPolicy(row))
}

func DBQuotaPolicyToQuotaPolicy(row dbq.ComputeQuotaPolicy) QuotaPolicy {
	return QuotaPolicy{
		ID:             row.ID,
		Name:           row.Name,
		ScopeType:      row.ScopeType,
		QueueID:        dbNullString(row.QueueID),
		PoolID:         dbNullString(row.PoolID),
		MaxActiveTasks: Int64PtrFromNull(row.MaxActiveTasks),
		MaxQueuedTasks: Int64PtrFromNull(row.MaxQueuedTasks),
		MaxGPUCount:    Int64PtrFromNull(row.MaxGpuCount),
		MaxNPUCount:    Int64PtrFromNull(row.MaxNpuCount),
		MaxCPUMilli:    Int64PtrFromNull(row.MaxCpuMilli),
		MaxMemoryBytes: Int64PtrFromNull(row.MaxMemoryBytes),
	}
}

func DBQuotaPolicyToQuotaRequest(row dbq.ComputeQuotaPolicy) QuotaRequest {
	return QuotaRequest{
		Name:           row.Name,
		Description:    row.Description,
		SubjectType:    row.SubjectType,
		SubjectID:      row.SubjectID,
		ScopeType:      row.ScopeType,
		QueueID:        dbNullString(row.QueueID),
		PoolID:         dbNullString(row.PoolID),
		MaxActiveTasks: Int64PtrFromNull(row.MaxActiveTasks),
		MaxQueuedTasks: Int64PtrFromNull(row.MaxQueuedTasks),
		MaxGPUCount:    Int64PtrFromNull(row.MaxGpuCount),
		MaxNPUCount:    Int64PtrFromNull(row.MaxNpuCount),
		MaxCPUMilli:    Int64PtrFromNull(row.MaxCpuMilli),
		MaxMemoryBytes: Int64PtrFromNull(row.MaxMemoryBytes),
		Status:         row.Status,
	}
}

func DBQuotaScopeIDs(row dbq.ComputeQuotaPolicy) (string, string) {
	return QuotaScopeIDs(DBQuotaPolicyToQuotaPolicy(row))
}

func Int64PtrToNull(value *int64) sql.NullInt64 {
	if value == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *value, Valid: true}
}

func Int64PtrFromNull(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	raw := value.Int64
	return &raw
}

func NullInt64Value(value sql.NullInt64) any {
	if value.Valid {
		return value.Int64
	}
	return nil
}

func dbNullString(value sql.NullString) string {
	if value.Valid {
		return value.String
	}
	return ""
}
