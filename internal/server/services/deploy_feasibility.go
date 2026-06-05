package services

import (
	"strings"

	serverShared "workstation-cfn/internal/server/shared"
)

type ServiceDeployFeasibilityInput struct {
	PoolStatus      string
	NodeRole        string
	NodeStatus      string
	AgentOnline     bool
	SchedulingState string
	SchedulerReady  bool
	DeviceAvailable bool
}

type ServiceDeployFeasibility struct {
	Feasible bool
	Reason   string
}

func ServiceDeployNodeFeasibility(input ServiceDeployFeasibilityInput) ServiceDeployFeasibility {
	if input.PoolStatus != "active" {
		return ServiceDeployFeasibility{Reason: "compute pool is not active"}
	}
	if strings.EqualFold(strings.TrimSpace(input.NodeRole), "control-plane") {
		return ServiceDeployFeasibility{Reason: "control-plane node cannot run services"}
	}
	if input.NodeStatus != "online" {
		return ServiceDeployFeasibility{Reason: "node is not online"}
	}
	if !input.AgentOnline {
		return ServiceDeployFeasibility{Reason: "agent is not online"}
	}
	if input.SchedulingState != "" && input.SchedulingState != "active" {
		return ServiceDeployFeasibility{Reason: "node scheduling is disabled"}
	}
	if !input.SchedulerReady {
		return ServiceDeployFeasibility{Reason: "node is not ready in k3s"}
	}
	if !input.DeviceAvailable {
		return ServiceDeployFeasibility{Reason: "required device is not available"}
	}
	return ServiceDeployFeasibility{Feasible: true, Reason: "available"}
}

func ServiceWorkloadNodeRoleAllowed(role string) bool {
	return !serverShared.IsControlPlaneRole(role)
}

func ServiceWorkloadSchedulerReady(k8sReady bool, schedulerStatus map[string]any) bool {
	return serverShared.SchedulerReadyForWorkloads(k8sReady, serverShared.StringValue(schedulerStatus["status"]))
}
