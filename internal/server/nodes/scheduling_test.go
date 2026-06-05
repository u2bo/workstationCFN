package nodes

import "testing"

func TestIsControlPlaneRole(t *testing.T) {
	if !IsControlPlaneRole(" control-plane ") {
		t.Fatal("expected control-plane role to be protected")
	}
	for _, role := range []string{"", "worker", "control_plane", "master"} {
		if IsControlPlaneRole(role) {
			t.Fatalf("role %q should not be treated as control-plane", role)
		}
	}
}

func TestSchedulerReadyForWorkloads(t *testing.T) {
	tests := []struct {
		name string
		node SchedulerReadinessInput
		want bool
	}{
		{name: "empty scheduler status falls back to k8s ready", node: SchedulerReadinessInput{K8sReady: true}, want: true},
		{name: "ready status is schedulable", node: SchedulerReadinessInput{SchedulerStatus: " ready "}, want: true},
		{name: "dry run status is schedulable", node: SchedulerReadinessInput{SchedulerStatus: "DRY_RUN"}, want: true},
		{name: "not ready status wins over k8s ready", node: SchedulerReadinessInput{K8sReady: true, SchedulerStatus: "not_ready"}, want: false},
		{name: "empty status and k8s not ready is not schedulable", node: SchedulerReadinessInput{}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SchedulerReadyForWorkloads(tt.node); got != tt.want {
				t.Fatalf("ready=%v, want %v", got, tt.want)
			}
		})
	}
}

func TestEvaluateSchedulingStateChange(t *testing.T) {
	tests := []struct {
		name      string
		nodeFound bool
		nodeRole  string
		isolate   bool
		wantCode  string
		wantAllow bool
	}{
		{name: "missing node rejected", wantCode: "NOT_FOUND"},
		{name: "control plane isolate rejected", nodeFound: true, nodeRole: "control-plane", isolate: true, wantCode: "CONTROL_PLANE_PROTECTED"},
		{name: "control plane restore allowed", nodeFound: true, nodeRole: "control-plane", isolate: false, wantAllow: true},
		{name: "worker isolate allowed", nodeFound: true, nodeRole: "worker", isolate: true, wantAllow: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EvaluateSchedulingStateChange(tt.nodeFound, tt.nodeRole, tt.isolate)
			if got.Allowed != tt.wantAllow || got.Code != tt.wantCode {
				t.Fatalf("EvaluateSchedulingStateChange()=%+v, want allow=%v code=%q", got, tt.wantAllow, tt.wantCode)
			}
		})
	}
}
