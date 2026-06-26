import { useEffect, useState } from "react";
import { Alert, Button, Card, Spin, Typography } from "antd";
import { apiClient } from "../../api/client";
import { useAuthStore } from "../../store/auth";

export function AuthCallbackPage({ navigate }: { navigate: (next: string) => void }) {
  const setSession = useAuthStore((state) => state.setSession);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    const query = window.location.hash.split("?")[1] || "";
    const code = new URLSearchParams(query).get("code") || "";
    if (!code) {
      setError("缺少登录交换码，请重新登录。");
      return () => {
        active = false;
      };
    }
    apiClient.exchangeIdentityLogin({ code })
      .then((result) => {
        if (!active) return;
        setSession(result.access_token, result.user);
        navigate("#/dashboard");
      })
      .catch((err) => {
        if (!active) return;
        setError(err instanceof Error ? err.message : "身份提供商登录失败，请重新登录。");
      });
    return () => {
      active = false;
    };
  }, [navigate, setSession]);

  return (
    <div className="auth-page">
      <section className="auth-panel">
        <Card className="auth-card" title="身份提供商登录">
          {error ? (
            <>
              <Alert type="error" showIcon message={error} style={{ marginBottom: 16 }} />
              <Button type="primary" onClick={() => navigate("#/login")}>
                返回登录
              </Button>
            </>
          ) : (
            <div className="auth-callback-loading">
              <Spin />
              <Typography.Text type="secondary">正在完成登录...</Typography.Text>
            </div>
          )}
        </Card>
      </section>
    </div>
  );
}
