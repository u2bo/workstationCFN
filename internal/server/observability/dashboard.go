package observability

import (
	"database/sql"
	"math"
	"net/http"
	"strings"

	servernodes "workstation-cfn/internal/server/nodes"
)

func dashboardResourceSummary(sqlDB *sql.DB) map[string]any {
	summary := map[string]any{
		"avg_cpu_usage":    nil,
		"avg_memory_usage": nil,
		"avg_disk_usage":   nil,
	}
	averages, err := servernodes.LatestNodeResourceAverages(sqlDB)
	if err != nil {
		return summary
	}
	if averages.AvgCPUUsage != nil {
		summary["avg_cpu_usage"] = *averages.AvgCPUUsage
	}
	if averages.AvgMemoryUsage != nil {
		summary["avg_memory_usage"] = *averages.AvgMemoryUsage
	}
	if averages.AvgDiskUsage != nil {
		summary["avg_disk_usage"] = *averages.AvgDiskUsage
	}
	return summary
}

func dashboardAcceleratorSummary(sqlDB *sql.DB, nodes []OpsNodeRecord) map[string]any {
	summary := map[string]any{
		"gpu_total":                  0,
		"gpu_available":              0,
		"npu_total":                  0,
		"avg_gpu_utilization":        nil,
		"avg_gpu_memory_utilization": nil,
		"max_temperature_celsius":    nil,
		"thermal_status":             "unknown",
		"power_status":               "unknown",
		"hardware_topology_status":   "unknown",
		"warning_count":              0,
		"warnings":                   []string{},
	}
	gpuUtilizationTotal, gpuUtilizationCount := 0.0, 0
	gpuMemoryTotal, gpuMemoryCount := 0.0, 0
	maxTemperature := 0.0
	hasTemperature := false
	acceleratorItems := []map[string]any{}
	models := []string{}
	hardwareTopologyStatus := "unknown"
	topologyWarnings := []string{}

	for _, node := range nodes {
		accelerators, err := servernodes.ListNodeAccelerators(sqlDB, node.ID)
		if err != nil {
			continue
		}
		for _, accelerator := range accelerators {
			if strings.TrimSpace(accelerator.Model) != "" {
				models = append(models, accelerator.Model)
			}
			acceleratorItems = append(acceleratorItems, dashboardAcceleratorMap(accelerator))
			accType := strings.ToLower(strings.TrimSpace(accelerator.Type))
			isGPU := strings.Contains(accType, "gpu")
			isNPU := strings.Contains(accType, "npu")
			if isGPU {
				summary["gpu_total"] = intValue(summary["gpu_total"]) + 1
				if node.Status == "online" {
					summary["gpu_available"] = intValue(summary["gpu_available"]) + 1
				}
				if accelerator.UtilizationPercent != nil {
					gpuUtilizationTotal += *accelerator.UtilizationPercent
					gpuUtilizationCount++
				}
				if accelerator.MemoryUsedBytes != nil && accelerator.MemoryTotalBytes != nil && *accelerator.MemoryTotalBytes > 0 {
					gpuMemoryTotal += (float64(*accelerator.MemoryUsedBytes) / float64(*accelerator.MemoryTotalBytes)) * 100
					gpuMemoryCount++
				}
			}
			if isNPU {
				summary["npu_total"] = intValue(summary["npu_total"]) + 1
			}
			if accelerator.TemperatureCelsius != nil {
				if !hasTemperature || *accelerator.TemperatureCelsius > maxTemperature {
					maxTemperature = *accelerator.TemperatureCelsius
					hasTemperature = true
				}
			}
		}
		topologySummary, ok, err := servernodes.LatestHardwareTopologySummary(sqlDB, node.ID)
		if err != nil || !ok {
			continue
		}
		nextStatus := strings.ToLower(strings.TrimSpace(stringValue(topologySummary["status"])))
		hardwareTopologyStatus = mergeHardwareTopologyStatus(hardwareTopologyStatus, nextStatus)
		switch nextStatus {
		case "failed":
			topologyWarnings = append(topologyWarnings, "硬件拓扑采集失败："+node.Name)
		case "partial":
			topologyWarnings = append(topologyWarnings, "硬件拓扑采集不完整："+node.Name)
		}
	}
	if gpuUtilizationCount > 0 {
		summary["avg_gpu_utilization"] = round1(gpuUtilizationTotal / float64(gpuUtilizationCount))
	}
	if gpuMemoryCount > 0 {
		summary["avg_gpu_memory_utilization"] = round1(gpuMemoryTotal / float64(gpuMemoryCount))
	}
	if hasTemperature {
		summary["max_temperature_celsius"] = maxTemperature
	}
	warningSummary := servernodes.AcceleratorSummary(acceleratorItems, models)
	warnings := append([]string{}, stringSliceValue(warningSummary["warnings"])...)
	warnings = append(warnings, topologyWarnings...)
	summary["thermal_status"] = stringDefault(warningSummary["thermal_status"], "unknown")
	summary["power_status"] = stringDefault(warningSummary["power_status"], "unknown")
	summary["hardware_topology_status"] = hardwareTopologyStatus
	summary["warnings"] = warnings
	summary["warning_count"] = len(warnings)
	return summary
}

func dashboardRecentTasks(snapshot OpsSnapshotRecord) []map[string]any {
	items := make([]map[string]any, 0, len(snapshot.Tasks))
	for _, task := range snapshot.Tasks {
		items = append(items, OpsTaskToMap(task))
	}
	return opsTaskMapsWithISOTimes(items)
}

