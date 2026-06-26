package compute

import "testing"

func TestBuildPoolResourceModelAggregatesCPUAndAccelerators(t *testing.T) {
	model := BuildPoolResourceModel([]PoolResourceModelNode{
		{
			ID:          "node_1",
			Online:      true,
			Schedulable: true,
			Capacity: NodeCapacityRecord{
				CPUMilliKnown: true,
				CPUMilli:      16000,
				MemoryKnown:   true,
				MemoryBytes:   64 << 30,
				GPUCount:      1,
			},
			Accelerators: []PoolResourceAccelerator{{
				Type:                "gpu",
				Vendor:              "nvidia",
				Model:               "RTX 4090",
				Count:               1,
				MemoryBytes:         24 << 30,
				RuntimeResourceName: "nvidia.com/gpu",
				Source:              "agent",
			}},
		},
		{
			ID:          "node_2",
			Online:      false,
			Schedulable: false,
			Capacity: NodeCapacityRecord{
				CPUMilliKnown: true,
				CPUMilli:      8000,
				NPUCount:      1,
			},
		},
	})

	if model.CPUMilli != 16000 || model.GPUCount != 1 || model.NPUCount != 0 {
		t.Fatalf("unexpected model: %+v", model)
	}
	if !model.CPUMilliKnown || !model.MemoryKnown || model.MemoryBytes != 64<<30 {
		t.Fatalf("expected known cpu and memory capacity, got %+v", model)
	}
	if model.RuntimeResources["nvidia.com/gpu"] != int64(1) {
		t.Fatalf("runtime resource not aggregated: %+v", model.RuntimeResources)
	}
	if len(model.Accelerators) != 1 || model.Accelerators[0].MemoryBytes != 24<<30 {
		t.Fatalf("accelerator details not preserved: %+v", model.Accelerators)
	}
}

func TestBuildPoolResourceModelDefaultsAmdRuntimeResourceName(t *testing.T) {
	model := BuildPoolResourceModel([]PoolResourceModelNode{{
		ID:          "node_amd",
		Online:      true,
		Schedulable: true,
		Accelerators: []PoolResourceAccelerator{{
			Type:        "gpu",
			Vendor:      "AMD",
			Model:       "AMD Instinct MI210",
			Count:       2,
			MemoryBytes: 128 << 30,
			Source:      "agent",
		}},
	}})

	if model.GPUCount != 2 || model.GPUMemoryBytes != 128<<30 {
		t.Fatalf("AMD GPU capacity not aggregated: %+v", model)
	}
	if model.RuntimeResources["amd.com/gpu"] != int64(2) {
		t.Fatalf("AMD runtime resource not aggregated: %+v", model.RuntimeResources)
	}
	if len(model.Accelerators) != 1 || model.Accelerators[0].RuntimeResourceName != "amd.com/gpu" {
		t.Fatalf("AMD accelerator runtime resource not normalized: %+v", model.Accelerators)
	}
}

func TestBuildPoolResourceModelAggregatesTopologyReadiness(t *testing.T) {
	model := BuildPoolResourceModel([]PoolResourceModelNode{
		{
			ID:          "node_1",
			Online:      true,
			Schedulable: true,
			Topology: PoolResourceTopology{
				Status:                "ok",
				HighSpeedNICCount:     2,
				RDMACapable:           true,
				Warnings:              []string{"pcie distance unknown"},
				NetworkInterfaceCount: 3,
				PCIeDeviceCount:       8,
				NUMANodeCount:         2,
			},
		},
		{
			ID:          "node_2",
			Online:      true,
			Schedulable: true,
			Topology: PoolResourceTopology{
				Status:            "partial",
				HighSpeedNICCount: 1,
				RDMACapable:       false,
				Warnings:          []string{"missing lspci"},
			},
		},
		{
			ID:          "node_3",
			Online:      false,
			Schedulable: false,
			Topology: PoolResourceTopology{
				Status:            "ok",
				HighSpeedNICCount: 4,
				RDMACapable:       true,
			},
		},
	})

	if model.TopologyReadyNodeCount != 1 || model.HighSpeedNICCount != 3 || model.RDMACapableNodeCount != 1 {
		t.Fatalf("topology readiness missing: %+v", model)
	}
	if model.NetworkInterfaceCount != 3 || model.PCIeDeviceCount != 8 || model.NUMANodeCount != 2 {
		t.Fatalf("topology inventory totals missing: %+v", model)
	}
	if len(model.TopologyWarnings) != 2 {
		t.Fatalf("topology warnings missing: %+v", model.TopologyWarnings)
	}
}
