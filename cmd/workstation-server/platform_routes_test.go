package main

import (
	"net/http"
	"path/filepath"
	"testing"

	serveriam "workstation-cfn/internal/server/iam"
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

func TestControlPlanePlatformRoutesIncludeBackupRestoreHandlers(t *testing.T) {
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
	assertHandlerConfigured(t, routes.BackupsOverview, "BackupsOverview")
	assertHandlerConfigured(t, routes.Backups, "Backups")
	assertHandlerConfigured(t, routes.BackupDetail, "BackupDetail")
	assertHandlerConfigured(t, routes.BackupDownload, "BackupDownload")
	assertHandlerConfigured(t, routes.BackupPolicy, "BackupPolicy")
	assertHandlerConfigured(t, routes.RestoreUpload, "RestoreUpload")
	assertHandlerConfigured(t, routes.RestoreValidate, "RestoreValidate")
	assertHandlerConfigured(t, routes.RestoreDryRun, "RestoreDryRun")
	assertHandlerConfigured(t, routes.RestoreExecute, "RestoreExecute")
	assertHandlerConfigured(t, routes.RestoreJobs, "RestoreJobs")
	assertHandlerConfigured(t, routes.RestoreJobDetail, "RestoreJobDetail")
}

func TestControlPlaneMuxMountsBackupRestoreRoutesWithResolvedPermissions(t *testing.T) {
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
	handler := controlPlaneHandler(a)
	adminToken := bootstrapAdmin(t, handler)

	for _, tc := range []struct {
		method string
		path   string
		body   []byte
	}{
		{method: http.MethodGet, path: "/api/v1/platform/backups/overview"},
		{method: http.MethodGet, path: "/api/v1/platform/backups"},
		{method: http.MethodGet, path: "/api/v1/platform/backup-policy"},
		{method: http.MethodPost, path: "/api/v1/platform/restore/validate", body: []byte(`{}`)},
		{method: http.MethodPost, path: "/api/v1/platform/restore/execute", body: []byte(`{}`)},
	} {
		res := request(t, handler, tc.path, tc.method, adminToken, tc.body)
		if res.Code == http.StatusNotFound {
			t.Fatalf("%s %s should be mounted, got 404 body=%s", tc.method, tc.path, res.Body.String())
		}
	}

	var role managedRolePayload
	postJSON(t, handler, "/api/v1/roles", adminToken, map[string]any{
		"code":        "backup_reader",
		"name":        "Backup Reader",
		"permissions": []string{serveriam.PermissionBackupView},
	}, http.StatusCreated, &role)
	var user managedUserPayload
	postJSON(t, handler, "/api/v1/users", adminToken, map[string]any{
		"username":     "backup-reader",
		"display_name": "Backup Reader",
		"password":     "ChangeMe123!",
		"role_id":      role.ID,
	}, http.StatusCreated, &user)
	readerToken := loginAccessToken(t, handler, "backup-reader", "ChangeMe123!")

	readRes := request(t, handler, "/api/v1/platform/backups/overview", http.MethodGet, readerToken, nil)
	if readRes.Code != http.StatusOK {
		t.Fatalf("expected backup:view user to read backup overview, got %d body=%s", readRes.Code, readRes.Body.String())
	}
	restoreRes := request(t, handler, "/api/v1/platform/restore/execute", http.MethodPost, readerToken, []byte(`{}`))
	if restoreRes.Code != http.StatusForbidden {
		t.Fatalf("expected backup:view-only user to be denied restore execute, got %d body=%s", restoreRes.Code, restoreRes.Body.String())
	}
}

func assertHandlerConfigured(t *testing.T, handler http.Handler, name string) {
	t.Helper()
	if handler == nil {
		t.Fatalf("expected %s handler to be configured", name)
	}
}
