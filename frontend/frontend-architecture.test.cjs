const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const frontend = path.join(process.cwd(), "frontend");
const pageDir = path.join(frontend, "src", "pages");

function read(file) {
  return fs.readFileSync(path.join(frontend, file), "utf8");
}

function exists(file) {
  return fs.existsSync(path.join(frontend, file));
}

test("frontend is a React TypeScript Vite Ant Design app", () => {
  assert.equal(exists("package.json"), true);
  assert.equal(exists("vite.config.ts"), true);
  assert.equal(exists("tsconfig.json"), true);
  assert.equal(exists("src/main.tsx"), true);
  assert.equal(exists("src/App.tsx"), true);

  const packageJson = JSON.parse(read("package.json"));
  for (const dependency of ["@vitejs/plugin-react", "vite", "typescript", "react", "react-dom", "antd", "@ant-design/icons", "@tanstack/react-query", "zustand"]) {
    assert.ok(packageJson.dependencies?.[dependency] || packageJson.devDependencies?.[dependency], `${dependency} should be declared`);
  }

  const main = read("src/main.tsx");
  assert.match(main, /react-dom\/client/);
  assert.match(main, /antd\/dist\/reset\.css/);
});

test("frontend has page-level modules for the complete MVP surface", () => {
  for (const file of [
    "src/pages/auth/AuthPage.tsx",
    "src/pages/dashboard/DashboardPage.tsx",
    "src/pages/nodes/NodesPage.tsx",
    "src/pages/nodes/NodeDetailPage.tsx",
    "src/pages/nodes/NodeJoinPage.tsx",
    "src/pages/nodes/NodeDiscoveryPage.tsx",
    "src/pages/ops/alerts/AlertsPage.tsx",
    "src/pages/ops/logs/LogsPage.tsx",
    "src/pages/ops/workbench/OpsWorkbenchPage.tsx",
    "src/pages/platform/deployment/PlatformDeploymentPage.tsx",
    "src/pages/services/ServicesPage.tsx",
    "src/pages/services/ServiceDetailPage.tsx",
    "src/pages/services/DeployPage.tsx",
    "src/pages/system/users/UsersPage.tsx",
    "src/pages/system/roles/RolesPage.tsx",
    "src/utils/permissions.ts"
  ]) {
    assert.equal(exists(file), true, `${file} should exist`);
  }

  const app = read("src/App.tsx");
  assert.match(app, /ConfigProvider/);
  assert.match(app, /logout/);
  assert.match(app, /UsersPage/);
  assert.match(app, /RolesPage/);
  assert.match(app, /NodeDiscoveryPage/);
  assert.match(app, /AlertsPage/);
  assert.match(app, /LogsPage/);
  assert.match(app, /OpsWorkbenchPage/);
  assert.match(app, /PlatformDeploymentPage/);
  assert.match(app, /#\/users/);
  assert.match(app, /#\/roles/);
  assert.match(app, /#\/nodes\/discovery/);
  assert.match(app, /#\/alerts/);
  assert.match(app, /#\/logs/);
  assert.match(app, /#\/ops/);
  assert.match(app, /#\/platform\/deploy/);
});

test("page components are organized by domain modules", () => {
  const rootFiles = fs.readdirSync(pageDir, { withFileTypes: true })
    .filter((entry) => entry.isFile())
    .map((entry) => entry.name)
    .filter((name) => /Page\.tsx$|page\.test\.cjs$/.test(name));

  assert.deepEqual(rootFiles, []);
});

test("frontend API client covers auth refresh user role nodes services tasks and templates", () => {
  const client = read("src/api/client.ts");
  for (const endpoint of [
    "/api/v1/auth/bootstrap",
    "/api/v1/auth/login",
    "/api/v1/auth/refresh",
    "/api/v1/auth/logout",
    "/api/v1/auth/logout-all",
    "/api/v1/users",
    "/api/v1/roles",
    "/api/v1/permission-catalog",
    "/api/v1/dashboard/overview",
    "/api/v1/nodes",
    "/api/v1/nodes/discovery/scan",
    "/api/v1/nodes/discovery/jobs",
    "/api/v1/nodes/discovery/candidates",
    "/api/v1/nodes/join-token",
    "/api/v1/platform/deploy/options",
    "/api/v1/platform/deploy/plan",
    "/api/v1/alerts",
    "/api/v1/logs",
    "/api/v1/logs/summary",
    "/api/v1/ops/workbench",
    "/api/v1/services/deploy/validate",
    "/api/v1/services",
    "/api/v1/tasks",
    "/api/v1/service-templates"
  ]) {
    assert.match(client, new RegExp(endpoint.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")));
  }
  assert.match(client, /deleteNode/);
  assert.match(client, /isolateNode/);
  assert.match(client, /restoreNode/);
  assert.match(client, /method:\s*"DELETE"/);
  assert.match(client, /credentials:\s*"same-origin"/);
  assert.match(client, /refreshPromise/);
});

test("node join page copies generated commands with clipboard fallback", () => {
  const page = read("src/pages/nodes/NodeJoinPage.tsx");
  assert.match(page, /navigator\.clipboard\?\.writeText/);
  assert.match(page, /document\.execCommand\("copy"\)/);
  assert.match(page, /message\.error/);
});

test("node join page validates required join command fields", () => {
  const page = read("src/pages/nodes/NodeJoinPage.tsx");

  assert.match(page, /name="os_type"[\s\S]{0,120}rules=\{\[\{ required:\s*true,\s*message:\s*"请选择节点系统" \}\]\}/);
  assert.match(page, /name="node_type"[\s\S]{0,120}rules=\{\[\{ required:\s*true,\s*message:\s*"请选择节点类型" \}\]\}/);
  assert.match(page, /name="expires_in_minutes"[\s\S]{0,140}rules=\{\[\{ required:\s*true,\s*message:\s*"请输入有效期" \}\]\}/);
});

test("node join token records render the full API fields", () => {
  const page = read("src/pages/nodes/NodeJoinPage.tsx");
  const types = read("src/types.ts");

  assert.match(types, /status\?:\s*string/);
  assert.match(page, /dataIndex:\s*"name"/);
  assert.match(page, /dataIndex:\s*"used_count"/);
  assert.match(page, /dataIndex:\s*"expires_at"/);
  assert.match(page, /row\.status/);
  assert.match(page, /joinRecordStatus/);
});

test("node list supports deleting nodes and detail page supports manual refresh", () => {
  const list = read("src/pages/nodes/NodesPage.tsx");
  assert.match(list, /OperationLinks/);
  assert.match(list, /confirm:\s*\{\s*title:\s*"鍒犻櫎鑺傜偣"|confirm:\s*\{\s*title:\s*"删除节点"/);
  assert.match(list, /deleteNode/);
  assert.match(list, /node_role/);
  assert.match(list, /title:\s*"角色"/);
  assert.doesNotMatch(list, /控制节点|工作节点/);

  const detail = read("src/pages/nodes/NodeDetailPage.tsx");
  assert.match(detail, /ReloadOutlined/);
  assert.match(detail, /invalidateQueries\(\{\s*queryKey:\s*\["node", id\]\s*\}\)/);
  assert.match(detail, /node\.node_role/);
  assert.match(detail, /label:\s*"节点角色"/);
  assert.doesNotMatch(detail, /控制节点|工作节点/);
});

test("control-plane nodes are protected from destructive node actions in the UI", () => {
  const list = read("src/pages/nodes/NodesPage.tsx");
  const detail = read("src/pages/nodes/NodeDetailPage.tsx");

  assert.match(list, /isControlPlaneNode/);
  assert.match(list, /!isControlPlaneNode\(row\)[\s\S]{0,260}key:\s*"isolate"/);
  assert.match(list, /!isControlPlaneNode\(row\)[\s\S]{0,260}key:\s*"delete"/);

  assert.match(detail, /isControlPlaneNode/);
  assert.match(detail, /canIsolate\s*&&\s*node\s*&&\s*!isControlPlaneNode\(node\)/);
});

test("service deployment node selector displays runtime scheduling and scheduler states", () => {
  assert.equal(exists("src/components/NodeSelectOption.tsx"), true);
  const component = read("src/components/NodeSelectOption.tsx");
  const deploy = read("src/pages/services/DeployPage.tsx");

  assert.match(component, /nodeSelectSelectedLabel/);
  assert.match(component, /renderNodeSelectDropdownOption/);
  assert.match(component, /label:\s*nodeSelectSelectedLabel\(node\)/);
  assert.match(component, /scheduler_status/);
  assert.match(component, /scheduling_state/);
  assert.match(component, /node\.status/);
  assert.match(component, /disabledReason/);
  assert.match(component, /control-plane/);
  assert.match(component, /StatusTag/);

  assert.match(deploy, /buildNodeSelectOptions/);
  assert.match(deploy, /renderNodeSelectDropdownOption/);
  assert.match(deploy, /optionFilterProp="labelText"/);
  assert.match(deploy, /optionRender=\{renderNodeSelectDropdownOption\}/);
  assert.match(deploy, /options=\{nodeOptions\}/);
});

test("node detail metadata grid constrains long runtime values with fixed label and value columns", () => {
  const detail = read("src/pages/nodes/NodeDetailPage.tsx");
  const theme = read("src/styles/theme.css");

  assert.match(detail, /Tooltip/);
  assert.match(detail, /function DetailValue/);
  assert.match(detail, /className="node-detail-info-grid"/);
  assert.match(detail, /className="node-detail-info-label"/);
  assert.match(detail, /className="node-detail-info-value"/);
  assert.match(detail, /label:\s*"Runtime",\s*value:\s*<DetailValue value=\{node\.runtime_info\}/);
  assert.match(detail, /title=\{text\}/);
  assert.doesNotMatch(detail, /<Descriptions/);
  assert.match(theme, /\.node-detail-info-grid[\s\S]*grid-template-columns:\s*repeat\(3,\s*128px minmax\(0,\s*1fr\)\)/);
  assert.match(theme, /\.node-detail-info-label[\s\S]*width:\s*128px/);
  assert.match(theme, /\.node-detail-info-value[\s\S]*min-width:\s*0/);
  assert.match(theme, /\.node-detail-info-value[\s\S]*overflow:\s*hidden/);
  assert.match(theme, /\.node-detail-ellipsis-value[\s\S]*overflow:\s*hidden/);
  assert.match(theme, /\.node-detail-ellipsis-value[\s\S]*text-overflow:\s*ellipsis/);
  assert.match(theme, /\.node-detail-ellipsis-value[\s\S]*white-space:\s*nowrap/);
});

test("P1 observability pages and discovery evidence UI are wired into the frontend", () => {
  const alertsPage = read("src/pages/ops/alerts/AlertsPage.tsx");
  const logsPage = read("src/pages/ops/logs/LogsPage.tsx");
  const opsPage = read("src/pages/ops/workbench/OpsWorkbenchPage.tsx");
  const discoveryPage = read("src/pages/nodes/NodeDiscoveryPage.tsx");
  const permissions = read("src/utils/permissions.ts");

  assert.match(alertsPage, /告警中心/);
  assert.match(alertsPage, /acknowledgeAlert/);
  assert.match(alertsPage, /resolveAlert/);
  assert.match(alertsPage, /Drawer/);

  assert.match(logsPage, /日志中心/);
  assert.match(logsPage, /platformLogsSummary/);
  assert.match(logsPage, /source_type/);
  assert.match(logsPage, /severity/);

  assert.match(opsPage, /运维工作台/);
  assert.match(opsPage, /open_alerts/);
  assert.match(opsPage, /recent_failed_tasks/);
  assert.match(opsPage, /recent_logs/);

  assert.match(discoveryPage, /discoveryJobs/);
  assert.match(discoveryPage, /discoveryCandidate/);
  assert.match(discoveryPage, /confidence_score/);
  assert.match(discoveryPage, /management_protocol/);
  assert.match(discoveryPage, /open_ports/);
  assert.match(discoveryPage, /evidence/);
  assert.match(discoveryPage, /refetch/);
  assert.match(discoveryPage, /invalidateQueries/);

  assert.match(permissions, /alerts:view/);
  assert.match(permissions, /logs:view/);
  assert.match(permissions, /ops:view/);
});

test("alert list summary column constrains long alert text with tooltip ellipsis", () => {
  const alertsPage = read("src/pages/ops/alerts/AlertsPage.tsx");

  assert.match(alertsPage, /alertSummaryColumnWidth/);
  assert.match(alertsPage, /title:\s*"告警"[\s\S]{0,180}width:\s*alertSummaryColumnWidth/);
  assert.match(alertsPage, /className="alert-summary-cell"/);
  assert.match(alertsPage, /className="alert-summary-title"/);
  assert.match(alertsPage, /className="alert-summary-message"/);
  assert.match(alertsPage, /ellipsis=\{\{\s*tooltip:\s*title\s*\}\}/);
  assert.match(alertsPage, /ellipsis=\{\{\s*tooltip:\s*message\s*\}\}/);
});

test("global UI uses squared enterprise table styling", () => {
  const app = read("src/App.tsx");
  const theme = read("src/styles/theme.css");

  assert.match(app, /borderRadius:\s*0/);
  assert.match(app, /Button:\s*\{\s*borderRadius:\s*0\s*\}/);
  assert.match(app, /Card:\s*\{\s*borderRadiusLG:\s*0\s*\}/);
  assert.match(app, /Table:\s*\{/);
  assert.doesNotMatch(app, /borderRadius:\s*(?:[1-9]|\d{2,})/);
  assert.doesNotMatch(theme, /border-radius:\s*(?!0(?:px)?[;}])/);
  assert.match(theme, /\.ant-table-thead\s*>\s*tr\s*>\s*th/);
  assert.match(theme, /\.ant-table-cell-fix-right/);

  const table = read("src/components/ConsoleTable.tsx");
  assert.match(table, /scroll=\{scroll \?\? \{ x: "max-content" \}\}/);
  assert.match(table, /tableLayout=\{tableLayout \?\? "fixed"\}/);
  assert.match(table, /console-table/);
});

test("all page tables support horizontal scroll and fixed action columns", () => {
  const tablePages = [
    "src/pages/ops/alerts/AlertsPage.tsx",
    "src/pages/dashboard/DashboardPage.tsx",
    "src/pages/services/DeployPage.tsx",
    "src/pages/ops/logs/LogsPage.tsx",
    "src/pages/nodes/NodeDetailPage.tsx",
    "src/pages/nodes/NodeDiscoveryPage.tsx",
    "src/pages/nodes/NodeJoinPage.tsx",
    "src/pages/nodes/NodesPage.tsx",
    "src/pages/ops/workbench/OpsWorkbenchPage.tsx",
    "src/pages/system/roles/RolesPage.tsx",
    "src/pages/services/ServiceDetailPage.tsx",
    "src/pages/services/ServicesPage.tsx",
    "src/pages/system/users/UsersPage.tsx"
  ];

  for (const page of tablePages) {
    const source = read(page);
    assert.match(source, /ConsoleTable/, `${page} should use the shared ConsoleTable`);
    assert.doesNotMatch(source, /<Table(?:<|\s)/, `${page} should not use raw Ant Design Table`);

    if (/title:\s*"操作"|title="操作"/.test(source)) {
      assert.match(source, /fixed:\s*"right"/, `${page} operation column should be fixed right`);
    }
  }
});

test("list operations use inline text links and sider owns account actions", () => {
  const operationLinks = read("src/components/OperationLinks.tsx");
  assert.match(operationLinks, /operation-links/);
  assert.match(operationLinks, /operation-action/);
  assert.match(operationLinks, /operation-separator/);
  assert.match(operationLinks, /Popconfirm/);
  assert.match(operationLinks, /operationColumnWidth/);

  const operationPages = [
    "src/pages/ops/alerts/AlertsPage.tsx",
    "src/pages/nodes/NodeDiscoveryPage.tsx",
    "src/pages/nodes/NodesPage.tsx",
    "src/pages/system/roles/RolesPage.tsx",
    "src/pages/services/ServicesPage.tsx",
    "src/pages/system/users/UsersPage.tsx"
  ];
  for (const page of operationPages) {
    const source = read(page);
    assert.match(source, /OperationLinks/, `${page} should use OperationLinks in action columns`);
    assert.match(source, /operationColumnWidth/, `${page} should size operation columns from visible action text`);
    assert.doesNotMatch(source, /width:\s*(?:2[8-9]\d|[3-9]\d{2,})/, `${page} should not hard-code an oversized action column`);
  }

  const app = read("src/App.tsx");
  assert.match(app, /Dropdown/);
  assert.match(app, /sider-footer/);
  assert.match(app, /sider-account/);
  assert.match(app, /sider-avatar/);
  assert.doesNotMatch(app, /<Header className="app-header">[\s\S]*LogoutOutlined[\s\S]*<\/Header>/);

  const theme = read("src/styles/theme.css");
  assert.match(theme, /\.operation-links/);
  assert.match(theme, /\.operation-separator/);
  assert.match(theme, /\.sider-footer/);
  assert.match(theme, /\.sider-account/);
});

test("app shell keeps the sider fixed while page content scrolls independently", () => {
  const app = read("src/App.tsx");
  const theme = read("src/styles/theme.css");

  assert.match(app, /<Layout className="app-main">/);
  assert.match(theme, /html,\s*body,\s*#root\s*\{[\s\S]*height:\s*100%/);
  assert.match(theme, /\.app-shell\s*\{[\s\S]*height:\s*100vh/);
  assert.match(theme, /\.app-shell\s*\{[\s\S]*overflow:\s*hidden/);
  assert.match(theme, /\.app-sider\s*\{[\s\S]*height:\s*100vh/);
  assert.match(theme, /\.app-main\s*\{[\s\S]*height:\s*100vh/);
  assert.match(theme, /\.app-main\s*\{[\s\S]*overflow:\s*hidden/);
  assert.match(theme, /\.app-content\s*\{[\s\S]*overflow-y:\s*auto/);
  assert.match(theme, /\.app-content\s*\{[\s\S]*height:\s*calc\(100vh - 64px\)/);
  assert.match(theme, /\.sider-inner\s*\{[\s\S]*height:\s*100%/);
  assert.match(theme, /\.app-menu\s*\{[\s\S]*min-height:\s*0/);
});

test("app shell keeps sider menu scrollable without showing native scrollbars", () => {
  const theme = read("src/styles/theme.css");

  assert.match(theme, /\.app-menu\s*\{[\s\S]*overflow-y:\s*auto/);
  assert.match(theme, /\.app-menu\s*\{[\s\S]*scrollbar-width:\s*none/);
  assert.match(theme, /\.app-menu\s*\{[\s\S]*-ms-overflow-style:\s*none/);
  assert.match(theme, /\.app-menu::-webkit-scrollbar\s*\{[\s\S]*(?:display:\s*none|width:\s*0)/);
});

test("app shell keeps grouped menus closed by default and distinguishes ops icons", () => {
  const app = read("src/App.tsx");

  assert.doesNotMatch(app, /defaultOpenKeys/);
  assert.match(app, /"compute-pools":\s*<HddOutlined \/>/);
  assert.match(app, /nodes:\s*<NodeIndexOutlined \/>/);
  assert.match(app, /"scheduler-policy":\s*<CalendarOutlined \/>/);
  assert.match(app, /tasks:\s*<ScheduleOutlined \/>/);
  assert.match(app, /"ops-overview":\s*<FundProjectionScreenOutlined \/>/);
  assert.match(app, /"ops-management":\s*<ControlOutlined \/>/);
  assert.match(app, /"system-management":\s*<SettingOutlined \/>/);
  assert.match(app, /roles:\s*<KeyOutlined \/>/);
});

test("app shell header exposes global search and lightweight runtime indicators", () => {
  const app = read("src/App.tsx");
  const theme = read("src/styles/theme.css");

  assert.match(app, /AutoComplete/);
  assert.match(app, /SearchOutlined/);
  assert.match(app, /filterGlobalSearchGroups/);
  assert.match(app, /summarizeGlobalHeaderMetrics/);
  assert.match(app, /搜索节点 \/ 服务 \/ 任务 \/ 告警 \/ 算力池/);
  assert.match(app, /globalHeaderNodesQuery/);
  assert.match(app, /globalHeaderServicesQuery/);
  assert.match(app, /globalHeaderComputeTasksQuery/);
  assert.match(app, /globalHeaderAlertsQuery/);
  assert.match(app, /globalHeaderComputePoolsQuery/);
  assert.match(app, /headerMetrics\.onlineText/);
  assert.match(app, /headerMetrics\.gpuUtilizationText/);

  assert.match(theme, /\.app-header-title/);
  assert.match(theme, /\.app-header-search/);
  assert.match(theme, /\.global-search-option/);
  assert.match(theme, /\.app-header-metrics/);
  assert.match(theme, /\.app-header-metric/);
});

test("service management exposes list actions and readable service detail parameters", () => {
  const list = read("src/pages/services/ServicesPage.tsx");
  assert.match(list, /servicesAction/);
  assert.match(list, /servicesDelete/);
  assert.match(list, /serviceAction/);
  assert.match(list, /deleteService/);
  assert.match(list, /title:\s*"操作"/);
  assert.match(list, /fixed:\s*"right"/);
  assert.match(list, /OperationLinks/);

  const detail = read("src/pages/services/ServiceDetailPage.tsx");
  assert.match(detail, /ArrowLeftOutlined/);
  assert.match(detail, /navigate\("#\/services"\)/);
  assert.match(detail, /service-params-box/);
  assert.doesNotMatch(detail, /key:\s*"params"[\s\S]{0,180}command-box/);
});

test("style direction document records current square console treatment", () => {
  const styleDoc = fs.readFileSync(path.join(process.cwd(), "docs", "product", "mvp-ui-style-direction.md"), "utf8");
  assert.match(styleDoc, /OperationLinks/);
  assert.match(styleDoc, /sider-footer/);
  assert.match(styleDoc, /straight-corner console/);
});

test("node management surfaces scheduler status in list and detail views", () => {
  const list = read("src/pages/nodes/NodesPage.tsx");
  const detail = read("src/pages/nodes/NodeDetailPage.tsx");
  const types = read("src/types.ts");
  const tags = read("src/components/StatusTag.tsx");

  assert.match(types, /interface NodeSchedulerStatus/);
  assert.match(types, /scheduler_status\?:\s*NodeSchedulerStatus/);
  assert.match(list, /title:\s*"调度器状态"/);
  assert.match(list, /scheduler_status/);
  assert.match(detail, /label:\s*"调度器状态"/);
  assert.match(detail, /scheduler_status/);
  assert.match(tags, /not_ready/);
  assert.match(tags, /unavailable/);
});

test("node management surfaces compute pool membership in list and detail views", () => {
  const list = read("src/pages/nodes/NodesPage.tsx");
  const detail = read("src/pages/nodes/NodeDetailPage.tsx");
  const types = read("src/types.ts");

  assert.match(types, /pool_id\?:\s*string/);
  assert.match(types, /pool_name\?:\s*string/);
  assert.match(list, /pool_name/);
  assert.match(list, /#\/compute-pools/);
  assert.match(detail, /pool_name/);
  assert.match(detail, /所属算力池/);
});
