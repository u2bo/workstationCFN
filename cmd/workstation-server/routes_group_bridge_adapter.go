package main

import serverapp "workstation-cfn/internal/server/app"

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

func (b controlPlaneNodeBindings) platformRoutes() serverapp.ControlPlanePlatformRoutes {
	return serverapp.ControlPlanePlatformRoutes{
		DeployOptions: b.PlatformDeployOptions,
		DeployPlan:    b.PlatformDeployPlan,
	}
}

func (b controlPlaneNodeBindings) agentRoutes() serverapp.ControlPlaneAgentRoutes {
	return serverapp.ControlPlaneAgentRoutes{
		Register:       b.AgentRegister,
		K3sJoinConfig:  b.AgentK3sJoinConfig,
		InstallReports: b.AgentInstallReports,
		Heartbeat:      b.AgentHeartbeat,
		Metrics:        b.AgentMetrics,
		Accelerators:   b.AgentAccelerators,
		Diagnostics:    b.AgentDiagnostics,
	}
}
