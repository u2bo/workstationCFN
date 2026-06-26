import { useMemo, useState } from "react";
import { App as AntdApp, Button, Card, Descriptions, Drawer, Select, Space, Typography } from "antd";
import { ReloadOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { EmptyAction } from "../../../components/EmptyAction";
import { OperationLinks, operationColumnWidth } from "../../../components/OperationLinks";
import { PageHeader } from "../../../components/PageHeader";
import { StatusTag } from "../../../components/StatusTag";
import { useAuthStore } from "../../../store/auth";
import type { PlatformAlert } from "../../../types";
import { formatTime, valueOrDash } from "../../../utils/format";
import { hasPermission, permissionCodes } from "../../../utils/permissions";

const alertSummaryColumnWidth = 360;

function AlertSummaryCell({ alert }: { alert: PlatformAlert }) {
  const title = valueOrDash(alert.title);
  const message = valueOrDash(alert.message);

  return (
    <Space className="alert-summary-cell" direction="vertical" size={2}>
      <Typography.Text className="alert-summary-title" strong ellipsis={{ tooltip: title }}>
        {title}
      </Typography.Text>
      <Typography.Text className="alert-summary-message" type="secondary" ellipsis={{ tooltip: message }}>
        {message}
      </Typography.Text>
    </Space>
  );
}

export function AlertsPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const { message } = AntdApp.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const [statusFilter, setStatusFilter] = useState<string>("all");
  const [activeAlertId, setActiveAlertId] = useState<string>("");

  const canAck = hasPermission(currentUser, permissionCodes.alertsAcknowledge);
  const canResolve = hasPermission(currentUser, permissionCodes.alertsResolve);
  const alertsActionWidth = operationColumnWidth([
    { key: "detail", label: "详情" },
    canAck ? { key: "ack", label: "确认" } : null,
    canResolve ? { key: "resolve", label: "恢复" } : null
  ]);

  const alertsQuery = useQuery({ queryKey: ["alerts"], queryFn: apiClient.alerts });
  const activeAlertQuery = useQuery({
    queryKey: ["alert", activeAlertId],
    queryFn: () => apiClient.alert(activeAlertId),
    enabled: Boolean(activeAlertId)
  });

  const ackMutation = useMutation({
    mutationFn: apiClient.acknowledgeAlert,
    onSuccess: () => {
      message.success("告警已确认");
      queryClient.invalidateQueries({ queryKey: ["alerts"] });
      queryClient.invalidateQueries({ queryKey: ["alert", activeAlertId] });
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "告警确认失败");
    }
  });

  const resolveMutation = useMutation({
    mutationFn: apiClient.resolveAlert,
    onSuccess: () => {
      message.success("告警已恢复");
      queryClient.invalidateQueries({ queryKey: ["alerts"] });
      queryClient.invalidateQueries({ queryKey: ["alert", activeAlertId] });
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "告警恢复失败");
    }
  });

  const alerts = alertsQuery.data || [];
  const filteredAlerts = useMemo(
    () => (statusFilter === "all" ? alerts : alerts.filter((item) => item.status === statusFilter)),
    [alerts, statusFilter]
  );
  const activeAlert = activeAlertQuery.data || alerts.find((item) => item.id === activeAlertId) || null;

  return (
    <>
      <PageHeader
        title="告警中心"
        subtitle={`当前共 ${alerts.length} 条告警，未处理 ${alerts.filter((item) => item.status === "open").length} 条`}
        actions={
          <Space wrap>
            <Select
              value={statusFilter}
              style={{ width: 140 }}
              onChange={setStatusFilter}
              options={[
                { label: "全部状态", value: "all" },
                { label: "未处理", value: "open" },
                { label: "已确认", value: "acknowledged" },
                { label: "已恢复", value: "resolved" }
              ]}
            />
            <Button icon={<ReloadOutlined />} onClick={() => queryClient.invalidateQueries({ queryKey: ["alerts"] })}>
              刷新
            </Button>
            <Button onClick={() => navigate("#/ops")}>运维工作台</Button>
          </Space>
        }
      />

      <Card className="surface-card" loading={alertsQuery.isLoading}>
        {filteredAlerts.length ? (
          <ConsoleTable<PlatformAlert>
            rowKey="id"
            dataSource={filteredAlerts}
            pagination={{ pageSize: 10 }}
            columns={[
              {
                title: "告警",
                width: alertSummaryColumnWidth,
                ellipsis: true,
                render: (_, row) => <AlertSummaryCell alert={row} />
              },
              {
                title: "级别",
                dataIndex: "severity",
                width: 110,
                render: (severity: string) => <StatusTag status={severity} />
              },
              {
                title: "状态",
                dataIndex: "status",
                width: 110,
                render: (status: string) => <StatusTag status={status} />
              },
              {
                title: "来源",
                width: 180,
                render: (_, row) => (
                  <Space direction="vertical" size={2}>
                    <Typography.Text>{row.source_name || row.source_type}</Typography.Text>
                    <Typography.Text type="secondary">{row.category}</Typography.Text>
                  </Space>
                )
              },
              {
                title: "最近出现",
                dataIndex: "last_seen_at",
                width: 180,
                render: formatTime
              },
              {
                title: "操作",
                key: "actions",
                width: alertsActionWidth,
                fixed: "right",
                render: (_, row) => (
                  <OperationLinks
                    items={[
                      { key: "detail", label: "详情", primary: true, onClick: () => setActiveAlertId(row.id) },
                      canAck && row.status === "open"
                        ? { key: "ack", label: "确认", loading: ackMutation.isPending, onClick: () => ackMutation.mutate(row.id) }
                        : null,
                      canResolve && row.status !== "resolved"
                        ? { key: "resolve", label: "恢复", loading: resolveMutation.isPending, onClick: () => resolveMutation.mutate(row.id) }
                        : null
                    ]}
                  />
                )
              }
            ]}
          />
        ) : (
          <EmptyAction description="当前筛选条件下没有告警。" />
        )}
      </Card>

      <Drawer
        title={activeAlert?.title || "告警详情"}
        width={560}
        open={Boolean(activeAlertId)}
        onClose={() => setActiveAlertId("")}
        destroyOnClose
      >
        {activeAlert ? (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <Descriptions bordered column={1} size="small">
              <Descriptions.Item label="级别"><StatusTag status={activeAlert.severity} /></Descriptions.Item>
              <Descriptions.Item label="状态"><StatusTag status={activeAlert.status} /></Descriptions.Item>
              <Descriptions.Item label="来源">{valueOrDash(activeAlert.source_name || activeAlert.source_type)}</Descriptions.Item>
              <Descriptions.Item label="首次出现">{formatTime(activeAlert.first_seen_at)}</Descriptions.Item>
              <Descriptions.Item label="最近出现">{formatTime(activeAlert.last_seen_at)}</Descriptions.Item>
              <Descriptions.Item label="确认时间">{formatTime(activeAlert.acked_at)}</Descriptions.Item>
              <Descriptions.Item label="恢复时间">{formatTime(activeAlert.resolved_at)}</Descriptions.Item>
              <Descriptions.Item label="出现次数">{valueOrDash(activeAlert.occurrence_count)}</Descriptions.Item>
              <Descriptions.Item label="内容">{activeAlert.message}</Descriptions.Item>
            </Descriptions>

            <Card size="small" title="扩展载荷">
              <pre className="command-box">{JSON.stringify(activeAlert.payload || {}, null, 2)}</pre>
            </Card>
          </Space>
        ) : null}
      </Drawer>
    </>
  );
}
