package compute

import (
	"reflect"
	"testing"
)

func TestAvailableAfterSubtractsRequestAndReservedResources(t *testing.T) {
	got := AvailableAfter(map[string]any{
		"request": map[string]any{
			"cpu_milli":    int64(1000),
			"memory_bytes": int64(2_000),
			"gpu_count":    int64(1),
			"npu_count":    int64(1),
		},
		"capacity": map[string]any{
			"cpu_milli_known": true,
			"cpu_milli":       int64(8000),
			"memory_known":    true,
			"memory_bytes":    int64(16_000),
			"gpu_count":       int64(4),
			"npu_count":       int64(2),
		},
		"reserved": map[string]any{
			"cpu_milli":    int64(2000),
			"memory_bytes": int64(4_000),
			"gpu_count":    int64(1),
			"npu_count":    int64(0),
		},
	})
	want := map[string]any{
		"cpu_milli_known": true,
		"cpu_milli":       int64(5000),
		"memory_known":    true,
		"memory_bytes":    int64(10_000),
		"gpu_count":       int64(2),
		"npu_count":       int64(1),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AvailableAfter()=%#v, want %#v", got, want)
	}
}

func TestAvailableAfterOmitsUnknownCapacityQuantities(t *testing.T) {
	got := AvailableAfter(map[string]any{
		"request": map[string]any{"cpu_milli": int64(1000), "memory_bytes": int64(1000), "gpu_count": int64(5)},
		"capacity": map[string]any{
			"cpu_milli_known": false,
			"memory_known":    false,
			"gpu_count":       int64(2),
		},
	})
	want := map[string]any{
		"cpu_milli_known": false,
		"memory_known":    false,
		"gpu_count":       int64(0),
		"npu_count":       int64(0),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AvailableAfter()=%#v, want %#v", got, want)
	}
}

func TestGovernanceAvailabilityReportsGlobalAndNodeConcurrencyBlocks(t *testing.T) {
	globalAvailable, globalResult := GovernanceAvailability(SchedulerConfig{MaxActiveTasks: 2, MaxActiveTasksPerNode: 3}, 2, 1)
	if globalAvailable || globalResult["blocked_by"] != "CONCURRENCY_LIMIT" || globalResult["reason"] != "global active task limit reached" {
		t.Fatalf("expected global concurrency block, got available=%v result=%#v", globalAvailable, globalResult)
	}

	nodeAvailable, nodeResult := GovernanceAvailability(SchedulerConfig{MaxActiveTasks: 5, MaxActiveTasksPerNode: 1}, 2, 1)
	if nodeAvailable || nodeResult["blocked_by"] != "NODE_CONCURRENCY_LIMIT" || nodeResult["reason"] != "node active task limit reached" {
		t.Fatalf("expected node concurrency block, got available=%v result=%#v", nodeAvailable, nodeResult)
	}
}

func TestQueueGovernanceAvailabilityUsesQueueStatusAndLimit(t *testing.T) {
	pausedAvailable, pausedResult := QueueGovernanceAvailability(QueueRecord{ID: "queue_1", Name: "Queue", Status: "paused", MaxActiveTasks: 3}, 1)
	if pausedAvailable || pausedResult["blocked_by"] != "QUEUE_PAUSED" || pausedResult["reason"] != "queue is paused" {
		t.Fatalf("expected paused queue block, got available=%v result=%#v", pausedAvailable, pausedResult)
	}

	limitedAvailable, limitedResult := QueueGovernanceAvailability(QueueRecord{ID: "queue_1", Name: "Queue", Status: "active", MaxActiveTasks: 1}, 1)
	if limitedAvailable || limitedResult["blocked_by"] != "QUEUE_CONCURRENCY_LIMIT" || limitedResult["reason"] != "queue active task limit reached" {
		t.Fatalf("expected queue concurrency block, got available=%v result=%#v", limitedAvailable, limitedResult)
	}
}

func TestReservationAvailabilityBuildsStableResourceDiagnosticsAndRejectsOvercommit(t *testing.T) {
	available, result := ReservationAvailability(NodeCapacityRecord{
		CPUMilliKnown: true,
		CPUMilli:      8000,
		MemoryKnown:   true,
		MemoryBytes:   16_000,
		GPUCount:      1,
		NPUCount:      0,
	}, ReservationUsageRecord{
		CPUMilli:    1000,
		MemoryBytes: 2_000,
		GPUCount:    1,
	}, ResourceRequest{
		DeviceType:  "gpu",
		CPUMilli:    1000,
		MemoryBytes: 4_000,
		GPUCount:    1,
	})
	if available || result["reason"] != "insufficient gpu" {
		t.Fatalf("expected gpu shortage, got available=%v result=%#v", available, result)
	}

	capacity := result["capacity"].(map[string]any)
	request := result["request"].(map[string]any)
	reserved := result["reserved"].(map[string]any)
	if capacity["gpu_count"] != int64(1) || request["gpu_count"] != int64(1) || reserved["gpu_count"] != int64(1) {
		t.Fatalf("unexpected diagnostic payload: capacity=%#v request=%#v reserved=%#v", capacity, request, reserved)
	}
}
