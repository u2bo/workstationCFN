import { useEffect, useMemo, useState } from "react";
import { Alert, Button, Card, Form, Input, InputNumber, Radio, Select, Space, Steps, Typography, message } from "antd";
import { CheckCircleOutlined, CloudUploadOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../api/client";
import { ConsoleTable } from "../../components/ConsoleTable";
import { buildNodeSelectOptions, renderNodeSelectDropdownOption } from "../../components/NodeSelectOption";
import { PageHeader } from "../../components/PageHeader";
import { StatusTag } from "../../components/StatusTag";
import { poolDisabledReason, poolOptionLabel } from "../../utils/compute-pool-display";
import type { DeployPayload, ServiceTemplate, ServiceTemplateParameter } from "../../types";

type DeployFormValues = Record<string, unknown> & { node_id?: string; pool_id?: string; scheduling_mode?: "node" | "pool" };

function fieldName(field: ServiceTemplateParameter) {
  return ["parameters", field.key];
}

function normalizePayload(template: ServiceTemplate, values: DeployFormValues): DeployPayload {
  const parameters = { ...(values.parameters as Record<string, unknown>) };
  const schedulingMode = values.scheduling_mode === "pool" ? "pool" : "node";
  for (const field of template.parameters_schema || template.parameters || []) {
    if (field.type === "number" && parameters[field.key] !== undefined && parameters[field.key] !== "") {
      parameters[field.key] = Number(parameters[field.key]);
    }
  }
  return {
    template_id: template.id,
    scheduling_mode: schedulingMode,
    node_id: schedulingMode === "node" ? String(values.node_id || "") : undefined,
    pool_id: schedulingMode === "pool" ? String(values.pool_id || "") : undefined,
    parameters
  };
}

export function DeployPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const [form] = Form.useForm<DeployFormValues>();
  const templatesQuery = useQuery({ queryKey: ["templates"], queryFn: apiClient.templates });
  const nodesQuery = useQuery({ queryKey: ["nodes"], queryFn: apiClient.nodes });
  const poolsQuery = useQuery({ queryKey: ["compute-pools"], queryFn: apiClient.computePools });
  const servicesQuery = useQuery({ queryKey: ["services"], queryFn: apiClient.services });
  const [selectedTemplateID, setSelectedTemplateID] = useState("");
  const [validation, setValidation] = useState<Awaited<ReturnType<typeof apiClient.validateDeploy>> | null>(null);

  const templates = templatesQuery.data || [];
  const nodes = nodesQuery.data || [];
  const nodeOptions = useMemo(() => buildNodeSelectOptions(nodes), [nodes]);
  const firstDeployableNodeID = nodeOptions.find((option) => !option.disabled)?.value;
  const poolOptions = useMemo(
    () => (poolsQuery.data?.items || []).map((pool) => {
      const reason = poolDisabledReason(pool);
      return {
        label: `${poolOptionLabel(pool)}${reason ? ` · ${pool.admission_status?.reason_code || reason}` : ""}`,
        value: pool.id,
        disabled: !pool.admission_status?.allowed,
        title: reason
      };
    }),
    [poolsQuery.data?.items]
  );
  const services = servicesQuery.data || [];
  const selectedTemplate = useMemo(() => templates.find((item) => item.id === selectedTemplateID) || templates[0], [selectedTemplateID, templates]);
  const schedulingMode = Form.useWatch("scheduling_mode", form) || "node";
  const selectedPoolID = Form.useWatch("pool_id", form);
  const selectedPool = useMemo(
    () => poolsQuery.data?.items.find((pool) => pool.id === selectedPoolID),
    [poolsQuery.data?.items, selectedPoolID]
  );

  useEffect(() => {
    if (!selectedTemplateID && templates[0]) setSelectedTemplateID(templates[0].id);
  }, [selectedTemplateID, templates]);

  useEffect(() => {
    if (!selectedTemplate) return;
    form.setFieldsValue({
      node_id: firstDeployableNodeID,
      parameters: selectedTemplate.default_values || {}
    });
    setValidation(null);
  }, [firstDeployableNodeID, form, selectedTemplate]);

  useEffect(() => {
    setValidation(null);
  }, [schedulingMode]);

  const validateMutation = useMutation({
    mutationFn: (payload: DeployPayload) => apiClient.validateDeploy(payload),
    onSuccess: (result) => {
      setValidation(result);
      message[result.valid ? "success" : "warning"](result.valid ? "部署前检查通过" : "部署前检查未通过");
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "部署前检查失败");
    }
  });

  const deployMutation = useMutation({
    mutationFn: (payload: DeployPayload) => apiClient.deployService(payload),
    onSuccess: (result) => {
      queryClient.invalidateQueries({ queryKey: ["services"] });
      queryClient.invalidateQueries({ queryKey: ["tasks"] });
      message.success("部署任务已提交");
      navigate(`#/services/${result.service_id}`);
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "部署提交失败");
    }
  });

  const submit = async (deploy = false) => {
    if (!selectedTemplate) return;
    const values = await form.validateFields();
    const payload = normalizePayload(selectedTemplate, values);
    if (deploy) deployMutation.mutate(payload);
    else validateMutation.mutate(payload);
  };

  const renderField = (field: ServiceTemplateParameter) => {
    if (field.type === "number") {
      return (
        <Form.Item key={field.key} name={fieldName(field)} label={field.label} rules={[{ required: field.required, message: `请输入${field.label}` }]}>
          <InputNumber style={{ width: "100%" }} />
        </Form.Item>
      );
    }
    if (field.type === "select") {
      return (
        <Form.Item key={field.key} name={fieldName(field)} label={field.label} rules={[{ required: field.required, message: `请选择${field.label}` }]}>
          <Select options={(field.options || []).map((item) => ({ label: item.toUpperCase(), value: item }))} />
        </Form.Item>
      );
    }
    if (field.type === "service") {
      return (
        <Form.Item key={field.key} name={fieldName(field)} label={field.label} rules={[{ required: field.required, message: `请选择${field.label}` }]}>
          <Select
            allowClear
            placeholder="选择平台内 Ollama 服务"
            options={services.filter((item) => item.template_type === "ollama").map((item) => ({ label: `${item.name} · ${item.status}`, value: item.id }))}
          />
        </Form.Item>
      );
    }
    return (
      <Form.Item key={field.key} name={fieldName(field)} label={field.label} rules={[{ required: field.required, message: `请输入${field.label}` }]}>
        <Input placeholder={field.type === "url" ? "http://10.1.1.10:11434" : undefined} />
      </Form.Item>
    );
  };

  return (
    <>
      <PageHeader
        title="部署服务"
        subtitle="选择模板、目标节点和参数。提交前可以先做 k3s、节点资源、端口和模型服务连通性检查。"
        actions={<Button onClick={() => navigate("#/services")}>返回服务</Button>}
      />
      <Steps
        current={validation?.valid ? 2 : 1}
        style={{ marginBottom: 18 }}
        items={[{ title: "选择模板" }, { title: "配置参数" }, { title: "检查并部署" }]}
      />
      <div className="section-grid">
        <Card className="surface-card" title="服务模板" loading={templatesQuery.isLoading}>
          <Radio.Group value={selectedTemplate?.id} onChange={(event) => setSelectedTemplateID(event.target.value)} style={{ width: "100%" }}>
            <Space direction="vertical" style={{ width: "100%" }}>
              {templates.map((template) => (
                <Radio.Button key={template.id} value={template.id} className="template-card" style={{ width: "100%", height: "auto", padding: 14 }}>
                  <Typography.Text strong>{template.name}</Typography.Text>
                  <br />
                  <Typography.Text type="secondary">{template.description}</Typography.Text>
                </Radio.Button>
              ))}
            </Space>
          </Radio.Group>
        </Card>
        <Card className="surface-card" title={selectedTemplate ? `${selectedTemplate.name} 参数` : "服务参数"}>
          {selectedTemplate ? (
            <Form form={form} layout="vertical" initialValues={{ scheduling_mode: "node" }}>
              <Form.Item name="scheduling_mode" label="调度方式" rules={[{ required: true, message: "请选择调度方式" }]}>
                <Radio.Group
                  optionType="button"
                  buttonStyle="solid"
                  options={[
                    { label: "指定节点", value: "node" },
                    { label: "指定算力池", value: "pool" }
                  ]}
                />
              </Form.Item>
              {schedulingMode === "node" ? (
                <Form.Item name="node_id" label="目标节点" rules={[{ required: true, message: "请选择目标节点" }]}>
                  <Select
                    showSearch
                    optionFilterProp="labelText"
                    optionRender={renderNodeSelectDropdownOption}
                    placeholder="选择可调度工作节点"
                    options={nodeOptions}
                  />
                </Form.Item>
              ) : null}
              {schedulingMode === "pool" ? (
                <Form.Item name="pool_id" label="目标算力池" rules={[{ required: true, message: "请选择目标算力池" }]}>
                  <Select
                    showSearch
                    loading={poolsQuery.isLoading}
                    placeholder="选择可用算力池"
                    options={poolOptions}
                  />
                </Form.Item>
              ) : null}
              {schedulingMode === "pool" && selectedPool && poolDisabledReason(selectedPool) ? (
                <Typography.Text type="warning">{poolDisabledReason(selectedPool)}</Typography.Text>
              ) : null}
              {(selectedTemplate.parameters_schema || selectedTemplate.parameters || []).map(renderField)}
            </Form>
          ) : (
            <Alert type="warning" message="暂无可用模板" />
          )}
        </Card>
      </div>
      <Card className="surface-card" title="部署前检查" style={{ marginTop: 18 }}>
        {validation ? (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            {validation.pool_admission && !validation.pool_admission.allowed ? (
              <Alert type="warning" showIcon message={validation.pool_admission.message || validation.pool_admission.reason_code} />
            ) : null}
            <ConsoleTable
              rowKey="key"
              pagination={false}
              dataSource={validation.checks || []}
              columns={[
                { title: "检查项", dataIndex: "key" },
                { title: "结果", dataIndex: "status", render: (status) => <StatusTag status={status} /> },
                { title: "说明", dataIndex: "message" }
              ]}
            />
            <ConsoleTable<Record<string, unknown>>
              rowKey={(row) => String(row.id || row.name)}
              pagination={false}
              dataSource={validation.candidates || (validation.selected_node ? [validation.selected_node] : [])}
              columns={[
                { title: "候选节点", dataIndex: "name", width: 180 },
                { title: "IP", dataIndex: "ip", width: 150, render: (value) => value || "-" },
                { title: "算力池", dataIndex: "pool_name", width: 160, render: (value) => value || "-" },
                { title: "目标池", dataIndex: "in_target_pool", width: 100, render: (value) => value === undefined ? "-" : <StatusTag status={value ? "passing" : "failing"} /> },
                { title: "可部署", dataIndex: "feasible", width: 100, render: (value) => <StatusTag status={value === false ? "failing" : "passing"} /> },
                { title: "说明", dataIndex: "reason", width: 260, render: (value) => value || "-" }
              ]}
            />
          </Space>
        ) : (
          <Alert type="info" showIcon message="尚未执行检查" description="OpenWebUI 默认使用平台内 Ollama；也支持填写外部模型服务地址，部署前会尝试连通。" />
        )}
        <Space style={{ marginTop: 18 }}>
          <Button icon={<CheckCircleOutlined />} onClick={() => submit(false)} loading={validateMutation.isPending}>部署前检查</Button>
          <Button type="primary" icon={<CloudUploadOutlined />} onClick={() => submit(true)} loading={deployMutation.isPending}>确认部署</Button>
        </Space>
      </Card>
    </>
  );
}
