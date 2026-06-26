package compute

import (
	"fmt"
	"strings"
)

type PoolResourceModel struct {
	CPUMilli               int64                     `json:"cpu_milli"`
	CPUMilliKnown          bool                      `json:"cpu_milli_known"`
	MemoryBytes            int64                     `json:"memory_bytes"`
	MemoryKnown            bool                      `json:"memory_known"`
	DiskBytes              int64                     `json:"disk_bytes,omitempty"`
	GPUCount               int64                     `json:"gpu_count"`
	GPUMemoryBytes         int64                     `json:"gpu_memory_bytes"`
	NPUCount               int64                     `json:"npu_count"`
	Accelerators           []PoolResourceAccelerator `json:"accelerators"`
	RuntimeResources       map[string]int64          `json:"runtime_resources"`
	TopologyReadyNodeCount int64                     `json:"topology_ready_node_count"`
	HighSpeedNICCount      int64                     `json:"high_speed_nic_count"`
	RDMACapableNodeCount   int64                     `json:"rdma_capable_node_count"`
	NetworkInterfaceCount  int64                     `json:"network_interface_count"`
	PCIeDeviceCount        int64                     `json:"pcie_device_count"`
	NUMANodeCount          int64                     `json:"numa_node_count"`
	TopologyWarnings       []string                  `json:"topology_warnings,omitempty"`
}

type PoolResourceAccelerator struct {
	Type                string `json:"type"`
	Vendor              string `json:"vendor,omitempty"`
	Model               string `json:"model,omitempty"`
	Count               int64  `json:"count"`
	MemoryBytes         int64  `json:"memory_bytes,omitempty"`
	RuntimeResourceName string `json:"runtime_resource_name,omitempty"`
	Source              string `json:"source,omitempty"`
}

type PoolResourceModelNode struct {
	ID           string
	Online       bool
	Schedulable  bool
	Capacity     NodeCapacityRecord
	Accelerators []PoolResourceAccelerator
	Topology     PoolResourceTopology
}

type PoolResourceTopology struct {
	Status                string
	HighSpeedNICCount     int64
	RDMACapable           bool
	NetworkInterfaceCount int64
	PCIeDeviceCount       int64
	NUMANodeCount         int64
	Warnings              []string
}

func BuildPoolResourceModel(nodes []PoolResourceModelNode) PoolResourceModel {
	model := PoolResourceModel{
		CPUMilliKnown:    true,
		MemoryKnown:      true,
		RuntimeResources: map[string]int64{},
	}
	counted := false
	for _, node := range nodes {
		if !node.Online || !node.Schedulable {
			continue
		}
		counted = true
		applyPoolResourceCapacity(&model, node.Capacity)
		applyPoolResourceAccelerators(&model, node.Capacity, node.Accelerators)
		applyPoolResourceTopology(&model, node)
	}
	if !counted {
		model.CPUMilliKnown = false
		model.MemoryKnown = false
	}
	return model
}

func applyPoolResourceTopology(model *PoolResourceModel, node PoolResourceModelNode) {
	topology := node.Topology
	if strings.EqualFold(topology.Status, "ok") {
		model.TopologyReadyNodeCount++
	}
	model.HighSpeedNICCount += topology.HighSpeedNICCount
	if topology.RDMACapable {
		model.RDMACapableNodeCount++
	}
	model.NetworkInterfaceCount += topology.NetworkInterfaceCount
	model.PCIeDeviceCount += topology.PCIeDeviceCount
	model.NUMANodeCount += topology.NUMANodeCount
	for _, warning := range topology.Warnings {
		warning = strings.TrimSpace(warning)
		if warning == "" {
			continue
		}
		model.TopologyWarnings = append(model.TopologyWarnings, fmt.Sprintf("%s: %s", node.ID, warning))
	}
}

