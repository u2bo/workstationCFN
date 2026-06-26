import { useEffect, useMemo, useState } from "react";
import { Alert, Button, Card, Form, Input, InputNumber, List, Radio, Space, Switch, Typography, message } from "antd";
import { CopyOutlined, ReloadOutlined } from "@ant-design/icons";
import { useMutation, useQuery } from "@tanstack/react-query";
import { apiClient } from "../../../api/client";
import { PageHeader } from "../../../components/PageHeader";
import type { PlatformDeployPlanRequest, PlatformDeployPlanResponse, PlatformDeployTargetOption } from "../../../types";

type PlanFormValues = PlatformDeployPlanRequest;

const fallbackTargets: PlatformDeployTargetOption[] = [
  {
    kind: "control-plane",
    label: "主控节点",
    description: "安装或预检控制面。",
    os_types: ["linux", "windows"],
    actions_by_os: {
      linux: ["preflight", "install", "uninstall"],
      windows: ["preflight", "install"]
    }
  },
  {
    kind: "agent",
    label: "节点 Agent",
    description: "接入、升级或卸载节点 Agent。",
    os_types: ["linux", "windows"],
    actions_by_os: {
      linux: ["preflight", "install", "upgrade", "uninstall"],
      windows: ["preflight", "install", "upgrade", "uninstall"]
    }
  }
];

async function copyText(text: string) {
  if (!text) return false;
  if (navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // 回退到旧版复制方式。
    }
  }
  const textarea = document.createElement("textarea");
  textarea.value = text;
  textarea.setAttribute("readonly", "true");
  textarea.style.position = "fixed";
  textarea.style.top = "-1000px";
  textarea.style.left = "-1000px";
  document.body.appendChild(textarea);
  textarea.focus();
  textarea.select();
  try {
    return document.execCommand("copy");
  } finally {
    document.body.removeChild(textarea);
  }
}

function defaultPlanValues(targetKind: string, osType: string, serverURL: string): PlanFormValues {
  if (targetKind === "agent") {
    return osType === "windows"
      ? {
          target_kind: "agent",
          os_type: "windows",
          action: "install",
          server_url: serverURL,
          node_type: "gpu",
          expires_in_minutes: 1440,
          max_uses: 1,
          install_dir: "C:\\ProgramData\\WorkstationCFN",
          config_path: "C:\\ProgramData\\WorkstationCFN\\agent.json",
          log_path: "C:\\ProgramData\\WorkstationCFN\\logs\\agent.log",
          report_dir: "C:\\ProgramData\\WorkstationCFN\\install-evidence"
        }
      : {
          target_kind: "agent",
          os_type: "linux",
          action: "install",
          server_url: serverURL,
          node_type: "gpu",
          expires_in_minutes: 1440,
          max_uses: 1,
          install_dir: "/opt/workstation-cfn",
          config_path: "/etc/workstation-cfn/agent.json",
          log_path: "/var/log/workstation-cfn/agent.log",
          report_dir: "/var/lib/workstation-cfn/agent-install-evidence"
        };
  }
  return osType === "windows"
    ? {
        target_kind: "control-plane",
        os_type: "windows",
        action: "install",
        server_url: serverURL,
        port: 63382,
        wait_timeout_seconds: 180,
        skip_k3s: false,
        install_dir: "C:\\ProgramData\\WorkstationCFN",
        data_dir: "C:\\ProgramData\\WorkstationCFN\\data",
        report_dir: "C:\\ProgramData\\WorkstationCFN\\data\\install-evidence"
      }
    : {
        target_kind: "control-plane",
        os_type: "linux",
        action: "install",
        server_url: serverURL,
        port: 63382,
        wait_timeout_seconds: 180,
        skip_k3s: false,
        install_dir: "/opt/workstation-cfn",
        data_dir: "/var/lib/workstation-cfn",
        report_dir: "exports/p0-site-preflight"
      };
}

function normalizePayload(values: PlanFormValues): PlatformDeployPlanRequest {
  return {
    target_kind: values.target_kind || "control-plane",
    os_type: values.os_type || "linux",
    action: values.action || "install",
    server_url: values.server_url,
    node_type: values.node_type,
    port: values.port ? Number(values.port) : undefined,
    wait_timeout_seconds: values.wait_timeout_seconds ? Number(values.wait_timeout_seconds) : undefined,
    expires_in_minutes: values.expires_in_minutes ? Number(values.expires_in_minutes) : undefined,
    max_uses: values.max_uses === null || values.max_uses === undefined || values.max_uses === 0 ? null : Number(values.max_uses),
    install_dir: values.install_dir,
    data_dir: values.data_dir,
    config_path: values.config_path,
    log_path: values.log_path,
    report_dir: values.report_dir,
    skip_k3s: Boolean(values.skip_k3s)
  };
}

