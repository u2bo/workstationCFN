import { useState } from "react";
import { LoginOutlined } from "@ant-design/icons";
import { Alert, Button, Card, Form, Input, Typography } from "antd";
import { ApiClientError, apiClient } from "../api/client";
import { useAuthStore } from "../store/auth";

export function AuthPage({ mode, navigate }: { mode: "setup" | "login"; navigate: (next: string) => void }) {
  const setSession = useAuthStore((state) => state.setSession);
  const [form] = Form.useForm<{ username: string; password: string }>();
  const [loginError, setLoginError] = useState("");
  const [isSubmitting, setIsSubmitting] = useState(false);
  const isSetup = mode === "setup";

  const submit = async (values: { username: string; password: string }) => {
    setLoginError("");
    setIsSubmitting(true);
    form.setFields([
      { name: "username", errors: [] },
      { name: "password", errors: [] }
    ]);
    try {
      const result = isSetup ? await apiClient.setup(values) : await apiClient.login(values);
      setSession(result.access_token, result.user);
      navigate("#/dashboard");
    } catch (error) {
      const message =
        error instanceof ApiClientError && error.status === 401
          ? "账号或密码不正确，请检查后重试。"
          : error instanceof Error
            ? error.message
            : isSetup
              ? "初始化失败，请稍后重试。"
              : "登录失败，请稍后重试。";
      setLoginError(message);
      form.setFields([
        { name: "password", errors: [message] }
      ]);
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="auth-page">
      <section className="auth-hero">
        <div className="brand-block" style={{ color: "#183123", padding: 0 }}>
          <span className="brand-mark" />
          <span>WorkstationCFN</span>
        </div>
        <Typography.Title level={1}>{isSetup ? "初始化私有化算力控制台" : "登录算力控制台"}</Typography.Title>
        <Typography.Paragraph type="secondary">
          面向 AI 工作站、一体机和边缘盒子的轻量私有化部署与纳管平台。节点接入、资源查看、推理服务部署与基础运维都在同一个控制台完成。
        </Typography.Paragraph>
      </section>

      <section className="auth-panel">
        <Card className="auth-card" title={isSetup ? "创建管理员" : "管理员登录"}>
          {loginError ? <Alert type="error" showIcon message={loginError} style={{ marginBottom: 16 }} /> : null}
          <Form
            form={form}
            layout="vertical"
            initialValues={{ username: "admin", password: isSetup ? "ChangeMe123!" : "" }}
            onFinish={submit}
            onValuesChange={() => {
              if (loginError) setLoginError("");
            }}
          >
            <Form.Item name="username" label="用户名" rules={[{ required: true, message: "请输入用户名" }]}>
              <Input size="large" autoComplete="username" disabled={isSubmitting} />
            </Form.Item>
            <Form.Item name="password" label="密码" rules={[{ required: true, message: "请输入密码" }]}>
              <Input.Password size="large" autoComplete={isSetup ? "new-password" : "current-password"} disabled={isSubmitting} />
            </Form.Item>
            <Button block size="large" type="primary" htmlType="submit" icon={<LoginOutlined />} loading={isSubmitting} disabled={isSubmitting}>
              {isSetup ? "创建并进入控制台" : "登录"}
            </Button>
          </Form>
        </Card>
      </section>
    </div>
  );
}
