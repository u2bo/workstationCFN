package compute

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestNewSchedulePreviewPlannerUsesDefaultDBPoolResolvers(t *testing.T) {
	sqlDB := newSchedulePreviewPlannerDBTestDB(t)
	seedSchedulePreviewPlannerPool(t, sqlDB, "pool_gpu", "GPU Pool", "active")
	seedSchedulePreviewPlannerPoolNode(t, sqlDB, "pool_gpu", "node_gpu_1")

	planner := NewSchedulePreviewPlanner(SchedulePreviewPlannerConfig{
		DB: sqlDB,
		LoadNodeRows: func(context.Context) ([]ComputePoolNodeRecord, error) {
			return []ComputePoolNodeRecord{{ID: "node_gpu_1", Name: "gpu-1", NodeType: "gpu"}}, nil
		},
		BuildCandidate: func(_ context.Context, row ComputePoolNodeRecord) (SchedulePreviewCandidate, error) {
			return SchedulePreviewCandidate{
				ID:              row.ID,
				Name:            row.Name,
				NodeType:        row.NodeType,
				NodeRole:        "worker",
				Status:          "online",
				SchedulingState: "active",
				K8sReady:        true,
				SchedulerStatus: map[string]any{"status": "ready"},
				SchedulerReady:  true,
			}, nil
		},
	})

	preview, err := planner.Preview(context.Background(), SchedulePreviewPlannerInput{
		SchedulingMode: "pool",
		PoolID:         "pool_gpu",
		Template: ComputeTaskTemplateRecord{
			ID:                   "tmpl_1",
			ParametersSchemaJSON: `[]`,
			Enabled:              true,
		},
		Parameters:      map[string]any{},
		ResourceRequest: map[string]any{"device_type": "gpu"},
	})
	if err != nil {
		t.Fatalf("planner preview: %v", err)
	}
	if !preview.Feasible {
		t.Fatalf("expected feasible preview, got %+v", preview)
	}
	if preview.Pool["id"] != "pool_gpu" || preview.Pool["name"] != "GPU Pool" {
		t.Fatalf("unexpected preview pool: %+v", preview.Pool)
	}
	if preview.SelectedNode["pool_id"] != "pool_gpu" || preview.SelectedNode["pool_name"] != "GPU Pool" {
		t.Fatalf("expected selected node pool metadata, got %+v", preview.SelectedNode)
	}
	if preview.Candidates[0]["in_target_pool"] != true {
		t.Fatalf("expected candidate in target pool, got %+v", preview.Candidates[0])
	}
}

func newSchedulePreviewPlannerDBTestDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	stmts := []string{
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
		`CREATE TABLE compute_pool_nodes (
  pool_id TEXT NOT NULL,
  node_id TEXT NOT NULL UNIQUE,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (pool_id, node_id)
)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create schedule preview db table: %v", err)
		}
	}
	return sqlDB
}

func seedSchedulePreviewPlannerPool(t *testing.T, sqlDB *sql.DB, poolID, name, status string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_pools (id, name, status, created_at, updated_at) VALUES (?, ?, ?, 1000, 1000)`, poolID, name, status); err != nil {
		t.Fatalf("seed schedule preview pool: %v", err)
	}
}

func seedSchedulePreviewPlannerPoolNode(t *testing.T, sqlDB *sql.DB, poolID, nodeID string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_pool_nodes (pool_id, node_id, created_at) VALUES (?, ?, 1000)`, poolID, nodeID); err != nil {
		t.Fatalf("seed schedule preview pool node: %v", err)
	}
}
