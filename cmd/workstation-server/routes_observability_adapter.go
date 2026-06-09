package main

import "net/http"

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

func controlPlaneObservabilityRouteBindings(a *app) controlPlaneObservabilityBindings {
	observability := a.observabilityHandlers()
	topology := a.topologyHandlers()
	return controlPlaneObservabilityBindings{
		DashboardOverview: a.withPermission(permDashboardView, observability.HandleDashboardOverview),
		ResourceTopology: a.withPermission(permTopologyView, func(w http.ResponseWriter, r *http.Request, user apiUser) {
			topology.HandleResourceTopology(w, r)
		}),
		Alerts:            a.withPermission(permAlertsView, observability.HandleAlerts),
		AlertRoute:        a.authHandlers().WithAuth(observability.HandleAlertRoute),
		Logs:              a.withPermission(permLogsView, observability.HandlePlatformLogs),
		LogsSummary:       a.withPermission(permLogsView, observability.HandlePlatformLogsSummary),
		OpsWorkbench:      a.withPermission(permOpsWorkbenchView, observability.HandleOpsWorkbench),
		AuditEvents:       a.withPermission(permAuditView, observability.HandleAuditEvents),
		AuditEventRoute:   a.withPermission(permAuditView, observability.HandleAuditEventRoute),
		AuditEventsExport: a.withPermission(permAuditExport, observability.HandleAuditEventsExportCSV),
	}
}
