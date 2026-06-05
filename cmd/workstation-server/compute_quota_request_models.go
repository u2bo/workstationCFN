package main

type computeQuotaRequest struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	SubjectType    string `json:"subject_type"`
	SubjectID      string `json:"subject_id"`
	ScopeType      string `json:"scope_type"`
	QueueID        string `json:"queue_id"`
	PoolID         string `json:"pool_id"`
	MaxActiveTasks *int64 `json:"max_active_tasks"`
	MaxQueuedTasks *int64 `json:"max_queued_tasks"`
	MaxGPUCount    *int64 `json:"max_gpu_count"`
	MaxNPUCount    *int64 `json:"max_npu_count"`
	MaxCPUMilli    *int64 `json:"max_cpu_milli"`
	MaxMemoryBytes *int64 `json:"max_memory_bytes"`
	Status         string `json:"status"`
}
