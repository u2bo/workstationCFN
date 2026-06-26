import { useMemo, useState } from "react";
import { Button, Card, Input, Select, Space, Tag, Typography } from "antd";
import { ReloadOutlined, SearchOutlined } from "@ant-design/icons";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { EmptyAction } from "../../../components/EmptyAction";
import { MetricCard } from "../../../components/MetricCard";
import { PageHeader } from "../../../components/PageHeader";
import { StatusTag } from "../../../components/StatusTag";
import type { PlatformLogRecord } from "../../../types";
import { formatTime } from "../../../utils/format";

export function LogsPage() {
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [keywordInput, setKeywordInput] = useState("");
  const [keyword, setKeyword] = useState("");
  const [sourceType, setSourceType] = useState("");
  const [severity, setSeverity] = useState("");

  const summaryQuery = useQuery({ queryKey: ["platform-logs-summary"], queryFn: apiClient.platformLogsSummary });
  const logsQuery = useQuery({
    queryKey: ["platform-logs", page, pageSize, keyword, sourceType, severity],
    queryFn: () => apiClient.platformLogs({ page, pageSize, keyword, sourceType, severity })
  });

  const logs = logsQuery.data?.items || [];
  const pagination = logsQuery.data?.pagination;
  const sourceOptions = useMemo(
    () => [
      { label: "全部来源", value: "" },
      { label: "服务日志", value: "service_log" },
      { label: "服务事件", value: "service_event" },
      { label: "节点诊断", value: "node_diagnostic" },
      { label: "告警快照", value: "alert" }
    ],
    []
  );

  return (
    <>
      <PageHeader
        title="日志中心"
        subtitle={`统一检索服务日志、服务事件、节点诊断和告警快照，共 ${summaryQuery.data?.total || 0} 条记录`}
        actions={
          <Space wrap>
            <Input
              allowClear
              value={keywordInput}
              style={{ width: 260 }}
              placeholder="搜索关键字"
              onChange={(event) => setKeywordInput(event.target.value)}
              onPressEnter={() => {
                setPage(1);
                setKeyword(keywordInput.trim());
              }}
            />
            <Button
              icon={<SearchOutlined />}
              onClick={() => {
                setPage(1);
                setKeyword(keywordInput.trim());
              }}
            >
              搜索
            </Button>
            <Select value={sourceType} style={{ width: 150 }} onChange={(value) => { setPage(1); setSourceType(value); }} options={sourceOptions} />
            <Select
              value={severity}
              style={{ width: 130 }}
              onChange={(value) => {
                setPage(1);
                setSeverity(value);
              }}
              options={[
                { label: "全部级别", value: "" },
                { label: "信息", value: "info" },
                { label: "告警", value: "warning" },
                { label: "错误", value: "error" },
                { label: "严重", value: "critical" }
              ]}
            />
            <Button icon={<ReloadOutlined />} onClick={() => queryClient.invalidateQueries({ queryKey: ["platform-logs"] })}>
              刷新
            </Button>
          </Space>
        }
      />

      <div className="metric-grid">
        <MetricCard title="日志总数" value={summaryQuery.data?.total || 0} />
        <MetricCard title="错误" value={summaryQuery.data?.by_severity?.error || 0} />
        <MetricCard title="告警" value={summaryQuery.data?.by_severity?.warning || 0} />
        <MetricCard title="严重" value={summaryQuery.data?.by_severity?.critical || 0} />
      </div>

      <Card className="surface-card" loading={logsQuery.isLoading || summaryQuery.isLoading}>
        {logs.length ? (
          <ConsoleTable<PlatformLogRecord>
            rowKey="id"
            dataSource={logs}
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
                dataIndex: "log_time",
                width: 180,
                render: formatTime
              },
              {
                title: "级别",
                dataIndex: "severity",
                width: 100,
                render: (value: string) => <StatusTag status={value} />
              },
              {
                title: "来源",
                width: 180,
                render: (_, row) => (
                  <Space direction="vertical" size={2}>
                    <Typography.Text>{row.source_name || row.source_type}</Typography.Text>
                    <Tag>{row.category}</Tag>
                  </Space>
                )
              },
              {
                title: "消息",
                dataIndex: "message",
                render: (value: string) => <Typography.Text>{value}</Typography.Text>
              }
            ]}
          />
        ) : (
          <EmptyAction description="当前筛选条件下没有日志记录。" />
        )}
      </Card>
    </>
  );
}
