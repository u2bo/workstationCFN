---
artifact: technology-selection
version: "1.0"
created: 2026-05-22
status: accepted
---

# MVP 详细技术选型建议

## 1. 选型结论摘要

在已确认 “k3s + 产品控制台 + 轻量 Agent” 架构的前提下，MVP 推荐技术栈如下：

| 模块 | 推荐选型 | 备注 |
|---|---|---|
| 编排底座 | k3s | 内部运行时，不作为用户主要心智 |
| 控制面后端 | Go | 适合 Kubernetes API、Agent 通信、私有化部署 |
| 后端 Web 框架 | Gin 或 Fiber | 二选一即可，Gin 更稳妥 |
| Kubernetes 客户端 | client-go | Go 生态标准选择 |
| 数据库 | SQLite | MVP 简化部署，后续预留 PostgreSQL |
| 数据访问 | sqlc + goose/migrate | 已确认，优先产品化可维护性 |
| 前端框架 | React + TypeScript + Vite | 工程生态成熟 |
| UI 组件库 | Ant Design | 管理后台成熟，表格/表单能力强 |
| 前端请求状态 | TanStack Query | 适合服务状态、节点状态轮询和刷新 |
| 前端局部状态 | Zustand | 简洁，适合控制台轻状态 |
| 图表 | ECharts | 资源指标图表成熟 |
| 节点 Agent | Go 单二进制 | 便于分发、安装和长期运行 |
| Agent 采集 | gopsutil + nvidia-smi/NVML | MVP 先稳住 NVIDIA GPU |
| 服务部署 | Kubernetes API 渲染资源 | 不暴露 YAML 给普通用户 |
| 实时状态 | SSE 优先，WebSocket 后置 | SSE 更简单，足够支撑状态推送 |
| 日志查看 | Kubernetes Pod logs API | 产品层按服务实例聚合 |
| 鉴权 | 单管理员 session/JWT | MVP 不做复杂 RBAC |
| 安装 | Shell 脚本 + Docker/k3s 安装流程 | 后续再做离线包 |

## 2. 后端控制面

### 2.1 推荐：Go

选择 Go 作为控制面后端语言。

原因：

- 与 Kubernetes API 集成自然，client-go 是标准生态。
- 适合写长期运行的控制面服务。
- 部署为单二进制或容器镜像都比较简单。
- 与 Agent 同语言，便于复用协议、模型、校验逻辑和错误码。
- 对私有化部署友好，运行时依赖少。

不推荐 MVP 使用 Python 或 Node 作为主后端的原因：

- Python 对 AI 团队友好，但私有化部署和长期运行依赖管理更重。
- Node 做 Web API 很快，但系统管理、Agent 协议和 Kubernetes 控制逻辑不如 Go 统一。

### 2.2 Web 框架

推荐优先级：

1. Gin。
2. Fiber。

建议 MVP 选择 Gin。

理由：

- 成熟度高。
- 文档和生态稳定。
- 与中间件、鉴权、日志、参数校验结合方便。
- 团队招聘和维护成本低。

### 2.3 后端模块划分

建议第一版后端按领域拆分：

- auth：管理员初始化、登录、session/token。
- nodes：节点注册、节点状态、节点详情、标签。
- agents：Agent 心跳、指标上报、诊断上报、任务接口。
- templates：服务模板定义和参数 schema。
- services：服务实例、部署、启停、删除、状态映射。
- kube：Kubernetes API 封装。
- logs：服务日志查询与聚合。
- events：系统事件、错误摘要、状态变更。
- settings：系统基础设置。

## 3. 数据库与数据访问

### 3.1 MVP 推荐：SQLite

MVP 使用 SQLite。

原因：

- 主控节点单机部署，SQLite 足够。
- 无需额外数据库服务，安装链路短。
- 适合演示和小规模交付。
- 后续可迁移到 PostgreSQL。

### 3.2 数据访问方案

已确认使用 **sqlc + goose/migrate**。

前期曾比较两个可选项：

