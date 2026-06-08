package nodes

import (
	"math"
	"strconv"
	"strings"
)

func AcceleratorSummary(accelerators []map[string]any, models []string) map[string]any {
	summary := map[string]any{
		"type":                    "unknown",
		"count":                   len(accelerators),
		"gpu_count":               0,
		"npu_count":               0,
		"models":                  models,
		"utilization_percent":     nil,
		"memory_total_bytes":      nil,
		"memory_used_bytes":       nil,
		"max_temperature_celsius": nil,
		"thermal_status":          "unknown",
		"power_status":            "unknown",
		"warning_count":           0,
		"warnings":                []string{},
	}
	if len(accelerators) == 0 {
		return summary
	}

	types := map[string]bool{}
	memoryTotal := int64(0)
	memoryUsed := int64(0)
	hasMemoryTotal := false
	hasMemoryUsed := false
	utilizationTotal := 0.0
	utilizationCount := 0
	maxTemperature := 0.0
	hasTemperature := false
	maxPowerRatio := 0.0
	hasPowerRatio := false

	for _, accelerator := range accelerators {
		accType := strings.ToLower(strings.TrimSpace(stringValue(accelerator["type"])))
		if accType == "" {
			accType = "unknown"
		}
		types[accType] = true
		if strings.Contains(accType, "gpu") {
			summary["gpu_count"] = intValue(summary["gpu_count"]) + 1
		}
		if strings.Contains(accType, "npu") {
			summary["npu_count"] = intValue(summary["npu_count"]) + 1
		}
		if value, ok := toFloat(accelerator["memory_total_bytes"]); ok {
			memoryTotal += int64(value)
			hasMemoryTotal = true
		}
		if value, ok := toFloat(accelerator["memory_used_bytes"]); ok {
			memoryUsed += int64(value)
			hasMemoryUsed = true
		}
		if value, ok := toFloat(accelerator["utilization_percent"]); ok {
			utilizationTotal += value
			utilizationCount++
		}
		if value, ok := toFloat(accelerator["temperature_celsius"]); ok {
			if !hasTemperature || value > maxTemperature {
				maxTemperature = value
				hasTemperature = true
			}
		}
		powerWatts, hasPowerWatts := toFloat(accelerator["power_watts"])
		powerLimitWatts, hasPowerLimitWatts := toFloat(accelerator["power_limit_watts"])
		if hasPowerWatts && hasPowerLimitWatts && powerLimitWatts > 0 {
			ratio := powerWatts / powerLimitWatts
			if !hasPowerRatio || ratio > maxPowerRatio {
				maxPowerRatio = ratio
				hasPowerRatio = true
			}
		}
	}

	if len(types) == 1 {
		for typ := range types {
			summary["type"] = typ
		}
	} else {
		summary["type"] = "mixed"
	}
	if hasMemoryTotal {
		summary["memory_total_bytes"] = memoryTotal
	}
	if hasMemoryUsed {
		summary["memory_used_bytes"] = memoryUsed
	}
	if utilizationCount > 0 {
		summary["utilization_percent"] = round1(utilizationTotal / float64(utilizationCount))
	}
	if hasTemperature {
		summary["max_temperature_celsius"] = maxTemperature
	}
	warnings := acceleratorWarnings(maxTemperature, hasTemperature, maxPowerRatio, hasPowerRatio)
	summary["warnings"] = warnings
	summary["warning_count"] = len(warnings)
	if hasTemperature {
		summary["thermal_status"] = thermalStatus(maxTemperature)
	}
	if hasPowerRatio {
		summary["power_status"] = powerStatus(maxPowerRatio)
	}
	return summary
}

func acceleratorWarnings(maxTemperature float64, hasTemperature bool, maxPowerRatio float64, hasPowerRatio bool) []string {
	warnings := []string{}
	if hasTemperature {
		switch thermalStatus(maxTemperature) {
		case "critical":
			warnings = append(warnings, "GPU temperature is critical")
		case "warning":
			warnings = append(warnings, "GPU temperature is high")
		}
	}
	if hasPowerRatio {
		switch powerStatus(maxPowerRatio) {
		case "critical":
			warnings = append(warnings, "GPU power draw reached its configured limit")
		case "warning":
			warnings = append(warnings, "GPU power draw is near its configured limit")
		}
	}
	return warnings
}

func thermalStatus(maxTemperature float64) string {
	switch {
	case maxTemperature >= 88:
		return "critical"
	case maxTemperature >= 80:
		return "warning"
	default:
		return "normal"
	}
}

func powerStatus(maxPowerRatio float64) string {
	switch {
	case maxPowerRatio >= 1:
		return "critical"
	case maxPowerRatio >= 0.9:
		return "warning"
	default:
		return "normal"
	}
}

func toFloat(value any) (float64, bool) {
	switch typed := value.(type) {
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}

func round1(value float64) float64 {
	return math.Round(value*10) / 10
}
