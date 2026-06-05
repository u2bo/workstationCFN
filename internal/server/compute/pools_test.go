package compute

import "testing"

func TestPoolHealthReturnsExplicitOperationalStatus(t *testing.T) {
	for _, status := range []string{"disabled", "maintenance"} {
		if got := PoolHealth(map[string]any{"status": status, "node_count": 2}); got != status {
			t.Fatalf("PoolHealth(%q)=%q, want %q", status, got, status)
		}
	}
}

func TestPoolHealthDerivesHealthFromNodeCounts(t *testing.T) {
	cases := []struct {
		name string
		pool map[string]any
		want string
	}{
		{name: "empty", pool: map[string]any{"status": "active", "node_count": int64(0)}, want: "empty"},
		{name: "offline", pool: map[string]any{"status": "active", "node_count": int64(2), "online_node_count": int64(0)}, want: "offline"},
		{name: "blocked", pool: map[string]any{"status": "active", "node_count": int64(2), "online_node_count": int64(1), "schedulable_node_count": int64(0)}, want: "blocked"},
		{name: "healthy", pool: map[string]any{"status": "active", "node_count": int64(2), "online_node_count": int64(1), "schedulable_node_count": int64(1)}, want: "healthy"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := PoolHealth(tt.pool); got != tt.want {
				t.Fatalf("PoolHealth()=%q, want %q", got, tt.want)
			}
		})
	}
}

func TestEvaluatePoolDeletionGuardPrioritizesProtectionAndReferences(t *testing.T) {
	cases := []struct {
		name      string
		poolID    string
		nodeCount int64
		refs      ComputePoolDeleteReferencesRecord
		wantCode  string
		wantAllow bool
	}{
		{name: "default pool protected", poolID: DefaultPoolID, wantCode: "DEFAULT_POOL_PROTECTED"},
		{name: "non empty pool blocked", poolID: "cpool_1", nodeCount: 1, wantCode: "POOL_NOT_EMPTY"},
		{name: "queue reference blocked", poolID: "cpool_1", refs: ComputePoolDeleteReferencesRecord{QueueCount: 1}, wantCode: "POOL_IN_USE_BY_QUEUE"},
		{name: "service reference blocked", poolID: "cpool_1", refs: ComputePoolDeleteReferencesRecord{ServiceCount: 1}, wantCode: "POOL_IN_USE_BY_SERVICE"},
		{name: "task reference blocked", poolID: "cpool_1", refs: ComputePoolDeleteReferencesRecord{TaskCount: 1}, wantCode: "POOL_IN_USE_BY_TASK"},
		{name: "clear pool allowed", poolID: "cpool_1", wantAllow: true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := EvaluatePoolDeletionGuard(tt.poolID, tt.nodeCount, tt.refs)
			if got.Allowed != tt.wantAllow || got.Code != tt.wantCode {
				t.Fatalf("EvaluatePoolDeletionGuard()=%+v, want allow=%v code=%q", got, tt.wantAllow, tt.wantCode)
			}
		})
	}
}

func TestEvaluatePoolNodeMoveGuardFollowsPoolRoleAndReservationPriority(t *testing.T) {
	cases := []struct {
		name           string
		poolStatus     string
		nodeRole       string
		hasReservation bool
		wantCode       string
		wantAllowed    bool
	}{
		{name: "inactive pool blocked first", poolStatus: "maintenance", nodeRole: "worker", wantCode: "POOL_NOT_ACTIVE"},
		{name: "control plane blocked", poolStatus: "active", nodeRole: "control-plane", wantCode: "CONTROL_PLANE_PROTECTED"},
		{name: "busy node blocked", poolStatus: "active", nodeRole: "worker", hasReservation: true, wantCode: "NODE_HAS_ACTIVE_RESERVATION"},
		{name: "worker allowed", poolStatus: "active", nodeRole: "worker", wantAllowed: true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := EvaluatePoolNodeMoveGuard(tt.poolStatus, tt.nodeRole, tt.hasReservation)
			if got.Allowed != tt.wantAllowed || got.Code != tt.wantCode {
				t.Fatalf("EvaluatePoolNodeMoveGuard()=%+v, want allow=%v code=%q", got, tt.wantAllowed, tt.wantCode)
			}
		})
	}
}

func TestEvaluatePoolNodeRemovalGuardRejectsBusyNode(t *testing.T) {
	if got := EvaluatePoolNodeRemovalGuard(true); got.Allowed || got.Code != "NODE_HAS_ACTIVE_RESERVATION" {
		t.Fatalf("EvaluatePoolNodeRemovalGuard(true)=%+v", got)
	}
	if got := EvaluatePoolNodeRemovalGuard(false); !got.Allowed || got.Code != "" {
		t.Fatalf("EvaluatePoolNodeRemovalGuard(false)=%+v", got)
	}
}

func TestPoolGovernanceAvailabilityUsesPoolLimit(t *testing.T) {
	pool := ComputePoolRecord{
		ID:             "cpool_1",
		Name:           "Pool A",
		Status:         "active",
		MaxActiveTasks: int64Ptr(2),
	}
	available, result := PoolGovernanceAvailability(pool, 1)
	if !available || result["reason"] != "compute pool slot available" {
		t.Fatalf("PoolGovernanceAvailability available=%v result=%+v", available, result)
	}
	available, result = PoolGovernanceAvailability(pool, 2)
	if available || result["blocked_by"] != "POOL_CONCURRENCY_LIMIT" || result["reason"] != "compute pool active task limit reached" {
		t.Fatalf("PoolGovernanceAvailability limit result=%+v", result)
	}
}
