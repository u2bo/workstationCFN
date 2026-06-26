package iam

import (
	"database/sql"
	"time"
)

type BuiltinRoleSeed struct {
	ID          string
	Code        string
	Name        string
	Description string
	Permissions []string
}

func PermissionCatalog() []string {
	return []string{
		PermissionDashboardView,
		PermissionTopologyView,
		PermissionNodesView,
		PermissionNodesJoin,
		PermissionNodesLabelsUpdate,
		PermissionNodesIsolate,
		PermissionNodesDelete,
		PermissionServicesView,
		PermissionServicesDeploy,
		PermissionServicesAction,
		PermissionServicesDelete,
		PermissionServicesLogsView,
		PermissionTasksView,
		PermissionTasksCreate,
		PermissionTasksCancel,
		PermissionTasksRetry,
		PermissionTasksDelete,
		PermissionTasksLogsView,
		PermissionTasksSchedulerView,
		PermissionTasksSchedulerUpdate,
		PermissionTasksReservationsView,
		PermissionQueuesView,
		PermissionQueuesCreate,
		PermissionQueuesUpdate,
		PermissionQueuesDelete,
		PermissionQueuesPause,
		PermissionQueuesOperateTasks,
		PermissionComputeQuotasView,
		PermissionComputeQuotasCreate,
		PermissionComputeQuotasUpdate,
		PermissionComputeQuotasDelete,
		PermissionComputePoolsView,
		PermissionComputePoolsCreate,
		PermissionComputePoolsUpdate,
		PermissionComputePoolsDelete,
		PermissionComputePoolsNodesUpdate,
		PermissionPlatformServerView,
		PermissionPlatformServerManage,
		PermissionAlertsView,
		PermissionAlertsAcknowledge,
		PermissionAlertsResolve,
		PermissionLogsView,
		PermissionOpsWorkbenchView,
		PermissionAuditView,
		PermissionAuditExport,
		PermissionBackupView,
		PermissionBackupCreate,
		PermissionBackupDownload,
		PermissionBackupDelete,
		PermissionBackupRestore,
		PermissionBackupPolicyUpdate,
		PermissionDirectoryView,
		PermissionDirectoryManage,
		PermissionDirectoryTest,
		PermissionIdentityProviderView,
		PermissionIdentityProviderManage,
		PermissionIdentityProviderTest,
		PermissionUsersView,
		PermissionUsersCreate,
		PermissionUsersUpdate,
		PermissionUsersDelete,
		PermissionUsersDisable,
		PermissionUsersResetPassword,
		PermissionRolesView,
		PermissionRolesCreate,
		PermissionRolesUpdate,
		PermissionRolesDelete,
	}
}

func BuiltinRoles() []BuiltinRoleSeed {
	return []BuiltinRoleSeed{
		{
			ID:          "role_admin",
			Code:        "admin",
			Name:        "管理员",
			Description: "拥有全部控制台权限。",
			Permissions: PermissionCatalog(),
		},
		{
			ID:          "role_operator",
			Code:        "operator",
			Name:        "运维",
			Description: "可管理节点与服务，但不能管理用户和角色。",
			Permissions: []string{
				"dashboard:view",
				"topology:view",
				"nodes:view",
				"nodes:join",
				"nodes:labels:update",
				"nodes:isolate",
				"services:view",
				"services:deploy",
				"services:action",
				"services:logs:view",
				"tasks:view",
				"tasks:create",
				"tasks:cancel",
				"tasks:retry",
				"tasks:logs:view",
				"tasks:scheduler:view",
				"tasks:scheduler:update",
				"tasks:reservations:view",
				"queues:view",
				"queues:create",
				"queues:update",
				"queues:pause",
				"queues:operate_tasks",
				"compute_quotas:view",
				"compute_quotas:create",
				"compute_quotas:update",
				"compute-pools:view",
				"compute-pools:create",
				"compute-pools:update",
				"compute-pools:nodes:update",
				"alerts:view",
				"alerts:ack",
				"alerts:resolve",
				"logs:view",
				"ops:view",
				"audit:view",
				PermissionBackupView,
				PermissionBackupCreate,
			},
		},
		{
			ID:          "role_viewer",
			Code:        "viewer",
			Name:        "只读",
			Description: "只允许查看资源、服务和任务状态。",
			Permissions: []string{
				"dashboard:view",
				"topology:view",
				"nodes:view",
				"services:view",
				"services:logs:view",
				"tasks:view",
				"tasks:logs:view",
				"tasks:scheduler:view",
				"tasks:reservations:view",
				"queues:view",
				"compute_quotas:view",
				"compute-pools:view",
				"alerts:view",
				"logs:view",
				"ops:view",
			},
		},
	}
}

func SeedBuiltinRoles(sqlDB *sql.DB, roles []BuiltinRoleSeed) error {
	now := time.Now().UnixMilli()
	tx, err := sqlDB.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	for _, role := range roles {
		roleExists := true
		var currentVersion int64
		if err = tx.QueryRow(`SELECT permission_version FROM roles WHERE id = ?`, role.ID).Scan(&currentVersion); err != nil {
			if err == sql.ErrNoRows {
				roleExists = false
				currentVersion = 1
			} else {
				return err
			}
		}

		currentPermissions, listErr := listRolePermissionCodes(tx, role.ID)
		if listErr != nil {
			return listErr
		}
		permissionsChanged := roleExists && !SameStringSet(currentPermissions, role.Permissions)
		nextVersion := currentVersion
		if nextVersion < 1 {
			nextVersion = 1
		}
		if permissionsChanged {
			nextVersion++
		}

		if _, err = tx.Exec(`
INSERT INTO roles (id, code, name, description, is_builtin, status, permission_version, created_at, updated_at)
VALUES (?, ?, ?, ?, 1, 'active', 1, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  code = excluded.code,
  name = excluded.name,
  description = excluded.description,
  is_builtin = excluded.is_builtin,
  status = excluded.status,
  permission_version = ?,
  updated_at = excluded.updated_at
`, role.ID, role.Code, role.Name, role.Description, now, now, nextVersion); err != nil {
			return err
		}

		if !roleExists || permissionsChanged {
			if _, err = tx.Exec(`DELETE FROM role_permissions WHERE role_id = ?`, role.ID); err != nil {
				return err
			}
			for _, permissionCode := range role.Permissions {
				if _, err = tx.Exec(`INSERT INTO role_permissions (role_id, permission_code, created_at) VALUES (?, ?, ?)`, role.ID, permissionCode, now); err != nil {
					return err
				}
			}
		}
	}
	return tx.Commit()
}

func listRolePermissionCodes(tx *sql.Tx, roleID string) ([]string, error) {
	rows, err := tx.Query(`SELECT permission_code FROM role_permissions WHERE role_id = ?`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions []string
	for rows.Next() {
		var permissionCode string
		if err := rows.Scan(&permissionCode); err != nil {
			return nil, err
		}
		permissions = append(permissions, permissionCode)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return permissions, nil
}
