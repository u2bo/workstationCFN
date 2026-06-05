package main

import serveriam "workstation-cfn/internal/server/iam"

const (
	permNodesView         = serveriam.PermissionNodesView
	permNodesJoin         = serveriam.PermissionNodesJoin
	permNodesLabelsUpdate = serveriam.PermissionNodesLabelsUpdate
	permNodesIsolate      = serveriam.PermissionNodesIsolate
	permNodesDelete       = serveriam.PermissionNodesDelete

	permServicesView     = serveriam.PermissionServicesView
	permServicesDeploy   = serveriam.PermissionServicesDeploy
	permServicesAction   = serveriam.PermissionServicesAction
	permServicesDelete   = serveriam.PermissionServicesDelete
	permServicesLogsView = serveriam.PermissionServicesLogsView
)
