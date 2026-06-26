import { Button, Card, Descriptions, Space, Typography } from "antd";
import { ArrowLeftOutlined, ReloadOutlined } from "@ant-design/icons";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { MetricCard } from "../../../components/MetricCard";
import { OperationLinks, operationColumnWidth } from "../../../components/OperationLinks";
import { PageHeader } from "../../../components/PageHeader";
import { StatusTag } from "../../../components/StatusTag";
import type { ComputeQuotaBlockedTask, ComputeQuotaPolicy } from "../../../types";
import { formatBytes, formatCPUMilli, formatTime, valueOrDash } from "../../../utils/format";

function metricValue(quota: ComputeQuotaPolicy | undefined, usageKey: string, limitKey: string, formatter?: (value: number) => string) {
  if (!quota) return "-";
  const usage = Number(quota.usage?.[usageKey as keyof typeof quota.usage] || 0);
  const rawLimit =
    quota.limits?.[limitKey as keyof typeof quota.limits] ??
    quota[limitKey as keyof ComputeQuotaPolicy] ??
    null;
  const limit = rawLimit === null || rawLimit === undefined ? "不限" : formatter ? formatter(Number(rawLimit)) : String(rawLimit);
  return `${formatter ? formatter(usage) : usage} / ${limit}`;
}

function scopeText(quota?: ComputeQuotaPolicy) {
  if (!quota) return "-";
  if (quota.scope_type === "queue") return `队列：${quota.queue_name || quota.queue_id || "-"}`;
  if (quota.scope_type === "pool") return `算力池：${quota.pool_name || quota.pool_id || "-"}`;
  return "全局";
}

function reasonText(value: unknown) {
  switch (String(value || "")) {
    case "QUOTA_ACTIVE_TASKS_LIMIT":
      return "用户 active 任务数已达到额度";
    case "QUOTA_QUEUED_TASKS_LIMIT":
      return "用户 queued 任务数已达到额度";
    case "QUOTA_GPU_LIMIT":
      return "用户 GPU 额度不足";
    case "QUOTA_NPU_LIMIT":
      return "用户 NPU 额度不足";
    case "QUOTA_CPU_LIMIT":
      return "用户 CPU 额度不足";
    case "QUOTA_MEMORY_LIMIT":
      return "用户内存额度不足";
    case "QUOTA_CHECK_ERROR":
      return "额度检查暂时失败";
    default:
      return valueOrDash(value);
  }
}

export function ComputeQuotaDetailPage({ id, navigate }: { id: string; navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const quotaQuery = useQuery({ queryKey: ["compute-quota", id], queryFn: () => apiClient.computeQuotaDetail(id), enabled: Boolean(id) });
  const quota = quotaQuery.data;
  const usage = quota?.usage || {};
  const remaining = quota?.remaining || {};
  const blocked_tasks = quota?.blocked_tasks || [];

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["compute-quota", id] });
    queryClient.invalidateQueries({ queryKey: ["compute-quotas"] });
  };

  return (
    <>
      <PageHeader
        title={quota?.name || "额度详情"}
        subtitle={quota ? `${quota.subject_name || quota.subject_id} · ${scopeText(quota)}` : id}
        actions={
          <Space>
            <Button icon={<ArrowLeftOutlined />} onClick={() => navigate("#/compute-quotas")}>返回</Button>
            <Button icon={<ReloadOutlined />} onClick={refresh}>刷新</Button>
          </Space>
        }
      />

      <div className="metric-grid">
        <MetricCard title="Active 使用" value={usage.active_tasks || 0} />
        <MetricCard title="Queued 使用" value={usage.queued_tasks || 0} />
        <MetricCard title="GPU 使用" value={usage.gpu_count || 0} />
        <MetricCard title="阻塞任务" value={blocked_tasks.length} />
      </div>

      <Card className="surface-card" loading={quotaQuery.isLoading}>
        {quota ? (
          <Descriptions column={3} bordered size="small">
            <Descriptions.Item label="状态"><StatusTag status={quota.status} /></Descriptions.Item>
            <Descriptions.Item label="用户">{quota.subject_name || quota.subject_id}</Descriptions.Item>
            <Descriptions.Item label="作用范围">{scopeText(quota)}</Descriptions.Item>
            <Descriptions.Item label="Active">{metricValue(quota, "active_tasks", "max_active_tasks")}</Descriptions.Item>
            <Descriptions.Item label="Queued">{metricValue(quota, "queued_tasks", "max_queued_tasks")}</Descriptions.Item>
            <Descriptions.Item label="GPU">{metricValue(quota, "gpu_count", "max_gpu_count")}</Descriptions.Item>
            <Descriptions.Item label="NPU">{metricValue(quota, "npu_count", "max_npu_count")}</Descriptions.Item>
            <Descriptions.Item label="CPU">{metricValue(quota, "cpu_milli", "max_cpu_milli", formatCPUMilli)}</Descriptions.Item>
            <Descriptions.Item label="内存">{metricValue(quota, "memory_bytes", "max_memory_bytes", formatBytes)}</Descriptions.Item>
            <Descriptions.Item label="剩余 Active">{valueOrDash(remaining.active_tasks ?? "不限")}</Descriptions.Item>
            <Descriptions.Item label="剩余 GPU">{valueOrDash(remaining.gpu_count ?? "不限")}</Descriptions.Item>
            <Descriptions.Item label="剩余内存">{remaining.memory_bytes === null || remaining.memory_bytes === undefined ? "不限" : formatBytes(remaining.memory_bytes)}</Descriptions.Item>
            <Descriptions.Item label="更新时间">{formatTime(quota.updated_at)}</Descriptions.Item>
            <Descriptions.Item label="告警" span={2}>{valueOrDash(quota.warning)}</Descriptions.Item>
            <Descriptions.Item label="描述" span={3}>{quota.description || "-"}</Descriptions.Item>
          </Descriptions>
        ) : null}
      </Card>

      <Card className="surface-card" title="被额度阻塞的任务">
        <ConsoleTable<ComputeQuotaBlockedTask>
          rowKey="id"
          dataSource={blocked_tasks}
          pagination={false}
          columns={[
            { title: "任务", dataIndex: "name", width: 220, ellipsis: true, render: (name, row) => <Button type="link" onClick={() => navigate(`#/tasks/${row.id}`)}>{name}</Button> },
            { title: "状态", dataIndex: "status", width: 110, render: (status) => <StatusTag status={status} /> },
            { title: "队列", dataIndex: "queue_name", width: 160, ellipsis: true, render: (_, row) => row.queue_name || row.queue_id || "-" },
            { title: "算力池", dataIndex: "pool_name", width: 160, ellipsis: true, render: (_, row) => row.pool_name || row.pool_id || "-" },
            {
              title: "阻塞原因",
              dataIndex: "blocked_by",
              width: 220,
              ellipsis: true,
              render: (value) => {
                const text = reasonText(value);
                return <Typography.Text ellipsis={{ tooltip: text }}>{text}</Typography.Text>;
              }
            },
            { title: "更新时间", dataIndex: "updated_at", width: 170, render: formatTime },
            {
              title: "操作",
              key: "actions",
              width: operationColumnWidth([{ key: "detail", label: "详情" }]),
              fixed: "right",
              render: (_, row) => <OperationLinks items={[{ key: "detail", label: "详情", primary: true, onClick: () => navigate(`#/tasks/${row.id}`) }]} />
            }
          ]}
        />
      </Card>
    </>
  );
}
