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
	directoryRoutes := controlPlaneDirectoryRouteBindings(a)
	identityRoutes := controlPlaneIdentityRouteBindings(a)
	return serverapp.BuildControlPlaneHandler(
		serverapp.ControlPlaneBase{
			PublicDir: a.publicDir,
			K3sStatus: a.k3sStatus,
			AuthRegister: func(mux *http.ServeMux) {
				auth.RegisterRoutes(mux)
				a.directoryHandlers().RegisterPublicRoutes(mux)
				a.identityHandlers().RegisterPublicRoutes(mux)
			},
		},
		serviceRoutes.toAppRoutes(),
		observabilityRoutes.toAppRoutes(),
		nodeRoutes.nodeRoutes(),
		platformRoutes.toAppRoutes(),
		computeRoutes.toAppRoutes(),
		accessRoutes.toAppRoutes(),
		directoryRoutes.toAppRoutes(),
		identityRoutes.toAppRoutes(),
		nodeRoutes.agentRoutes(),
	)
}