| 方案 | 优点 | 缺点 | 建议 |
|---|---|---|---|
| sqlc | SQL 可控、类型安全、迁移清晰 | 初期写 SQL 多一点 | 更适合长期稳态 |
| GORM | 上手快、CRUD 快 | 复杂查询和迁移容易失控 | 更适合快速原型 |

最终选择 sqlc + goose/migrate，原因是这个产品需要长期维护节点、服务、模板、任务和状态映射等核心数据模型，显式 SQL、类型安全和清晰迁移历史更适合产品化演进。

## 4. Kubernetes/k3s 集成

### 4.1 k3s 运行模型

MVP 采用：

- 主控节点：k3s server。
- 子节点：k3s agent。
- 产品后端：运行在主控节点，通过集群内 kubeconfig 或 service account 访问 Kubernetes API。
- 产品前端：由后端或独立静态服务提供。

### 4.2 Kubernetes 资源映射

产品服务模板建议映射为：

| 产品概念 | Kubernetes 资源 |
|---|---|
| 服务实例 | Deployment 或 StatefulSet |
| 访问入口 | Service |
| 配置 | ConfigMap |
| 密钥 | Secret |
| 模型目录/数据目录 | PVC 或 hostPath |
| 健康检查 | readinessProbe/livenessProbe |
| 节点选择 | nodeSelector / nodeAffinity |
| GPU 请求 | resource limits，例如 nvidia.com/gpu |

MVP 优先使用 Deployment。只有明显需要稳定存储身份的服务再考虑 StatefulSet。

### 4.3 模板渲染方式

推荐 MVP 自定义产品模板结构，不直接暴露 Helm。

模板内部可以采用：

- 产品自定义 JSON/YAML schema。
- 后端渲染为 Kubernetes resource objects。
- 后续再支持 Helm chart 导入或高级模板。

不建议 MVP 直接让用户编辑 Kubernetes YAML。

## 5. 节点 Agent

### 5.1 推荐：Go 单二进制

Agent 使用 Go 开发，发布为 Linux 单二进制。

职责：

- 节点注册辅助。
- 心跳。
- CPU、内存、磁盘、网络基础指标采集。
- NVIDIA GPU 信息采集。
- Docker/containerd/k3s runtime 状态检查。
- GPU runtime 和 device plugin 前置检查。
- NPU 试点采集。
- 安装诊断和错误翻译。

### 5.2 Agent 与主控通信

推荐 MVP 使用 Agent 主动上报。

通信方式：

- Agent -> 后端：HTTP 上报心跳、指标、诊断。
- Agent -> 后端：轮询任务或长轮询任务。
- 后端 -> 前端：SSE 推送节点和服务状态变化。

这样可以降低内网和多网段部署复杂度，避免要求主控主动访问每台子节点。

### 5.3 指标采集

MVP 建议：

- CPU/内存/磁盘：gopsutil。
- NVIDIA GPU：nvidia-smi 命令优先，后续可切换 NVML。
- 温度/显存/利用率：优先采集稳定字段。
- NPU：先按具体厂商 SDK 或命令行工具做插件式适配。

## 6. 前端控制台

### 6.1 推荐：React + TypeScript + Vite

原因：

- 管理后台生态成熟。
- 组件库选择多。
- TypeScript 有助于稳定 API 契约。
- Vite 开发体验好，构建简单。

### 6.2 UI 组件库

推荐 **Ant Design**。

理由：

- 表格、表单、步骤条、抽屉、Modal、Badge、Tag、Descriptions 等后台组件成熟。
- 适合节点列表、服务列表、部署向导、详情页等场景。
- 学习成本低。

备选：Arco Design。

Arco 视觉更轻，但管理后台生态和团队熟悉度通常不如 Ant Design 普遍。除非你更喜欢 Arco 的视觉风格，否则 MVP 建议选 Ant Design。

### 6.3 前端状态与数据请求

推荐：

