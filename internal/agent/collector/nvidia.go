package collector

import (
	"os/exec"
	"strings"
)

func nvidiaSmi() []map[string]any {
	output, err := exec.Command("nvidia-smi", "--query-gpu=index,uuid,name,pci.bus_id,memory.total,memory.used,utilization.gpu,temperature.gpu,power.draw,power.limit,fan.speed,driver_version,vbios_version,compute_mode", "--format=csv,noheader,nounits").Output()
	if err != nil {
		return []map[string]any{}
	}
	return parseNvidiaSmiCSV(string(output))
}

func parseNvidiaSmiCSV(raw string) []map[string]any {
	items := []map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(raw), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := splitCSVLine(line)
		item, ok := parseNvidiaSmiRow(parts)
		if ok {
			items = append(items, item)
		}
	}
	return items
}

func parseNvidiaSmiRow(parts []string) (map[string]any, bool) {
	if len(parts) >= 14 {
		item := map[string]any{
			"type":                "nvidia_gpu",
			"vendor":              "NVIDIA",
			"device_index":        parseNumber(parts[0]),
			"uuid":                parts[1],
			"model":               parts[2],
			"pci_bus_id":          parts[3],
			"memory_total_bytes":  parseNumber(parts[4]) * 1024 * 1024,
			"memory_used_bytes":   parseNumber(parts[5]) * 1024 * 1024,
			"utilization_percent": parseNumber(parts[6]),
			"temperature_celsius": parseNumber(parts[7]),
			"power_watts":         parseNumber(parts[8]),
			"driver_version":      parts[11],
			"vbios_version":       parts[12],
			"compute_mode":        parts[13],
			"runtime_version":     "",
		}
		if value, ok := parseNumberOK(parts[9]); ok {
			item["power_limit_watts"] = value
		}
		if value, ok := parseNumberOK(parts[10]); ok {
			item["fan_speed_percent"] = value
		}
		return item, true
	}
	if len(parts) < 9 {
		return nil, false
	}
	return map[string]any{
		"type":                "nvidia_gpu",
		"vendor":              "NVIDIA",
		"device_index":        parseNumber(parts[0]),
		"uuid":                parts[1],
		"model":               parts[2],
		"memory_total_bytes":  parseNumber(parts[3]) * 1024 * 1024,
		"memory_used_bytes":   parseNumber(parts[4]) * 1024 * 1024,
		"utilization_percent": parseNumber(parts[5]),
		"temperature_celsius": parseNumber(parts[6]),
		"power_watts":         parseNumber(parts[7]),
		"driver_version":      parts[8],
		"runtime_version":     "",
	}, true
}
