package main

import (
	"net/http"

	serveriam "workstation-cfn/internal/server/iam"
)

type controlPlanePlatformBindings struct {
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
}

func controlPlanePlatformRouteBindings(a *app) controlPlanePlatformBindings {
	bindings := controlPlanePlatformBindings{}
	platform := a.platformHandlers()
	install := a.installHandlers()

	bindings.DeployOptions = a.withPermission(permNodesJoin, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleDeployOptions(w, r)
	})
	bindings.DeployPlan = a.withPermission(permNodesJoin, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleDeployPlan(w, r, user.ID)
	})
	bindings.InstallState = http.HandlerFunc(install.HandleState)
	bindings.InstallPreflight = http.HandlerFunc(install.HandlePreflight)
	bindings.InstallValidateConfig = http.HandlerFunc(install.HandleValidateConfig)
	bindings.InstallComplete = http.HandlerFunc(install.HandleComplete)
	bindings.ServerStatus = a.withResolvedPermission(serveriam.PlatformServerPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleServerStatus(w, r)
	})
	bindings.ServerConfig = a.withResolvedPermission(serveriam.PlatformServerPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleServerConfig(w, r)
	})
	bindings.ServerPreflight = a.withResolvedPermission(serveriam.PlatformServerPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleServerPreflight(w, r)
	})
	bindings.ServerPreflightReports = a.withResolvedPermission(serveriam.PlatformServerPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleServerPreflightReports(w, r)
	})
	bindings.ServerComponents = a.withResolvedPermission(serveriam.PlatformServerPermission, func(w http.ResponseWriter, r *http.Request, user apiUser) {
		platform.HandleServerComponents(w, r)
	})
	return bindings
}
