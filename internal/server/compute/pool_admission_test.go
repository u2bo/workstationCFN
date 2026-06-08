package compute

import (
	"testing"
	"time"
)

func TestEvaluatePoolAdmissionBlocksUnschedulablePool(t *testing.T) {
	result := EvaluatePoolAdmission(PoolAdmissionInput{
		Pool: PoolAdmissionPool{
			ID: "cpool_gpu", Name: "GPU Pool", Status: "active", Schedulable: false,
		},
		TaskType: "llm_batch",
		Now:      mustParseAdmissionTime(t, "2026-06-08T21:00:00+08:00"),
	})
	if result.Allowed || result.ReasonCode != PoolAdmissionNotSchedulable {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestEvaluatePoolAdmissionBlocksMaintenanceWindow(t *testing.T) {
	result := EvaluatePoolAdmission(PoolAdmissionInput{
		Pool: PoolAdmissionPool{
			ID: "cpool_gpu", Name: "GPU Pool", Status: "active", Schedulable: true,
			MaintenanceEnabled:  true,
			MaintenanceStartsAt: "2026-06-08T20:00:00+08:00",
			MaintenanceEndsAt:   "2026-06-08T22:00:00+08:00",
		},
		TaskType: "llm_batch",
		Now:      mustParseAdmissionTime(t, "2026-06-08T21:00:00+08:00"),
	})
	if result.Allowed || result.ReasonCode != PoolAdmissionInMaintenance || result.MaintenanceEndsAt == "" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestEvaluatePoolAdmissionBlocksDisallowedTaskType(t *testing.T) {
	result := EvaluatePoolAdmission(PoolAdmissionInput{
		Pool: PoolAdmissionPool{
			ID: "cpool_gpu", Name: "GPU Pool", Status: "active", Schedulable: true,
			AllowedTaskTypes: []string{"embedding_batch"},
		},
		TaskType: "ocr_batch",
		Now:      mustParseAdmissionTime(t, "2026-06-08T21:00:00+08:00"),
	})
	if result.Allowed || result.ReasonCode != PoolAdmissionTaskTypeNotAllowed {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestEvaluatePoolAdmissionBlocksUnavailableDefaultQueue(t *testing.T) {
	result := EvaluatePoolAdmission(PoolAdmissionInput{
		Pool: PoolAdmissionPool{
			ID: "cpool_gpu", Name: "GPU Pool", Status: "active", Schedulable: true, DefaultQueueID: "cqueue_missing",
		},
		TaskType:           "llm_batch",
		DefaultQueueExists: false,
		Now:                mustParseAdmissionTime(t, "2026-06-08T21:00:00+08:00"),
	})
	if result.Allowed || result.ReasonCode != PoolAdmissionDefaultQueueUnavailable {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestEvaluatePoolAdmissionAllowsActivePoolWhenRulesPass(t *testing.T) {
	result := EvaluatePoolAdmission(PoolAdmissionInput{
		Pool: PoolAdmissionPool{
			ID: "cpool_gpu", Name: "GPU Pool", Status: "active", Schedulable: true,
			AllowedTaskTypes: []string{"llm_batch"},
			DefaultQueueID:   "cqueue_default",
		},
		TaskType:           "llm_batch",
		DefaultQueueExists: true,
		Now:                mustParseAdmissionTime(t, "2026-06-08T21:00:00+08:00"),
	})
	if !result.Allowed || result.ReasonCode != "" || result.DefaultQueueID != "cqueue_default" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func mustParseAdmissionTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("parse time: %v", err)
	}
	return parsed
}
