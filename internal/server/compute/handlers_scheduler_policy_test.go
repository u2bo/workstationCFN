package compute

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"workstation-cfn/internal/server/httpapi"
)

func TestSchedulerPolicyHandlersHandlePolicyReturnsConfiguredPolicy(t *testing.T) {
	handlers := SchedulerPolicyHandlers{
		LoadPolicy: func(context.Context) (SchedulerPolicy, error) {
			return SchedulerPolicy{
				MaxActiveTasks:                4,
				MaxActiveTasksPerNode:         2,
				QueuedTimeoutSeconds:          0,
				SchedulingTimeoutSeconds:      600,
				RunningTimeoutSeconds:         0,
				OrphanReservationGraceSeconds: 120,
				ManualNodeSelectionEnabled:    true,
				ManualNodeUnavailablePolicy:   ManualNodeUnavailablePolicyKeepWaiting,
			}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/compute-scheduler/policy", nil)
	rec := httptest.NewRecorder()
	handlers.HandlePolicy(rec, req, true, false, "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := payload["data"].(map[string]any)
	effective := data["effective_policy"].(map[string]any)
	defaults := data["defaults"].(map[string]any)
	if effective["max_active_tasks"] != float64(4) || effective["scheduling_timeout_seconds"] != float64(600) {
		t.Fatalf("unexpected effective policy: %#v", effective)
	}
	if defaults["manual_node_unavailable_policy"] != ManualNodeUnavailablePolicyKeepWaiting {
		t.Fatalf("unexpected defaults: %#v", defaults)
	}
}

func TestSchedulerPolicyHandlersHandlePolicyRejectsUpdateWithoutPermission(t *testing.T) {
	handlers := SchedulerPolicyHandlers{}

	req := httptest.NewRequest(http.MethodPut, "/api/v1/compute-scheduler/policy", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	handlers.HandlePolicy(rec, req, true, false, "")

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestSchedulerPolicyHandlersHandlePolicyDecodesCompletePayload(t *testing.T) {
	var (
		gotActorID string
		gotPolicy  SchedulerPolicy
	)
	handlers := SchedulerPolicyHandlers{
		LoadPolicy: func(context.Context) (SchedulerPolicy, error) {
			return DefaultSchedulerPolicy(), nil
		},
		SavePolicy: func(_ context.Context, policy SchedulerPolicy, actorID string) error {
			gotActorID = actorID
			gotPolicy = policy
			return nil
		},
	}

	body := strings.NewReader(`{"max_active_tasks":1,"max_active_tasks_per_node":1,"queued_timeout_seconds":0,"scheduling_timeout_seconds":600,"running_timeout_seconds":0,"orphan_reservation_grace_seconds":120,"manual_node_selection_enabled":true,"manual_node_unavailable_policy":"keep_waiting"}`)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/compute-scheduler/policy", body)
	rec := httptest.NewRecorder()
	handlers.HandlePolicy(rec, req, true, true, "usr_1")

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if gotActorID != "usr_1" {
		t.Fatalf("unexpected actor id: %q", gotActorID)
	}
	if gotPolicy.MaxActiveTasks != 1 || gotPolicy.OrphanReservationGraceSeconds != 120 || gotPolicy.ManualNodeUnavailablePolicy != ManualNodeUnavailablePolicyKeepWaiting {
		t.Fatalf("unexpected policy decode: %+v", gotPolicy)
	}
}

func TestSchedulerPolicyHandlersHandlePolicyRejectsPartialOrUnknownPayload(t *testing.T) {
	handlers := SchedulerPolicyHandlers{
		SavePolicy: func(context.Context, SchedulerPolicy, string) error { return nil },
	}

	tests := []string{
		`{"max_active_tasks_per_node":1,"queued_timeout_seconds":0,"scheduling_timeout_seconds":600,"running_timeout_seconds":0,"orphan_reservation_grace_seconds":120,"manual_node_selection_enabled":true,"manual_node_unavailable_policy":"keep_waiting"}`,
		`{"max_active_tasks":1,"max_active_tasks_per_node":1,"queued_timeout_seconds":0,"scheduling_timeout_seconds":600,"running_timeout_seconds":0,"orphan_reservation_grace_seconds":120,"manual_node_selection_enabled":true,"manual_node_unavailable_policy":"keep_waiting","unknown_field":true}`,
	}
	for _, raw := range tests {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/compute-scheduler/policy", strings.NewReader(raw))
		rec := httptest.NewRecorder()
		handlers.HandlePolicy(rec, req, true, true, "usr_1")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("payload=%s status=%d body=%s", raw, rec.Code, rec.Body.String())
		}
	}
}

func TestSchedulerPolicyHandlersHandlePolicyRejectsTrailingJSON(t *testing.T) {
	handlers := SchedulerPolicyHandlers{
		SavePolicy: func(context.Context, SchedulerPolicy, string) error { return nil },
	}

	req := httptest.NewRequest(http.MethodPut, "/api/v1/compute-scheduler/policy", strings.NewReader(`{"max_active_tasks":1} {}`))
	rec := httptest.NewRecorder()
	handlers.HandlePolicy(rec, req, true, true, "usr_1")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestSchedulerPolicyHandlersHandlePolicyMapsValidationError(t *testing.T) {
	handlers := SchedulerPolicyHandlers{
		SavePolicy: func(context.Context, SchedulerPolicy, string) error {
			return PolicyValidationError{Message: "unsupported manual node unavailable policy"}
		},
	}

	body := strings.NewReader(`{"max_active_tasks":1,"max_active_tasks_per_node":1,"queued_timeout_seconds":0,"scheduling_timeout_seconds":600,"running_timeout_seconds":0,"orphan_reservation_grace_seconds":120,"manual_node_selection_enabled":true,"manual_node_unavailable_policy":"keep_waiting"}`)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/compute-scheduler/policy", body)
	rec := httptest.NewRecorder()
	handlers.HandlePolicy(rec, req, true, true, "usr_1")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}

	var payload httpapi.Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal error response: %v", err)
	}
	if payload.Error == nil || payload.Error.Code != "VALIDATION_ERROR" {
		t.Fatalf("unexpected error payload: %+v", payload.Error)
	}
}
