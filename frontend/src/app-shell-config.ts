interface UserLike {
  permissions?: string[];
}

const permissionCodes = {
  dashboardView: "dashboard:view",
  topologyView: "topology:view",
  nodesView: "nodes:view",
  nodesJoin: "nodes:join",
  servicesView: "services:view",
  tasksView: "tasks:view",
  tasksSchedulerView: "tasks:scheduler:view",
  computePoolsView: "compute-pools:view",
  queuesView: "queues:view",
  computeQuotasView: "compute_quotas:view",
  platformServerView: "platform.server.view",
  backupView: "backup:view",
  alertsView: "alerts:view",
  logsView: "logs:view",
  auditView: "audit:view",
  auditExport: "audit:export",
  opsView: "ops:view",
  identityProviderView: "identity_provider:view",
  directoryView: "directory:view",
  usersView: "users:view",
  rolesView: "roles:view"
} as const;

export interface NavItemDefinition {
  key: string;
  icon: string;
  label: string;
  route: string;
  children?: NavItemDefinition[];
}

function hasPermission(user: UserLike | null | undefined, permission: string) {
  return Boolean(user?.permissions?.includes(permission));
}

export function selectedMenuKey(hash: string) {
  if (hash.startsWith("#/topology")) return "topology";
  if (hash === "#/platform/backups") return "platform-backups";
  if (hash === "#/platform/server") return "platform-server";
  if (hash === "#/platform/deploy") return "platform-deploy";
  if (hash.startsWith("#/nodes")) return "nodes";
  if (hash.startsWith("#/services")) return "services";
  if (hash === "#/tasks/scheduler-policy") return "tasks-scheduler-policy";
  if (hash.startsWith("#/compute-quotas")) return "compute-quotas";
  if (hash.startsWith("#/tasks")) return "tasks";
  if (hash.startsWith("#/compute-queues")) return "compute-queues";
  if (hash.startsWith("#/compute-pools")) return "compute-pools";
  if (hash.startsWith("#/alerts")) return "alerts";
  if (hash.startsWith("#/logs")) return "logs";
  if (hash.startsWith("#/audit-events")) return "audit-events";
  if (hash.startsWith("#/ops")) return "ops";
  if (hash.startsWith("#/system/identity-providers")) return "identity-providers";
  if (hash.startsWith("#/system/directory")) return "directory";
  if (hash.startsWith("#/users")) return "users";
  if (hash.startsWith("#/roles")) return "roles";
  return "dashboard";
}

export function firstAllowedRoute(user: UserLike | null | undefined) {
  if (hasPermission(user, permissionCodes.dashboardView)) return "#/dashboard";
  if (hasPermission(user, permissionCodes.topologyView)) return "#/topology";
  if (hasPermission(user, permissionCodes.computePoolsView)) return "#/compute-pools";
  if (hasPermission(user, permissionCodes.queuesView)) return "#/compute-queues";
  if (hasPermission(user, permissionCodes.nodesView)) return "#/nodes";
  if (hasPermission(user, permissionCodes.nodesJoin)) return "#/platform/deploy";
  if (hasPermission(user, permissionCodes.platformServerView)) return "#/platform/server";
  if (hasPermission(user, permissionCodes.backupView)) return "#/platform/backups";
  if (hasPermission(user, permissionCodes.tasksSchedulerView)) return "#/tasks/scheduler-policy";
  if (hasPermission(user, permissionCodes.computeQuotasView)) return "#/compute-quotas";
  if (hasPermission(user, permissionCodes.servicesView)) return "#/services";
  if (hasPermission(user, permissionCodes.tasksView)) return "#/tasks/overview";
  if (hasPermission(user, permissionCodes.opsView)) return "#/ops";
  if (hasPermission(user, permissionCodes.alertsView)) return "#/alerts";
  if (hasPermission(user, permissionCodes.logsView)) return "#/logs";
  if (hasPermission(user, permissionCodes.auditView)) return "#/audit-events";
  if (hasPermission(user, permissionCodes.identityProviderView)) return "#/system/identity-providers";
  if (hasPermission(user, permissionCodes.directoryView)) return "#/system/directory";
  if (hasPermission(user, permissionCodes.usersView)) return "#/users";
  if (hasPermission(user, permissionCodes.rolesView)) return "#/roles";
  return "#/login";
}

