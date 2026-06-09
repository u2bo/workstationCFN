package main

import serveriam "workstation-cfn/internal/server/iam"

const (
	permDashboardView    = serveriam.PermissionDashboardView
	permTopologyView     = serveriam.PermissionTopologyView
	permOpsWorkbenchView = serveriam.PermissionOpsWorkbenchView

	permAlertsView        = serveriam.PermissionAlertsView
	permAlertsAcknowledge = serveriam.PermissionAlertsAcknowledge
	permAlertsResolve     = serveriam.PermissionAlertsResolve
	permLogsView          = serveriam.PermissionLogsView
	permAuditView         = serveriam.PermissionAuditView
	permAuditExport       = serveriam.PermissionAuditExport

	permUsersView          = serveriam.PermissionUsersView
	permUsersCreate        = serveriam.PermissionUsersCreate
	permUsersUpdate        = serveriam.PermissionUsersUpdate
	permUsersDelete        = serveriam.PermissionUsersDelete
	permUsersDisable       = serveriam.PermissionUsersDisable
	permUsersResetPassword = serveriam.PermissionUsersResetPassword

	permRolesView   = serveriam.PermissionRolesView
	permRolesCreate = serveriam.PermissionRolesCreate
	permRolesUpdate = serveriam.PermissionRolesUpdate
	permRolesDelete = serveriam.PermissionRolesDelete
)
