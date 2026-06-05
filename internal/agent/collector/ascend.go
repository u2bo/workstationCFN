package collector

import (
	"os/exec"
	"strconv"
	"strings"
)

func ascendNPU() []map[string]any {
	output, err := exec.Command("npu-smi", "info").Output()
	if err != nil {
		return []map[string]any{}
	}
	return parseAscendNPUInfo(string(output))
}

func parseAscendNPUInfo(raw string) []map[string]any {
	items := []map[string]any{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(strings.Trim(line, "|"))
		if line == "" || strings.Contains(line, "NPU") || strings.Contains(line, "---") {
			continue
		}
		fields := strings.Fields(strings.ReplaceAll(line, "|", " "))
		if len(fields) < 7 {
			continue
		}
		if _, err := strconv.Atoi(fields[0]); err != nil {
			continue
		}
		memoryIndex := -1
		for index, field := range fields {
			if strings.Contains(field, "/") && strings.Count(field, "/") == 1 {
				memoryIndex = index
			}
		}
		if memoryIndex < 0 {
			continue
		}
		usedMB, totalMB := parseRatioMB(fields[memoryIndex])
		model := fields[1]
		if !strings.HasPrefix(strings.ToLower(model), "ascend") {
			model = "Ascend " + model
		}
		power, temp := ascendPowerAndTemp(fields[:memoryIndex])
		util := parseNumber(safeField(fields, memoryIndex+1))
		items = append(items, map[string]any{
			"type":                "npu",
			"vendor":              "Huawei",
			"device_index":        parseNumber(fields[0]),
			"uuid":                "ascend-" + fields[0],
			"model":               model,
			"memory_total_bytes":  totalMB * 1024 * 1024,
			"memory_used_bytes":   usedMB * 1024 * 1024,
			"utilization_percent": util,
			"temperature_celsius": temp,
			"power_watts":         power,
			"driver_version":      "",
			"runtime_version":     "npu-smi",
		})
	}
	return items
}

func parseRatioMB(value string) (float64, float64) {
	parts := strings.Split(value, "/")
	if len(parts) != 2 {
		return 0, 0
	}
	return parseNumber(parts[0]), parseNumber(parts[1])
}

func ascendPowerAndTemp(fields []string) (float64, float64) {
	if len(fields) >= 5 {
		power, powerOK := parseNumberOK(fields[3])
		temp, tempOK := parseNumberOK(fields[4])
		if powerOK && tempOK {
			return power, temp
		}
	}
	numbers := []float64{}
	for _, field := range fields[2:] {
		if number, ok := parseNumberOK(field); ok {
			numbers = append(numbers, number)
		}
	}
	if len(numbers) < 2 {
		return 0, 0
	}
	return numbers[len(numbers)-2], numbers[len(numbers)-1]
}

func safeField(fields []string, index int) string {
	if index < 0 || index >= len(fields) {
		return ""
	}
	return fields[index]
}
