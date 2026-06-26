import type { ApiUser } from "../types";

export const permissionCodes = {
  dashboardView: "dashboard:view",
  topologyView: "topology:view",
  nodesView: "nodes:view",
  nodesJoin: "nodes:join",
  nodesLabelsUpdate: "nodes:labels:update",
  nodesIsolate: "nodes:isolate",
  nodesDelete: "nodes:delete",
  servicesView: "services:view",
  servicesDeploy: "services:deploy",
  servicesAction: "services:action",
  servicesDelete: "services:delete",
  servicesLogsView: "services:logs:view",
  tasksView: "tasks:view",
  tasksCreate: "tasks:create",
  tasksCancel: "tasks:cancel",
  tasksRetry: "tasks:retry",
  tasksDelete: "tasks:delete",
  tasksLogsView: "tasks:logs:view",
  tasksSchedulerView: "tasks:scheduler:view",
  tasksSchedulerUpdate: "tasks:scheduler:update",
  tasksReservationsView: "tasks:reservations:view",
  computePoolsView: "compute-pools:view",
  computePoolsCreate: "compute-pools:create",
  computePoolsUpdate: "compute-pools:update",
  computePoolsDelete: "compute-pools:delete",
  computePoolsNodesUpdate: "compute-pools:nodes:update",
  platformServerView: "platform.server.view",
  platformServerManage: "platform.server.manage",
  backupView: "backup:view",
  backupCreate: "backup:create",
  backupDownload: "backup:download",
  backupDelete: "backup:delete",
  backupRestore: "backup:restore",
  backupPolicyUpdate: "backup:policy:update",
  queuesView: "queues:view",
  queuesCreate: "queues:create",
  queuesUpdate: "queues:update",
  queuesDelete: "queues:delete",
  queuesPause: "queues:pause",
  queuesOperateTasks: "queues:operate_tasks",
  computeQuotasView: "compute_quotas:view",
  computeQuotasCreate: "compute_quotas:create",
  computeQuotasUpdate: "compute_quotas:update",
  computeQuotasDelete: "compute_quotas:delete",
  alertsView: "alerts:view",
  alertsAcknowledge: "alerts:ack",
  alertsResolve: "alerts:resolve",
  logsView: "logs:view",
  auditView: "audit:view",
  auditExport: "audit:export",
  opsView: "ops:view",
  identityProviderView: "identity_provider:view",
  identityProviderManage: "identity_provider:manage",
  identityProviderTest: "identity_provider:test",
  directoryView: "directory:view",
  directoryManage: "directory:manage",
  directoryTest: "directory:test",
  usersView: "users:view",
  usersCreate: "users:create",
  usersUpdate: "users:update",
  usersDisable: "users:disable",
  usersDelete: "users:delete",
  usersResetPassword: "users:reset_password",
  rolesView: "roles:view",
  rolesCreate: "roles:create",
  rolesUpdate: "roles:update",
  rolesDelete: "roles:delete"
} as const;

export const permissionLabels: Record<string, string> = {
  [permissionCodes.dashboardView]: "查看总览",
  [permissionCodes.topologyView]: "查看资源拓扑",
  [permissionCodes.nodesView]: "查看节点",
  [permissionCodes.nodesJoin]: "接入节点",
  [permissionCodes.nodesLabelsUpdate]: "修改节点标签",
  [permissionCodes.nodesIsolate]: "隔离/恢复节点",
  [permissionCodes.nodesDelete]: "删除节点",
  [permissionCodes.servicesView]: "查看服务",
  [permissionCodes.servicesDeploy]: "部署服务",
  [permissionCodes.servicesAction]: "启停/重启服务",
  [permissionCodes.servicesDelete]: "删除服务",
  [permissionCodes.servicesLogsView]: "查看服务日志",
  [permissionCodes.tasksView]: "查看任务",
  [permissionCodes.tasksCreate]: "创建算力任务",
  [permissionCodes.tasksCancel]: "取消算力任务",
  [permissionCodes.tasksRetry]: "重试算力任务",
  [permissionCodes.tasksDelete]: "删除算力任务",
  [permissionCodes.tasksLogsView]: "查看算力任务日志",
  [permissionCodes.alertsView]: "查看告警",
  [permissionCodes.alertsAcknowledge]: "确认告警",
  [permissionCodes.alertsResolve]: "恢复告警",
  [permissionCodes.logsView]: "查看日志中心",
  [permissionCodes.auditView]: "查看操作审计",
  [permissionCodes.auditExport]: "导出操作审计",
  [permissionCodes.opsView]: "查看运维管理",
  [permissionCodes.identityProviderView]: "查看身份提供商",
  [permissionCodes.identityProviderManage]: "管理身份提供商",
  [permissionCodes.identityProviderTest]: "测试身份提供商",
  [permissionCodes.directoryView]: "查看企业账号",
  [permissionCodes.directoryManage]: "管理企业账号配置",
  [permissionCodes.directoryTest]: "测试企业目录连接",
  [permissionCodes.usersView]: "查看用户",
  [permissionCodes.usersCreate]: "创建用户",
  [permissionCodes.usersUpdate]: "编辑用户",
  [permissionCodes.usersDisable]: "禁用用户/强制下线",
  [permissionCodes.usersDelete]: "删除用户",
  [permissionCodes.usersResetPassword]: "重置密码",
  [permissionCodes.rolesView]: "查看角色",
  [permissionCodes.rolesCreate]: "创建角色",
  [permissionCodes.rolesUpdate]: "编辑角色",
  [permissionCodes.rolesDelete]: "删除角色",
  [permissionCodes.tasksSchedulerView]: "查看调度策略",
  [permissionCodes.tasksSchedulerUpdate]: "修改调度策略",
  [permissionCodes.tasksReservationsView]: "查看资源预留",
  [permissionCodes.computePoolsView]: "查看算力池",
  [permissionCodes.computePoolsCreate]: "创建算力池",
  [permissionCodes.computePoolsUpdate]: "编辑算力池",
  [permissionCodes.computePoolsDelete]: "删除算力池",
  [permissionCodes.computePoolsNodesUpdate]: "调整算力池节点",
  [permissionCodes.platformServerView]: "查看服务状态配置",
  [permissionCodes.platformServerManage]: "修改服务状态配置",
  [permissionCodes.queuesView]: "查看队列",
  [permissionCodes.queuesCreate]: "创建队列",
  [permissionCodes.queuesUpdate]: "编辑队列",
  [permissionCodes.queuesDelete]: "删除队列",
  [permissionCodes.queuesPause]: "暂停/恢复队列",
  [permissionCodes.queuesOperateTasks]: "调整队列任务",
  [permissionCodes.computeQuotasView]: "查看额度管理",
  [permissionCodes.computeQuotasCreate]: "创建额度规则",
  [permissionCodes.computeQuotasUpdate]: "编辑额度规则",
  [permissionCodes.computeQuotasDelete]: "删除额度规则",
  [permissionCodes.backupView]: "查看备份恢复",
  [permissionCodes.backupCreate]: "创建备份",
  [permissionCodes.backupDownload]: "下载备份",
  [permissionCodes.backupDelete]: "删除备份",
  [permissionCodes.backupRestore]: "执行恢复",
  [permissionCodes.backupPolicyUpdate]: "修改备份策略"
};

