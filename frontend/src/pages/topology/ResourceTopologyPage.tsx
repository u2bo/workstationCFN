import { Alert, Button, Card, Drawer, Empty, Segmented, Select, Space, Switch, Tag, Tooltip, Typography } from "antd";
import { CompressOutlined, ReloadOutlined } from "@ant-design/icons";
import {
  Background,
  Controls,
  Handle,
  MarkerType,
  MiniMap,
  Position,
  ReactFlow,
  useEdgesState,
  useNodesState,
  type Edge,
  type Node,
  type NodeProps,
  type NodeTypes,
  type NodeMouseHandler,
  type OnNodeDrag,
  type ReactFlowInstance
} from "@xyflow/react";
import "@xyflow/react/dist/style.css";
import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../api/client";
import { PageHeader } from "../../components/PageHeader";
import { StatusTag } from "../../components/StatusTag";
import type {
  ComputePool,
  ComputeQueue,
  PlatformAlert,
  ResourceTopologyNode,
  ResourceTopologyResponse,
  ResourceTopologyService,
  ResourceTopologyTask
} from "../../types";
import { formatComputeReservationSummary, valueOrDash } from "../../utils/format";

type TopologyKind = "pool" | "queue" | "quota" | "node" | "service" | "task" | "reservation" | "alert";
type TopologyViewMode = "diagram" | "list";

interface DiagramPoolGroup {
  pool: ComputePool;
  nodes: ResourceTopologyNode[];
  services: ResourceTopologyService[];
  tasks: ResourceTopologyTask[];
  alertCount: number;
  offlineNodeCount: number;
  runningTaskCount: number;
  queuedTaskCount: number;
  gpuCount: number;
  usagePercent: number;
}

type TopologyFlowNodeKind = "platform" | "pool" | "workstation";
type TopologyFlowNodeType = "topologyPlatformNode" | "topologyPoolNode" | "topologyWorkstationNode";

interface TopologyFlowNodeData extends Record<string, unknown> {
  kind: TopologyFlowNodeKind;
  title: string;
  subtitle?: string;
  status?: string;
  metrics: string[];
  tone?: string;
  tooltip?: string;
  objectKind?: TopologyKind;
  objectId?: string;
  onOpen?: (kind: TopologyKind, id: string) => void;
}

type TopologyFlowNode = Node<TopologyFlowNodeData, TopologyFlowNodeType>;
type TopologyFlowEdge = Edge;

const topologyLayoutStorageKey = "workstation-cfn:resource-topology-layout:v3";
const topologyStartY = 100;
const topologyGroupGap = 70;
const topologyNodeSpacing = 156;
const topologyGroupMinHeight = 250;
const topologyFitViewOptions = { padding: 0.36, maxZoom: 0.72 };
const topologyEdgeStyle = {
  normal: { stroke: "#6f8f79", strokeWidth: 2 },
  warning: { stroke: "#b85b55", strokeWidth: 2.4 },
  highlight: { stroke: "#2677d9", strokeWidth: 3 }
};

interface SelectedTopologyObject {
  kind: TopologyKind;
  id: string;
  title: string;
  status?: string;
  fields: Array<[string, ReactNode]>;
}

const emptyTopology: ResourceTopologyResponse = {
  summary: {},
  pools: [],
  queues: [],
  quota_policies: [],
  nodes: [],
  services: [],
  tasks: [],
  reservations: [],
  alerts: [],
  edges: []
};

function normalize(value?: unknown) {
  return String(value || "").toLowerCase();
}

function numeric(value: unknown) {
  if (typeof value === "number" && Number.isFinite(value)) return value;
  if (typeof value === "string" && value.trim() !== "") {
    const parsed = Number(value);
    if (Number.isFinite(parsed)) return parsed;
  }
  return 0;
}

function formatPercent(value: unknown) {
  const number = numeric(value);
  return number > 0 ? `${number.toFixed(0)}%` : "-";
}

function statusMatches(status: unknown, statusFilter: string) {
  return statusFilter === "all" || normalize(status) === statusFilter;
}

function isNodeAbnormal(node: ResourceTopologyNode) {
  const status = normalize(node.status);
  const schedulerStatus = normalize(node.scheduler_status?.status);
  const topologyStatus = hardwareTopologyStatus(node);
  return (
    ["offline", "abnormal", "isolated", "missing", "unavailable"].includes(status) ||
    node.scheduling_state === "isolated" ||
    schedulerStatus === "unavailable" ||
    schedulerStatus === "not_ready" ||
    schedulerStatus === "missing" ||
    ["failed", "expired"].includes(topologyStatus) ||
    (node.node_role === "worker" && node.k8s_ready === false)
  );
}

function isServiceAbnormal(service: ResourceTopologyService) {
  const status = normalize(service.status);
  const health = normalize(service.health_status);
  return Boolean(service.last_error) || ["abnormal", "failed", "stopped"].includes(status) || ["failing", "failed", "unhealthy", "abnormal"].includes(health);
}

function isTaskAbnormal(task: ResourceTopologyTask) {
  const status = normalize(task.status);
  return Boolean(task.error_code || task.error_message) || ["blocked", "failed", "canceled"].includes(status);
}

function isQueueAbnormal(queue: ComputeQueue) {
  return normalize(queue.status) === "paused" || numeric(queue.blocked_task_count) > 0 || numeric(queue.failed_task_count) > 0;
}

function isAlertActive(alert: PlatformAlert) {
  return normalize(alert.status) !== "resolved";
}

function groupBy<T>(items: T[], keyFn: (item: T) => string | undefined) {
  return items.reduce<Record<string, T[]>>((groups, item) => {
    const key = keyFn(item) || "";
    if (!groups[key]) groups[key] = [];
    groups[key].push(item);
    return groups;
  }, {});
}

function relatedAlerts(alertsBySource: Record<string, PlatformAlert[]>, kind: string, id?: string) {
  if (!id) return [];
  return alertsBySource[`${kind}:${id}`] || [];
}

