package services

import "testing"

func TestServiceResourceSummaryFromRuntimeSnapshot(t *testing.T) {
	got := ServiceResourceSummaryFromRuntimeSnapshot(ServiceRuntimeSnapshot{
		PodName:          "ollama-pod",
		Phase:            "Running",
		Ready:            true,
		RestartCount:     2,
		CheckedAt:        1000,
		AcceleratorUsage: map[string]any{"gpu_utilization_percent": 44, "reason": "Ready", "message": "serving"},
		CPUUsagePercent:  float64Ptr(17.5),
		MemoryUsedBytes:  int64Ptr(268435456),
	})
	if got["pod_name"] != "ollama-pod" || got["phase"] != "Running" || got["ready"] != true || got["restart_count"] != int64(2) {
		t.Fatalf("unexpected summary head: %+v", got)
	}
	if got["cpu_usage_percent"] != 17.5 || got["memory_used_bytes"] != int64(268435456) || got["accelerator_usage_percent"] != 44.0 {
		t.Fatalf("unexpected summary metrics: %+v", got)
	}
	if got["reason"] != "Ready" || got["message"] != "serving" || got["estimated"] != false {
		t.Fatalf("unexpected summary metadata: %+v", got)
	}
}

func TestEstimatedServiceResourceSummary(t *testing.T) {
	got := EstimatedServiceResourceSummary(EmptyServiceResourceSummary(), EstimatedServiceResourceSummaryInput{
		ActiveServices:             2,
		NodeMetric:                 map[string]any{"cpu": 42.0, "mem_used": 610.0},
		AcceleratorUsagePercent:    float64Ptr(68),
	})
	if got["estimated"] != true || got["cpu_usage_percent"] != 21.0 || got["memory_used_bytes"] != int64(305) || got["accelerator_usage_percent"] != 34.0 {
		t.Fatalf("unexpected estimated summary: %+v", got)
	}
}

func float64Ptr(value float64) *float64 {
	return &value
}

func int64Ptr(value int64) *int64 {
	return &value
}
