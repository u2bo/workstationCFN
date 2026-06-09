package main

import serverobservability "workstation-cfn/internal/server/observability"

func (a *app) observabilityHandlers() serverobservability.Handlers {
	return serverobservability.Handlers{
		DB:                    a.sqlDB,
		NowMillis:             contextNow,
		NewID:                 mustID,
		AckPermission:         permAlertsAcknowledge,
		ResolvePermission:     permAlertsResolve,
		AuditExportPermission: permAuditExport,
		K3sStatus:             a.k3sStatus,
	}
}
