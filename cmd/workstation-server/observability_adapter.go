package main

import (
	serverobservability "workstation-cfn/internal/server/observability"
	servershared "workstation-cfn/internal/server/shared"
)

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

func (a *app) auditRecorder() servershared.AuditRecorder {
	return serverobservability.DBAuditRecorder{
		DB:        a.sqlDB,
		NowMillis: contextNow,
		NewID:     randomID,
	}
}
