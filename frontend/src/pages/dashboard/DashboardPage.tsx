import { Alert, Button, Card, Space, Typography } from "antd";
import { AppstoreOutlined, ClusterOutlined, FireOutlined, PlusOutlined } from "@ant-design/icons";
import { useQuery } from "@tanstack/react-query";
import { apiClient } from "../../api/client";
import { ConsoleTable } from "../../components/ConsoleTable";
import { EmptyAction } from "../../components/EmptyAction";
import { MetricCard } from "../../components/MetricCard";
import { PageHeader } from "../../components/PageHeader";
import { StatusTag } from "../../components/StatusTag";
import { useAuthStore } from "../../store/auth";
import { formatTime } from "../../utils/format";
import type { DeployTask, Incident, ServiceInstance, WorkstationNode } from "../../types";
import { hasPermission, permissionCodes } from "../../utils/permissions";

function taskActionLabel(row: DeployTask) {
  const action = String(row.action || row.type || row.name || "").toLowerCase();
  if (action.includes("deploy")) return "部署";
  if (action.includes("delete")) return "删除";
  if (action.includes("restart")) return "重启";
  if (action.includes("start")) return "启动";
  if (action.includes("stop")) return "停止";
  return row.action || row.type || row.name || "-";
}

function metricNumber(summary: Record<string, unknown> | undefined, key: string) {
  const value = summary?.[key];
  if (typeof value === "number" && Number.isFinite(value)) return value;
  return null;
}

function metricPercent(summary: Record<string, unknown> | undefined, key: string) {
  const value = metricNumber(summary, key);
  return value === null ? "-" : `${Math.round(value)}%`;
}

function metricCount(summary: Record<string, unknown> | undefined, key: string) {
  return metricNumber(summary, key) ?? 0;
}

