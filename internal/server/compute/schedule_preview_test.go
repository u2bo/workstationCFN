package compute

import (
	"context"
	"testing"
)

func TestSchedulePreviewPlannerAppliesAcceleratorAndResourceChecks(t *testing.T) {
	acceleratorChecks := 0
	resourceChecks := 0
	planner := NewSchedulePreviewPlanner(SchedulePreviewPlannerConfig{
		LoadNodeRows: func(context.Context) ([]ComputePoolNodeRecord, error) {
			return []ComputePoolNodeRecord{
				{ID: "node_cpu", Name: "cpu-1", NodeType: "cpu"},
				{ID: "node_gpu", Name: "gpu-1", NodeType: "gpu"},
			}, nil
		},
		BuildCandidate: func(_ context.Context, row ComputePoolNodeRecord) (SchedulePreviewCandidate, error) {
			return SchedulePreviewCandidate{
				ID:              row.ID,
				Name:            row.Name,
				NodeType:        row.NodeType,
				NodeRole:        "worker",
				Status:          "online",
				SchedulingState: "active",
				K8sReady:        true,
				SchedulerStatus: map[string]any{"status": "ready"},
				SchedulerReady:  true,
			}, nil
		},
		NodeHasAccelerator: func(_ context.Context, nodeID, deviceType string) (bool, error) {
			acceleratorChecks++
			if nodeID == "node_cpu" && deviceType == "gpu" {
				return false, nil
			}
			return true, nil
		},
		ReservationAvailability: func(_ context.Context, nodeID string, req ResourceRequest) (bool, map[string]any, error) {
			resourceChecks++
			if nodeID == "node_gpu" {
				return false, map[string]any{
					"request":  map[string]any{"gpu_count": req.GPUCount},
					"capacity": map[string]any{"gpu_count": int64(1)},
					"reserved": map[string]any{"gpu_count": int64(1)},
					"reason":   "insufficient gpu",
				}, nil
			}
			return true, map[string]any{"reason": "available"}, nil
		},
	})

	preview, err := planner.Preview(context.Background(), SchedulePreviewPlannerInput{
		SchedulingMode: "auto",
		Template: ComputeTaskTemplateRecord{
			ID:                   "tmpl_1",
			ParametersSchemaJSON: `[]`,
			Enabled:              true,
		},
		Parameters:      map[string]any{},
		ResourceRequest: map[string]any{"device_type": "gpu"},
	})
	if err != nil {
		t.Fatalf("planner preview: %v", err)
	}
	if acceleratorChecks != 1 {
		t.Fatalf("expected accelerator check only for feasible non-gpu candidate, got %d", acceleratorChecks)
	}
	if resourceChecks != 1 {
		t.Fatalf("expected resource availability only for surviving candidate, got %d", resourceChecks)
	}
	first := preview.Candidates[0]
	if first["reason"] != "required accelerator not found" {
		t.Fatalf("expected first candidate to fail on accelerator check, got %+v", first)
	}
	second := preview.Candidates[1]
	if second["resource_available"] != false || second["resource_reason"] != "insufficient gpu" {
		t.Fatalf("expected second candidate resource diagnostics, got %+v", second)
	}
}

func TestSchedulePreviewPlannerMarksRequestedNodeMissing(t *testing.T) {
	planner := NewSchedulePreviewPlanner(SchedulePreviewPlannerConfig{
		LoadNodeRows: func(context.Context) ([]ComputePoolNodeRecord, error) {
			return []ComputePoolNodeRecord{
				{ID: "node_1", Name: "worker-1", NodeType: "gpu"},
			}, nil
		},
		BuildCandidate: func(_ context.Context, row ComputePoolNodeRecord) (SchedulePreviewCandidate, error) {
			return SchedulePreviewCandidate{
				ID:              row.ID,
				Name:            row.Name,
				NodeType:        row.NodeType,
				NodeRole:        "worker",
				Status:          "online",
				SchedulingState: "active",
				K8sReady:        true,
				SchedulerStatus: map[string]any{"status": "ready"},
				SchedulerReady:  true,
			}, nil
		},
		RequestedNodeExists: func(context.Context, string) (bool, error) {
			return false, nil
		},
	})

	preview, err := planner.Preview(context.Background(), SchedulePreviewPlannerInput{
		SchedulingMode: "node",
		NodeID:         "missing-node",
		Template: ComputeTaskTemplateRecord{
			ID:                   "tmpl_1",
			ParametersSchemaJSON: `[]`,
			Enabled:              true,
		},
		Parameters:      map[string]any{},
		ResourceRequest: map[string]any{"device_type": "cpu"},
	})
	if err != nil {
		t.Fatalf("planner preview: %v", err)
	}
	if preview.Feasible {
		t.Fatalf("expected infeasible preview for missing requested node, got %+v", preview)
	}
	if preview.Reason != "requested node not found" {
		t.Fatalf("unexpected preview reason: %+v", preview)
	}
}

