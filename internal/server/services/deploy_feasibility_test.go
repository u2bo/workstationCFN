package services

import "testing"

func TestServiceDeployNodeFeasibilityRejectsUnavailableStates(t *testing.T) {
	cases := []struct {
		name string
		in   ServiceDeployFeasibilityInput
		want string
	}{
		{name: "inactive pool", in: ServiceDeployFeasibilityInput{PoolStatus: "disabled", NodeStatus: "online", AgentOnline: true, SchedulerReady: true, DeviceAvailable: true}, want: "compute pool is not active"},
		{name: "control plane", in: ServiceDeployFeasibilityInput{PoolStatus: "active", NodeRole: "control-plane", NodeStatus: "online", AgentOnline: true, SchedulerReady: true, DeviceAvailable: true}, want: "control-plane node cannot run services"},
		{name: "offline node", in: ServiceDeployFeasibilityInput{PoolStatus: "active", NodeStatus: "offline", AgentOnline: true, SchedulerReady: true, DeviceAvailable: true}, want: "node is not online"},
		{name: "offline agent", in: ServiceDeployFeasibilityInput{PoolStatus: "active", NodeStatus: "online", AgentOnline: false, SchedulerReady: true, DeviceAvailable: true}, want: "agent is not online"},
		{name: "isolated node", in: ServiceDeployFeasibilityInput{PoolStatus: "active", NodeStatus: "online", AgentOnline: true, SchedulingState: "isolated", SchedulerReady: true, DeviceAvailable: true}, want: "node scheduling is disabled"},
		{name: "scheduler not ready", in: ServiceDeployFeasibilityInput{PoolStatus: "active", NodeStatus: "online", AgentOnline: true, SchedulerReady: false, DeviceAvailable: true}, want: "node is not ready in k3s"},
		{name: "device missing", in: ServiceDeployFeasibilityInput{PoolStatus: "active", NodeStatus: "online", AgentOnline: true, SchedulerReady: true, DeviceAvailable: false}, want: "required device is not available"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := ServiceDeployNodeFeasibility(tt.in)
			if got.Feasible {
				t.Fatalf("expected infeasible")
			}
			if got.Reason != tt.want {
				t.Fatalf("reason=%q, want %q", got.Reason, tt.want)
			}
		})
	}
}

func TestServiceDeployNodeFeasibilityAcceptsReadyWorker(t *testing.T) {
	got := ServiceDeployNodeFeasibility(ServiceDeployFeasibilityInput{
		PoolStatus:      "active",
		NodeRole:        "worker",
		NodeStatus:      "online",
		AgentOnline:     true,
		SchedulingState: "active",
		SchedulerReady:  true,
		DeviceAvailable: true,
	})
	if !got.Feasible || got.Reason != "available" {
		t.Fatalf("feasibility=%+v", got)
	}
}

func TestServiceWorkloadRuntimeInterpretation(t *testing.T) {
	if ServiceWorkloadNodeRoleAllowed("control-plane") {
		t.Fatal("expected control-plane to be rejected for service workloads")
	}
	if !ServiceWorkloadNodeRoleAllowed("worker") {
		t.Fatal("expected worker role to be allowed for service workloads")
	}
	if !ServiceWorkloadSchedulerReady(true, map[string]any{"status": "dry_run"}) {
		t.Fatal("expected dry_run scheduler status to be treated as ready")
	}
	if ServiceWorkloadSchedulerReady(true, map[string]any{"status": "not_ready"}) {
		t.Fatal("expected explicit not_ready scheduler status to override k8s ready")
	}
}