export const permissionGroupLabels: Record<string, string> = {
  dashboard: "总览",
  topology: "资源拓扑",
  "compute-pools": "算力池化",
  queues: "队列管理",
  nodes: "节点管理",
  platform: "平台管理",
  "tasks-scheduler-policy": "调度策略",
  compute_quotas: "额度管理",
  services: "服务管理",
  tasks: "任务管理",
  ops: "运维总览",
  alerts: "告警中心",
  logs: "日志中心",
  audit: "操作审计",
  identity_provider: "身份提供商",
  directory: "企业账号",
  users: "用户管理",
  roles: "角色管理",
  other: "其他"
};

export const permissionGroupOrder = [
  "dashboard",
  "topology",
  "compute-pools",
  "queues",
  "nodes",
  "platform",
  "tasks-scheduler-policy",
  "compute_quotas",
  "services",
  "tasks",
  "ops",
  "alerts",
  "logs",
  "audit",
  "identity_provider",
  "directory",
  "users",
  "roles",
  "other"
] as const;

export interface PermissionGroupRow {
  group: string;
  label: string;
  permissions: string[];
}

const permissionCodeOrder: string[] = Object.values(permissionCodes);

export function permissionGroupKey(permission: string) {
  if (permission === permissionCodes.nodesJoin) return "platform";
  if (permission.startsWith("platform.server.")) return "platform";
  if (permission.startsWith("backup:")) return "platform";
  if (permission.startsWith("tasks:scheduler") || permission === permissionCodes.tasksReservationsView) return "tasks-scheduler-policy";
  if (permission.startsWith("audit:")) return "audit";
  if (permission.startsWith("directory:")) return "directory";
  return permission.split(":")[0] || "other";
}

export function hasPermission(user: ApiUser | null | undefined, permission: string) {
  return Boolean(user?.permissions?.includes(permission));
}

export function hasAnyPermission(user: ApiUser | null | undefined, permissions: string[]) {
  return permissions.some((permission) => hasPermission(user, permission));
}

export function hasAllPermissions(user: ApiUser | null | undefined, permissions: string[]) {
  return permissions.every((permission) => hasPermission(user, permission));
}

export function permissionLabel(permission: string) {
  return permissionLabels[permission] || permission;
}

export function groupPermissions(permissions: string[]) {
  return permissions.reduce<Record<string, string[]>>((groups, permission) => {
    const group = permissionGroupKey(permission);
    if (!groups[group]) groups[group] = [];
    groups[group].push(permission);
    return groups;
  }, {});
}

export function permissionGroupRows(permissions: string[]): PermissionGroupRow[] {
  const groups = groupPermissions(permissions);
  const orderedGroups = [
    ...permissionGroupOrder.filter((group) => groups[group]?.length),
    ...Object.keys(groups).filter((group) => !permissionGroupOrder.includes(group as (typeof permissionGroupOrder)[number])).sort()
  ];
  return orderedGroups.map((group) => ({
    group,
    label: permissionGroupLabels[group] || group,
    permissions: groups[group].sort((a, b) => {
      const aIndex = permissionCodeOrder.indexOf(a);
      const bIndex = permissionCodeOrder.indexOf(b);
      if (aIndex === -1 && bIndex === -1) return a.localeCompare(b);
      if (aIndex === -1) return 1;
      if (bIndex === -1) return -1;
      return aIndex - bIndex;
    })
  }));
}
