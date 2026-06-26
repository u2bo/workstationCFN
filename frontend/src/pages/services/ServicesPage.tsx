import { App as AntdApp, Button, Card, Space } from "antd";
import { PlusOutlined, ReloadOutlined } from "@ant-design/icons";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "../../api/client";
import { ConsoleTable } from "../../components/ConsoleTable";
import { EmptyAction } from "../../components/EmptyAction";
import { OperationLinks, operationColumnWidth } from "../../components/OperationLinks";
import { PageHeader } from "../../components/PageHeader";
import { StatusTag } from "../../components/StatusTag";
import { useAuthStore } from "../../store/auth";
import { formatTime } from "../../utils/format";
import { serviceDisplayHealth, serviceDisplayStatus } from "../../utils/serviceRuntime";
import type { ServiceInstance } from "../../types";
import { hasPermission, permissionCodes } from "../../utils/permissions";

type ServiceActionName = "start" | "stop" | "restart";

function nextActionForService(service: ServiceInstance): { action: ServiceActionName; label: string } {
  if (service.status === "running" || service.status === "deploying") {
    return { action: "stop", label: "停止" };
  }
  if (service.status === "stopped") {
    return { action: "start", label: "启动" };
  }
  return { action: "restart", label: "重启" };
}

export function ServicesPage({ navigate }: { navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const { message } = AntdApp.useApp();
  const currentUser = useAuthStore((state) => state.user);
  const servicesQuery = useQuery({
    queryKey: ["services"],
    queryFn: apiClient.services,
    refetchInterval: (query) => ((query.state.data || []) as ServiceInstance[]).some((item) => item.status === "deploying") ? 3000 : false
  });
  const services = servicesQuery.data || [];
  const canDeploy = hasPermission(currentUser, permissionCodes.servicesDeploy);
  const servicesAction = hasPermission(currentUser, permissionCodes.servicesAction);
  const servicesDelete = hasPermission(currentUser, permissionCodes.servicesDelete);
  const serviceActionColumnWidth = operationColumnWidth([
    { key: "detail", label: "详情" },
    servicesAction ? { key: "action", label: "停止" } : null,
    servicesAction ? { key: "restart", label: "重启" } : null,
    servicesDelete ? { key: "delete", label: "删除" } : null
  ]);

  const refreshServices = () => {
    queryClient.invalidateQueries({ queryKey: ["services"] });
    queryClient.invalidateQueries({ queryKey: ["tasks"] });
    queryClient.invalidateQueries({ queryKey: ["dashboard"] });
  };

  const serviceAction = useMutation({
    mutationFn: ({ id, action }: { id: string; action: ServiceActionName }) => apiClient.serviceAction(id, action),
    onSuccess: () => {
      message.success("服务操作已提交");
      refreshServices();
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "服务操作失败");
    }
  });

  const deleteService = useMutation({
    mutationFn: (id: string) => apiClient.deleteService(id),
    onSuccess: () => {
      message.success("服务删除已提交");
      refreshServices();
    },
    onError: (error: unknown) => {
      message.error(error instanceof Error ? error.message : "服务删除失败");
    }
  });

  return (
    <>
      <PageHeader
        title="服务"
        subtitle={`${services.length} 个服务 · ${services.filter((item) => item.status === "running").length} 运行中`}
        actions={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={refreshServices}>刷新</Button>
            {canDeploy ? <Button type="primary" icon={<PlusOutlined />} onClick={() => navigate("#/services/deploy")}>部署服务</Button> : null}
          </Space>
        }
      />
      <Card className="surface-card" loading={servicesQuery.isLoading}>
        {services.length ? (
          <ConsoleTable<ServiceInstance>
            rowKey="id"
            dataSource={services}
            columns={[
              { title: "服务", dataIndex: "name", render: (name, row) => <Button type="link" onClick={() => navigate(`#/services/${row.id}`)}>{name}</Button> },
              { title: "类型", dataIndex: "template_type" },
              { title: "节点", render: (_, row) => row.node?.name || row.node_id || "-" },
              { title: "镜像", dataIndex: "image", ellipsis: true },
              { title: "状态", dataIndex: "status", render: (_, row) => <StatusTag status={serviceDisplayStatus(row)} /> },
              { title: "健康", dataIndex: "health_status", render: (_, row) => <StatusTag status={serviceDisplayHealth(row)} /> },
              { title: "创建时间", dataIndex: "created_at", render: formatTime },
              {
                title: "操作",
                key: "actions",
                width: serviceActionColumnWidth,
                fixed: "right",
                render: (_, row) => {
                  const nextAction = nextActionForService(row);
                  const actionLoading = serviceAction.isPending && serviceAction.variables?.id === row.id;
                  const deleteLoading = deleteService.isPending && deleteService.variables === row.id;
                  return (
                    <OperationLinks
                      items={[
                        { key: "detail", label: "详情", primary: true, onClick: () => navigate(`#/services/${row.id}`) },
                        servicesAction
                          ? {
                              key: nextAction.action,
                              label: nextAction.label,
                              loading: actionLoading,
                              onClick: () => serviceAction.mutate({ id: row.id, action: nextAction.action })
                            }
                          : null,
                        servicesAction && row.status !== "stopped" && nextAction.action !== "restart"
                          ? {
                              key: "restart",
                              label: "重启",
                              loading: actionLoading,
                              onClick: () => serviceAction.mutate({ id: row.id, action: "restart" })
                            }
                          : null,
                        servicesDelete
                          ? {
                              key: "delete",
                              label: "删除",
                              loading: deleteLoading,
                              onClick: () => deleteService.mutate(row.id),
                              confirm: { title: "删除服务", description: "确认删除该服务实例？异常状态服务也会从平台列表中移除。", okText: "删除" }
                            }
                          : null
                      ]}
                    />
                  );
                }
              }
            ]}
          />
        ) : (
          <EmptyAction description="暂无服务。接入节点后，可以部署 Ollama、OpenWebUI、Embedding 或 Rerank。" action={canDeploy ? <Button type="primary" onClick={() => navigate("#/services/deploy")}>部署服务</Button> : undefined} />
        )}
      </Card>
    </>
  );
}
