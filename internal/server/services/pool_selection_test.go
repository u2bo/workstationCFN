package services

import (
	"context"
	"testing"
)

func TestServicePoolSelectorBuildsCandidatesAndSelectsBestNode(t *testing.T) {
	selector := ServicePoolSelector{
		ReservationCount: func(nodeID string) (int64, error) {
			switch nodeID {
			case "node_a":
				return 2, nil
			case "node_b":
				return 0, nil
			default:
				t.Fatalf("unexpected reservation lookup node id: %q", nodeID)
				return 0, nil
			}
		},
		DeviceAvailable: func(_ context.Context, node ServiceDeployPoolNode) (bool, error) {
			return node.ID == "node_a", nil
		},
	}

	selectedID, items, err := selector.Select(context.Background(), ServicePoolSelectionInput{
		PoolID:             "pool_1",
		PoolName:           "GPU Pool",
		PoolStatus:         "active",
		DeviceTypeRequired: "gpu",
		Nodes: []ServiceDeployPoolNode{
			{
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
			},
			{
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
				ServiceCount:    3,
			},
		},
	})
	if err != nil {
		t.Fatalf("select pool node: %v", err)
	}
	if selectedID != "node_a" {
		t.Fatalf("selectedID=%q", selectedID)
	}
	if len(items) != 2 {
		t.Fatalf("items=%+v", items)
	}
	if items[0]["id"] != "node_a" || items[0]["feasible"] != true || items[0]["device_type_required"] != "gpu" {
		t.Fatalf("unexpected first candidate: %+v", items[0])
	}
	if items[1]["id"] != "node_b" || items[1]["reason"] != "required device is not available" {
		t.Fatalf("unexpected second candidate: %+v", items[1])
	}
}
