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
import type { ComputeQuotaPolicy } from "../../../types";
import { formatBytes, formatCPUMilli, formatTime } from "../../../utils/format";
import { hasPermission, permissionCodes } from "../../../utils/permissions";

type QuotaFormValues = {
  name: string;
  description?: string;
  subject_type: "user";
  subject_id: string;
  scope_type: "global" | "queue" | "pool";
  queue_id?: string;
  pool_id?: string;
  max_active_tasks?: number | null;
  max_queued_tasks?: number | null;
  max_gpu_count?: number | null;
  max_npu_count?: number | null;
  max_cpu_milli?: number | null;
  max_memory_bytes?: number | null;
  status: "active" | "disabled";
};

function quotaLimitValue(quota: ComputeQuotaPolicy, key: keyof QuotaFormValues) {
  const fromLimits = quota.limits?.[key as keyof typeof quota.limits];
  return fromLimits ?? quota[key as keyof ComputeQuotaPolicy] ?? null;
}

function limitText(value: unknown, formatter?: (value: number) => string) {
  if (value === undefined || value === null || value === "") return "不限";
  const numeric = Number(value);
  if (!Number.isFinite(numeric)) return String(value);
  return formatter ? formatter(numeric) : String(numeric);
}

function usageText(quota: ComputeQuotaPolicy, usageKey: string, limitKey: keyof QuotaFormValues, formatter?: (value: number) => string) {
  const usage = Number(quota.usage?.[usageKey as keyof typeof quota.usage] || 0);
  const limit = quotaLimitValue(quota, limitKey);
  return `${formatter ? formatter(usage) : usage} / ${limitText(limit, formatter)}`;
}

function scopeLabel(quota: ComputeQuotaPolicy) {
  if (quota.scope_type === "queue") return `队列：${quota.queue_name || quota.queue_id || "-"}`;
  if (quota.scope_type === "pool") return `算力池：${quota.pool_name || quota.pool_id || "-"}`;
  return "全局";
}

