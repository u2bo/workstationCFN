package collector

import (
	"time"
)

type HardwareTopologySnapshot struct {
	NodeID            string                   `json:"node_id"`
	CollectedAt       string                   `json:"collected_at"`
	CollectorVersion  string                   `json:"collector_version"`
	Status            string                   `json:"status"`
	Capabilities      map[string]string        `json:"capabilities"`
	NUMANodes         []NUMANodeInfo           `json:"numa_nodes"`
	PCIeDevices       []PCIeDeviceInfo         `json:"pcie_devices"`
	NetworkInterfaces []NetworkInterfaceSample `json:"network_interfaces"`
	DeviceLinks       []DeviceLinkInfo         `json:"device_links"`
	Raw               map[string]any           `json:"raw,omitempty"`
}

type NUMANodeInfo struct {
	ID          int    `json:"id"`
	CPUs        string `json:"cpus,omitempty"`
	MemoryBytes int64  `json:"memory_bytes,omitempty"`
}

type PCIeDeviceInfo struct {
	PCIBusID string `json:"pci_bus_id"`
	Class    string `json:"class,omitempty"`
	Vendor   string `json:"vendor,omitempty"`
	Device   string `json:"device,omitempty"`
	NUMANode *int64 `json:"numa_node,omitempty"`
}

type DeviceLinkInfo struct {
	SourceType    string         `json:"source_type"`
	SourceID      string         `json:"source_id"`
	TargetType    string         `json:"target_type"`
	TargetID      string         `json:"target_id"`
	RelationType  string         `json:"relation_type"`
	DistanceScore int            `json:"distance_score,omitempty"`
	Status        string         `json:"status"`
	Evidence      map[string]any `json:"evidence,omitempty"`
}

func baseHardwareTopology(nodeID, collectorVersion, status string) HardwareTopologySnapshot {
	return HardwareTopologySnapshot{
		NodeID:            nodeID,
		CollectedAt:       time.Now().Format(time.RFC3339Nano),
		CollectorVersion:  collectorVersion,
		Status:            status,
		Capabilities:      map[string]string{},
		NUMANodes:         []NUMANodeInfo{},
		PCIeDevices:       []PCIeDeviceInfo{},
		NetworkInterfaces: []NetworkInterfaceSample{},
		DeviceLinks:       []DeviceLinkInfo{},
		Raw:               map[string]any{},
	}
}

func topologyStatus(successes, failures int) string {
	if successes > 0 && failures == 0 {
		return "ok"
	}
	if successes > 0 {
		return "partial"
	}
	return "failed"
}