function poolTitle(pool?: Pick<ComputePool, "name" | "id"> | null) {
  return pool?.name || pool?.id || "未分配算力池";
}

function nodeGPUCount(node: ResourceTopologyNode) {
  return numeric(node.accelerator_summary?.gpu_count) || numeric(node.accelerator_summary?.count);
}

function hardwareTopologyStatus(node: ResourceTopologyNode) {
  return normalize(node.hardware_topology_summary?.status);
}

function topologyStatusText(node: ResourceTopologyNode) {
  return node.hardware_topology_summary?.status || "-";
}

function topologyNetworkText(node: ResourceTopologyNode) {
  const summary = node.hardware_topology_summary;
  if (!summary) return "-";
  return `高速网卡 ${numeric(summary.high_speed_nic_count)} / RDMA ${summary.rdma_capable ? "是" : "否"}`;
}

const poolAdmissionMaintenanceCode = "POOL_IN_MAINTENANCE";
const poolAdmissionNotSchedulableCode = "POOL_NOT_SCHEDULABLE";

function poolAllowedTaskText(pool: ComputePool) {
  const count = pool.allowed_task_types?.length || 0;
  return count > 0 ? `${count} 类任务` : "全部任务";
}

function poolTopologySubtitle(group: DiagramPoolGroup) {
  const defaultQueue = group.pool.default_queue_id ? `默认队列 ${group.pool.default_queue_id}` : "未绑定默认队列";
  return `${group.nodes.length} 台工作站 · ${group.gpuCount} GPU · ${defaultQueue} · ${poolAllowedTaskText(group.pool)}`;
}

function topologyPoolTone(group: DiagramPoolGroup) {
  if (!group.pool.resource_model) return { text: "资源模型未知", tone: "disabled" };
  if (group.pool.admission_status && !group.pool.admission_status.allowed) {
    if (group.pool.admission_status.reason_code === poolAdmissionMaintenanceCode) {
      return { text: group.pool.admission_status.message || "维护窗口中", tone: "warning" };
    }
    if (group.pool.admission_status.reason_code === poolAdmissionNotSchedulableCode) {
      return { text: group.pool.admission_status.message || "关闭调度", tone: "danger" };
    }
    return { text: group.pool.admission_status.reason_code || "准入失败", tone: "danger" };
  }
  if (group.pool.admission_status?.allowed) return { text: `可调度 ${numeric(group.pool.schedulable_node_count)} 台`, tone: "online" };
  const poolStatus = normalize(group.pool.status);
  if (["disabled", "paused", "isolated", "unavailable"].includes(poolStatus)) return { text: "不可调度", tone: "disabled" };
  if (group.alertCount > 0) return { text: `告警 ${group.alertCount} 个`, tone: "danger" };
  if (group.offlineNodeCount > 0) return { text: `离线节点 ${group.offlineNodeCount} 台`, tone: "offline" };
  if (group.queuedTaskCount > 0) return { text: `等待调度 ${group.queuedTaskCount} 个`, tone: "warning" };
  if (group.runningTaskCount > 0) return { text: `运行任务 ${group.runningTaskCount} 个`, tone: "running" };
  return { text: `空闲节点 ${numeric(group.pool.schedulable_node_count)} 台`, tone: "online" };
}

function topologyNodeTone(node: ResourceTopologyNode) {
  const status = normalize(node.status);
  const schedulerStatus = normalize(node.scheduler_status?.status);
  const topologyStatus = hardwareTopologyStatus(node);
  if (["isolated", "disabled"].includes(status) || node.scheduling_state === "isolated") return "disabled";
  if (["offline", "missing", "unavailable"].includes(status) || ["missing", "unavailable"].includes(schedulerStatus)) return "offline";
  if (["failed", "expired"].includes(topologyStatus)) return "danger";
  if (["partial"].includes(topologyStatus)) return "warning";
  if (isNodeAbnormal(node)) return "danger";
  if (["online", "running", "ready"].includes(status) || node.k8s_ready === true) return "online";
  return "normal";
}

function topologyGroupHeight(group: DiagramPoolGroup) {
  const nodeCount = Math.max(group.nodes.length, 1);
  return Math.max(topologyGroupMinHeight, (nodeCount - 1) * topologyNodeSpacing + 170);
}

function readStoredTopologyLayout() {
  if (typeof window === "undefined") return {};
  try {
    const raw = window.localStorage.getItem(topologyLayoutStorageKey);
    if (!raw) return {};
    const parsed = JSON.parse(raw) as Record<string, { x: number; y: number }>;
    return Object.fromEntries(
      Object.entries(parsed).filter(([, position]) => Number.isFinite(position?.x) && Number.isFinite(position?.y))
    ) as Record<string, { x: number; y: number }>;
  } catch {
    return {};
  }
}

function persistTopologyLayout(nodes: TopologyFlowNode[]) {
  if (typeof window === "undefined") return;
  const layout = Object.fromEntries(nodes.map((node) => [node.id, node.position]));
  window.localStorage.setItem(topologyLayoutStorageKey, JSON.stringify(layout));
}

function topologyFlowPosition(id: string, fallback: { x: number; y: number }, storedLayout: Record<string, { x: number; y: number }>) {
  return storedLayout[id] || fallback;
}

function TopologyFlowNodeCard({ data }: NodeProps<TopologyFlowNode>) {
  const clickable = data.objectKind && data.objectId && data.onOpen;
  const card = (
    <div className={`topology-flow-node topology-flow-node-${data.kind} topology-flow-node-${data.tone || "normal"}`}>
      <Handle type="target" position={Position.Left} className="topology-flow-handle topology-flow-handle-target" isConnectable={false} />
      <Handle type="source" position={Position.Right} className="topology-flow-handle topology-flow-handle-source" isConnectable={false} />
      <div className="topology-flow-node-head">
        {clickable ? (
          <button type="button" className="topology-flow-node-title nodrag" onClick={() => data.onOpen?.(data.objectKind!, data.objectId!)}>
            {data.title}
          </button>
        ) : (
          <strong className="topology-flow-node-title">{data.title}</strong>
        )}
        {data.status ? <StatusTag status={data.status} /> : null}
      </div>
      {data.subtitle ? <div className="topology-flow-node-subtitle">{data.subtitle}</div> : null}
      <div className="topology-flow-node-metrics">
        {data.metrics.map((metric) => (
          <span key={metric}>{metric}</span>
        ))}
      </div>
    </div>
  );
  return data.tooltip ? <Tooltip title={data.tooltip}>{card}</Tooltip> : card;
}

