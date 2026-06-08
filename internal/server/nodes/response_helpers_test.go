package nodes

import (
	"reflect"
	"testing"
)

func TestNodeMetricMap(t *testing.T) {
	metric := NodeMetricRecord{
		CPUUsagePercent:  float64PtrNodeResp(42.5),
		MemoryTotalBytes: int64PtrNodeResp(1000),
		MemoryUsedBytes:  int64PtrNodeResp(400),
		DiskTotalBytes:   int64PtrNodeResp(2000),
		DiskUsedBytes:    int64PtrNodeResp(500),
	}

	got := NodeMetricMap(metric, true)
	want := map[string]any{
		"cpu":              42.5,
		"mem_total":        int64(1000),
		"mem_used":         int64(400),
		"disk_total":       int64(2000),
		"disk_used":        int64(500),
		"network_rx_bytes": nil,
		"network_tx_bytes": nil,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NodeMetricMap() = %#v, want %#v", got, want)
	}
	if empty := NodeMetricMap(NodeMetricRecord{}, false); len(empty) != 0 {
		t.Fatalf("NodeMetricMap(..., false) = %#v, want empty map", empty)
	}
}

func TestNodeAcceleratorAndDiagnosticResponseMaps(t *testing.T) {
	accelerator := NodeAcceleratorRecord{
		ID:                 "acc_1",
		Type:               "nvidia_gpu",
		Vendor:             "nvidia",
		Model:              "RTX 4090",
		DeviceIndex:        int64PtrNodeResp(0),
		UUID:               "gpu-uuid",
		MemoryTotalBytes:   int64PtrNodeResp(24576),
		MemoryUsedBytes:    int64PtrNodeResp(8192),
		UtilizationPercent: float64PtrNodeResp(66.5),
		TemperatureCelsius: float64PtrNodeResp(70),
		PowerWatts:         float64PtrNodeResp(210),
		DriverVersion:      "550.1",
		RuntimeVersion:     "12.4",
	}
	gotAccelerator := NodeAcceleratorRecordMap(accelerator)
	if gotAccelerator["model"] != "RTX 4090" || gotAccelerator["memory_used_bytes"] != int64(8192) {
		t.Fatalf("NodeAcceleratorRecordMap() = %#v", gotAccelerator)
	}

	diagnostic := NodeDiagnosticRecord{
		Key:       "runtime.docker",
		Status:    "passing",
		Severity:  "info",
		Message:   "runtime ok",
		CheckedAt: 1000,
		Raw:       map[string]any{"detail": "ok"},
	}
	gotDiagnostic := NodeDiagnosticRecordMap(diagnostic)
	if gotDiagnostic["status"] != "passing" || gotDiagnostic["checked_at"] == "" {
		t.Fatalf("NodeDiagnosticRecordMap() = %#v", gotDiagnostic)
	}
	if raw, ok := gotDiagnostic["raw"].(map[string]any); !ok || raw["detail"] != "ok" {
		t.Fatalf("NodeDiagnosticRecordMap() raw = %#v", gotDiagnostic["raw"])
	}
}

func int64PtrNodeResp(value int64) *int64 {
	return &value
}

func float64PtrNodeResp(value float64) *float64 {
	return &value
}
