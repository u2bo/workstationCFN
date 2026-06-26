import { App as AntdApp, Button, Card, Col, Row, Space, Statistic } from "antd";
import { PlusOutlined, ReloadOutlined, UnorderedListOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../api/client";
import { ConsoleTable } from "../../components/ConsoleTable";
import { OperationLinks, operationColumnWidth } from "../../components/OperationLinks";
import { PageHeader } from "../../components/PageHeader";
import { StatusTag } from "../../components/StatusTag";
import { useAuthStore } from "../../store/auth";
import { formatBytes, formatCPUMilli, formatComputeReservationSummary, formatDurationSeconds, formatTime } from "../../utils/format";
import { hasPermission, permissionCodes } from "../../utils/permissions";
import type { ComputeTask } from "../../types";

function canCancel(task: ComputeTask) {
  return ["queued", "scheduling", "running"].includes(String(task.status));
}

export function TasksOverviewPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const { message } = AntdApp.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const overviewQuery = useQuery({ queryKey: ["compute-task-overview"], queryFn: apiClient.computeTaskOverview });
  const overview = overviewQuery.data;
  const summary = overview?.summary || {};
  const reservationSummary = overview?.reservation_summary || {};
  const waitingReasonSummary = overview?.waiting_reason_summary || {};
  const schedulerConfig = overview?.scheduler_config || {};
  const activeTaskSummary = overview?.active_task_summary || {};
  const timeoutSummary = overview?.timeout_summary || {};
  const allowCancel = hasPermission(currentUser, permissionCodes.tasksCancel);
  const actionWidth = operationColumnWidth([
    { key: "detail", label: "详情" },
    allowCancel ? { key: "cancel", label: "取消" } : null
  ]);

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["compute-task-overview"] });
    queryClient.invalidateQueries({ queryKey: ["compute-tasks"] });
  };

  const cancelTask = useMutation({
    mutationFn: apiClient.cancelComputeTask,
    onSuccess: () => {
      message.success("任务已取消");
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "取消任务失败")
  });

  return (
    <>
      <PageHeader
        title="任务总览"
        subtitle="算力任务排队、运行、失败和完成情况"
        actions={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={refresh}>刷新</Button>
            <Button icon={<UnorderedListOutlined />} onClick={() => navigate("#/tasks")}>任务列表</Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => navigate("#/tasks/create")}>创建任务</Button>
          </Space>
        }
      />

      <div className="tasks-overview-stack">
        <Row gutter={[16, 16]} className="metric-grid-row">
          {[
            ["全部任务", summary.total || 0],
            ["运行中", summary.running || 0],
            ["排队/阻塞", (summary.queued || 0) + (summary.blocked || 0)],
            ["失败", summary.failed || 0]
          ].map(([label, value]) => (
            <Col xs={24} sm={12} lg={6} key={label}>
              <Card className="metric-card">
                <Statistic title={label} value={Number(value)} />
              </Card>
            </Col>
          ))}
        </Row>

        <Row gutter={[16, 16]} className="metric-grid-row">
          {[
            ["预留 CPU", formatCPUMilli(reservationSummary.reserved_cpu_milli || 0)],
            ["预留内存", formatBytes(reservationSummary.reserved_memory_bytes || 0)],
            ["预留 GPU", reservationSummary.reserved_gpu_count || 0],
            ["预留 NPU", reservationSummary.reserved_npu_count || 0]
          ].map(([label, value]) => (
            <Col xs={24} sm={12} lg={6} key={label}>
              <Card className="metric-card">
                <Statistic title={label} value={value} />
              </Card>
            </Col>
          ))}
        </Row>

        <Row gutter={[16, 16]} className="metric-grid-row">
          {[
            ["Active 任务", `${activeTaskSummary.global_active_count || 0} / ${schedulerConfig.max_active_tasks || "-"}`],
            ["节点并发", schedulerConfig.max_active_tasks_per_node || "-"],
            ["调度超时", formatDurationSeconds(schedulerConfig.scheduling_timeout_seconds || 0)],
            ["运行超时", schedulerConfig.running_timeout_seconds ? formatDurationSeconds(schedulerConfig.running_timeout_seconds) : "关闭"]
          ].map(([label, value]) => (
            <Col xs={24} sm={12} lg={6} key={label}>
              <Card className="metric-card">
                <Statistic title={label} value={value} />
              </Card>
            </Col>
          ))}
        </Row>

        <Row gutter={[16, 16]} className="metric-grid-row">
          {[
            ["CONCURRENCY_LIMIT", waitingReasonSummary.CONCURRENCY_LIMIT || 0],
            ["NODE_CONCURRENCY_LIMIT", waitingReasonSummary.NODE_CONCURRENCY_LIMIT || 0],
            ["INSUFFICIENT_RESOURCES", waitingReasonSummary.INSUFFICIENT_RESOURCES || 0],
            ["NO_FEASIBLE_NODE", waitingReasonSummary.NO_FEASIBLE_NODE || 0]
          ].map(([label, value]) => (
            <Col xs={24} sm={12} lg={6} key={label}>
              <Card className="metric-card">
                <Statistic title={label} value={Number(value)} />
              </Card>
            </Col>
          ))}
        </Row>

        <Card className="surface-card" title={`最近任务 · 资源预留 ${formatComputeReservationSummary(reservationSummary)} · 超时记录 ${(timeoutSummary.queued_timeout_count || 0) + (timeoutSummary.scheduling_timeout_count || 0) + (timeoutSummary.running_timeout_count || 0)}`} loading={overviewQuery.isLoading}>
          <ConsoleTable<ComputeTask>
            rowKey="id"
            dataSource={overview?.recent_tasks || []}
            pagination={false}
            columns={[
              { title: "任务名称", dataIndex: "name", width: 220, render: (name, row) => <Button type="link" onClick={() => navigate(`#/tasks/${row.id}`)}>{name}</Button> },
              { title: "类型", dataIndex: "task_type", width: 160 },
              { title: "节点", render: (_, row) => row.node?.name || row.node_id || "-", width: 180 },
              { title: "状态", dataIndex: "status", width: 120, render: (status) => <StatusTag status={status} /> },
              { title: "队列位置", dataIndex: "queue_position", width: 120, render: (value) => (value ? `#${value}` : "-") },
              { title: "资源预留", dataIndex: "reservation_summary", width: 240, render: formatComputeReservationSummary },
              { title: "进度", dataIndex: "progress_percent", width: 100, render: (value) => `${value || 0}%` },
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
                      allowCancel && canCancel(row)
                        ? {
                            key: "cancel",
                            label: "取消",
                            loading: cancelTask.isPending && cancelTask.variables === row.id,
                            onClick: () => cancelTask.mutate(row.id)
                          }
                        : null
                    ]}
                  />
                )
              }
            ]}
          />
        </Card>
      </div>
    </>
  );
}