export function DashboardPage({ navigate }: { navigate: (next: string) => void }) {
  const currentUser = useAuthStore((state) => state.user);
  const dashboardQuery = useQuery({ queryKey: ["dashboard"], queryFn: apiClient.dashboard });
  const nodesQuery = useQuery({ queryKey: ["nodes"], queryFn: apiClient.nodes });
  const servicesQuery = useQuery({ queryKey: ["services"], queryFn: apiClient.services });
  const tasksQuery = useQuery({ queryKey: ["tasks"], queryFn: apiClient.tasks });

  const dashboard = dashboardQuery.data;
  const nodes = nodesQuery.data || [];
  const services = servicesQuery.data || [];
  const tasks = tasksQuery.data || dashboard?.recent_tasks || [];
  const incidents = dashboard?.incidents || [];
  const resourceSummary = dashboard?.resource_summary;
  const acceleratorSummary = dashboard?.accelerator_summary;
  const onlineNodeCount = nodes.filter((item) => item.status === "online").length;
  const runningServiceCount = services.filter((item) => item.status === "running").length;
  const loading = dashboardQuery.isLoading || nodesQuery.isLoading || servicesQuery.isLoading;
  const canJoin = hasPermission(currentUser, permissionCodes.nodesJoin);
  const canDeploy = hasPermission(currentUser, permissionCodes.servicesDeploy);

  return (
    <>
      <PageHeader
        title="算力总览"
        subtitle={`主控 ${dashboard?.control_plane?.status || "healthy"} · k3s ${dashboard?.control_plane?.k3s_status || "-"} · ${formatTime(dashboard?.control_plane?.last_refreshed_at)}`}
        actions={
          <>
            {canJoin ? <Button icon={<ClusterOutlined />} onClick={() => navigate("#/nodes/join")}>接入节点</Button> : null}
            {canDeploy ? <Button type="primary" icon={<PlusOutlined />} onClick={() => navigate("#/services/deploy")}>部署服务</Button> : null}
          </>
        }
      />
      <div className="metric-grid">
        <MetricCard title="节点总数" value={nodes.length || dashboard?.node_health?.total || 0} icon={<ClusterOutlined />} />
        <MetricCard title="在线节点" value={onlineNodeCount} />
        <MetricCard title="服务总数" value={dashboard?.service_health?.total || services.length} icon={<AppstoreOutlined />} />
        <MetricCard title="运行服务" value={runningServiceCount || dashboard?.service_health?.running || 0} icon={<FireOutlined />} />
      </div>
      <div className="metric-grid">
        <MetricCard title="平均 CPU" value={metricPercent(resourceSummary, "avg_cpu_usage")} />
        <MetricCard title="平均内存" value={metricPercent(resourceSummary, "avg_memory_usage")} />
        <MetricCard title="平均磁盘" value={metricPercent(resourceSummary, "avg_disk_usage")} />
        <MetricCard title="GPU 利用率" value={metricPercent(acceleratorSummary, "avg_gpu_utilization")} />
        <MetricCard title="GPU / NPU" value={`${metricCount(acceleratorSummary, "gpu_total")} / ${metricCount(acceleratorSummary, "npu_total")}`} />
        <MetricCard title="硬件风险" value={metricCount(acceleratorSummary, "warning_count")} />
      </div>
      <div className="dashboard-main-grid">
        <div className="dashboard-left-column">
          <Card className="surface-card dashboard-node-card" title="节点状态" loading={loading}>
            {nodes.length ? (
              <ConsoleTable<WorkstationNode>
                rowKey="id"
                size="small"
                pagination={false}
                dataSource={nodes.slice(0, 6)}
                columns={[
                  { title: "节点", dataIndex: "name", render: (name, row) => <Button type="link" onClick={() => navigate(`#/nodes/${row.id}`)}>{name}</Button> },
                  { title: "类型", dataIndex: "node_type" },
                  { title: "IP", dataIndex: "ip" },
                  { title: "状态", dataIndex: "status", render: (status) => <StatusTag status={status} /> },
                  { title: "心跳", dataIndex: "last_heartbeat_at", render: formatTime }
                ]}
              />
            ) : (
              <EmptyAction description="还没有接入节点" action={canJoin ? <Button type="primary" onClick={() => navigate("#/nodes/join")}>生成接入命令</Button> : undefined} />
            )}
          </Card>

          <Card className="surface-card dashboard-recent-card" title="最近任务">
            <ConsoleTable<DeployTask>
              rowKey="id"
              size="small"
              pagination={false}
              dataSource={tasks.slice(0, 4)}
              columns={[
                { title: "动作", render: (_, row) => taskActionLabel(row) },
                { title: "状态", dataIndex: "status", render: (status) => <StatusTag status={status} /> },
                { title: "时间", dataIndex: "created_at", render: formatTime }
              ]}
            />
          </Card>
        </div>

        <Card className="surface-card dashboard-alert-card" title="异常与告警">
          <div className="dashboard-alert-scroll">
            {incidents.length ? (
              <Space direction="vertical" style={{ width: "100%" }}>
                {incidents.map((item: Incident, index) => (
                  <Alert key={`${item.title}-${index}`} type={item.level === "critical" ? "error" : "warning"} showIcon message={item.title || item.type || "事件"} description={item.message} />
                ))}
              </Space>
            ) : (
              <div className="dashboard-alert-empty">
                <Typography.Text type="secondary">当前没有需要处理的异常。</Typography.Text>
              </div>
            )}
          </div>
        </Card>
      </div>

      <Card className="surface-card" title="服务状态" loading={servicesQuery.isLoading}>
            {services.length ? (
              <ConsoleTable<ServiceInstance>
                rowKey="id"
                pagination={false}
                dataSource={services.slice(0, 6)}
                columns={[
                  { title: "服务", dataIndex: "name", render: (name, row) => <Button type="link" onClick={() => navigate(`#/services/${row.id}`)}>{name}</Button> },
                  { title: "模板", dataIndex: "template_type" },
                  { title: "节点", render: (_, row) => row.node?.name || row.node_id || "-" },
                  { title: "状态", dataIndex: "status", render: (status) => <StatusTag status={status} /> },
                  { title: "健康", dataIndex: "health_status", render: (status) => <StatusTag status={status} /> }
                ]}
              />
            ) : (
              <EmptyAction description="还没有部署服务" action={canDeploy ? <Button type="primary" onClick={() => navigate("#/services/deploy")}>部署服务</Button> : undefined} />
            )}
      </Card>
    </>
  );
}
