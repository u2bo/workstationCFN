package topology

import "testing"

func TestBuildEdgesCreatesStableTopologyRelationships(t *testing.T) {
	edges := BuildEdges(GraphInput{
		Queues:        []map[string]any{{"id": "queue1", "compute_pool_id": "pool1", "status": "active"}},
		QuotaPolicies: []map[string]any{{"id": "quota1", "pool_id": "pool1", "queue_id": "queue1", "status": "active"}},
		Nodes:         []GraphNode{{ID: "node1", PoolID: "pool1", Status: "online"}},
		Services:      []GraphService{{ID: "svc1", PoolID: "pool1", NodeID: "node1", Status: "running"}},
		Tasks:         []map[string]any{{"id": "task1", "pool_id": "pool1", "queue_id": "queue1", "node_id": "node1", "status": "running"}},
		Reservations:  []map[string]any{{"id": "res1", "task_id": "task1", "node_id": "node1", "status": "active"}},
		Alerts:        []GraphAlert{{ID: "alert1", SourceType: "service", SourceID: "svc1", Status: "open"}},
	})
	wantIDs := []string{
		"node:node1->service:svc1:node_service",
		"node:node1->task:task1:node_task",
		"pool:pool1->node:node1:pool_node",
		"pool:pool1->service:svc1:pool_service",
		"pool:pool1->task:task1:pool_task",
		"queue:queue1->pool:pool1:queue_pool",
		"queue:queue1->task:task1:queue_task",
		"quota:quota1->pool:pool1:quota_pool",
		"quota:quota1->queue:queue1:quota_queue",
		"reservation:res1->node:node1:reservation_node",
		"service:svc1->alert:alert1:service_alert",
		"task:task1->reservation:res1:task_reservation",
	}
	if len(edges) != len(wantIDs) {
		t.Fatalf("edge count=%d, want %d: %+v", len(edges), len(wantIDs), edges)
	}
	for index, want := range wantIDs {
		if edges[index].ID != want {
			t.Fatalf("edge[%d]=%q, want %q; all=%+v", index, edges[index].ID, want, edges)
		}
	}
}

func TestSummarizeCountsResourcesAndStates(t *testing.T) {
	summary := Summarize(GraphInput{
		Pools: []map[string]any{{"id": "pool1"}},
		Nodes: []GraphNode{
			{ID: "node1", Status: "online", SchedulingState: "active", NodeRole: "worker", K8sReady: true, SchedulerStatus: map[string]any{"status": "ready"}, Accelerators: []map[string]any{{"type": "gpu", "vendor": "nvidia"}}},
			{ID: "node2", Status: "offline", SchedulingState: "active"},
		},
		Services: []GraphService{
			{ID: "svc1", Status: "running", HealthStatus: "passing"},
			{ID: "svc2", Status: "running", HealthStatus: "failing"},
		},
		Tasks: []map[string]any{
			{"id": "task1", "status": "running"},
			{"id": "task2", "status": "queued"},
			{"id": "task3", "status": "blocked"},
			{"id": "task4", "status": "failed"},
		},
		Reservations: []map[string]any{{"status": "active", "gpu_count": 1, "npu_count": 2}},
		Alerts:       []GraphAlert{{ID: "alert1"}},
	})
	if summary.PoolCount != 1 || summary.NodeCount != 2 || summary.OnlineNodeCount != 1 || summary.SchedulableNodeCount != 1 {
		t.Fatalf("unexpected node summary: %+v", summary)
	}
	if summary.ServiceCount != 2 || summary.AbnormalServiceCount != 1 || summary.AlertCount != 1 {
		t.Fatalf("unexpected service summary: %+v", summary)
	}
	if summary.RunningTaskCount != 1 || summary.QueuedTaskCount != 1 || summary.BlockedTaskCount != 1 || summary.FailedTaskCount != 1 {
		t.Fatalf("unexpected task summary: %+v", summary)
	}
	if summary.TotalGPUCount != 1 || summary.ReservedGPUCount != 1 || summary.ReservedNPUCount != 2 {
		t.Fatalf("unexpected resource summary: %+v", summary)
	}
}

func TestSummarizeCountsTopologyReadiness(t *testing.T) {
	summary := Summarize(GraphInput{
		Nodes: []GraphNode{
			{
				ID:                      "node1",
				Status:                  "online",
				HardwareTopologySummary: map[string]any{"status": "ok", "high_speed_nic_count": 2, "rdma_capable": true, "warnings": []string{"distance unknown"}},
			},
			{
				ID:                      "node2",
				Status:                  "online",
				HardwareTopologySummary: map[string]any{"status": "partial", "high_speed_nic_count": 1, "rdma_capable": false, "warnings": []any{"missing lspci"}},
			},
			{
				ID:                      "node3",
				Status:                  "offline",
				HardwareTopologySummary: map[string]any{"status": "ok", "high_speed_nic_count": 4, "rdma_capable": true},
			},
		},
	})

	if summary.TopologyReadyNodeCount != 1 || summary.HighSpeedNICCount != 3 || summary.RDMACapableNodeCount != 1 {
		t.Fatalf("unexpected topology readiness summary: %+v", summary)
	}
	if len(summary.TopologyWarnings) != 2 {
		t.Fatalf("expected topology warnings, got %+v", summary.TopologyWarnings)
	}
}
