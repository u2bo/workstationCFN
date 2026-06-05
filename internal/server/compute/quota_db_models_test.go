package compute

import (
	"database/sql"
	"testing"

	dbq "workstation-cfn/internal/db"
)

func TestDBQuotaPolicyConverters(t *testing.T) {
	row := dbq.ComputeQuotaPolicy{
		ID:             "quota_1",
		Name:           "quota",
		ScopeType:      "queue",
		QueueID:        sql.NullString{String: "queue_1", Valid: true},
		MaxActiveTasks: sql.NullInt64{Int64: 2, Valid: true},
		MaxGpuCount:    sql.NullInt64{Int64: 1, Valid: true},
	}

	policy := DBQuotaPolicyToQuotaPolicy(row)
	if policy.QueueID != "queue_1" || policy.MaxActiveTasks == nil || *policy.MaxActiveTasks != 2 {
		t.Fatalf("DBQuotaPolicyToQuotaPolicy() = %+v", policy)
	}
	if limits := DBQuotaPolicyLimits(row); limits["max_active_tasks"] != int64(2) || limits["max_gpu_count"] != int64(1) {
		t.Fatalf("DBQuotaPolicyLimits() = %#v", limits)
	}
	if queueID, poolID := DBQuotaScopeIDs(row); queueID != "queue_1" || poolID != "" {
		t.Fatalf("DBQuotaScopeIDs() = %q, %q", queueID, poolID)
	}
	if got := NullInt64Value(row.MaxActiveTasks); got != int64(2) {
		t.Fatalf("NullInt64Value() = %#v", got)
	}

	record := QuotaPolicyRecord{
		ID:             "quota_2",
		Name:           "record",
		ScopeType:      "pool",
		PoolID:         "pool_1",
		MaxMemoryBytes: testInt64Ptr(1024),
	}
	dbRow := QuotaPolicyRecordToDB(record)
	if !dbRow.PoolID.Valid || dbRow.PoolID.String != "pool_1" || !dbRow.MaxMemoryBytes.Valid || dbRow.MaxMemoryBytes.Int64 != 1024 {
		t.Fatalf("QuotaPolicyRecordToDB() = %+v", dbRow)
	}
}

func testInt64Ptr(value int64) *int64 {
	return &value
}
