package compute

func GovernanceAvailability(config SchedulerConfig, activeCount, nodeActiveCount int64) (bool, map[string]any) {
	result := map[string]any{
		"global_active_count": activeCount,
		"global_active_limit": config.MaxActiveTasks,
		"node_active_count":   nodeActiveCount,
		"node_active_limit":   config.MaxActiveTasksPerNode,
	}
	if config.MaxActiveTasks > 0 && activeCount >= config.MaxActiveTasks {
		result["blocked_by"] = "CONCURRENCY_LIMIT"
		result["reason"] = "global active task limit reached"
		return false, result
	}
	if config.MaxActiveTasksPerNode > 0 && nodeActiveCount >= config.MaxActiveTasksPerNode {
		result["blocked_by"] = "NODE_CONCURRENCY_LIMIT"
		result["reason"] = "node active task limit reached"
		return false, result
	}
	result["reason"] = "concurrency slot available"
	return true, result
}

func QueueGovernanceAvailability(queue QueueRecord, activeCount int64) (bool, map[string]any) {
	result := map[string]any{
		"queue_id":     queue.ID,
		"queue_name":   queue.Name,
		"status":       queue.Status,
		"active_count": activeCount,
		"active_limit": queue.MaxActiveTasks,
	}
	if queue.Status == "paused" {
		result["blocked_by"] = "QUEUE_PAUSED"
		result["reason"] = "queue is paused"
		return false, result
	}
	if queue.MaxActiveTasks > 0 && activeCount >= queue.MaxActiveTasks {
		result["blocked_by"] = "QUEUE_CONCURRENCY_LIMIT"
		result["reason"] = "queue active task limit reached"
		return false, result
	}
	result["reason"] = "queue slot available"
	return true, result
}

func ReservationAvailability(capacity NodeCapacityRecord, used ReservationUsageRecord, req ResourceRequest) (bool, map[string]any) {
	result := map[string]any{
		"request": map[string]any{
			"cpu_milli":    req.CPUMilli,
			"memory_bytes": req.MemoryBytes,
			"gpu_count":    req.GPUCount,
			"npu_count":    req.NPUCount,
			"device_type":  req.DeviceType,
		},
		"capacity": map[string]any{
			"cpu_milli_known": capacity.CPUMilliKnown,
			"cpu_milli":       capacity.CPUMilli,
			"memory_known":    capacity.MemoryKnown,
			"memory_bytes":    capacity.MemoryBytes,
			"gpu_count":       capacity.GPUCount,
			"npu_count":       capacity.NPUCount,
		},
		"reserved": map[string]any{
			"cpu_milli":    used.CPUMilli,
			"memory_bytes": used.MemoryBytes,
			"gpu_count":    used.GPUCount,
			"npu_count":    used.NPUCount,
		},
		"capacity_unknown": !capacity.CPUMilliKnown || !capacity.MemoryKnown,
	}
	if req.MemoryBytes > 0 && capacity.MemoryKnown && req.MemoryBytes > capacity.MemoryBytes-used.MemoryBytes {
		result["reason"] = "insufficient memory"
		return false, result
	}
	if req.GPUCount > 0 && req.GPUCount > capacity.GPUCount-used.GPUCount {
		result["reason"] = "insufficient gpu"
		return false, result
	}
	if req.NPUCount > 0 && req.NPUCount > capacity.NPUCount-used.NPUCount {
		result["reason"] = "insufficient npu"
		return false, result
	}
	result["reason"] = "resources available"
	return true, result
}

func AvailableAfter(resourceCheck map[string]any) map[string]any {
	request := resourceMap(resourceCheck["request"])
	capacity := resourceMap(resourceCheck["capacity"])
	reserved := resourceMap(resourceCheck["reserved"])
	available := map[string]any{
		"cpu_milli_known": capacity["cpu_milli_known"],
		"memory_known":    capacity["memory_known"],
		"gpu_count":       nonNegativeInt64(intValue(capacity["gpu_count"]) - intValue(reserved["gpu_count"]) - intValue(request["gpu_count"])),
		"npu_count":       nonNegativeInt64(intValue(capacity["npu_count"]) - intValue(reserved["npu_count"]) - intValue(request["npu_count"])),
	}
	if BoolValue(capacity["cpu_milli_known"]) {
		available["cpu_milli"] = nonNegativeInt64(intValue(capacity["cpu_milli"]) - intValue(reserved["cpu_milli"]) - intValue(request["cpu_milli"]))
	}
	if BoolValue(capacity["memory_known"]) {
		available["memory_bytes"] = nonNegativeInt64(intValue(capacity["memory_bytes"]) - intValue(reserved["memory_bytes"]) - intValue(request["memory_bytes"]))
	}
	return available
}

func resourceMap(value any) map[string]any {
	if item, ok := value.(map[string]any); ok {
		return item
	}
	return map[string]any{}
}

func nonNegativeInt64(value int64) int64 {
	if value < 0 {
		return 0
	}
	return value
}
