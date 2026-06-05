package nodes

import serverShared "workstation-cfn/internal/server/shared"

type SchedulerReadinessInput struct {
	K8sReady        bool
	SchedulerStatus string
}

type SchedulingStateDecision struct {
	Allowed bool
	Code    string
}

func IsControlPlaneRole(role string) bool {
	return serverShared.IsControlPlaneRole(role)
}

func SchedulerReadyForWorkloads(input SchedulerReadinessInput) bool {
	return serverShared.SchedulerReadyForWorkloads(input.K8sReady, input.SchedulerStatus)
}

func EvaluateSchedulingStateChange(nodeFound bool, nodeRole string, isolate bool) SchedulingStateDecision {
	if !nodeFound {
		return SchedulingStateDecision{Code: "NOT_FOUND"}
	}
	if isolate && IsControlPlaneRole(nodeRole) {
		return SchedulingStateDecision{Code: "CONTROL_PLANE_PROTECTED"}
	}
	return SchedulingStateDecision{Allowed: true}
}
