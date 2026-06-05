package main

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"
)

func TestSchedulerPolicyDefaultsWhenNoSettingExists(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	policy, err := app.loadComputeSchedulerPolicy(contextBackground())
	if err != nil {
		t.Fatalf("load policy: %v", err)
	}
	if policy.MaxActiveTasks != 3 || policy.MaxActiveTasksPerNode != 1 || policy.SchedulingTimeoutSeconds != 900 || policy.OrphanReservationGraceSeconds != 300 {
		t.Fatalf("unexpected default policy: %+v", policy)
	}
}

func TestSchedulerPolicyInvalidJSONReturnsErrorWithoutDefaultPolicy(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	if _, err := app.sqlDB.Exec(
		`INSERT INTO platform_settings (key, value_json, updated_by, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		computeSchedulerPolicySettingKey,
		"{",
		nil,
		1,
		1,
	); err != nil {
		t.Fatalf("insert invalid platform setting: %v", err)
	}

	policy, err := app.loadComputeSchedulerPolicy(contextBackground())
	if err == nil {
		t.Fatal("expected invalid json to return error")
	}
	if policy.MaxActiveTasks != 0 {
		t.Fatalf("expected zero-value policy on invalid json, got %+v", policy)
	}
}

func TestSchedulerPolicyPersistedInvalidValuesReturnErrorWithoutDefaultPolicy(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	if _, err := app.sqlDB.Exec(
		`INSERT INTO platform_settings (key, value_json, updated_by, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		computeSchedulerPolicySettingKey,
		`{"max_active_tasks":3,"max_active_tasks_per_node":1,"queued_timeout_seconds":0,"scheduling_timeout_seconds":0,"running_timeout_seconds":0,"orphan_reservation_grace_seconds":300,"manual_node_selection_enabled":true,"manual_node_unavailable_policy":"keep_waiting"}`,
		nil,
		1,
		1,
	); err != nil {
		t.Fatalf("insert invalid platform setting: %v", err)
	}

	policy, err := app.loadComputeSchedulerPolicy(contextBackground())
	if err == nil {
		t.Fatal("expected invalid persisted policy to return error")
	}
	if policy.MaxActiveTasks != 0 {
		t.Fatalf("expected zero-value policy on invalid persisted values, got %+v", policy)
	}
}

func TestSchedulerPolicyPersistedEmptyManualPolicyReturnsError(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	if _, err := app.sqlDB.Exec(
		`INSERT INTO platform_settings (key, value_json, updated_by, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		computeSchedulerPolicySettingKey,
		`{"max_active_tasks":3,"max_active_tasks_per_node":1,"queued_timeout_seconds":0,"scheduling_timeout_seconds":900,"running_timeout_seconds":0,"orphan_reservation_grace_seconds":300,"manual_node_selection_enabled":true,"manual_node_unavailable_policy":""}`,
		nil,
		1,
		1,
	); err != nil {
		t.Fatalf("insert invalid platform setting: %v", err)
	}

	policy, err := app.loadComputeSchedulerPolicy(contextBackground())
	if err == nil {
		t.Fatal("expected empty manual node unavailable policy to return error")
	}
	if policy.MaxActiveTasks != 0 {
		t.Fatalf("expected zero-value policy on invalid manual node unavailable policy, got %+v", policy)
	}
}

func TestSchedulerPolicyPartialPersistedJSONInheritsDefaults(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	if _, err := app.sqlDB.Exec(
		`INSERT INTO platform_settings (key, value_json, updated_by, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		computeSchedulerPolicySettingKey,
		`{"max_active_tasks":5}`,
		nil,
		1,
		1,
	); err != nil {
		t.Fatalf("insert partial platform setting: %v", err)
	}

	defaults := defaultComputeSchedulerPolicy()
	policy, err := app.loadComputeSchedulerPolicy(contextBackground())
	if err != nil {
		t.Fatalf("load partial policy: %v", err)
	}
	if policy.MaxActiveTasks != 5 ||
		policy.MaxActiveTasksPerNode != defaults.MaxActiveTasksPerNode ||
		policy.SchedulingTimeoutSeconds != defaults.SchedulingTimeoutSeconds ||
		policy.OrphanReservationGraceSeconds != defaults.OrphanReservationGraceSeconds ||
		policy.ManualNodeUnavailablePolicy != defaults.ManualNodeUnavailablePolicy {
		t.Fatalf("expected partial policy to inherit defaults, got %+v defaults %+v", policy, defaults)
	}
}

func TestSchedulerPolicySaveAndLoadRoundTripPreservesZeroDisabledTimeouts(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	saved := computeSchedulerPolicy{
		MaxActiveTasks:                2,
		MaxActiveTasksPerNode:         1,
		QueuedTimeoutSeconds:          0,
		SchedulingTimeoutSeconds:      600,
		RunningTimeoutSeconds:         0,
		OrphanReservationGraceSeconds: 120,
		ManualNodeSelectionEnabled:    true,
		ManualNodeUnavailablePolicy:   manualNodeUnavailablePolicyKeepWaiting,
	}
	if err := app.saveComputeSchedulerPolicy(contextBackground(), saved, "user_test"); err != nil {
		t.Fatalf("save policy: %v", err)
	}

	loaded, err := app.loadComputeSchedulerPolicy(contextBackground())
	if err != nil {
		t.Fatalf("load policy: %v", err)
	}
	if loaded.QueuedTimeoutSeconds != 0 || loaded.RunningTimeoutSeconds != 0 || loaded.SchedulingTimeoutSeconds != 600 || loaded.OrphanReservationGraceSeconds != 120 {
		t.Fatalf("expected zero-disabled timeouts to round-trip, got %+v", loaded)
	}
}

func TestSchedulerPolicySaveRejectsInvalidValues(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	tests := []struct {
		name   string
		policy computeSchedulerPolicy
	}{
		{
			name: "scheduling timeout must be positive",
			policy: computeSchedulerPolicy{
				SchedulingTimeoutSeconds:      0,
				OrphanReservationGraceSeconds: 120,
				ManualNodeUnavailablePolicy:   manualNodeUnavailablePolicyKeepWaiting,
			},
		},
		{
			name: "orphan grace must be positive",
			policy: computeSchedulerPolicy{
				SchedulingTimeoutSeconds:      600,
				OrphanReservationGraceSeconds: 0,
				ManualNodeUnavailablePolicy:   manualNodeUnavailablePolicyKeepWaiting,
			},
		},
		{
			name: "max active tasks cannot be negative",
			policy: computeSchedulerPolicy{
				MaxActiveTasks:                -1,
				SchedulingTimeoutSeconds:      600,
				OrphanReservationGraceSeconds: 120,
				ManualNodeUnavailablePolicy:   manualNodeUnavailablePolicyKeepWaiting,
			},
		},
		{
			name: "manual policy must be known",
			policy: computeSchedulerPolicy{
				SchedulingTimeoutSeconds:      600,
				OrphanReservationGraceSeconds: 120,
				ManualNodeUnavailablePolicy:   "unknown",
			},
		},
		{
			name: "manual policy must not be empty",
			policy: computeSchedulerPolicy{
				SchedulingTimeoutSeconds:      600,
				OrphanReservationGraceSeconds: 120,
				ManualNodeUnavailablePolicy:   "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := app.saveComputeSchedulerPolicy(contextBackground(), tt.policy, "user_test"); err == nil {
				t.Fatalf("expected invalid policy to fail: %+v", tt.policy)
			}
		})
	}
}

func TestSchedulerPolicyAPIAllowsAdminUpdate(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	var before map[string]any
	getJSON(t, handler, "/api/v1/compute-scheduler/policy", adminToken, &before)
	if before["effective_policy"] == nil {
		t.Fatalf("expected effective policy, got %+v", before)
	}

	var updated map[string]any
	putJSON(t, handler, "/api/v1/compute-scheduler/policy", adminToken, map[string]any{
		"max_active_tasks":                 1,
		"max_active_tasks_per_node":        1,
		"queued_timeout_seconds":           0,
		"scheduling_timeout_seconds":       600,
		"running_timeout_seconds":          0,
		"orphan_reservation_grace_seconds": 120,
		"manual_node_selection_enabled":    true,
		"manual_node_unavailable_policy":   manualNodeUnavailablePolicyKeepWaiting,
	}, http.StatusOK, &updated)
	effective := updated["effective_policy"].(map[string]any)
	if effective["max_active_tasks"] != float64(1) || effective["scheduling_timeout_seconds"] != float64(600) {
		t.Fatalf("expected saved policy, got %+v", updated)
	}
}

func TestSchedulerPolicyAPIAllowsViewerReadButRejectsUpdate(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	_ = bootstrapAdmin(t, handler)
	createManagedUserForTest(t, app, "policy-viewer", "ChangeMe123!", "viewer")
	viewerToken := loginAccessToken(t, handler, "policy-viewer", "ChangeMe123!")

	var before map[string]any
	getJSON(t, handler, "/api/v1/compute-scheduler/policy", viewerToken, &before)
	if before["effective_policy"] == nil {
		t.Fatalf("expected effective policy for viewer, got %+v", before)
	}

	var updated map[string]any
	putJSON(t, handler, "/api/v1/compute-scheduler/policy", viewerToken, map[string]any{
		"max_active_tasks":                 1,
		"max_active_tasks_per_node":        1,
		"queued_timeout_seconds":           0,
		"scheduling_timeout_seconds":       600,
		"running_timeout_seconds":          0,
		"orphan_reservation_grace_seconds": 120,
		"manual_node_selection_enabled":    true,
		"manual_node_unavailable_policy":   manualNodeUnavailablePolicyKeepWaiting,
	}, http.StatusForbidden, &updated)
}

func TestSchedulerPolicyAPIRejectsPartialOrUnknownPayload(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	valid := map[string]any{
		"max_active_tasks":                 1,
		"max_active_tasks_per_node":        1,
		"queued_timeout_seconds":           0,
		"scheduling_timeout_seconds":       600,
		"running_timeout_seconds":          0,
		"orphan_reservation_grace_seconds": 120,
		"manual_node_selection_enabled":    true,
		"manual_node_unavailable_policy":   manualNodeUnavailablePolicyKeepWaiting,
	}
	partial := map[string]any{}
	for key, value := range valid {
		if key != "max_active_tasks" {
			partial[key] = value
		}
	}
	putJSON(t, handler, "/api/v1/compute-scheduler/policy", adminToken, partial, http.StatusBadRequest, nil)

	valid["unknown_field"] = true
	putJSON(t, handler, "/api/v1/compute-scheduler/policy", adminToken, valid, http.StatusBadRequest, nil)
}

func TestSchedulerPolicyAPIRejectsTrailingJSON(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)

	res := request(t, handler, "/api/v1/compute-scheduler/policy", http.MethodPut, adminToken, []byte(`{"max_active_tasks":1} {}`))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected trailing json to be rejected, got %d body=%s", res.Code, res.Body.String())
	}
}