function isTopologyObjectSelected(kind: TopologyFlowNodeKind, objectKind: TopologyKind | undefined, objectId: string | undefined, selectedTopologyIDs: Set<string>) {
  if (kind === "platform") return selectedTopologyIDs.has("platform:control-plane");
  if (!objectKind || !objectId) return false;
  return selectedTopologyIDs.has(`${objectKind}:${objectId}`);
}

const nodeTypes = {
  topologyPlatformNode: TopologyFlowNodeCard,
  topologyPoolNode: TopologyFlowNodeCard,
  topologyWorkstationNode: TopologyFlowNodeCard
} satisfies NodeTypes;

function buildTopologyFlow(
  groups: DiagramPoolGroup[],
  storedLayout: Record<string, { x: number; y: number }>,
  onOpen: (kind: TopologyKind, id: string) => void,
  selectedTopologyIDs: Set<string>
) {
  const platformX = 80;
  const poolX = 500;
  const nodeX = 900;
  const groupLayouts = groups.map((group) => ({ group, height: topologyGroupHeight(group), y: 0 }));
  let cursorY = topologyStartY;
  groupLayouts.forEach((layout) => {
    layout.y = cursorY;
    cursorY += layout.height + topologyGroupGap;
  });
  const contentHeight = Math.max(topologyGroupMinHeight, cursorY - topologyStartY - topologyGroupGap);
  const platformY = topologyStartY + Math.max(0, contentHeight - 120) * 0.5;
  const nodes: TopologyFlowNode[] = [
    {
      id: "platform:control-plane",
      type: "topologyPlatformNode",
      position: topologyFlowPosition("platform:control-plane", { x: platformX, y: platformY }, storedLayout),
      draggable: false,
      selectable: false,
      sourcePosition: Position.Right,
      targetPosition: Position.Left,
      className: selectedTopologyIDs.has("platform:control-plane") ? "topology-flow-node-selected" : undefined,
      data: {
        kind: "platform",
        title: "统一纳管与调度平台",
        subtitle: "设备发现 · 资源监控 · 任务队列 · 策略调度",
        status: "running",
        metrics: ["控制面固定", "拖动画布查看关系"]
      }
    }
  ];
  const edges: TopologyFlowEdge[] = [];

  groupLayouts.forEach(({ group, y: groupY }) => {
    const poolID = `pool:${group.pool.id}`;
    const poolY = groupY + Math.max(0, (Math.max(group.nodes.length, 1) - 1) * topologyNodeSpacing * 0.5);
    const tone = topologyPoolTone(group);
    const poolObjectKind = group.pool.id === "unassigned" ? undefined : "pool";
    const poolObjectId = group.pool.id === "unassigned" ? undefined : group.pool.id;
    const poolSelected = isTopologyObjectSelected("pool", poolObjectKind, poolObjectId, selectedTopologyIDs);
    nodes.push({
      id: poolID,
      type: "topologyPoolNode",
      position: topologyFlowPosition(poolID, { x: poolX, y: poolY }, storedLayout),
      sourcePosition: Position.Right,
      targetPosition: Position.Left,
      className: poolSelected ? "topology-flow-node-selected" : undefined,
      data: {
        kind: "pool",
        title: poolTitle(group.pool),
        subtitle: poolTopologySubtitle(group),
        status: group.pool.status,
        tone: tone.tone,
        tooltip: group.pool.admission_status?.message,
        objectKind: poolObjectKind,
        objectId: poolObjectId,
        onOpen,
        metrics: [tone.text, `任务 ${group.tasks.length}`]
      }
    });
    const platformPoolHighlighted = selectedTopologyIDs.size > 0 && selectedTopologyIDs.has("platform:control-plane") && selectedTopologyIDs.has(poolID);
    edges.push({
      id: `platform:control-plane->${poolID}`,
      source: "platform:control-plane",
      target: poolID,
      animated: group.runningTaskCount > 0 || group.queuedTaskCount > 0,
      type: "smoothstep",
      className: platformPoolHighlighted ? "topology-flow-edge-highlight" : group.alertCount > 0 || group.offlineNodeCount > 0 ? "topology-flow-edge-warning" : "topology-flow-edge-normal",
      style: platformPoolHighlighted ? topologyEdgeStyle.highlight : group.alertCount > 0 || group.offlineNodeCount > 0 ? topologyEdgeStyle.warning : topologyEdgeStyle.normal,
      markerEnd: { type: MarkerType.ArrowClosed }
    });

    group.nodes.forEach((node, nodeIndex) => {
      const nodeID = `node:${node.id}`;
      const nodeY = groupY + nodeIndex * topologyNodeSpacing;
      const abnormal = isNodeAbnormal(node);
      const nodeSelected = isTopologyObjectSelected("workstation", "node", node.id, selectedTopologyIDs);
      nodes.push({
        id: nodeID,
        type: "topologyWorkstationNode",
        position: topologyFlowPosition(nodeID, { x: nodeX, y: nodeY }, storedLayout),
        sourcePosition: Position.Right,
        targetPosition: Position.Left,
        className: nodeSelected ? "topology-flow-node-selected" : undefined,
        data: {
          kind: "workstation",
          title: node.name,
          subtitle: `${node.ip || "-"} · ${node.node_role || "-"} · ${node.node_type || "-"}`,
          status: node.status,
          tone: topologyNodeTone(node),
          objectKind: "node",
          objectId: node.id,
          onOpen,
          metrics: [
            `CPU ${formatPercent(node.resource_summary?.cpu_usage_percent)}`,
            `内存 ${formatPercent(node.resource_summary?.memory_usage_percent)}`,
            `GPU ${nodeGPUCount(node)}`,
            `拓扑 ${topologyStatusText(node)}`
          ]
        }
      });
      const poolNodeHighlighted = selectedTopologyIDs.size > 0 && selectedTopologyIDs.has(poolID) && selectedTopologyIDs.has(nodeID);
      edges.push({
        id: `${poolID}->${nodeID}`,
        source: poolID,
        target: nodeID,
        type: "smoothstep",
        className: poolNodeHighlighted ? "topology-flow-edge-highlight" : abnormal ? "topology-flow-edge-warning" : "topology-flow-edge-normal",
        style: poolNodeHighlighted ? topologyEdgeStyle.highlight : abnormal ? topologyEdgeStyle.warning : topologyEdgeStyle.normal,
        markerEnd: { type: MarkerType.ArrowClosed }
      });
    });
  });

  return { nodes, edges };
}

