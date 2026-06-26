package collector

import (
	"strconv"
	"strings"
)

func parseLspciMachineReadable(raw string) []PCIeDeviceInfo {
	blocks := strings.Split(strings.ReplaceAll(strings.TrimSpace(raw), "\r\n", "\n"), "\n\n")
	items := []PCIeDeviceInfo{}
	for _, block := range blocks {
		values := map[string]string{}
		for _, line := range strings.Split(block, "\n") {
			key, value, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			values[strings.ToLower(strings.TrimSpace(key))] = strings.TrimSpace(value)
		}
		busID := firstNonEmptyString(values["slot"], values["pci_bus_id"])
		if busID == "" {
			continue
		}
		item := PCIeDeviceInfo{
			PCIBusID: busID,
			Class:    values["class"],
			Vendor:   values["vendor"],
			Device:   values["device"],
		}
		if numaNode, ok := parseOptionalInt64String(firstNonEmptyString(values["numanode"], values["numa_node"])); ok {
			item.NUMANode = &numaNode
		}
		items = append(items, item)
	}
	return items
}

func buildDeviceLinks(gpus []map[string]any, nics []NetworkInterfaceSample, pcie []PCIeDeviceInfo) []DeviceLinkInfo {
	pcieNUMA := map[string]int64{}
	for _, device := range pcie {
		if device.NUMANode != nil {
			pcieNUMA[strings.ToLower(device.PCIBusID)] = *device.NUMANode
		}
	}
	links := []DeviceLinkInfo{}
	for _, gpu := range gpus {
		gpuBus := strings.TrimSpace(stringFromMap(gpu, "pci_bus_id"))
		if gpuBus == "" {
			continue
		}
		gpuNUMA, ok := pcieNUMA[strings.ToLower(gpuBus)]
		if !ok {
			continue
		}
		sourceID := firstNonEmptyString(stringFromMap(gpu, "uuid"), gpuBus)
		for _, nic := range nics {
			if nic.NUMANode == nil || *nic.NUMANode != gpuNUMA || strings.TrimSpace(nic.PCIBusID) == "" {
				continue
			}
			links = append(links, DeviceLinkInfo{
				SourceType:    "accelerator",
				SourceID:      sourceID,
				TargetType:    "network_interface",
				TargetID:      firstNonEmptyString(nic.PCIBusID, nic.Name),
				RelationType:  "same_numa_node",
				DistanceScore: 10,
				Status:        "ok",
				Evidence: map[string]any{
					"numa_node": gpuNUMA,
					"gpu_bus":   gpuBus,
					"nic_bus":   nic.PCIBusID,
				},
			})
		}
	}
	return links
}

func buildTopologyDeviceLinks(accelerators []map[string]any, nics []NetworkInterfaceSample, pcie []PCIeDeviceInfo) []DeviceLinkInfo {
	return buildDeviceLinks(accelerators, nics, pcie)
}

func parseOptionalInt64String(value string) (int64, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false
	}
	result, err := strconv.ParseInt(value, 10, 64)
	return result, err == nil
}

func stringFromMap(values map[string]any, key string) string {
	value, ok := values[key]
	if !ok || value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