func TestSchedulePreviewPlannerAppliesPoolAdmission(t *testing.T) {
	admission := PoolAdmissionResult{Allowed: false, ReasonCode: PoolAdmissionNotSchedulable, Message: "算力池已关闭调度"}
	planner := NewSchedulePreviewPlanner(SchedulePreviewPlannerConfig{
		LoadNodeRows: func(context.Context) ([]ComputePoolNodeRecord, error) {
			return []ComputePoolNodeRecord{{ID: "node_1", Name: "worker-1", NodeType: "gpu"}}, nil
		},
		BuildCandidate: func(_ context.Context, row ComputePoolNodeRecord) (SchedulePreviewCandidate, error) {
			return SchedulePreviewCandidate{
				ID:              row.ID,
				Name:            row.Name,
				NodeType:        row.NodeType,
				NodeRole:        "worker",
				Status:          "online",
				SchedulingState: "active",
				K8sReady:        true,
				SchedulerStatus: map[string]any{"status": "ready"},
				SchedulerReady:  true,
			}, nil
		},
		ResolvePool: func(context.Context, string) (map[string]any, []string, error) {
			return map[string]any{"id": "pool_1", "name": "Pool 1"}, []string{"node_1"}, nil
		},
		PoolAdmission: func(context.Context, string, string) (PoolAdmissionResult, error) {
			return admission, nil
		},
	})

	preview, err := planner.Preview(context.Background(), SchedulePreviewPlannerInput{
		SchedulingMode: "pool",
		PoolID:         "pool_1",
		Template:       ComputeTaskTemplateRecord{ID: "tmpl_1", Type: "llm_batch", Enabled: true},
		Parameters:     map[string]any{},
	})
	if err != nil {
		t.Fatalf("planner preview: %v", err)
	}
	if preview.Feasible || preview.PoolAdmission == nil || preview.PoolAdmission.ReasonCode != PoolAdmissionNotSchedulable {
		t.Fatalf("expected pool admission to block planner preview, got %+v", preview)
	}
}

func TestBuildSchedulePreviewSelectsFirstFeasibleCandidateAndBuildsChecks(t *testing.T) {
	preview := BuildSchedulePreview(SchedulePreviewRequest{
		TemplateEnabled:       true,
		RequiredParamsPresent: true,
	}, []SchedulePreviewCandidate{
		{
			ID:              "node_1",
			Name:            "worker-1",
			NodeType:        "gpu",
			NodeRole:        "worker",
			Status:          "online",
			SchedulingState: "active",
			K8sReady:        true,
			SchedulerStatus: map[string]any{"status": "ready"},
			PoolID:          "pool_a",
			PoolName:        "Pool A",
			SchedulerReady:  true,
		},
		{
			ID:              "node_2",
			Name:            "worker-2",
			NodeType:        "gpu",
			NodeRole:        "worker",
			Status:          "offline",
			SchedulingState: "active",
			K8sReady:        false,
			SchedulerStatus: map[string]any{"status": "not_ready"},
			SchedulerReady:  false,
		},
	})
	if !preview.Feasible {
		t.Fatalf("expected preview to be feasible, got %+v", preview)
	}
	if preview.Reason != "matched selected node" {
		t.Fatalf("unexpected preview reason: %+v", preview)
	}
	if preview.SelectedNode["id"] != "node_1" || preview.SelectedNode["pool_name"] != "Pool A" {
		t.Fatalf("unexpected selected node: %+v", preview.SelectedNode)
	}
	if len(preview.Candidates) != 2 {
		t.Fatalf("expected 2 candidates, got %+v", preview.Candidates)
	}
	second := preview.Candidates[1]
	if second["feasible"] != false || second["reason"] != "node is not online" {
		t.Fatalf("unexpected second candidate: %+v", second)
	}
	if len(preview.Checks) != 3 {
		t.Fatalf("expected 3 checks, got %+v", preview.Checks)
	}
}

func TestBuildSchedulePreviewReturnsRequestedNodeNotFoundWhenNoCandidateMatches(t *testing.T) {
	preview := BuildSchedulePreview(SchedulePreviewRequest{
		NodeID:                "missing-node",
		RequestedNodeExists:   false,
		TemplateEnabled:       true,
		RequiredParamsPresent: true,
	}, []SchedulePreviewCandidate{
		{
			ID:              "node_1",
			Name:            "worker-1",
			NodeType:        "cpu",
			NodeRole:        "worker",
			Status:          "online",
			SchedulingState: "active",
			K8sReady:        true,
			SchedulerStatus: map[string]any{"status": "ready"},
			SchedulerReady:  true,
		},
	})
	if preview.Feasible {
		t.Fatalf("expected preview to be infeasible, got %+v", preview)
	}
	if preview.Reason != "requested node not found" {
		t.Fatalf("unexpected preview reason: %+v", preview)
	}
	if len(preview.Checks) != 1 || preview.Checks[0]["message"] != "node not found" {
		t.Fatalf("unexpected preview checks: %+v", preview.Checks)
	}
}