export function buildNavItems(user: UserLike | null | undefined): NavItemDefinition[] {
  const items: NavItemDefinition[] = [];

  if (hasPermission(user, permissionCodes.dashboardView)) {
    items.push({ key: "dashboard", icon: "dashboard", label: "总览", route: "#/dashboard" });
  }
  if (hasPermission(user, permissionCodes.topologyView)) {
    items.push({ key: "topology", icon: "topology", label: "资源拓扑", route: "#/topology" });
  }
  if (hasPermission(user, permissionCodes.computePoolsView)) {
    items.push({ key: "compute-pools", icon: "compute-pools", label: "算力池化", route: "#/compute-pools" });
  }
  if (hasPermission(user, permissionCodes.queuesView)) {
    items.push({ key: "compute-queues", icon: "compute-queues", label: "队列管理", route: "#/compute-queues" });
  }
  if (hasPermission(user, permissionCodes.nodesView)) {
    items.push({ key: "nodes", icon: "nodes", label: "节点管理", route: "#/nodes" });
  }
  const platformChildren: NavItemDefinition[] = [];
  if (hasPermission(user, permissionCodes.nodesJoin)) {
    platformChildren.push({ key: "platform-deploy", icon: "platform-deploy", label: "接入部署", route: "#/platform/deploy" });
  }
  if (hasPermission(user, permissionCodes.platformServerView)) {
    platformChildren.push({ key: "platform-server", icon: "platform-server", label: "服务状态配置", route: "#/platform/server" });
  }
  if (hasPermission(user, permissionCodes.backupView)) {
    platformChildren.push({ key: "platform-backups", icon: "platform-backups", label: "备份恢复", route: "#/platform/backups" });
  }
  if (platformChildren.length) {
    items.push({ key: "platform", icon: "platform-management", label: "平台管理", route: platformChildren[0].route, children: platformChildren });
  }
  if (hasPermission(user, permissionCodes.tasksSchedulerView)) {
    items.push({ key: "tasks-scheduler-policy", icon: "scheduler-policy", label: "调度策略", route: "#/tasks/scheduler-policy" });
  }
  if (hasPermission(user, permissionCodes.computeQuotasView)) {
    items.push({ key: "compute-quotas", icon: "compute-quotas", label: "额度管理", route: "#/compute-quotas" });
  }
  if (hasPermission(user, permissionCodes.servicesView)) {
    items.push({ key: "services", icon: "services", label: "服务管理", route: "#/services" });
  }
  if (hasPermission(user, permissionCodes.tasksView)) {
    items.push({ key: "tasks", icon: "tasks", label: "任务管理", route: "#/tasks/overview" });
  }
  const opsChildren: NavItemDefinition[] = [];
  if (hasPermission(user, permissionCodes.opsView)) {
    opsChildren.push({ key: "ops", icon: "ops-overview", label: "运维总览", route: "#/ops" });
  }
  if (hasPermission(user, permissionCodes.alertsView)) {
    opsChildren.push({ key: "alerts", icon: "alerts", label: "告警中心", route: "#/alerts" });
  }
  if (hasPermission(user, permissionCodes.logsView)) {
    opsChildren.push({ key: "logs", icon: "logs", label: "日志中心", route: "#/logs" });
  }
  if (hasPermission(user, permissionCodes.auditView)) {
    opsChildren.push({ key: "audit-events", icon: "audit", label: "操作审计", route: "#/audit-events" });
  }
  if (opsChildren.length) {
    items.push({ key: "ops-management", icon: "ops-management", label: "运维管理", route: opsChildren[0].route, children: opsChildren });
  }

  const systemChildren: NavItemDefinition[] = [];
  if (hasPermission(user, permissionCodes.identityProviderView)) {
    systemChildren.push({ key: "identity-providers", icon: "identity-providers", label: "身份提供商", route: "#/system/identity-providers" });
  }
  if (hasPermission(user, permissionCodes.directoryView)) {
    systemChildren.push({ key: "directory", icon: "directory", label: "企业账号", route: "#/system/directory" });
  }
  if (hasPermission(user, permissionCodes.usersView)) {
    systemChildren.push({ key: "users", icon: "users", label: "用户管理", route: "#/users" });
  }
  if (hasPermission(user, permissionCodes.rolesView)) {
    systemChildren.push({ key: "roles", icon: "roles", label: "角色管理", route: "#/roles" });
  }
  if (systemChildren.length) {
    items.push({ key: "system-management", icon: "system-management", label: "系统管理", route: systemChildren[0].route, children: systemChildren });
  }

  return items;
}

export function flattenNavItems(items: NavItemDefinition[]): NavItemDefinition[] {
  return items.flatMap((item) => [item, ...(item.children ? flattenNavItems(item.children) : [])]);
}

export { permissionCodes };
