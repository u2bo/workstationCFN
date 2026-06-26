package iam

import (
	"net/http"
	"strings"
)

func ComputeTasksPermission(path, method string) string {
	if path == "/api/v1/compute-tasks" && method == http.MethodPost {
		return PermissionTasksCreate
	}
	return PermissionTasksView
}

func ComputeTaskRoutePermission(path, method string) string {
	rest := strings.TrimPrefix(path, "/api/v1/compute-tasks/")
	switch {
	case strings.HasSuffix(rest, "/logs"):
		return PermissionTasksLogsView
	case strings.HasSuffix(rest, "/cancel") && method == http.MethodPost:
		return PermissionTasksCancel
	case strings.HasSuffix(rest, "/retry") && method == http.MethodPost:
		return PermissionTasksRetry
	case method == http.MethodDelete:
		return PermissionTasksDelete
	default:
		return PermissionTasksView
	}
}

func NodesPermission(path, method string) string {
	rest := strings.TrimPrefix(path, "/api/v1/nodes/")
	switch {
	case strings.HasSuffix(rest, "/compute-reservations"):
		return PermissionTasksReservationsView
	case method == http.MethodDelete:
		return PermissionNodesDelete
	case strings.HasSuffix(rest, "/labels") && method == http.MethodPatch:
		return PermissionNodesLabelsUpdate
	case strings.HasSuffix(rest, "/isolate") && method == http.MethodPost:
		return PermissionNodesIsolate
	case strings.HasSuffix(rest, "/restore") && method == http.MethodPost:
		return PermissionNodesIsolate
	default:
		return PermissionNodesView
	}
}

func ServicesPermission(path, method string) string {
	if method == http.MethodPost {
		return PermissionServicesDeploy
	}
	return PermissionServicesView
}

func ServiceRoutePermission(path, method string) string {
	switch {
	case strings.HasSuffix(path, "/logs"):
		return PermissionServicesLogsView
	case strings.HasSuffix(path, "/start"),
		strings.HasSuffix(path, "/stop"),
		strings.HasSuffix(path, "/restart"):
		return PermissionServicesAction
	case method == http.MethodDelete:
		return PermissionServicesDelete
	case strings.HasSuffix(path, "/delete"):
		return PermissionServicesDelete
	default:
		return PermissionServicesView
	}
}

func UsersPermission(path, method string) string {
	rest := strings.TrimPrefix(path, "/api/v1/users/")
	switch {
	case path == "/api/v1/users" && method == http.MethodPost:
		return PermissionUsersCreate
	case method == http.MethodDelete:
		return PermissionUsersDelete
	case method == http.MethodPatch:
		return PermissionUsersUpdate
	case strings.HasSuffix(rest, "/reset-password"):
		return PermissionUsersResetPassword
	case strings.HasSuffix(rest, "/disable"),
		strings.HasSuffix(rest, "/enable"),
		strings.HasSuffix(rest, "/logout-all"):
		return PermissionUsersDisable
	default:
		return PermissionUsersView
	}
}

func RolesPermission(path, method string) string {
	rest := strings.TrimPrefix(path, "/api/v1/roles/")
	switch {
	case path == "/api/v1/roles" && method == http.MethodPost:
		return PermissionRolesCreate
	case strings.HasSuffix(rest, "/clone"):
		return PermissionRolesCreate
	case method == http.MethodPatch:
		return PermissionRolesUpdate
	case method == http.MethodDelete:
		return PermissionRolesDelete
	default:
		return PermissionRolesView
	}
}

func DirectoryPermission(path, method string) string {
	switch {
	case path == "/api/v1/directory/test-connection" && method == http.MethodPost:
		return PermissionDirectoryTest
	case path == "/api/v1/directory/test-login" && method == http.MethodPost:
		return PermissionDirectoryTest
	case method == http.MethodPost,
		method == http.MethodPut,
		method == http.MethodPatch,
		method == http.MethodDelete:
		return PermissionDirectoryManage
	default:
		return PermissionDirectoryView
	}
}

func IdentityProviderPermission(path, method string) string {
	switch {
	case strings.HasSuffix(path, "/test-connection") && method == http.MethodPost:
		return PermissionIdentityProviderTest
	case strings.HasSuffix(path, "/test-login") && method == http.MethodPost:
		return PermissionIdentityProviderTest
	case method == http.MethodPost,
		method == http.MethodPatch,
		method == http.MethodDelete:
		return PermissionIdentityProviderManage
	default:
		return PermissionIdentityProviderView
	}
}

func PlatformServerPermission(path, method string) string {
	switch {
	case path == "/api/v1/platform/server-config" && method == http.MethodPatch:
		return PermissionPlatformServerManage
	case path == "/api/v1/platform/server-preflight" && method == http.MethodPost:
		return PermissionPlatformServerManage
	default:
		return PermissionPlatformServerView
	}
}

func BackupPermission(path string, method string) string {
	switch {
	case strings.HasSuffix(path, "/download") && method == http.MethodGet:
		return PermissionBackupDownload
	case strings.HasPrefix(path, "/api/v1/platform/restore/") && method == http.MethodPost:
		return PermissionBackupRestore
	case strings.Contains(path, "/backup-policy") && method == http.MethodPatch:
		return PermissionBackupPolicyUpdate
	case method == http.MethodPost:
		return PermissionBackupCreate
	case method == http.MethodDelete:
		return PermissionBackupDelete
	default:
		return PermissionBackupView
	}
}
