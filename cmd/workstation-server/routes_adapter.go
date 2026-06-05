package main

import (
	"net/http"

	serverapp "workstation-cfn/internal/server/app"
)

func controlPlaneHandler(a *app) http.Handler {
	auth := a.authHandlers()
	observabilityRoutes := controlPlaneObservabilityRouteBindings(a)
	serviceRoutes := controlPlaneServiceRouteBindings(a)
	accessRoutes := controlPlaneAccessRouteBindings(a)
	nodeRoutes := controlPlaneNodeRouteBindings(a)
	platformRoutes := controlPlanePlatformRouteBindings(a)
	computeRoutes := controlPlaneComputeRouteBindings(a)
	return serverapp.BuildControlPlaneHandler(
		serverapp.ControlPlaneBase{
			PublicDir:    a.publicDir,
			K3sStatus:    a.k3sStatus,
			AuthRegister: auth.RegisterRoutes,
		},
		serviceRoutes.toAppRoutes(),
		observabilityRoutes.toAppRoutes(),
		nodeRoutes.nodeRoutes(),
		platformRoutes.toAppRoutes(),
		computeRoutes.toAppRoutes(),
		accessRoutes.toAppRoutes(),
		nodeRoutes.agentRoutes(),
	)
}