export function ResourceTopologyPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const [selectedKind, setSelectedKind] = useState<TopologyKind | "">("");
  const [selectedId, setSelectedId] = useState("");
  const [viewMode, setViewMode] = useState<TopologyViewMode>("diagram");
  const [poolFilter, setPoolFilter] = useState("all");
  const [statusFilter, setStatusFilter] = useState("all");
  const [abnormalOnly, setAbnormalOnly] = useState(false);
  const [flowNodes, setFlowNodes, onNodesChange] = useNodesState<TopologyFlowNode>([]);
  const [flowEdges, setFlowEdges, onEdgesChange] = useEdgesState<TopologyFlowEdge>([]);
  const [flowInstance, setFlowInstance] = useState<ReactFlowInstance<TopologyFlowNode, TopologyFlowEdge> | null>(null);
  const topologyInitialViewApplied = useRef(false);
  const storedTopologyLayout = useMemo(() => readStoredTopologyLayout(), []);

  const topologyQuery = useQuery({ queryKey: ["resource-topology"], queryFn: apiClient.resourceTopology });
  const topology = topologyQuery.data || emptyTopology;

  const poolById = useMemo(() => new Map(topology.pools.map((pool) => [pool.id, pool])), [topology.pools]);
  const nodeById = useMemo(() => new Map(topology.nodes.map((node) => [node.id, node])), [topology.nodes]);
  const serviceById = useMemo(() => new Map(topology.services.map((service) => [service.id, service])), [topology.services]);
  const taskById = useMemo(() => new Map(topology.tasks.map((task) => [task.id, task])), [topology.tasks]);
  const queueById = useMemo(() => new Map(topology.queues.map((queue) => [queue.id, queue])), [topology.queues]);
  const quotaById = useMemo(() => new Map(topology.quota_policies.map((quota) => [quota.id, quota])), [topology.quota_policies]);
  const reservationById = useMemo(() => new Map(topology.reservations.map((reservation) => [reservation.id, reservation])), [topology.reservations]);
  const alertById = useMemo(() => new Map(topology.alerts.map((alert) => [alert.id, alert])), [topology.alerts]);

  const servicesByNode = useMemo(() => groupBy(topology.services, (service) => service.node_id), [topology.services]);
  const tasksByNode = useMemo(() => groupBy(topology.tasks, (task) => task.node_id), [topology.tasks]);
  const alertsBySource = useMemo(() => groupBy(topology.alerts.filter(isAlertActive), (alert) => `${alert.source_type}:${alert.source_id || ""}`), [topology.alerts]);

  const selectObject = useCallback((kind: TopologyKind, id: string) => {
    setSelectedKind(kind);
    setSelectedId(id);
  }, []);

  const filteredQueues = useMemo(
    () =>
      topology.queues.filter((queue) => {
        if (poolFilter !== "all" && queue.compute_pool_id && queue.compute_pool_id !== poolFilter) return false;
        if (statusFilter !== "all" && !statusMatches(queue.status, statusFilter)) return false;
        if (abnormalOnly && !isQueueAbnormal(queue)) return false;
        return true;
      }),
    [abnormalOnly, poolFilter, statusFilter, topology.queues]
  );

  const filteredQuotas = useMemo(
    () =>
      topology.quota_policies.filter((quota) => {
        if (poolFilter !== "all" && quota.pool_id && quota.pool_id !== poolFilter) return false;
        if (statusFilter !== "all" && !statusMatches(quota.status, statusFilter)) return false;
        if (abnormalOnly && normalize(quota.status) === "active") return false;
        return true;
      }),
    [abnormalOnly, poolFilter, statusFilter, topology.quota_policies]
  );

  const filteredPools = useMemo(() => {
    const basePools = topology.pools.map((pool) => ({
      pool,
      nodes: topology.nodes.filter((node) => node.pool_id === pool.id)
    }));
    const unassignedNodes = topology.nodes.filter((node) => !node.pool_id);
    if (unassignedNodes.length) {
      basePools.push({
        pool: { id: "unassigned", name: "未分配算力池", pool_type: "mixed", status: "active" },
        nodes: unassignedNodes
      } as { pool: ComputePool; nodes: ResourceTopologyNode[] });
    }

    return basePools
      .filter(({ pool }) => poolFilter === "all" || pool.id === poolFilter)
      .map(({ pool, nodes }) => {
        const visibleNodes = nodes.filter((node) => {
          const nodeServices = servicesByNode[node.id] || [];
          const nodeTasks = tasksByNode[node.id] || [];
          const nodeAlerts = relatedAlerts(alertsBySource, "node", node.id);
          const childAlerts = [
            ...nodeServices.flatMap((service) => relatedAlerts(alertsBySource, "service", service.id)),
            ...nodeTasks.flatMap((task) => [...relatedAlerts(alertsBySource, "task", task.id), ...relatedAlerts(alertsBySource, "compute_task", task.id)])
          ];
          const statusVisible =
            statusFilter === "all" ||
            statusMatches(node.status, statusFilter) ||
            nodeServices.some((service) => statusMatches(service.status, statusFilter) || statusMatches(service.health_status, statusFilter)) ||
            nodeTasks.some((task) => statusMatches(task.status, statusFilter));
          const abnormalVisible =
            !abnormalOnly ||
            isNodeAbnormal(node) ||
            nodeServices.some(isServiceAbnormal) ||
            nodeTasks.some(isTaskAbnormal) ||
            nodeAlerts.length > 0 ||
            childAlerts.length > 0;
          return statusVisible && abnormalVisible;
        });
        return { pool, nodes: visibleNodes };
      })
      .filter(({ nodes }) => nodes.length > 0 || (!abnormalOnly && statusFilter === "all"));
  }, [abnormalOnly, alertsBySource, poolFilter, servicesByNode, statusFilter, tasksByNode, topology.nodes, topology.pools]);

  const diagramPoolGroups = useMemo<DiagramPoolGroup[]>(
    () =>
      filteredPools.map(({ pool, nodes }) => {
        const nodeIDs = new Set(nodes.map((node) => node.id));
        const services = topology.services.filter((service) => service.pool_id === pool.id || (service.node_id ? nodeIDs.has(service.node_id) : false));
        const tasks = topology.tasks.filter((task) => task.pool_id === pool.id || (task.node_id ? nodeIDs.has(task.node_id) : false));
        const nodeAlerts = nodes.flatMap((node) => relatedAlerts(alertsBySource, "node", node.id));
        const serviceAlerts = services.flatMap((service) => relatedAlerts(alertsBySource, "service", service.id));
        const taskAlerts = tasks.flatMap((task) => [...relatedAlerts(alertsBySource, "task", task.id), ...relatedAlerts(alertsBySource, "compute_task", task.id)]);
        const alertCount = nodeAlerts.length + serviceAlerts.length + taskAlerts.length;
        const offlineNodeCount = nodes.filter(isNodeAbnormal).length;
        const runningTaskCount = tasks.filter((task) => normalize(task.status) === "running").length;
        const queuedTaskCount = tasks.filter((task) => ["queued", "scheduling", "blocked"].includes(normalize(task.status))).length;
        const gpuCount = numeric(pool.resource_model?.gpu_count) || numeric(pool.total_gpu_count) || nodes.reduce((total, node) => total + nodeGPUCount(node), 0);
        const reservedGPUCount = numeric(pool.reserved_gpu_count);
        const activeWorkloadCount = runningTaskCount + services.filter((service) => normalize(service.status) === "running").length;
        const capacity = Math.max(gpuCount || nodes.length, 1);
        const usagePercent = Math.min(100, Math.round(((gpuCount ? reservedGPUCount : activeWorkloadCount) / capacity) * 100));
        return {
          pool,
          nodes,
          services,
          tasks,
          alertCount,
          offlineNodeCount,
          runningTaskCount,
          queuedTaskCount,
          gpuCount,
          usagePercent
        };
      }),
    [alertsBySource, filteredPools, topology.services, topology.tasks]
  );
  const selectedTopologyIDs = useMemo(() => {
    const ids = new Set<string>();
    if (!selectedKind || !selectedId) return ids;
    const addPlatform = () => ids.add("platform:control-plane");
    const addPool = (poolID?: string) => ids.add(`pool:${poolID || "unassigned"}`);
    const addNode = (nodeID?: string) => {
      if (!nodeID) return;
      ids.add(`node:${nodeID}`);
      addPool(nodeById.get(nodeID)?.pool_id);
    };
    addPlatform();
    if (selectedKind === "pool") {
      addPool(selectedId);
      topology.nodes.filter((node) => (node.pool_id || "unassigned") === selectedId).forEach((node) => ids.add(`node:${node.id}`));
    }
    if (selectedKind === "node") addNode(selectedId);
    if (selectedKind === "service") {
      const service = serviceById.get(selectedId);
      addPool(service?.pool_id);
      addNode(service?.node_id);
    }
    if (selectedKind === "task") {
      const task = taskById.get(selectedId);
      addPool(task?.pool_id);
      addNode(task?.node_id);
    }
    return ids;
  }, [nodeById, selectedId, selectedKind, serviceById, taskById, topology.nodes]);
  const topologyFlow = useMemo(
    () => buildTopologyFlow(diagramPoolGroups, storedTopologyLayout, selectObject, selectedTopologyIDs),
    [diagramPoolGroups, selectObject, selectedTopologyIDs, storedTopologyLayout]
  );

  useEffect(() => {
    setFlowNodes((currentNodes) => {
      const currentPositionByID = new Map(currentNodes.map((node) => [node.id, node.position]));
      return topologyFlow.nodes.map((node) => ({
        ...node,
        position: currentPositionByID.get(node.id) || node.position
      }));
    });
    setFlowEdges(topologyFlow.edges);
  }, [setFlowEdges, setFlowNodes, topologyFlow.edges, topologyFlow.nodes]);

  useEffect(() => {
    if (viewMode !== "diagram" || !flowInstance || topologyInitialViewApplied.current) return;
    if (!topologyQuery.data && !topologyQuery.isError) return;
    topologyInitialViewApplied.current = true;
    window.setTimeout(() => {
      void flowInstance.fitView({ ...topologyFitViewOptions, duration: 160 });
    }, 0);
  }, [flowInstance, topologyQuery.data, topologyQuery.isError, viewMode]);

  const selectedObject = useMemo<SelectedTopologyObject | null>(() => {
    if (!selectedKind || !selectedId) return null;
    if (selectedKind === "pool") {
      const pool = poolById.get(selectedId);
      if (!pool) return null;
      return {
        kind: "pool",
        id: pool.id,
        title: pool.name,
        status: pool.status,
        fields: [
          ["类型", pool.pool_type],
          ["准入", pool.admission_status?.allowed ? "可调度" : pool.admission_status?.message || pool.admission_status?.reason_code || "-"],
          ["默认队列", pool.default_queue_id || "-"],
          ["允许任务", poolAllowedTaskText(pool)],
          ["节点", valueOrDash(pool.node_count)],
          ["可调度", valueOrDash(pool.schedulable_node_count)],
          ["资源模型", `GPU ${valueOrDash(pool.resource_model?.gpu_count ?? pool.total_gpu_count)} / NPU ${valueOrDash(pool.resource_model?.npu_count ?? pool.total_npu_count)}`],
          ["资源预留", formatComputeReservationSummary(pool)]
        ]
      };
    }
    if (selectedKind === "queue") {
      const queue = queueById.get(selectedId);
      if (!queue) return null;
      return {
        kind: "queue",
        id: queue.id,
        title: queue.name,
        status: queue.status,
        fields: [
          ["优先级", queue.priority],
          ["最大并发", queue.max_active_tasks || "不限制"],
          ["绑定算力池", queue.compute_pool_id ? poolTitle(poolById.get(queue.compute_pool_id)) : "全局"],
          ["阻塞任务", valueOrDash(queue.blocked_task_count)]
        ]
      };
    }
    if (selectedKind === "quota") {
      const quota = quotaById.get(selectedId);
      if (!quota) return null;
      return {
        kind: "quota",
        id: quota.id,
        title: quota.name,
        status: quota.status,
        fields: [
          ["对象", `${quota.subject_type}:${quota.subject_name || quota.subject_id}`],
          ["范围", quota.scope_type],
          ["队列", quota.queue_name || quota.queue_id || "-"],
          ["算力池", quota.pool_name || quota.pool_id || "-"]
        ]
      };
    }
    if (selectedKind === "node") {
      const node = nodeById.get(selectedId);
      if (!node) return null;
      return {
        kind: "node",
        id: node.id,
        title: node.name,
        status: node.status,
        fields: [
          ["IP", valueOrDash(node.ip)],
          ["角色", valueOrDash(node.node_role)],
          ["类型", valueOrDash(node.node_type)],
          ["调度器", node.scheduler_status?.status || "-"],
          ["CPU", formatPercent(node.resource_summary?.cpu_usage_percent)],
          ["拓扑", topologyStatusText(node)],
          ["高速网卡/RDMA", topologyNetworkText(node)],
          ["内存", formatPercent(node.resource_summary?.memory_usage_percent)],
          ["算力池", node.pool_name || "-"]
        ]
      };
    }
    if (selectedKind === "service") {
      const service = serviceById.get(selectedId);
      if (!service) return null;
      return {
        kind: "service",
        id: service.id,
        title: service.name,
        status: service.status,
        fields: [
          ["模板", service.template_type],
          ["健康", <StatusTag status={service.health_status} />],
          ["节点", nodeById.get(service.node_id || "")?.name || service.node_id || "-"],
          ["镜像", service.image],
          ["错误", service.last_error || "-"]
        ]
      };
    }
    if (selectedKind === "task") {
      const task = taskById.get(selectedId);
      if (!task) return null;
      return {
        kind: "task",
        id: task.id,
        title: task.name,
        status: task.status,
        fields: [
          ["类型", task.task_type],
          ["队列", task.queue_name || task.queue_id || "-"],
          ["节点", task.node?.name || task.node_id || "-"],
          ["资源", formatComputeReservationSummary(task.reservation_summary || task.reservation)],
          ["阻塞/错误", task.error_message || task.error_code || "-"]
        ]
      };
    }
    if (selectedKind === "reservation") {
      const reservation = reservationById.get(selectedId);
      if (!reservation) return null;
      return {
        kind: "reservation",
        id: reservation.id,
        title: `资源预留 ${reservation.id}`,
        status: reservation.status,
        fields: [
          ["任务", taskById.get(reservation.task_id)?.name || reservation.task_id],
          ["节点", nodeById.get(reservation.node_id)?.name || reservation.node_id],
          ["资源", formatComputeReservationSummary(reservation)],
          ["原因", reservation.reason || "-"]
        ]
      };
    }
    const alert = alertById.get(selectedId);
    if (!alert) return null;
    return {
      kind: "alert",
      id: alert.id,
      title: alert.title,
      status: alert.status,
      fields: [
        ["级别", <StatusTag status={alert.severity} />],
        ["来源", `${alert.source_type}:${alert.source_name || alert.source_id || "-"}`],
        ["内容", alert.message],
        ["最近出现", valueOrDash(alert.last_seen_at)]
      ]
    };
  }, [alertById, nodeById, poolById, quotaById, queueById, reservationById, selectedId, selectedKind, serviceById, taskById]);

  const jumpToSelectedObject = () => {
    if (!selectedObject) return;
    if (selectedObject.kind === "node") navigate(`#/nodes/${selectedObject.id}`);
    if (selectedObject.kind === "service") navigate(`#/services/${selectedObject.id}`);
    if (selectedObject.kind === "task") navigate(`#/tasks/${selectedObject.id}`);
    if (selectedObject.kind === "pool") navigate(`#/compute-pools/${selectedObject.id}`);
    if (selectedObject.kind === "queue") navigate(`#/compute-queues/${selectedObject.id}`);
    if (selectedObject.kind === "quota") navigate(`#/compute-quotas/${selectedObject.id}`);
    if (selectedObject.kind === "alert") navigate("#/alerts");
  };

  const refresh = () => queryClient.invalidateQueries({ queryKey: ["resource-topology"] });
  const summary = topology.summary || {};
  const summaryItems = [
    ["算力池", summary.pool_count || 0],
    ["在线节点 / 可调度", `${summary.online_node_count || 0} / ${summary.schedulable_node_count || 0}`],
    ["GPU 预留", `${summary.reserved_gpu_count || 0} / ${summary.total_gpu_count || 0}`],
    ["拓扑就绪", `${summary.topology_ready_node_count || 0} / ${summary.online_node_count || 0}`],
    ["高速网卡 / RDMA", `${summary.high_speed_nic_count || 0} / ${summary.rdma_capable_node_count || 0}`],
    ["服务异常", `${summary.abnormal_service_count || 0} / ${summary.service_count || 0}`],
    ["运行任务", summary.running_task_count || 0],
    ["排队/阻塞", `${summary.queued_task_count || 0} / ${summary.blocked_task_count || 0}`],
    ["告警", summary.alert_count || 0]
  ];

  const handleNodeDragStop = useCallback<OnNodeDrag<TopologyFlowNode>>(
    (_event, draggedNode) => {
      setFlowNodes((currentNodes) => {
        const nextNodes = currentNodes.map((node) => (node.id === draggedNode.id ? { ...node, position: draggedNode.position } : node));
        persistTopologyLayout(nextNodes);
        return nextNodes;
      });
    },
    [setFlowNodes]
  );

  const handleFlowNodeClick = useCallback<NodeMouseHandler<TopologyFlowNode>>(
    (_event, node) => {
      if (node.data.objectKind && node.data.objectId) {
        selectObject(node.data.objectKind, node.data.objectId);
      }
    },
    [selectObject]
  );

  const resetDiagramLayout = useCallback(() => {
    if (typeof window !== "undefined") {
      window.localStorage.removeItem(topologyLayoutStorageKey);
    }
    setFlowNodes(topologyFlow.nodes);
    window.setTimeout(() => {
      void flowInstance?.fitView({ ...topologyFitViewOptions, duration: 240 });
    }, 0);
  }, [flowInstance, setFlowNodes, topologyFlow.nodes]);

  return (
    <>
      <PageHeader
        title="资源拓扑"
        subtitle="从算力池、队列、节点、服务、任务、额度和告警之间的关系定位资源占用与异常。"
        actions={
          <Button icon={<ReloadOutlined />} onClick={refresh} loading={topologyQuery.isFetching}>
            刷新
          </Button>
        }
      />

      <div className="topology-summary-grid">
        {summaryItems.map(([label, value]) => (
          <Card key={label} className="topology-summary-card">
            <Typography.Text type="secondary">{label}</Typography.Text>
            <Typography.Title level={4}>{value}</Typography.Title>
          </Card>
        ))}
      </div>

      <Card className="surface-card topology-toolbar">
        <Space wrap size={16}>
          <Segmented
            value={viewMode}
            onChange={(value) => setViewMode(value as TopologyViewMode)}
            options={[
              { value: "diagram", label: "拓扑图" },
              { value: "list", label: "列表" }
            ]}
          />
          <Select
            value={poolFilter}
            onChange={setPoolFilter}
            style={{ minWidth: 220 }}
            options={[{ label: "全部算力池", value: "all" }, ...topology.pools.map((pool) => ({ label: pool.name, value: pool.id }))]}
          />
          <Select
            value={statusFilter}
            onChange={setStatusFilter}
            style={{ minWidth: 180 }}
            options={[
              { label: "全部状态", value: "all" },
              { label: "在线/运行", value: "online" },
              { label: "运行中", value: "running" },
              { label: "排队中", value: "queued" },
              { label: "异常/失败", value: "failed" },
              { label: "阻塞", value: "blocked" },
              { label: "不可用", value: "unavailable" }
            ]}
          />
          <Space>
            <Switch checked={abnormalOnly} onChange={setAbnormalOnly} />
            <Typography.Text>只看异常</Typography.Text>
          </Space>
        </Space>
      </Card>

      {topologyQuery.isError ? (
        <Alert
          type="error"
          showIcon
          message="资源拓扑加载失败"
          description={topologyQuery.error instanceof Error ? topologyQuery.error.message : "请稍后重试"}
          action={<Button onClick={refresh}>重试</Button>}
        />
      ) : null}

      {viewMode === "diagram" ? (
        <div className="topology-diagram-canvas">
          <div className="topology-flow-toolbar">
            <Typography.Text type="secondary">拖动算力池或节点调整视图，滚轮缩放，空白处拖动画布。</Typography.Text>
            <Button icon={<CompressOutlined />} onClick={resetDiagramLayout}>
              重置布局
            </Button>
          </div>
          <ReactFlow<TopologyFlowNode, TopologyFlowEdge>
            nodes={flowNodes}
            edges={flowEdges}
            nodeTypes={nodeTypes}
            onNodesChange={onNodesChange}
            onEdgesChange={onEdgesChange}
            onNodeClick={handleFlowNodeClick}
            onNodeDragStop={handleNodeDragStop}
            onInit={setFlowInstance}
            fitView
            fitViewOptions={topologyFitViewOptions}
            minZoom={0.35}
            maxZoom={1.6}
            nodesDraggable
            nodesConnectable={false}
            elementsSelectable
            proOptions={{ hideAttribution: true }}
          >
            <Background color="#dce8dc" gap={28} />
            <MiniMap pannable zoomable nodeStrokeWidth={3} />
            <Controls position="bottom-right" />
          </ReactFlow>
        </div>
      ) : (
        <div className="topology-list-view">
          <div className="topology-context-row">
            <Card className="topology-context-card" title="队列">
              {filteredQueues.length ? (
                <Space wrap>
                  {filteredQueues.map((queue) => (
                    <button key={queue.id} type="button" className="topology-chip" onClick={() => selectObject("queue", queue.id)}>
                      <span>{queue.name}</span>
                      <StatusTag status={queue.status} />
                      <span>P{queue.priority}</span>
                    </button>
                  ))}
                </Space>
              ) : (
                <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无队列" />
              )}
            </Card>
            <Card className="topology-context-card" title="额度">
              {filteredQuotas.length ? (
                <Space wrap>
                  {filteredQuotas.map((quota) => (
                    <button key={quota.id} type="button" className="topology-chip" onClick={() => selectObject("quota", quota.id)}>
                      <span>{quota.name}</span>
                      <StatusTag status={quota.status} />
                      <span>{quota.scope_type}</span>
                    </button>
                  ))}
                </Space>
              ) : (
                <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无额度规则" />
              )}
            </Card>
          </div>

          <div className="topology-canvas">
            {diagramPoolGroups.length ? (
              diagramPoolGroups.map((group) => {
                const { pool, nodes } = group;
                const poolTone = topologyPoolTone(group);
                return (
                  <section key={pool.id} className={`topology-pool-section topology-pool-section-${poolTone.tone}`}>
                    <div className="topology-pool-header">
                      <button type="button" className="topology-pool-title" onClick={() => pool.id !== "unassigned" && selectObject("pool", pool.id)}>
                        <Typography.Text strong>{poolTitle(pool)}</Typography.Text>
                        <Tag>{pool.pool_type}</Tag>
                        <StatusTag status={pool.status} />
                      </button>
                      <Space wrap>
                        <Typography.Text type="secondary">节点 {nodes.length}</Typography.Text>
                        <Typography.Text type="secondary">可调度 {valueOrDash(pool.schedulable_node_count)}</Typography.Text>
                        <Typography.Text type="secondary">预留 {formatComputeReservationSummary(pool)}</Typography.Text>
                      </Space>
                    </div>

                    <div className="topology-node-grid">
                      {nodes.map((node) => {
                        const nodeServices = servicesByNode[node.id] || [];
                        const nodeTasks = tasksByNode[node.id] || [];
                        const nodeAlerts = relatedAlerts(alertsBySource, "node", node.id);
                        const workloadAlerts = [
                          ...nodeServices.flatMap((service) => relatedAlerts(alertsBySource, "service", service.id)),
                          ...nodeTasks.flatMap((task) => [...relatedAlerts(alertsBySource, "task", task.id), ...relatedAlerts(alertsBySource, "compute_task", task.id)])
                        ];
                        const alertCount = nodeAlerts.length + workloadAlerts.length;
                        const nodeCardTone = alertCount ? "danger" : topologyNodeTone(node);
                        return (
                          <Card key={node.id} className={`topology-node-card topology-node-card-${nodeCardTone} ${isNodeAbnormal(node) || alertCount ? "topology-node-card-abnormal" : ""}`}>
                            <div className="topology-node-card-head">
                              <button type="button" className="topology-object-link" onClick={() => selectObject("node", node.id)}>
                                {node.name}
                              </button>
                              <StatusTag status={node.status} />
                            </div>
                            <div className="topology-node-meta">
                              <span>{node.ip || "-"}</span>
                              <span>{node.node_role || "-"}</span>
                              <span>{node.node_type || "-"}</span>
                            </div>
                            <div className="topology-node-metrics">
                              <span>CPU {formatPercent(node.resource_summary?.cpu_usage_percent)}</span>
                              <span>内存 {formatPercent(node.resource_summary?.memory_usage_percent)}</span>
                              <span>GPU {numeric(node.accelerator_summary?.count)}</span>
                              <span>拓扑 {topologyStatusText(node)}</span>
                              <span>调度器 {node.scheduler_status?.status || "-"}</span>
                            </div>
                            {alertCount ? (
                              <button type="button" className="topology-chip topology-chip-alert" onClick={() => selectObject("alert", (nodeAlerts[0] || workloadAlerts[0]).id)}>
                                告警 {alertCount}
                              </button>
                            ) : null}
                            <div className="topology-node-workloads">
                              {nodeServices.map((service) => (
                                <Tooltip key={service.id} title={`${service.name} / ${service.status}`}>
                                  <button type="button" className="topology-chip topology-chip-workload" onClick={() => selectObject("service", service.id)}>
                                    <span className="topology-chip-prefix">服务</span>
                                    <span className="topology-chip-label">{service.name}</span>
                                  </button>
                                </Tooltip>
                              ))}
                              {nodeTasks.map((task) => (
                                <Tooltip key={task.id} title={`${task.name} / ${task.status}`}>
                                  <button type="button" className="topology-chip topology-chip-workload" onClick={() => selectObject("task", task.id)}>
                                    <span className="topology-chip-prefix">任务</span>
                                    <span className="topology-chip-label">{task.name}</span>
                                  </button>
                                </Tooltip>
                              ))}
                              {!nodeServices.length && !nodeTasks.length ? <Typography.Text type="secondary">暂无服务或任务</Typography.Text> : null}
                            </div>
                          </Card>
                        );
                      })}
                    </div>
                  </section>
                );
              })
            ) : (
              <Card className="surface-card">
                <Empty description="暂无资源拓扑数据。请先接入节点、创建算力池或部署服务/任务。" />
              </Card>
            )}
          </div>
        </div>
      )}

      <Drawer
        title={selectedObject?.title || "详情"}
        open={Boolean(selectedObject)}
        width={460}
        onClose={() => {
          setSelectedKind("");
          setSelectedId("");
        }}
        extra={
          selectedObject ? (
            <Button type="primary" onClick={jumpToSelectedObject}>
              打开详情
            </Button>
          ) : null
        }
      >
        {selectedObject ? (
          <div className="topology-detail-list">
            <div className="topology-detail-row">
              <span>类型</span>
              <strong>{selectedObject.kind}</strong>
            </div>
            <div className="topology-detail-row">
              <span>状态</span>
              <strong>{selectedObject.status ? <StatusTag status={selectedObject.status} /> : "-"}</strong>
            </div>
            {selectedObject.fields.map(([label, value]) => (
              <div className="topology-detail-row" key={label}>
                <span>{label}</span>
                <strong>{typeof value === "string" && value.length > 42 ? <Tooltip title={value}>{`${value.slice(0, 42)}...`}</Tooltip> : value}</strong>
              </div>
            ))}
          </div>
        ) : null}
      </Drawer>
    </>
  );
}
