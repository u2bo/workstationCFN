import { useMemo, useState } from "react";
import { App as AntdApp, Button, Card, Descriptions, Modal, Select, Space, Tag, Tooltip } from "antd";
import { ReloadOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { MetricCard } from "../../../components/MetricCard";
import { PageHeader } from "../../../components/PageHeader";
import { StatusTag } from "../../../components/StatusTag";
import { useAuthStore } from "../../../store/auth";
import type { ComputeTask, ComputeTaskReservation, WorkstationNode } from "../../../types";
import { formatBytes, formatComputeReservationSummary, formatCPUMilli, formatTime, valueOrDash } from "../../../utils/format";
import { hasPermission, permissionCodes } from "../../../utils/permissions";
import { computePoolDeleteDisabledReason } from "./ComputePoolsPage";

function runtimeResourceTags(runtimeResources?: Record<string, number>) {
  const entries = Object.entries(runtimeResources || {});
  if (!entries.length) return "-";
  return (
    <Space size={[4, 4]} wrap>
      {entries.map(([name, count]) => (
        <Tooltip key={name} title={name}>
          <Tag>{name}: {count}</Tag>
        </Tooltip>
      ))}
    </Space>
  );
}

export function ComputePoolDetailPage({ id, navigate }: { id: string; navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const { message, modal } = AntdApp.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const [nodeModalOpen, setNodeModalOpen] = useState(false);
  const [selectedNodeIDs, setSelectedNodeIDs] = useState<string[]>([]);
  const canUpdateNodes = hasPermission(currentUser, permissionCodes.computePoolsNodesUpdate);
  const canDelete = hasPermission(currentUser, permissionCodes.computePoolsDelete);

  const poolQuery = useQuery({ queryKey: ["compute-pool", id], queryFn: () => apiClient.computePoolDetail(id), enabled: Boolean(id) });
  const nodesQuery = useQuery({ queryKey: ["nodes"], queryFn: apiClient.nodes, enabled: canUpdateNodes });
  const reservationsQuery = useQuery({ queryKey: ["compute-reservations"], queryFn: apiClient.computeReservations });
  const pool = poolQuery.data;
  const poolNodes = pool?.nodes || [];
  const poolNodeIDs = useMemo(() => new Set(poolNodes.map((node) => node.id)), [poolNodes]);
  const reservations = (pool?.reservations || reservationsQuery.data?.items?.filter((item) => poolNodeIDs.has(item.node_id)) || []) as ComputeTaskReservation[];
  const tasks = (pool?.tasks || []) as ComputeTask[];
  const deleteDisabledReason = computePoolDeleteDisabledReason(pool);

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["compute-pool", id] });
    queryClient.invalidateQueries({ queryKey: ["compute-pools"] });
    queryClient.invalidateQueries({ queryKey: ["nodes"] });
    queryClient.invalidateQueries({ queryKey: ["compute-reservations"] });
  };

  const updateComputePoolNodes = useMutation({
    mutationFn: (nodeIDs: string[]) => apiClient.updateComputePoolNodes(id, nodeIDs),
    onSuccess: () => {
      message.success("算力池节点已更新");
      setNodeModalOpen(false);
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "算力池节点更新失败")
  });

  const deleteComputePool = useMutation({
    mutationFn: () => apiClient.deleteComputePool(id),
    onSuccess: () => {
      message.success("算力池已删除");
      queryClient.invalidateQueries({ queryKey: ["compute-pools"] });
      navigate("#/compute-pools");
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "算力池删除失败")
  });

  const confirmDeletePool = () => {
    modal.confirm({
      title: "删除算力池",
      content: "只能删除没有节点、队列、服务或任务占用的算力池。",
      okText: "删除",
      cancelText: "取消",
      okButtonProps: { danger: true },
      onOk: () => deleteComputePool.mutateAsync()
    });
  };

  const openNodeModal = () => {
    setSelectedNodeIDs(poolNodes.map((node) => node.id));
    setNodeModalOpen(true);
  };

  const workerNodeOptions = (nodesQuery.data || [])
    .filter((node) => node.node_role !== "control-plane")
    .map((node) => ({
      label: `${node.name} ${node.ip ? `(${node.ip})` : ""}`,
      value: node.id
    }));

  return (
    <>
      <PageHeader
        title={pool?.name || "算力池详情"}
        subtitle={pool ? `${pool.pool_type} · ${pool.status}` : id}
        actions={
          <Space>
            <Button onClick={() => navigate("#/compute-pools")}>返回</Button>
            <Button icon={<ReloadOutlined />} onClick={refresh}>刷新</Button>
            {canUpdateNodes ? <Button type="primary" onClick={openNodeModal}>调整节点</Button> : null}
            {canDelete ? (
              <Tooltip title={deleteDisabledReason || undefined}>
                <span>
                  <Button danger disabled={Boolean(deleteDisabledReason)} loading={deleteComputePool.isPending} onClick={confirmDeletePool}>删除</Button>
                </span>
              </Tooltip>
            ) : null}
          </Space>
        }
      />
      <div className="metric-grid">
        <MetricCard title="节点数" value={pool?.node_count || 0} />
        <MetricCard title="在线节点" value={pool?.online_node_count || 0} />
        <MetricCard title="可调度节点" value={pool?.schedulable_node_count || 0} />
        <MetricCard title="活跃任务" value={pool?.active_task_count || 0} />
      </div>
      <Card className="surface-card" loading={poolQuery.isLoading}>
        <Descriptions column={3} size="small">
          <Descriptions.Item label="状态"><StatusTag status={pool?.status} /></Descriptions.Item>
          <Descriptions.Item label="健康"><StatusTag status={pool?.health} /></Descriptions.Item>
          <Descriptions.Item label="最大并发">{valueOrDash(pool?.max_active_tasks)}</Descriptions.Item>
          <Descriptions.Item label="GPU 总量">{valueOrDash(pool?.total_gpu_count)}</Descriptions.Item>
          <Descriptions.Item label="NPU 总量">{valueOrDash(pool?.total_npu_count)}</Descriptions.Item>
          <Descriptions.Item label="已预留 GPU">{valueOrDash(pool?.reserved_gpu_count)}</Descriptions.Item>
          <Descriptions.Item label="已预留内存">{formatBytes(pool?.reserved_memory_bytes)}</Descriptions.Item>
          <Descriptions.Item label="更新时间">{formatTime(pool?.updated_at)}</Descriptions.Item>
          <Descriptions.Item label="描述">{pool?.description || "-"}</Descriptions.Item>
        </Descriptions>
      </Card>
      <Card className="surface-card" title="准入规则">
        <Descriptions column={3} size="small">
          <Descriptions.Item label="准入状态">
            <Tooltip title={pool?.admission_status?.message || pool?.admission_status?.reason_code || undefined}>
              <span>{pool?.admission_status?.allowed ? "可调度" : pool?.admission_status?.reason_code || "未评估"}</span>
            </Tooltip>
          </Descriptions.Item>
          <Descriptions.Item label="是否可调度">{pool?.schedulable === false ? "否" : "是"}</Descriptions.Item>
          <Descriptions.Item label="默认队列">{valueOrDash(pool?.default_queue_id)}</Descriptions.Item>
          <Descriptions.Item label="允许任务类型">{pool?.allowed_task_types?.length ? pool.allowed_task_types.join(", ") : "全部"}</Descriptions.Item>
          <Descriptions.Item label="维护窗口">{pool?.maintenance_enabled ? "启用" : "未启用"}</Descriptions.Item>
          <Descriptions.Item label="维护结束">{pool?.maintenance_ends_at ? formatTime(pool.maintenance_ends_at) : "-"}</Descriptions.Item>
        </Descriptions>
      </Card>
      <Card className="surface-card" title="异构资源映射">
        <Descriptions column={3} size="small">
          <Descriptions.Item label="CPU 容量">{formatCPUMilli(pool?.resource_model?.cpu_milli)}</Descriptions.Item>
          <Descriptions.Item label="内存容量">{formatBytes(pool?.resource_model?.memory_bytes)}</Descriptions.Item>
          <Descriptions.Item label="GPU">{valueOrDash(pool?.resource_model?.gpu_count ?? pool?.total_gpu_count)}</Descriptions.Item>
          <Descriptions.Item label="NPU">{valueOrDash(pool?.resource_model?.npu_count ?? pool?.total_npu_count)}</Descriptions.Item>
          <Descriptions.Item label="GPU 显存">{formatBytes(pool?.resource_model?.gpu_memory_bytes)}</Descriptions.Item>
          <Descriptions.Item label="GPU Runtime 资源名">{String(pool?.resource_mapping?.gpu_runtime_resource_name || "nvidia.com/gpu")}</Descriptions.Item>
          <Descriptions.Item label="拓扑就绪节点">{valueOrDash(pool?.resource_model?.topology_ready_node_count)}</Descriptions.Item>
          <Descriptions.Item label="高速网卡/RDMA">{`${valueOrDash(pool?.resource_model?.high_speed_nic_count)} / ${valueOrDash(pool?.resource_model?.rdma_capable_node_count)}`}</Descriptions.Item>
          <Descriptions.Item label="拓扑告警">{pool?.resource_model?.topology_warnings?.length || 0}</Descriptions.Item>
          <Descriptions.Item label="Runtime Resources" span={3}>{runtimeResourceTags(pool?.resource_model?.runtime_resources)}</Descriptions.Item>
        </Descriptions>
      </Card>
      <Card className="surface-card" title="池内节点">
        <ConsoleTable<WorkstationNode>
          rowKey="id"
          dataSource={poolNodes}
          pagination={false}
          columns={[
            { title: "节点", dataIndex: "name", width: 180, render: (name, row) => <Button type="link" onClick={() => navigate(`#/nodes/${row.id}`)}>{name}</Button> },
            { title: "IP", dataIndex: "ip", width: 140 },
            { title: "类型", dataIndex: "node_type", width: 90 },
            { title: "角色", dataIndex: "node_role", width: 120 },
            { title: "状态", dataIndex: "status", width: 110, render: (status) => <StatusTag status={status} /> },
            { title: "调度", dataIndex: "scheduling_state", width: 110, render: (status) => <StatusTag status={status || "active"} /> },
            { title: "调度器", render: (_, row) => <StatusTag status={row.scheduler_status?.status || "unknown"} /> },
            { title: "最近心跳", dataIndex: "last_heartbeat_at", width: 170, render: formatTime }
          ]}
        />
      </Card>
      <Card className="surface-card" title="资源预留">
        <ConsoleTable<ComputeTaskReservation>
          rowKey="id"
          dataSource={reservations}
          pagination={false}
          columns={[
            { title: "任务", dataIndex: "task_id", width: 180, ellipsis: true },
            { title: "节点", dataIndex: "node_id", width: 180, ellipsis: true },
            { title: "状态", dataIndex: "status", width: 110, render: (status) => <StatusTag status={status} /> },
            { title: "预留", render: (_, row) => formatComputeReservationSummary(row) },
            { title: "预留时间", dataIndex: "reserved_at", width: 170, render: formatTime }
          ]}
        />
      </Card>
      <Card className="surface-card" title="最近任务">
        <ConsoleTable<ComputeTask>
          rowKey="id"
          dataSource={tasks}
          pagination={false}
          columns={[
            { title: "任务", dataIndex: "name", render: (name, row) => <Button type="link" onClick={() => navigate(`#/tasks/${row.id}`)}>{name}</Button> },
            { title: "状态", dataIndex: "status", width: 110, render: (status) => <StatusTag status={status} /> },
            { title: "节点", render: (_, row) => row.node?.name || row.node_id || "-" },
            { title: "创建时间", dataIndex: "created_at", width: 170, render: formatTime }
          ]}
        />
      </Card>
      <Modal
        title="调整池内节点"
        open={nodeModalOpen}
        onCancel={() => setNodeModalOpen(false)}
        onOk={() => updateComputePoolNodes.mutate(selectedNodeIDs)}
        confirmLoading={updateComputePoolNodes.isPending}
      >
        <Select
          mode="multiple"
          value={selectedNodeIDs}
          onChange={setSelectedNodeIDs}
          options={workerNodeOptions}
          style={{ width: "100%" }}
          placeholder="选择 worker 节点"
        />
      </Modal>
    </>
  );
}
