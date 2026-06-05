package main

import (
	"time"

	serverservices "workstation-cfn/internal/server/services"
)

func serviceRuntimeObservation(snapshot runtimeSnapshot) serverservices.RuntimeObservation {
	return serverservices.RuntimeObservation{
		PodName:                 snapshot.PodName,
		Phase:                   snapshot.Phase,
		Ready:                   snapshot.Ready,
		RestartCount:            snapshot.RestartCount,
		CPUUsagePercent:         snapshot.CPUUsagePercent,
		MemoryUsedBytes:         snapshot.MemoryUsedBytes,
		AcceleratorUsagePercent: snapshot.AcceleratorUsagePercent,
		Reason:                  snapshot.Reason,
		Message:                 snapshot.Message,
	}
}

func (a *app) refreshRuntimeStatusOnce() error {
	serviceIDs, err := serverservices.ListRunnableServiceIDs(a.sqlDB)
	if err != nil {
		return err
	}
	for _, serviceID := range serviceIDs {
		service, err := a.serviceDetail(serviceID)
		if err != nil {
			return err
		}
		a.refreshServiceRuntime(service)
	}
	return nil
}

func (a *app) refreshServiceRuntime(service apiService) {
	snapshot, ok := a.runtimeCollector(service)
	if !ok {
		return
	}
	now := time.Now().UnixMilli()
	observation := serviceRuntimeObservation(snapshot)
	runtimeState := serverservices.RuntimeSnapshotFromObservation(observation)
	_ = serverservices.RecordRuntimeObservation(a.sqlDB, mustID("rt"), service.ID, observation, now)
	if serverservices.RuntimeSnapshotInProgress(runtimeState) {
		message := serverservices.DeploymentProgressMessage(runtimeState, "")
		_ = serverservices.MarkServiceRuntimeDeployProgressing(a.sqlDB, serverservices.ServiceRuntimeTransitionRequest{
			ServiceID: service.ID,
			Message:   message,
			NowMillis: now,
		})
		return
	}
	if serverservices.RuntimeSnapshotFailed(runtimeState) {
		message := serverservices.DeploymentProgressMessage(runtimeState, "pod runtime failed")
		_ = serverservices.MarkServiceRuntimeDeployFailed(a.sqlDB, serverservices.ServiceRuntimeTransitionRequest{
			ServiceID: service.ID,
			LogID:     mustID("log"),
			Code:      "KUBE_RUNTIME_FAILED",
			Message:   message,
			NowMillis: now,
		})
	}
}

func (a *app) runHealthChecksOnce() error {
	serviceIDs, err := serverservices.ListRunnableServiceIDs(a.sqlDB)
	if err != nil {
		return err
	}
	for _, serviceID := range serviceIDs {
		service, err := a.serviceDetail(serviceID)
		if err != nil {
			return err
		}
		a.refreshServiceRuntime(service)
		a.refreshServiceHealth(service)
	}
	if err := a.refreshComputeTasksOnce(contextBackground()); err != nil {
		return err
	}
	if err := a.recoverTimedOutComputeTasks(contextBackground()); err != nil {
		return err
	}
	if err := a.releaseTerminalComputeTaskReservations(contextBackground()); err != nil {
		return err
	}
	if err := a.releaseOrphanComputeTaskReservations(contextBackground()); err != nil {
		return err
	}
	return a.scheduleQueuedComputeTasksOnce(contextBackground(), 10)
}

func (a *app) refreshServiceHealth(service apiService) {
	now := time.Now().UnixMilli()
	status := service.Status
	if currentStatus, ok, err := serverservices.ServiceStatusByID(a.sqlDB, service.ID); err == nil && ok {
		status = currentStatus
	}
	inProgress, _ := serverservices.ServiceRuntimeInProgress(a.sqlDB, service.ID)
	if status == "deploying" && inProgress {
		return
	}
	ok, message := serverservices.ProbeServiceHealth(a.sqlDB, nil, serverservices.HealthCheckTarget{
		AccessURL:  service.AccessURL,
		TemplateID: service.TemplateID,
	})
	if ok {
		_ = serverservices.MarkServiceHealthPassing(a.sqlDB, serverservices.ServiceHealthTransitionRequest{
			ServiceID: service.ID,
			LogID:     mustID("log"),
			Message:   "health check passed",
			NowMillis: now,
		})
		return
	}
	ready, _ := serverservices.ServiceRuntimeReady(a.sqlDB, service.ID, now, serviceRuntimeReadinessMaxAgeMillis)
	if ready {
		_ = serverservices.MarkServiceHealthPassing(a.sqlDB, serverservices.ServiceHealthTransitionRequest{
			ServiceID: service.ID,
			LogID:     mustID("log"),
			Message:   "kubernetes readiness passed; endpoint probe unavailable: " + message,
			NowMillis: now,
		})
		return
	}
	_ = serverservices.MarkServiceHealthFailed(a.sqlDB, serverservices.ServiceHealthTransitionRequest{
		ServiceID: service.ID,
		NodeID:    service.NodeID,
		LogID:     mustID("log"),
		EventID:   mustID("evt"),
		Message:   message,
		NowMillis: now,
	})
}
