package main

import serveriam "workstation-cfn/internal/server/iam"

const (
	permTasksView             = serveriam.PermissionTasksView
	permTasksCreate           = serveriam.PermissionTasksCreate
	permTasksCancel           = serveriam.PermissionTasksCancel
	permTasksRetry            = serveriam.PermissionTasksRetry
	permTasksDelete           = serveriam.PermissionTasksDelete
	permTasksLogsView         = serveriam.PermissionTasksLogsView
	permTasksSchedulerView    = serveriam.PermissionTasksSchedulerView
	permTasksSchedulerUpdate  = serveriam.PermissionTasksSchedulerUpdate
	permTasksReservationsView = serveriam.PermissionTasksReservationsView

	permQueuesView         = serveriam.PermissionQueuesView
	permQueuesCreate       = serveriam.PermissionQueuesCreate
	permQueuesUpdate       = serveriam.PermissionQueuesUpdate
	permQueuesDelete       = serveriam.PermissionQueuesDelete
	permQueuesPause        = serveriam.PermissionQueuesPause
	permQueuesOperateTasks = serveriam.PermissionQueuesOperateTasks

	permComputeQuotasView   = serveriam.PermissionComputeQuotasView
	permComputeQuotasCreate = serveriam.PermissionComputeQuotasCreate
	permComputeQuotasUpdate = serveriam.PermissionComputeQuotasUpdate
	permComputeQuotasDelete = serveriam.PermissionComputeQuotasDelete

	permComputePoolsView        = serveriam.PermissionComputePoolsView
	permComputePoolsCreate      = serveriam.PermissionComputePoolsCreate
	permComputePoolsUpdate      = serveriam.PermissionComputePoolsUpdate
	permComputePoolsDelete      = serveriam.PermissionComputePoolsDelete
	permComputePoolsNodesUpdate = serveriam.PermissionComputePoolsNodesUpdate
)