export function PlatformDeploymentPage({ navigate }: { navigate: (next: string) => void }) {
  const [form] = Form.useForm<PlanFormValues>();
  const [plan, setPlan] = useState<PlatformDeployPlanResponse | null>(null);
  const optionsQuery = useQuery({ queryKey: ["platform-deploy-options"], queryFn: apiClient.platformDeployOptions });
  const targetKind = Form.useWatch("target_kind", form) || "control-plane";
  const osType = Form.useWatch("os_type", form) || "linux";
  const action = Form.useWatch("action", form) || "install";

  const targets = optionsQuery.data?.targets || fallbackTargets;
  const serverURL =
    optionsQuery.data?.server_url ||
    (typeof window !== "undefined" && window.location.origin ? window.location.origin : "http://localhost:63382");
  const targetConfig = useMemo(() => targets.find((item) => item.kind === targetKind) || targets[0], [targetKind, targets]);
  const actionOptions = useMemo(() => targetConfig?.actions_by_os?.[osType] || [], [osType, targetConfig]);

  useEffect(() => {
    const nextOS = targetConfig?.os_types.includes(osType) ? osType : targetConfig?.os_types[0] || "linux";
    const nextActionOptions = targetConfig?.actions_by_os?.[nextOS] || ["install"];
    const nextAction = nextActionOptions.includes(action) ? action : nextActionOptions[0];
    form.setFieldsValue({
      ...defaultPlanValues(targetKind, nextOS, serverURL),
      target_kind: targetKind as "control-plane" | "agent",
      os_type: nextOS as "linux" | "windows",
      action: nextAction as "preflight" | "install" | "upgrade" | "uninstall"
    });
  }, [action, form, osType, serverURL, targetConfig, targetKind]);

  const planMutation = useMutation({
    mutationFn: apiClient.platformDeployPlan,
    onSuccess: (result) => {
      setPlan(result);
      message.success("部署计划已生成");
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "部署计划生成失败");
    }
  });

  const submit = async () => {
    const values = await form.validateFields();
    planMutation.mutate(normalizePayload(values));
  };

  const copy = async (command: string) => {
    if (await copyText(command)) {
      message.success("命令已复制");
      return;
    }
    message.error("复制失败，请手动复制。");
  };

  return (
    <>
      <PageHeader
        title="平台部署向导"
        subtitle="生成主控安装、节点接入、Agent 升级和卸载的可执行计划。"
        actions={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={() => optionsQuery.refetch()}>
              刷新选项
            </Button>
            <Button onClick={() => navigate("#/nodes/join")}>节点接入</Button>
          </Space>
        }
      />

      <div className="section-grid">
        <Card className="surface-card" title="部署参数" loading={optionsQuery.isLoading}>
          <Form form={form} layout="vertical" initialValues={defaultPlanValues("control-plane", "linux", serverURL)} onFinish={submit}>
            <Form.Item name="target_kind" label="目标类型">
              <Radio.Group optionType="button" buttonStyle="solid" options={targets.map((item) => ({ label: item.label, value: item.kind }))} />
            </Form.Item>

            <Form.Item name="os_type" label="目标系统">
              <Radio.Group
                optionType="button"
                buttonStyle="solid"
                options={(targetConfig?.os_types || ["linux"]).map((item) => ({
                  label: item === "windows" ? "Windows" : "Linux",
                  value: item
                }))}
              />
            </Form.Item>

            <Form.Item name="action" label="执行动作">
              <Radio.Group optionType="button" buttonStyle="solid" options={actionOptions.map((item) => ({ label: item, value: item }))} />
            </Form.Item>

            <Form.Item name="server_url" label="控制面地址" rules={[{ required: true, message: "请输入控制面地址" }]}>
              <Input placeholder="http://10.1.1.10:63382" />
            </Form.Item>

            {targetKind === "control-plane" ? (
              <>
                <Form.Item name="port" label="控制台端口" rules={[{ required: true, message: "请输入端口" }]}>
                  <InputNumber style={{ width: "100%" }} min={1} max={65535} />
                </Form.Item>
                <Form.Item name="wait_timeout_seconds" label="健康检查超时（秒）" rules={[{ required: true, message: "请输入超时时间" }]}>
                  <InputNumber style={{ width: "100%" }} min={30} max={3600} />
                </Form.Item>
                <Form.Item name="skip_k3s" label="跳过 k3s 安装" valuePropName="checked">
                  <Switch />
                </Form.Item>
                <Form.Item name="install_dir" label="安装目录" rules={[{ required: true, message: "请输入安装目录" }]}>
                  <Input />
                </Form.Item>
                <Form.Item name="data_dir" label="数据目录" rules={[{ required: true, message: "请输入数据目录" }]}>
                  <Input />
                </Form.Item>
                <Form.Item name="report_dir" label="报告目录" rules={[{ required: true, message: "请输入报告目录" }]}>
                  <Input />
                </Form.Item>
              </>
            ) : (
              <>
                <Form.Item name="node_type" label="节点类型">
                  <Radio.Group
                    optionType="button"
                    buttonStyle="solid"
                    options={[
                      { label: "GPU", value: "gpu" },
                      { label: "NPU", value: "npu" },
                      { label: "CPU", value: "cpu" }
                    ]}
                  />
                </Form.Item>
                {action === "install" ? (
                  <>
                    <Form.Item name="expires_in_minutes" label="Join Token 有效期（分钟）" rules={[{ required: true, message: "请输入 Token 有效期" }]}>
                      <InputNumber style={{ width: "100%" }} min={10} max={10080} />
                    </Form.Item>
                    <Form.Item name="max_uses" label="Join Token 最大使用次数">
                      <InputNumber style={{ width: "100%" }} min={1} max={100} />
                    </Form.Item>
                  </>
                ) : null}
                <Form.Item name="install_dir" label="安装目录" rules={[{ required: true, message: "请输入安装目录" }]}>
                  <Input />
                </Form.Item>
                <Form.Item name="config_path" label="配置路径" rules={[{ required: true, message: "请输入配置路径" }]}>
                  <Input />
                </Form.Item>
                <Form.Item name="log_path" label="日志路径" rules={[{ required: true, message: "请输入日志路径" }]}>
                  <Input />
                </Form.Item>
                <Form.Item name="report_dir" label="报告目录" rules={[{ required: true, message: "请输入报告目录" }]}>
                  <Input />
                </Form.Item>
              </>
            )}

            <Button type="primary" htmlType="submit" loading={planMutation.isPending}>
              生成部署计划
            </Button>
          </Form>
        </Card>

        <Card className="surface-card" title="支持范围">
          {optionsQuery.isError ? (
            <Alert type="error" showIcon message="部署向导选项加载失败" description="请确认控制面接口可访问，然后刷新选项。" />
          ) : (
            <List
              dataSource={targets}
              renderItem={(item) => (
                <List.Item>
                  <List.Item.Meta
                    title={item.label}
                    description={
                      <Space direction="vertical" size={4}>
                        <Typography.Text type="secondary">{item.description}</Typography.Text>
                        <Typography.Text type="secondary">系统：{item.os_types.join(" / ")}</Typography.Text>
                      </Space>
                    }
                  />
                </List.Item>
              )}
            />
          )}
        </Card>
      </div>

      <Card className="surface-card" title="生成结果" style={{ marginTop: 18 }}>
        {plan ? (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <Alert type="success" showIcon message={plan.title} description={plan.summary} />
            {plan.join_token ? <Alert type="info" showIcon message="Join Token" description={<Typography.Text code>{plan.join_token}</Typography.Text>} /> : null}
            {plan.warnings?.length ? (
              <Alert
                type="warning"
                showIcon
                message="执行提示"
                description={<List size="small" dataSource={plan.warnings} renderItem={(item) => <List.Item>{item}</List.Item>} />}
              />
            ) : null}
            <List
              header="执行步骤"
              dataSource={plan.steps}
              renderItem={(item) => (
                <List.Item>
                  <List.Item.Meta title={item.title} description={item.description} />
                </List.Item>
              )}
            />
            <Space direction="vertical" size={12} style={{ width: "100%" }}>
              {plan.commands.map((item) => (
                <Card
                  key={item.key}
                  size="small"
                  title={item.label}
                  extra={
                    <Button icon={<CopyOutlined />} onClick={() => copy(item.command)}>
                      复制命令
                    </Button>
                  }
                >
                  {item.description ? <Typography.Paragraph type="secondary">{item.description}</Typography.Paragraph> : null}
                  <pre className="command-box">{item.command}</pre>
                </Card>
              ))}
            </Space>
            <Card size="small" title="证据与脚本入口">
              <Typography.Paragraph style={{ marginBottom: 8 }}>
                <Typography.Text strong>报告文件</Typography.Text>
              </Typography.Paragraph>
              <List size="small" dataSource={plan.evidence_files} renderItem={(item) => <List.Item>{item}</List.Item>} />
              <Typography.Paragraph style={{ margin: "12px 0 8px" }}>
                <Typography.Text strong>脚本地址</Typography.Text>
              </Typography.Paragraph>
              <List
                size="small"
                dataSource={plan.scripts}
                renderItem={(item) => (
                  <List.Item>
                    <Typography.Text code>{item}</Typography.Text>
                  </List.Item>
                )}
              />
            </Card>
          </Space>
        ) : (
          <Alert
            type="info"
            showIcon
            message="尚未生成计划"
            description="选择目标、操作系统和动作后，这里会返回可复制命令、报告文件与执行步骤。"
          />
        )}
      </Card>
    </>
  );
}
