package app

import (
	"net/http"

	"workstation-cfn/internal/server/httpapi"
)

type ControlPlaneRouteSet struct {
	PublicDir    string
	K3sStatus    func(*http.Request) map[string]any
	AuthRegister func(*http.ServeMux)

	Services      ControlPlaneServiceRoutes
	Observability ControlPlaneObservabilityRoutes
	Nodes         ControlPlaneNodeRoutes
	Platform      ControlPlanePlatformRoutes
	Compute       ControlPlaneComputeRoutes
	Access        ControlPlaneAccessRoutes
	Directory     ControlPlaneDirectoryRoutes
	Identity      ControlPlaneIdentityRoutes
	Agent         ControlPlaneAgentRoutes
}

type ControlPlaneBase struct {
	PublicDir    string
	K3sStatus    func(*http.Request) map[string]any
	AuthRegister func(*http.ServeMux)
}

type ControlPlaneServiceRoutes struct {
	Templates      http.Handler
	TemplateDetail http.Handler
	DeployValidate http.Handler
	Services       http.Handler
	ServiceRoute   http.Handler
	Tasks          http.Handler
	TaskRoute      http.Handler
}

type ControlPlaneObservabilityRoutes struct {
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

type ControlPlaneNodeRoutes struct {
	JoinToken               http.Handler
	JoinRecords             http.Handler
	DiscoveryScan           http.Handler
	DiscoveryJobs           http.Handler
	DiscoveryJobRoute       http.Handler
	DiscoveryCandidates     http.Handler
	DiscoveryCandidateRoute http.Handler
	Nodes                   http.Handler
	NodeRoute               http.Handler
}

type ControlPlanePlatformRoutes struct {
	DeployOptions          http.Handler
	DeployPlan             http.Handler
	InstallState           http.Handler
	InstallPreflight       http.Handler
	InstallValidateConfig  http.Handler
	InstallComplete        http.Handler
	ServerStatus           http.Handler
	ServerConfig           http.Handler
	ServerPreflight        http.Handler
	ServerPreflightReports http.Handler
	ServerComponents       http.Handler
	BackupsOverview        http.Handler
	Backups                http.Handler
	BackupDetail           http.Handler
	BackupDownload         http.Handler
	BackupPolicy           http.Handler
	RestoreUpload          http.Handler
	RestoreValidate        http.Handler
	RestoreDryRun          http.Handler
	RestoreExecute         http.Handler
	RestoreJobs            http.Handler
	RestoreJobDetail       http.Handler
}

type ControlPlaneComputeRoutes struct {
	TaskTemplates         http.Handler
	SchedulerPolicy       http.Handler
	SchedulerReservations http.Handler
	Pools                 http.Handler
	PoolRoute             http.Handler
	Queues                http.Handler
	QueueRoute            http.Handler
	Quotas                http.Handler
	QuotaRoute            http.Handler
	TasksOverview         http.Handler
	TasksValidate         http.Handler
	Tasks                 http.Handler
	TaskRoute             http.Handler
}

type ControlPlaneAccessRoutes struct {
	Users             http.Handler
	UserRoute         http.Handler
	Roles             http.Handler
	RoleRoute         http.Handler
	PermissionCatalog http.Handler
}

type ControlPlaneDirectoryRoutes struct {
	Settings         http.Handler
	TestConnection   http.Handler
	TestLogin        http.Handler
	RoleMappings     http.Handler
	RoleMappingRoute http.Handler
}

type ControlPlaneIdentityRoutes struct {
	Providers     http.Handler
	ProviderRoute http.Handler
}

type ControlPlaneAgentRoutes struct {
	Register         http.Handler
	K3sJoinConfig    http.Handler
	InstallReports   http.Handler
	Heartbeat        http.Handler
	Metrics          http.Handler
	Accelerators     http.Handler
	Diagnostics      http.Handler
	HardwareTopology http.Handler
}

func BuildControlPlaneHandler(
	base ControlPlaneBase,
	services ControlPlaneServiceRoutes,
	observability ControlPlaneObservabilityRoutes,
	nodes ControlPlaneNodeRoutes,
	platform ControlPlanePlatformRoutes,
	compute ControlPlaneComputeRoutes,
	access ControlPlaneAccessRoutes,
	directory ControlPlaneDirectoryRoutes,
	identity ControlPlaneIdentityRoutes,
	agent ControlPlaneAgentRoutes,
) http.Handler {
	return BuildControlPlaneMux(ControlPlaneRouteSet{
		PublicDir:     base.PublicDir,
		K3sStatus:     base.K3sStatus,
		AuthRegister:  base.AuthRegister,
		Services:      services,
		Observability: observability,
		Nodes:         nodes,
		Platform:      platform,
		Compute:       compute,
		Access:        access,
		Directory:     directory,
		Identity:      identity,
		Agent:         agent,
	})
}

func BuildControlPlaneMux(routes ControlPlaneRouteSet) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		status := map[string]any{"status": "ok", "runtime": "go"}
		if routes.K3sStatus != nil {
			status["k3s_status"] = routes.K3sStatus(r)
		}
		httpapi.WriteJSON(w, http.StatusOK, status)
	})
	if routes.AuthRegister != nil {
		routes.AuthRegister(mux)
	}
	mux.Handle("/api/v1/events/stream", ConnectedEventStreamHandler("go"))

	registerRoute(mux, "/api/v1/service-templates", routes.Services.Templates)
	registerRoute(mux, "/api/v1/service-templates/", routes.Services.TemplateDetail)
	registerRoute(mux, "/api/v1/dashboard/overview", routes.Observability.DashboardOverview)
	registerRoute(mux, "/api/v1/resource-topology", routes.Observability.ResourceTopology)

	registerRoute(mux, "/api/v1/nodes/join-token", routes.Nodes.JoinToken)
	registerRoute(mux, "/api/v1/nodes/join-records", routes.Nodes.JoinRecords)
	registerRoute(mux, "/api/v1/nodes/discovery/scan", routes.Nodes.DiscoveryScan)
	registerRoute(mux, "/api/v1/nodes/discovery/jobs", routes.Nodes.DiscoveryJobs)
	registerRoute(mux, "/api/v1/nodes/discovery/jobs/", routes.Nodes.DiscoveryJobRoute)
	registerRoute(mux, "/api/v1/nodes/discovery/candidates", routes.Nodes.DiscoveryCandidates)
	registerRoute(mux, "/api/v1/nodes/discovery/candidates/", routes.Nodes.DiscoveryCandidateRoute)
	registerRoute(mux, "/api/v1/platform/deploy/options", routes.Platform.DeployOptions)
	registerRoute(mux, "/api/v1/platform/deploy/plan", routes.Platform.DeployPlan)
	registerRoute(mux, "/api/v1/install/state", routes.Platform.InstallState)
	registerRoute(mux, "/api/v1/install/preflight", routes.Platform.InstallPreflight)
	registerRoute(mux, "/api/v1/install/validate-config", routes.Platform.InstallValidateConfig)
	registerRoute(mux, "/api/v1/install/complete", routes.Platform.InstallComplete)
	registerRoute(mux, "/api/v1/platform/server-status", routes.Platform.ServerStatus)
	registerRoute(mux, "/api/v1/platform/server-config", routes.Platform.ServerConfig)
	registerRoute(mux, "/api/v1/platform/server-preflight", routes.Platform.ServerPreflight)
	registerRoute(mux, "/api/v1/platform/server-preflight/reports", routes.Platform.ServerPreflightReports)
	registerRoute(mux, "/api/v1/platform/server-components", routes.Platform.ServerComponents)
	registerRoute(mux, "/api/v1/platform/backups/overview", routes.Platform.BackupsOverview)
	registerRoute(mux, "/api/v1/platform/backups", routes.Platform.Backups)
	registerRoute(mux, "/api/v1/platform/backups/{id}/download", routes.Platform.BackupDownload)
	registerRoute(mux, "/api/v1/platform/backups/{id}", routes.Platform.BackupDetail)
	registerRoute(mux, "/api/v1/platform/backup-policy", routes.Platform.BackupPolicy)
	registerRoute(mux, "/api/v1/platform/restore/upload", routes.Platform.RestoreUpload)
	registerRoute(mux, "/api/v1/platform/restore/validate", routes.Platform.RestoreValidate)
	registerRoute(mux, "/api/v1/platform/restore/dry-run", routes.Platform.RestoreDryRun)
	registerRoute(mux, "/api/v1/platform/restore/execute", routes.Platform.RestoreExecute)
	registerRoute(mux, "/api/v1/platform/restore-jobs", routes.Platform.RestoreJobs)
	registerRoute(mux, "/api/v1/platform/restore-jobs/{id}", routes.Platform.RestoreJobDetail)
	registerRoute(mux, "/api/v1/nodes", routes.Nodes.Nodes)
	registerRoute(mux, "/api/v1/nodes/", routes.Nodes.NodeRoute)

	registerRoute(mux, "/api/v1/alerts", routes.Observability.Alerts)
	registerRoute(mux, "/api/v1/alerts/", routes.Observability.AlertRoute)
	registerRoute(mux, "/api/v1/logs", routes.Observability.Logs)
	registerRoute(mux, "/api/v1/logs/summary", routes.Observability.LogsSummary)
	registerRoute(mux, "/api/v1/ops/workbench", routes.Observability.OpsWorkbench)
	registerRoute(mux, "/api/v1/audit-events/export.csv", routes.Observability.AuditEventsExport)
	registerRoute(mux, "/api/v1/audit-events", routes.Observability.AuditEvents)
	registerRoute(mux, "/api/v1/audit-events/", routes.Observability.AuditEventRoute)

	registerRoute(mux, "/api/v1/services/deploy/validate", routes.Services.DeployValidate)
	registerRoute(mux, "/api/v1/services", routes.Services.Services)
	registerRoute(mux, "/api/v1/services/", routes.Services.ServiceRoute)

	registerRoute(mux, "/api/v1/compute-task-templates", routes.Compute.TaskTemplates)
	registerRoute(mux, "/api/v1/compute-scheduler/policy", routes.Compute.SchedulerPolicy)
	registerRoute(mux, "/api/v1/compute-scheduler/reservations", routes.Compute.SchedulerReservations)
	registerRoute(mux, "/api/v1/compute-pools", routes.Compute.Pools)
	registerRoute(mux, "/api/v1/compute-pools/", routes.Compute.PoolRoute)
	registerRoute(mux, "/api/v1/compute-queues", routes.Compute.Queues)
	registerRoute(mux, "/api/v1/compute-queues/", routes.Compute.QueueRoute)
	registerRoute(mux, "/api/v1/compute-quotas", routes.Compute.Quotas)
	registerRoute(mux, "/api/v1/compute-quotas/", routes.Compute.QuotaRoute)
	registerRoute(mux, "/api/v1/compute-tasks/overview", routes.Compute.TasksOverview)
	registerRoute(mux, "/api/v1/compute-tasks/validate", routes.Compute.TasksValidate)
	registerRoute(mux, "/api/v1/compute-tasks", routes.Compute.Tasks)
	registerRoute(mux, "/api/v1/compute-tasks/", routes.Compute.TaskRoute)

	registerRoute(mux, "/api/v1/tasks", routes.Services.Tasks)
	registerRoute(mux, "/api/v1/tasks/", routes.Services.TaskRoute)
	registerRoute(mux, "/api/v1/users", routes.Access.Users)
	registerRoute(mux, "/api/v1/users/", routes.Access.UserRoute)
	registerRoute(mux, "/api/v1/roles", routes.Access.Roles)
	registerRoute(mux, "/api/v1/roles/", routes.Access.RoleRoute)
	registerRoute(mux, "/api/v1/permission-catalog", routes.Access.PermissionCatalog)
	registerRoute(mux, "/api/v1/directory/settings", routes.Directory.Settings)
	registerRoute(mux, "/api/v1/directory/test-connection", routes.Directory.TestConnection)
	registerRoute(mux, "/api/v1/directory/test-login", routes.Directory.TestLogin)
	registerRoute(mux, "/api/v1/directory/role-mappings", routes.Directory.RoleMappings)
	registerRoute(mux, "/api/v1/directory/role-mappings/", routes.Directory.RoleMappingRoute)
	registerRoute(mux, "/api/v1/identity-providers", routes.Identity.Providers)
	registerRoute(mux, "/api/v1/identity-providers/", routes.Identity.ProviderRoute)

	registerRoute(mux, "/api/agent/v1/register", routes.Agent.Register)
	registerRoute(mux, "/api/agent/v1/k3s-join-config", routes.Agent.K3sJoinConfig)
	registerRoute(mux, "/api/agent/v1/install-reports", routes.Agent.InstallReports)
	registerRoute(mux, "/api/agent/v1/heartbeat", routes.Agent.Heartbeat)
	registerRoute(mux, "/api/agent/v1/metrics", routes.Agent.Metrics)
	registerRoute(mux, "/api/agent/v1/accelerators", routes.Agent.Accelerators)
	registerRoute(mux, "/api/agent/v1/diagnostics", routes.Agent.Diagnostics)
	registerRoute(mux, "/api/agent/v1/hardware-topology", routes.Agent.HardwareTopology)

	RegisterStaticRoutes(mux, routes.PublicDir)
	return CORS(mux)
}

func registerRoute(mux *http.ServeMux, pattern string, handler http.Handler) {
	if mux == nil || handler == nil {
		return
	}
	mux.Handle(pattern, handler)
}

func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("access-control-allow-origin", "*")
		w.Header().Set("access-control-allow-methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		w.Header().Set("access-control-allow-headers", "content-type,authorization,x-workstation-client")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
