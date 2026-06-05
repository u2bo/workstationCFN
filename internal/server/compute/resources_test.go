package compute

import "testing"

func TestParseResourceRequest(t *testing.T) {
	tests := []struct {
		name string
		in   map[string]any
		want ResourceRequest
	}{
		{
			name: "cpu cores and memory gb",
			in:   map[string]any{"device_type": "cpu", "cpu_cores": 2, "memory_gb": 4},
			want: ResourceRequest{DeviceType: "cpu", CPUMilli: 2000, MemoryBytes: 4 * 1024 * 1024 * 1024},
		},
		{
			name: "explicit memory string overrides template memory gb",
			in:   map[string]any{"device_type": "cpu", "cpu_cores": 1, "memory": "64Mi", "memory_gb": 4},
			want: ResourceRequest{DeviceType: "cpu", CPUMilli: 1000, MemoryBytes: 64 * 1024 * 1024},
		},
		{
			name: "milli cpu string",
			in:   map[string]any{"device_type": "cpu", "cpu": "500m"},
			want: ResourceRequest{DeviceType: "cpu", CPUMilli: 500},
		},
		{
			name: "gpu default count",
			in:   map[string]any{"device_type": "gpu"},
			want: ResourceRequest{DeviceType: "gpu", GPUCount: 1},
		},
		{
			name: "npu default count",
			in:   map[string]any{"device_type": "npu"},
			want: ResourceRequest{DeviceType: "npu", NPUCount: 1},
		},
		{
			name: "accelerator count applies to gpu",
			in:   map[string]any{"device_type": "gpu", "accelerator_count": 2},
			want: ResourceRequest{DeviceType: "gpu", GPUCount: 2},
		},
		{
			name: "blank device defaults cpu",
			in:   map[string]any{"device_type": " ", "cpu": 0.5},
			want: ResourceRequest{DeviceType: "cpu", CPUMilli: 500},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseResourceRequest(tt.in); got != tt.want {
				t.Fatalf("expected %+v, got %+v", tt.want, got)
			}
		})
	}
}

func TestParseCPUMilli(t *testing.T) {
	tests := map[any]int64{
		"":     0,
		"250m": 250,
		"2":    2000,
		0.25:   250,
		-1:     0,
		"bad":  0,
	}
	for input, want := range tests {
		if got := ParseCPUMilli(input); got != want {
			t.Fatalf("ParseCPUMilli(%v)=%d, want %d", input, got, want)
		}
	}
}

func TestParseMemoryBytes(t *testing.T) {
	tests := map[any]int64{
		"":       0,
		"1Gi":    1024 * 1024 * 1024,
		"2gb":    2 * 1024 * 1024 * 1024,
		"128MiB": 128 * 1024 * 1024,
		"4096":   4096,
		int64(8): 8,
		"bad":    0,
	}
	for input, want := range tests {
		if got := ParseMemoryBytes(input); got != want {
			t.Fatalf("ParseMemoryBytes(%v)=%d, want %d", input, got, want)
		}
	}
}

func TestNormalizeSchedulingMode(t *testing.T) {
	tests := []struct {
		name   string
		mode   string
		nodeID string
		poolID string
		want   string
	}{
		{name: "explicit lowercased", mode: " Pool ", want: "pool"},
		{name: "node id wins default", nodeID: "node_1", poolID: "pool_1", want: "node"},
		{name: "pool default", poolID: "pool_1", want: "pool"},
		{name: "auto fallback", want: "auto"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeSchedulingMode(tt.mode, tt.nodeID, tt.poolID); got != tt.want {
				t.Fatalf("mode=%q, want %q", got, tt.want)
			}
		})
	}
}
