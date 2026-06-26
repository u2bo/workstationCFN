import { useEffect, useMemo } from "react";
import { Alert, App as AntdApp, Button, Card, Descriptions, Form, Input, Space, Tag, Typography } from "antd";
import { ReloadOutlined, SafetyCertificateOutlined, SaveOutlined, ToolOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { MetricCard } from "../../../components/MetricCard";
import { PageHeader } from "../../../components/PageHeader";
import { StatusTag } from "../../../components/StatusTag";
import { useAuthStore } from "../../../store/auth";
import type { ComponentStatus, PreflightCheck, PreflightReportRecord, ServerConfigItem } from "../../../types";
import { formatDurationSeconds, formatTime, valueOrDash } from "../../../utils/format";
import { hasPermission, permissionCodes } from "../../../utils/permissions";

function configFormValues(items: ServerConfigItem[]) {
  return items.reduce<Record<string, string>>((values, item) => {
    values[item.key] = item.pending_value || item.value || "";
    return values;
  }, {});
}

function editableConfigPatch(items: ServerConfigItem[], values: Record<string, string>) {
  return items.reduce<Record<string, string>>((patch, item) => {
    if (item.editable) patch[item.key] = values[item.key] ?? "";
    return patch;
  }, {});
}

function compactObjectValue(record: Record<string, unknown> | undefined, key: string) {
  return valueOrDash(record?.[key]);
}

function preflightStatusTag(status?: string) {
  if (status === "passed") return <Tag color="success">通过</Tag>;
  if (status === "warning") return <Tag color="warning">告警</Tag>;
  if (status === "blocked") return <Tag color="error">阻塞</Tag>;
  return <StatusTag status={status || "unknown"} />;
}

function checkSummary(checks?: PreflightCheck[]) {
  if (!checks?.length) return "-";
  const blocked = checks.filter((item) => item.severity === "blocked").length;
  const warning = checks.filter((item) => item.severity === "warning").length;
  return `${checks.length} 项 / 阻塞 ${blocked} / 告警 ${warning}`;
}

export function PlatformServerStatusPage() {
  const [form] = Form.useForm<Record<string, string>>();
  const { message } = AntdApp.useApp();
  const queryClient = useQueryClient();
  const currentUser = useAuthStore((state) => state.user);
  const canManage = hasPermission(currentUser, permissionCodes.platformServerManage);

  const statusQuery = useQuery({ queryKey: ["platform-server-status"], queryFn: apiClient.platformServerStatus });
  const configQuery = useQuery({ queryKey: ["platform-server-config"], queryFn: apiClient.platformServerConfig });
  const componentsQuery = useQuery({ queryKey: ["platform-server-components"], queryFn: apiClient.platformServerComponents });
  const reportsQuery = useQuery({ queryKey: ["platform-preflight-reports"], queryFn: apiClient.platformPreflightReports });

  const configItems = configQuery.data || [];
  const componentItems = componentsQuery.data || [];
  const reportItems = reportsQuery.data?.items || [];
  const status = statusQuery.data;

  useEffect(() => {
    if (configItems.length) form.setFieldsValue(configFormValues(configItems));
  }, [configItems, form]);

  const componentSummary = useMemo(
    () => ({
      total: componentItems.length,
      available: componentItems.filter((item) => item.status === "available").length,
      missing: componentItems.filter((item) => item.status === "missing").length
    }),
    [componentItems]
  );

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["platform-server-status"] });
    queryClient.invalidateQueries({ queryKey: ["platform-server-config"] });
    queryClient.invalidateQueries({ queryKey: ["platform-server-components"] });
    queryClient.invalidateQueries({ queryKey: ["platform-preflight-reports"] });
  };

  const saveConfigMutation = useMutation({
    mutationFn: () => apiClient.platformUpdateServerConfig({ values: editableConfigPatch(configItems, form.getFieldsValue()) }),
    onSuccess: (items) => {
      form.setFieldsValue(configFormValues(items));
      queryClient.invalidateQueries({ queryKey: ["platform-server-status"] });
      queryClient.invalidateQueries({ queryKey: ["platform-server-config"] });
      message.success("服务状态配置已保存");
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "服务状态配置保存失败")
  });

  const preflightMutation = useMutation({
    mutationFn: apiClient.platformServerPreflight,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["platform-server-status"] });
      queryClient.invalidateQueries({ queryKey: ["platform-preflight-reports"] });
      message.success("服务预检已完成");
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "服务预检失败")
  });

  return (
    <div className="page-stack platform-server-page">
      <PageHeader
        title="服务状态配置"
        subtitle="查看控制台运行状态、组件状态、服务配置和最近预检报告"
        actions={
          <Space wrap>
            <Button icon={<ReloadOutlined />} onClick={refresh}>
              刷新
            </Button>
            <Button icon={<SafetyCertificateOutlined />} loading={preflightMutation.isPending} onClick={() => preflightMutation.mutate()}>
              运行预检
            </Button>
          </Space>
        }
      />

      {status?.has_pending_restart ? (
        <Alert
          className="platform-server-alert"
          type="warning"
          showIcon
          message="存在待重启生效的配置"
          description="带有“待重启生效”标记的配置已经保存为 pending value，需要重启控制台容器后才会成为当前值。"
        />
      ) : null}

      <div className="metric-grid">
        <MetricCard title="服务状态" value={status?.status || "-"} icon={<ToolOutlined />} />
        <MetricCard title="版本" value={status?.version || "-"} />
        <MetricCard title="运行时" value={status?.runtime_mode || "-"} />
        <MetricCard title="运行时长" value={formatDurationSeconds(status?.uptime_seconds || 0)} />
      </div>

      <div className="section-grid platform-server-section-grid">
        <Card className="surface-card" title="运行信息" loading={statusQuery.isLoading}>
          <Descriptions column={1} size="small">
            <Descriptions.Item label="访问地址">{status?.public_base_url || "-"}</Descriptions.Item>
            <Descriptions.Item label="监听地址">{status?.listen_addr || "-"}</Descriptions.Item>
            <Descriptions.Item label="数据库">{compactObjectValue(status?.database, "path")}</Descriptions.Item>
            <Descriptions.Item label="k3s 状态">
              <Space wrap>
                <StatusTag status={String(status?.k3s?.status || "unknown")} />
                <Typography.Text type="secondary">{compactObjectValue(status?.k3s, "kubeconfig_path")}</Typography.Text>
              </Space>
            </Descriptions.Item>
            <Descriptions.Item label="启动时间">{formatTime(status?.started_at)}</Descriptions.Item>
          </Descriptions>
        </Card>

        <Card className="surface-card" title="组件状态" loading={componentsQuery.isLoading}>
          <Descriptions column={1} size="small">
            <Descriptions.Item label="组件总数">{componentSummary.total}</Descriptions.Item>
            <Descriptions.Item label="可用">{componentSummary.available}</Descriptions.Item>
            <Descriptions.Item label="缺失">{componentSummary.missing}</Descriptions.Item>
          </Descriptions>
        </Card>
      </div>

      <Card
        className="surface-card platform-server-config-card"
        title="服务配置"
        loading={configQuery.isLoading}
        extra={
          <Button type="primary" icon={<SaveOutlined />} loading={saveConfigMutation.isPending} disabled={!canManage} onClick={() => saveConfigMutation.mutate()}>
            保存配置
          </Button>
        }
      >
        <Form form={form} component={false}>
          <ConsoleTable<ServerConfigItem>
            rowKey="key"
            dataSource={configItems}
            pagination={false}
            columns={[
              { title: "配置项", dataIndex: "key", width: 210 },
              { title: "作用域", dataIndex: "scope", width: 110, render: (scope: string) => <Tag>{scope}</Tag> },
              { title: "当前值", dataIndex: "value", width: 240, ellipsis: true },
              {
                title: "配置值",
                key: "form_value",
                width: 280,
                render: (_, item) => (
                  <Form.Item name={item.key} style={{ marginBottom: 0 }}>
                    <Input disabled={!item.editable || !canManage} />
                  </Form.Item>
                )
              },
              {
                title: "生效方式",
                dataIndex: "requires_restart",
                width: 130,
                render: (requires_restart: boolean, item) =>
                  item.pending_value ? <Tag color="warning">待重启生效</Tag> : requires_restart ? <Tag>重启后生效</Tag> : <Tag color="success">即时生效</Tag>
              },
              { title: "说明", dataIndex: "description", ellipsis: true }
            ]}
          />
        </Form>
      </Card>

      <div className="section-grid platform-server-section-grid">
        <Card className="surface-card" title="组件明细" loading={componentsQuery.isLoading}>
          <ConsoleTable<ComponentStatus>
            rowKey="key"
            dataSource={componentItems}
            pagination={false}
            columns={[
              { title: "组件", dataIndex: "name", width: 190 },
              { title: "类型", dataIndex: "type", width: 110 },
              { title: "状态", dataIndex: "status", width: 110, render: (value: string) => <StatusTag status={value} /> },
              { title: "必要", dataIndex: "required", width: 90, render: (value: boolean) => (value ? <Tag color="error">必要</Tag> : <Tag>可选</Tag>) },
              { title: "版本/路径", dataIndex: "version_or_path", ellipsis: true },
              { title: "检查时间", dataIndex: "checked_at", width: 170, render: formatTime }
            ]}
          />
        </Card>

        <Card className="surface-card" title="预检报告" loading={reportsQuery.isLoading}>
          <ConsoleTable<PreflightReportRecord>
            rowKey="id"
            dataSource={reportItems}
            pagination={false}
            columns={[
              { title: "状态", dataIndex: "status", width: 100, render: preflightStatusTag },
              { title: "触发", dataIndex: "trigger", width: 100 },
              { title: "摘要", dataIndex: "summary", ellipsis: true },
              { title: "检查项", dataIndex: "checks", width: 150, render: checkSummary },
              { title: "时间", dataIndex: "created_at", width: 170, render: formatTime }
            ]}
          />
        </Card>
      </div>
    </div>
  );
}
