import type { ComputePool, ComputeTask, PlatformAlert, ServiceInstance, WorkstationNode } from "./types";

export type GlobalSearchGroupKey = "nodes" | "services" | "tasks" | "alerts" | "computePools";

export interface GlobalSearchSources {
  nodes?: WorkstationNode[];
  services?: ServiceInstance[];
  computeTasks?: ComputeTask[];
  alerts?: PlatformAlert[];
  computePools?: ComputePool[];
}

export interface GlobalSearchResult {
  key: string;
  group: GlobalSearchGroupKey;
  groupLabel: string;
  title: string;
  description: string;
  route: string;
  searchText: string;
}

export interface GlobalSearchGroup {
  group: GlobalSearchGroupKey;
  groupLabel: string;
  results: GlobalSearchResult[];
}

export interface GlobalHeaderMetrics {
  onlineNodeCount: number | null;
  totalNodeCount: number | null;
  gpuUtilizationPercent: number | null;
  onlineText: string;
  gpuUtilizationText: string;
}

const groupLabels: Record<GlobalSearchGroupKey, string> = {
  nodes: "节点",
  services: "服务",
  tasks: "任务",
  alerts: "告警",
  computePools: "算力池"
};

const groupOrder: GlobalSearchGroupKey[] = ["nodes", "services", "tasks", "alerts", "computePools"];

function text(value: unknown) {
  if (value === null || value === undefined) return "";
  return String(value).trim();
}

function firstText(...values: unknown[]) {
  return values.map(text).find(Boolean) || "-";
}

function compactJoin(values: unknown[]) {
  return values.map(text).filter(Boolean).join(" · ") || "-";
}

function searchable(values: unknown[]) {
  return values.map(text).filter(Boolean).join(" ").toLowerCase();
}

function numberValue(value: unknown) {
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

function isGpuNode(node: WorkstationNode) {
  const gpuCount = numberValue(node.accelerator_summary?.gpu_count);
  if (gpuCount !== null) return gpuCount > 0;
  return text(node.node_type).toLowerCase().includes("gpu");
}

function result(input: Omit<GlobalSearchResult, "groupLabel" | "searchText"> & { searchValues: unknown[] }): GlobalSearchResult {
  return {
    key: `${input.group}:${input.key}`,
    group: input.group,
    groupLabel: groupLabels[input.group],
    title: input.title,
    description: input.description,
    route: input.route,
    searchText: searchable([input.title, input.description, input.route, ...input.searchValues])
  };
}

export function buildGlobalSearchResults(sources: GlobalSearchSources): GlobalSearchResult[] {
  const nodes = (sources.nodes || []).map((node) =>
    result({
      key: node.id,
      group: "nodes",
      title: firstText(node.name, node.hostname, node.ip, node.id),
      description: compactJoin([node.ip, node.status, node.node_role, node.node_type]),
      route: `#/nodes/${node.id}`,
      searchValues: [node.hostname, node.os, node.os_version, node.k8s_node_name, node.pool_name, node.runtime_info]
    })
  );

  const services = (sources.services || []).map((service) =>
    result({
      key: service.id,
      group: "services",
      title: firstText(service.name, service.service_name, service.workload_name, service.id),
      description: compactJoin([service.status, service.health_status, service.node?.name, service.node_id, service.pool_name, service.image]),
      route: `#/services/${service.id}`,
      searchValues: [service.template_id, service.template_type, service.namespace, service.access_url]
    })
  );

  const tasks = (sources.computeTasks || []).map((task) =>
    result({
      key: task.id,
      group: "tasks",
      title: firstText(task.name, task.template_name, task.template_id, task.id),
      description: compactJoin([task.status, task.task_type, task.queue_name, task.pool_name, task.node?.name, task.image]),
      route: `#/tasks/${task.id}`,
      searchValues: [task.template_id, task.runner_type, task.current_step, task.error_code, task.error_message]
    })
  );

  const alerts = (sources.alerts || []).map((alert) =>
    result({
      key: alert.id,
      group: "alerts",
      title: firstText(alert.title, alert.message, alert.id),
      description: compactJoin([alert.severity, alert.status, alert.source_name, alert.message]),
      route: "#/alerts",
      searchValues: [alert.category, alert.source_type, alert.source_id, alert.dedupe_key]
    })
  );

  const computePools = (sources.computePools || []).map((pool) =>
    result({
      key: pool.id,
      group: "computePools",
      title: firstText(pool.name, pool.id),
      description: compactJoin([pool.status, pool.pool_type, pool.description]),
      route: `#/compute-pools/${pool.id}`,
      searchValues: [pool.health, pool.node_count, pool.online_node_count]
    })
  );

  return [...nodes, ...services, ...tasks, ...alerts, ...computePools];
}

export function filterGlobalSearchGroups(sources: GlobalSearchSources, keyword: string, limitPerGroup = 5): GlobalSearchGroup[] {
  const term = text(keyword).toLowerCase();
  const results = buildGlobalSearchResults(sources).filter((item) => !term || item.searchText.includes(term));

  return groupOrder
    .map((group) => ({
      group,
      groupLabel: groupLabels[group],
      results: results.filter((item) => item.group === group).slice(0, limitPerGroup)
    }))
    .filter((group) => group.results.length > 0);
}

export function summarizeGlobalHeaderMetrics(nodes?: WorkstationNode[]): GlobalHeaderMetrics {
  if (!nodes) {
    return {
      onlineNodeCount: null,
      totalNodeCount: null,
      gpuUtilizationPercent: null,
      onlineText: "在线节点 -",
      gpuUtilizationText: "GPU 利用率 -"
    };
  }

  const totalNodeCount = nodes.length;
  const onlineNodeCount = nodes.filter((node) => text(node.status).toLowerCase() === "online").length;
  const gpuUtilizations = nodes
    .filter(isGpuNode)
    .map((node) => numberValue(node.accelerator_summary?.utilization_percent))
    .filter((value): value is number => value !== null);

  const gpuUtilizationPercent = gpuUtilizations.length
    ? Math.round(gpuUtilizations.reduce((sum, value) => sum + value, 0) / gpuUtilizations.length)
    : null;

  return {
    onlineNodeCount,
    totalNodeCount,
    gpuUtilizationPercent,
    onlineText: `在线节点 ${onlineNodeCount}/${totalNodeCount}`,
    gpuUtilizationText: gpuUtilizationPercent === null ? "GPU 利用率 -" : `GPU 利用率 ${gpuUtilizationPercent}%`
  };
}
