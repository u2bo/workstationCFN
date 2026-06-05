package topology

import "testing"

func TestNodeSchedulableRequiresOnlineActiveAndSchedulerReady(t *testing.T) {
	cases := []struct {
		name string
		in   NodeState
		want bool
	}{
		{name: "ready worker", in: NodeState{Status: "online", SchedulingState: "active", NodeRole: "worker", K8sReady: true, SchedulerStatus: "ready"}, want: true},
		{name: "dry run worker", in: NodeState{Status: "online", SchedulingState: "active", NodeRole: "worker", K8sReady: true, SchedulerStatus: "dry_run"}, want: true},
		{name: "blank scheduler uses k8s", in: NodeState{Status: "online", SchedulingState: "active", NodeRole: "worker", K8sReady: true}, want: true},
		{name: "offline", in: NodeState{Status: "offline", SchedulingState: "active", NodeRole: "worker", K8sReady: true, SchedulerStatus: "ready"}, want: false},
		{name: "not active", in: NodeState{Status: "online", SchedulingState: "", NodeRole: "worker", K8sReady: true, SchedulerStatus: "ready"}, want: false},
		{name: "worker k8s not ready", in: NodeState{Status: "online", SchedulingState: "active", NodeRole: "worker", K8sReady: false, SchedulerStatus: "ready"}, want: false},
		{name: "scheduler blocked", in: NodeState{Status: "online", SchedulingState: "active", NodeRole: "worker", K8sReady: true, SchedulerStatus: "not_ready"}, want: false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := NodeSchedulable(tt.in); got != tt.want {
				t.Fatalf("NodeSchedulable()=%v, want %v", got, tt.want)
			}
		})
	}
}

func TestServiceAbnormalUsesStatusHealthAndLastError(t *testing.T) {
	cases := []struct {
		name string
		in   ServiceState
		want bool
	}{
		{name: "running passing", in: ServiceState{Status: "running", HealthStatus: "passing"}, want: false},
		{name: "deploying", in: ServiceState{Status: "deploying", HealthStatus: "checking"}, want: false},
		{name: "pulling", in: ServiceState{Status: "pulling"}, want: false},
		{name: "last error", in: ServiceState{Status: "running", HealthStatus: "passing", LastError: "boom"}, want: true},
		{name: "failed status", in: ServiceState{Status: "failed"}, want: true},
		{name: "failing health", in: ServiceState{Status: "running", HealthStatus: "failing"}, want: true},
		{name: "unhealthy health", in: ServiceState{Status: "running", HealthStatus: "unhealthy"}, want: true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := ServiceAbnormal(tt.in); got != tt.want {
				t.Fatalf("ServiceAbnormal()=%v, want %v", got, tt.want)
			}
		})
	}
}
