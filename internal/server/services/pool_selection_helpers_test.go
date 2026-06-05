package services

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServiceDeployNodeSummaryBuildsStableResponse(t *testing.T) {
	got := ServiceDeployNodeSummary(ServiceDeployNodeSummaryInput{
		ID:              "node_1",
		Name:            "worker-01",
		IP:              "10.0.0.21",
		NodeType:        "gpu",
		NodeRole:        "worker",
		Status:          "online",
		SchedulingState: "active",
		K8sReady:        true,
		SchedulerStatus: map[string]any{"status": "Ready"},
	})
	if got["id"] != "node_1" || got["node_type"] != "gpu" || got["status"] != "online" {
		t.Fatalf("unexpected summary: %+v", got)
	}
	if got["scheduler_status"] == nil {
		t.Fatalf("expected scheduler_status: %+v", got)
	}
}

func TestReachableURLRecognizesHealthyAndFailingEndpoints(t *testing.T) {
	okServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer okServer.Close()

	failServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer failServer.Close()

	if !ReachableURL(okServer.URL) {
		t.Fatalf("expected healthy endpoint to be reachable")
	}
	if ReachableURL(failServer.URL) {
		t.Fatalf("expected failing endpoint to be unreachable")
	}
	if ReachableURL("://bad-url") {
		t.Fatalf("expected malformed url to be unreachable")
	}
}
