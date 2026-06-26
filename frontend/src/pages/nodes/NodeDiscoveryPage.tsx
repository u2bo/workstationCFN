import { useMemo, useState } from "react";
import { Alert, Button, Card, Descriptions, Drawer, Form, Input, Progress, Radio, Select, Space, Tag, Timeline, Typography, message } from "antd";
import { CopyOutlined, PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../api/client";
import { ConsoleTable } from "../../components/ConsoleTable";
import { EmptyAction } from "../../components/EmptyAction";
import { OperationLinks, operationColumnWidth } from "../../components/OperationLinks";
import { PageHeader } from "../../components/PageHeader";
import { StatusTag } from "../../components/StatusTag";
import type { AgentInstallReport, DiscoveryScanJob, NodeDiscoveryCandidate } from "../../types";
import { formatTime, valueOrDash } from "../../utils/format";

async function copyText(text: string) {
  if (!text) return false;
  if (navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // Fall through to the legacy copy path.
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

export function NodeDiscoveryPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [command, setCommand] = useState("");
  const [activeCandidateId, setActiveCandidateId] = useState("");
  const [activeScanJobId, setActiveScanJobId] = useState("");

  const refetchDiscoveryLists = async (targetPage = page, targetPageSize = pageSize) => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["discovery-candidates"] }),
      queryClient.invalidateQueries({ queryKey: ["discovery-jobs"] }),
      queryClient.refetchQueries({ queryKey: ["discovery-candidates", targetPage, targetPageSize], type: "active" }),
      queryClient.refetchQueries({ queryKey: ["discovery-jobs"], type: "active" })
    ]);
  };

  const candidatesQuery = useQuery({
    queryKey: ["discovery-candidates", page, pageSize, activeScanJobId],
    queryFn: () => apiClient.discoveryCandidates(page, pageSize, activeScanJobId)
  });
  const jobsQuery = useQuery({ queryKey: ["discovery-jobs"], queryFn: apiClient.discoveryJobs });
  const activeCandidateQuery = useQuery({
    queryKey: ["discovery-candidate", activeCandidateId],
    queryFn: () => apiClient.discoveryCandidate(activeCandidateId),
    enabled: Boolean(activeCandidateId)
  });
  const installReportsQuery = useQuery({
    queryKey: ["discovery-candidate-install-reports", activeCandidateId],
    queryFn: () => apiClient.discoveryCandidateInstallReports(activeCandidateId),
    enabled: Boolean(activeCandidateId)
  });

  const scanMutation = useMutation({
    mutationFn: apiClient.scanDiscovery,
    onSuccess: async (result) => {
      setPage(1);
      await refetchDiscoveryLists(1, pageSize);
      message.success(`扫描完成，发现 ${result.candidates.length} 台可识别设备`);
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "扫描失败");
    }
  });

  const manualMutation = useMutation({
    mutationFn: apiClient.createDiscoveryCandidate,
    onSuccess: async () => {
      setPage(1);
      await refetchDiscoveryLists(1, pageSize);
      message.success("候选节点已保存");
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "候选节点保存失败");
    }
  });

  const inviteMutation = useMutation({
    mutationFn: (candidate: NodeDiscoveryCandidate) =>
      apiClient.inviteDiscoveryCandidate(candidate.id, { expires_in_minutes: 1440, max_uses: 1 }),
    onSuccess: async (result) => {
      setCommand(result.join_command);
      setActiveCandidateId(result.candidate.id);
      await refetchDiscoveryLists();
      message.success("接入命令已生成");
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "接入命令生成失败");
    }
  });
  const cancelScanMutation = useMutation({
    mutationFn: (job: DiscoveryScanJob) => apiClient.cancelDiscoveryScan(job.id),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["discovery-jobs"] });
      message.success("扫描任务已请求取消");
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "扫描任务取消失败");
    }
  });

  const copy = async () => {
    if (await copyText(command)) {
      message.success("命令已复制");
      return;
    }
    message.error("复制失败，请手动复制命令");
  };

  const candidateResult = candidatesQuery.data;
  const candidates = candidateResult?.items || [];
  const pagination = candidateResult?.pagination;
  const jobs = jobsQuery.data?.items || [];
  const activeCandidate = activeCandidateQuery.data || candidates.find((item) => item.id === activeCandidateId) || null;
  const installReports = installReportsQuery.data?.items || [];
  const candidateActionWidth = operationColumnWidth([
    { key: "detail", label: "详情" },
    { key: "invite", label: "生成命令" }
  ]);
  const activeJob = useMemo(
    () => jobs.find((item) => item.id === activeCandidate?.scan_job_id) || null,
    [activeCandidate?.scan_job_id, jobs]
  );

  return (
    <>
      <PageHeader
        title="节点发现"
        subtitle="扫描同网段设备，过滤出可识别的 Linux / Windows 主机，并生成对应的接入命令。"
        actions={
          <Space wrap>
            <Button
              icon={<ReloadOutlined />}
              onClick={() => {
                void refetchDiscoveryLists();
              }}
            >
              刷新
            </Button>
            <Button onClick={() => navigate("#/nodes")}>返回节点列表</Button>
          </Space>
        }
      />

      <div className="section-grid">
        <Card className="surface-card" title="同网段扫描">
          <Form
            layout="vertical"
            initialValues={{ subnet: "192.168.1.0/24", node_type: "gpu" }}
            onFinish={(values: { subnet: string; node_type: string }) => scanMutation.mutate(values)}
          >
            <Form.Item name="subnet" label="扫描网段" rules={[{ required: true, message: "请输入 CIDR 网段" }]}>
              <Input placeholder="192.168.1.0/24" />
            </Form.Item>
            <Form.Item name="node_type" label="计划接入的节点类型">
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
            <Alert
              type="info"
              showIcon
              style={{ marginBottom: 16 }}
              message="扫描过滤规则"
              description="只展示可明确识别为 Linux 或 Windows 的设备。当前会优先识别 SSH、RDP、WinRM、RPC/SMB 等典型管理端口，无法识别的地址不会进入候选列表。"
            />
            <Button type="primary" htmlType="submit" icon={<ReloadOutlined />} loading={scanMutation.isPending}>
              开始扫描
            </Button>
          </Form>
        </Card>

        <Card className="surface-card" title="手动录入">
          <Form
            layout="vertical"
            initialValues={{ os_type: "windows", node_type: "cpu" }}
            onFinish={(values: { ip: string; hostname?: string; os_type: string; node_type: string; notes?: string }) => manualMutation.mutate(values)}
          >
            <Form.Item name="ip" label="IP 地址" rules={[{ required: true, message: "请输入节点 IP" }]}>
              <Input placeholder="10.10.0.50" />
            </Form.Item>
            <Form.Item name="hostname" label="主机名">
              <Input placeholder="win-edge-01" />
            </Form.Item>
            <Form.Item name="os_type" label="操作系统">
              <Radio.Group optionType="button" buttonStyle="solid" options={[{ label: "Linux", value: "linux" }, { label: "Windows", value: "windows" }]} />
            </Form.Item>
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
            <Form.Item name="notes" label="备注">
              <Input.TextArea rows={3} placeholder="例如：客户现场工作站、机房边缘盒子、待上门接入设备" />
            </Form.Item>
            <Button type="primary" htmlType="submit" icon={<PlusOutlined />} loading={manualMutation.isPending}>
              保存候选节点
            </Button>
          </Form>
        </Card>
      </div>

      <Card
        className="surface-card"
        title="接入命令"
        style={{ marginTop: 18 }}
        extra={
          <Space>
            {activeCandidate?.registered_node_id ? (
              <Button onClick={() => navigate(`#/nodes/${activeCandidate.registered_node_id}`)}>查看已注册节点</Button>
            ) : null}
            <Button disabled={!command} icon={<CopyOutlined />} onClick={copy}>
              复制命令
            </Button>
          </Space>
        }
      >
        <pre className="command-box">{command || "对候选节点点击“生成命令”后，这里会显示 Linux 或 Windows 对应的接入命令。"}</pre>
        <Alert
          style={{ marginTop: 16 }}
          type="info"
          showIcon
          message={activeCandidate ? `当前候选节点：${activeCandidate.hostname || activeCandidate.ip}` : "命令说明"}
          description="默认生成一次性接入命令。节点完成注册后，候选状态会自动变更为“已注册”，并可直接跳转到节点详情页。"
        />
      </Card>

      <Card
        className="surface-card"
        title="最近扫描任务"
        style={{ marginTop: 18 }}
        loading={jobsQuery.isLoading}
        extra={
          <Select
            allowClear
            placeholder="按扫描任务过滤"
            style={{ width: 260 }}
            value={activeScanJobId || undefined}
            onChange={(value) => {
              setActiveScanJobId(value || "");
              setPage(1);
            }}
            options={jobs.map((job) => ({ value: job.id, label: `${job.subnet} / ${job.node_type.toUpperCase()}` }))}
          />
        }
      >
        {jobs.length ? (
          <Timeline
            items={jobs.slice(0, 6).map((job: DiscoveryScanJob) => ({
              color: job.status === "failed" ? "red" : job.status === "running" ? "blue" : "green",
              children: (
                <Space direction="vertical" size={2}>
                  <Space wrap>
                    <Typography.Text strong>{job.subnet}</Typography.Text>
                    {job.status === "running" ? (
                      <Button size="small" onClick={() => cancelScanMutation.mutate(job)} loading={cancelScanMutation.isPending}>
                        取消
                      </Button>
                    ) : null}
                  </Space>
                  <Progress percent={Math.round(job.progress_percent || 0)} size="small" />
                  <Typography.Text type="secondary">
                    {job.node_type.toUpperCase()} · 扫描 {job.scanned_count || 0} · 候选 {job.candidate_count} · {job.status} · {formatTime(job.created_at)}
                  </Typography.Text>
                  {job.error_message ? <Typography.Text type="danger">{job.error_message}</Typography.Text> : null}
                </Space>
              )
            }))}
          />
        ) : (
          <EmptyAction description="还没有扫描记录。" />
        )}
      </Card>

      <Card className="surface-card" title="候选节点列表" style={{ marginTop: 18 }} loading={candidatesQuery.isLoading}>
        <ConsoleTable<NodeDiscoveryCandidate>
          rowKey="id"
          dataSource={candidates}
          pagination={{
            current: pagination?.page || page,
            pageSize: pagination?.page_size || pageSize,
            total: pagination?.total || 0,
            showSizeChanger: true,
            showTotal: (total) => `共 ${total} 台候选设备`,
            onChange: (nextPage, nextPageSize) => {
              setPage(nextPage);
              setPageSize(nextPageSize || 10);
            }
          }}
          columns={[
            {
              title: "候选节点",
              render: (_, row) => (
                <Space direction="vertical" size={2}>
                  <Typography.Text strong>{row.hostname || row.ip}</Typography.Text>
                  <Typography.Text type="secondary">{row.ip}</Typography.Text>
                </Space>
              )
            },
            {
              title: "识别结果",
              key: "os_type",
              render: (_, row) => (
                <Space wrap size={8}>
                  <Tag color={row.os_type === "windows" ? "blue" : "green"}>{row.os_type || "unknown"}</Tag>
                  <Tag>{row.node_type || "unknown"}</Tag>
                  {typeof row.confidence_score === "number" ? <Tag color="gold">置信度 {Math.round(row.confidence_score * 100)}%</Tag> : null}
                </Space>
              )
            },
            {
              title: "状态",
              dataIndex: "status",
              render: (status) => <StatusTag status={String(status)} />
            },
            {
              title: "接入阶段",
              key: "onboarding",
              width: 220,
              render: (_, row) => (
                <Space direction="vertical" size={2}>
                  <StatusTag status={String(row.onboarding?.stage || row.status)} />
                  <Typography.Text type="secondary" ellipsis={{ tooltip: row.onboarding?.next_action }}>
                    {row.onboarding?.next_action || "-"}
                  </Typography.Text>
                </Space>
              )
            },
            {
              title: "识别依据",
              key: "notes",
              render: (_, row) => (
                <Space direction="vertical" size={2}>
                  <Typography.Text>{row.notes || row.reachability || "暂无"}</Typography.Text>
                  <Typography.Text type="secondary">
                    {row.management_protocol || "-"} · 端口 {(row.open_ports || []).join(", ") || "-"}
                  </Typography.Text>
                </Space>
              )
            },
            {
              title: "最近发现",
              dataIndex: "last_seen_at",
              width: 180,
              render: formatTime
            },
            {
              title: "操作",
              key: "actions",
              width: candidateActionWidth,
              fixed: "right",
              render: (_, row) => (
                <OperationLinks
                  items={[
                    { key: "detail", label: "详情", primary: true, onClick: () => setActiveCandidateId(row.id) },
                    row.registered_node_id
                      ? { key: "node", label: "查看节点", onClick: () => navigate(`#/nodes/${row.registered_node_id}`) }
                      : {
                          key: "invite",
                          label: "生成命令",
                          loading: inviteMutation.isPending && activeCandidateId === row.id,
                          onClick: () => {
                            setActiveCandidateId(row.id);
                            inviteMutation.mutate(row);
                          }
                        }
                  ]}
                />
              )
            }
          ]}
        />
      </Card>

      <Drawer
        title={activeCandidate ? `${activeCandidate.hostname || activeCandidate.ip} 识别详情` : "候选节点详情"}
        width={640}
        open={Boolean(activeCandidateId)}
        onClose={() => setActiveCandidateId("")}
        destroyOnClose
      >
        {activeCandidate ? (
          <Space direction="vertical" size={16} style={{ width: "100%" }}>
            <Descriptions bordered column={1} size="small">
              <Descriptions.Item label="IP">{activeCandidate.ip}</Descriptions.Item>
              <Descriptions.Item label="主机名">{valueOrDash(activeCandidate.hostname)}</Descriptions.Item>
              <Descriptions.Item label="系统">{valueOrDash(activeCandidate.os_type)}</Descriptions.Item>
              <Descriptions.Item label="节点类型">{valueOrDash(activeCandidate.node_type)}</Descriptions.Item>
              <Descriptions.Item label="状态"><StatusTag status={activeCandidate.status} /></Descriptions.Item>
              <Descriptions.Item label="接入阶段"><StatusTag status={String(activeCandidate.onboarding?.stage || activeCandidate.status)} /></Descriptions.Item>
              <Descriptions.Item label="下一步">{valueOrDash(activeCandidate.onboarding?.next_action)}</Descriptions.Item>
              <Descriptions.Item label="管理协议">{valueOrDash(activeCandidate.management_protocol)}</Descriptions.Item>
              <Descriptions.Item label="开放端口">{(activeCandidate.open_ports || []).join(", ") || "-"}</Descriptions.Item>
              <Descriptions.Item label="置信度">
                {typeof activeCandidate.confidence_score === "number" ? `${Math.round(activeCandidate.confidence_score * 100)}%` : "-"}
              </Descriptions.Item>
              <Descriptions.Item label="最近发现">{formatTime(activeCandidate.last_seen_at)}</Descriptions.Item>
              <Descriptions.Item label="扫描任务">{activeJob ? `${activeJob.subnet} · ${formatTime(activeJob.created_at)}` : "-"}</Descriptions.Item>
            </Descriptions>

            <Card size="small" title="识别证据">
              <pre className="command-box">{JSON.stringify(activeCandidate.evidence || {}, null, 2)}</pre>
            </Card>

            <Card size="small" title="安装报告" loading={installReportsQuery.isLoading}>
              <ConsoleTable<AgentInstallReport>
                rowKey="id"
                dataSource={installReports}
                pagination={false}
                columns={[
                  { title: "阶段", dataIndex: "phase", width: 100 },
                  { title: "状态", dataIndex: "status", width: 120, render: (status) => <StatusTag status={String(status)} /> },
                  { title: "摘要", dataIndex: "summary", ellipsis: true, render: valueOrDash },
                  { title: "建议", dataIndex: "remediation", ellipsis: true, render: valueOrDash },
                  { title: "时间", dataIndex: "created_at", width: 180, render: formatTime }
                ]}
              />
            </Card>
          </Space>
        ) : null}
      </Drawer>
    </>
  );
}