- TanStack Query：服务端状态、列表刷新、详情刷新、操作后失效重拉。
- Zustand：登录态、全局 UI 偏好、轻量客户端状态。
- ECharts：资源趋势、GPU/CPU/内存图表。
- React Router：页面路由。

## 7. 实时状态与日志

### 7.1 实时状态

MVP 推荐 SSE。

原因：

- 比 WebSocket 简单。
- 足够支持节点状态、服务状态、任务进度事件推送。
- 浏览器支持成熟。
- 后端实现成本低。

WebSocket 可作为后续需要双向实时交互时的升级方案。

### 7.2 日志

服务日志来源：

- Kubernetes Pod logs API。

产品层处理：

- 以服务实例为入口。
- 聚合同一服务下的 Pod 日志。
- MVP 先展示最近 N 行。
- 后续再支持搜索、时间范围、下载和持久化。

## 8. 安装与交付

### 8.1 MVP 安装策略

建议 MVP 先支持在线安装，再规划离线包。

主控安装：

- 检查系统环境。
- 安装或检测 k3s server。
- 部署产品后端、前端、数据库。
- 初始化管理员账号。

子节点接入：

- 控制台生成加入命令。
- 安装 k3s agent。
- 安装产品 Agent。
- 检查 GPU/runtime 环境。
- 注册并上报状态。

### 8.2 离线包后置

离线包很重要，但不建议阻塞 MVP。

离线包需要包含：

- k3s 安装包。
- k3s airgap images。
- 产品镜像。
- 服务模板镜像。
- NVIDIA device plugin 镜像。
- OpenWebUI/Ollama/Embedding/Rerank 相关镜像。
- 安装脚本和校验脚本。

这部分建议作为 P1/P2 单独规划。

## 9. 鉴权与权限

MVP 推荐：

- 首次访问初始化管理员账号。
- 登录后使用 session 或 JWT。
- 单管理员模型。
- 后续再扩展只读角色。

暂不做：

- 多租户。
- 组织/项目空间。
- 精细 RBAC。
- 外部身份源。

## 10. 服务模板第一版建议

MVP 内置模板：

1. Ollama。
2. OpenWebUI。
3. Embedding 服务。
4. Rerank 服务。

建议暂不把 vLLM 放入 P0，原因是 vLLM 对 GPU、模型路径、显存、镜像版本和运行参数要求更高，适合作为 P1 专业模板。

模板字段建议：

- name。
- description。
- category。
- image。
- version。
- ports。
- env。
- volumes。
- resource_requirements。
- device_requirements。
- healthcheck。
- parameters_schema。
- default_values。

## 11. 推荐确认项

建议现在确认以下技术决策：

| 编号 | 决策项 | 推荐 |
|---|---|---|
| TD-001 | 后端语言 | Go |
| TD-002 | 后端 Web 框架 | Gin |
| TD-003 | 数据库 | SQLite |
| TD-004 | 数据访问 | sqlc + goose/migrate |
| TD-005 | 前端 | React + TypeScript + Vite |
| TD-006 | UI 组件库 | Ant Design |
| TD-007 | 前端请求状态 | TanStack Query |
| TD-008 | 前端图表 | ECharts |
| TD-009 | Agent | Go 单二进制 |
| TD-010 | Agent 通信 | HTTP 主动上报 + 任务轮询 |
| TD-011 | 页面实时状态 | SSE |
| TD-012 | Kubernetes 集成 | client-go |
| TD-013 | 服务模板 | 自定义模板 schema，渲染 Kubernetes 资源 |
| TD-014 | GPU 支持 | NVIDIA 优先，nvidia-smi 起步，后续 NVML |
| TD-015 | 安装策略 | 在线安装优先，离线包后置 |

## 12. 下一步

如果以上技术选型确认，下一步建议创建 ADR-002，固化 MVP 详细技术栈。

随后进入 MVP 页面定义：

- 首页总览。
- 节点列表。
- 节点详情。
- 节点接入。
- 服务列表。
- 服务详情。
- 服务部署向导。