func TestBuildSchedulePreviewPreservesResourceDiagnosticsWithoutChangingFeasibility(t *testing.T) {
	preview := BuildSchedulePreview(SchedulePreviewRequest{
		TemplateEnabled:       true,
		RequiredParamsPresent: true,
	}, []SchedulePreviewCandidate{
		{
			ID:                "node_1",
			Name:              "worker-1",
			NodeType:          "gpu",
			NodeRole:          "worker",
			Status:            "online",
			SchedulingState:   "active",
			K8sReady:          true,
			SchedulerStatus:   map[string]any{"status": "ready"},
			SchedulerReady:    true,
			ResourceAvailable: false,
			ResourceCheck: map[string]any{
				"request":  map[string]any{"gpu_count": 1},
				"capacity": map[string]any{"gpu_count": 1},
				"reserved": map[string]any{"gpu_count": 1},
				"reason":   "insufficient gpu",
			},
		},
	})
	if !preview.Feasible {
		t.Fatalf("expected preview to preserve current feasible behavior, got %+v", preview)
	}
	candidate := preview.Candidates[0]
	if candidate["resource_available"] != false || candidate["resource_blocked_by"] != "INSUFFICIENT_RESOURCES" {
		t.Fatalf("unexpected resource diagnostics: %+v", candidate)
	}
}

func TestBuildSchedulePreviewPoolAndControlPlaneReasonsFollowPriority(t *testing.T) {
	preview := BuildSchedulePreview(SchedulePreviewRequest{
		SchedulingMode:        "pool",
		TemplateEnabled:       true,
		RequiredParamsPresent: true,
	}, []SchedulePreviewCandidate{
		{
			ID:              "node_1",
			Name:            "cp-1",
			NodeType:        "gpu",
			NodeRole:        "control-plane",
			Status:          "online",
			SchedulingState: "active",
			K8sReady:        true,
			SchedulerStatus: map[string]any{"status": "ready"},
			InTargetPool:    false,
			IsControlPlane:  true,
			SchedulerReady:  true,
		},
	})
	candidate := preview.Candidates[0]
	if candidate["reason"] != "not in target compute pool" {
		t.Fatalf("expected pool membership reason to win first, got %+v", candidate)
	}
}

func TestBuildSchedulePreviewBlocksWhenPoolAdmissionFails(t *testing.T) {
	admission := PoolAdmissionResult{Allowed: false, ReasonCode: PoolAdmissionNotSchedulable, Message: "算力池已关闭调度"}
	preview := BuildSchedulePreview(SchedulePreviewRequest{
		SchedulingMode:        "pool",
		TemplateEnabled:       true,
		RequiredParamsPresent: true,
		PoolAdmission:         &admission,
	}, []SchedulePreviewCandidate{
		{
			ID:              "node_1",
			Name:            "worker-1",
			NodeType:        "gpu",
			NodeRole:        "worker",
			Status:          "online",
			SchedulingState: "active",
			K8sReady:        true,
			SchedulerStatus: map[string]any{"status": "ready"},
			InTargetPool:    true,
			SchedulerReady:  true,
		},
	})
	if preview.Feasible || preview.Reason != PoolAdmissionNotSchedulable {
		t.Fatalf("expected pool admission to block preview, got %+v", preview)
	}
	if preview.PoolAdmission == nil || preview.PoolAdmission.ReasonCode != PoolAdmissionNotSchedulable {
		t.Fatalf("expected pool admission details, got %+v", preview)
	}
	if len(preview.Checks) == 0 || preview.Checks[0]["key"] != "pool.admission" || preview.Checks[0]["status"] != "failing" {
		t.Fatalf("expected pool admission failing check, got %+v", preview.Checks)
	}
}

func TestDeriveSchedulePreviewRuntime(t *testing.T) {
	runtime := DeriveSchedulePreviewRuntime("control-plane", true, map[string]any{"status": "ready"})
	if !runtime.IsControlPlane {
		t.Fatal("expected control-plane role to be marked as control-plane")
	}
	if !runtime.SchedulerReady {
		t.Fatal("expected ready scheduler status to be schedulable")
	}

	runtime = DeriveSchedulePreviewRuntime("worker", true, map[string]any{"status": "not_ready"})
	if runtime.IsControlPlane {
		t.Fatal("did not expect worker role to be marked as control-plane")
	}
	if runtime.SchedulerReady {
		t.Fatal("expected explicit not_ready scheduler status to override k8s ready")
	}
}
