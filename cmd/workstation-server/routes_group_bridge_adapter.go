package main

import (
	"net/http"

	serverapp "workstation-cfn/internal/server/app"
)

type controlPlaneObservabilityBindings struct {
	DashboardOverview http.Handler
	ResourceTopology  http.Handler
	Alerts            http.Handler
	AlertRoute        http.Handler
	Logs              http.Handler
	LogsSummary       http.Handler
	OpsWorkbench      http.Handler
	AuditEvents       http.Handler
	AuditEventRoute   http.Handler
	AuditEventsExport http.Handler
}

func (b controlPlaneServiceBindings) toAppRoutes() serverapp.ControlPlaneServiceRoutes {
	return serverapp.ControlPlaneServiceRoutes{
		Templates:      b.ServiceTemplates,
		TemplateDetail: b.ServiceTemplateDetail,
		DeployValidate: b.ServicesDeployValidate,
		Services:       b.Services,
		ServiceRoute:   b.ServiceRoute,
		Tasks:          b.Tasks,
		TaskRoute:      b.TaskRoute,
	}
}

func (b controlPlaneObservabilityBindings) toAppRoutes() serverapp.ControlPlaneObservabilityRoutes {
	return serverapp.ControlPlaneObservabilityRoutes{
		DashboardOverview: b.DashboardOverview,
		ResourceTopology:  b.ResourceTopology,
		Alerts:            b.Alerts,
		AlertRoute:        b.AlertRoute,
		Logs:              b.Logs,
		LogsSummary:       b.LogsSummary,
		OpsWorkbench:      b.OpsWorkbench,
		AuditEvents:       b.AuditEvents,
		AuditEventRoute:   b.AuditEventRoute,
		AuditEventsExport: b.AuditEventsExport,
	}
}

func (b controlPlaneAccessBindings) toAppRoutes() serverapp.ControlPlaneAccessRoutes {
	return serverapp.ControlPlaneAccessRoutes{
		Users:             b.Users,
		UserRoute:         b.UserRoute,
		Roles:             b.Roles,
		RoleRoute:         b.RoleRoute,
		PermissionCatalog: b.PermissionCatalog,
	}
}

func (b controlPlaneDirectoryBindings) toAppRoutes() serverapp.ControlPlaneDirectoryRoutes {
	return serverapp.ControlPlaneDirectoryRoutes{
		Settings:         b.Settings,
		TestConnection:   b.TestConnection,
		TestLogin:        b.TestLogin,
		RoleMappings:     b.RoleMappings,
		RoleMappingRoute: b.RoleMappingRoute,
	}
}

func (b controlPlaneIdentityBindings) toAppRoutes() serverapp.ControlPlaneIdentityRoutes {
	return serverapp.ControlPlaneIdentityRoutes{
		Providers:     b.Providers,
		ProviderRoute: b.ProviderRoute,
	}
}

func (b controlPlaneComputeBindings) toAppRoutes() serverapp.ControlPlaneComputeRoutes {
	return serverapp.ControlPlaneComputeRoutes{
		TaskTemplates:         b.ComputeTaskTemplates,
		SchedulerPolicy:       b.ComputeSchedulerPolicy,
		SchedulerReservations: b.ComputeSchedulerReservations,
		Pools:                 b.ComputePools,
		PoolRoute:             b.ComputePoolRoute,
		Queues:                b.ComputeQueues,
		QueueRoute:            b.ComputeQueueRoute,
		Quotas:                b.ComputeQuotas,
		QuotaRoute:            b.ComputeQuotaRoute,
		TasksOverview:         b.ComputeTasksOverview,
		TasksValidate:         b.ComputeTasksValidate,
		Tasks:                 b.ComputeTasks,
		TaskRoute:             b.ComputeTaskRoute,
	}
}

func (b controlPlaneNodeBindings) nodeRoutes() serverapp.ControlPlaneNodeRoutes {
	return serverapp.ControlPlaneNodeRoutes{
		JoinToken:               b.NodesJoinToken,
		JoinRecords:             b.NodesJoinRecords,
		DiscoveryScan:           b.NodesDiscoveryScan,
		DiscoveryJobs:           b.NodesDiscoveryJobs,
		DiscoveryJobRoute:       b.NodesDiscoveryJobRoute,
		DiscoveryCandidates:     b.NodesDiscoveryCandidates,
		DiscoveryCandidateRoute: b.NodesDiscoveryCandidateRoute,
		Nodes:                   b.Nodes,
		NodeRoute:               b.NodeRoute,
	}
}

func (b controlPlanePlatformBindings) toAppRoutes() serverapp.ControlPlanePlatformRoutes {
	return serverapp.ControlPlanePlatformRoutes{
		DeployOptions:          b.DeployOptions,
		DeployPlan:             b.DeployPlan,
		InstallState:           b.InstallState,
		InstallPreflight:       b.InstallPreflight,
		InstallValidateConfig:  b.InstallValidateConfig,
		InstallComplete:        b.InstallComplete,
		ServerStatus:           b.ServerStatus,
		ServerConfig:           b.ServerConfig,
		ServerPreflight:        b.ServerPreflight,
		ServerPreflightReports: b.ServerPreflightReports,
		ServerComponents:       b.ServerComponents,
		BackupsOverview:        b.BackupsOverview,
		Backups:                b.Backups,
		BackupDetail:           b.BackupDetail,
		BackupDownload:         b.BackupDownload,
		BackupPolicy:           b.BackupPolicy,
		RestoreUpload:          b.RestoreUpload,
		RestoreValidate:        b.RestoreValidate,
		RestoreDryRun:          b.RestoreDryRun,
		RestoreExecute:         b.RestoreExecute,
		RestoreJobs:            b.RestoreJobs,
		RestoreJobDetail:       b.RestoreJobDetail,
	}
}

func (b controlPlaneNodeBindings) agentRoutes() serverapp.ControlPlaneAgentRoutes {
	return serverapp.ControlPlaneAgentRoutes{
		Register:         b.AgentRegister,
		K3sJoinConfig:    b.AgentK3sJoinConfig,
		InstallReports:   b.AgentInstallReports,
		Heartbeat:        b.AgentHeartbeat,
		Metrics:          b.AgentMetrics,
		Accelerators:     b.AgentAccelerators,
		Diagnostics:      b.AgentDiagnostics,
		HardwareTopology: b.AgentHardwareTopology,
	}
}
