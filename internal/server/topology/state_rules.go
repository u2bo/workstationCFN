package topology

import "strings"

type NodeState struct {
	Status          string
	SchedulingState string
	NodeRole        string
	K8sReady        bool
	SchedulerStatus string
}

type ServiceState struct {
	Status       string
	HealthStatus string
	LastError    string
}

func NodeSchedulable(node NodeState) bool {
	if node.Status != "online" || node.SchedulingState != "active" {
		return false
	}
	if node.NodeRole == "worker" && !node.K8sReady {
		return false
	}
	status := strings.ToLower(strings.TrimSpace(node.SchedulerStatus))
	return status == "" || status == "ready" || status == "dry_run"
}

func ServiceAbnormal(service ServiceState) bool {
	if strings.TrimSpace(service.LastError) != "" {
		return true
	}
	status := strings.ToLower(service.Status)
	if status != "running" && status != "deploying" && status != "pulling" {
		return true
	}
	health := strings.ToLower(service.HealthStatus)
	return health == "failing" || health == "unhealthy" || health == "abnormal" || health == "failed"
}
