package compute

import (
	"strings"
	"time"
)

type TaskRequest struct {
	Name            string         `json:"name"`
	TemplateID      string         `json:"template_id"`
	QueueID         string         `json:"queue_id"`
	NodeID          string         `json:"node_id"`
	PoolID          string         `json:"pool_id"`
	SchedulingMode  string         `json:"scheduling_mode"`
	Priority        int64          `json:"priority"`
	Image           string         `json:"image"`
	Command         []string       `json:"command"`
	Env             map[string]any `json:"env"`
	Parameters      map[string]any `json:"parameters"`
	ResourceRequest map[string]any `json:"resource_request"`
}

type TaskRetryRequest struct {
	Parameters map[string]any `json:"parameters"`
}

type TaskPriorityRequest struct {
	Priority int64 `json:"priority"`
}

func reservationCollection(items []ReservationRecord) map[string]any {
	summary := reservationCollectionSummary(items)
	rows := make([]map[string]any, 0, len(items))
	for _, item := range items {
		rows = append(rows, ReservationResponseFromRecord(item))
	}
	return map[string]any{"summary": summary, "items": rows}
}

func ReservationCollectionSummary(items []ReservationRecord) map[string]any {
	return reservationCollectionSummary(items)
}

func reservationCollectionSummary(items []ReservationRecord) map[string]any {
	summary := map[string]any{
		"active_count":          int64(len(items)),
		"reserved_cpu_milli":    int64(0),
		"reserved_memory_bytes": int64(0),
		"reserved_gpu_count":    int64(0),
		"reserved_npu_count":    int64(0),
	}
	for _, item := range items {
		summary["reserved_cpu_milli"] = summary["reserved_cpu_milli"].(int64) + item.CPUMilli
		summary["reserved_memory_bytes"] = summary["reserved_memory_bytes"].(int64) + item.MemoryBytes
		summary["reserved_gpu_count"] = summary["reserved_gpu_count"].(int64) + item.GPUCount
		summary["reserved_npu_count"] = summary["reserved_npu_count"].(int64) + item.NPUCount
	}
	return summary
}

func nullableString(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

func isoMillis(value int64) string {
	return time.UnixMilli(value).UTC().Format(time.RFC3339Nano)
}

func isoMillisPtr(value *int64) *string {
	if value == nil || *value <= 0 {
		return nil
	}
	text := isoMillis(*value)
	return &text
}
