package compute

import "testing"

func TestComputeTaskTemplateResponseFromRecord(t *testing.T) {
	item := ComputeTaskTemplateResponseFromRecord(ComputeTaskTemplateRecord{
		ID:                       "tmpl_1",
		Name:                     "LLM Batch",
		Type:                     "llm_batch",
		Version:                  "1.0.0",
		Description:              "batch task",
		DefaultImage:             "image:latest",
		ParametersSchemaJSON:     `[{"key":"prompt"}]`,
		DefaultValuesJSON:        `{"temperature":0.7}`,
		ResourceRequirementsJSON: `{"gpu_count":1}`,
		Enabled:                  true,
		CreatedAt:                1000,
		UpdatedAt:                2000,
	})

	if item["id"] != "tmpl_1" || item["type"] != "llm_batch" || item["enabled"] != true {
		t.Fatalf("unexpected template response identity: %+v", item)
	}
	if got := item["default_values"].(map[string]any)["temperature"]; got != float64(0.7) {
		t.Fatalf("unexpected default values: %+v", item["default_values"])
	}
	if got := item["resource_requirements"].(map[string]any)["gpu_count"]; got != float64(1) {
		t.Fatalf("unexpected resource requirements: %+v", item["resource_requirements"])
	}
}

func TestReservationResponseFromRecord(t *testing.T) {
	releasedAt := int64(2000)
	item := ReservationResponseFromRecord(ReservationRecord{
		ID:          "res_1",
		TaskID:      "task_1",
		RunID:       "run_1",
		NodeID:      "node_1",
		Status:      "active",
		CPUMilli:    1000,
		MemoryBytes: 2048,
		GPUCount:    1,
		NPUCount:    0,
		Reason:      "scheduled",
		ReservedAt:  1500,
		ReleasedAt:  &releasedAt,
		CreatedAt:   1400,
		UpdatedAt:   1600,
	})

	if item["id"] != "res_1" || item["task_id"] != "task_1" || item["gpu_count"] != int64(1) {
		t.Fatalf("unexpected reservation response identity: %+v", item)
	}
	if item["run_id"] != "run_1" || item["reason"] != "scheduled" {
		t.Fatalf("unexpected nullable values: %+v", item)
	}
	if item["released_at"] == nil {
		t.Fatalf("expected released_at to be present: %+v", item)
	}
}
