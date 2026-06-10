import { useEffect, useMemo, useState, type ReactNode } from "react";
import { App as AntdApp, AutoComplete, Button, ConfigProvider, Dropdown, Input, Layout, Menu, Result, Spin, Tooltip, Typography } from "antd";
import {
  AlertOutlined,
  AppstoreOutlined,
  AuditOutlined,
  CalendarOutlined,
  ClusterOutlined,
  ControlOutlined,
  DashboardOutlined,
  DownOutlined,
  DeploymentUnitOutlined,
  FileSearchOutlined,
  FundProjectionScreenOutlined,
  HddOutlined,
  KeyOutlined,
  LogoutOutlined,
  NodeIndexOutlined,
  PartitionOutlined,
  PieChartOutlined,
  ScheduleOutlined,
  SearchOutlined,
  SettingOutlined,
  UserOutlined
} from "@ant-design/icons";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient, getStoredToken } from "./api/client";
import { buildNavItems, firstAllowedRoute, flattenNavItems, selectedMenuKey, type NavItemDefinition } from "./app-shell-config";
import { filterGlobalSearchGroups, summarizeGlobalHeaderMetrics, type GlobalSearchResult } from "./app-shell-global-search";
import { useHashRoute } from "./hooks/useHashRoute";
import { AlertsPage } from "./pages/AlertsPage";
import { AuditEventsPage } from "./pages/AuditEventsPage";
import { AuthPage } from "./pages/AuthPage";
import { BackupRestorePage } from "./pages/BackupRestorePage";
import { ComputePoolDetailPage } from "./pages/ComputePoolDetailPage";
import { ComputePoolsPage } from "./pages/ComputePoolsPage";
import { ComputeQuotaDetailPage } from "./pages/ComputeQuotaDetailPage";
import { ComputeQuotasPage } from "./pages/ComputeQuotasPage";
import { ComputeQueueDetailPage } from "./pages/ComputeQueueDetailPage";
import { ComputeQueuesPage } from "./pages/ComputeQueuesPage";
import { DashboardPage } from "./pages/DashboardPage";
import { DeployPage } from "./pages/DeployPage";
import { DirectorySettingsPage } from "./pages/DirectorySettingsPage";
import { InstallWizardPage } from "./pages/InstallWizardPage";
import { LogsPage } from "./pages/LogsPage";
import { NodeDetailPage } from "./pages/NodeDetailPage";
import { NodeDiscoveryPage } from "./pages/NodeDiscoveryPage";
import { NodeJoinPage } from "./pages/NodeJoinPage";
import { NodesPage } from "./pages/NodesPage";
import { OpsWorkbenchPage } from "./pages/OpsWorkbenchPage";
import { PlatformDeploymentPage } from "./pages/PlatformDeploymentPage";
import { PlatformServerStatusPage } from "./pages/PlatformServerStatusPage";
import { RolesPage } from "./pages/RolesPage";
import { ResourceTopologyPage } from "./pages/ResourceTopologyPage";
import { ServiceDetailPage } from "./pages/ServiceDetailPage";
import { ServicesPage } from "./pages/ServicesPage";
import { TaskCreatePage } from "./pages/TaskCreatePage";
import { TaskDetailPage } from "./pages/TaskDetailPage";
import { TasksOverviewPage } from "./pages/TasksOverviewPage";
import { TasksPage } from "./pages/TasksPage";
import { SchedulerPolicyPage } from "./pages/SchedulerPolicyPage";
import { UsersPage } from "./pages/UsersPage";
import { useAuthStore } from "./store/auth";
import type { ApiUser } from "./types";
import { hasPermission, permissionCodes } from "./utils/permissions";

const { Header, Sider, Content } = Layout;

