package compute

import "testing"

func TestValidateQueueRequestAppliesDefaultsAndTrimsFields(t *testing.T) {
	got, err := ValidateQueueRequest(QueueRequest{Name: "  main queue  ", Description: "  desc  "}, nil)
	if err != nil {
		t.Fatalf("ValidateQueueRequest() unexpected error: %v", err)
	}
	if got.Name != "main queue" || got.Description != "desc" || got.Status != "active" || got.Priority != 50 {
		t.Fatalf("ValidateQueueRequest()=%+v", got)
	}
}

func TestValidateQueueRequestInheritsCurrentValuesForPatch(t *testing.T) {
	current := &QueueRequest{
		Name:           "current",
		Description:    "old",
		Status:         "paused",
		Priority:       8,
		MaxActiveTasks: 3,
		ComputePoolID:  "pool_1",
	}
	got, err := ValidateQueueRequest(QueueRequest{Description: " new "}, current)
	if err != nil {
		t.Fatalf("ValidateQueueRequest() unexpected error: %v", err)
	}
	if got.Name != "current" || got.Description != "new" || got.Status != "paused" || got.Priority != 8 || got.MaxActiveTasks != 3 || got.ComputePoolID != "pool_1" {
		t.Fatalf("ValidateQueueRequest()=%+v", got)
	}
}

func TestValidateQueueRequestRejectsInvalidValues(t *testing.T) {
	cases := []struct {
		name    string
		req     QueueRequest
		message string
	}{
		{name: "short name", req: QueueRequest{Name: "a", Status: "active", Priority: 50}, message: "compute queue name must be 2-64 characters"},
		{name: "bad status", req: QueueRequest{Name: "queue", Status: "stopped", Priority: 50}, message: "invalid compute queue status"},
		{name: "bad priority", req: QueueRequest{Name: "queue", Status: "active", Priority: 101}, message: "priority must be between 1 and 100"},
		{name: "negative max", req: QueueRequest{Name: "queue", Status: "active", Priority: 50, MaxActiveTasks: -1}, message: "max_active_tasks cannot be negative"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ValidateQueueRequest(tt.req, nil)
			if err == nil || err.Error() != tt.message {
				t.Fatalf("ValidateQueueRequest() error=%v, want %q", err, tt.message)
			}
		})
	}
}

func TestValidatePoolRequestAppliesDefaultsAndLabels(t *testing.T) {
	got, err := ValidatePoolRequest(PoolRequest{Name: "  gpu pool  ", Labels: nil}, nil)
	if err != nil {
		t.Fatalf("ValidatePoolRequest() unexpected error: %v", err)
	}
	if got.Name != "gpu pool" || got.PoolType != "mixed" || got.Status != "active" || got.Labels == nil {
		t.Fatalf("ValidatePoolRequest()=%+v", got)
	}
}

func TestValidatePoolRequestInheritsCurrentValuesForPatch(t *testing.T) {
	limit := int64(4)
	current := &PoolRequest{
		Name:           "current",
		Description:    "old",
		PoolType:       "gpu",
		Status:         "maintenance",
		MaxActiveTasks: &limit,
		Labels:         map[string]any{"site": "lab"},
	}
	got, err := ValidatePoolRequest(PoolRequest{Description: " new "}, current)
	if err != nil {
		t.Fatalf("ValidatePoolRequest() unexpected error: %v", err)
	}
	if got.Name != "current" || got.Description != "new" || got.PoolType != "gpu" || got.Status != "maintenance" || got.MaxActiveTasks == nil || *got.MaxActiveTasks != 4 || got.Labels["site"] != "lab" {
		t.Fatalf("ValidatePoolRequest()=%+v", got)
	}
}

func TestValidatePoolRequestRejectsInvalidValues(t *testing.T) {
	zero := int64(0)
	cases := []struct {
		name    string
		req     PoolRequest
		message string
	}{
		{name: "short name", req: PoolRequest{Name: "a", PoolType: "mixed", Status: "active"}, message: "compute pool name must be 2-64 characters"},
		{name: "bad type", req: PoolRequest{Name: "pool", PoolType: "fpga", Status: "active"}, message: "invalid compute pool type"},
		{name: "bad status", req: PoolRequest{Name: "pool", PoolType: "mixed", Status: "paused"}, message: "invalid compute pool status"},
		{name: "nonpositive max", req: PoolRequest{Name: "pool", PoolType: "mixed", Status: "active", MaxActiveTasks: &zero}, message: "max_active_tasks must be greater than 0"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ValidatePoolRequest(tt.req, nil)
			if err == nil || err.Error() != tt.message {
				t.Fatalf("ValidatePoolRequest() error=%v, want %q", err, tt.message)
			}
		})
	}
}

