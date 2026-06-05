package main

import servercompute "workstation-cfn/internal/server/compute"

type computeResourceRequest struct {
	DeviceType  string
	CPUMilli    int64
	MemoryBytes int64
	GPUCount    int64
	NPUCount    int64
}

type computeNodeCapacity = servercompute.NodeCapacityRecord

type computeReservationUsage = servercompute.ReservationUsageRecord

type computeSchedulerConfig = servercompute.SchedulerConfig

type computeSchedulePreview = servercompute.SchedulePreview
