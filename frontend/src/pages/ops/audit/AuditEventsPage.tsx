import { useMemo, useState } from "react";
import { App as AntdApp, Button, Card, Descriptions, Drawer, Input, Select, Space, Tag, Tooltip, Typography } from "antd";
import { DownloadOutlined, ReloadOutlined, SearchOutlined } from "@ant-design/icons";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient, getStoredToken } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { EmptyAction } from "../../../components/EmptyAction";
import { OperationLinks, operationColumnWidth } from "../../../components/OperationLinks";
import { PageHeader } from "../../../components/PageHeader";
import { StatusTag } from "../../../components/StatusTag";
import { useAuthStore } from "../../../store/auth";
import type { AuditEvent } from "../../../types";
import { formatTime, valueOrDash } from "../../../utils/format";
import { hasPermission, permissionCodes } from "../../../utils/permissions";

type AuditFilters = {
  page: number;
  page_size: number;
  keyword?: string;
  client_type?: string;
  module?: string;
  action?: string;
  result?: string;
};

const auditActionWidth = operationColumnWidth([{ key: "detail", label: "详情" }]);

const moduleOptions = [
  { label: "全部模块", value: "" },
  { label: "认证", value: "auth" },
  { label: "用户", value: "users" },
  { label: "角色", value: "roles" },
  { label: "平台配置", value: "platform_config" },
  { label: "节点", value: "nodes" },
  { label: "服务", value: "services" },
  { label: "算力任务", value: "compute_tasks" },
  { label: "算力池", value: "compute_pools" },
  { label: "队列", value: "compute_queues" },
  { label: "额度", value: "compute_quotas" },
  { label: "审计", value: "audit" }
];

const resultOptions = [
  { label: "全部结果", value: "" },
  { label: "成功", value: "success" },
  { label: "失败", value: "failure" },
  { label: "拒绝", value: "denied" }
];

const clientOptions = [
  { label: "全部客户端", value: "" },
  { label: "Web 控制台", value: "web_console" },
  { label: "API 客户端", value: "api_client" },
  { label: "安装向导", value: "install_wizard" },
  { label: "系统初始化", value: "system_setup" },
  { label: "未知客户端", value: "unknown" }
];

function jsonBlock(value?: Record<string, unknown>) {
  return <pre className="command-box">{JSON.stringify(value || {}, null, 2)}</pre>;
}

function objectText(row: AuditEvent) {
  const name = row.object_name || row.object_id || "-";
  const id = row.object_id && row.object_id !== name ? row.object_id : "";
  return { name, id };
}