func TestComputeSchedulerConfigReturnsErrorForInvalidPersistedPolicy(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	if _, err := app.sqlDB.Exec(
		`INSERT INTO platform_settings (key, value_json, updated_by, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		computeSchedulerPolicySettingKey,
		`{"max_active_tasks":3,"max_active_tasks_per_node":1,"queued_timeout_seconds":0,"scheduling_timeout_seconds":0,"running_timeout_seconds":0,"orphan_reservation_grace_seconds":300,"manual_node_selection_enabled":true,"manual_node_unavailable_policy":"keep_waiting"}`,
		nil,
		1,
		1,
	); err != nil {
		t.Fatalf("insert invalid platform setting: %v", err)
	}

	config, err := app.computeSchedulerConfig(contextBackground())
	if err == nil {
		t.Fatal("expected invalid persisted scheduler policy to return error")
	}
	if config.MaxActiveTasks != 0 {
		t.Fatalf("expected zero-value scheduler config on invalid policy, got %+v", config)
	}
}

func TestComputeSchedulerConfigOverrideWinsOverPersistedPolicy(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend")})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	if err := app.saveComputeSchedulerPolicy(contextBackground(), computeSchedulerPolicy{
		MaxActiveTasks:                1,
		MaxActiveTasksPerNode:         1,
		QueuedTimeoutSeconds:          0,
		SchedulingTimeoutSeconds:      900,
		RunningTimeoutSeconds:         0,
		OrphanReservationGraceSeconds: 300,
		ManualNodeSelectionEnabled:    true,
		ManualNodeUnavailablePolicy:   manualNodeUnavailablePolicyKeepWaiting,
	}, "user_test"); err != nil {
		t.Fatalf("save policy: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 7, MaxActiveTasksPerNode: 6, SchedulingTimeoutSeconds: 30, OrphanReservationGraceSeconds: 20}

	config, err := app.computeSchedulerConfig(contextBackground())
	if err != nil {
		t.Fatalf("load override scheduler config: %v", err)
	}
	if config.MaxActiveTasks != 7 || config.MaxActiveTasksPerNode != 6 {
		t.Fatalf("expected test override to win over persisted policy, got %+v", config)
	}
}

func TestPersistedSchedulerPolicyControlsGlobalConcurrency(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	if err := app.saveComputeSchedulerPolicy(contextBackground(), computeSchedulerPolicy{
		MaxActiveTasks:                1,
		MaxActiveTasksPerNode:         10,
		QueuedTimeoutSeconds:          0,
		SchedulingTimeoutSeconds:      900,
		RunningTimeoutSeconds:         0,
		OrphanReservationGraceSeconds: 300,
		ManualNodeSelectionEnabled:    true,
		ManualNodeUnavailablePolicy:   manualNodeUnavailablePolicyKeepWaiting,
	}, "user_test"); err != nil {
		t.Fatalf("save policy: %v", err)
	}
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	first := createQueuedCPUTask(t, handler, adminToken, registered.NodeID, "cpu-policy-first")
	second := createQueuedCPUTask(t, handler, adminToken, registered.NodeID, "cpu-policy-second")

	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued tasks: %v", err)
	}
	if runner.submitCount != 1 {
		t.Fatalf("expected persisted policy to allow one running task, got submitCount=%d", runner.submitCount)
	}
	var firstDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+first, adminToken, &firstDetail)
	if firstDetail["status"] != "running" {
		t.Fatalf("expected first task running, got %+v", firstDetail)
	}
	var secondDetail map[string]any
	getJSON(t, handler, "/api/v1/compute-tasks/"+second, adminToken, &secondDetail)
	if secondDetail["status"] != "queued" || secondDetail["error_code"] != "CONCURRENCY_LIMIT" {
		t.Fatalf("expected persisted global policy to limit concurrency, got %+v", secondDetail)
	}
}

func putJSON(t *testing.T, handler http.Handler, path, token string, payload any, wantStatus int, out any) {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	res := request(t, handler, path, http.MethodPut, token, body)
	if res.Code != wantStatus {
		t.Fatalf("PUT %s status %d body %s", path, res.Code, res.Body.String())
	}
	if out != nil && res.Code < http.StatusBadRequest && res.Body.Len() > 0 {
		decodeEnvelope(t, res.Body.Bytes(), out)
	}
}

