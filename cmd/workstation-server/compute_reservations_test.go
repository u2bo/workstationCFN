package main

import (
	"net/http"
	"path/filepath"
	"testing"
)

func TestNodeComputeReservationsAPIReturnsActiveReservationSummary(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	runner := &asyncComputeRunnerProbe{
		submitCalled: make(chan struct{}),
		releaseRun:   make(chan struct{}),
	}
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true, ComputeRunner: runner})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	app.computeScheduler = &computeSchedulerConfig{MaxActiveTasks: 10, MaxActiveTasksPerNode: 10}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	adminToken := bootstrapAdmin(t, handler)
	registered := registerNode(t, handler, adminToken)
	seedComputeTestGPU(t, handler, registered)
	taskID := createQueuedEmbeddingTask(t, handler, adminToken, registered.NodeID, "gpu-node-reservation")
	if err := app.scheduleQueuedComputeTasksOnce(contextBackground(), 10); err != nil {
		t.Fatalf("schedule queued task: %v", err)
	}

	var response map[string]any
	getJSON(t, handler, "/api/v1/nodes/"+registered.NodeID+"/compute-reservations", adminToken, &response)
	summary := response["summary"].(map[string]any)
	items := response["items"].([]any)
	if summary["active_count"] != float64(1) || summary["reserved_gpu_count"] != float64(1) || len(items) != 1 {
		t.Fatalf("expected active node reservation summary for %s, got %+v", taskID, response)
	}
}

func TestComputeReservationsAPIRequiresReservationViewPermission(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "workstation.db")
	app, err := newApp(appConfig{DBPath: dbPath, PublicDir: filepath.Join("..", "..", "frontend"), DryRun: true})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })
	handler := controlPlaneHandler(app)
	_ = bootstrapAdmin(t, handler)
	createManagedUserForTest(t, app, "reservation-viewer", "ChangeMe123!", "viewer")
	viewerToken := loginAccessToken(t, handler, "reservation-viewer", "ChangeMe123!")

	res := request(t, handler, "/api/v1/compute-scheduler/reservations", http.MethodGet, viewerToken, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected viewer to read compute reservations, got %d body=%s", res.Code, res.Body.String())
	}
}

