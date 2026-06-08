package compute

import (
	"context"
	"errors"
	"testing"
)

func TestPoolResourceSummaryRuntimeSummarizesNodesCapacityAndReservations(t *testing.T) {
	runtime := PoolResourceSummaryRuntime{
		CountActiveTasks: func(context.Context, string) (int64, error) { return 3, nil },
		NodeCapacity: func(_ context.Context, nodeID string) (NodeCapacityRecord, error) {
			switch nodeID {
			case "node_1":
				return NodeCapacityRecord{GPUCount: 2, NPUCount: 1}, nil
			case "node_2":
				return NodeCapacityRecord{GPUCount: 0, NPUCount: 1}, nil
			default:
				return NodeCapacityRecord{}, nil
			}
		},
		ReservationUsage: func(_ context.Context, nodeID string) (ReservationUsageRecord, error) {
			switch nodeID {
			case "node_1":
				return ReservationUsageRecord{CPUMilli: 1000, MemoryBytes: 2048, GPUCount: 1}, nil
			case "node_2":
				return ReservationUsageRecord{CPUMilli: 2000, MemoryBytes: 4096, NPUCount: 1}, nil
			default:
				return ReservationUsageRecord{}, nil
			}
		},
	}

	summary, err := runtime.Summarize(context.Background(), "pool_1", []PoolResourceSummaryNode{
		{ID: "node_1", Status: "online", SchedulingState: "active", NodeRole: "worker", SchedulerReady: true},
		{ID: "node_2", Status: "online", SchedulingState: "active", NodeRole: "control-plane", SchedulerReady: true},
		{ID: "node_3", Status: "offline", SchedulingState: "active", NodeRole: "worker", SchedulerReady: true},
	})
	if err != nil {
		t.Fatalf("summarize: %v", err)
	}
	if summary["node_count"] != int64(3) || summary["online_node_count"] != int64(2) {
		t.Fatalf("unexpected node counts: %+v", summary)
	}
	if summary["schedulable_node_count"] != int64(1) {
		t.Fatalf("expected only one schedulable worker node, got %+v", summary)
	}
	if summary["total_gpu_count"] != int64(2) || summary["total_npu_count"] != int64(2) {
		t.Fatalf("unexpected accelerator totals: %+v", summary)
	}
	if summary["reserved_cpu_milli"] != int64(3000) || summary["reserved_memory_bytes"] != int64(6144) {
		t.Fatalf("unexpected reservation totals: %+v", summary)
	}
	if summary["reserved_gpu_count"] != int64(1) || summary["reserved_npu_count"] != int64(1) || summary["active_task_count"] != int64(3) {
		t.Fatalf("unexpected summary totals: %+v", summary)
	}
	model, ok := summary["resource_model"].(PoolResourceModel)
	if !ok {
		t.Fatalf("expected resource_model in summary, got %+v", summary["resource_model"])
	}
	if model.GPUCount != int64(2) || model.NPUCount != int64(1) {
		t.Fatalf("resource model should only include online schedulable workers, got %+v", model)
	}
	if model.RuntimeResources["nvidia.com/gpu"] != int64(2) {
		t.Fatalf("expected fallback GPU runtime resource, got %+v", model.RuntimeResources)
	}
}

func TestPoolResourceSummaryRuntimeReturnsCapacityError(t *testing.T) {
	want := errors.New("capacity failed")
	runtime := PoolResourceSummaryRuntime{
		NodeCapacity: func(context.Context, string) (NodeCapacityRecord, error) {
			return NodeCapacityRecord{}, want
		},
	}
	_, err := runtime.Summarize(context.Background(), "pool_1", []PoolResourceSummaryNode{
		{ID: "node_1", Status: "online", SchedulingState: "active", NodeRole: "worker", SchedulerReady: true},
	})
	if !errors.Is(err, want) {
		t.Fatalf("expected capacity error, got %v", err)
	}
}

func TestDerivePoolResourceSummaryNode(t *testing.T) {
	node := DerivePoolResourceSummaryNode("node_1", "online", "active", "worker", true, map[string]any{"status": "dry_run"})
	if node.ID != "node_1" || !node.SchedulerReady {
		t.Fatalf("unexpected summary node: %+v", node)
	}

	node = DerivePoolResourceSummaryNode("node_2", "online", "active", "worker", true, map[string]any{"status": "not_ready"})
	if node.SchedulerReady {
		t.Fatalf("expected explicit not_ready scheduler status to override k8s ready: %+v", node)
	}
}