export function ComputeQuotasPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const { message } = AntdApp.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const [form] = Form.useForm<QuotaFormValues>();
  const [editingQuota, setEditingQuota] = useState<ComputeQuotaPolicy | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const scope_type = Form.useWatch("scope_type", form);

  const quotasQuery = useQuery({ queryKey: ["compute-quotas"], queryFn: apiClient.computeQuotas });
  const usersQuery = useQuery({ queryKey: ["users"], queryFn: apiClient.users });
  const queuesQuery = useQuery({ queryKey: ["compute-queues"], queryFn: apiClient.computeQueues });
  const poolsQuery = useQuery({ queryKey: ["compute-pools"], queryFn: apiClient.computePools });

  const quotas = quotasQuery.data?.items || [];
  const summary = quotasQuery.data?.summary || {};
  const canCreate = hasPermission(currentUser, permissionCodes.computeQuotasCreate);
  const canUpdate = hasPermission(currentUser, permissionCodes.computeQuotasUpdate);
  const canDelete = hasPermission(currentUser, permissionCodes.computeQuotasDelete);

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ["compute-quotas"] });
    queryClient.invalidateQueries({ queryKey: ["compute-tasks"] });
    queryClient.invalidateQueries({ queryKey: ["compute-task-overview"] });
  };

  const createComputeQuota = useMutation({
    mutationFn: (payload: Partial<ComputeQuotaPolicy>) => apiClient.createComputeQuota(payload),
    onSuccess: () => {
      message.success("额度规则已创建");
      setModalOpen(false);
      form.resetFields();
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "额度规则创建失败")
  });

  const updateComputeQuota = useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: Partial<ComputeQuotaPolicy> }) => apiClient.updateComputeQuota(id, payload),
    onSuccess: () => {
      message.success("额度规则已更新");
      setModalOpen(false);
      setEditingQuota(null);
      form.resetFields();
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "额度规则更新失败")
  });

  const deleteComputeQuota = useMutation({
    mutationFn: (id: string) => apiClient.deleteComputeQuota(id),
    onSuccess: () => {
      message.success("额度规则已删除");
      refresh();
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "额度规则删除失败")
  });

  const openCreate = () => {
    setEditingQuota(null);
    form.setFieldsValue({ subject_type: "user", scope_type: "global", status: "active" });
    setModalOpen(true);
  };

  const openEdit = (quota: ComputeQuotaPolicy) => {
    setEditingQuota(quota);
    form.setFieldsValue({
      name: quota.name,
      description: quota.description,
      subject_type: "user",
      subject_id: quota.subject_id,
      scope_type: quota.scope_type as QuotaFormValues["scope_type"],
      queue_id: quota.queue_id || undefined,
      pool_id: quota.pool_id || undefined,
      max_active_tasks: quotaLimitValue(quota, "max_active_tasks") as number | null,
      max_queued_tasks: quotaLimitValue(quota, "max_queued_tasks") as number | null,
      max_gpu_count: quotaLimitValue(quota, "max_gpu_count") as number | null,
      max_npu_count: quotaLimitValue(quota, "max_npu_count") as number | null,
      max_cpu_milli: quotaLimitValue(quota, "max_cpu_milli") as number | null,
      max_memory_bytes: quotaLimitValue(quota, "max_memory_bytes") as number | null,
      status: quota.status as QuotaFormValues["status"]
    });
    setModalOpen(true);
  };

  const submitQuota = async () => {
    const values = await form.validateFields();
    const payload: Partial<ComputeQuotaPolicy> = {
      ...values,
      queue_id: values.scope_type === "queue" ? values.queue_id : undefined,
      pool_id: values.scope_type === "pool" ? values.pool_id : undefined
    };
    if (editingQuota) updateComputeQuota.mutate({ id: editingQuota.id, payload });
    else createComputeQuota.mutate(payload);
  };

  const actionWidth = operationColumnWidth([
    { key: "detail", label: "详情" },
    canUpdate ? { key: "edit", label: "编辑" } : null,
    canDelete ? { key: "delete", label: "删除" } : null
  ]);

  return (
    <>
      <PageHeader
        title="额度管理"
        subtitle={`${quotas.length} 条额度规则 · ${summary.active || 0} 条启用 · ${summary.disabled || 0} 条禁用`}
        actions={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={refresh}>刷新</Button>
            {canCreate ? <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新建额度</Button> : null}
          </Space>
        }
      />

      <div className="metric-grid">
        <MetricCard title="规则总数" value={summary.total || quotas.length} />
        <MetricCard title="启用规则" value={summary.active || quotas.filter((item) => item.status === "active").length} />
        <MetricCard title="禁用规则" value={summary.disabled || quotas.filter((item) => item.status === "disabled").length} />
        <MetricCard title="阻塞任务" value={summary.blocked_tasks || quotas.reduce((total, item) => total + (item.blocked_tasks?.length || 0), 0)} />
      </div>

      <Card className="surface-card" loading={quotasQuery.isLoading}>
        <ConsoleTable<ComputeQuotaPolicy>
          rowKey="id"
          dataSource={quotas}
          columns={[
            { title: "规则名称", dataIndex: "name", width: 200, ellipsis: true, render: (name, row) => <Button type="link" onClick={() => navigate(`#/compute-quotas/${row.id}`)}>{name}</Button> },
            { title: "用户", dataIndex: "subject_name", width: 150, ellipsis: true, render: (_, row) => row.subject_name || row.subject_id },
            { title: "作用范围", dataIndex: "scope_type", width: 180, ellipsis: true, render: (_, row) => scopeLabel(row) },
            { title: "状态", dataIndex: "status", width: 100, render: (status) => <StatusTag status={status} /> },
            { title: "Active", width: 140, render: (_, row) => usageText(row, "active_tasks", "max_active_tasks") },
            { title: "Queued", width: 140, render: (_, row) => usageText(row, "queued_tasks", "max_queued_tasks") },
            { title: "GPU", width: 120, render: (_, row) => usageText(row, "gpu_count", "max_gpu_count") },
            { title: "NPU", width: 120, render: (_, row) => usageText(row, "npu_count", "max_npu_count") },
            { title: "CPU", width: 150, render: (_, row) => usageText(row, "cpu_milli", "max_cpu_milli", formatCPUMilli) },
            { title: "内存", width: 160, render: (_, row) => usageText(row, "memory_bytes", "max_memory_bytes", formatBytes) },
            { title: "更新时间", dataIndex: "updated_at", width: 170, render: formatTime },
            {
              title: "操作",
              key: "actions",
              width: actionWidth,
              fixed: "right",
              render: (_, row) => (
                <OperationLinks
                  items={[
                    { key: "detail", label: "详情", primary: true, onClick: () => navigate(`#/compute-quotas/${row.id}`) },
                    canUpdate ? { key: "edit", label: "编辑", onClick: () => openEdit(row) } : null,
                    canDelete
                      ? {
                          key: "delete",
                          label: "删除",
                          loading: deleteComputeQuota.isPending && deleteComputeQuota.variables === row.id,
                          onClick: () => deleteComputeQuota.mutate(row.id),
                          confirm: { title: "删除额度规则", description: "删除后不影响已经运行的任务，只影响后续调度。", okText: "删除" }
                        }
                      : null
                  ]}
                />
              )
            }
          ]}
        />
      </Card>

      <Modal
        title={editingQuota ? "编辑额度规则" : "新建额度规则"}
        open={modalOpen}
        onCancel={() => {
          setModalOpen(false);
          setEditingQuota(null);
        }}
        onOk={submitQuota}
        okText="确认"
        cancelText="取消"
        confirmLoading={createComputeQuota.isPending || updateComputeQuota.isPending}
        width={720}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="规则名称" rules={[{ required: true, message: "请输入规则名称" }]}>
            <Input maxLength={64} />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea rows={2} maxLength={200} />
          </Form.Item>
          <Form.Item name="subject_type" hidden>
            <Input />
          </Form.Item>
          <Form.Item name="subject_id" label="用户" rules={[{ required: true, message: "请选择用户" }]}>
            <Select
              loading={usersQuery.isLoading}
              options={(usersQuery.data || []).map((user) => ({
                label: `${user.display_name || user.username} (${user.username})`,
                value: user.id
              }))}
            />
          </Form.Item>
          <Form.Item name="scope_type" label="作用范围" rules={[{ required: true, message: "请选择作用范围" }]}>
            <Select
              options={[
                { label: "全局", value: "global" },
                { label: "队列", value: "queue" },
                { label: "算力池", value: "pool" }
              ]}
            />
          </Form.Item>
          {scope_type === "queue" ? (
            <Form.Item name="queue_id" label="队列" rules={[{ required: true, message: "请选择队列" }]}>
              <Select
                loading={queuesQuery.isLoading}
                options={(queuesQuery.data?.items || []).map((queue) => ({ label: `${queue.name} · ${queue.status}`, value: queue.id }))}
              />
            </Form.Item>
          ) : null}
          {scope_type === "pool" ? (
            <Form.Item name="pool_id" label="算力池" rules={[{ required: true, message: "请选择算力池" }]}>
              <Select
                loading={poolsQuery.isLoading}
                options={(poolsQuery.data?.items || []).map((pool) => ({ label: `${pool.name} · ${pool.pool_type} · ${pool.status}`, value: pool.id }))}
              />
            </Form.Item>
          ) : null}
          <Typography.Text strong>额度限制</Typography.Text>
          <Space wrap style={{ width: "100%", marginTop: 12 }} size={16}>
            <Form.Item name="max_active_tasks" label="最大 active 任务数">
              <InputNumber min={0} precision={0} style={{ width: 150 }} />
            </Form.Item>
            <Form.Item name="max_queued_tasks" label="最大 queued 任务数">
              <InputNumber min={0} precision={0} style={{ width: 150 }} />
            </Form.Item>
            <Form.Item name="max_gpu_count" label="最大 GPU 数">
              <InputNumber min={0} precision={0} style={{ width: 150 }} />
            </Form.Item>
            <Form.Item name="max_npu_count" label="最大 NPU 数">
              <InputNumber min={0} precision={0} style={{ width: 150 }} />
            </Form.Item>
            <Form.Item name="max_cpu_milli" label="最大 CPU(m)">
              <InputNumber min={0} precision={0} style={{ width: 150 }} />
            </Form.Item>
            <Form.Item name="max_memory_bytes" label="最大内存(bytes)">
              <InputNumber min={0} precision={0} style={{ width: 180 }} />
            </Form.Item>
          </Space>
          <Form.Item name="status" label="状态" rules={[{ required: true }]}>
            <Select
              options={[
                { label: "启用", value: "active" },
                { label: "禁用", value: "disabled" }
              ]}
            />
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}
