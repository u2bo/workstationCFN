package compute

type QuotaUsage struct {
	ActiveTasks int64
	QueuedTasks int64
	CPUMilli    int64
	MemoryBytes int64
	GPUCount    int64
	NPUCount    int64
}

type QuotaPolicy struct {
	ID             string
	Name           string
	ScopeType      string
	QueueID        string
	PoolID         string
	MaxActiveTasks *int64
	MaxQueuedTasks *int64
	MaxGPUCount    *int64
	MaxNPUCount    *int64
	MaxCPUMilli    *int64
	MaxMemoryBytes *int64
}

func QuotaUsageMap(usage QuotaUsage) map[string]any {
	return map[string]any{
		"active_tasks": usage.ActiveTasks,
		"queued_tasks": usage.QueuedTasks,
		"cpu_milli":    usage.CPUMilli,
		"memory_bytes": usage.MemoryBytes,
		"gpu_count":    usage.GPUCount,
		"npu_count":    usage.NPUCount,
	}
}

func QuotaRemainingMap(limits map[string]any, usage QuotaUsage) map[string]any {
	return map[string]any{
		"active_tasks": QuotaRemaining(limits["max_active_tasks"], usage.ActiveTasks),
		"queued_tasks": QuotaRemaining(limits["max_queued_tasks"], usage.QueuedTasks),
		"cpu_milli":    QuotaRemaining(limits["max_cpu_milli"], usage.CPUMilli),
		"memory_bytes": QuotaRemaining(limits["max_memory_bytes"], usage.MemoryBytes),
		"gpu_count":    QuotaRemaining(limits["max_gpu_count"], usage.GPUCount),
		"npu_count":    QuotaRemaining(limits["max_npu_count"], usage.NPUCount),
	}
}

func QuotaRemaining(limit any, used int64) any {
	if limit == nil {
		return nil
	}
	remaining := intValue(limit) - used
	if remaining < 0 {
		return int64(0)
	}
	return remaining
}

func QuotaPolicyCheck(policy QuotaPolicy, usage QuotaUsage, resource ResourceRequest) map[string]any {
	request := QuotaUsage{
		ActiveTasks: 1,
		CPUMilli:    resource.CPUMilli,
		MemoryBytes: resource.MemoryBytes,
		GPUCount:    resource.GPUCount,
		NPUCount:    resource.NPUCount,
	}
	projected := QuotaUsage{
		ActiveTasks: usage.ActiveTasks + request.ActiveTasks,
		QueuedTasks: usage.QueuedTasks,
		CPUMilli:    usage.CPUMilli + request.CPUMilli,
		MemoryBytes: usage.MemoryBytes + request.MemoryBytes,
		GPUCount:    usage.GPUCount + request.GPUCount,
		NPUCount:    usage.NPUCount + request.NPUCount,
	}
	result := "passing"
	code := ""
	reason := "quota available"
	setWaiting := func(nextCode, nextReason string) {
		if result == "passing" {
			result = "waiting"
			code = nextCode
			reason = nextReason
		}
	}
	setBlocked := func(nextCode, nextReason string) {
		result = "blocked"
		code = nextCode
		reason = nextReason
	}
	if policy.MaxQueuedTasks != nil && usage.QueuedTasks > *policy.MaxQueuedTasks {
		setWaiting("QUOTA_QUEUED_TASKS_LIMIT", "user queued task quota reached")
	}
	evaluateQuotaMetric(policy.MaxActiveTasks, usage.ActiveTasks, request.ActiveTasks, "QUOTA_ACTIVE_TASKS_LIMIT", "active task", setWaiting, setBlocked)
	evaluateQuotaMetric(policy.MaxGPUCount, usage.GPUCount, request.GPUCount, "QUOTA_GPU_LIMIT", "gpu", setWaiting, setBlocked)
	evaluateQuotaMetric(policy.MaxNPUCount, usage.NPUCount, request.NPUCount, "QUOTA_NPU_LIMIT", "npu", setWaiting, setBlocked)
	evaluateQuotaMetric(policy.MaxCPUMilli, usage.CPUMilli, request.CPUMilli, "QUOTA_CPU_LIMIT", "cpu", setWaiting, setBlocked)
	evaluateQuotaMetric(policy.MaxMemoryBytes, usage.MemoryBytes, request.MemoryBytes, "QUOTA_MEMORY_LIMIT", "memory", setWaiting, setBlocked)
	check := map[string]any{
		"policy_id":   policy.ID,
		"policy_name": policy.Name,
		"scope_type":  policy.ScopeType,
		"queue_id":    policy.QueueID,
		"pool_id":     policy.PoolID,
		"result":      result,
		"limits":      QuotaLimits(policy),
		"usage":       QuotaUsageMap(usage),
		"request":     QuotaUsageMap(request),
		"projected":   QuotaUsageMap(projected),
		"reason":      reason,
	}
	if code != "" {
		check["blocked_by"] = code
	}
	return check
}

func QuotaLimits(policy QuotaPolicy) map[string]any {
	return map[string]any{
		"max_active_tasks": pointerValue(policy.MaxActiveTasks),
		"max_queued_tasks": pointerValue(policy.MaxQueuedTasks),
		"max_gpu_count":    pointerValue(policy.MaxGPUCount),
		"max_npu_count":    pointerValue(policy.MaxNPUCount),
		"max_cpu_milli":    pointerValue(policy.MaxCPUMilli),
		"max_memory_bytes": pointerValue(policy.MaxMemoryBytes),
	}
}

func QuotaScopeIDs(policy QuotaPolicy) (string, string) {
	switch policy.ScopeType {
	case "queue":
		return policy.QueueID, ""
	case "pool":
		return "", policy.PoolID
	default:
		return "", ""
	}
}

func evaluateQuotaMetric(limit *int64, used, requested int64, code, label string, setWaiting func(string, string), setBlocked func(string, string)) {
	if limit == nil {
		return
	}
	if requested > *limit {
		setBlocked(code, "task request exceeds "+label+" quota")
		return
	}
	if used+requested > *limit {
		setWaiting(code, "user "+label+" quota reached")
	}
}

func pointerValue(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}
