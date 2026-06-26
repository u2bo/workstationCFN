# 前端 Pages 模块化结构设计

状态：待确认  
日期：2026-06-12  
适用范围：`frontend/src/pages` 页面目录重组与后续新增页面放置规范

## 1. 背景

当前前端采用 `React + TypeScript + Vite + Ant Design`，共享层已经有 `api`、`components`、`hooks`、`store`、`styles`、`utils` 等目录，但 `frontend/src/pages` 下的页面和页面测试仍全部平铺。

截至本设计，`frontend/src/pages` 下已有 54 个文件，其中多个页面文件已经明显偏大：

- `ResourceTopologyPage.tsx` 约 49KB
- `IdentityProvidersPage.tsx` 约 37KB
- `BackupRestorePage.tsx` 约 27KB
- `NodeDetailPage.tsx` 约 25KB
- `DirectorySettingsPage.tsx` 约 22KB

继续平铺会带来三个问题：

1. 新功能难以判断应该放在哪里。
2. 页面测试与页面文件混在一起，目录扫描成本变高。
3. 大页面后续拆组件时缺少稳定的模块边界。

本次目标不是重构前端架构，而是先把页面层按业务域分组，为后续逐步拆分大页面打基础。

## 2. 目标

1. `pages` 按菜单和业务域组织，降低单目录复杂度。
2. 页面、页面测试和页面私有组件就近放置。
3. `App.tsx` 和菜单配置通过模块入口导入页面，避免深层路径散落。
4. 迁移过程保持行为不变，不改接口、不改权限、不改视觉体系。
5. 每一批迁移都可独立验证和回退。

## 3. 非目标

本次不做以下事情：

- 不迁移 `frontend/src/api`、`store`、`hooks`、`styles`。
- 不把项目改成完整 `features/*` 架构。
- 不重写路由系统。
- 不重构所有大页面内部实现。
- 不调整 Ant Design 组件风格。
- 不做页面功能改造。

## 4. 推荐目录结构

```text
frontend/src/pages/
  auth/
    AuthPage.tsx
    AuthCallbackPage.tsx
    auth-page-error.test.cjs
    auth-callback-page.test.cjs
    index.ts

  dashboard/
    DashboardPage.tsx
    dashboard-page.test.cjs
    index.ts

  nodes/
    NodesPage.tsx
    NodeDetailPage.tsx
    NodeJoinPage.tsx
    NodeDiscoveryPage.tsx
    node-metrics-display.test.cjs
    node-onboarding-field-acceptance.test.cjs
    index.ts

  services/
    ServicesPage.tsx
    ServiceDetailPage.tsx
    DeployPage.tsx
    services-runtime-display.test.cjs
    index.ts

  tasks/
    TasksPage.tsx
    TaskCreatePage.tsx
    TaskDetailPage.tsx
    TasksOverviewPage.tsx
    tasks-page.test.cjs
    index.ts

  compute/
    pools/
    queues/
    quotas/
    scheduler/

  topology/
    ResourceTopologyPage.tsx
    resource-topology-page.test.cjs
    index.ts

  ops/
    alerts/
    logs/
    audit/
    workbench/

  platform/
    install/
    deployment/
    status/
    backup/

  system/
    users/
    roles/
    directory/
    identity-providers/
```

## 5. 模块边界

### 5.1 页面模块

每个页面模块至少包含：

```text
<module>/
  <PageName>.tsx
  <page-name>.test.cjs
  index.ts
```

`index.ts` 只做导出，不承载业务逻辑：

```ts
export { IdentityProvidersPage } from "./IdentityProvidersPage";
```

`App.tsx` 只从模块入口导入：

```ts
import { IdentityProvidersPage } from "./pages/system/identity-providers";
```

### 5.2 页面私有组件

页面内部拆出的私有组件放在页面模块内，例如：

```text
frontend/src/pages/system/identity-providers/
  IdentityProvidersPage.tsx
  ProviderDrawer.tsx
  MappingTable.tsx
  identityProviderForm.ts
  identity-providers-page.test.cjs
  index.ts
```

只有被 2 个及以上业务域复用的组件，才移动到 `frontend/src/components`。

### 5.3 测试文件

页面级测试跟随页面模块放置，不再新增到 `frontend/src/pages` 根目录。

静态测试中引用页面路径时，应更新为模块路径。不要为了保留旧路径额外创建兼容空文件。

## 6. 迁移批次

