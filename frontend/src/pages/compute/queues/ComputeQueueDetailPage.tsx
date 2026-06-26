import { useState } from "react";
import { App as AntdApp, Button, Card, Descriptions, InputNumber, Modal, Space, Tooltip, Typography } from "antd";
import { ArrowLeftOutlined, ReloadOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { MetricCard } from "../../../components/MetricCard";
import { OperationLinks, operationColumnWidth } from "../../../components/OperationLinks";
import { PageHeader } from "../../../components/PageHeader";
import { StatusTag } from "../../../components/StatusTag";
import { useAuthStore } from "../../../store/auth";
import type { ComputeTask } from "../../../types";
import { etaConfidenceLabel, etaTooltipText, formatEtaWaitRange } from "../../../utils/eta";
import { formatComputeReservationSummary, formatDurationSeconds, formatTime, valueOrDash } from "../../../utils/format";
import { hasPermission, permissionCodes } from "../../../utils/permissions";
import { computeQueueDeleteDisabledReason } from "./ComputeQueuesPage";

type ReasonRow = {
  reason: string;
  count: number;
};

function reasonRows(summary?: Record<string, number>): ReasonRow[] {
  return Object.entries(summary || {}).map(([reason, count]) => ({ reason, count }));
}

function activeLimitText(value?: number | null) {
  return value && value > 0 ? value : "不限";
}

function queueBlockedLabel(value: unknown) {
  switch (String(value || "")) {
    case "QUEUE_PAUSED":
      return "队列已暂停";
    case "QUEUE_CONCURRENCY_LIMIT":
      return "队列活跃任务达到上限";
    case "QUEUE_POOL_CONFLICT":
      return "队列绑定算力池冲突";
    case "CONCURRENCY_LIMIT":
      return "全局并发限制";
    default:
      return valueOrDash(value);
  }
}

export function ComputeQueueDetailPage({ id, navigate }: { id: string; navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const { message, modal } = AntdApp.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const [priorityTask, setPriorityTask] = useState<ComputeTask | null>(null);
  const [priorityValue, setPriorityValue] = useState<number>(50);

  const queueQuery = useQuery({ queryKey: ["compute-queue", id], queryFn: () => apiClient.computeQueueDetail(id), enabled: Boolean(id) });
  const queue = queueQuery.data;
  const canPause = hasPermission(currentUser, permissionCodes.queuesPause);
  const canOperateTasks = hasPermission(currentUser, permissionCodes.queuesOperateTasks);
  const canDelete = hasPermission(currentUser, permissionCodes.queuesDelete);
  const canCancel = hasPermission(currentUser, permissionCodes.tasksCancel);
  const deleteDisabledReason = computeQueueDeleteDisabledReason(queue);

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["compute-queue", id] });
    queryClient.invalidateQueries({ queryKey: ["compute-queues"] });
    queryClient.invalidateQueries({ queryKey: ["compute-tasks"] });
    queryClient.invalidateQueries({ queryKey: ["compute-task-overview"] });
  };

  const pauseQueue = useMutation({
    mutationFn: () => apiClient.pauseComputeQueue(id),
    onSuccess: () => {
      message.success("队列已暂停");
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "队列暂停失败")
  });

  const resumeQueue = useMutation({
    mutationFn: () => apiClient.resumeComputeQueue(id),
    onSuccess: () => {
      message.success("队列已恢复");
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "队列恢复失败")
  });

  const deleteQueue = useMutation({
    mutationFn: () => apiClient.deleteComputeQueue(id),
    onSuccess: () => {
      message.success("队列已删除");
      queryClient.invalidateQueries({ queryKey: ["compute-queues"] });
      queryClient.invalidateQueries({ queryKey: ["compute-tasks"] });
      queryClient.invalidateQueries({ queryKey: ["compute-task-overview"] });
      navigate("#/compute-queues");
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "队列删除失败")
  });

  const confirmDeleteQueue = () => {
    modal.confirm({
      title: "删除队列",
      content: "只能删除没有任务历史的非默认队列。",
      okText: "删除",
      cancelText: "取消",
      okButtonProps: { danger: true },
      onOk: () => deleteQueue.mutateAsync()
    });
  };

  const updatePriority = useMutation({
    mutationFn: ({ taskID, priority }: { taskID: string; priority: number }) => apiClient.updateComputeTaskPriority(taskID, { priority }),
    onSuccess: () => {
      message.success("任务优先级已更新");
      setPriorityTask(null);
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "任务优先级更新失败")
  });

  const cancelTask = useMutation({
    mutationFn: apiClient.cancelComputeTask,
    onSuccess: () => {
      message.success("任务已取消");
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "取消任务失败")
  });

  const openPriorityModal = (task: ComputeTask) => {
    setPriorityTask(task);
    setPriorityValue(task.priority || 50);
  };

  const taskActionWidth = operationColumnWidth([
    { key: "detail", label: "详情" },
    canOperateTasks ? { key: "priority", label: "优先级" } : null,
    canCancel ? { key: "cancel", label: "取消" } : null
  ]);

  const taskColumns = (withQueueActions: boolean) => [
    {
      title: "任务",
      dataIndex: "name",
      width: 220,
      ellipsis: true,
      render: (name: string, row: ComputeTask) => <Button type="link" onClick={() => navigate(`#/tasks/${row.id}`)}>{name}</Button>
    },
    { title: "状态", dataIndex: "status", width: 110, render: (status: string) => <StatusTag status={status} /> },
    { title: "优先级", dataIndex: "priority", width: 90 },
    { title: "队列位置", dataIndex: "queue_position", width: 110, render: (value: number) => (value ? `#${value}` : "-") },
    { title: "等待", dataIndex: "queue_wait_seconds", width: 110, render: formatDurationSeconds },
    {
      title: "预计等待",
      key: "eta",
      width: 160,
      ellipsis: true,
      render: (_: unknown, row: ComputeTask) => {
        const text = formatEtaWaitRange(row.eta);
        const confidence = row.eta?.status === "estimated" && row.eta?.confidence ? ` · ${etaConfidenceLabel(row.eta.confidence)}` : "";
        return <Typography.Text ellipsis={{ tooltip: etaTooltipText(row.eta) }}>{text}{confidence}</Typography.Text>;
      }
    },
    {
      title: "原因",
      width: 220,
      ellipsis: true,
      render: (_: unknown, row: ComputeTask) => {
        const text = queueBlockedLabel(row.error_code || row.error_message || row.current_step);
        return <Typography.Text ellipsis={{ tooltip: text }}>{text}</Typography.Text>;
      }
    },
    { title: "节点", width: 160, ellipsis: true, render: (_: unknown, row: ComputeTask) => row.node?.name || row.node_id || "-" },
    { title: "创建时间", dataIndex: "created_at", width: 170, render: formatTime },
    {
      title: "操作",
      key: "actions",
      width: taskActionWidth,
      fixed: "right" as const,
      render: (_: unknown, row: ComputeTask) => (
        <OperationLinks
          items={[
            { key: "detail", label: "详情", primary: true, onClick: () => navigate(`#/tasks/${row.id}`) },
            withQueueActions && canOperateTasks && row.status === "queued" ? { key: "priority", label: "优先级", onClick: () => openPriorityModal(row) } : null,
            canCancel && ["queued", "scheduling", "running"].includes(String(row.status))
              ? {
                  key: "cancel",
                  label: "取消",
                  loading: cancelTask.isPending && cancelTask.variables === row.id,
                  onClick: () => cancelTask.mutate(row.id),
                  confirm: { title: "取消任务", description: "确认取消该算力任务？", okText: "取消任务" }
                }
              : null
          ]}
        />
      )
    }
  ];

  return (
    <>
      <PageHeader
        title={queue?.name || "队列详情"}
        subtitle={queue ? `${queue.status} · 优先级 ${queue.priority}` : id}
        actions={
          <Space>
            <Button icon={<ArrowLeftOutlined />} onClick={() => navigate("#/compute-queues")}>返回</Button>
            <Button icon={<ReloadOutlined />} onClick={refresh}>刷新</Button>
            {canPause && queue?.status === "active" ? <Button loading={pauseQueue.isPending} onClick={() => pauseQueue.mutate()}>暂停</Button> : null}
            {canPause && queue?.status === "paused" ? <Button type="primary" loading={resumeQueue.isPending} onClick={() => resumeQueue.mutate()}>恢复</Button> : null}
            {canDelete ? (
              <Tooltip title={deleteDisabledReason || undefined}>
                <span>
                  <Button danger disabled={Boolean(deleteDisabledReason)} loading={deleteQueue.isPending} onClick={confirmDeleteQueue}>删除</Button>
                </span>
              </Tooltip>
            ) : null}
          </Space>
        }
      />

      <div className="metric-grid">
        <MetricCard title="排队任务" value={queue?.queued_task_count || 0} />
        <MetricCard title="活跃任务" value={queue?.active_task_count || 0} />
        <MetricCard title="成功任务" value={queue?.succeeded_task_count || 0} />
        <MetricCard title="失败任务" value={queue?.failed_task_count || 0} />
      </div>

      <Card className="surface-card" loading={queueQuery.isLoading}>
        {queue ? (
          <Descriptions column={3} bordered size="small">
            <Descriptions.Item label="状态"><StatusTag status={queue.status} /></Descriptions.Item>
            <Descriptions.Item label="队列优先级">{queue.priority}</Descriptions.Item>
            <Descriptions.Item label="最大活跃任务">{activeLimitText(queue.max_active_tasks)}</Descriptions.Item>
            <Descriptions.Item label="绑定算力池">{queue.pool_name || queue.compute_pool_id || "-"}</Descriptions.Item>
            <Descriptions.Item label="默认队列">{queue.is_default ? "是" : "否"}</Descriptions.Item>
            <Descriptions.Item label="更新时间">{formatTime(queue.updated_at)}</Descriptions.Item>
            <Descriptions.Item label="资源预留" span={3}>{formatComputeReservationSummary(queue.reservation_summary)}</Descriptions.Item>
            <Descriptions.Item label="描述" span={3}>{queue.description || "-"}</Descriptions.Item>
          </Descriptions>
        ) : null}
      </Card>

      <Card className="surface-card" title="等待原因">
        <ConsoleTable<ReasonRow>
          rowKey="reason"
          dataSource={reasonRows(queue?.waiting_reason_summary)}
          pagination={false}
          columns={[
            { title: "原因", dataIndex: "reason", width: 220, render: queueBlockedLabel },
            { title: "任务数", dataIndex: "count", width: 100 },
            {
              title: "操作",
              key: "actions",
              width: operationColumnWidth([{ key: "refresh", label: "刷新" }]),
              fixed: "right",
              render: () => <OperationLinks items={[{ key: "refresh", label: "刷新", onClick: refresh }]} />
            }
          ]}
        />
      </Card>

      <Card className="surface-card" title="排队任务">
        <ConsoleTable<ComputeTask> rowKey="id" dataSource={queue?.queued_tasks || []} pagination={false} columns={taskColumns(true)} />
      </Card>

      <Card className="surface-card" title="活跃任务">
        <ConsoleTable<ComputeTask> rowKey="id" dataSource={queue?.active_tasks || []} pagination={false} columns={taskColumns(false)} />
      </Card>

      <Card className="surface-card" title="最近失败">
        <ConsoleTable<ComputeTask> rowKey="id" dataSource={queue?.recent_failed_tasks || []} pagination={false} columns={taskColumns(false)} />
      </Card>

      <Card className="surface-card" title="最近成功">
        <ConsoleTable<ComputeTask> rowKey="id" dataSource={queue?.recent_succeeded_tasks || []} pagination={false} columns={taskColumns(false)} />
      </Card>

      <Modal
        title="调整任务优先级"
        open={Boolean(priorityTask)}
        onCancel={() => setPriorityTask(null)}
        okText="确认"
        cancelText="取消"
        confirmLoading={updatePriority.isPending}
        onOk={() => {
          if (priorityTask) updatePriority.mutate({ taskID: priorityTask.id, priority: priorityValue });
        }}
      >
        <Space direction="vertical" style={{ width: "100%" }}>
          <Typography.Text>{priorityTask?.name}</Typography.Text>
          <InputNumber min={1} max={100} precision={0} value={priorityValue} onChange={(value) => setPriorityValue(Number(value || 50))} style={{ width: "100%" }} />
        </Space>
      </Modal>
    </>
  );
}
