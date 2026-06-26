import { App as AntdApp, Button, Card, Space, Typography } from "antd";
import { PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../api/client";
import { ConsoleTable } from "../../components/ConsoleTable";
import { EmptyAction } from "../../components/EmptyAction";
import { OperationLinks, operationColumnWidth } from "../../components/OperationLinks";
import { PageHeader } from "../../components/PageHeader";
import { StatusTag } from "../../components/StatusTag";
import { useAuthStore } from "../../store/auth";
import { etaConfidenceLabel, etaTooltipText, formatEtaWaitRange } from "../../utils/eta";
import { formatComputeReservationSummary, formatDurationSeconds, formatTime, valueOrDash } from "../../utils/format";
import { hasPermission, permissionCodes } from "../../utils/permissions";
import type { ComputeTask } from "../../types";

function canCancel(task: ComputeTask) {
  return ["queued", "scheduling", "running"].includes(String(task.status));
}

function canRetry(task: ComputeTask) {
  return ["failed", "blocked", "canceled"].includes(String(task.status));
}

function taskReasonLabel(value: unknown) {
  switch (String(value || "")) {
    case "QUOTA_ACTIVE_TASKS_LIMIT":
      return "额度限制：active 任务数已满";
    case "QUOTA_QUEUED_TASKS_LIMIT":
      return "额度限制：queued 任务数已满";
    case "QUOTA_GPU_LIMIT":
      return "额度限制：GPU 不足";
    case "QUOTA_NPU_LIMIT":
      return "额度限制：NPU 不足";
    case "QUOTA_CPU_LIMIT":
      return "额度限制：CPU 不足";
    case "QUOTA_MEMORY_LIMIT":
      return "额度限制：内存不足";
    case "QUOTA_CHECK_ERROR":
      return "额度检查暂时失败";
    default:
      return valueOrDash(value);
  }
}

export function TasksPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const { message } = AntdApp.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const tasksQuery = useQuery({ queryKey: ["compute-tasks"], queryFn: apiClient.computeTasks });
  const tasks = tasksQuery.data || [];
  const allowCreate = hasPermission(currentUser, permissionCodes.tasksCreate);
  const allowCancel = hasPermission(currentUser, permissionCodes.tasksCancel);
  const allowRetry = hasPermission(currentUser, permissionCodes.tasksRetry);
  const allowDelete = hasPermission(currentUser, permissionCodes.tasksDelete);
  const actionWidth = operationColumnWidth([
    { key: "detail", label: "详情" },
    allowCancel ? { key: "cancel", label: "取消" } : null,
    allowRetry ? { key: "retry", label: "重试" } : null,
    allowDelete ? { key: "delete", label: "删除" } : null
  ]);

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["compute-tasks"] });
    queryClient.invalidateQueries({ queryKey: ["compute-task-overview"] });
  };

  const cancelTask = useMutation({
    mutationFn: apiClient.cancelComputeTask,
    onSuccess: () => {
      message.success("任务已取消");
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "取消任务失败")
  });

  const retryTask = useMutation({
    mutationFn: (id: string) => apiClient.retryComputeTask(id, { parameters: { simulate_failure: false } }),
    onSuccess: () => {
      message.success("任务已重新提交");
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "重试任务失败")
  });

  const deleteTask = useMutation({
    mutationFn: apiClient.deleteComputeTask,
    onSuccess: () => {
      message.success("任务已删除");
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "删除任务失败")
  });

  return (
    <>
      <PageHeader
        title="任务列表"
        subtitle={`${tasks.length} 个算力任务`}
        actions={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={refresh}>刷新</Button>
            {allowCreate ? <Button type="primary" icon={<PlusOutlined />} onClick={() => navigate("#/tasks/create")}>创建任务</Button> : null}
          </Space>
        }
      />

      <Card className="surface-card" loading={tasksQuery.isLoading}>
        {tasks.length ? (
          <ConsoleTable<ComputeTask>
            rowKey="id"
            dataSource={tasks}
            columns={[
              { title: "任务名称", dataIndex: "name", width: 240, render: (name, row) => <Button type="link" onClick={() => navigate(`#/tasks/${row.id}`)}>{name}</Button> },
              { title: "模板", render: (_, row) => row.template_name || row.template_id, width: 180 },
              {
                title: "队列",
                dataIndex: "queue_name",
                width: 160,
                ellipsis: true,
                render: (_, row) => (
                  <Typography.Text ellipsis={{ tooltip: row.queue_name || row.queue_id || "默认队列" }}>
                    {row.queue_name || row.queue_id || "默认队列"}
                  </Typography.Text>
                )
              },
              { title: "类型", dataIndex: "task_type", width: 160 },
              { title: "节点", render: (_, row) => row.node?.name || row.node_id || "-", width: 180 },
              { title: "状态", dataIndex: "status", width: 120, render: (status) => <StatusTag status={status} /> },
              { title: "队列位置", dataIndex: "queue_position", width: 120, render: (value) => (value ? `#${value}` : "-") },
              { title: "等待时长", dataIndex: "queue_wait_seconds", width: 130, render: formatDurationSeconds },
              {
                title: "预计等待",
                key: "eta",
                width: 170,
                ellipsis: true,
                render: (_, row) => {
                  const text = formatEtaWaitRange(row.eta);
                  const confidence = row.eta?.status === "estimated" && row.eta?.confidence ? ` · ${etaConfidenceLabel(row.eta.confidence)}` : "";
                  return <Typography.Text ellipsis={{ tooltip: etaTooltipText(row.eta) }}>{text}{confidence}</Typography.Text>;
                }
              },
              {
                title: "阶段/原因",
                key: "current_step",
                width: 240,
                ellipsis: true,
                render: (_, row) => {
                  const text = taskReasonLabel(row.error_code || row.error_message || row.current_step);
                  return (
                    <Typography.Text ellipsis={{ tooltip: text }}>
                      {text}
                  </Typography.Text>
                  );
                }
              },
              {
                title: "资源预留",
                dataIndex: "reservation_summary",
                width: 260,
                ellipsis: true,
                render: (summary) => {
                  const text = formatComputeReservationSummary(summary);
                  return <Typography.Text ellipsis={{ tooltip: text }}>{text}</Typography.Text>;
                }
              },
              { title: "进度", dataIndex: "progress_percent", width: 90, render: (value) => `${value || 0}%` },
              { title: "Runner", dataIndex: "runner_type", width: 110 },
              { title: "创建时间", dataIndex: "created_at", width: 190, render: formatTime },
              {
                title: "操作",
                key: "actions",
                width: actionWidth,
                fixed: "right",
                render: (_, row) => (
                  <OperationLinks
                    items={[
                      { key: "detail", label: "详情", primary: true, onClick: () => navigate(`#/tasks/${row.id}`) },
                      allowCancel && canCancel(row) ? { key: "cancel", label: "取消", loading: cancelTask.isPending && cancelTask.variables === row.id, onClick: () => cancelTask.mutate(row.id) } : null,
                      allowRetry && canRetry(row) ? { key: "retry", label: "重试", loading: retryTask.isPending && retryTask.variables === row.id, onClick: () => retryTask.mutate(row.id) } : null,
                      allowDelete
                        ? {
                            key: "delete",
                            label: "删除",
                            loading: deleteTask.isPending && deleteTask.variables === row.id,
                            onClick: () => deleteTask.mutate(row.id),
                            confirm: { title: "删除任务", description: "确认从控制台隐藏该算力任务记录？", okText: "删除" }
                          }
                        : null
                    ]}
                  />
                )
              }
            ]}
          />
        ) : (
          <EmptyAction description="暂无算力任务。可以创建 LLM、Embedding、Rerank 或 OCR 批处理任务。" action={allowCreate ? <Button type="primary" onClick={() => navigate("#/tasks/create")}>创建任务</Button> : undefined} />
        )}
      </Card>
    </>
  );
}
