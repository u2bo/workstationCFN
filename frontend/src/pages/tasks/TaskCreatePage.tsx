import { useEffect, useMemo, useState } from "react";
import { App as AntdApp, Button, Card, Form, Input, InputNumber, Radio, Select, Space, Steps, Typography } from "antd";
import { ArrowLeftOutlined, CheckCircleOutlined, RocketOutlined } from "@ant-design/icons";
import { useMutation, useQuery } from "@tanstack/react-query";
import { apiClient } from "../../api/client";
import { ConsoleTable } from "../../components/ConsoleTable";
import { buildNodeSelectOptions, renderNodeSelectDropdownOption } from "../../components/NodeSelectOption";
import { PageHeader } from "../../components/PageHeader";
import { StatusTag } from "../../components/StatusTag";
import { poolDisabledReason, poolOptionLabel } from "../../utils/compute-pool-display";
import { formatBytes, formatCPUMilli } from "../../utils/format";
import type { ComputeTaskPayload, ComputeTaskTemplateParameter } from "../../types";

function normalizePayload(values: any): ComputeTaskPayload {
  const schedulingMode = values.scheduling_mode || "auto";
  return {
    name: values.name,
    template_id: values.template_id,
    queue_id: values.queue_id,
    scheduling_mode: schedulingMode,
    node_id: schedulingMode === "node" ? values.node_id : undefined,
    pool_id: schedulingMode === "pool" ? values.pool_id : undefined,
    priority: values.priority,
    image: values.image,
    parameters: values.parameters || {},
    resource_request: values.resource_request || {}
  };
}

function parameterInput(param: ComputeTaskTemplateParameter) {
  if (param.type === "number") return <InputNumber style={{ width: "100%" }} min={0} />;
  if (param.type === "select") return <Select options={(param.options || []).map((value) => ({ label: value, value }))} />;
  if (param.type === "boolean") {
    return (
      <Radio.Group
        optionType="button"
        buttonStyle="solid"
        options={[
          { label: "是", value: true },
          { label: "否", value: false }
        ]}
      />
    );
  }
  if (param.type === "textarea") return <Input.TextArea rows={3} placeholder={param.placeholder} />;
  return <Input placeholder={param.placeholder} />;
}

function numberValue(record: Record<string, unknown>, key: string) {
  const raw = record[key];
  if (typeof raw === "number" && Number.isFinite(raw)) return raw;
  if (typeof raw === "string" && raw.trim() !== "") {
    const value = Number(raw);
    if (Number.isFinite(value)) return value;
  }
  return 0;
}

function formatResourcePreview(value: unknown) {
  const item = (value || {}) as Record<string, unknown>;
  const parts = [
    numberValue(item, "cpu_milli") > 0 ? `CPU ${formatCPUMilli(numberValue(item, "cpu_milli"))}` : "",
    numberValue(item, "memory_bytes") > 0 ? `内存 ${formatBytes(numberValue(item, "memory_bytes"))}` : "",
    numberValue(item, "gpu_count") > 0 ? `GPU ${numberValue(item, "gpu_count")}` : "",
    numberValue(item, "npu_count") > 0 ? `NPU ${numberValue(item, "npu_count")}` : ""
  ].filter(Boolean);
  return parts.length ? parts.join(" / ") : "-";
}