迁移采用渐进式，避免一次性修改过大。

### 批次 1：低风险入口页面

- `auth`
- `dashboard`
- `ops/logs`
- `ops/alerts`

目标：验证模块入口、测试路径和 `App.tsx` 导入调整方式。

### 批次 2：平台与系统管理页面

- `platform/install`
- `platform/deployment`
- `platform/status`
- `platform/backup`
- `system/users`
- `system/roles`
- `system/directory`
- `system/identity-providers`

目标：整理管理类页面，并为身份提供商、备份恢复等后续继续拆分留出边界。

### 批次 3：资源与调度页面

- `nodes`
- `services`
- `tasks`
- `compute/pools`
- `compute/queues`
- `compute/quotas`
- `compute/scheduler`

目标：保持节点、服务、任务、算力池化相关页面与菜单结构一致。

### 批次 4：大页面专项整理

- `topology/ResourceTopologyPage.tsx`
- `system/identity-providers/IdentityProvidersPage.tsx`
- `platform/backup/BackupRestorePage.tsx`

目标：只在完成路径迁移后，再评估是否拆分页面私有组件。

## 7. 导入与命名规范

1. 页面组件继续使用 PascalCase，例如 `IdentityProvidersPage.tsx`。
2. 页面测试继续使用现有 kebab-case，例如 `identity-providers-page.test.cjs`。
3. 模块目录使用 kebab-case，例如 `identity-providers`、`backup-restore`。
4. 跨页面共享组件仍从 `frontend/src/components` 导入。
5. 页面模块之间不要互相导入私有组件；确需复用时先上移到 `components` 或 `utils`。
6. 不新增 `barrel` 级联导出，例如不新增 `pages/index.ts` 聚合全部页面，避免隐藏依赖。

## 8. 风险与约束

| 风险 | 处理方式 |
|---|---|
| 测试路径失效 | 每批迁移同步更新 `package.json`、页面测试和静态架构测试路径 |
| 路由导入失败 | 每批迁移后运行前端 typecheck |
| 大页面移动后冲突难处理 | 大页面最后迁移，先移动小页面验证方法 |
| 历史平铺路径被继续使用 | 增加或更新架构测试，阻止新页面继续落在 `pages` 根目录 |
| 一次性 diff 过大 | 分批迁移，每批只做文件移动和 import 更新 |

## 9. 验证方式

每批迁移后至少运行：

```powershell
npm run frontend:typecheck
```

涉及页面测试路径时运行对应测试，例如：

```powershell
node --test frontend/src/pages/system/identity-providers/identity-providers-page.test.cjs
```

批次完成后运行：

```powershell
npm test
```

如涉及构建产物或本地服务刷新，运行：

```powershell
npm run frontend:build
npm run dev:background
```

## 10. 后续新增页面规则

后续新增页面必须先判断所属业务域：

- 登录、回调：`pages/auth`
- 总览：`pages/dashboard`
- 节点接入、发现、详情：`pages/nodes`
- 服务部署、服务详情：`pages/services`
- 算力任务：`pages/tasks`
- 算力池、队列、额度、调度策略：`pages/compute/*`
- 资源拓扑：`pages/topology`
- 告警、日志、审计、运维总览：`pages/ops/*`
- 安装、部署、状态、备份恢复：`pages/platform/*`
- 用户、角色、目录、身份提供商：`pages/system/*`

如果一个页面无法归类，先更新本设计或 `docs/architecture/project-architecture-guidelines.md`，不要直接放回 `pages` 根目录。

## 11. 建议实施顺序

1. 新增或更新前端架构测试，允许当前历史文件存在，但禁止新增页面继续平铺。
2. 执行批次 1，并更新 `App.tsx`、`package.json` 测试路径。
3. 执行批次 2，优先处理管理类页面。
4. 执行批次 3，整理节点、服务、任务和算力域。
5. 执行批次 4，只移动大页面；是否拆分内部组件另开设计或小计划。
6. 更新 `docs/architecture/project-architecture-guidelines.md` 的前端结构规范，引用本设计。

## 12. 验收标准

1. `frontend/src/pages` 根目录不再新增页面文件。
2. 页面按业务域目录组织，菜单结构和目录结构基本一致。
3. `App.tsx` 从模块入口导入页面。
4. 页面测试与页面文件就近放置。
5. `npm run frontend:typecheck` 通过。
6. `npm test` 通过。
7. 页面功能、路由、权限、菜单行为保持不变。
