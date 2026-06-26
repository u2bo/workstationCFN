import { Button, Card, Descriptions, Popconfirm, Space, Tabs, Typography, message } from "antd";
import { ArrowLeftOutlined, DeleteOutlined, PauseCircleOutlined, PlayCircleOutlined, ReloadOutlined, RetweetOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../api/client";
import { ConsoleTable } from "../../components/ConsoleTable";
import { PageHeader } from "../../components/PageHeader";
import { StatusTag } from "../../components/StatusTag";
import { useAuthStore } from "../../store/auth";
import { formatBytes, formatTime, valueOrDash } from "../../utils/format";
import { serviceDisplayHealth, serviceDisplayStatus, serviceRuntimeMessage } from "../../utils/serviceRuntime";
import type { ServiceEvent } from "../../types";
import { hasPermission, permissionCodes } from "../../utils/permissions";

export function ServiceDetailPage({ id, navigate }: { id: string; navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const currentUser = useAuthStore((state) => state.user);
  const serviceQuery = useQuery({
    queryKey: ["service", id],
    queryFn: () => apiClient.service(id),
    enabled: Boolean(id),
    refetchInterval: (query) => query.state.data?.status === "deploying" ? 3000 : false
  });
  const canViewLogs = hasPermission(currentUser, permissionCodes.servicesLogsView);
  const canAction = hasPermission(currentUser, permissionCodes.servicesAction);
  const canDelete = hasPermission(currentUser, permissionCodes.servicesDelete);
  const logsQuery = useQuery({ queryKey: ["service-logs", id], queryFn: () => apiClient.serviceLogs(id), enabled: Boolean(id) && canViewLogs });
  const eventsQuery = useQuery({ queryKey: ["service-events", id], queryFn: () => apiClient.serviceEvents(id), enabled: Boolean(id) });
  const service = serviceQuery.data;

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["service", id] });
    queryClient.invalidateQueries({ queryKey: ["service-logs", id] });
    queryClient.invalidateQueries({ queryKey: ["service-events", id] });
  };

  const actionMutation = useMutation({
    mutationFn: (action: "start" | "stop" | "restart") => apiClient.serviceAction(id, action),
    onSuccess: () => {
      message.success("操作已提交");
      queryClient.invalidateQueries({ queryKey: ["services"] });
      refresh();
    }
  });

  const deleteMutation = useMutation({
    mutationFn: () => apiClient.deleteService(id),
    onSuccess: () => {
      message.success("删除任务已提交");
      queryClient.invalidateQueries({ queryKey: ["services"] });
      navigate("#/services");
    }
  });

  return (
    <>
      <PageHeader
        title={service?.name || "服务详情"}
        subtitle={`${service?.template_type || "-"} · ${service?.node?.name || service?.node_id || "-"} · ${service?.image || "-"}`}
        actions={
          <Space wrap>
            <Button icon={<ArrowLeftOutlined />} onClick={() => navigate("#/services")}>返回</Button>
            <Button icon={<ReloadOutlined />} onClick={refresh}>刷新</Button>
            {canAction ? <Button icon={<PlayCircleOutlined />} onClick={() => actionMutation.mutate("start")}>启动</Button> : null}
            {canAction ? <Button icon={<PauseCircleOutlined />} onClick={() => actionMutation.mutate("stop")}>停止</Button> : null}
            {canAction ? <Button type="primary" icon={<RetweetOutlined />} onClick={() => actionMutation.mutate("restart")}>重启</Button> : null}
            {canDelete ? (
              <Popconfirm title="确认删除该服务？" onConfirm={() => deleteMutation.mutate()}>
                <Button danger icon={<DeleteOutlined />}>删除</Button>
              </Popconfirm>
            ) : null}
          </Space>
        }
      />
      <Space direction="vertical" size={18} style={{ width: "100%" }}>
        <Card className="surface-card" loading={serviceQuery.isLoading}>
          {service ? (
            <Descriptions bordered column={{ xs: 1, md: 2, xl: 3 }}>
              <Descriptions.Item label="状态"><StatusTag status={serviceDisplayStatus(service)} /></Descriptions.Item>
              <Descriptions.Item label="健康"><StatusTag status={serviceDisplayHealth(service)} /></Descriptions.Item>
              <Descriptions.Item label="访问地址">{service.access_url ? <a href={service.access_url} target="_blank" rel="noreferrer">{service.access_url}</a> : "-"}</Descriptions.Item>
              <Descriptions.Item label="调度方式">{valueOrDash(service.scheduling_mode || "node")}</Descriptions.Item>
              <Descriptions.Item label="算力池">{valueOrDash(service.pool_name || service.pool?.name || service.pool_id)}</Descriptions.Item>
              <Descriptions.Item label="最终节点">{valueOrDash(service.node?.name || service.node_id)}</Descriptions.Item>
              <Descriptions.Item label="Namespace">{valueOrDash(service.namespace)}</Descriptions.Item>
              <Descriptions.Item label="Workload">{valueOrDash(service.workload_name)}</Descriptions.Item>
              <Descriptions.Item label="Service">{valueOrDash(service.service_name)}</Descriptions.Item>
              <Descriptions.Item label="最近错误" span={3}>{valueOrDash(service.last_error)}</Descriptions.Item>
            </Descriptions>
          ) : null}
        </Card>
        <Card className="surface-card" title="运行资源">
          <Descriptions column={{ xs: 1, md: 2, xl: 4 }}>
            <Descriptions.Item label="Pod">{valueOrDash(service?.resource_summary?.pod_name)}</Descriptions.Item>
            <Descriptions.Item label="Phase">{valueOrDash(service?.resource_summary?.phase)}</Descriptions.Item>
            <Descriptions.Item label="CPU">{valueOrDash(service?.resource_summary?.cpu_usage_percent)}%</Descriptions.Item>
            <Descriptions.Item label="内存">{formatBytes(Number(service?.resource_summary?.memory_used_bytes || 0))}</Descriptions.Item>
            <Descriptions.Item label="加速器">{valueOrDash(service?.resource_summary?.accelerator_usage_percent)}%</Descriptions.Item>
            <Descriptions.Item label="重启次数">{valueOrDash(service?.resource_summary?.restart_count)}</Descriptions.Item>
            <Descriptions.Item label="运行阶段" span={2}>{valueOrDash(serviceRuntimeMessage(service))}</Descriptions.Item>
          </Descriptions>
        </Card>
        <Tabs
          items={[
            {
              key: "logs",
              label: "日志",
              children: (
                <pre className="log-box">
                  {canViewLogs ? (logsQuery.data?.lines || []).map((line) => `[${formatTime(line.timestamp)}] ${line.level || "info"} ${line.message || ""}`).join("\n") || "暂无日志" : "当前账号没有查看日志的权限"}
                </pre>
              )
            },
            {
              key: "events",
              label: "事件",
              children: (
                <ConsoleTable<ServiceEvent>
                  rowKey={(row, index) => row.id || `${row.reason}-${index}`}
                  dataSource={eventsQuery.data || service?.events || []}
                  pagination={false}
                  columns={[
                    { title: "级别", dataIndex: "severity", render: (severity) => <StatusTag status={severity} /> },
                    { title: "原因", dataIndex: "reason" },
                    { title: "说明", dataIndex: "message" },
                    { title: "时间", dataIndex: "created_at", render: formatTime }
                  ]}
                />
              )
            },
            {
              key: "params",
              label: "参数",
              children: <Typography.Paragraph><pre className="service-params-box">{JSON.stringify(service?.parameters || {}, null, 2)}</pre></Typography.Paragraph>
            }
          ]}
        />
      </Space>
    </>
  );
}
