import { Alert, Button, Card, Form, InputNumber, Radio, Typography, message } from "antd";
import { CopyOutlined, PlusOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { apiClient } from "../../api/client";
import { ConsoleTable } from "../../components/ConsoleTable";
import { PageHeader } from "../../components/PageHeader";
import { formatTime } from "../../utils/format";
import type { JoinRecord } from "../../types";

async function copyText(text: string) {
  if (!text) return false;
  if (navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // Fall back to the legacy selection path below.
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

function joinRecordStatus(row: JoinRecord) {
  const status = row.status || (row.revoked_at ? "revoked" : "pending");
  if (status === "revoked") return { label: "已吊销", type: "danger" as const };
  if (status === "expired") return { label: "已过期", type: "danger" as const };
  if (status === "used") return { label: "已使用", type: "warning" as const };
  return { label: "可用", type: "secondary" as const };
}

export function NodeJoinPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const recordsQuery = useQuery({ queryKey: ["join-records"], queryFn: apiClient.joinRecords });
  const [command, setCommand] = useState("");
  const [form] = Form.useForm<{ os_type: string; node_type: string; expires_in_minutes: number }>();
  const osType = Form.useWatch("os_type", form) ?? "linux";

  const mutation = useMutation({
    mutationFn: apiClient.createJoinToken,
    onSuccess: (result) => {
      setCommand(result.join_command);
      queryClient.invalidateQueries({ queryKey: ["join-records"] });
      message.success("接入命令已生成");
    }
  });

  const copy = async () => {
    if (await copyText(command)) {
      message.success("已复制命令");
      return;
    }
    message.error("复制失败，请手动选中命令复制");
  };

  return (
    <>
      <PageHeader title="接入节点" subtitle="选择节点系统和算力类型，生成对应的 Agent 接入命令。" actions={<Button onClick={() => navigate("#/nodes")}>返回节点</Button>} />
      <div className="section-grid">
        <Card className="surface-card" title="接入参数">
          <Form
            form={form}
            layout="vertical"
            initialValues={{ os_type: "linux", node_type: "gpu", expires_in_minutes: 1440 }}
            onFinish={(values) =>
              mutation.mutate({
                name: `${values.os_type}-${values.node_type}`,
                os_type: values.os_type,
                node_type: values.node_type,
                expires_in_minutes: values.expires_in_minutes,
                max_uses: null
              })
            }
          >
            <Form.Item name="os_type" label="节点系统" rules={[{ required: true, message: "请选择节点系统" }]}>
              <Radio.Group optionType="button" buttonStyle="solid" options={[{ label: "Linux", value: "linux" }, { label: "Windows", value: "windows" }]} />
            </Form.Item>
            <Form.Item name="node_type" label="节点类型" rules={[{ required: true, message: "请选择节点类型" }]}>
              <Radio.Group optionType="button" buttonStyle="solid" options={[{ label: "GPU", value: "gpu" }, { label: "NPU", value: "npu" }, { label: "CPU", value: "cpu" }]} />
            </Form.Item>
            <Form.Item name="expires_in_minutes" label="有效期（分钟）" rules={[{ required: true, message: "请输入有效期" }]}>
              <InputNumber min={10} max={10080} style={{ width: "100%" }} />
            </Form.Item>
            <Button type="primary" htmlType="submit" icon={<PlusOutlined />} loading={mutation.isPending}>生成接入命令</Button>
          </Form>
        </Card>
        <Card className="surface-card" title="接入命令" extra={<Button disabled={!command} icon={<CopyOutlined />} onClick={copy}>复制</Button>}>
          <pre className="command-box">{command || "生成后会显示 Linux shell 或 Windows PowerShell 接入命令。"}</pre>
          <Alert
            style={{ marginTop: 16 }}
            type="info"
            showIcon
            message={osType === "windows" ? "Windows 节点安装说明" : "Linux 节点安装说明"}
            description={
              osType === "windows" ? (
                <>
                  <Typography.Paragraph style={{ marginBottom: 8 }}>
                    接入命令会先下载 <Typography.Text code>install-agent.ps1</Typography.Text>，再安装 Go Agent、写入配置，并注册
                    <Typography.Text code style={{ marginInlineStart: 6 }}>WorkstationCFNAgent</Typography.Text>
                    Windows Service。
                  </Typography.Paragraph>
                  <Typography.Paragraph style={{ marginBottom: 0 }}>
                    默认目录：<Typography.Text code>%ProgramData%\WorkstationCFN</Typography.Text>。日志文件：<Typography.Text code>%ProgramData%\WorkstationCFN\logs\agent.log</Typography.Text>。
                  </Typography.Paragraph>
                </>
              ) : (
                <>
                  <Typography.Paragraph style={{ marginBottom: 8 }}>
                    接入命令会下载 <Typography.Text code>install-agent.sh</Typography.Text>，完成 Agent 注册、配置写入，并安装
                    <Typography.Text code style={{ marginInlineStart: 6 }}>workstation-cfn-agent.service</Typography.Text>
                    systemd 服务。
                  </Typography.Paragraph>
                  <Typography.Paragraph style={{ marginBottom: 0 }}>
                    默认目录：<Typography.Text code>/opt/workstation-cfn</Typography.Text> 和 <Typography.Text code>/etc/workstation-cfn</Typography.Text>。日志可通过
                    <Typography.Text code style={{ marginInline: 6 }}>journalctl -u workstation-cfn-agent</Typography.Text>
                    查看。
                  </Typography.Paragraph>
                </>
              )
            }
          />
        </Card>
      </div>
      <Card className="surface-card" title="最近接入令牌" style={{ marginTop: 18 }} loading={recordsQuery.isLoading}>
        <ConsoleTable<JoinRecord>
          rowKey="id"
          dataSource={recordsQuery.data || []}
          pagination={false}
          columns={[
            { title: "名称", dataIndex: "name" },
            { title: "使用次数", dataIndex: "used_count" },
            { title: "过期时间", dataIndex: "expires_at", render: formatTime },
            { title: "创建时间", dataIndex: "created_at", render: formatTime },
            {
              title: "状态",
              render: (_, row) => {
                const status = joinRecordStatus(row);
                return <Typography.Text type={status.type}>{status.label}</Typography.Text>;
              }
            }
          ]}
        />
      </Card>
    </>
  );
}
