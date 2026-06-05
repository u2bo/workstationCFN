package services

import "testing"

func TestServiceDeployPoolCandidateLessRanksFeasibleLeastLoadedNodes(t *testing.T) {
	cases := []struct {
		name  string
		left  ServiceDeployPoolCandidateRank
		right ServiceDeployPoolCandidateRank
		want  bool
	}{
		{
			name:  "feasible before infeasible",
			left:  ServiceDeployPoolCandidateRank{Feasible: true, ServiceCount: 10, ReservationCount: 10, NodeName: "z"},
			right: ServiceDeployPoolCandidateRank{Feasible: false, ServiceCount: 0, ReservationCount: 0, NodeName: "a"},
			want:  true,
		},
		{
			name:  "lower service count",
			left:  ServiceDeployPoolCandidateRank{Feasible: true, ServiceCount: 1, ReservationCount: 10, NodeName: "z"},
			right: ServiceDeployPoolCandidateRank{Feasible: true, ServiceCount: 2, ReservationCount: 0, NodeName: "a"},
			want:  true,
		},
		{
			name:  "lower reservation count",
			left:  ServiceDeployPoolCandidateRank{Feasible: true, ServiceCount: 1, ReservationCount: 0, NodeName: "z"},
			right: ServiceDeployPoolCandidateRank{Feasible: true, ServiceCount: 1, ReservationCount: 1, NodeName: "a"},
			want:  true,
		},
		{
			name:  "node name tie breaker",
			left:  ServiceDeployPoolCandidateRank{Feasible: true, ServiceCount: 1, ReservationCount: 1, NodeName: "a"},
			right: ServiceDeployPoolCandidateRank{Feasible: true, ServiceCount: 1, ReservationCount: 1, NodeName: "b"},
			want:  true,
		},
		{
			name:  "right ranks first",
			left:  ServiceDeployPoolCandidateRank{Feasible: true, ServiceCount: 3, ReservationCount: 0, NodeName: "a"},
			right: ServiceDeployPoolCandidateRank{Feasible: true, ServiceCount: 2, ReservationCount: 0, NodeName: "b"},
			want:  false,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := ServiceDeployPoolCandidateLess(tt.left, tt.right); got != tt.want {
				t.Fatalf("less=%v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuildServiceDeployPoolCandidateResultsSortsAndSelectsFirstFeasible(t *testing.T) {
	items, selectedID := BuildServiceDeployPoolCandidateResults([]ServiceDeployPoolCandidate{
		{
			NodeSummary: ServiceDeployNodeSummaryInput{
				ID: "node_b", Name: "worker-b", IP: "10.0.0.2", NodeType: "gpu", NodeRole: "worker", Status: "online", SchedulingState: "active", K8sReady: true,
			},
			PoolID:             "pool_1",
			PoolName:           "GPU Pool",
			Feasible:           false,
			Reason:             "agent offline",
			ServiceCount:       0,
			ReservationCount:   0,
			DeviceTypeRequired: "gpu",
		},
		{
			NodeSummary: ServiceDeployNodeSummaryInput{
				ID: "node_a", Name: "worker-a", IP: "10.0.0.1", NodeType: "gpu", NodeRole: "worker", Status: "online", SchedulingState: "active", K8sReady: true,
			},
			PoolID:             "pool_1",
			PoolName:           "GPU Pool",
			Feasible:           true,
			Reason:             "available",
			ServiceCount:       1,
			ReservationCount:   0,
			DeviceTypeRequired: "gpu",
		},
		{
			NodeSummary: ServiceDeployNodeSummaryInput{
				ID: "node_c", Name: "worker-c", IP: "10.0.0.3", NodeType: "gpu", NodeRole: "worker", Status: "online", SchedulingState: "active", K8sReady: true,
			},
			PoolID:             "pool_1",
			PoolName:           "GPU Pool",
			Feasible:           true,
			Reason:             "available",
			ServiceCount:       3,
			ReservationCount:   1,
			DeviceTypeRequired: "gpu",
		},
	})

	if selectedID != "node_a" {
		t.Fatalf("selectedID=%q", selectedID)
	}
	if len(items) != 3 {
		t.Fatalf("unexpected item count: %d", len(items))
	}
	if items[0]["id"] != "node_a" || items[0]["feasible"] != true {
		t.Fatalf("unexpected first item: %+v", items[0])
	}
	if items[2]["id"] != "node_b" || items[2]["feasible"] != false {
		t.Fatalf("unexpected last item: %+v", items[2])
	}
}
