package nodes

import (
	"reflect"
	"testing"
)

func TestAcceleratorSummaryEmpty(t *testing.T) {
	models := []string{"RTX 4090"}
	got := AcceleratorSummary(nil, models)
	if got["type"] != "unknown" || got["count"] != 0 || got["gpu_count"] != 0 || got["npu_count"] != 0 {
		t.Fatalf("unexpected empty summary: %+v", got)
	}
	if !reflect.DeepEqual(got["models"], models) {
		t.Fatalf("models should be preserved by reference, got %+v", got["models"])
	}
	if got["utilization_percent"] != nil || got["memory_total_bytes"] != nil || got["memory_used_bytes"] != nil || got["max_temperature_celsius"] != nil {
		t.Fatalf("expected optional metrics to be nil, got %+v", got)
	}
}

func TestAcceleratorSummaryMixedDevices(t *testing.T) {
	got := AcceleratorSummary([]map[string]any{
		{
			"type":                " NVIDIA GPU ",
			"memory_total_bytes":  float64(100),
			"memory_used_bytes":   int64(30),
			"utilization_percent": 12.34,
			"temperature_celsius": 61.5,
		},
		{
			"type":                "npu",
			"memory_total_bytes":  200,
			"memory_used_bytes":   float64(70),
			"utilization_percent": 42.0,
			"temperature_celsius": 55.0,
		},
	}, []string{"A", "B"})

	if got["type"] != "mixed" || got["count"] != 2 || got["gpu_count"] != 1 || got["npu_count"] != 1 {
		t.Fatalf("unexpected type/count summary: %+v", got)
	}
	if got["memory_total_bytes"] != int64(300) || got["memory_used_bytes"] != int64(100) {
		t.Fatalf("unexpected memory summary: %+v", got)
	}
	if got["utilization_percent"] != 27.2 {
		t.Fatalf("unexpected utilization average: %+v", got)
	}
	if got["max_temperature_celsius"] != 61.5 {
		t.Fatalf("unexpected max temperature: %+v", got)
	}
}

func TestAcceleratorSummarySingleUnknownType(t *testing.T) {
	got := AcceleratorSummary([]map[string]any{{}}, nil)
	if got["type"] != "unknown" || got["count"] != 1 {
		t.Fatalf("unexpected unknown summary: %+v", got)
	}
}

func TestAcceleratorSummaryAddsThermalAndPowerWarnings(t *testing.T) {
	got := AcceleratorSummary([]map[string]any{
		{
			"type":                "gpu",
			"temperature_celsius": 89.0,
			"power_watts":         410.0,
			"power_limit_watts":   450.0,
		},
	}, []string{"RTX 4090"})

	if got["thermal_status"] != "critical" || got["power_status"] != "warning" {
		t.Fatalf("expected thermal and power warning statuses, got %+v", got)
	}
	warnings, ok := got["warnings"].([]string)
	if !ok || len(warnings) < 2 {
		t.Fatalf("expected warning messages, got %+v", got["warnings"])
	}
}
