package main

import (
	"net/http"
	"path/filepath"
	"testing"
)

func TestControlPlanePlatformRoutesIncludeInstallAndServerHandlers(t *testing.T) {
	a, err := newApp(appConfig{
		DBPath:    filepath.Join(t.TempDir(), "workstation.db"),
		PublicDir: filepath.Join("..", "..", "frontend"),
		DryRun:    true,
		K3sChecker: func() k3sCheckResult {
			return k3sCheckResult{OK: true, Status: "ready"}
		},
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { _ = a.Close() })

	routes := controlPlanePlatformRouteBindings(a).toAppRoutes()
	assertHandlerConfigured(t, routes.InstallState, "InstallState")
	assertHandlerConfigured(t, routes.InstallPreflight, "InstallPreflight")
	assertHandlerConfigured(t, routes.InstallValidateConfig, "InstallValidateConfig")
	assertHandlerConfigured(t, routes.InstallComplete, "InstallComplete")
	assertHandlerConfigured(t, routes.ServerStatus, "ServerStatus")
	assertHandlerConfigured(t, routes.ServerConfig, "ServerConfig")
	assertHandlerConfigured(t, routes.ServerPreflight, "ServerPreflight")
	assertHandlerConfigured(t, routes.ServerPreflightReports, "ServerPreflightReports")
	assertHandlerConfigured(t, routes.ServerComponents, "ServerComponents")
}

func assertHandlerConfigured(t *testing.T, handler http.Handler, name string) {
	t.Helper()
	if handler == nil {
		t.Fatalf("expected %s handler to be configured", name)
	}
}
