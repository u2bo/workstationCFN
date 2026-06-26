import { App as AntdApp, Button, Card, Descriptions, Space, Tabs, Typography } from "antd";
import { ArrowLeftOutlined, DeleteOutlined, ReloadOutlined, RetweetOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../api/client";
import { ConsoleTable } from "../../components/ConsoleTable";
import { OperationLinks, operationColumnWidth } from "../../components/OperationLinks";
import { PageHeader } from "../../components/PageHeader";
import { StatusTag } from "../../components/StatusTag";
import { etaConfidenceLabel, etaStatusLabel, etaTooltipText, formatEtaStartRange, formatEtaWaitRange } from "../../utils/eta";
import { formatComputeReservationSummary, formatDurationSeconds, formatTime, valueOrDash } from "../../utils/format";
import type { ComputeTaskEvent, ComputeTaskLogLine, ComputeTaskReservation, ComputeTaskRun } from "../../types";

function runResultValue(row: ComputeTaskRun, key: string) {
  return valueOrDash(row.result?.[key]);
}

function recordValue(value: unknown) {
  if (!value || typeof value !== "object" || Array.isArray(value)) return undefined;
  return value as Record<string, unknown>;
}

function governanceReasonLabel(value: unknown) {
  switch (String(value || "")) {
    case "CONCURRENCY_LIMIT":
      return "全局并发限制";
    case "NODE_CONCURRENCY_LIMIT":
      return "节点并发限制";
    case "QUEUE_PAUSED":
      return "队列已暂停";
    case "QUEUE_CONCURRENCY_LIMIT":
      return "队列活跃任务达到上限";
    case "QUEUE_POOL_CONFLICT":
      return "队列绑定算力池冲突";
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

function countLimitText(count: unknown, limit: unknown) {
  return `${valueOrDash(count)} / ${valueOrDash(limit)}`;
}

export function TaskDetailPage({ id, navigate }: { id: string; navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const { message } = AntdApp.useApp();
  const taskQuery = useQuery({ queryKey: ["compute-task", id], queryFn: () => apiClient.computeTask(id) });
  const logsQuery = useQuery({ queryKey: ["compute-task-logs", id], queryFn: () => apiClient.computeTaskLogs(id, 200) });
  const task = taskQuery.data;
  const scheduleResult = recordValue(task?.schedule_result);
  const governance = recordValue(scheduleResult?.governance);
  const queue = recordValue(scheduleResult?.queue) || recordValue(task?.queue);
  const quota = recordValue(scheduleResult?.quota);
  const quotaChecks = Array.isArray(quota?.checks) ? quota.checks.map(recordValue).filter(Boolean) : [];
  const resources = recordValue(scheduleResult?.resources);
  const schedulePool = recordValue(scheduleResult?.pool) || recordValue(task?.pool);

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["compute-task", id] });
    queryClient.invalidateQueries({ queryKey: ["compute-task-logs", id] });
    queryClient.invalidateQueries({ queryKey: ["compute-tasks"] });
  };

  const retryTask = useMutation({
    mutationFn: () => apiClient.retryComputeTask(id, { parameters: { simulate_failure: false } }),
    onSuccess: () => {
      message.success("任务已重新提交");
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "重试任务失败")
  });

  const deleteTask = useMutation({
    mutationFn: () => apiClient.deleteComputeTask(id),
    onSuccess: () => {
      message.success("任务已删除");
      navigate("#/tasks");
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "删除任务失败")
  });

  return (
    <>
      <PageHeader
        title={task?.name || "任务详情"}
        subtitle={task ? `${task.task_type} · ${task.runner_type || "-"}` : "加载中"}
        actions={
          <Space>
            <Button icon={<ArrowLeftOutlined />} onClick={() => navigate("#/tasks")}>返回</Button>
            <Button icon={<ReloadOutlined />} onClick={refresh}>刷新</Button>
            <Button icon={<RetweetOutlined />} loading={retryTask.isPending} onClick={() => retryTask.mutate()}>重试</Button>
            <Button danger icon={<DeleteOutlined />} loading={deleteTask.isPending} onClick={() => deleteTask.mutate()}>删除</Button>
          </Space>
        }
      />

      <Card className="surface-card" loading={taskQuery.isLoading}>
        {task ? (
          <Descriptions column={3} bordered size="small">
            <Descriptions.Item label="状态"><StatusTag status={task.status} /></Descriptions.Item>
            <Descriptions.Item label="节点">{task.node?.name || task.node_id || "-"}</Descriptions.Item>
            <Descriptions.Item label="镜像">{task.image}</Descriptions.Item>
            <Descriptions.Item label="调度方式">{valueOrDash(task.scheduling_mode)}</Descriptions.Item>
            <Descriptions.Item label="算力池">{valueOrDash(task.pool_name || schedulePool?.name || task.pool_id)}</Descriptions.Item>
            <Descriptions.Item label="所属队列">{valueOrDash(task.queue_name || queue?.queue_name || queue?.name || task.queue_id)}</Descriptions.Item>
            <Descriptions.Item label="队列状态">{task.queue_status || queue?.status ? <StatusTag status={String(task.queue_status || queue?.status)} /> : "-"}</Descriptions.Item>
            <Descriptions.Item label="进度">{task.progress_percent || 0}%</Descriptions.Item>
            <Descriptions.Item label="当前步骤">{valueOrDash(task.current_step)}</Descriptions.Item>
            <Descriptions.Item label="外部 Job">{valueOrDash(task.external_job_id)}</Descriptions.Item>
            <Descriptions.Item label="队列位置">{task.queue_position ? `#${task.queue_position}` : "-"}</Descriptions.Item>
            <Descriptions.Item label="等待时长">{formatDurationSeconds(task.queue_wait_seconds)}</Descriptions.Item>
            <Descriptions.Item label="预留状态">{task.reservation?.status ? <StatusTag status={String(task.reservation.status)} /> : "-"}</Descriptions.Item>
            <Descriptions.Item label="调度限制">{governanceReasonLabel(governance?.blocked_by)}</Descriptions.Item>
            <Descriptions.Item label="全局并发">{countLimitText(governance?.global_active_count, governance?.global_active_limit)}</Descriptions.Item>
            <Descriptions.Item label="节点并发">{countLimitText(governance?.node_active_count, governance?.node_active_limit)}</Descriptions.Item>
            <Descriptions.Item label="创建时间">{formatTime(task.created_at)}</Descriptions.Item>
            <Descriptions.Item label="开始时间">{formatTime(task.started_at)}</Descriptions.Item>
            <Descriptions.Item label="结束时间">{formatTime(task.finished_at)}</Descriptions.Item>
            <Descriptions.Item label="资源预留" span={3}>{formatComputeReservationSummary(task.reservation_summary)}</Descriptions.Item>
            <Descriptions.Item label="错误" span={3}>{valueOrDash(task.error_message || task.error_code)}</Descriptions.Item>
          </Descriptions>
        ) : null}
      </Card>

      <Card className="surface-card" title="ETA 估算" style={{ marginTop: 16 }} loading={taskQuery.isLoading}>
        {task ? (
          <Descriptions column={{ xs: 1, md: 2, xl: 3 }} bordered size="small">
            <Descriptions.Item label="估算状态">{etaStatusLabel(task.eta?.status)}</Descriptions.Item>
            <Descriptions.Item label="预计等待">{formatEtaWaitRange(task.eta)}</Descriptions.Item>
            <Descriptions.Item label="预计开始">{formatEtaStartRange(task.eta)}</Descriptions.Item>
            <Descriptions.Item label="队列位置">{task.eta?.queue_position ? `#${task.eta.queue_position}` : task.queue_position ? `#${task.queue_position}` : "-"}</Descriptions.Item>
            <Descriptions.Item label="置信度">{etaConfidenceLabel(task.eta?.confidence)}</Descriptions.Item>
            <Descriptions.Item label="阻塞原因">{valueOrDash(task.eta?.blocking_reason)}</Descriptions.Item>
            <Descriptions.Item label="估算依据" span={3}>
              <Typography.Text style={{ whiteSpace: "pre-line" }}>{etaTooltipText(task.eta)}</Typography.Text>
            </Descriptions.Item>
          </Descriptions>
        ) : null}
      </Card>

      <Card className="surface-card" title="调度与预留" style={{ marginTop: 16 }} loading={taskQuery.isLoading}>
        {task ? (
          <Descriptions column={{ xs: 1, md: 2, xl: 3 }} bordered size="small">
            <Descriptions.Item label="调度原因">{valueOrDash(task.error_message || task.current_step)}</Descriptions.Item>
            <Descriptions.Item label="阻塞原因">{governanceReasonLabel(queue?.blocked_by || governance?.blocked_by || resources?.reason || task.error_code)}</Descriptions.Item>
            <Descriptions.Item label="所属队列">{valueOrDash(task.queue_name || queue?.queue_name || queue?.name || task.queue_id)}</Descriptions.Item>
            <Descriptions.Item label="队列活跃">{countLimitText(queue?.active_count, queue?.active_limit)}</Descriptions.Item>
            <Descriptions.Item label="队列状态">{queue?.status ? <StatusTag status={String(queue.status)} /> : valueOrDash(task.queue_status)}</Descriptions.Item>
            <Descriptions.Item label="全局并发">{countLimitText(governance?.global_active_count, governance?.global_active_limit)}</Descriptions.Item>
            <Descriptions.Item label="节点并发">{countLimitText(governance?.node_active_count, governance?.node_active_limit)}</Descriptions.Item>
            <Descriptions.Item label="本次申请">{formatComputeReservationSummary(recordValue(resources?.request))}</Descriptions.Item>
            <Descriptions.Item label="已预留">{formatComputeReservationSummary(task.reservation_summary || recordValue(resources?.reserved))}</Descriptions.Item>
            <Descriptions.Item label="可用容量">{formatComputeReservationSummary(recordValue(resources?.capacity))}</Descriptions.Item>
            <Descriptions.Item label="当前步骤">{valueOrDash(task.current_step)}</Descriptions.Item>
            <Descriptions.Item label="错误码">{valueOrDash(task.error_code)}</Descriptions.Item>
          </Descriptions>
        ) : null}
      </Card>

      <Card className="surface-card" title="额度检查" style={{ marginTop: 16 }} loading={taskQuery.isLoading}>
        <Descriptions column={{ xs: 1, md: 2, xl: 3 }} bordered size="small">
          <Descriptions.Item label="命中规则">{quotaChecks.length ? quotaChecks.map((item) => valueOrDash(item?.policy_name || item?.policy_id)).join(" / ") : "未命中"}</Descriptions.Item>
          <Descriptions.Item label="检查结果">{quotaChecks.length ? quotaChecks.map((item) => governanceReasonLabel(item?.blocked_by || item?.code || item?.result)).join(" / ") : "通过或未执行"}</Descriptions.Item>
          <Descriptions.Item label="用户">{valueOrDash(quota?.subject_name || quota?.subject_id || task?.created_by)}</Descriptions.Item>
          <Descriptions.Item label="首个阻塞码">{valueOrDash(quotaChecks[0]?.blocked_by || quotaChecks[0]?.code || task?.error_code)}</Descriptions.Item>
          <Descriptions.Item label="资源请求">{formatComputeReservationSummary(recordValue(quotaChecks[0]?.request) || recordValue(resources?.request))}</Descriptions.Item>
          <Descriptions.Item label="预计占用">{formatComputeReservationSummary(recordValue(quotaChecks[0]?.projected))}</Descriptions.Item>
          <Descriptions.Item label="当前用量">{formatComputeReservationSummary(recordValue(quotaChecks[0]?.usage))}</Descriptions.Item>
          <Descriptions.Item label="额度上限">{formatComputeReservationSummary(recordValue(quotaChecks[0]?.limits))}</Descriptions.Item>
          <Descriptions.Item label="处理建议">{quotaChecks.length ? "等待运行任务释放资源，或调整用户额度/任务资源请求。" : "当前任务未被额度规则阻塞。"}</Descriptions.Item>
        </Descriptions>
      </Card>

      <Card className="surface-card" style={{ marginTop: 16 }}>
        <Tabs
          items={[
            {
              key: "runs",
              label: "运行记录",
              children: (
                <ConsoleTable<ComputeTaskRun>
                  rowKey="id"
                  dataSource={task?.runs || []}
                  pagination={false}
                  columns={[
                    { title: "尝试", dataIndex: "attempt", width: 90 },
                    { title: "状态", dataIndex: "status", width: 120, render: (status) => <StatusTag status={status} /> },
                    { title: "Runner", dataIndex: "runner_type", width: 120 },
                    { title: "外部 Job", dataIndex: "external_job_id", width: 220, ellipsis: true },
                    { title: "Namespace", key: "namespace", width: 150, ellipsis: true, render: (_, row) => runResultValue(row, "namespace") },
                    { title: "Job", key: "job_name", width: 180, ellipsis: true, render: (_, row) => runResultValue(row, "job_name") },
                    { title: "Pod", key: "pod_name", width: 220, ellipsis: true, render: (_, row) => runResultValue(row, "pod_name") },
                    { title: "开始时间", dataIndex: "started_at", width: 190, render: formatTime },
                    { title: "结束时间", dataIndex: "finished_at", width: 190, render: formatTime }
                  ]}
                />
              )
            },
            {
              key: "reservations",
              label: "资源预留",
              children: (
                <ConsoleTable<ComputeTaskReservation>
                  rowKey="id"
                  dataSource={task?.reservations || []}
                  pagination={false}
                  columns={[
                    { title: "状态", dataIndex: "status", width: 120, render: (status) => <StatusTag status={status} /> },
                    { title: "节点", dataIndex: "node_id", width: 220, ellipsis: true },
                    { title: "资源", key: "reservation_summary", width: 260, render: (_, row) => formatComputeReservationSummary(row) },
                    { title: "原因", dataIndex: "reason", width: 220, ellipsis: true, render: valueOrDash },
                    { title: "预留时间", dataIndex: "reserved_at", width: 190, render: formatTime },
                    { title: "释放时间", dataIndex: "released_at", width: 190, render: formatTime },
                    { title: "Run", dataIndex: "run_id", width: 220, ellipsis: true, render: valueOrDash }
                  ]}
                />
              )
            },
            {
              key: "events",
              label: "事件",
              children: (
                <ConsoleTable<ComputeTaskEvent>
                  rowKey="id"
                  dataSource={task?.events || []}
                  pagination={false}
                  columns={[
                    { title: "级别", dataIndex: "severity", width: 100, render: (status) => <StatusTag status={status} /> },
                    { title: "原因", dataIndex: "reason", width: 150 },
                    { title: "消息", dataIndex: "message", width: 420 },
                    { title: "时间", dataIndex: "created_at", width: 190, render: formatTime },
                    {
                      title: "操作",
                      key: "actions",
                      width: operationColumnWidth([{ key: "copy", label: "复制" }]),
                      fixed: "right",
                      render: (_, row) => <OperationLinks items={[{ key: "copy", label: "复制", onClick: () => navigator.clipboard?.writeText(row.message) }]} />
                    }
                  ]}
                />
              )
            },
            {
              key: "logs",
              label: "日志",
              children: (
                <ConsoleTable<ComputeTaskLogLine>
                  rowKey="id"
                  dataSource={logsQuery.data?.lines || []}
                  loading={logsQuery.isLoading}
                  pagination={false}
                  columns={[
                    { title: "时间", dataIndex: "created_at", width: 190, render: formatTime },
                    { title: "来源", dataIndex: "source", width: 120 },
                    { title: "内容", dataIndex: "message", width: 620 }
                  ]}
                />
              )
            }
          ]}
        />
      </Card>
    </>
  );
}
