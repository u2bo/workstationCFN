import { useMemo, useState } from "react";
import { Alert, Button, Card, Form, Input, List, Space, Spin, Steps, Tag, Typography, message } from "antd";
import { ReloadOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient, setStoredToken } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { useAuthStore } from "../../../store/auth";
import type { PreflightCheck, ServerConfigItem } from "../../../types";

interface InstallWizardFormValues {
  public_base_url: string;
  data_dir: string;
  logs_dir: string;
  preflight_report_dir: string;
  kubeconfig_path: string;
  image_registry: string;
  model_source: string;
  username?: string;
  display_name?: string;
  note?: string;
  password: string;
  confirm_password: string;
}

const installSteps = [
  { title: "环境预检" },
  { title: "存储配置" },
  { title: "组件状态" },
  { title: "管理员" },
  { title: "确认安装" }
];

function defaultInstallValues(): Partial<InstallWizardFormValues> {
  const origin = typeof window !== "undefined" && window.location.origin ? window.location.origin : "http://localhost:63382";
  return {
    public_base_url: origin,
    data_dir: "/data",
    logs_dir: "/data/logs",
    preflight_report_dir: "/data/install-evidence",
    kubeconfig_path: "/data/k3s-kubeconfig.yaml",
    image_registry: "swr.cn-east-3.myhuaweicloud.com/cfn-ws",
    model_source: "modelscope",
    username: "admin",
    display_name: "admin"
  };
}

function buildConfig(values: InstallWizardFormValues) {
  return {
    public_base_url: values.public_base_url,
    data_dir: values.data_dir,
    logs_dir: values.logs_dir,
    preflight_report_dir: values.preflight_report_dir,
    kubeconfig_path: values.kubeconfig_path,
    image_registry: values.image_registry,
    model_source: values.model_source
  };
}

function severityTag(severity: PreflightCheck["severity"]) {
  if (severity === "blocked") return <Tag color="error">阻塞</Tag>;
  if (severity === "warning") return <Tag color="warning">告警</Tag>;
  return <Tag color="success">通过</Tag>;
}

function configSummary(items: ServerConfigItem[]) {
  if (items.length === 0) return "待校验";
  const restartCount = items.filter((item) => item.pending_value).length;
  return restartCount > 0 ? `${items.length} 项配置，${restartCount} 项待重启生效` : `${items.length} 项配置已校验`;
}

