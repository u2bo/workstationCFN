import { Fragment, useEffect } from "react";
import { Button, Card, Col, Form, Input, Progress, Row, Space, Statistic, Tooltip, Typography, message } from "antd";
import { ReloadOutlined, SaveOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../api/client";
import { ConsoleTable } from "../../components/ConsoleTable";
import { isControlPlaneNode } from "../../components/NodeSelectOption";
import { PageHeader } from "../../components/PageHeader";
import { StatusTag } from "../../components/StatusTag";
import { useAuthStore } from "../../store/auth";
import { formatBytes, formatComputeReservationSummary, formatCPUMilli, formatTime, labelsToText, parseLabels, valueOrDash } from "../../utils/format";
import type {
  AgentInstallReport,
  ComputeTaskReservation,
  NodeAccelerator,
  NodeDeviceLink,
  NodeDiagnostic,
  NodeNetworkInterface,
  ServiceInstance,
  WorkstationNode
} from "../../types";
import { hasPermission, permissionCodes } from "../../utils/permissions";

function nodeRoleLabel(role?: string) {
  return role || "-";
}

function DetailValue({ value }: { value: unknown }) {
  const text = valueOrDash(value);
  const content = <span className="node-detail-ellipsis-value">{text}</span>;
  if (text === "-") return content;
  return (
    <Tooltip title={text} placement="topLeft">
      {content}
    </Tooltip>
  );
}

function percentText(value: unknown) {
  return typeof value === "number" && Number.isFinite(value) ? `${Math.round(value)}%` : "-";
}

function fixedNumber(value: unknown, suffix = "") {
  return typeof value === "number" && Number.isFinite(value) ? `${Number.isInteger(value) ? value : value.toFixed(1)}${suffix}` : "-";
}

function finiteNumber(value: unknown) {
  return typeof value === "number" && Number.isFinite(value) ? value : undefined;
}

function sumMetric<T>(items: T[], pick: (item: T) => unknown) {
  let total = 0;
  let seen = false;
  items.forEach((item) => {
    const value = finiteNumber(pick(item));
    if (value === undefined) return;
    total += value;
    seen = true;
  });
  return seen ? total : undefined;
}

function maxMetric<T>(items: T[], pick: (item: T) => unknown) {
  let max: number | undefined;
  items.forEach((item) => {
    const value = finiteNumber(pick(item));
    if (value === undefined) return;
    max = max === undefined ? value : Math.max(max, value);
  });
  return max;
}

function supportText(value: unknown) {
  if (value === true) return "支持";
  if (value === false) return "不支持";
  return "-";
}

function joinedText(value: unknown) {
  if (Array.isArray(value)) return value.length ? value.join(", ") : "-";
  return valueOrDash(value);
}

function compactJSON(value: unknown) {
  if (value === undefined || value === null || value === "") return "-";
  try {
    return JSON.stringify(value);
  } catch {
    return String(value);
  }
}

function diagnosticRawText(raw: unknown) {
  if (raw === undefined || raw === null || raw === "") return "-";
  if (typeof raw === "string") return raw;
  try {
    return JSON.stringify(raw);
  } catch {
    return String(raw);
  }
}

function SchedulerStatusValue({ node }: { node: WorkstationNode }) {
  const scheduler = node.scheduler_status;
  const status = String(scheduler?.status || (node.k8s_ready ? "ready" : "unknown"));
  const nodeName = scheduler?.node_name || node.k8s_node_name || "-";
  const messageText = scheduler?.message || scheduler?.cluster_status || "";
  const content = (
    <Space align="center" size={8}>
      <StatusTag status={status} />
      <DetailValue value={nodeName} />
    </Space>
  );
  if (!messageText) return content;
  return (
    <Tooltip title={messageText} placement="topLeft">
      {content}
    </Tooltip>
  );
}

export function NodeDetailPage({ id, navigate }: { id: string; navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const currentUser = useAuthStore((state) => state.user);
  const nodeQuery = useQuery({ queryKey: ["node", id], queryFn: () => apiClient.node(id), enabled: Boolean(id) });
  const installReportsQuery = useQuery({
    queryKey: ["node-install-reports", id],
    queryFn: () => apiClient.nodeInstallReports(id),
    enabled: Boolean(id)
  });
  const reservationsQuery = useQuery({
    queryKey: ["node-compute-reservations", id],
    queryFn: () => apiClient.nodeComputeReservations(id),
    enabled: Boolean(id) && hasPermission(currentUser, permissionCodes.tasksReservationsView)
  });
  const node = nodeQuery.data;
  const installReports = installReportsQuery.data?.items || [];
  const isWindowsBasicCollection = String(node?.os || "").toLowerCase().includes("windows") && node?.onboarding?.stage === "basic_collection";
  const reservationSummary = reservationsQuery.data?.summary || {};
  const [form] = Form.useForm<{ labels: string }>();
  const canEditLabels = hasPermission(currentUser, permissionCodes.nodesLabelsUpdate);
  const canIsolate = hasPermission(currentUser, permissionCodes.nodesIsolate);
  const canOperateScheduling = canIsolate && node && !isControlPlaneNode(node);
  const accelerators = node?.accelerators || [];
  const networkInterfaces = node?.network_interfaces || [];
  const deviceLinks = node?.device_links || [];
  const topologySummary = node?.hardware_topology_summary;
  const maxTemperature = node?.accelerator_summary?.max_temperature_celsius ?? maxMetric(accelerators, (item) => item.temperature_celsius);
  const totalPowerWatts = sumMetric(accelerators, (item) => item.power_watts);
  const maxFanSpeedPercent = maxMetric(accelerators, (item) => item.fan_speed_percent);
  const totalPowerLimitWatts = sumMetric(accelerators, (item) => item.power_limit_watts);

  useEffect(() => {
    form.setFieldsValue({ labels: labelsToText(node?.labels) });
  }, [form, node?.labels]);

  const saveLabels = useMutation({
    mutationFn: (labels: Record<string, unknown>) => apiClient.saveNodeLabels(id, labels),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["node", id] });
      queryClient.invalidateQueries({ queryKey: ["nodes"] });
      message.success("节点标签已保存");
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "节点标签保存失败");
    }
  });

  const isolateNode = useMutation({
    mutationFn: () => apiClient.isolateNode(id, { reason: "manual isolate from node detail" }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["node", id] });
      queryClient.invalidateQueries({ queryKey: ["nodes"] });
      message.success("节点已隔离");
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "节点隔离失败");
    }
  });

  const restoreNode = useMutation({
    mutationFn: () => apiClient.restoreNode(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["node", id] });
      queryClient.invalidateQueries({ queryKey: ["nodes"] });
      message.success("节点已恢复调度");
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "节点恢复失败");
    }
  });

  const metadataItems = node ? [
    { label: "运行状态", value: <StatusTag status={node.status} /> },
    { label: "调度状态", value: <StatusTag status={node.scheduling_state || "active"} /> },
    { label: "调度器状态", value: <SchedulerStatusValue node={node} /> },
    { label: "接入阶段", value: <StatusTag status={String(node.onboarding?.stage || node.status)} /> },
    { label: "下一步", value: <DetailValue value={node.onboarding?.next_action} /> },
    { label: "节点角色", value: <DetailValue value={nodeRoleLabel(node.node_role)} /> },
    { label: "所属算力池", value: node.pool_id ? <Button type="link" style={{ paddingInline: 0 }} onClick={() => navigate(`#/compute-pools/${node.pool_id}`)}>{node.pool_name || node.pool_id}</Button> : <DetailValue value="-" /> },
    { label: "算力类型", value: <DetailValue value={node.node_type} /> },
    { label: "K8s 节点", value: <DetailValue value={node.k8s_node_name} /> },
    { label: "Agent", value: <DetailValue value={node.agent_version} /> },
    { label: "Docker", value: <DetailValue value={node.docker_status} /> },
    { label: "Runtime", value: <DetailValue value={node.runtime_info} /> },
    { label: "隔离原因", value: <DetailValue value={node.isolation_reason} /> },
    { label: "隔离时间", value: <DetailValue value={formatTime(node.isolated_at)} /> }
  ] : [];

  return (
    <>
      <PageHeader
        title={node?.name || "节点详情"}
        subtitle={`${node?.ip || "-"} | ${node?.os || "-"} | 最近心跳 ${formatTime(node?.last_heartbeat_at)}`}
        actions={
          <>
            <Button
              icon={<ReloadOutlined />}
              loading={nodeQuery.isFetching}
                onClick={() => {
                  queryClient.invalidateQueries({ queryKey: ["node", id] });
                  queryClient.invalidateQueries({ queryKey: ["node-install-reports", id] });
                  queryClient.invalidateQueries({ queryKey: ["nodes"] });
                }}
            >
              刷新
            </Button>
            {canOperateScheduling ? (
              node?.scheduling_state === "isolated" ? (
                <Button onClick={() => restoreNode.mutate()} loading={restoreNode.isPending}>
                  恢复调度
                </Button>
              ) : (
                <Button onClick={() => isolateNode.mutate()} loading={isolateNode.isPending}>
                  隔离节点
                </Button>
              )
            ) : null}
            <Button onClick={() => navigate("#/nodes")}>返回节点</Button>
          </>
        }
      />

      <Space direction="vertical" size={18} style={{ width: "100%" }}>
        <Card className="surface-card" loading={nodeQuery.isLoading}>
          {node ? (
            <div className="node-detail-info-grid">
              {metadataItems.map((item) => (
                <Fragment key={item.label}>
                  <div className="node-detail-info-label">{item.label}</div>
                  <div className="node-detail-info-value">{item.value}</div>
                </Fragment>
              ))}
            </div>
          ) : null}
        </Card>

        <Card className="surface-card" title="接入验收" loading={nodeQuery.isLoading || installReportsQuery.isLoading}>
          <Space direction="vertical" size={14} style={{ width: "100%" }}>
            <Row gutter={[16, 16]} className="metric-grid-row">
              <Col xs={24} md={8}>
                <Statistic title="接入阶段" value={String(node?.onboarding?.stage || "-")} />
              </Col>
              <Col xs={24} md={8}>
                <Statistic title="Agent" value={node?.agent_version || "-"} />
              </Col>
              <Col xs={24} md={8}>
                <Statistic title="k3s" value={String(node?.scheduler_status?.status || (node?.k8s_ready ? "ready" : "-"))} />
              </Col>
            </Row>
            {isWindowsBasicCollection ? (
              <Typography.Text type="secondary">
                Windows node is currently positioned as a basic collection node. Use Linux workers for k3s workload scheduling.
              </Typography.Text>
            ) : (
              <Typography.Text type="secondary">{node?.onboarding?.next_action || "-"}</Typography.Text>
            )}
            <ConsoleTable<AgentInstallReport>
              rowKey="id"
              dataSource={installReports}
              pagination={false}
              columns={[
                { title: "阶段", dataIndex: "phase", width: 100 },
                { title: "状态", dataIndex: "status", width: 120, render: (status) => <StatusTag status={String(status)} /> },
                { title: "摘要", dataIndex: "summary", width: 300, ellipsis: true, render: (value) => <DetailValue value={value} /> },
                { title: "建议", dataIndex: "remediation", width: 320, ellipsis: true, render: (value) => <DetailValue value={value} /> },
                { title: "时间", dataIndex: "created_at", width: 190, render: formatTime }
              ]}
            />
          </Space>
        </Card>

        <div className="section-grid">
          <Card className="surface-card" title="资源状态">
            <Space direction="vertical" style={{ width: "100%" }}>
              <Typography.Text>CPU</Typography.Text>
              <Progress percent={Math.round(node?.resource_summary?.cpu_usage_percent || 0)} />
              <Typography.Text>内存</Typography.Text>
              <Progress percent={Math.round(node?.resource_summary?.memory_usage_percent || 0)} />
              <Typography.Text>磁盘</Typography.Text>
              <Progress percent={Math.round(node?.resource_summary?.disk_usage_percent || 0)} />
              <Typography.Text type="secondary">
                网络接收 {formatBytes(node?.resource_summary?.network_rx_bytes)} | 网络发送 {formatBytes(node?.resource_summary?.network_tx_bytes)}
              </Typography.Text>
              <Typography.Text type="secondary">
                加速器 {node?.accelerator_summary?.count || 0} | 利用率 {percentText(node?.accelerator_summary?.utilization_percent)} | 显存 {formatBytes(node?.accelerator_summary?.memory_used_bytes)} / {formatBytes(node?.accelerator_summary?.memory_total_bytes)}
              </Typography.Text>
            </Space>
          </Card>

          <Card className="surface-card" title="能耗与温度">
            <Row gutter={[16, 16]} className="metric-grid-row">
              <Col xs={24} sm={12}>
                <Statistic title="最高温度" value={fixedNumber(maxTemperature, "°C")} />
              </Col>
              <Col xs={24} sm={12}>
                <Statistic title="当前功耗" value={fixedNumber(totalPowerWatts, "W")} />
              </Col>
              <Col xs={24} sm={12}>
                <Statistic title="风扇转速" value={percentText(maxFanSpeedPercent)} />
              </Col>
              <Col xs={24} sm={12}>
                <Statistic title="功耗上限" value={fixedNumber(totalPowerLimitWatts, "W")} />
              </Col>
            </Row>
          </Card>

          <Card className="surface-card" title="硬件拓扑">
            <Row gutter={[16, 16]} className="metric-grid-row">
              <Col xs={24} sm={12}>
                <Statistic title="采集状态" value={String(topologySummary?.status || "unknown")} formatter={(value) => <StatusTag status={String(value)} />} />
              </Col>
              <Col xs={24} sm={12}>
                <Statistic title="NUMA 节点" value={valueOrDash(topologySummary?.numa_node_count)} />
              </Col>
              <Col xs={24} sm={12}>
                <Statistic title="PCIe 设备" value={valueOrDash(topologySummary?.pcie_device_count)} />
              </Col>
              <Col xs={24} sm={12}>
                <Statistic title="网卡数量" value={valueOrDash(topologySummary?.network_interface_count)} />
              </Col>
              <Col xs={24} sm={12}>
                <Statistic title="高速网卡" value={valueOrDash(topologySummary?.high_speed_nic_count)} />
              </Col>
              <Col xs={24} sm={12}>
                <Statistic title="RDMA" value={supportText(topologySummary?.rdma_capable)} />
              </Col>
            </Row>
            <Typography.Text type="secondary">
              最近采集 {formatTime(topologySummary?.last_collected_at)} | {joinedText(topologySummary?.warnings)}
            </Typography.Text>
          </Card>

          <Card className="surface-card" title="节点标签">
            <Form form={form} layout="vertical" onFinish={(values) => saveLabels.mutate(parseLabels(values.labels || ""))}>
              <Form.Item name="labels" label="标签（每行 key=value）">
                <Input.TextArea rows={8} placeholder={"role=gpu\nsite=lab-a"} readOnly={!canEditLabels} />
              </Form.Item>
              {canEditLabels ? (
                <Button type="primary" htmlType="submit" icon={<SaveOutlined />} loading={saveLabels.isPending}>
                  保存标签
                </Button>
              ) : null}
            </Form>
          </Card>
        </div>

        <Card className="surface-card" title="加速器明细">
          <ConsoleTable<NodeAccelerator>
            rowKey={(row) => row.id || row.uuid || `${row.type}-${row.device_index}`}
            dataSource={accelerators}
            pagination={false}
            columns={[
              { title: "序号", dataIndex: "device_index", width: 90, render: valueOrDash },
              { title: "类型", dataIndex: "type", width: 130, render: valueOrDash },
              { title: "厂商", dataIndex: "vendor", width: 120, render: valueOrDash },
              { title: "型号", dataIndex: "model", width: 220, ellipsis: true, render: (value) => <DetailValue value={value} /> },
              { title: "利用率", dataIndex: "utilization_percent", width: 120, render: percentText },
              {
                title: "显存",
                width: 190,
                render: (_, row) => `${formatBytes(row.memory_used_bytes)} / ${formatBytes(row.memory_total_bytes)}`
              },
              { title: "温度", dataIndex: "temperature_celsius", width: 110, render: (value) => fixedNumber(value, "°C") },
              { title: "功耗", dataIndex: "power_watts", width: 110, render: (value) => fixedNumber(value, "W") },
              { title: "风扇", dataIndex: "fan_speed_percent", width: 110, render: percentText },
              { title: "功耗上限", dataIndex: "power_limit_watts", width: 120, render: (value) => fixedNumber(value, "W") },
              { title: "PCI Bus ID", dataIndex: "pci_bus_id", width: 180, ellipsis: true, render: (value) => <DetailValue value={value} /> },
              { title: "NUMA", dataIndex: "numa_node", width: 100, render: valueOrDash },
              { title: "驱动", dataIndex: "driver_version", width: 150, ellipsis: true, render: (value) => <DetailValue value={value} /> },
              { title: "Runtime", dataIndex: "runtime_version", width: 150, ellipsis: true, render: (value) => <DetailValue value={value} /> },
              { title: "UUID", dataIndex: "uuid", width: 220, ellipsis: true, render: (value) => <DetailValue value={value} /> }
            ]}
          />
        </Card>

        <Card className="surface-card" title="网卡拓扑">
          <ConsoleTable<NodeNetworkInterface>
            rowKey={(row) => row.id || row.name}
            dataSource={networkInterfaces}
            pagination={false}
            columns={[
              { title: "名称", dataIndex: "name", width: 150, ellipsis: true, render: (value) => <DetailValue value={value} /> },
              { title: "状态", dataIndex: "status", width: 110, render: (status) => <StatusTag status={String(status || "unknown")} /> },
              { title: "速率", dataIndex: "speed_mbps", width: 120, render: (value) => (finiteNumber(value) === undefined ? "-" : `${value} Mbps`) },
              { title: "驱动", dataIndex: "driver", width: 150, ellipsis: true, render: (value) => <DetailValue value={value} /> },
              { title: "MAC", dataIndex: "mac_address", width: 180, ellipsis: true, render: (value) => <DetailValue value={value} /> },
              { title: "IP", dataIndex: "ips", width: 240, ellipsis: true, render: (value) => <DetailValue value={joinedText(value)} /> },
              { title: "PCI Bus ID", dataIndex: "pci_bus_id", width: 180, ellipsis: true, render: (value) => <DetailValue value={value} /> },
              { title: "NUMA", dataIndex: "numa_node", width: 100, render: valueOrDash },
              { title: "接收", dataIndex: "rx_bytes", width: 130, render: formatBytes },
              { title: "发送", dataIndex: "tx_bytes", width: 130, render: formatBytes },
              { title: "RDMA", dataIndex: "rdma_capable", width: 100, render: supportText }
            ]}
          />
        </Card>

        <Card className="surface-card" title="设备链路">
          <ConsoleTable<NodeDeviceLink>
            rowKey={(row) => row.id || `${row.source_type}-${row.source_id}-${row.target_type}-${row.target_id}-${row.relation_type}`}
            dataSource={deviceLinks}
            pagination={false}
            columns={[
              { title: "源设备", width: 220, ellipsis: true, render: (_, row) => <DetailValue value={`${valueOrDash(row.source_type)}:${valueOrDash(row.source_id)}`} /> },
              { title: "目标设备", width: 220, ellipsis: true, render: (_, row) => <DetailValue value={`${valueOrDash(row.target_type)}:${valueOrDash(row.target_id)}`} /> },
              { title: "关系", dataIndex: "relation_type", width: 150, render: valueOrDash },
              { title: "状态", dataIndex: "status", width: 120, render: (status) => <StatusTag status={String(status || "unknown")} /> },
              { title: "距离", dataIndex: "distance_score", width: 100, render: valueOrDash },
              { title: "证据", dataIndex: "evidence", width: 280, ellipsis: true, render: (value) => <DetailValue value={compactJSON(value)} /> }
            ]}
          />
        </Card>

        <Card className="surface-card" title="诊断检查">
          <ConsoleTable<NodeDiagnostic>
            rowKey={(row) => row.key}
            dataSource={node?.diagnostics || []}
            pagination={false}
            columns={[
              { title: "检查项", dataIndex: "key", width: 190, ellipsis: true, render: (value) => <DetailValue value={value} /> },
              { title: "状态", dataIndex: "status", width: 120, render: (status) => <StatusTag status={String(status)} /> },
              { title: "级别", dataIndex: "severity", width: 110, render: (severity) => <StatusTag status={String(severity || "info")} /> },
              { title: "说明", dataIndex: "message", width: 360, ellipsis: true, render: (value) => <DetailValue value={value} /> },
              { title: "原始信息", dataIndex: "raw", width: 260, ellipsis: true, render: (value) => <DetailValue value={diagnosticRawText(value)} /> },
              { title: "检查时间", dataIndex: "checked_at", width: 190, render: formatTime }
            ]}
          />
        </Card>

        <Card className="surface-card" title="资源预留" loading={reservationsQuery.isLoading}>
          <Row gutter={[16, 16]} className="metric-grid-row">
            {[
              ["reserved_cpu_milli", "预留 CPU", formatCPUMilli(Number(reservationSummary.reserved_cpu_milli || 0))],
              ["reserved_memory_bytes", "预留内存", formatBytes(Number(reservationSummary.reserved_memory_bytes || 0))],
              ["reserved_gpu_count", "预留 GPU", reservationSummary.reserved_gpu_count || 0],
              ["reserved_npu_count", "预留 NPU", reservationSummary.reserved_npu_count || 0]
            ].map(([key, label, value]) => (
              <Col xs={24} sm={12} lg={6} key={key}>
                <Statistic title={label} value={value} />
              </Col>
            ))}
          </Row>
          <ConsoleTable<ComputeTaskReservation>
            rowKey="id"
            dataSource={reservationsQuery.data?.items || []}
            pagination={false}
            columns={[
              { title: "任务", dataIndex: "task_id", width: 220, ellipsis: true },
              { title: "状态", dataIndex: "status", width: 120, render: (status) => <StatusTag status={String(status)} /> },
              { title: "资源", key: "reservation_summary", width: 260, render: (_, row) => formatComputeReservationSummary(row) },
              { title: "原因", dataIndex: "reason", width: 180, ellipsis: true, render: valueOrDash },
              { title: "预留时间", dataIndex: "reserved_at", width: 190, render: formatTime },
              { title: "Run", dataIndex: "run_id", width: 220, ellipsis: true, render: valueOrDash }
            ]}
          />
        </Card>

        <Card className="surface-card" title="承载服务">
          <ConsoleTable<ServiceInstance>
            rowKey="id"
            dataSource={node?.services || []}
            pagination={false}
            columns={[
              {
                title: "服务",
                dataIndex: "name",
                render: (name, row) => (
                  <Button type="text" style={{ paddingInline: 0 }} onClick={() => navigate(`#/services/${row.id}`)}>
                    {name}
                  </Button>
                )
              },
              { title: "类型", dataIndex: "template_type" },
              { title: "状态", dataIndex: "status", render: (status) => <StatusTag status={String(status)} /> },
              { title: "健康", dataIndex: "health_status", render: (status) => <StatusTag status={String(status)} /> }
            ]}
          />
        </Card>
      </Space>
    </>
  );
}