const menuIcons: Record<string, ReactNode> = {
  dashboard: <DashboardOutlined />,
  topology: <ClusterOutlined />,
  nodes: <NodeIndexOutlined />,
  platform: <DeploymentUnitOutlined />,
  "platform-management": <DeploymentUnitOutlined />,
  "platform-deploy": <NodeIndexOutlined />,
  "platform-server": <ControlOutlined />,
  "platform-backups": <FileSearchOutlined />,
  services: <AppstoreOutlined />,
  tasks: <ScheduleOutlined />,
  "scheduler-policy": <CalendarOutlined />,
  "compute-pools": <HddOutlined />,
  "compute-queues": <PartitionOutlined />,
  "compute-quotas": <PieChartOutlined />,
  ops: <FundProjectionScreenOutlined />,
  "ops-overview": <FundProjectionScreenOutlined />,
  alerts: <AlertOutlined />,
  logs: <FileSearchOutlined />,
  audit: <AuditOutlined />,
  "directory": <ClusterOutlined />,
  users: <UserOutlined />,
  roles: <KeyOutlined />,
  "ops-management": <ControlOutlined />,
  "system-management": <SettingOutlined />
};

function buildMenuItem(item: NavItemDefinition): { key: string; icon: ReactNode; label: string; children?: ReturnType<typeof buildMenuItem>[] } {
  return {
    key: item.key,
    icon: menuIcons[item.icon] || <AppstoreOutlined />,
    label: item.label,
    children: item.children?.map(buildMenuItem)
  };
}

function displayRole(user: ApiUser | null | undefined) {
  if (!user) return "超级管理员";
  if (user.role === "super_admin" || user.role_code === "super_admin" || user.username === "admin") return "超级管理员";
  return user.role || user.role_code || "已授权用户";
}

function userInitial(user: ApiUser | null | undefined) {
  const name = user?.display_name || user?.username || "admin";
  return name.trim().slice(0, 1).toUpperCase();
}

function GlobalSearchOption({ item }: { item: GlobalSearchResult }) {
  return (
    <div className="global-search-option">
      <span className="global-search-option-title">{item.title}</span>
      <span className="global-search-option-description">{item.description}</span>
    </div>
  );
}

function AccessDenied({ navigate, user }: { navigate: (next: string) => void; user: ApiUser | null | undefined }) {
  return (
    <Result
      status="403"
      title="无权访问"
      subTitle="当前账号没有打开此页面的权限。"
      extra={
        <Button type="primary" onClick={() => navigate(firstAllowedRoute(user))}>
          返回可访问页面
        </Button>
      }
    />
  );
}