export function TaskCreatePage({ navigate }: { navigate: (next: string) => void }) {
  const [form] = Form.useForm();
  const { message } = AntdApp.useApp();
  const [step, setStep] = useState(0);
  const [selectedTemplateID, setSelectedTemplateID] = useState<string>("");
  const templatesQuery = useQuery({ queryKey: ["compute-task-templates"], queryFn: apiClient.computeTaskTemplates });
  const nodesQuery = useQuery({ queryKey: ["nodes"], queryFn: apiClient.nodes });
  const poolsQuery = useQuery({ queryKey: ["compute-pools"], queryFn: apiClient.computePools });
  const queuesQuery = useQuery({ queryKey: ["compute-queues"], queryFn: apiClient.computeQueues });
  const schedulingMode = Form.useWatch("scheduling_mode", form) || "auto";
  const selectedQueueID = Form.useWatch("queue_id", form);
  const selectedPoolID = Form.useWatch("pool_id", form);
  const selectedTemplate = useMemo(
    () => templatesQuery.data?.find((template) => template.id === selectedTemplateID),
    [selectedTemplateID, templatesQuery.data]
  );
  const selectedQueue = useMemo(
    () => queuesQuery.data?.items.find((queue) => queue.id === selectedQueueID),
    [queuesQuery.data?.items, selectedQueueID]
  );
  const selectedPool = useMemo(
    () => poolsQuery.data?.items.find((pool) => pool.id === selectedPoolID),
    [poolsQuery.data?.items, selectedPoolID]
  );
  const nodeOptions = useMemo(() => buildNodeSelectOptions(nodesQuery.data || []), [nodesQuery.data]);

  useEffect(() => {
    if (form.getFieldValue("queue_id")) return;
    const defaultQueue = queuesQuery.data?.items.find((queue) => queue.is_default);
    if (defaultQueue) form.setFieldValue("queue_id", defaultQueue.id);
  }, [form, queuesQuery.data?.items]);

  const validateComputeTask = useMutation({
    mutationFn: (payload: ComputeTaskPayload) => apiClient.validateComputeTask(payload),
    onSuccess: () => {
      message.success("预检通过");
      setStep(2);
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "任务预检失败")
  });

  const createComputeTask = useMutation({
    mutationFn: (payload: ComputeTaskPayload) => apiClient.createComputeTask(payload),
    onSuccess: (task) => {
      message.success("任务已提交");
      navigate(`#/tasks/${task.id}`);
    },
    onError: (error: unknown) => message.error(error instanceof Error ? error.message : "创建任务失败")
  });

  const applyTemplateDefaults = (templateID: string) => {
    setSelectedTemplateID(templateID);
    const template = templatesQuery.data?.find((item) => item.id === templateID);
    if (!template) return;
    form.setFieldsValue({
      image: template.default_image,
      parameters: template.default_values || {},
      resource_request: template.resource_requirements || {},
      name: form.getFieldValue("name") || `${template.name}-001`
    });
  };

  const goNext = async () => {
    try {
      await form.validateFields(["template_id", "name", "scheduling_mode", ...(schedulingMode === "pool" ? ["pool_id"] : []), ...(schedulingMode === "node" ? ["node_id"] : [])]);
      setStep(1);
    } catch {
      // Ant Design has already rendered field-level validation errors.
    }
  };

  const runValidate = async () => {
    const values = await form.validateFields();
    validateComputeTask.mutate(normalizePayload(values));
  };

  const submit = async () => {
    const values = await form.validateFields();
    createComputeTask.mutate(normalizePayload(values));
  };

  return (
    <>
      <PageHeader
        title="创建任务"
        subtitle="提交 LLM、Embedding、Rerank 或 OCR 批处理任务"
        actions={<Button icon={<ArrowLeftOutlined />} onClick={() => navigate("#/tasks")}>返回</Button>}
      />

      <Card className="surface-card">
        <Steps
          current={step}
          items={[
            { title: "基本配置" },
            { title: "参数资源" },
            { title: "预检提交" }
          ]}
        />

        <Form form={form} layout="vertical" style={{ marginTop: 24 }} initialValues={{ priority: 50, scheduling_mode: "auto", resource_request: { device_type: "gpu", gpu_count: 1 } }}>
          <div style={{ display: step === 0 ? "block" : "none" }}>
            <Form.Item name="template_id" label="任务模板" rules={[{ required: true, message: "请选择任务模板" }]}>
              <Select
                loading={templatesQuery.isLoading}
                onChange={applyTemplateDefaults}
                options={(templatesQuery.data || []).map((template) => ({
                  label: `${template.name} · ${template.type}`,
                  value: template.id
                }))}
              />
            </Form.Item>
            <Form.Item name="name" label="任务名称" rules={[{ required: true, message: "请输入任务名称" }]}>
              <Input />
            </Form.Item>
            <Form.Item name="queue_id" label="所属队列">
              <Select
                allowClear
                loading={queuesQuery.isLoading}
                placeholder="默认队列"
                options={(queuesQuery.data?.items || []).map((queue) => ({
                  label: `${queue.name} · ${queue.status} · 活跃 ${queue.active_task_count || 0}/${queue.max_active_tasks || "不限"}${queue.pool_name ? ` · ${queue.pool_name}` : ""}`,
                  value: queue.id
                }))}
              />
            </Form.Item>
            {selectedQueue?.status === "paused" ? (
              <Typography.Text type="warning">该队列已暂停，任务会进入排队等待。</Typography.Text>
            ) : null}
            <Form.Item name="scheduling_mode" label="调度方式" rules={[{ required: true, message: "请选择调度方式" }]}>
              <Radio.Group
                optionType="button"
                buttonStyle="solid"
                options={[
                  { label: "全局自动", value: "auto" },
                  { label: "指定算力池", value: "pool" },
                  { label: "指定节点", value: "node" }
                ]}
              />
            </Form.Item>
            {schedulingMode === "pool" ? (
              <Form.Item name="pool_id" label="目标算力池" rules={[{ required: true, message: "请选择算力池" }]}>
                <Select
                  loading={poolsQuery.isLoading}
                  placeholder="选择可用算力池"
                  options={(poolsQuery.data?.items || []).map((pool) => {
                    const reason = poolDisabledReason(pool);
                    return {
                      label: `${poolOptionLabel(pool)}${reason ? ` · ${pool.admission_status?.reason_code || reason}` : ""}`,
                      value: pool.id,
                      disabled: !pool.admission_status?.allowed,
                      title: reason
                    };
                  })}
                />
              </Form.Item>
            ) : null}
            {schedulingMode === "pool" && selectedPool && poolDisabledReason(selectedPool) ? (
              <Typography.Text type="warning">{poolDisabledReason(selectedPool)}</Typography.Text>
            ) : null}
            {schedulingMode === "node" ? (
              <Form.Item name="node_id" label="目标节点" rules={[{ required: true, message: "请选择目标节点" }]}>
                <Select
                  allowClear
                  showSearch
                  loading={nodesQuery.isLoading}
                  optionFilterProp="labelText"
                  optionRender={renderNodeSelectDropdownOption}
                  placeholder="选择一个具体节点"
                  options={nodeOptions}
                />
              </Form.Item>
            ) : null}
            <Form.Item name="priority" label="优先级">
              <InputNumber style={{ width: "100%" }} min={1} max={100} />
            </Form.Item>
            <Form.Item name="image" label="镜像">
              <Input />
            </Form.Item>
          </div>

          <div style={{ display: step === 1 ? "block" : "none" }}>
            {(selectedTemplate?.parameters_schema || []).map((param) => (
              <Form.Item
                key={param.key}
                name={["parameters", param.key]}
                label={param.label}
                extra={param.help}
                rules={param.required ? [{ required: true, message: `请填写${param.label}` }] : undefined}
              >
                {parameterInput(param)}
              </Form.Item>
            ))}
            <Space size={16} align="start" wrap>
              <Form.Item name={["resource_request", "device_type"]} label="设备类型">
                <Select style={{ width: 180 }} options={["cpu", "gpu", "npu"].map((value) => ({ label: value.toUpperCase(), value }))} />
              </Form.Item>
              <Form.Item name={["resource_request", "gpu_count"]} label="GPU 数量">
                <InputNumber min={0} max={8} />
              </Form.Item>
              <Form.Item name={["resource_request", "cpu_cores"]} label="CPU 核数">
                <InputNumber min={1} max={128} />
              </Form.Item>
              <Form.Item name={["resource_request", "memory_gb"]} label="内存 GB">
                <InputNumber min={1} max={1024} />
              </Form.Item>
            </Space>
          </div>
        </Form>

        {step === 2 ? (
          <Card size="small" title="调度预检结果">
            <Space style={{ marginBottom: 12 }}>
              <span>结果</span>
              <StatusTag status={validateComputeTask.data?.feasible ? "passing" : "failing"} />
              <span>{validateComputeTask.data?.reason || "-"}</span>
            </Space>
            {validateComputeTask.data?.pool_admission && !validateComputeTask.data.pool_admission.allowed ? (
              <Typography.Text type="danger">
                {validateComputeTask.data.pool_admission.message || validateComputeTask.data.pool_admission.reason_code}
              </Typography.Text>
            ) : null}
            <ConsoleTable<Record<string, unknown>>
              rowKey={(row) => String(row.id || row.name)}
              dataSource={validateComputeTask.data?.candidates || []}
              pagination={false}
              columns={[
                { title: "节点", dataIndex: "name", width: 180 },
                { title: "算力池", dataIndex: "pool_name", width: 160, render: (value) => value || "-" },
                { title: "目标池", dataIndex: "in_target_pool", width: 100, render: (value) => value === undefined ? "-" : <StatusTag status={value ? "passing" : "failing"} /> },
                { title: "类型", dataIndex: "node_type", width: 100 },
                { title: "角色", dataIndex: "node_role", width: 140 },
                  { title: "状态", dataIndex: "status", width: 120, render: (status) => <StatusTag status={String(status)} /> },
                  { title: "可调度", dataIndex: "feasible", width: 100, render: (value) => <StatusTag status={value ? "passing" : "failing"} /> },
                  { title: "本次申请", dataIndex: "resource_request", width: 220, render: formatResourcePreview },
                  { title: "已预留", dataIndex: "reserved", width: 220, render: formatResourcePreview },
                  { title: "预计剩余", dataIndex: "available_after", width: 220, render: formatResourcePreview },
                  { title: "原因", dataIndex: "reason", width: 260 }
                ]}
            />
          </Card>
        ) : null}

        <Space style={{ marginTop: 24 }}>
          {step > 0 ? <Button onClick={() => setStep(step - 1)}>上一步</Button> : null}
          {step < 1 ? <Button type="primary" onClick={goNext}>下一步</Button> : null}
          {step === 1 ? <Button icon={<CheckCircleOutlined />} loading={validateComputeTask.isPending} onClick={runValidate}>预检</Button> : null}
          {step === 2 ? <Button type="primary" icon={<RocketOutlined />} loading={createComputeTask.isPending} disabled={!validateComputeTask.data?.feasible} onClick={submit}>提交任务</Button> : null}
        </Space>
      </Card>
    </>
  );
}
