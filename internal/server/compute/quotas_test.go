package compute

import (
	"reflect"
	"testing"
)

func TestQuotaUsageMapUsesStableFieldNames(t *testing.T) {
	got := QuotaUsageMap(QuotaUsage{
		ActiveTasks: 2,
		QueuedTasks: 3,
		CPUMilli:    4000,
		MemoryBytes: 8192,
		GPUCount:    1,
		NPUCount:    0,
	})
	want := map[string]any{
		"active_tasks": int64(2),
		"queued_tasks": int64(3),
		"cpu_milli":    int64(4000),
		"memory_bytes": int64(8192),
		"gpu_count":    int64(1),
		"npu_count":    int64(0),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("QuotaUsageMap()=%#v, want %#v", got, want)
	}
}

func TestQuotaRemainingMapReturnsNilForUnlimitedAndClampsAtZero(t *testing.T) {
	got := QuotaRemainingMap(map[string]any{
		"max_active_tasks": int64(5),
		"max_queued_tasks": nil,
		"max_cpu_milli":    int64(1000),
		"max_memory_bytes": int64(4000),
		"max_gpu_count":    int64(1),
		"max_npu_count":    int64(0),
	}, QuotaUsage{
		ActiveTasks: 2,
		QueuedTasks: 10,
		CPUMilli:    2000,
		MemoryBytes: 1000,
		GPUCount:    0,
		NPUCount:    1,
	})
	want := map[string]any{
		"active_tasks": int64(3),
		"queued_tasks": nil,
		"cpu_milli":    int64(0),
		"memory_bytes": int64(3000),
		"gpu_count":    int64(1),
		"npu_count":    int64(0),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("QuotaRemainingMap()=%#v, want %#v", got, want)
	}
}

func TestQuotaPolicyCheckPassesWhenProjectedUsageIsWithinLimits(t *testing.T) {
	policy := QuotaPolicy{
		ID:             "quota_1",
		Name:           "Default quota",
		ScopeType:      "queue",
		QueueID:        "queue_1",
		MaxActiveTasks: int64Ptr(4),
		MaxGPUCount:    int64Ptr(2),
	}
	got := QuotaPolicyCheck(policy, QuotaUsage{ActiveTasks: 1, GPUCount: 0}, ResourceRequest{GPUCount: 1})
	if got["result"] != "passing" || got["reason"] != "quota available" {
		t.Fatalf("QuotaPolicyCheck()=%#v", got)
	}
	if _, ok := got["blocked_by"]; ok {
		t.Fatalf("passing quota should not include blocked_by: %#v", got)
	}
}

func TestQuotaPolicyCheckWaitsWhenProjectedUsageExceedsLimit(t *testing.T) {
	policy := QuotaPolicy{ID: "quota_1", Name: "GPU quota", ScopeType: "global", MaxGPUCount: int64Ptr(1)}
	got := QuotaPolicyCheck(policy, QuotaUsage{GPUCount: 1}, ResourceRequest{GPUCount: 1})
	if got["result"] != "waiting" || got["blocked_by"] != "QUOTA_GPU_LIMIT" || got["reason"] != "user gpu quota reached" {
		t.Fatalf("QuotaPolicyCheck()=%#v", got)
	}
}

func TestQuotaPolicyCheckBlocksWhenRequestExceedsLimit(t *testing.T) {
	policy := QuotaPolicy{ID: "quota_1", Name: "CPU quota", ScopeType: "global", MaxCPUMilli: int64Ptr(1000)}
	got := QuotaPolicyCheck(policy, QuotaUsage{}, ResourceRequest{CPUMilli: 2000})
	if got["result"] != "blocked" || got["blocked_by"] != "QUOTA_CPU_LIMIT" || got["reason"] != "task request exceeds cpu quota" {
		t.Fatalf("QuotaPolicyCheck()=%#v", got)
	}
}

func TestQuotaPolicyCheckWaitsWhenQueuedUsageIsOverLimit(t *testing.T) {
	policy := QuotaPolicy{ID: "quota_1", Name: "Queue quota", ScopeType: "global", MaxQueuedTasks: int64Ptr(1)}
	got := QuotaPolicyCheck(policy, QuotaUsage{QueuedTasks: 2}, ResourceRequest{})
	if got["result"] != "waiting" || got["blocked_by"] != "QUOTA_QUEUED_TASKS_LIMIT" || got["reason"] != "user queued task quota reached" {
		t.Fatalf("QuotaPolicyCheck()=%#v", got)
	}
}

func TestQuotaScopeIDsReturnsOnlyTheRelevantScopeID(t *testing.T) {
	queueID, poolID := QuotaScopeIDs(QuotaPolicy{ScopeType: "queue", QueueID: "queue_1", PoolID: "pool_1"})
	if queueID != "queue_1" || poolID != "" {
		t.Fatalf("queue scope ids=(%q,%q)", queueID, poolID)
	}
	queueID, poolID = QuotaScopeIDs(QuotaPolicy{ScopeType: "pool", QueueID: "queue_1", PoolID: "pool_1"})
	if queueID != "" || poolID != "pool_1" {
		t.Fatalf("pool scope ids=(%q,%q)", queueID, poolID)
	}
	queueID, poolID = QuotaScopeIDs(QuotaPolicy{ScopeType: "global", QueueID: "queue_1", PoolID: "pool_1"})
	if queueID != "" || poolID != "" {
		t.Fatalf("global scope ids=(%q,%q)", queueID, poolID)
	}
}

func int64Ptr(value int64) *int64 {
	return &value
}
