package iam

import (
	"net/http"
	"testing"
)

func TestComputeTasksPermission(t *testing.T) {
	if got := ComputeTasksPermission("/api/v1/compute-tasks", http.MethodGet); got != PermissionTasksView {
		t.Fatalf("view permission = %q", got)
	}
	if got := ComputeTasksPermission("/api/v1/compute-tasks", http.MethodPost); got != PermissionTasksCreate {
		t.Fatalf("create permission = %q", got)
	}
}

func TestComputeTaskRoutePermission(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		method string
		want   string
	}{
		{name: "detail defaults to view", path: "/api/v1/compute-tasks/task-1", method: http.MethodGet, want: PermissionTasksView},
		{name: "logs route", path: "/api/v1/compute-tasks/task-1/logs", method: http.MethodGet, want: PermissionTasksLogsView},
		{name: "cancel route", path: "/api/v1/compute-tasks/task-1/cancel", method: http.MethodPost, want: PermissionTasksCancel},
		{name: "retry route", path: "/api/v1/compute-tasks/task-1/retry", method: http.MethodPost, want: PermissionTasksRetry},
		{name: "delete route", path: "/api/v1/compute-tasks/task-1", method: http.MethodDelete, want: PermissionTasksDelete},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ComputeTaskRoutePermission(tc.path, tc.method); got != tc.want {
				t.Fatalf("permission = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNodesPermission(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		method string
		want   string
	}{
		{name: "list defaults to view", path: "/api/v1/nodes", method: http.MethodGet, want: PermissionNodesView},
		{name: "reservation view", path: "/api/v1/nodes/node-1/compute-reservations", method: http.MethodGet, want: PermissionTasksReservationsView},
		{name: "delete node", path: "/api/v1/nodes/node-1", method: http.MethodDelete, want: PermissionNodesDelete},
		{name: "labels patch", path: "/api/v1/nodes/node-1/labels", method: http.MethodPatch, want: PermissionNodesLabelsUpdate},
		{name: "isolate", path: "/api/v1/nodes/node-1/isolate", method: http.MethodPost, want: PermissionNodesIsolate},
		{name: "restore", path: "/api/v1/nodes/node-1/restore", method: http.MethodPost, want: PermissionNodesIsolate},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := NodesPermission(tc.path, tc.method); got != tc.want {
				t.Fatalf("permission = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestServicesPermission(t *testing.T) {
	if got := ServicesPermission("/api/v1/services", http.MethodGet); got != PermissionServicesView {
		t.Fatalf("view permission = %q", got)
	}
	if got := ServicesPermission("/api/v1/services", http.MethodPost); got != PermissionServicesDeploy {
		t.Fatalf("deploy permission = %q", got)
	}
}

func TestServiceRoutePermission(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		method string
		want   string
	}{
		{name: "detail defaults to view", path: "/api/v1/services/svc-1", method: http.MethodGet, want: PermissionServicesView},
		{name: "logs route", path: "/api/v1/services/svc-1/logs", method: http.MethodGet, want: PermissionServicesLogsView},
		{name: "start action", path: "/api/v1/services/svc-1/start", method: http.MethodPost, want: PermissionServicesAction},
		{name: "stop action", path: "/api/v1/services/svc-1/stop", method: http.MethodPost, want: PermissionServicesAction},
		{name: "restart action", path: "/api/v1/services/svc-1/restart", method: http.MethodPost, want: PermissionServicesAction},
		{name: "delete method", path: "/api/v1/services/svc-1", method: http.MethodDelete, want: PermissionServicesDelete},
		{name: "delete suffix", path: "/api/v1/services/svc-1/delete", method: http.MethodPost, want: PermissionServicesDelete},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ServiceRoutePermission(tc.path, tc.method); got != tc.want {
				t.Fatalf("permission = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUsersPermission(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		method string
		want   string
	}{
		{name: "list defaults to view", path: "/api/v1/users", method: http.MethodGet, want: PermissionUsersView},
		{name: "create user", path: "/api/v1/users", method: http.MethodPost, want: PermissionUsersCreate},
		{name: "delete user", path: "/api/v1/users/user-1", method: http.MethodDelete, want: PermissionUsersDelete},
		{name: "patch user", path: "/api/v1/users/user-1", method: http.MethodPatch, want: PermissionUsersUpdate},
		{name: "reset password", path: "/api/v1/users/user-1/reset-password", method: http.MethodPost, want: PermissionUsersResetPassword},
		{name: "disable user", path: "/api/v1/users/user-1/disable", method: http.MethodPost, want: PermissionUsersDisable},
		{name: "enable user", path: "/api/v1/users/user-1/enable", method: http.MethodPost, want: PermissionUsersDisable},
		{name: "logout all", path: "/api/v1/users/user-1/logout-all", method: http.MethodPost, want: PermissionUsersDisable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := UsersPermission(tc.path, tc.method); got != tc.want {
				t.Fatalf("permission = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRolesPermission(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		method string
		want   string
	}{
		{name: "list defaults to view", path: "/api/v1/roles", method: http.MethodGet, want: PermissionRolesView},
		{name: "create role", path: "/api/v1/roles", method: http.MethodPost, want: PermissionRolesCreate},
		{name: "clone role", path: "/api/v1/roles/role-1/clone", method: http.MethodPost, want: PermissionRolesCreate},
		{name: "patch role", path: "/api/v1/roles/role-1", method: http.MethodPatch, want: PermissionRolesUpdate},
		{name: "delete role", path: "/api/v1/roles/role-1", method: http.MethodDelete, want: PermissionRolesDelete},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := RolesPermission(tc.path, tc.method); got != tc.want {
				t.Fatalf("permission = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDirectoryPermission(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		method string
		want   string
	}{
		{name: "settings view", path: "/api/v1/directory/settings", method: http.MethodGet, want: PermissionDirectoryView},
		{name: "settings update", path: "/api/v1/directory/settings", method: http.MethodPut, want: PermissionDirectoryManage},
		{name: "mappings list", path: "/api/v1/directory/role-mappings", method: http.MethodGet, want: PermissionDirectoryView},
		{name: "mappings create", path: "/api/v1/directory/role-mappings", method: http.MethodPost, want: PermissionDirectoryManage},
		{name: "mappings patch", path: "/api/v1/directory/role-mappings/map-1", method: http.MethodPatch, want: PermissionDirectoryManage},
		{name: "mappings delete", path: "/api/v1/directory/role-mappings/map-1", method: http.MethodDelete, want: PermissionDirectoryManage},
		{name: "connection test", path: "/api/v1/directory/test-connection", method: http.MethodPost, want: PermissionDirectoryTest},
		{name: "login test", path: "/api/v1/directory/test-login", method: http.MethodPost, want: PermissionDirectoryTest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DirectoryPermission(tc.path, tc.method); got != tc.want {
				t.Fatalf("permission = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestIdentityProviderPermission(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		method string
		want   string
	}{
		{name: "list providers", path: "/api/v1/identity-providers", method: http.MethodGet, want: PermissionIdentityProviderView},
		{name: "create provider", path: "/api/v1/identity-providers", method: http.MethodPost, want: PermissionIdentityProviderManage},
		{name: "provider detail", path: "/api/v1/identity-providers/idp-1", method: http.MethodGet, want: PermissionIdentityProviderView},
		{name: "update provider", path: "/api/v1/identity-providers/idp-1", method: http.MethodPatch, want: PermissionIdentityProviderManage},
		{name: "delete provider", path: "/api/v1/identity-providers/idp-1", method: http.MethodDelete, want: PermissionIdentityProviderManage},
		{name: "test connection", path: "/api/v1/identity-providers/idp-1/test-connection", method: http.MethodPost, want: PermissionIdentityProviderTest},
		{name: "list mappings", path: "/api/v1/identity-providers/idp-1/mappings", method: http.MethodGet, want: PermissionIdentityProviderView},
		{name: "create mapping", path: "/api/v1/identity-providers/idp-1/mappings", method: http.MethodPost, want: PermissionIdentityProviderManage},
		{name: "update mapping", path: "/api/v1/identity-providers/idp-1/mappings/map-1", method: http.MethodPatch, want: PermissionIdentityProviderManage},
		{name: "delete mapping", path: "/api/v1/identity-providers/idp-1/mappings/map-1", method: http.MethodDelete, want: PermissionIdentityProviderManage},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IdentityProviderPermission(tc.path, tc.method); got != tc.want {
				t.Fatalf("permission = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPlatformServerPermission(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		method string
		want   string
	}{
		{name: "status view", path: "/api/v1/platform/server-status", method: http.MethodGet, want: PermissionPlatformServerView},
		{name: "config view", path: "/api/v1/platform/server-config", method: http.MethodGet, want: PermissionPlatformServerView},
		{name: "config patch", path: "/api/v1/platform/server-config", method: http.MethodPatch, want: PermissionPlatformServerManage},
		{name: "manual preflight", path: "/api/v1/platform/server-preflight", method: http.MethodPost, want: PermissionPlatformServerManage},
		{name: "reports view", path: "/api/v1/platform/server-preflight/reports", method: http.MethodGet, want: PermissionPlatformServerView},
		{name: "components view", path: "/api/v1/platform/server-components", method: http.MethodGet, want: PermissionPlatformServerView},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := PlatformServerPermission(tc.path, tc.method); got != tc.want {
				t.Fatalf("permission = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBackupPermission(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		method string
		want   string
	}{
		{name: "list backups", path: "/api/v1/platform/backups", method: http.MethodGet, want: PermissionBackupView},
		{name: "create backup", path: "/api/v1/platform/backups", method: http.MethodPost, want: PermissionBackupCreate},
		{name: "download backup", path: "/api/v1/platform/backups/backup_1/download", method: http.MethodGet, want: PermissionBackupDownload},
		{name: "delete backup", path: "/api/v1/platform/backups/backup_1", method: http.MethodDelete, want: PermissionBackupDelete},
		{name: "update policy", path: "/api/v1/platform/backup-policy", method: http.MethodPatch, want: PermissionBackupPolicyUpdate},
		{name: "upload restore file", path: "/api/v1/platform/restore/upload", method: http.MethodPost, want: PermissionBackupRestore},
		{name: "validate restore", path: "/api/v1/platform/restore/validate", method: http.MethodPost, want: PermissionBackupRestore},
		{name: "dry run restore", path: "/api/v1/platform/restore/dry-run", method: http.MethodPost, want: PermissionBackupRestore},
		{name: "execute restore", path: "/api/v1/platform/restore/execute", method: http.MethodPost, want: PermissionBackupRestore},
		{name: "list restore jobs", path: "/api/v1/platform/restore-jobs", method: http.MethodGet, want: PermissionBackupView},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := BackupPermission(tc.path, tc.method); got != tc.want {
				t.Fatalf("permission = %q, want %q", got, tc.want)
			}
		})
	}
}
