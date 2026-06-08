package compute

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"
)

func TestQuotaManagementCreateUpdateDeleteAndConflict(t *testing.T) {
	sqlDB := newQuotaManagementTestDB(t)
	service := QuotaManagement{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 2000 },
		NewID: func(prefix string) string {
			return prefix + "_1"
		},
		SubjectExists: func(context.Context, string) (bool, error) {
			return true, nil
		},
		Detail: func(_ context.Context, id string) (map[string]any, error) {
			record, err := GetComputeQuotaPolicy(sqlDB, id)
			if err != nil {
				return nil, err
			}
			return map[string]any{"id": record.ID, "name": record.Name, "scope_type": record.ScopeType}, nil
		},
	}

	item, err := service.CreateQuota(context.Background(), QuotaRequest{
		Name:           "User Quota",
		SubjectType:    "user",
		SubjectID:      "usr_1",
		ScopeType:      "global",
		MaxActiveTasks: int64Ptr(1),
		Status:         "active",
	}, "usr_admin")
	if err != nil {
		t.Fatalf("create quota: %v", err)
	}
	if item["id"] != "cquota_1" || item["scope_type"] != "global" {
		t.Fatalf("unexpected created quota detail: %+v", item)
	}

	_, err = service.CreateQuota(context.Background(), QuotaRequest{
		Name:           "User Quota 2",
		SubjectType:    "user",
		SubjectID:      "usr_1",
		ScopeType:      "global",
		MaxActiveTasks: int64Ptr(2),
		Status:         "active",
	}, "usr_admin")
	if err == nil {
		t.Fatalf("expected active quota conflict")
	}
	var validationErr RequestValidationError
	if !errors.As(err, &validationErr) || validationErr.Code != "QUOTA_POLICY_CONFLICT" {
		t.Fatalf("expected QUOTA_POLICY_CONFLICT, got %v", err)
	}

	item, err = service.UpdateQuota(context.Background(), "cquota_1", QuotaRequest{
		Name:           "Updated Quota",
		MaxQueuedTasks: int64Ptr(5),
	})
	if err != nil {
		t.Fatalf("update quota: %v", err)
	}
	if item["name"] != "Updated Quota" {
		t.Fatalf("unexpected updated quota detail: %+v", item)
	}
	record, err := GetComputeQuotaPolicy(sqlDB, "cquota_1")
	if err != nil {
		t.Fatalf("get updated quota: %v", err)
	}
	if record.Name != "Updated Quota" || record.MaxQueuedTasks == nil || *record.MaxQueuedTasks != 5 || record.MaxActiveTasks == nil || *record.MaxActiveTasks != 1 {
		t.Fatalf("unexpected updated quota record: %+v", record)
	}

	if err := service.DeleteQuota(context.Background(), "cquota_1"); err != nil {
		t.Fatalf("delete quota: %v", err)
	}
	if _, err := GetComputeQuotaPolicy(sqlDB, "cquota_1"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected deleted quota hidden, got %v", err)
	}
}

