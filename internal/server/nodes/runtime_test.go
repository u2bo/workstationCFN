package nodes

import "testing"

func TestRuntimeSummaryDefaultsUnknown(t *testing.T) {
	dockerStatus, runtimeInfo := RuntimeSummary(nil)
	if dockerStatus != "unknown" || runtimeInfo != "unknown" {
		t.Fatalf("expected unknown defaults, got %q %q", dockerStatus, runtimeInfo)
	}
}

func TestRuntimeSummaryUsesDockerDiagnostic(t *testing.T) {
	dockerStatus, runtimeInfo := RuntimeSummary([]map[string]any{
		{"key": "runtime.k3s", "status": "ready", "message": "k3s ready"},
		{"key": "runtime.docker", "status": "ready", "message": "Docker Desktop running"},
	})
	if dockerStatus != "ready" || runtimeInfo != "Docker Desktop running" {
		t.Fatalf("unexpected runtime summary: %q %q", dockerStatus, runtimeInfo)
	}
}

func TestRuntimeSummaryKeepsUnknownMessageWhenDockerMessageEmpty(t *testing.T) {
	dockerStatus, runtimeInfo := RuntimeSummary([]map[string]any{
		{"key": "runtime.docker", "status": "failed", "message": ""},
	})
	if dockerStatus != "failed" || runtimeInfo != "unknown" {
		t.Fatalf("unexpected runtime summary: %q %q", dockerStatus, runtimeInfo)
	}
}
