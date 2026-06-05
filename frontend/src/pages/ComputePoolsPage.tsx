import { useState } from "react";
import { App as AntdApp, Button, Card, Form, Input, InputNumber, Modal, Select, Space } from "antd";
import { PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../api/client";
import { ConsoleTable } from "../components/ConsoleTable";
import { MetricCard } from "../components/MetricCard";
import { OperationLinks, operationColumnWidth } from "../components/OperationLinks";
import { PageHeader } from "../components/PageHeader";
import { StatusTag } from "../components/StatusTag";
import { useAuthStore } from "../store/auth";
import type { ComputePool } from "../types";
import { formatBytes, formatTime, valueOrDash } from "../utils/format";
import { hasPermission, permissionCodes } from "../utils/permissions";

const DEFAULT_COMPUTE_POOL_ID = "cpool_default";

type PoolFormValues = {
  name: string;
  description?: string;
  pool_type: string;
  status: string;
  max_active_tasks?: number | null;
};

export function computePoolDeleteDisabledReason(pool?: Pick<ComputePool, "id" | "node_count" | "active_task_count"> | null) {
  if (!pool) return "算力池数据加载中";
  if (pool.id === DEFAULT_COMPUTE_POOL_ID) return "DEFAULT_POOL_PROTECTED：默认算力池不可删除";
  if ((pool.node_count || 0) > 0) return "算力池仍包含节点，请先移出节点";
  if ((pool.active_task_count || 0) > 0) return "算力池仍有活跃任务，请等待完成或取消";
  return "";
}

export function ComputePoolsPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const { message } = AntdApp.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const [form] = Form.useForm<PoolFormValues>();
  const [editingPool, setEditingPool] = useState<ComputePool | null>(null);
  const [modalOpen, setModalOpen] = useState(false);

  const poolsQuery = useQuery({ queryKey: ["compute-pools"], queryFn: apiClient.computePools });
  const pools = poolsQuery.data?.items || [];
  const summary = poolsQuery.data?.summary || {};
  const canCreate = hasPermission(currentUser, permissionCodes.computePoolsCreate);
  const canUpdate = hasPermission(currentUser, permissionCodes.computePoolsUpdate);
  const canDelete = hasPermission(currentUser, permissionCodes.computePoolsDelete);

  const refreshPools = () => queryClient.invalidateQueries({ queryKey: ["compute-pools"] });

  const createComputePool = useMutation({
    mutationFn: (payload: Partial<ComputePool>) => apiClient.createComputePool(payload),
    onSuccess: () => {
      message.success("算力池已创建");
      setModalOpen(false);
      form.resetFields();
      refreshPools();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "算力池创建失败")
  });

  const updateComputePool = useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: Partial<ComputePool> }) => apiClient.updateComputePool(id, payload),
    onSuccess: () => {
      message.success("算力池已更新");
      setModalOpen(false);
      setEditingPool(null);
      form.resetFields();
      refreshPools();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "算力池更新失败")
  });

  const deleteComputePool = useMutation({
    mutationFn: (id: string) => apiClient.deleteComputePool(id),
    onSuccess: () => {
      message.success("算力池已删除");
      refreshPools();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "算力池删除失败")
  });

  const openCreate = () => {
    setEditingPool(null);
    form.setFieldsValue({ pool_type: "mixed", status: "active", max_active_tasks: null });
    setModalOpen(true);
  };

  const openEdit = (pool: ComputePool) => {
    setEditingPool(pool);
    form.setFieldsValue({
      name: pool.name,
      description: pool.description,
      pool_type: pool.pool_type,
      status: pool.status,
      max_active_tasks: pool.max_active_tasks ?? null
    });
    setModalOpen(true);
  };

  const submitPool = async () => {
    const values = await form.validateFields();
    const payload = { ...values, max_active_tasks: values.max_active_tasks || null };
    if (editingPool) updateComputePool.mutate({ id: editingPool.id, payload });
    else createComputePool.mutate(payload);
  };

  const actionWidth = operationColumnWidth([
    { key: "detail", label: "详情" },
    canUpdate ? { key: "edit", label: "编辑" } : null,
    canDelete ? { key: "delete", label: "删除" } : null
  ]);

  return (
    <>
      <PageHeader
        title="算力池化"
        subtitle={`${pools.length} 个算力池 · ${summary.active || 0} 个启用`}
        actions={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={refreshPools}>刷新</Button>
            {canCreate ? <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新建算力池</Button> : null}
          </Space>
        }
      />
      <div className="metric-grid">
        <MetricCard title="算力池总数" value={summary.total || pools.length} />
        <MetricCard title="启用中" value={summary.active || 0} />
        <MetricCard title="节点数" value={summary.node_count || pools.reduce((total, item) => total + (item.node_count || 0), 0)} />
      </div>
      <Card className="surface-card" loading={poolsQuery.isLoading}>
        <ConsoleTable<ComputePool>
          rowKey="id"
          dataSource={pools}
          columns={[
            { title: "算力池", dataIndex: "name", width: 180, render: (name, row) => <Button type="link" onClick={() => navigate(`#/compute-pools/${row.id}`)}>{name}</Button> },
            { title: "类型", dataIndex: "pool_type", width: 100 },
            { title: "状态", dataIndex: "status", width: 110, render: (status) => <StatusTag status={status} /> },
            { title: "健康", dataIndex: "health", width: 110, render: (status) => <StatusTag status={status} /> },
            { title: "节点", dataIndex: "node_count", width: 90, render: valueOrDash },
            { title: "在线", dataIndex: "online_node_count", width: 90, render: valueOrDash },
            { title: "可调度", dataIndex: "schedulable_node_count", width: 100, render: valueOrDash },
            { title: "GPU", dataIndex: "total_gpu_count", width: 90, render: valueOrDash },
            { title: "NPU", dataIndex: "total_npu_count", width: 90, render: valueOrDash },
            { title: "已预留 GPU", dataIndex: "reserved_gpu_count", width: 120, render: valueOrDash },
            { title: "已预留内存", dataIndex: "reserved_memory_bytes", width: 140, render: formatBytes },
            { title: "活跃任务", dataIndex: "active_task_count", width: 110, render: valueOrDash },
            { title: "更新时间", dataIndex: "updated_at", width: 170, render: formatTime },
            {
              title: "操作",
              key: "actions",
              width: actionWidth,
              fixed: "right",
              render: (_, row) => {
                const deleteDisabledReason = computePoolDeleteDisabledReason(row);
                return (
                  <OperationLinks
                    items={[
                      { key: "detail", label: "详情", primary: true, onClick: () => navigate(`#/compute-pools/${row.id}`) },
                      canUpdate ? { key: "edit", label: "编辑", onClick: () => openEdit(row) } : null,
                      canDelete
                        ? {
                            key: "delete",
                            label: "删除",
                            disabled: Boolean(deleteDisabledReason),
                            tooltip: deleteDisabledReason || undefined,
                            loading: deleteComputePool.isPending && deleteComputePool.variables === row.id,
                            onClick: () => deleteComputePool.mutate(row.id),
                            confirm: { title: "删除算力池", description: "只能删除没有节点、队列、服务或任务占用的算力池。", okText: "删除" }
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
        title={editingPool ? "编辑算力池" : "新建算力池"}
        open={modalOpen}
        onCancel={() => {
          setModalOpen(false);
          setEditingPool(null);
        }}
        onOk={submitPool}
        okText="确认"
        cancelText="取消"
        confirmLoading={createComputePool.isPending || updateComputePool.isPending}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="名称" rules={[{ required: true, message: "请输入算力池名称" }]}>
            <Input maxLength={64} />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea rows={3} maxLength={200} />
          </Form.Item>
          <Form.Item name="pool_type" label="类型" rules={[{ required: true }]}>
            <Select
              options={[
                { label: "混合", value: "mixed" },
                { label: "CPU", value: "cpu" },
                { label: "GPU", value: "gpu" },
                { label: "NPU", value: "npu" }
              ]}
            />
          </Form.Item>
          <Form.Item name="status" label="状态" rules={[{ required: true }]}>
            <Select
              disabled={editingPool?.id === "cpool_default"}
              options={[
                { label: "启用", value: "active" },
                { label: "维护", value: "maintenance" },
                { label: "禁用", value: "disabled" }
              ]}
            />
          </Form.Item>
          <Form.Item name="max_active_tasks" label="池内最大并发任务">
            <InputNumber min={1} precision={0} style={{ width: "100%" }} placeholder="不限制" />
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}
