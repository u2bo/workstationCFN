package services

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"

	servercompute "workstation-cfn/internal/server/compute"
)

func TestServicePoolPlannerLoadsPoolBuildsNodesAndSelectsCandidate(t *testing.T) {
	planner := NewServicePoolPlanner(ServicePoolPlannerConfig{
		LoadPool: func(_ context.Context, poolID string) (servercompute.ComputePoolRecord, error) {
			if poolID != "pool_1" {
				t.Fatalf("unexpected pool id: %q", poolID)
			}
			return servercompute.ComputePoolRecord{ID: "pool_1", Name: "GPU Pool", Status: "active"}, nil
		},
		LoadPoolNodes: func(_ context.Context, poolID string) ([]servercompute.ComputePoolNodeRecord, error) {
			if poolID != "pool_1" {
				t.Fatalf("unexpected pool node load pool id: %q", poolID)
			}
			return []servercompute.ComputePoolNodeRecord{
				{ID: "node_b"},
				{ID: "node_a"},
			}, nil
		},
		BuildNode: func(_ context.Context, row servercompute.ComputePoolNodeRecord) (ServiceDeployPoolNode, error) {
			switch row.ID {
			case "node_a":
				return ServiceDeployPoolNode{
					ID:              "node_a",
					Name:            "worker-a",
					IP:              "10.0.0.1",
					NodeType:        "gpu",
					NodeRole:        "worker",
					Status:          "online",
					AgentOnline:     true,
					SchedulingState: "active",
					K8sReady:        true,
					SchedulerReady:  true,
					ServiceCount:    2,
				}, nil
			case "node_b":
				return ServiceDeployPoolNode{
					ID:              "node_b",
					Name:            "worker-b",
					IP:              "10.0.0.2",
					NodeType:        "cpu",
					NodeRole:        "worker",
					Status:          "online",
					AgentOnline:     true,
					SchedulingState: "active",
					K8sReady:        true,
					SchedulerReady:  true,
					ServiceCount:    0,
				}, nil
			default:
				t.Fatalf("unexpected row id: %q", row.ID)
				return ServiceDeployPoolNode{}, nil
			}
		},
		PoolMap: func(row servercompute.ComputePoolRecord) map[string]any {
			return map[string]any{"id": row.ID, "name": row.Name, "status": row.Status}
		},
		ReservationCount: func(nodeID string) (int64, error) {
			if nodeID == "node_a" {
				return 1, nil
			}
			return 0, nil
		},
		NodeHasAccelerator: func(_ context.Context, nodeID, deviceType string) (bool, error) {
			return nodeID == "node_a" && deviceType == "gpu", nil
		},
	})

	plan, err := planner.Select(context.Background(), "pool_1", map[string]any{"device_type": "gpu"})
	if err != nil {
		t.Fatalf("select service pool plan: %v", err)
	}
	if plan.SelectedNodeID != "node_a" {
		t.Fatalf("selected node=%q", plan.SelectedNodeID)
	}
	if plan.Pool["id"] != "pool_1" || plan.Pool["status"] != "active" {
		t.Fatalf("unexpected pool map: %+v", plan.Pool)
	}
	if len(plan.Candidates) != 2 {
		t.Fatalf("candidates=%+v", plan.Candidates)
	}
	if plan.Candidates[0]["id"] != "node_a" || plan.Candidates[0]["feasible"] != true {
		t.Fatalf("unexpected first candidate: %+v", plan.Candidates[0])
	}
	if plan.Candidates[1]["id"] != "node_b" || plan.Candidates[1]["reason"] != "required device is not available" {
		t.Fatalf("unexpected second candidate: %+v", plan.Candidates[1])
	}
}

func TestServicePoolPlannerReturnsAdmissionFailureBeforeNodeSelection(t *testing.T) {
	loadNodesCalled := false
	admission := servercompute.PoolAdmissionResult{Allowed: false, ReasonCode: servercompute.PoolAdmissionNotSchedulable, Message: "算力池已关闭调度"}
	planner := NewServicePoolPlanner(ServicePoolPlannerConfig{
		LoadPool: func(_ context.Context, poolID string) (servercompute.ComputePoolRecord, error) {
			return servercompute.ComputePoolRecord{ID: poolID, Name: "GPU Pool", Status: "active", Schedulable: false}, nil
		},
		LoadPoolNodes: func(context.Context, string) ([]servercompute.ComputePoolNodeRecord, error) {
			loadNodesCalled = true
			return nil, nil
		},
		PoolAdmission: func(context.Context, servercompute.ComputePoolRecord, string) servercompute.PoolAdmissionResult {
			return admission
		},
		PoolMap: func(row servercompute.ComputePoolRecord) map[string]any {
			return map[string]any{"id": row.ID, "status": row.Status}
		},
	})

	plan, err := planner.Select(context.Background(), "pool_1", map[string]any{"template_type": "ollama"})
	if err != nil {
		t.Fatalf("select service pool plan: %v", err)
	}
	if loadNodesCalled {
		t.Fatal("pool nodes should not be loaded when admission fails")
	}
	if plan.PoolAdmission == nil || plan.PoolAdmission.ReasonCode != servercompute.PoolAdmissionNotSchedulable || plan.SelectedNodeID != "" {
		t.Fatalf("expected admission failure plan, got %+v", plan)
	}
}

