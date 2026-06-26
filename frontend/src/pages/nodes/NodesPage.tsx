import { Button, Card, Progress, Space, Tooltip, Typography, message } from "antd";
import { PlusOutlined, ReloadOutlined, SearchOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../api/client";
import { ConsoleTable } from "../../components/ConsoleTable";
import { EmptyAction } from "../../components/EmptyAction";
import { isControlPlaneNode } from "../../components/NodeSelectOption";
import { OperationLinks, operationColumnWidth } from "../../components/OperationLinks";
import { PageHeader } from "../../components/PageHeader";
import { StatusTag } from "../../components/StatusTag";
import { useAuthStore } from "../../store/auth";
import { formatTime } from "../../utils/format";
import type { WorkstationNode } from "../../types";
import { hasPermission, permissionCodes } from "../../utils/permissions";

function nodeRoleLabel(role?: string) {
  return role || "-";
}

function SchedulerStatusValue({ node }: { node: WorkstationNode }) {
  const scheduler = node.scheduler_status;
  const status = String(scheduler?.status || (node.k8s_ready ? "ready" : "unknown"));
  const nodeName = scheduler?.node_name || node.k8s_node_name || "-";
  const messageText = scheduler?.message || scheduler?.cluster_status || "";
  const content = (
    <Space direction="vertical" size={0}>
      <StatusTag status={status} />
      <Typography.Text type="secondary" style={{ fontSize: 12 }}>
        {nodeName}
      </Typography.Text>
    </Space>
  );
  if (!messageText) return content;
  return <Tooltip title={messageText}>{content}</Tooltip>;
}

export function NodesPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const currentUser = useAuthStore((state) => state.user);
  const nodesQuery = useQuery({ queryKey: ["nodes"], queryFn: apiClient.nodes });
  const nodes = nodesQuery.data || [];
  const canJoin = hasPermission(currentUser, permissionCodes.nodesJoin);
  const canDelete = hasPermission(currentUser, permissionCodes.nodesDelete);
  const canIsolate = hasPermission(currentUser, permissionCodes.nodesIsolate);
  const nodeActionWidth = operationColumnWidth([
    { key: "detail", label: "详情" },
    canIsolate ? { key: "isolate", label: "隔离" } : null,
    canDelete ? { key: "delete", label: "删除" } : null
  ]);

  const deleteNode = useMutation({
    mutationFn: apiClient.deleteNode,
    onSuccess: () => {
      message.success("节点已删除");
      queryClient.invalidateQueries({ queryKey: ["nodes"] });
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "节点删除失败");
    }
  });

  const isolateNode = useMutation({
    mutationFn: (id: string) => apiClient.isolateNode(id, { reason: "manual isolate from node list" }),
    onSuccess: () => {
      message.success("节点已隔离");
      queryClient.invalidateQueries({ queryKey: ["nodes"] });
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "节点隔离失败");
    }
  });

  const restoreNode = useMutation({
    mutationFn: apiClient.restoreNode,
    onSuccess: () => {
      message.success("节点已恢复调度");
      queryClient.invalidateQueries({ queryKey: ["nodes"] });
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "节点恢复失败");
    }
  });

  return (
    <>
      <PageHeader
        title="节点"
        subtitle={`${nodes.length} 台节点，${nodes.filter((item) => item.status === "online").length} 台在线`}
        actions={
          <>
            <Button icon={<ReloadOutlined />} onClick={() => queryClient.invalidateQueries({ queryKey: ["nodes"] })}>
              刷新
            </Button>
            {canJoin ? (
              <Button icon={<SearchOutlined />} onClick={() => navigate("#/nodes/discovery")}>
                节点发现
              </Button>
            ) : null}
            {canJoin ? (
              <Button type="primary" icon={<PlusOutlined />} onClick={() => navigate("#/nodes/join")}>
                接入节点
              </Button>
            ) : null}
          </>
        }
      />

      <Card className="surface-card" loading={nodesQuery.isLoading}>
        {nodes.length ? (
          <ConsoleTable<WorkstationNode>
            rowKey="id"
            dataSource={nodes}
            columns={[
              {
                title: "节点",
                dataIndex: "name",
                render: (name, row) => (
                  <Button type="text" style={{ paddingInline: 0 }} onClick={() => navigate(`#/nodes/${row.id}`)}>
                    {name}
                  </Button>
                )
              },
              { title: "角色", dataIndex: "node_role", render: (role) => nodeRoleLabel(String(role || "")) },
              {
                title: "所属算力池",
                dataIndex: "pool_name",
                render: (_, row) =>
                  row.pool_id ? (
                    <Button type="link" style={{ paddingInline: 0 }} onClick={() => navigate(`#/compute-pools/${row.pool_id}`)}>
                      {row.pool_name || row.pool_id}
                    </Button>
                  ) : "-"
              },
              { title: "算力类型", dataIndex: "node_type" },
              { title: "系统", render: (_, row) => `${row.os || "-"} ${row.os_version || ""}`.trim() || "-" },
              { title: "IP", dataIndex: "ip" },
              { title: "状态", dataIndex: "status", render: (status) => <StatusTag status={String(status)} /> },
              { title: "调度", dataIndex: "scheduling_state", render: (status) => <StatusTag status={String(status || "active")} /> },
              { title: "调度器状态", dataIndex: "scheduler_status", render: (_, row) => <SchedulerStatusValue node={row} /> },
              { title: "CPU", render: (_, row) => <Progress percent={Math.round(row.resource_summary?.cpu_usage_percent || 0)} size="small" /> },
              { title: "内存", render: (_, row) => <Progress percent={Math.round(row.resource_summary?.memory_usage_percent || 0)} size="small" /> },
              { title: "最近心跳", dataIndex: "last_heartbeat_at", render: formatTime },
              {
                title: "操作",
                key: "actions",
                width: nodeActionWidth,
                fixed: "right",
                render: (_, row) => (
                  <OperationLinks
                    items={[
                      { key: "detail", label: "详情", primary: true, onClick: () => navigate(`#/nodes/${row.id}`) },
                      canIsolate && !isControlPlaneNode(row) && row.scheduling_state === "isolated"
                        ? { key: "restore", label: "恢复", loading: restoreNode.isPending, onClick: () => restoreNode.mutate(row.id) }
                        : null,
                      canIsolate && !isControlPlaneNode(row) && row.scheduling_state !== "isolated"
                        ? { key: "isolate", label: "隔离", loading: isolateNode.isPending, onClick: () => isolateNode.mutate(row.id) }
                        : null,
                      canDelete && !isControlPlaneNode(row)
                        ? {
                            key: "delete",
                            label: "删除",
                            loading: deleteNode.isPending,
                            onClick: () => deleteNode.mutate(row.id),
                            confirm: { title: "删除节点", description: "确认删除该节点？", okText: "删除" }
                          }
                        : null
                    ]}
                  />
                )
              }
            ]}
          />
        ) : (
          <EmptyAction
            description="暂无节点。可先通过节点发现录入候选设备，或直接生成接入命令在 Linux / Windows 节点执行。"
            action={
              canJoin ? (
                <Space>
                  <Button onClick={() => navigate("#/nodes/discovery")}>节点发现</Button>
                  <Button type="primary" onClick={() => navigate("#/nodes/join")}>
                    生成接入命令
                  </Button>
                </Space>
              ) : undefined
            }
          />
        )}
      </Card>
    </>
  );
}
