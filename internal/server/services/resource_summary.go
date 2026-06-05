package services

type EstimatedServiceResourceSummaryInput struct {
	ActiveServices          int64
	NodeMetric              map[string]any
	AcceleratorUsagePercent *float64
}

func EmptyServiceResourceSummary() map[string]any {
	return map[string]any{
		"cpu_usage_percent":         nil,
		"memory_used_bytes":         nil,
		"accelerator_usage_percent": nil,
		"pod_name":                  "",
		"phase":                     "",
		"ready":                     false,
		"restart_count":             int64(0),
		"estimated":                 false,
	}
}

func ServiceResourceSummaryFromRuntimeSnapshot(snapshot ServiceRuntimeSnapshot) map[string]any {
	summary := EmptyServiceResourceSummary()
	summary["pod_name"] = snapshot.PodName
	summary["phase"] = snapshot.Phase
	summary["ready"] = snapshot.Ready
	summary["restart_count"] = snapshot.RestartCount
	if snapshot.CPUUsagePercent != nil {
		summary["cpu_usage_percent"] = *snapshot.CPUUsagePercent
	}
	if snapshot.MemoryUsedBytes != nil {
		summary["memory_used_bytes"] = *snapshot.MemoryUsedBytes
	}
	if value, ok := firstFloat(snapshot.AcceleratorUsage, "gpu_utilization_percent", "accelerator_usage_percent", "utilization_percent"); ok {
		summary["accelerator_usage_percent"] = value
	}
	if reason := stringMapValue(snapshot.AcceleratorUsage, "reason"); reason != "" {
		summary["reason"] = reason
	}
	if message := stringMapValue(snapshot.AcceleratorUsage, "message"); message != "" {
		summary["message"] = message
	}
	return summary
}

func EstimatedServiceResourceSummary(summary map[string]any, input EstimatedServiceResourceSummaryInput) map[string]any {
	if len(input.NodeMetric) == 0 {
		return summary
	}
	activeServices := input.ActiveServices
	if activeServices <= 0 {
		activeServices = 1
	}
	summary["estimated"] = true
	if cpu, ok := numberValue(input.NodeMetric["cpu"]); ok {
		summary["cpu_usage_percent"] = roundTenths(cpu / float64(activeServices))
	}
	if memUsed, ok := numberValue(input.NodeMetric["mem_used"]); ok {
		summary["memory_used_bytes"] = int64(memUsed) / activeServices
	}
	if input.AcceleratorUsagePercent != nil {
		summary["accelerator_usage_percent"] = roundTenths(*input.AcceleratorUsagePercent / float64(activeServices))
	}
	return summary
}

func firstFloat(values map[string]any, keys ...string) (float64, bool) {
	for _, key := range keys {
		if value, ok := numberValue(values[key]); ok {
			return value, true
		}
	}
	return 0, false
}

func numberValue(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case int32:
		return float64(typed), true
	case uint64:
		return float64(typed), true
	case uint32:
		return float64(typed), true
	case uint:
		return float64(typed), true
	default:
		return 0, false
	}
}

func stringMapValue(values map[string]any, key string) string {
	if values == nil {
		return ""
	}
	if typed, ok := values[key].(string); ok {
		return typed
	}
	return ""
}

func roundTenths(value float64) float64 {
	return float64(int(value*10)) / 10
}