export function AuditEventsPage() {
  const queryClient = useQueryClient();
  const { message } = AntdApp.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const canExport = hasPermission(currentUser, permissionCodes.auditExport);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [keywordInput, setKeywordInput] = useState("");
  const [keyword, setKeyword] = useState("");
  const [module, setModule] = useState("");
  const [result, setResult] = useState("");
  const [clientType, setClientType] = useState("");
  const [activeEventId, setActiveEventId] = useState("");
  const [exporting, setExporting] = useState(false);

  const filters = useMemo<AuditFilters>(
    () => ({
      page,
      page_size: pageSize,
      keyword,
      module,
      result,
      client_type: clientType
    }),
    [clientType, keyword, module, page, pageSize, result]
  );

  const auditEventsQuery = useQuery({
    queryKey: ["audit-events", filters],
    queryFn: () => apiClient.auditEvents(filters)
  });
  const activeEventQuery = useQuery({
    queryKey: ["audit-event", activeEventId],
    queryFn: () => apiClient.auditEvent(activeEventId),
    enabled: Boolean(activeEventId)
  });

  const events = auditEventsQuery.data?.items || [];
  const pagination = auditEventsQuery.data?.pagination;
  const activeEvent = activeEventQuery.data;

  const applyKeyword = () => {
    setPage(1);
    setKeyword(keywordInput.trim());
  };

  const exportCSV = async () => {
    setExporting(true);
    try {
      const token = getStoredToken();
      const response = await fetch(apiClient.auditEventsExportUrl({ ...filters, page: undefined, page_size: undefined }), {
        headers: {
          authorization: token ? `Bearer ${token}` : "",
          "x-workstation-client": "web_console"
        }
      });
      if (!response.ok) throw new Error(response.statusText || "导出失败");
      const blob = await response.blob();
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = `audit-events-${Date.now()}.csv`;
      link.click();
      URL.revokeObjectURL(url);
      message.success("审计记录已导出");
    } catch (error) {
      message.error(error instanceof Error ? error.message : "审计导出失败");
    } finally {
      setExporting(false);
    }
  };

  return (
    <>
      <PageHeader
        title="操作审计"
        subtitle={`记录平台管理操作，当前筛选共 ${pagination?.total || 0} 条`}
        actions={
          <Space wrap>
            <Input
              allowClear
              value={keywordInput}
              style={{ width: 240 }}
              placeholder="搜索用户 / 对象 / 请求ID"
              onChange={(event) => setKeywordInput(event.target.value)}
              onPressEnter={applyKeyword}
            />
            <Button icon={<SearchOutlined />} onClick={applyKeyword}>
              搜索
            </Button>
            <Select value={module} style={{ width: 140 }} options={moduleOptions} onChange={(value) => { setPage(1); setModule(value); }} />
            <Select value={result} style={{ width: 120 }} options={resultOptions} onChange={(value) => { setPage(1); setResult(value); }} />
            <Select value={clientType} style={{ width: 150 }} options={clientOptions} onChange={(value) => { setPage(1); setClientType(value); }} />
            <Button icon={<ReloadOutlined />} onClick={() => queryClient.invalidateQueries({ queryKey: ["audit-events"] })}>
              刷新
            </Button>
            <Button icon={<DownloadOutlined />} disabled={!canExport} loading={exporting} onClick={exportCSV}>
              导出 CSV
            </Button>
          </Space>
        }
      />

      <Card className="surface-card" loading={auditEventsQuery.isLoading}>
        {events.length ? (
          <ConsoleTable<AuditEvent>
            rowKey="id"
            dataSource={events}
            pagination={{
              current: pagination?.page || page,
              pageSize: pagination?.page_size || pageSize,
              total: pagination?.total || 0,
              showSizeChanger: true,
              showTotal: (total) => `共 ${total} 条`,
              onChange: (nextPage, nextPageSize) => {
                setPage(nextPage);
                setPageSize(nextPageSize || 20);
              }
            }}
            columns={[
              {
                title: "时间",
                dataIndex: "event_time",
                width: 180,
                render: formatTime
              },
              {
                title: "用户",
                width: 160,
                render: (_, row) => (
                  <Space direction="vertical" size={2}>
                    <Typography.Text ellipsis={{ tooltip: row.actor_display_name || row.actor_username || "-" }}>
                      {valueOrDash(row.actor_display_name || row.actor_username)}
                    </Typography.Text>
                    <Typography.Text type="secondary" ellipsis={{ tooltip: row.actor_username || row.actor_user_id || "-" }}>
                      {valueOrDash(row.actor_username || row.actor_user_id)}
                    </Typography.Text>
                  </Space>
                )
              },
              {
                title: "访问客户端",
                dataIndex: "client_name",
                width: 150,
                render: (_, row) => (
                  <Space direction="vertical" size={2}>
                    <Typography.Text>{valueOrDash(row.client_name)}</Typography.Text>
                    <Typography.Text type="secondary" ellipsis={{ tooltip: row.ip_address || "-" }}>
                      {valueOrDash(row.ip_address)}
                    </Typography.Text>
                  </Space>
                )
              },
              {
                title: "模块 / 动作",
                width: 170,
                render: (_, row) => (
                  <Space direction="vertical" size={2}>
                    <Tag>{row.module}</Tag>
                    <Typography.Text ellipsis={{ tooltip: row.action }}>{row.action}</Typography.Text>
                  </Space>
                )
              },
              {
                title: "对象",
                width: 220,
                render: (_, row) => {
                  const target = objectText(row);
                  return (
                    <Space direction="vertical" size={2}>
                      <Typography.Text ellipsis={{ tooltip: target.name }}>{target.name}</Typography.Text>
                      <Typography.Text type="secondary" ellipsis={{ tooltip: target.id || row.object_type }}>
                        {target.id || row.object_type}
                      </Typography.Text>
                    </Space>
                  );
                }
              },
              {
                title: "结果",
                dataIndex: "result",
                width: 110,
                render: (value: string) => <StatusTag status={value} />
              },
              {
                title: "失败原因",
                dataIndex: "failure_reason",
                width: 220,
                ellipsis: true,
                render: (value: string) => (
                  <Tooltip title={value || ""}>
                    <Typography.Text ellipsis>{valueOrDash(value)}</Typography.Text>
                  </Tooltip>
                )
              },
              {
                title: "请求ID",
                dataIndex: "request_id",
                width: 180,
                ellipsis: true,
                render: (value: string) => <Typography.Text ellipsis={{ tooltip: value || "-" }}>{valueOrDash(value)}</Typography.Text>
              },
              {
                title: "操作",
                key: "actions",
                width: auditActionWidth,
                fixed: "right",
                render: (_, row) => <OperationLinks items={[{ key: "detail", label: "详情", primary: true, onClick: () => setActiveEventId(row.id) }]} />
              }
            ]}
          />
        ) : (
          <EmptyAction description="当前筛选条件下没有审计记录。" />
        )}
      </Card>

      <Drawer
        title="审计详情"
        width={640}
        open={Boolean(activeEventId)}
        onClose={() => setActiveEventId("")}
        destroyOnClose
      >
        {activeEvent ? (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <Descriptions bordered column={1} size="small">
              <Descriptions.Item label="事件时间">{formatTime(activeEvent.event_time)}</Descriptions.Item>
              <Descriptions.Item label="用户">{valueOrDash(activeEvent.actor_display_name || activeEvent.actor_username)}</Descriptions.Item>
              <Descriptions.Item label="角色">{valueOrDash(activeEvent.actor_role_code)}</Descriptions.Item>
              <Descriptions.Item label="访问客户端">{valueOrDash(activeEvent.client_name)}</Descriptions.Item>
              <Descriptions.Item label="IP 地址">{valueOrDash(activeEvent.ip_address)}</Descriptions.Item>
              <Descriptions.Item label="User Agent">{valueOrDash(activeEvent.user_agent)}</Descriptions.Item>
              <Descriptions.Item label="模块">{activeEvent.module}</Descriptions.Item>
              <Descriptions.Item label="动作">{activeEvent.action}</Descriptions.Item>
              <Descriptions.Item label="对象">{valueOrDash(activeEvent.object_name || activeEvent.object_id)}</Descriptions.Item>
              <Descriptions.Item label="结果"><StatusTag status={activeEvent.result} /></Descriptions.Item>
              <Descriptions.Item label="失败原因">{valueOrDash(activeEvent.failure_reason)}</Descriptions.Item>
              <Descriptions.Item label="请求ID">{valueOrDash(activeEvent.request_id)}</Descriptions.Item>
            </Descriptions>
            <Card size="small" title="变更摘要">
              {jsonBlock(activeEvent.change_summary)}
            </Card>
            <Card size="small" title="元数据">
              {jsonBlock(activeEvent.metadata)}
            </Card>
          </Space>
        ) : null}
      </Drawer>
    </>
  );
}

