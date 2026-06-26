import { Button, Card, Col, List, Row, Space, Typography } from "antd";
import { AlertOutlined, FileSearchOutlined, ReloadOutlined, ToolOutlined } from "@ant-design/icons";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../../api/client";
import { ConsoleTable } from "../../../components/ConsoleTable";
import { EmptyAction } from "../../../components/EmptyAction";
import { MetricCard } from "../../../components/MetricCard";
import { PageHeader } from "../../../components/PageHeader";
import { StatusTag } from "../../../components/StatusTag";
import type { DeployTask, OpsWorkbenchNode, OpsWorkbenchService, PlatformAlert, PlatformLogRecord } from "../../../types";
import { formatTime, valueOrDash } from "../../../utils/format";

export function OpsWorkbenchPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const workbenchQuery = useQuery({ queryKey: ["ops-workbench"], queryFn: apiClient.opsWorkbench });
  const data = workbenchQuery.data;

  return (
    <>
      <PageHeader
        title="运维工作台"
        subtitle="集中查看待处理告警、异常节点、异常服务、最近失败任务和关键日志，适合售后值守与远程排障。"
        actions={
          <Space wrap>
            <Button icon={<ReloadOutlined />} onClick={() => queryClient.invalidateQueries({ queryKey: ["ops-workbench"] })}>
              刷新
            </Button>
            <Button icon={<AlertOutlined />} onClick={() => navigate("#/alerts")}>
              查看告警
            </Button>
            <Button icon={<FileSearchOutlined />} onClick={() => navigate("#/logs")}>
              查看日志
            </Button>
          </Space>
        }
      />

      <div className="metric-grid">
        <MetricCard title="未处理告警" value={data?.summary?.open_alert_count || 0} icon={<AlertOutlined />} />
        <MetricCard title="异常节点" value={data?.summary?.unhealthy_node_count || 0} icon={<ToolOutlined />} />
        <MetricCard title="异常服务" value={data?.summary?.unhealthy_service_count || 0} />
        <MetricCard title="失败任务" value={data?.summary?.recent_failed_task_count || 0} />
      </div>

      <Row gutter={[18, 18]} className="ops-workbench-grid">
        <Col xs={24} xl={12}>
          <Card className="surface-card ops-workbench-card" title="待处理告警" loading={workbenchQuery.isLoading}>
            <div className="ops-workbench-card-scroll ops-workbench-alert-list">
            {(data?.open_alerts || []).length ? (
              <List
                dataSource={data?.open_alerts || []}
                renderItem={(item: PlatformAlert) => (
                  <List.Item actions={[<Button key="view" size="small" onClick={() => navigate("#/alerts")}>处理</Button>]}>
                    <List.Item.Meta
                      title={
                        <Space wrap>
                          <Typography.Text strong>{item.title}</Typography.Text>
                          <StatusTag status={item.severity} />
                        </Space>
                      }
                      description={`${item.message} · 最近出现 ${formatTime(item.last_seen_at)}`}
                    />
                  </List.Item>
                )}
              />
            ) : (
              <EmptyAction description="当前没有待处理告警。" />
            )}
            </div>
          </Card>
        </Col>

        <Col xs={24} xl={12}>
          <Card className="surface-card ops-workbench-card" title="异常节点" loading={workbenchQuery.isLoading}>
            <div className="ops-workbench-card-scroll">
            {(data?.unhealthy_nodes || []).length ? (
              <ConsoleTable<OpsWorkbenchNode>
                rowKey={(row) => row.id || row.name || String(Math.random())}
                pagination={false}
                dataSource={data?.unhealthy_nodes || []}
                columns={[
                  { title: "节点", dataIndex: "name" },
                  { title: "状态", dataIndex: "status", render: (status: string) => <StatusTag status={status} /> },
                  { title: "最近心跳", dataIndex: "last_heartbeat_at", render: formatTime }
                ]}
              />
            ) : (
              <EmptyAction description="当前没有异常节点。" />
            )}
            </div>
          </Card>
        </Col>

        <Col xs={24} xl={12}>
          <Card className="surface-card ops-workbench-card" title="异常服务" loading={workbenchQuery.isLoading}>
            <div className="ops-workbench-card-scroll">
            {(data?.unhealthy_services || []).length ? (
              <ConsoleTable<OpsWorkbenchService>
                rowKey={(row) => row.id || row.name || String(Math.random())}
                pagination={false}
                dataSource={data?.unhealthy_services || []}
                columns={[
                  { title: "服务", dataIndex: "name" },
                  { title: "状态", dataIndex: "status", render: (status: string) => <StatusTag status={status} /> },
                  { title: "健康", dataIndex: "health_status", render: (status: string) => <StatusTag status={status} /> },
                  { title: "最近错误", dataIndex: "last_error", render: valueOrDash }
                ]}
              />
            ) : (
              <EmptyAction description="当前没有异常服务。" />
            )}
            </div>
          </Card>
        </Col>

        <Col xs={24} xl={12}>
          <Card className="surface-card ops-workbench-card" title="最近失败任务" loading={workbenchQuery.isLoading}>
            <div className="ops-workbench-card-scroll">
            {(data?.recent_failed_tasks || []).length ? (
              <ConsoleTable<DeployTask>
                rowKey="id"
                pagination={false}
                dataSource={data?.recent_failed_tasks || []}
                columns={[
                  { title: "动作", dataIndex: "action" },
                  { title: "状态", dataIndex: "status", render: (status: string) => <StatusTag status={status} /> },
                  { title: "错误", dataIndex: "error_message", render: valueOrDash },
                  { title: "时间", dataIndex: "created_at", render: formatTime }
                ]}
              />
            ) : (
              <EmptyAction description="最近没有失败任务。" />
            )}
            </div>
          </Card>
        </Col>

        <Col span={24}>
          <Card className="surface-card ops-workbench-card ops-workbench-wide-card" title="最近关键日志" loading={workbenchQuery.isLoading}>
            <div className="ops-workbench-card-scroll">
            {(data?.recent_logs || []).length ? (
              <ConsoleTable<PlatformLogRecord>
                rowKey="id"
                pagination={false}
                dataSource={data?.recent_logs || []}
                columns={[
                  { title: "时间", dataIndex: "log_time", width: 180, render: formatTime },
                  { title: "级别", dataIndex: "severity", width: 100, render: (value: string) => <StatusTag status={value} /> },
                  { title: "来源", dataIndex: "source_type", width: 140 },
                  { title: "消息", dataIndex: "message" }
                ]}
              />
            ) : (
              <EmptyAction description="当前没有可展示的关键日志。" />
            )}
            </div>
          </Card>
        </Col>
      </Row>
    </>
  );
}