func PoolResourceTopologyFromMap(value map[string]any) PoolResourceTopology {
	return PoolResourceTopology{
		Status:                strings.TrimSpace(stringValue(value["status"])),
		HighSpeedNICCount:     intValue(value["high_speed_nic_count"]),
		RDMACapable:           BoolValue(value["rdma_capable"]),
		NetworkInterfaceCount: intValue(value["network_interface_count"]),
		PCIeDeviceCount:       intValue(value["pcie_device_count"]),
		NUMANodeCount:         intValue(value["numa_node_count"]),
		Warnings:              stringSliceFromAny(value["warnings"]),
	}
}

func applyPoolResourceCapacity(model *PoolResourceModel, capacity NodeCapacityRecord) {
	if capacity.CPUMilliKnown {
		model.CPUMilli += capacity.CPUMilli
	} else {
		model.CPUMilliKnown = false
	}
	if capacity.MemoryKnown {
		model.MemoryBytes += capacity.MemoryBytes
	} else {
		model.MemoryKnown = false
	}
	model.GPUCount += capacity.GPUCount
	model.NPUCount += capacity.NPUCount
}

func applyPoolResourceAccelerators(model *PoolResourceModel, capacity NodeCapacityRecord, accelerators []PoolResourceAccelerator) {
	if len(accelerators) == 0 {
		accelerators = fallbackPoolResourceAccelerators(capacity)
	}
	for _, accelerator := range accelerators {
		count := accelerator.Count
		if count <= 0 {
			count = 1
			accelerator.Count = count
		}
		accelerator.Type = normalizePoolResourceType(accelerator.Type)
		if strings.TrimSpace(accelerator.RuntimeResourceName) == "" {
			accelerator.RuntimeResourceName = defaultRuntimeResourceNameForAccelerator(accelerator)
		}
		model.GPUMemoryBytes += accelerator.MemoryBytes
		if accelerator.Type == "gpu" && capacity.GPUCount == 0 {
			model.GPUCount += count
		}
		if accelerator.Type == "npu" && capacity.NPUCount == 0 {
			model.NPUCount += count
		}
		if name := strings.TrimSpace(accelerator.RuntimeResourceName); name != "" {
			model.RuntimeResources[name] += count
		}
		model.Accelerators = append(model.Accelerators, accelerator)
	}
}

func fallbackPoolResourceAccelerators(capacity NodeCapacityRecord) []PoolResourceAccelerator {
	accelerators := []PoolResourceAccelerator{}
	if capacity.GPUCount > 0 {
		accelerators = append(accelerators, PoolResourceAccelerator{
			Type:                "gpu",
			Vendor:              "nvidia",
			Count:               capacity.GPUCount,
			RuntimeResourceName: "nvidia.com/gpu",
			Source:              "capacity",
		})
	}
	if capacity.NPUCount > 0 {
		accelerators = append(accelerators, PoolResourceAccelerator{
			Type:   "npu",
			Count:  capacity.NPUCount,
			Source: "capacity",
		})
	}
	return accelerators
}

func defaultRuntimeResourceNameForAccelerator(accelerator PoolResourceAccelerator) string {
	if normalizePoolResourceType(accelerator.Type) != "gpu" {
		return ""
	}
	vendor := strings.ToLower(strings.TrimSpace(accelerator.Vendor))
	switch vendor {
	case "amd", "advanced micro devices":
		return "amd.com/gpu"
	case "nvidia":
		return DefaultGPURuntimeResourceName
	default:
		return ""
	}
}

func normalizePoolResourceType(value string) string {
	text := strings.ToLower(strings.TrimSpace(value))
	switch {
	case strings.Contains(text, "gpu"):
		return "gpu"
	case strings.Contains(text, "npu"), strings.Contains(text, "ascend"):
		return "npu"
	default:
		return text
	}
}

func stringSliceFromAny(value any) []string {
	switch typed := value.(type) {
	case []string:
		return typed
	case []any:
		items := make([]string, 0, len(typed))
		for _, item := range typed {
			text := strings.TrimSpace(stringValue(item))
			if text != "" {
				items = append(items, text)
			}
		}
		return items
	default:
		return nil
	}
}
