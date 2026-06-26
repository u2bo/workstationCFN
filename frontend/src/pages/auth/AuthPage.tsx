import { useEffect, useState } from "react";
import { LoginOutlined } from "@ant-design/icons";
import { Alert, Button, Card, Form, Input, Segmented, Typography } from "antd";
import { ApiClientError, apiClient } from "../../api/client";
import { useAuthStore } from "../../store/auth";
import type { LoginOptions, LoginProviderOption } from "../../types";

type LoginMethod = "local" | "ldap";

const DEFAULT_LOGIN_OPTIONS: LoginOptions = {
  local_enabled: true,
  ldap_enabled: false,
  ldap_label: "企业账号",
  default_login_method: "local",
  providers: []
};

const LOCAL_LOGIN_FAILED_MESSAGE = "账号或密码不正确，请检查后重试。";
const ENTERPRISE_LOGIN_FAILED_MESSAGE = "企业账号或密码错误，请检查后重试。";
const ENTERPRISE_UNAVAILABLE_MESSAGE = "企业账号登录暂不可用，请联系管理员。";
const LOGIN_OPTIONS_WARNING = "企业账号登录配置读取失败，当前仅可使用本地账号登录。";

function defaultLoginMethod(options: LoginOptions): LoginMethod {
  return options.ldap_enabled && options.default_login_method === "ldap" ? "ldap" : "local";
}

function loginFailureMessage(error: unknown, isSetup: boolean, loginMethod: LoginMethod) {
  if (loginMethod === "ldap") {
    if (error instanceof ApiClientError && error.code === "DIRECTORY_UNAVAILABLE") return ENTERPRISE_UNAVAILABLE_MESSAGE;
    if (error instanceof ApiClientError && error.status === 401) return ENTERPRISE_LOGIN_FAILED_MESSAGE;
  }
  if (error instanceof ApiClientError && error.status === 401) return LOCAL_LOGIN_FAILED_MESSAGE;
  if (error instanceof Error) return error.message;
  return isSetup ? "初始化失败，请稍后重试。" : "登录失败，请稍后重试。";
}

export function AuthPage({ mode, navigate }: { mode: "setup" | "login"; navigate: (next: string) => void }) {
  const setSession = useAuthStore((state) => state.setSession);
  const [form] = Form.useForm<{ username: string; password: string }>();
  const [loginError, setLoginError] = useState("");
  const [loginOptionsError, setLoginOptionsError] = useState("");
  const [loginOptions, setLoginOptions] = useState<LoginOptions>(DEFAULT_LOGIN_OPTIONS);
  const [loginMethod, setLoginMethod] = useState<LoginMethod>("local");
  const [isSubmitting, setIsSubmitting] = useState(false);
  const isSetup = mode === "setup";
  const redirectProviders = (loginOptions.providers || []).filter((provider) => provider.login_mode === "redirect");
  const showEnterpriseLogin = !isSetup && loginOptions.ldap_enabled;
  const enterpriseLoginLabel = loginOptions.ldap_label || DEFAULT_LOGIN_OPTIONS.ldap_label;

  useEffect(() => {
    if (mode === "setup") return;
    let active = true;
    const hashQuery = window.location.hash.split("?")[1] || "";
    const externalLoginError = new URLSearchParams(hashQuery).get("external_login_error");
    if (externalLoginError) setLoginError(externalLoginError);
    apiClient
      .loginOptions()
      .then((options) => {
        if (!active) return;
        const nextOptions = { ...DEFAULT_LOGIN_OPTIONS, ...options };
        const nextMethod = defaultLoginMethod(nextOptions);
        setLoginOptions(nextOptions);
        setLoginMethod(nextMethod);
        setLoginOptionsError("");
        if (nextMethod === "ldap" && form.getFieldValue("username") === "admin") {
          form.setFieldValue("username", "");
        }
      })
      .catch(() => {
        if (!active) return;
        setLoginOptions(DEFAULT_LOGIN_OPTIONS);
        setLoginMethod("local");
        setLoginOptionsError(LOGIN_OPTIONS_WARNING);
      });
    return () => {
      active = false;
    };
  }, [form, mode]);

  const changeLoginMethod = (value: LoginMethod) => {
    setLoginMethod(value);
    setLoginError("");
    form.setFields([
      { name: "username", errors: [] },
      { name: "password", errors: [] }
    ]);
    if (value === "ldap" && form.getFieldValue("username") === "admin") {
      form.setFieldValue("username", "");
    }
  };

  const submit = async (values: { username: string; password: string }) => {
    setLoginError("");
    setIsSubmitting(true);
    form.setFields([
      { name: "username", errors: [] },
      { name: "password", errors: [] }
    ]);
    try {
      const result = isSetup
        ? await apiClient.setup(values)
        : loginMethod === "ldap"
          ? await apiClient.ldapLogin(values)
          : await apiClient.login(values);
      setSession(result.access_token, result.user);
      navigate("#/dashboard");
    } catch (error) {
      const message = loginFailureMessage(error, isSetup, loginMethod);
      setLoginError(message);
      form.setFields([
        { name: "password", errors: [message] }
      ]);
    } finally {
      setIsSubmitting(false);
    }
  };

  const startProviderLogin = async (provider: LoginProviderOption) => {
    setLoginError("");
    setIsSubmitting(true);
    try {
      const result = await apiClient.idpAuthorizeUrl(provider.id, "#/dashboard");
      window.location.href = result.authorize_url;
    } catch (error) {
      setLoginError(error instanceof Error ? error.message : "身份提供商登录暂不可用，请稍后重试。");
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
        <Card className="auth-card" title={isSetup ? "创建管理员" : loginMethod === "ldap" ? enterpriseLoginLabel : "管理员登录"}>
          {showEnterpriseLogin ? (
            <Segmented
              block
              value={loginMethod}
              options={[
                { label: "本地账号", value: "local" },
                { label: enterpriseLoginLabel, value: "ldap" }
              ]}
              onChange={(value) => changeLoginMethod(value as LoginMethod)}
              style={{ marginBottom: 16 }}
              disabled={isSubmitting}
            />
          ) : null}
          {!isSetup && redirectProviders.length ? (
            <div className="auth-provider-actions">
              {redirectProviders.map((provider) => (
                <Button
                  key={provider.id}
                  block
                  size="large"
                  icon={<LoginOutlined />}
                  disabled={isSubmitting}
                  onClick={() => startProviderLogin(provider)}
                >
                  {provider.label}
                </Button>
              ))}
            </div>
          ) : null}
          {loginOptionsError ? <Alert type="warning" showIcon message={loginOptionsError} style={{ marginBottom: 16 }} /> : null}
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
            <Form.Item name="username" label={loginMethod === "ldap" ? "企业账号" : "用户名"} rules={[{ required: true, message: "请输入用户名" }]}>
              <Input size="large" autoComplete="username" disabled={isSubmitting} />
            </Form.Item>
            <Form.Item name="password" label={loginMethod === "ldap" ? "企业密码" : "密码"} rules={[{ required: true, message: "请输入密码" }]}>
              <Input.Password size="large" autoComplete={isSetup ? "new-password" : "current-password"} disabled={isSubmitting} />
            </Form.Item>
            <Button block size="large" type="primary" htmlType="submit" icon={<LoginOutlined />} loading={isSubmitting} disabled={isSubmitting}>
              {isSetup ? "创建并进入控制台" : loginMethod === "ldap" ? "企业账号登录" : "登录"}
            </Button>
          </Form>
        </Card>
      </section>
    </div>
  );
}