func TestNewServicePoolPlannerUsesDefaultDBReservationCount(t *testing.T) {
	sqlDB := newServicePoolPlannerDB(t)
	seedServicePoolPlannerPool(t, sqlDB, "pool_1", "GPU Pool", "active")
	seedServicePoolPlannerPoolNode(t, sqlDB, "pool_1", "node_a")
	seedServicePoolPlannerReservation(t, sqlDB, "res_active", "task_1", "node_a", "active")
	seedServicePoolPlannerReservation(t, sqlDB, "res_released", "task_2", "node_a", "released")

	planner := NewServicePoolPlanner(ServicePoolPlannerConfig{
		DB: sqlDB,
		BuildNode: func(_ context.Context, row servercompute.ComputePoolNodeRecord) (ServiceDeployPoolNode, error) {
			return ServiceDeployPoolNode{
				ID:              row.ID,
				Name:            "worker-a",
				IP:              "10.0.0.1",
				NodeType:        "gpu",
				NodeRole:        "worker",
				Status:          "online",
				AgentOnline:     true,
				SchedulingState: "active",
				K8sReady:        true,
				SchedulerReady:  true,
				ServiceCount:    0,
			}, nil
		},
		NodeHasAccelerator: func(_ context.Context, nodeID, deviceType string) (bool, error) {
			return true, nil
		},
	})

	plan, err := planner.Select(context.Background(), "pool_1", map[string]any{"device_type": "gpu"})
	if err != nil {
		t.Fatalf("select service pool plan: %v", err)
	}
	if len(plan.Candidates) != 1 {
		t.Fatalf("unexpected candidates: %+v", plan.Candidates)
	}
	if got := plan.Candidates[0]["active_reservation_count"]; got != int64(1) {
		t.Fatalf("unexpected reservation count: %+v", plan.Candidates[0])
	}
}

func newServicePoolPlannerDB(t *testing.T) *sql.DB {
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
		`CREATE TABLE nodes (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL DEFAULT '',
  hostname TEXT NOT NULL DEFAULT '',
  ip TEXT NOT NULL DEFAULT '',
  os TEXT NOT NULL DEFAULT '',
  os_version TEXT NOT NULL DEFAULT '',
  arch TEXT NOT NULL DEFAULT '',
  node_type TEXT NOT NULL DEFAULT 'cpu',
  node_role TEXT NOT NULL DEFAULT 'worker',
  status TEXT NOT NULL DEFAULT 'online',
  labels_json TEXT NOT NULL DEFAULT '{}',
  k8s_node_name TEXT NOT NULL DEFAULT '',
  k8s_ready INTEGER NOT NULL DEFAULT 0,
  agent_version TEXT NOT NULL DEFAULT '',
  agent_online INTEGER NOT NULL DEFAULT 0,
  agent_token_hash TEXT NOT NULL DEFAULT '',
  last_heartbeat_at INTEGER NOT NULL DEFAULT 0,
  joined_at INTEGER NOT NULL DEFAULT 0,
  scheduling_state TEXT NOT NULL DEFAULT 'active',
  isolation_reason TEXT NOT NULL DEFAULT '',
  isolated_at INTEGER,
  isolated_by TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`,
		`CREATE TABLE compute_pool_nodes (
  pool_id TEXT NOT NULL,
  node_id TEXT NOT NULL UNIQUE,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (pool_id, node_id)
)`,
		`CREATE TABLE compute_task_reservations (
  id TEXT PRIMARY KEY,
  task_id TEXT NOT NULL,
  run_id TEXT,
  node_id TEXT NOT NULL,
  status TEXT NOT NULL,
  cpu_milli INTEGER NOT NULL DEFAULT 0,
  memory_bytes INTEGER NOT NULL DEFAULT 0,
  gpu_count INTEGER NOT NULL DEFAULT 0,
  npu_count INTEGER NOT NULL DEFAULT 0,
  reason TEXT,
  reserved_at INTEGER NOT NULL,
  released_at INTEGER,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`,
	}
	for _, stmt := range stmts {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("create service pool planner table: %v", err)
		}
	}
	return sqlDB
}

func seedServicePoolPlannerPool(t *testing.T, sqlDB *sql.DB, poolID, name, status string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_pools (id, name, status, created_at, updated_at) VALUES (?, ?, ?, 1000, 1000)`, poolID, name, status); err != nil {
		t.Fatalf("seed service pool planner pool: %v", err)
	}
}

func seedServicePoolPlannerPoolNode(t *testing.T, sqlDB *sql.DB, poolID, nodeID string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO nodes (id, name, node_type, node_role, status, agent_online, k8s_ready, created_at, updated_at) VALUES (?, ?, 'gpu', 'worker', 'online', 1, 1, 1000, 1000)`, nodeID, nodeID); err != nil {
		t.Fatalf("seed service pool planner node: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO compute_pool_nodes (pool_id, node_id, created_at) VALUES (?, ?, 1000)`, poolID, nodeID); err != nil {
		t.Fatalf("seed service pool planner pool node: %v", err)
	}
}

func seedServicePoolPlannerReservation(t *testing.T, sqlDB *sql.DB, reservationID, taskID, nodeID, status string) {
	t.Helper()
	if _, err := sqlDB.Exec(`INSERT INTO compute_task_reservations (id, task_id, node_id, status, reserved_at, created_at, updated_at) VALUES (?, ?, ?, ?, 1000, 1000, 1000)`, reservationID, taskID, nodeID, status); err != nil {
		t.Fatalf("seed service pool planner reservation: %v", err)
	}
}