func TestQuotaManagementValidatesSubjectAndScopeTargets(t *testing.T) {
	sqlDB := newQuotaManagementTestDB(t)
	if _, err := sqlDB.Exec(`INSERT INTO compute_queues (id, name, status, priority, max_active_tasks, created_at, updated_at) VALUES ('queue_1', 'Queue 1', 'active', 50, 0, 1000, 1000)`); err != nil {
		t.Fatalf("seed queue: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO compute_pools (id, name, status, created_at, updated_at) VALUES ('pool_1', 'Pool 1', 'active', 1000, 1000)`); err != nil {
		t.Fatalf("seed pool: %v", err)
	}

	service := QuotaManagement{
		DB:  sqlDB,
		Now: func(context.Context) int64 { return 2000 },
		NewID: func(prefix string) string {
			return prefix + "_1"
		},
		SubjectExists: func(_ context.Context, subjectID string) (bool, error) {
			return subjectID == "usr_1", nil
		},
	}

	cases := []struct {
		name string
		req  QuotaRequest
		code string
	}{
		{
			name: "missing subject",
			req: QuotaRequest{
				Name:           "Missing subject",
				SubjectType:    "user",
				SubjectID:      "usr_missing",
				ScopeType:      "global",
				MaxActiveTasks: int64Ptr(1),
				Status:         "active",
			},
			code: "NOT_FOUND",
		},
		{
			name: "missing queue",
			req: QuotaRequest{
				Name:           "Missing queue",
				SubjectType:    "user",
				SubjectID:      "usr_1",
				ScopeType:      "queue",
				QueueID:        "queue_missing",
				MaxActiveTasks: int64Ptr(1),
				Status:         "active",
			},
			code: "NOT_FOUND",
		},
		{
			name: "missing pool",
			req: QuotaRequest{
				Name:           "Missing pool",
				SubjectType:    "user",
				SubjectID:      "usr_1",
				ScopeType:      "pool",
				PoolID:         "pool_missing",
				MaxActiveTasks: int64Ptr(1),
				Status:         "active",
			},
			code: "NOT_FOUND",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.CreateQuota(context.Background(), tt.req, "usr_admin")
			if err == nil {
				t.Fatalf("expected create to fail")
			}
			var validationErr RequestValidationError
			if !errors.As(err, &validationErr) || validationErr.Code != tt.code {
				t.Fatalf("expected %s, got %v", tt.code, err)
			}
		})
	}
}

func newQuotaManagementTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
		`CREATE TABLE compute_quota_policies (
		  id TEXT PRIMARY KEY,
		  name TEXT NOT NULL,
		  description TEXT NOT NULL DEFAULT '',
		  subject_type TEXT NOT NULL,
		  subject_id TEXT NOT NULL,
		  scope_type TEXT NOT NULL,
		  queue_id TEXT,
		  pool_id TEXT,
		  max_active_tasks INTEGER,
		  max_queued_tasks INTEGER,
		  max_gpu_count INTEGER,
		  max_npu_count INTEGER,
		  max_cpu_milli INTEGER,
		  max_memory_bytes INTEGER,
		  status TEXT NOT NULL,
		  created_by TEXT,
		  created_at INTEGER NOT NULL,
		  updated_at INTEGER NOT NULL,
		  deleted_at INTEGER
		)`,
		`CREATE TABLE compute_queues (
		  id TEXT PRIMARY KEY,
		  name TEXT NOT NULL,
		  description TEXT NOT NULL DEFAULT '',
		  status TEXT NOT NULL,
		  priority INTEGER NOT NULL DEFAULT 50,
		  max_active_tasks INTEGER NOT NULL DEFAULT 0,
		  compute_pool_id TEXT,
		  is_default INTEGER NOT NULL DEFAULT 0,
		  created_at INTEGER NOT NULL,
		  updated_at INTEGER NOT NULL
		)`,
		`CREATE TABLE compute_pools (
		  id TEXT PRIMARY KEY,
		  name TEXT NOT NULL,
		  description TEXT NOT NULL DEFAULT '',
		  pool_type TEXT NOT NULL DEFAULT 'mixed',
		  status TEXT NOT NULL DEFAULT 'active',
		  max_active_tasks INTEGER,
		  labels_json TEXT NOT NULL DEFAULT '{}',
		  schedulable INTEGER NOT NULL DEFAULT 1,
		  maintenance_enabled INTEGER NOT NULL DEFAULT 0,
		  maintenance_starts_at TEXT,
		  maintenance_ends_at TEXT,
		  allowed_task_types_json TEXT NOT NULL DEFAULT '[]',
		  default_queue_id TEXT,
		  admission_rules_json TEXT NOT NULL DEFAULT '{}',
		  resource_mapping_json TEXT NOT NULL DEFAULT '{}',
		  created_by TEXT,
		  created_at INTEGER NOT NULL,
		  updated_at INTEGER NOT NULL
		)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create quota management table: %v", err)
		}
	}
	return sqlDB
}