func TestValidatePoolRequestNormalizesAdmissionFields(t *testing.T) {
	endsAt := "2026-06-08T22:00:00+08:00"
	startsAt := "2026-06-08T20:00:00+08:00"
	got, err := ValidatePoolRequest(PoolRequest{
		Name:                "GPU Pool",
		PoolType:            "GPU",
		Status:              "active",
		Schedulable:         boolPtrForRequest(false),
		MaintenanceEnabled:  true,
		MaintenanceStartsAt: startsAt,
		MaintenanceEndsAt:   endsAt,
		AllowedTaskTypes:    []string{" LLM_BATCH ", "ocr_batch", "llm_batch"},
		DefaultQueueID:      " cqueue_default ",
		ResourceMapping:     map[string]any{"gpu_runtime_resource_name": "nvidia.com/gpu"},
	}, nil)
	if err != nil {
		t.Fatalf("ValidatePoolRequest() unexpected error: %v", err)
	}
	if got.PoolType != "gpu" || got.Schedulable == nil || *got.Schedulable {
		t.Fatalf("unexpected normalized request: %+v", got)
	}
	if got.AllowedTaskTypes[0] != "llm_batch" || got.AllowedTaskTypes[1] != "ocr_batch" || len(got.AllowedTaskTypes) != 2 {
		t.Fatalf("allowed task types not normalized: %+v", got.AllowedTaskTypes)
	}
	if got.DefaultQueueID != "cqueue_default" || got.ResourceMapping["gpu_runtime_resource_name"] != "nvidia.com/gpu" {
		t.Fatalf("admission fields not normalized: %+v", got)
	}
}

func TestValidatePoolRequestDefaultsAdmissionFields(t *testing.T) {
	got, err := ValidatePoolRequest(PoolRequest{Name: "CPU Pool"}, nil)
	if err != nil {
		t.Fatalf("ValidatePoolRequest() unexpected error: %v", err)
	}
	if got.Schedulable == nil || !*got.Schedulable {
		t.Fatalf("schedulable should default to true: %+v", got)
	}
	if got.AdmissionRules == nil || got.ResourceMapping == nil || len(got.AllowedTaskTypes) != 0 {
		t.Fatalf("admission maps should default without hidden nils: %+v", got)
	}
}

func TestValidatePoolRequestRejectsInvalidMaintenanceWindow(t *testing.T) {
	_, err := ValidatePoolRequest(PoolRequest{
		Name:                "GPU Pool",
		PoolType:            "gpu",
		Status:              "active",
		MaintenanceEnabled:  true,
		MaintenanceStartsAt: "2026-06-08T22:00:00+08:00",
		MaintenanceEndsAt:   "2026-06-08T20:00:00+08:00",
	}, nil)
	if err == nil {
		t.Fatal("expected invalid maintenance window")
	}
}

func TestNormalizeQuotaRequestAppliesDefaultsAndTrimsFields(t *testing.T) {
	limit := int64(1)
	got := NormalizeQuotaRequest(QuotaRequest{
		Name:           "  quota  ",
		Description:    "  desc  ",
		SubjectID:      " user_1 ",
		ScopeType:      " GLOBAL ",
		QueueID:        " queue_1 ",
		PoolID:         " pool_1 ",
		MaxActiveTasks: &limit,
	})
	if got.Name != "quota" || got.Description != "desc" || got.SubjectType != "user" || got.SubjectID != "user_1" || got.ScopeType != "global" || got.Status != "active" {
		t.Fatalf("NormalizeQuotaRequest()=%+v", got)
	}
}

func TestValidateQuotaRequestBasicsRejectsNameSubjectAndMissingSubject(t *testing.T) {
	cases := []struct {
		name    string
		req     QuotaRequest
		message string
	}{
		{name: "short name", req: QuotaRequest{Name: "a", SubjectType: "user", SubjectID: "u1"}, message: "quota policy name must be 2-64 characters"},
		{name: "subject type", req: QuotaRequest{Name: "quota", SubjectType: "team", SubjectID: "u1"}, message: "subject_type must be user"},
		{name: "subject id", req: QuotaRequest{Name: "quota", SubjectType: "user"}, message: "subject_id is required"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateQuotaRequestBasics(tt.req)
			if err == nil || err.Error() != tt.message {
				t.Fatalf("ValidateQuotaRequestBasics() error=%v, want %q", err, tt.message)
			}
		})
	}
}

