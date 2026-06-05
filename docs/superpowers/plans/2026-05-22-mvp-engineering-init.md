# WorkstationCFN MVP Engineering Init Implementation Plan

> Status note: this was an initial bootstrap plan from before the local Go toolchain was installed. The current accepted architecture uses a Go control plane and a Go single-binary Agent. The temporary Node-based Agent described below has been superseded by `cmd/workstation-agent`.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 把当前页面原型升级为可本地运行的真实 MVP：控制台、节点 Agent 接入、资源上报、服务模板部署、任务状态、基础日志和运维操作都能通过真实 API 使用。

**Architecture:** 当前机器没有 Go 工具链，因此本轮先用 Node.js 标准库实现控制面，用 SQLite CLI 做持久化数据库，用 `kubectl` 作为 k3s/Kubernetes 执行适配器。产品层仍按已确认的 Go/Gin + SQLite + sqlc/goose 数据模型组织迁移文件和接口，后续可替换实现语言而不改产品 API。

**Tech Stack:** Node.js 22、SQLite 3 CLI、原生 HTML/CSS/JavaScript、SSE、kubectl CLI、无外部 npm 依赖。

---

### Task 1: 真实行为测试

**Files:**
- Modify: `package.json`
- Create: `backend/mvp.test.js`

- [ ] **Step 1: Write failing tests**

覆盖持久化、管理员初始化、接入令牌、Agent 注册、心跳、指标、部署前检查、服务部署、任务、日志和生命周期操作。

- [ ] **Step 2: Run tests to verify RED**

Run: `npm test`
Expected: 现有内存 mock 无法通过持久化和 Agent API 测试。

### Task 2: SQLite 持久化控制面

**Files:**
- Replace: `backend/migrations/0001_init_schema.sql`
- Create: `backend/store.js`
- Create: `backend/templates.js`
- Modify: `backend/server.js`

- [ ] **Step 1: Implement migration runner**

启动时创建数据目录、执行 schema、写入内置服务模板。

- [ ] **Step 2: Implement auth/session storage**

管理员初始化、登录、token hash、会话持久化。

- [ ] **Step 3: Implement node storage**

节点列表/详情、标签、接入令牌、Agent 注册、心跳、指标、加速器和诊断。

- [ ] **Step 4: Implement service storage**

模板、服务实例、任务、事件、日志和列表聚合。

### Task 3: k3s/kubectl 执行适配器

**Files:**
- Create: `backend/deployer.js`
- Modify: `backend/server.js`

- [ ] **Step 1: Render Kubernetes manifests**

根据模板和用户参数生成 Namespace、Deployment、Service，隐藏 Kubernetes 细节。

- [ ] **Step 2: Execute via kubectl**

真实执行 `kubectl apply/delete/rollout restart/scale/logs`。本地无集群时记录失败任务和错误，不伪造成功。

- [ ] **Step 3: Support dry-run test adapter**

测试环境可用 `WORKSTATION_DRY_RUN=1` 验证成功链路。

### Task 4: Agent 最小实现

**Files:**
- Create: `agent/workstation-agent.js`
- Create: `scripts/install-agent.sh`
- Modify: `backend/server.js`

- [ ] **Step 1: Implement Node-based MVP agent**

支持 register、heartbeat、metrics、accelerators、diagnostics 上报。

- [ ] **Step 2: Serve install script**

控制台生成的 join command 可以获取安装脚本和 agent 文件。

### Task 5: 前端可用化

**Files:**
- Replace: `frontend/app.js`
- Modify: `frontend/styles.css`
- Modify: `frontend/index.html`

- [ ] **Step 1: Fix Chinese copy and routing**

实现首页、节点列表、节点详情、节点接入、服务列表、服务详情、服务部署向导、初始化/登录。

- [ ] **Step 2: Bind real API**

所有列表、详情、部署、启停删、日志、接入令牌、部署前检查均调用真实 API。

- [ ] **Step 3: Show real failure states**

部署失败、kubectl 不可用、节点离线、端口冲突、外部模型地址不通都要在界面可见。

### Task 6: Verification

**Files:**
- Modify: `README.md`

- [ ] **Step 1: Run tests**

Run: `npm test`
Expected: PASS.

- [ ] **Step 2: Start local server**

Run: `npm run dev`
Expected: `http://localhost:63382/` 可访问。

- [ ] **Step 3: Smoke test APIs**

验证 `/api/v1/dashboard/overview`、`/api/v1/nodes`、`/api/v1/services`、部署前检查和 Agent 注册链路。