export function InstallWizardPage({ navigate }: { navigate: (next: string) => void }) {
  const [form] = Form.useForm<InstallWizardFormValues>();
  const [current, setCurrent] = useState(0);
  const [validatedConfig, setValidatedConfig] = useState<ServerConfigItem[]>([]);
  const queryClient = useQueryClient();
  const clearSession = useAuthStore((state) => state.clearSession);

  const installStateQuery = useQuery({ queryKey: ["install-state"], queryFn: apiClient.installState, retry: false });
  const preflightQuery = useQuery({ queryKey: ["install-preflight"], queryFn: apiClient.installPreflight, retry: false });
  const preflightChecks = preflightQuery.data?.checks || [];
  const hasBlockingPreflight = preflightChecks.some((check) => check.severity === "blocked");
  const blockedChecks = useMemo(() => preflightChecks.filter((check) => check.severity === "blocked"), [preflightChecks]);

  const validateConfigMutation = useMutation({
    mutationFn: async () => {
      const values = await form.validateFields();
      return apiClient.installValidateConfig({ config: buildConfig(values) });
    },
    onSuccess: (result) => {
      setValidatedConfig(result.items);
      message.success("配置校验通过");
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "配置校验失败");
    }
  });

  const completeMutation = useMutation({
    mutationFn: async () => {
      const values = await form.validateFields();
      return apiClient.installComplete({
        config: buildConfig(values),
        admin: {
          username: values.username,
          password: values.password,
          display_name: values.display_name,
          note: values.note
        }
      });
    },
    onSuccess: async () => {
      setStoredToken("");
      clearSession();
      await queryClient.invalidateQueries({ queryKey: ["bootstrap"] });
      navigate("#/login");
      message.success("初始化完成");
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "初始化失败");
    }
  });

  const refreshPreflight = () => {
    preflightQuery.refetch();
    installStateQuery.refetch();
  };

  const next = async () => {
    if (current === 1 || current === 3) await form.validateFields();
    setCurrent((value) => Math.min(value + 1, installSteps.length - 1));
  };

  if (installStateQuery.isLoading || preflightQuery.isLoading) {
    return <Spin fullscreen tip="正在检查安装环境" />;
  }

  return (
    <div className="install-wizard-page">
      <div className="install-wizard-header">
        <Typography.Title level={1}>WorkstationCFN 首次安装</Typography.Title>
        <Typography.Text type="secondary">Docker 控制面初始化</Typography.Text>
      </div>

      <Card className="surface-card install-wizard-card">
        <Steps current={current} items={installSteps} />

        {installStateQuery.data?.initialized ? (
          <Alert type="success" showIcon message="平台已初始化" description="可以直接进入登录页。" action={<Button onClick={() => navigate("#/login")}>进入登录</Button>} />
        ) : null}

        {hasBlockingPreflight ? (
          <Alert
            type="error"
            showIcon
            message="预检存在阻塞项"
            description={blockedChecks.map((check) => check.label).join("、")}
            action={<Button icon={<ReloadOutlined />} onClick={refreshPreflight}>重新预检</Button>}
          />
        ) : preflightQuery.data ? (
          <Alert type={preflightQuery.data.status === "warning" ? "warning" : "success"} showIcon message={preflightQuery.data.summary} />
        ) : null}

        <Form form={form} layout="vertical" initialValues={defaultInstallValues()}>
          {current === 0 ? (
            <ConsoleTable<PreflightCheck>
              rowKey="key"
              pagination={false}
              dataSource={preflightChecks}
              columns={[
                { title: "状态", dataIndex: "severity", width: 96, render: severityTag },
                { title: "检查项", dataIndex: "label", width: 220 },
                { title: "结果", dataIndex: "message", ellipsis: true }
              ]}
            />
          ) : null}

          {current === 1 ? (
            <div className="install-wizard-form-grid">
              <Form.Item name="public_base_url" label="平台访问地址" rules={[{ required: true, message: "请输入平台访问地址" }]}>
                <Input />
              </Form.Item>
              <Form.Item name="data_dir" label="数据目录" rules={[{ required: true, message: "请输入数据目录" }]}>
                <Input />
              </Form.Item>
              <Form.Item name="logs_dir" label="日志目录" rules={[{ required: true, message: "请输入日志目录" }]}>
                <Input />
              </Form.Item>
              <Form.Item name="preflight_report_dir" label="预检报告目录" rules={[{ required: true, message: "请输入预检报告目录" }]}>
                <Input />
              </Form.Item>
              <Form.Item name="kubeconfig_path" label="k3s kubeconfig" rules={[{ required: true, message: "请输入 kubeconfig 路径" }]}>
                <Input />
              </Form.Item>
              <Form.Item name="image_registry" label="镜像仓库" rules={[{ required: true, message: "请输入镜像仓库" }]}>
                <Input />
              </Form.Item>
              <Form.Item name="model_source" label="模型源" rules={[{ required: true, message: "请输入模型源" }]}>
                <Input />
              </Form.Item>
              <Form.Item label="配置校验">
                <Button loading={validateConfigMutation.isPending} onClick={() => validateConfigMutation.mutate()}>
                  校验参数
                </Button>
              </Form.Item>
            </div>
          ) : null}

          {current === 2 ? (
            <List
              bordered
              dataSource={[
                { label: "安装状态", value: installStateQuery.data?.status || "uninitialized" },
                { label: "预检结果", value: preflightQuery.data?.summary || "待预检" },
                { label: "配置状态", value: configSummary(validatedConfig) },
                { label: "k3s server", value: "必需组件" }
              ]}
              renderItem={(item) => (
                <List.Item>
                  <Typography.Text strong>{item.label}</Typography.Text>
                  <Typography.Text>{item.value}</Typography.Text>
                </List.Item>
              )}
            />
          ) : null}

          {current === 3 ? (
            <div className="install-wizard-form-grid">
              <Form.Item name="username" label="管理员账号" rules={[{ required: true, message: "请输入管理员账号" }]}>
                <Input />
              </Form.Item>
              <Form.Item name="display_name" label="显示名称">
                <Input />
              </Form.Item>
              <Form.Item name="password" label="管理员密码" rules={[{ required: true, message: "请输入管理员密码" }, { min: 8, message: "密码至少 8 位" }]}>
                <Input.Password />
              </Form.Item>
              <Form.Item
                name="confirm_password"
                label="确认密码"
                dependencies={["password"]}
                rules={[
                  { required: true, message: "请再次输入管理员密码" },
                  ({ getFieldValue }) => ({
                    validator(_, value) {
                      if (!value || getFieldValue("password") === value) return Promise.resolve();
                      return Promise.reject(new Error("两次输入的密码不一致"));
                    }
                  })
                ]}
              >
                <Input.Password />
              </Form.Item>
              <Form.Item name="note" label="备注">
                <Input.TextArea rows={3} />
              </Form.Item>
            </div>
          ) : null}

          {current === 4 ? (
            <List
              bordered
              dataSource={[
                { label: "预检", value: preflightQuery.data?.summary || "待预检" },
                { label: "配置", value: configSummary(validatedConfig) },
                { label: "管理员", value: form.getFieldValue("username") || "admin" },
                { label: "完成后", value: "进入登录页" }
              ]}
              renderItem={(item) => (
                <List.Item>
                  <Typography.Text strong>{item.label}</Typography.Text>
                  <Typography.Text>{item.value}</Typography.Text>
                </List.Item>
              )}
            />
          ) : null}
        </Form>

        <Space className="install-wizard-actions">
          <Button disabled={current === 0} onClick={() => setCurrent((value) => Math.max(value - 1, 0))}>
            上一步
          </Button>
          {current < installSteps.length - 1 ? (
            <Button type="primary" onClick={next}>
              下一步
            </Button>
          ) : (
            <Button type="primary" disabled={hasBlockingPreflight || completeMutation.isPending} loading={completeMutation.isPending} onClick={() => completeMutation.mutate()}>
              完成安装
            </Button>
          )}
        </Space>
      </Card>
    </div>
  );
}