func TestValidateQuotaRequestScopeNormalizesScopeSpecificIDs(t *testing.T) {
	global, err := ValidateQuotaRequestScope(QuotaRequest{Name: "quota", ScopeType: "global", QueueID: "queue_1", PoolID: "pool_1"})
	if err != nil {
		t.Fatalf("global scope unexpected error: %v", err)
	}
	if global.QueueID != "" || global.PoolID != "" {
		t.Fatalf("global scope should clear ids: %+v", global)
	}

	queue, err := ValidateQuotaRequestScope(QuotaRequest{Name: "quota", ScopeType: "queue", QueueID: "queue_1", PoolID: "pool_1"})
	if err != nil {
		t.Fatalf("queue scope unexpected error: %v", err)
	}
	if queue.QueueID != "queue_1" || queue.PoolID != "" {
		t.Fatalf("queue scope should keep queue id only: %+v", queue)
	}

	pool, err := ValidateQuotaRequestScope(QuotaRequest{Name: "quota", ScopeType: "pool", QueueID: "queue_1", PoolID: "pool_1"})
	if err != nil {
		t.Fatalf("pool scope unexpected error: %v", err)
	}
	if pool.QueueID != "" || pool.PoolID != "pool_1" {
		t.Fatalf("pool scope should keep pool id only: %+v", pool)
	}
}

func TestValidateQuotaRequestScopeRejectsInvalidScopes(t *testing.T) {
	cases := []struct {
		name    string
		req     QuotaRequest
		message string
	}{
		{name: "unknown", req: QuotaRequest{ScopeType: "project"}, message: "invalid quota scope"},
		{name: "queue id", req: QuotaRequest{ScopeType: "queue"}, message: "queue_id is required for queue quota"},
		{name: "pool id", req: QuotaRequest{ScopeType: "pool"}, message: "pool_id is required for pool quota"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ValidateQuotaRequestScope(tt.req)
			if err == nil || err.Error() != tt.message {
				t.Fatalf("ValidateQuotaRequestScope() error=%v, want %q", err, tt.message)
			}
			if validationErr, ok := err.(RequestValidationError); !ok || validationErr.Code != "QUOTA_POLICY_INVALID_SCOPE" {
				t.Fatalf("scope error should carry QUOTA_POLICY_INVALID_SCOPE, got %#v", err)
			}
		})
	}
}

func TestValidateQuotaRequestLimitsRejectsInvalidStatusAndLimits(t *testing.T) {
	negative := int64(-1)
	cases := []struct {
		name    string
		req     QuotaRequest
		message string
	}{
		{name: "status", req: QuotaRequest{Status: "archived", MaxActiveTasks: int64PtrForRequest(1)}, message: "invalid quota policy status"},
		{name: "negative", req: QuotaRequest{Status: "active", MaxActiveTasks: &negative}, message: "quota limits cannot be negative"},
		{name: "missing limits", req: QuotaRequest{Status: "active"}, message: "at least one quota limit is required"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateQuotaRequestLimits(tt.req)
			if err == nil || err.Error() != tt.message {
				t.Fatalf("ValidateQuotaRequestLimits() error=%v, want %q", err, tt.message)
			}
		})
	}
}

func TestValidateQuotaRequestLimitsAllowsZeroLimits(t *testing.T) {
	zero := int64(0)
	if err := ValidateQuotaRequestLimits(QuotaRequest{Status: "active", MaxActiveTasks: &zero}); err != nil {
		t.Fatalf("zero limit should be valid: %v", err)
	}
}

func TestMergeQuotaRequestInheritsBlankFieldsAndMissingLimits(t *testing.T) {
	active := int64(2)
	gpu := int64(1)
	current := QuotaRequest{
		Name:           "current",
		Description:    "old",
		SubjectType:    "user",
		SubjectID:      "user_1",
		ScopeType:      "queue",
		QueueID:        "queue_1",
		PoolID:         "pool_1",
		Status:         "active",
		MaxActiveTasks: &active,
		MaxGPUCount:    &gpu,
	}
	queued := int64(3)
	got := MergeQuotaRequest(current, QuotaRequest{
		Description:    " new ",
		MaxQueuedTasks: &queued,
	})
	if got.Name != "current" ||
		got.Description != " new " ||
		got.SubjectType != "user" ||
		got.SubjectID != "user_1" ||
		got.ScopeType != "queue" ||
		got.QueueID != "queue_1" ||
		got.PoolID != "pool_1" ||
		got.Status != "active" ||
		got.MaxActiveTasks == nil ||
		*got.MaxActiveTasks != 2 ||
		got.MaxQueuedTasks == nil ||
		*got.MaxQueuedTasks != 3 ||
		got.MaxGPUCount == nil ||
		*got.MaxGPUCount != 1 {
		t.Fatalf("MergeQuotaRequest()=%+v", got)
	}
}

func int64PtrForRequest(value int64) *int64 {
	return &value
}

func boolPtrForRequest(value bool) *bool {
	return &value
}
