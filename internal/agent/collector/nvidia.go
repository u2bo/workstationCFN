package collector

import (
	"os/exec"
	"strings"
)

func nvidiaSmi() []map[string]any {
	output, err := exec.Command("nvidia-smi", "--query-gpu=index,uuid,name,memory.total,memory.used,utilization.gpu,temperature.gpu,power.draw,driver_version", "--format=csv,noheader,nounits").Output()
	if err != nil {
		return []map[string]any{}
	}
	items := []map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := splitCSVLine(line)
		if len(parts) < 9 {
			continue
		}
		items = append(items, map[string]any{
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
		})
	}
	return items
}
