package services

import (
	"database/sql"
	"strings"
)

type RuntimeObservation struct {
	PodName                 string
	Phase                   string
	Ready                   bool
	RestartCount            int64
	CPUUsagePercent         float64
	MemoryUsedBytes         int64
	AcceleratorUsagePercent float64
	Reason                  string
	Message                 string
}

func RecordRuntimeObservation(sqlDB *sql.DB, runtimeID, serviceID string, observation RuntimeObservation, now int64) error {
	return RecordServiceRuntimeStatus(sqlDB, ServiceRuntimeStatusRecord{
		RuntimeID:               runtimeID,
		ServiceID:               serviceID,
		PodName:                 observation.PodName,
		Phase:                   observation.Phase,
		Ready:                   observation.Ready,
		RestartCount:            observation.RestartCount,
		CPUUsagePercent:         observation.CPUUsagePercent,
		MemoryUsedBytes:         observation.MemoryUsedBytes,
		AcceleratorUsagePercent: observation.AcceleratorUsagePercent,
		Reason:                  observation.Reason,
		Message:                 observation.Message,
		CheckedAt:               now,
	})
}

func RuntimeSnapshotFromObservation(observation RuntimeObservation) RuntimeSnapshot {
	return RuntimeSnapshot{
		Ready:   observation.Ready,
		Phase:   observation.Phase,
		Reason:  observation.Reason,
		Message: observation.Message,
	}
}

func ServiceRuntimeReady(sqlDB *sql.DB, serviceID string, now, maxAgeMillis int64) (bool, error) {
	snapshot, ok, err := LatestServiceRuntimeSnapshot(sqlDB, serviceID)
	if err != nil || !ok || !snapshot.Ready || !strings.EqualFold(strings.TrimSpace(snapshot.Phase), "Running") {
		return false, err
	}
	if snapshot.CheckedAt <= 0 {
		return false, nil
	}
	return now <= snapshot.CheckedAt || now-snapshot.CheckedAt <= maxAgeMillis, nil
}

func ServiceRuntimeInProgress(sqlDB *sql.DB, serviceID string) (bool, error) {
	snapshot, ok, err := LatestServiceRuntimeSnapshot(sqlDB, serviceID)
	if err != nil || !ok {
		return false, err
	}
	return RuntimeSnapshotInProgress(RuntimeSnapshot{
		Ready:   snapshot.Ready,
		Phase:   snapshot.Phase,
		Reason:  stringMapValue(snapshot.AcceleratorUsage, "reason"),
		Message: stringMapValue(snapshot.AcceleratorUsage, "message"),
	}), nil
}
