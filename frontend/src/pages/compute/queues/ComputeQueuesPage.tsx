import { useState } from "react";
import { App as AntdApp, Button, Card, Form, Input, InputNumber, Modal, Select, Space, Typography } from "antd";
import { PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { MetricCard } from "../../../components/MetricCard";
import { OperationLinks, operationColumnWidth } from "../../../components/OperationLinks";
import { PageHeader } from "../../../components/PageHeader";
import { StatusTag } from "../../../components/StatusTag";
import { useAuthStore } from "../../../store/auth";
import type { ComputeQueue } from "../../../types";
import { formatComputeReservationSummary, formatTime, valueOrDash } from "../../../utils/format";
import { hasPermission, permissionCodes } from "../../../utils/permissions";

const DEFAULT_COMPUTE_QUEUE_ID = "cqueue_default";

type QueueFormValues = {
  name: string;
  description?: string;
  status: string;
  priority: number;
  max_active_tasks?: number | null;
  compute_pool_id?: string;
};

function activeLimitText(value?: number | null) {
  return value && value > 0 ? value : "不限";
}

export function computeQueueDeleteDisabledReason(queue?: ComputeQueue | null) {
  if (!queue) return "队列数据加载中";
  if (queue.is_default || queue.id === DEFAULT_COMPUTE_QUEUE_ID) return "DEFAULT_QUEUE_PROTECTED：默认队列不可删除";
  const taskCount =
    (queue.queued_task_count || 0) +
    (queue.scheduling_task_count || 0) +
    (queue.pulling_task_count || 0) +
    (queue.running_task_count || 0) +
    (queue.failed_task_count || 0) +
    (queue.succeeded_task_count || 0) +
    (queue.canceled_task_count || 0) +
    (queue.blocked_task_count || 0);
  if (taskCount > 0) return "队列仍有关联任务，请先删除或清理任务记录";
  return "";
}

export function ComputeQueuesPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const { message } = AntdApp.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const [form] = Form.useForm<QueueFormValues>();
  const [editingQueue, setEditingQueue] = useState<ComputeQueue | null>(null);
  const [modalOpen, setModalOpen] = useState(false);

  const queuesQuery = useQuery({ queryKey: ["compute-queues"], queryFn: apiClient.computeQueues });
  const poolsQuery = useQuery({ queryKey: ["compute-pools"], queryFn: apiClient.computePools });
  const queues = queuesQuery.data?.items || [];
  const summary = queuesQuery.data?.summary || {};

  const canCreate = hasPermission(currentUser, permissionCodes.queuesCreate);
  const canUpdate = hasPermission(currentUser, permissionCodes.queuesUpdate);
  const canDelete = hasPermission(currentUser, permissionCodes.queuesDelete);
  const canPause = hasPermission(currentUser, permissionCodes.queuesPause);

  const refreshQueues = () => {
    queryClient.invalidateQueries({ queryKey: ["compute-queues"] });
    queryClient.invalidateQueries({ queryKey: ["compute-tasks"] });
    queryClient.invalidateQueries({ queryKey: ["compute-task-overview"] });
  };

  const createQueue = useMutation({
    mutationFn: (payload: Partial<ComputeQueue>) => apiClient.createComputeQueue(payload),
    onSuccess: () => {
      message.success("队列已创建");
      setModalOpen(false);
      form.resetFields();
      refreshQueues();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "队列创建失败")
  });

  const updateQueue = useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: Partial<ComputeQueue> }) => apiClient.updateComputeQueue(id, payload),
    onSuccess: () => {
      message.success("队列已更新");
      setModalOpen(false);
      setEditingQueue(null);
      form.resetFields();
      refreshQueues();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "队列更新失败")
  });

  const deleteQueue = useMutation({
    mutationFn: (id: string) => apiClient.deleteComputeQueue(id),
    onSuccess: () => {
      message.success("队列已删除");
      refreshQueues();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "队列删除失败")
  });

  const pauseQueue = useMutation({
    mutationFn: (id: string) => apiClient.pauseComputeQueue(id),
    onSuccess: () => {
      message.success("队列已暂停");
      refreshQueues();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "队列暂停失败")
  });

  const resumeQueue = useMutation({
    mutationFn: (id: string) => apiClient.resumeComputeQueue(id),
    onSuccess: () => {
      message.success("队列已恢复");
      refreshQueues();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "队列恢复失败")
  });

  const openCreate = () => {
    setEditingQueue(null);
    form.setFieldsValue({ status: "active", priority: 50, max_active_tasks: null, compute_pool_id: undefined });
    setModalOpen(true);
  };

  const openEdit = (queue: ComputeQueue) => {
    setEditingQueue(queue);
    form.setFieldsValue({
      name: queue.name,
      description: queue.description,
      status: queue.status,
      priority: queue.priority,
      max_active_tasks: queue.max_active_tasks || null,
      compute_pool_id: queue.compute_pool_id || undefined
    });
    setModalOpen(true);
  };

  const submitQueue = async () => {
    const values = await form.validateFields();
    const payload: Partial<ComputeQueue> = {
      ...values,
      max_active_tasks: values.max_active_tasks || 0,
      compute_pool_id: values.compute_pool_id || undefined
    };
    if (editingQueue) updateQueue.mutate({ id: editingQueue.id, payload });
    else createQueue.mutate(payload);
  };

  const actionWidth = operationColumnWidth([
    { key: "detail", label: "详情" },
    canUpdate ? { key: "edit", label: "编辑" } : null,
    canPause ? { key: "pause", label: "暂停" } : null,
    canDelete ? { key: "delete", label: "删除" } : null
  ]);

  return (
    <>
      <PageHeader
        title="队列管理"
        subtitle={`${queues.length} 个运维队列 · ${summary.active || 0} 个启用 · ${summary.paused || 0} 个暂停`}
        actions={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={refreshQueues}>刷新</Button>
            {canCreate ? <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新建队列</Button> : null}
          </Space>
        }
      />
      <div className="metric-grid">
        <MetricCard title="队列总数" value={summary.total || queues.length} />
        <MetricCard title="排队任务" value={queues.reduce((total, item) => total + (item.queued_task_count || 0), 0)} />
        <MetricCard title="活跃任务" value={queues.reduce((total, item) => total + (item.active_task_count || 0), 0)} />
        <MetricCard title="失败任务" value={queues.reduce((total, item) => total + (item.failed_task_count || 0), 0)} />
      </div>
      <Card className="surface-card" loading={queuesQuery.isLoading}>
        <ConsoleTable<ComputeQueue>
          rowKey="id"
          dataSource={queues}
          columns={[
            {
              title: "队列",
              dataIndex: "name",
              width: 190,
              ellipsis: true,
              render: (name, row) => <Button type="link" onClick={() => navigate(`#/compute-queues/${row.id}`)}>{name}</Button>
            },
            { title: "状态", dataIndex: "status", width: 100, render: (status) => <StatusTag status={status} /> },
            { title: "优先级", dataIndex: "priority", width: 90 },
            { title: "最大活跃", dataIndex: "max_active_tasks", width: 110, render: activeLimitText },
            { title: "排队", dataIndex: "queued_task_count", width: 90, render: valueOrDash },
            { title: "活跃", dataIndex: "active_task_count", width: 90, render: valueOrDash },
            { title: "失败", dataIndex: "failed_task_count", width: 90, render: valueOrDash },
            { title: "成功", dataIndex: "succeeded_task_count", width: 90, render: valueOrDash },
            { title: "算力池", width: 150, ellipsis: true, render: (_, row) => row.pool_name || row.compute_pool_id || "-" },
            {
              title: "资源预留",
              dataIndex: "reservation_summary",
              width: 240,
              ellipsis: true,
              render: (summaryValue) => {
                const text = formatComputeReservationSummary(summaryValue);
                return <Typography.Text ellipsis={{ tooltip: text }}>{text}</Typography.Text>;
              }
            },
            { title: "更新时间", dataIndex: "updated_at", width: 170, render: formatTime },
            {
              title: "操作",
              key: "actions",
              width: actionWidth,
              fixed: "right",
              render: (_, row) => {
                const deleteDisabledReason = computeQueueDeleteDisabledReason(row);
                return (
                  <OperationLinks
                    items={[
                      { key: "detail", label: "详情", primary: true, onClick: () => navigate(`#/compute-queues/${row.id}`) },
                      canUpdate ? { key: "edit", label: "编辑", onClick: () => openEdit(row) } : null,
                      canPause && row.status === "active"
                        ? { key: "pause", label: "暂停", loading: pauseQueue.isPending && pauseQueue.variables === row.id, onClick: () => pauseQueue.mutate(row.id) }
                        : null,
                      canPause && row.status === "paused"
                        ? { key: "resume", label: "恢复", loading: resumeQueue.isPending && resumeQueue.variables === row.id, onClick: () => resumeQueue.mutate(row.id) }
                        : null,
                      canDelete
                        ? {
                            key: "delete",
                            label: "删除",
                            disabled: Boolean(deleteDisabledReason),
                            tooltip: deleteDisabledReason || undefined,
                            loading: deleteQueue.isPending && deleteQueue.variables === row.id,
                            onClick: () => deleteQueue.mutate(row.id),
                            confirm: { title: "删除队列", description: "只能删除没有任务历史的非默认队列。", okText: "删除" }
                          }
                        : null
                    ]}
                  />
                );
              }
            }
          ]}
        />
      </Card>
      <Modal
        title={editingQueue ? "编辑队列" : "新建队列"}
        open={modalOpen}
        onCancel={() => {
          setModalOpen(false);
          setEditingQueue(null);
        }}
        onOk={submitQueue}
        okText="确认"
        cancelText="取消"
        confirmLoading={createQueue.isPending || updateQueue.isPending}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="名称" rules={[{ required: true, message: "请输入队列名称" }]}>
            <Input disabled={editingQueue?.is_default} maxLength={64} />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea rows={3} maxLength={200} />
          </Form.Item>
          <Form.Item name="status" label="状态" rules={[{ required: true }]}>
            <Select
              options={[
                { label: "启用", value: "active" },
                { label: "暂停", value: "paused" }
              ]}
            />
          </Form.Item>
          <Form.Item name="priority" label="队列优先级" rules={[{ required: true }]}>
            <InputNumber min={1} max={100} precision={0} style={{ width: "100%" }} />
          </Form.Item>
          <Form.Item name="max_active_tasks" label="最大活跃任务数">
            <InputNumber min={0} precision={0} style={{ width: "100%" }} placeholder="0 表示不限" />
          </Form.Item>
          <Form.Item name="compute_pool_id" label="绑定算力池">
            <Select
              allowClear
              loading={poolsQuery.isLoading}
              placeholder="不绑定"
              options={(poolsQuery.data?.items || []).map((pool) => ({
                label: `${pool.name} · ${pool.pool_type} · ${pool.status}`,
                value: pool.id,
                disabled: pool.status !== "active"
              }))}
            />
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}
