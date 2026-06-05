package compute

import (
	"fmt"
	"strconv"
	"strings"
)

type ResourceRequest struct {
	DeviceType  string
	CPUMilli    int64
	MemoryBytes int64
	GPUCount    int64
	NPUCount    int64
}

func ParseResourceRequest(resource map[string]any) ResourceRequest {
	deviceType := strings.ToLower(strings.TrimSpace(stringDefault(resource["device_type"], "cpu")))
	if deviceType == "" {
		deviceType = "cpu"
	}
	req := ResourceRequest{
		DeviceType:  deviceType,
		CPUMilli:    ParseCPUMilli(firstNonNil(resource["cpu_milli"], resource["cpu"], resource["cpu_cores"], resource["cpu_core"])),
		MemoryBytes: ParseMemoryRequest(resource),
		GPUCount:    intValue(firstNonNil(resource["gpu_count"], resource["accelerator_count"])),
		NPUCount:    intValue(firstNonNil(resource["npu_count"])),
	}
	if req.GPUCount <= 0 && deviceType == "gpu" {
		req.GPUCount = 1
	}
	if req.NPUCount <= 0 && deviceType == "npu" {
		req.NPUCount = 1
	}
	return req
}

func ParseCPUMilli(value any) int64 {
	raw := strings.TrimSpace(stringValue(value))
	if raw == "" {
		return 0
	}
	if strings.HasSuffix(raw, "m") {
		parsed, _ := strconv.ParseInt(strings.TrimSuffix(raw, "m"), 10, 64)
		return parsed
	}
	if parsed, err := strconv.ParseFloat(raw, 64); err == nil {
		if parsed <= 0 {
			return 0
		}
		return int64(parsed * 1000)
	}
	return intValue(value) * 1000
}

func ParseMemoryRequest(resource map[string]any) int64 {
	if bytes := intValue(resource["memory_bytes"]); bytes > 0 {
		return bytes
	}
	if bytes := ParseMemoryBytes(firstNonNil(resource["memory"], resource["memory_limit"])); bytes > 0 {
		return bytes
	}
	if gb := numberValue(firstNonNil(resource["memory_gb"], resource["memoryGi"])); gb > 0 {
		return int64(gb * 1024 * 1024 * 1024)
	}
	return 0
}

func ParseMemoryBytes(value any) int64 {
	raw := strings.TrimSpace(strings.ToLower(stringValue(value)))
	if raw == "" {
		return 0
	}
	multiplier := int64(1)
	switch {
	case strings.HasSuffix(raw, "gib"):
		multiplier = 1024 * 1024 * 1024
		raw = strings.TrimSuffix(raw, "gib")
	case strings.HasSuffix(raw, "gb"):
		multiplier = 1024 * 1024 * 1024
		raw = strings.TrimSuffix(raw, "gb")
	case strings.HasSuffix(raw, "gi"):
		multiplier = 1024 * 1024 * 1024
		raw = strings.TrimSuffix(raw, "gi")
	case strings.HasSuffix(raw, "mib"):
		multiplier = 1024 * 1024
		raw = strings.TrimSuffix(raw, "mib")
	case strings.HasSuffix(raw, "mb"):
		multiplier = 1024 * 1024
		raw = strings.TrimSuffix(raw, "mb")
	case strings.HasSuffix(raw, "mi"):
		multiplier = 1024 * 1024
		raw = strings.TrimSuffix(raw, "mi")
	}
	if multiplier == 1 {
		if _, ok := value.(string); !ok {
			key := strings.ToLower(strings.TrimSpace(stringValue(value)))
			if key == "" {
				return 0
			}
		}
	}
	parsed, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || parsed <= 0 {
		return 0
	}
	if multiplier == 1 {
		return int64(parsed)
	}
	return int64(parsed * float64(multiplier))
}

func NormalizeSchedulingMode(mode, nodeID, poolID string) string {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		if strings.TrimSpace(nodeID) != "" {
			return "node"
		}
		if strings.TrimSpace(poolID) != "" {
			return "pool"
		}
		return "auto"
	}
	return mode
}

func firstNonNil(values ...any) any {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func stringDefault(value any, fallback string) string {
	text := strings.TrimSpace(stringValue(value))
	if text == "" {
		return fallback
	}
	return text
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
}

func intValue(value any) int64 {
	switch typed := value.(type) {
	case int:
		return int64(typed)
	case int64:
		return typed
	case float64:
		return int64(typed)
	case float32:
		return int64(typed)
	case string:
		parsed, _ := strconv.ParseInt(strings.TrimSpace(typed), 10, 64)
		return parsed
	default:
		return 0
	}
}

func numberValue(value any) float64 {
	switch typed := value.(type) {
	case int:
		return float64(typed)
	case int64:
		return float64(typed)
	case float64:
		return typed
	case float32:
		return float64(typed)
	case string:
		parsed, _ := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		return parsed
	default:
		return 0
	}
}