func dashboardAcceleratorMap(record servernodes.NodeAcceleratorRecord) map[string]any {
	return map[string]any{
		"type":                record.Type,
		"memory_total_bytes":  dashboardInt64PtrValue(record.MemoryTotalBytes),
		"memory_used_bytes":   dashboardInt64PtrValue(record.MemoryUsedBytes),
		"utilization_percent": dashboardFloat64PtrValue(record.UtilizationPercent),
		"temperature_celsius": dashboardFloat64PtrValue(record.TemperatureCelsius),
		"power_watts":         dashboardFloat64PtrValue(record.PowerWatts),
		"power_limit_watts":   dashboardFloat64PtrValue(record.PowerLimitWatts),
	}
}

func mergeHardwareTopologyStatus(current, next string) string {
	if hardwareTopologyStatusRank(next) > hardwareTopologyStatusRank(current) {
		return next
	}
	return current
}

func hardwareTopologyStatusRank(status string) int {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "failed":
		return 4
	case "partial":
		return 3
	case "unsupported":
		return 2
	case "ok":
		return 1
	default:
		return 0
	}
}

func stringSliceValue(value any) []string {
	switch typed := value.(type) {
	case []string:
		return typed
	case []any:
		items := make([]string, 0, len(typed))
		for _, item := range typed {
			text := stringValue(item)
			if text != "" {
				items = append(items, text)
			}
		}
		return items
	default:
		text := stringValue(value)
		if text == "" {
			return []string{}
		}
		return []string{text}
	}
}

func dashboardIncidentResponses(snapshot OpsSnapshotRecord, nowMillis int64) []map[string]any {
	incidents := []map[string]any{}
	for _, node := range snapshot.Nodes {
		if node.LastHeartbeatAt != nil && nowMillis-*node.LastHeartbeatAt > 60_000 {
			incidents = append(incidents, map[string]any{
				"title":       "节点离线：" + node.Name,
				"severity":    "critical",
				"object_type": "node",
				"object_id":   node.ID,
				"message":     "超过 60 秒未收到 Agent 心跳",
				"occurred_at": iso(*node.LastHeartbeatAt),
			})
		}
		if node.Status == "abnormal" || node.Status == "high_load" {
			incidents = append(incidents, map[string]any{
				"title":       "节点状态异常：" + node.Name,
				"severity":    "warning",
				"object_type": "node",
				"object_id":   node.ID,
				"message":     "当前节点状态为 " + node.Status,
				"occurred_at": iso(nowMillis),
			})
		}
	}
	for _, service := range snapshot.Services {
		if service.Status == "abnormal" || service.HealthStatus == "failing" {
			msg := service.LastError
			if msg == "" {
				msg = "服务状态为 " + service.Status
			}
			incidents = append(incidents, map[string]any{
				"title":       "服务异常：" + service.Name,
				"severity":    "critical",
				"object_type": "service",
				"object_id":   service.ID,
				"message":     msg,
				"occurred_at": iso(nowMillis),
			})
		}
	}
	for _, task := range snapshot.Tasks {
		if task.Status == "failed" {
			title := "任务失败：" + task.Type
			if task.ErrorCode != "" {
				title += " / " + task.ErrorCode
			}
			incidents = append(incidents, map[string]any{
				"title":       title,
				"severity":    "critical",
				"object_type": "task",
				"object_id":   task.ID,
				"message":     task.ErrorMessage,
				"occurred_at": iso(task.CreatedAt),
			})
		}
	}
	return incidents
}

func appendHardwareWarningIncident(incidents []map[string]any, acceleratorSummary map[string]any, nowMillis int64) []map[string]any {
	if intValue(acceleratorSummary["warning_count"]) <= 0 {
		return incidents
	}
	warnings := stringSliceValue(acceleratorSummary["warnings"])
	message := strings.Join(warnings, "；")
	if message == "" {
		message = "硬件资源存在需要关注的风险"
	}
	severity := "warning"
	if acceleratorSummary["thermal_status"] == "critical" || acceleratorSummary["power_status"] == "critical" {
		severity = "critical"
	}
	return append(incidents, map[string]any{
		"title":       "硬件资源风险",
		"severity":    severity,
		"object_type": "hardware",
		"object_id":   "accelerator_summary",
		"message":     message,
		"occurred_at": iso(nowMillis),
	})
}

func dashboardStatusCounts(total int, statuses map[string]int) map[string]any {
	result := map[string]any{
		"total":     total,
		"online":    0,
		"offline":   0,
		"abnormal":  0,
		"high_load": 0,
		"joining":   0,
		"running":   0,
		"stopped":   0,
		"deploying": 0,
	}
	for key, value := range statuses {
		result[key] = value
	}
	return result
}

func dashboardNodeStatuses(nodes []OpsNodeRecord) map[string]int {
	result := map[string]int{}
	for _, node := range nodes {
		result[node.Status]++
	}
	return result
}

func dashboardServiceStatuses(services []OpsServiceRecord) map[string]int {
	result := map[string]int{}
	for _, service := range services {
		result[service.Status]++
	}
	return result
}

func dashboardK3sStatus(statusFunc func(*http.Request) map[string]any, r *http.Request) string {
	if statusFunc == nil {
		return ""
	}
	return stringValue(statusFunc(r)["status"])
}

func round1(value float64) float64 {
	return math.Round(value*10) / 10
}

func intValue(value any) int64 {
	switch typed := value.(type) {
	case int:
		return int64(typed)
	case int64:
		return typed
	case float64:
		return int64(typed)
	default:
		return 0
	}
}

func dashboardInt64PtrValue(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func dashboardFloat64PtrValue(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}
