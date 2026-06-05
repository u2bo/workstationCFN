import test from "node:test";
import assert from "node:assert/strict";

import { firstAllowedRoute, buildNavItems, selectedMenuKey } from "./app-shell-config.ts";

const permissionCodes = {
  dashboardView: "dashboard:view",
  computePoolsView: "compute-pools:view",
  queuesView: "queues:view",
  computeQuotasView: "compute_quotas:view",
  nodesView: "nodes:view",
  nodesJoin: "nodes:join",
  servicesView: "services:view",
  tasksView: "tasks:view",
  tasksSchedulerView: "tasks:scheduler:view",
  alertsView: "alerts:view",
  logsView: "logs:view",
  opsView: "ops:view",
  usersView: "users:view",
  rolesView: "roles:view"
};

test("selectedMenuKey matches the routes", () => {
  assert.equal(selectedMenuKey("#/alerts"), "alerts");
  assert.equal(selectedMenuKey("#/logs"), "logs");
  assert.equal(selectedMenuKey("#/ops"), "ops");
  assert.equal(selectedMenuKey("#/compute-quotas/demo"), "compute-quotas");
  assert.equal(selectedMenuKey("#/compute-queues/demo"), "compute-queues");
  assert.equal(selectedMenuKey("#/nodes/discovery"), "nodes");
});

test("firstAllowedRoute prefers dashboard and falls back through pages", () => {
  assert.equal(firstAllowedRoute({ permissions: [permissionCodes.dashboardView] }), "#/dashboard");
  assert.equal(firstAllowedRoute({ permissions: [permissionCodes.opsView] }), "#/ops");
  assert.equal(firstAllowedRoute({ permissions: [permissionCodes.logsView] }), "#/logs");
  assert.equal(firstAllowedRoute({ permissions: [] }), "#/login");
});

test("buildNavItems exposes items only when allowed", () => {
  const allItems = buildNavItems({
    permissions: [
      permissionCodes.dashboardView,
      permissionCodes.nodesView,
      permissionCodes.alertsView,
      permissionCodes.logsView,
      permissionCodes.opsView
    ]
  });

  assert.deepEqual(
    allItems.map((item) => item.key),
    ["dashboard", "nodes", "ops-management"]
  );
  assert.deepEqual(allItems.find((item) => item.key === "ops-management")?.children?.map((item) => item.key), ["ops", "alerts", "logs"]);

  const limitedItems = buildNavItems({ permissions: [permissionCodes.nodesView] });
  assert.deepEqual(limitedItems.map((item) => item.key), ["nodes"]);

  const nodeOperatorItems = buildNavItems({ permissions: [permissionCodes.nodesView, permissionCodes.nodesJoin] });
  assert.deepEqual(nodeOperatorItems.map((item) => item.key), ["nodes", "platform"]);

  const joinOnlyItems = buildNavItems({ permissions: [permissionCodes.nodesJoin] });
  assert.deepEqual(joinOnlyItems.map((item) => item.key), ["platform"]);
});

test("buildNavItems uses the updated management labels", () => {
  const items = buildNavItems({
    permissions: [
      permissionCodes.computePoolsView,
      permissionCodes.queuesView,
      permissionCodes.computeQuotasView,
      permissionCodes.nodesView,
      permissionCodes.nodesJoin,
      permissionCodes.tasksSchedulerView,
      permissionCodes.servicesView,
      permissionCodes.tasksView,
      permissionCodes.opsView,
      permissionCodes.alertsView,
      permissionCodes.logsView,
      permissionCodes.usersView,
      permissionCodes.rolesView
    ]
  });

  assert.deepEqual(items.map((item) => item.label), ["算力池化", "队列管理", "节点管理", "平台管理", "调度策略", "额度管理", "服务管理", "任务管理", "运维管理", "系统管理"]);
  assert.deepEqual(items.find((item) => item.key === "ops-management")?.children?.map((item) => item.label), ["运维总览", "告警中心", "日志中心"]);
  assert.deepEqual(items.find((item) => item.key === "system-management")?.children?.map((item) => item.label), ["用户管理", "角色管理"]);
});

test("grouped menu parent icons are distinct from their child page icons", () => {
  const items = buildNavItems({
    permissions: [
      permissionCodes.computePoolsView,
      permissionCodes.queuesView,
      permissionCodes.computeQuotasView,
      permissionCodes.nodesView,
      permissionCodes.tasksSchedulerView,
      permissionCodes.tasksView,
      permissionCodes.opsView,
      permissionCodes.alertsView,
      permissionCodes.logsView,
      permissionCodes.usersView,
      permissionCodes.rolesView
    ]
  });
  const byKey = new Map(items.map((item) => [item.key, item]));
  const opsGroup = byKey.get("ops-management");
  const systemGroup = byKey.get("system-management");

  assert.notEqual(byKey.get("compute-pools")?.icon, byKey.get("nodes")?.icon);
  assert.notEqual(byKey.get("compute-queues")?.icon, byKey.get("nodes")?.icon);
  assert.notEqual(byKey.get("tasks-scheduler-policy")?.icon, byKey.get("tasks")?.icon);
  assert.notEqual(opsGroup?.icon, opsGroup?.children?.find((item) => item.key === "ops")?.icon);
  assert.notEqual(systemGroup?.icon, systemGroup?.children?.find((item) => item.key === "roles")?.icon);
});

test("buildNavItems follows the final MVP menu order for full access", () => {
  const items = buildNavItems({
    permissions: [
      permissionCodes.dashboardView,
      permissionCodes.computePoolsView,
      permissionCodes.queuesView,
      permissionCodes.computeQuotasView,
      permissionCodes.nodesView,
      permissionCodes.nodesJoin,
      permissionCodes.tasksSchedulerView,
      permissionCodes.servicesView,
      permissionCodes.tasksView,
      permissionCodes.opsView,
      permissionCodes.alertsView,
      permissionCodes.logsView,
      permissionCodes.usersView,
      permissionCodes.rolesView
    ]
  });

  assert.deepEqual(
    items.map((item) => item.key),
    ["dashboard", "compute-pools", "compute-queues", "nodes", "platform", "tasks-scheduler-policy", "compute-quotas", "services", "tasks", "ops-management", "system-management"]
  );
});

test("resource topology is available after overview in the main navigation", () => {
  assert.equal(selectedMenuKey("#/topology"), "topology");
  assert.equal(firstAllowedRoute({ permissions: ["topology:view"] }), "#/topology");

  const items = buildNavItems({
    permissions: [
      permissionCodes.dashboardView,
      "topology:view",
      permissionCodes.computePoolsView,
      permissionCodes.queuesView,
      permissionCodes.computeQuotasView,
      permissionCodes.nodesView,
      permissionCodes.nodesJoin,
      permissionCodes.tasksSchedulerView,
      permissionCodes.servicesView,
      permissionCodes.tasksView,
      permissionCodes.opsView,
      permissionCodes.alertsView,
      permissionCodes.logsView,
      permissionCodes.usersView,
      permissionCodes.rolesView
    ]
  });

  assert.deepEqual(
    items.map((item) => item.key),
    ["dashboard", "topology", "compute-pools", "compute-queues", "nodes", "platform", "tasks-scheduler-policy", "compute-quotas", "services", "tasks", "ops-management", "system-management"]
  );
  assert.equal(items[1]?.label, "资源拓扑");
});