function RoutedPage({ hash, navigate, user }: { hash: string; navigate: (next: string) => void; user: ApiUser | null | undefined }) {
  if (hash === "#/topology") {
    return hasPermission(user, permissionCodes.topologyView) ? <ResourceTopologyPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/nodes") {
    return hasPermission(user, permissionCodes.nodesView) ? <NodesPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/nodes/join") {
    return hasPermission(user, permissionCodes.nodesJoin) ? <NodeJoinPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/nodes/discovery") {
    return hasPermission(user, permissionCodes.nodesJoin) ? <NodeDiscoveryPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/platform/deploy") {
    return hasPermission(user, permissionCodes.nodesJoin) ? <PlatformDeploymentPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/platform/server") {
    return hasPermission(user, permissionCodes.platformServerView) ? <PlatformServerStatusPage /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/platform/backups") {
    return hasPermission(user, permissionCodes.backupView) ? <BackupRestorePage /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash.startsWith("#/nodes/")) {
    return hasPermission(user, permissionCodes.nodesView) ? <NodeDetailPage id={hash.split("/")[2]} navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/services") {
    return hasPermission(user, permissionCodes.servicesView) ? <ServicesPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/services/deploy") {
    return hasPermission(user, permissionCodes.servicesDeploy) ? <DeployPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash.startsWith("#/services/")) {
    return hasPermission(user, permissionCodes.servicesView) ? <ServiceDetailPage id={hash.split("/")[2]} navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/tasks/overview") {
    return hasPermission(user, permissionCodes.tasksView) ? <TasksOverviewPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/tasks") {
    return hasPermission(user, permissionCodes.tasksView) ? <TasksPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/tasks/create") {
    return hasPermission(user, permissionCodes.tasksCreate) ? <TaskCreatePage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/tasks/scheduler-policy") {
    return hasPermission(user, permissionCodes.tasksSchedulerView) ? <SchedulerPolicyPage /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/compute-pools") {
    return hasPermission(user, permissionCodes.computePoolsView) ? <ComputePoolsPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/compute-queues") {
    return hasPermission(user, permissionCodes.queuesView) ? <ComputeQueuesPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/compute-quotas") {
    return hasPermission(user, permissionCodes.computeQuotasView) ? <ComputeQuotasPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash.startsWith("#/compute-quotas/")) {
    return hasPermission(user, permissionCodes.computeQuotasView) ? <ComputeQuotaDetailPage id={hash.split("/")[2]} navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash.startsWith("#/compute-queues/")) {
    return hasPermission(user, permissionCodes.queuesView) ? <ComputeQueueDetailPage id={hash.split("/")[2]} navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash.startsWith("#/compute-pools/")) {
    return hasPermission(user, permissionCodes.computePoolsView) ? <ComputePoolDetailPage id={hash.split("/")[2]} navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash.startsWith("#/tasks/")) {
    return hasPermission(user, permissionCodes.tasksView) ? <TaskDetailPage id={hash.split("/")[2]} navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/ops") {
    return hasPermission(user, permissionCodes.opsView) ? <OpsWorkbenchPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/alerts") {
    return hasPermission(user, permissionCodes.alertsView) ? <AlertsPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/logs") {
    return hasPermission(user, permissionCodes.logsView) ? <LogsPage /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/audit-events") {
    return hasPermission(user, permissionCodes.auditView) ? <AuditEventsPage /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/system/directory") {
    return hasPermission(user, permissionCodes.directoryView) ? <DirectorySettingsPage /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/users") {
    return hasPermission(user, permissionCodes.usersView) ? <UsersPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  if (hash === "#/roles") {
    return hasPermission(user, permissionCodes.rolesView) ? <RolesPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
  }
  return hasPermission(user, permissionCodes.dashboardView) ? <DashboardPage navigate={navigate} /> : <AccessDenied navigate={navigate} user={user} />;
}

function AppShell({ hash, navigate }: { hash: string; navigate: (next: string) => void }) {
  const queryClient = useQueryClient();
  const clearSession = useAuthStore((state) => state.clearSession);
  const user = useAuthStore((state) => state.user);
  const { message } = AntdApp.useApp();
  const [globalSearchText, setGlobalSearchText] = useState("");

  const navDefinitions = useMemo(() => buildNavItems(user), [user]);
  const navItems = useMemo(() => navDefinitions.map(buildMenuItem), [navDefinitions]);
  const navTargets = useMemo(() => flattenNavItems(navDefinitions), [navDefinitions]);
  const canViewNodes = hasPermission(user, permissionCodes.nodesView);
  const canViewServices = hasPermission(user, permissionCodes.servicesView);
  const canViewTasks = hasPermission(user, permissionCodes.tasksView);
  const canViewAlerts = hasPermission(user, permissionCodes.alertsView);
  const canViewComputePools = hasPermission(user, permissionCodes.computePoolsView);

  const globalHeaderNodesQuery = useQuery({
    queryKey: ["nodes"],
    queryFn: apiClient.nodes,
    enabled: canViewNodes,
    staleTime: 10_000,
    refetchInterval: 30_000,
    retry: false
  });
  const globalHeaderServicesQuery = useQuery({
    queryKey: ["services"],
    queryFn: apiClient.services,
    enabled: canViewServices,
    staleTime: 15_000,
    refetchInterval: 45_000,
    retry: false
  });
  const globalHeaderComputeTasksQuery = useQuery({
    queryKey: ["compute-tasks"],
    queryFn: apiClient.computeTasks,
    enabled: canViewTasks,
    staleTime: 15_000,
    refetchInterval: 45_000,
    retry: false
  });
  const globalHeaderAlertsQuery = useQuery({
    queryKey: ["alerts"],
    queryFn: apiClient.alerts,
    enabled: canViewAlerts,
    staleTime: 15_000,
    refetchInterval: 45_000,
    retry: false
  });
  const globalHeaderComputePoolsQuery = useQuery({
    queryKey: ["compute-pools"],
    queryFn: apiClient.computePools,
    enabled: canViewComputePools,
    staleTime: 15_000,
    refetchInterval: 45_000,
    retry: false
  });
  const headerMetrics = useMemo(() => summarizeGlobalHeaderMetrics(globalHeaderNodesQuery.data), [globalHeaderNodesQuery.data]);
  const globalSearchGroups = useMemo(
    () =>
      globalSearchText.trim()
        ? filterGlobalSearchGroups(
            {
              nodes: globalHeaderNodesQuery.data,
              services: globalHeaderServicesQuery.data,
              computeTasks: globalHeaderComputeTasksQuery.data,
              alerts: globalHeaderAlertsQuery.data,
              computePools: globalHeaderComputePoolsQuery.data?.items
            },
            globalSearchText
          )
        : [],
    [
      globalHeaderAlertsQuery.data,
      globalHeaderComputePoolsQuery.data,
      globalHeaderComputeTasksQuery.data,
      globalHeaderNodesQuery.data,
      globalHeaderServicesQuery.data,
      globalSearchText
    ]
  );
  const globalSearchRouteByKey = useMemo(() => {
    const routes = new Map<string, string>();
    for (const group of globalSearchGroups) {
      for (const item of group.results) routes.set(item.key, item.route);
    }
    return routes;
  }, [globalSearchGroups]);
  const globalSearchOptions = useMemo(
    () =>
      globalSearchGroups.map((group) => ({
        label: <span className="global-search-group-label">{group.groupLabel}</span>,
        options: group.results.map((item) => ({
          value: item.key,
          label: <GlobalSearchOption item={item} />
        }))
      })),
    [globalSearchGroups]
  );

  const logout = async () => {
    await apiClient.logout().catch(() => null);
    clearSession();
    queryClient.clear();
    navigate("#/login");
    message.success("已退出登录");
  };

  return (
    <Layout className="app-shell">
      <Sider width={236} className="app-sider" breakpoint="lg" collapsedWidth={0}>
        <div className="sider-inner">
          <div className="brand-block">
            <span className="brand-mark" />
            <span>WorkstationCFN</span>
          </div>
          <Menu
            className="app-menu"
            theme="dark"
            mode="inline"
            selectedKeys={[selectedMenuKey(hash)]}
            onClick={({ key }) => {
              const target = navTargets.find((item) => item.key === key);
              if (target) navigate(target.route);
            }}
            items={navItems}
          />
          <div className="sider-footer">
            <Dropdown
              trigger={["click"]}
              menu={{
                items: [
                  {
                    key: "logout",
                    icon: <LogoutOutlined />,
                    label: "退出登录",
                    onClick: logout
                  }
                ]
              }}
            >
              <button className="sider-account" type="button">
                <span className="sider-avatar">{userInitial(user)}</span>
                <span className="sider-account-text">
                  <span className="sider-account-name">{user?.display_name || user?.username || "admin"}</span>
                  <span className="sider-account-role">{displayRole(user)}</span>
                </span>
                <DownOutlined className="sider-account-arrow" />
              </button>
            </Dropdown>
          </div>
        </div>
      </Sider>

      <Layout className="app-main">
        <Header className="app-header">
          <Typography.Text className="app-header-title" strong>私有化 AI 工作站控制台</Typography.Text>
          <div className="app-header-tools">
            <AutoComplete
              className="app-header-search"
              value={globalSearchText}
              options={globalSearchOptions}
              filterOption={false}
              notFoundContent={globalSearchText.trim() ? "无匹配结果" : null}
              onChange={(value) => setGlobalSearchText(String(value || ""))}
              onSelect={(value) => {
                const route = globalSearchRouteByKey.get(String(value));
                setGlobalSearchText("");
                if (route) navigate(route);
              }}
            >
              <Input allowClear prefix={<SearchOutlined />} placeholder="搜索节点 / 服务 / 任务 / 告警 / 算力池" />
            </AutoComplete>
            <div className="app-header-metrics">
              <Tooltip title="基于节点心跳上报的在线状态统计">
                <span className="app-header-metric">
                  <span className="app-header-metric-dot" />
                  {headerMetrics.onlineText}
                </span>
              </Tooltip>
              <Tooltip title="基于 GPU 节点实际上报的利用率取平均值；无上报时显示 -">
                <span className="app-header-metric">
                  {headerMetrics.gpuUtilizationText}
                </span>
              </Tooltip>
            </div>
          </div>
        </Header>
        <Content className="app-content">
          <RoutedPage hash={hash} navigate={navigate} user={user} />
        </Content>
      </Layout>
    </Layout>
  );
}

export default function App() {
  const { hash, navigate } = useHashRoute();
  const token = useAuthStore((state) => state.token);
  const user = useAuthStore((state) => state.user);
  const setSession = useAuthStore((state) => state.setSession);
  const clearSession = useAuthStore((state) => state.clearSession);

  const bootstrapQuery = useQuery({ queryKey: ["bootstrap"], queryFn: apiClient.bootstrap });
  const sessionRestoreQuery = useQuery({
    queryKey: ["session-restore", bootstrapQuery.data?.initialized],
    queryFn: apiClient.refresh,
    enabled: bootstrapQuery.data?.initialized === true && !token,
    retry: false
  });
  const meQuery = useQuery({ queryKey: ["me", token], queryFn: apiClient.me, enabled: Boolean(token) });

  useEffect(() => {
    const handleRefreshed = (event: Event) => {
      const detail = (event as CustomEvent<{ access_token: string; user: ApiUser }>).detail;
      if (detail?.access_token) {
        setSession(detail.access_token, detail.user);
      }
    };
    const handleExpired = () => {
      clearSession();
      if (window.location.hash !== "#/setup" && window.location.hash !== "#/install") navigate("#/login");
    };

    window.addEventListener("workstation-auth-refreshed", handleRefreshed as EventListener);
    window.addEventListener("workstation-auth-expired", handleExpired);
    return () => {
      window.removeEventListener("workstation-auth-refreshed", handleRefreshed as EventListener);
      window.removeEventListener("workstation-auth-expired", handleExpired);
    };
  }, [clearSession, navigate, setSession]);

  useEffect(() => {
    if (meQuery.data) {
      const latestToken = getStoredToken() || token;
      if (latestToken) setSession(latestToken, meQuery.data);
    }
  }, [meQuery.data, setSession, token]);

  useEffect(() => {
    if (meQuery.isError) clearSession();
  }, [clearSession, meQuery.isError]);

  useEffect(() => {
    if (bootstrapQuery.data?.initialized && !token && !sessionRestoreQuery.isLoading && hash !== "#/login") navigate("#/login");
    if (bootstrapQuery.data?.initialized === false && hash !== "#/install" && hash !== "#/setup") navigate("#/install");
  }, [bootstrapQuery.data?.initialized, hash, navigate, sessionRestoreQuery.isLoading, token]);

  useEffect(() => {
    if (token && (hash === "#/login" || hash === "#/setup" || hash === "#/install")) navigate(firstAllowedRoute(user));
  }, [hash, navigate, token, user]);

  return (
    <ConfigProvider
      theme={{
        token: {
          colorPrimary: "#4f7d45",
          colorSuccess: "#5f9f61",
          colorWarning: "#c48b2c",
          colorError: "#b85b55",
          borderRadius: 0,
          fontFamily: "Geist, Inter, Segoe UI, Arial, sans-serif"
        },
        components: {
          Button: { borderRadius: 0 },
          Card: { borderRadiusLG: 0 },
          Table: {
            headerBg: "#f3f6f8",
            headerColor: "#24364a",
            borderColor: "#dde6ef",
            rowHoverBg: "#f7fafc"
          },
          Menu: { darkItemBg: "#183123", darkSubMenuItemBg: "#183123", darkItemSelectedBg: "#315c41" }
        }
      }}
    >
      <AntdApp>
        {bootstrapQuery.isLoading ? (
          <Spin fullscreen tip="正在连接控制台" />
        ) : bootstrapQuery.data?.initialized === false ? (
          hash === "#/setup" ? <AuthPage mode="setup" navigate={navigate} /> : <InstallWizardPage navigate={navigate} />
        ) : !token && sessionRestoreQuery.isLoading ? (
          <Spin fullscreen tip="正在恢复会话" />
        ) : !token ? (
          <AuthPage mode="login" navigate={navigate} />
        ) : meQuery.isLoading ? (
          <Spin fullscreen tip="正在恢复会话" />
        ) : (
          <AppShell hash={hash} navigate={navigate} />
        )}
      </AntdApp>
    </ConfigProvider>
  );
}
