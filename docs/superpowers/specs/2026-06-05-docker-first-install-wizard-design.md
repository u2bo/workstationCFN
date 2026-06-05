# Docker 容器化首次安装引导与 Server 状态配置设计

日期：2026-06-05  
状态：已确认，待实现  
适用范围：WorkstationCFN MVP 控制面首次初始化、Docker 交付环境预检、初始化后 Server 状态配置查看与维护

## 1. 背景

当前系统已有极简初始化流程：

- 前端通过 `/api/v1/auth/bootstrap` 判断是否已初始化。
- 未初始化时进入 `#/setup`，仅完成管理员账号创建。
- 初始化完成后进入登录页。

这个流程能满足开发阶段使用，但对私有化 Docker/离线镜像交付不够友好。首次安装时，用户更需要知道：

- 当前容器化运行环境是否满足要求。
- `/data`、数据库、日志、报告目录是否可用。
- k3s、Agent 二进制、安装脚本、服务模板等组件是否完整。
- 端口、访问地址、镜像源、模型源等参数是否合理。
- admin 密码是否由用户首次设置。

本设计将首次初始化升级为安装引导，并在初始化后提供独立的 Server 状态配置页面。

## 2. 目标

1. 首次未初始化时进入安装引导，而不是直接显示登录或极简 setup。
2. 安装引导覆盖环境预检、存储配置、组件状态、admin 设置和最终确认。
3. Docker 容器化交付优先，第一版不做泛主机安装中心。
4. 初始化完成后，管理员可在独立页面查看 Server 状态、配置、组件状态和预检报告。
5. 允许管理员修改部分配置；需要重启/重新部署的配置保存为待生效状态。
6. k3s server 对本产品是必要能力，相关关键项只读且不可关闭。

## 3. 非目标

第一版不做：

- 泛主机裸机安装器。
- 在页面内直接执行复杂宿主机安装动作。
- 自动修改 Docker compose 文件并重启容器。
- 在线迁移数据库目录。
- k3s server 可选开关。
- 多节点控制面或 HA 初始化。
- 替代现有平台部署向导、节点接入向导和运维页面。

## 4. 方案选择

已确认采用方案：**首次安装向导 + 初始化后 Server 状态配置页**。

对比：

| 方案 | 说明 | 结论 |
|---|---|---|
| 增强现有 setup 页 | 在现有 setup 页增加预检和配置表单 | 页面拥挤，产品感弱 |
| 首次安装向导 + Server 状态配置页 | 未初始化时走安装向导，初始化后单独查看和维护 Server 状态 | 采用 |
| 完整安装中心 | 把首次安装、平台部署、Agent、k3s、离线包都合入一个中心 | 第一版过大，与现有功能重叠 |

## 5. 总体流程

首次未初始化时：

```text
访问控制台
  -> GET /api/v1/auth/bootstrap 返回 initialized=false
  -> 前端进入 #/install
  -> 安装向导完成预检、配置、admin 密码设置
  -> POST /api/v1/install/complete
  -> 系统标记 initialized=true
  -> 跳转 #/login
  -> 用户使用 admin 登录控制台
```

初始化完成后：

```text
管理员登录
  -> 平台管理 / Server 状态配置
  -> 查看当前 Server 状态、运行配置、组件状态、最近预检结果
  -> 修改允许编辑的配置
  -> 需要重启的配置保存为 pending
  -> 页面提示重启/重新部署后生效
```

状态：

| 状态 | 含义 |
|---|---|
| `uninitialized` | 未初始化，强制进入安装引导 |
| `installing` | 安装向导提交中，防止重复提交 |
| `initialized` | 已初始化，可登录 |
| `config_pending_restart` | 存在已保存但未生效配置 |

## 6. 首次安装向导页面

页面路由建议：`#/install`。  
现有 `#/setup` 可短期兼容，但新流程以安装向导为主。

页面采用 5 步横向 Stepper：

1. 安装环境预检
2. 存储与运行配置
3. 组件安装状态
4. admin 管理员设置
5. 确认并完成安装

### 6.1 安装环境预检

进入页面自动执行，也支持手动重新预检。

检查内容：

- 部署模式：Docker 容器化部署。
- Server 进程状态：版本、启动时间、监听地址、当前环境变量。
- 端口检查：容器内 `63382` 是否监听正常；对外访问地址是否可达。
- 目录检查：`/data`、`/app`、`/app/agents`、`/app/scripts`、`/app/assets` 是否存在。
- 权限检查：`/data` 是否可写，数据库文件是否可创建/打开。
- 磁盘检查：`/data` 可用空间。
- 组件资产检查：server、frontend、Agent 二进制、安装脚本、k3s 资产、服务模板是否存在。
- k3s 必要项检查：kubeconfig 路径、kubectl/k3s 可用性、API Server 连通性。

结果级别：

| 级别 | 含义 |
|---|---|
| `passed` | 通过，可继续 |
| `warning` | 可继续，但显示风险 |
| `blocked` | 阻塞，不能完成安装 |

阻塞示例：

- `/data` 不可写。
- 数据库不可创建或打开。
- k3s 必要项缺失或 API Server 不可达。
- 必需组件资产缺失。

### 6.2 存储与运行配置

展示默认初始化配置，管理员可修改允许修改的项。

本步骤的“可编辑”指首次初始化前可设置。初始化完成后，数据库实际路径、server 监听地址、静态资源目录等运行关键项在 Server 状态配置页只读展示，不支持在线迁移或立即修改。

可编辑：

- 平台访问地址：默认取当前 `window.location.origin`。
- 数据目录：默认 `/data`。
- 数据库路径：默认 `/data/workstation-cfn-go.db`。
- 预检报告目录：默认 `/data/install-evidence`。
- 日志目录：默认 `/data/logs`。
- 镜像仓库/镜像源：默认使用当前生产镜像配置。
- ModelScope / 国内模型源参数。
- 日志保留天数。
- 是否启用安装报告留存。

只读：

- k3s server 必须启用。
- kubeconfig 路径。
- 容器内静态资源目录。
- 当前 server 监听端口。
- 当前镜像版本 / 构建版本。
- 当前运行用户。

保存前校验：

- 路径格式。
- 目录是否存在或可创建。
- 目录是否可写。
- 端口格式。
- URL 格式。
- 磁盘空间。

### 6.3 组件安装状态

展示组件列表：

- 控制面 Server
- Web 静态资源
- SQLite 数据库
- Migration 状态
- Linux Agent 二进制
- Windows Agent 二进制
- Agent 安装/升级/卸载脚本
- k3s/kubectl
- 服务模板
- 任务模板
- 模型下载源配置

每项展示：

- 状态
- 版本/路径
- 是否必需
- 最近检查时间
- 失败原因

第一版该步骤只做透明展示，不在页面内执行复杂组件安装动作。

### 6.4 admin 管理员设置

字段：

- 用户名：默认 `admin`，第一版固定或只读。
- 显示名称：默认 `系统管理员`。
- 密码。
- 确认密码。
- 密码强度提示。
- 可选初始化备注。

后端负责：

- 创建 `admin` 用户。
- 关联超级管理员角色。
- 密码 hash。
- 初始化后不暴露明文密码。

### 6.5 确认并完成安装

展示最终摘要：

- 预检结果汇总。
- 生效配置。
- 只读配置。
- 组件状态。
- admin 用户名。
- 警告项。

点击“完成安装”后：

1. 后端再次执行关键阻塞项校验。
2. 写入安装配置。
3. 创建 admin。
4. 标记系统已初始化。
5. 记录初始化事件和安装报告。
6. 跳转到登录页。

不建议初始化后自动登录。显式跳转登录页更符合交付演示和安全预期。

## 7. Server 状态配置页面

页面建议放在：`平台管理 / Server 状态配置`。  
仅超级管理员或具备平台配置权限的用户可访问。

### 7.1 Server 运行状态

展示只读信息：

- Server 状态：运行中 / 异常。
- 版本号、构建时间、Git commit（如构建时注入）。
- 启动时间、运行时长。
- 当前监听地址。
- 当前访问地址。
- 当前运行模式：Docker 容器化。
- 当前运行用户。
- 数据库连接状态。
- 最近一次健康检查时间。

操作：

- 刷新状态。
- 重新执行预检。
- 下载预检报告。

### 7.2 当前配置

表单展示“当前生效值”和“待生效值”。

可编辑：

- 平台访问地址。
- 日志目录。
- 预检报告目录。
- 日志保留天数。
- 镜像仓库地址。
- 模型源配置。
- 安装报告留存开关。

只读：

- k3s server 必须启用。
- kubeconfig 路径。
- 数据库实际路径。
- 当前监听端口。
- 静态资源目录。
- 容器镜像版本。
- Agent 分发目录。

需要重启/重新部署才生效的字段，保存后进入 `pending_restart` 状态。页面顶部展示：

```text
存在待生效配置，请重启控制面容器后生效。
```

建议命令：

```bash
docker compose -f docker-compose.production.yml restart workstation-cfn
```

### 7.3 组件状态

组件表格字段：

- 组件名称
- 类型
- 当前状态
- 版本/路径
- 是否必需
- 最近检查时间
- 异常原因
- 操作

第一版操作：

- 查看详情
- 复制路径
- 重新检查

### 7.4 安装与预检报告

展示：

- 首次安装时间。
- 初始化人：admin。
- 最近预检时间。
- 预检结果：通过 / 警告 / 阻塞。
- 报告路径。
- 下载报告。
- 查看详情。

后续可扩展为交付验收证据链。

### 7.5 安全与初始化信息

展示：

- 初始化状态。
- admin 是否存在。
- 默认角色是否完整。
- JWT/refresh 配置是否完整，但不展示密钥明文。
- 是否存在安全风险，例如默认密码未修改、refresh token TTL 异常。

该页面不做 admin 密码修改。密码修改仍归用户管理或安全设置，避免职责混乱。

## 8. 后端 API

未登录可访问，仅限未初始化阶段：

```text
GET  /api/v1/install/state
GET  /api/v1/install/preflight
POST /api/v1/install/validate-config
POST /api/v1/install/complete
```

登录后管理员访问：

```text
GET   /api/v1/platform/server-status
GET   /api/v1/platform/server-config
PATCH /api/v1/platform/server-config
POST  /api/v1/platform/server-preflight
GET   /api/v1/platform/server-preflight/reports
GET   /api/v1/platform/server-components
```

说明：

- `install/state` 返回初始化状态、当前步骤建议、是否允许继续。
- `install/preflight` 执行 Docker 容器内预检。
- `install/validate-config` 校验配置，不落库。
- `install/complete` 最终提交配置并创建 admin。
- `platform/server-status` 面向已登录控制台展示运行态。
- `platform/server-config` 展示当前配置和待生效配置。
- `platform/server-preflight` 手动重新预检并保存报告。
- `platform/server-components` 展示组件状态。

## 9. 数据模型

新增 3 类表。

### 9.1 `platform_installation`

记录系统初始化状态：

```text
id
status
initialized_at
initialized_by
install_mode
admin_user_id
last_preflight_status
last_preflight_at
created_at
updated_at
```

字段约束：

- `status`：`uninitialized` / `initialized`
- `install_mode`：第一版固定为 `docker`
- `last_preflight_status`：`passed` / `warning` / `blocked`

### 9.2 `platform_server_config`

记录配置项，支持当前值和待生效值：

```text
key
value
pending_value
value_type
scope
editable
requires_restart
description
updated_at
updated_by
```

字段约束：

- `value_type`：`string` / `number` / `boolean` / `json`
- `scope`：`runtime` / `storage` / `source` / `logging` / `security`

### 9.3 `platform_preflight_reports`

记录预检报告：

```text
id
trigger
status
summary
checks_json
config_snapshot_json
created_at
created_by
```

字段约束：

- `trigger`：`install_wizard` / `manual` / `startup`
- `status`：`passed` / `warning` / `blocked`

组件状态第一版不单独建表，运行时检查后返回；如需历史留存，写入报告 JSON。

## 10. 配置项

第一版内置：

```text
public_base_url
data_dir
database_path
logs_dir
preflight_report_dir
image_registry
model_source
log_retention_days
install_report_retention_enabled
k3s_required
kubeconfig_path
static_public_dir
server_listen_addr
agent_distribution_dir
```

分类：

| 配置 | 行为 |
|---|---|
| `public_base_url` | 可编辑，立即生效 |
| `log_retention_days` | 可编辑，立即生效 |
| `install_report_retention_enabled` | 可编辑，立即生效 |
| `logs_dir` | 可编辑，需重启 |
| `preflight_report_dir` | 可编辑，需重启 |
| `image_registry` | 可编辑，需重启或重新部署相关组件 |
| `model_source` | 可编辑，需重启或重新部署相关组件 |
| `k3s_required` | 只读，固定 true |
| `kubeconfig_path` | 只读 |
| `static_public_dir` | 只读 |
| `server_listen_addr` | 只读 |
| `database_path` | 只读 |
| `agent_distribution_dir` | 只读 |

说明：`database_path` 在首次初始化前可由安装引导设置；初始化完成后只读。后续若要迁移数据库目录，应通过独立维护流程完成，不在本功能第一版内处理。

## 11. 与现有 bootstrap 的关系

现有 `/api/v1/auth/bootstrap` 继续保留，避免前端和测试大改：

- 未初始化时返回 `initialized=false`。
- 前端从 `#/setup` 改为 `#/install`。
- 旧 `POST /api/v1/auth/bootstrap` 可短期兼容，但内部委托到新的 install complete 逻辑，或者后续废弃。
- admin 创建仍通过 `internal/server/iam` 完成。
- install 模块只做编排，不持有认证规则。

## 12. 前端交互

### 12.1 App 入口

```text
App.tsx
  bootstrap initialized=false
    -> #/install
  bootstrap initialized=true && 未登录
    -> #/login
  已登录
    -> 正常控制台
```

### 12.2 安装向导交互

- 进入 `#/install` 自动拉取 `install/state` 并执行一次 `install/preflight`。
- 每一步底部固定按钮：上一步、下一步、重新预检、完成安装。
- 有阻塞项时不能最终提交。
- 配置修改后进行本地校验。
- 点击下一步前调用后端 `validate-config`。
- admin 密码通过必填、确认一致、最低复杂度校验。
- 完成安装时后端二次校验关键阻塞项。
- 成功后跳转 `#/login`。

### 12.3 Server 状态配置页交互

- 菜单放在 `平台管理 / Server 状态配置`。
- 顶部展示状态卡：Server、k3s、配置待生效、最近预检。
- 配置区展示“当前值 / 待生效值 / 是否可编辑 / 是否需重启”。
- 保存配置后：
  - 立即生效项直接更新。
  - 需重启项写入 `pending_value`。
  - 页面顶部出现待生效提示和建议重启命令。
- 组件状态支持“重新检查”，不做复杂安装动作。
- 预检报告支持查看详情和下载。

## 13. 错误处理

| 场景 | 处理 |
|---|---|
| 预检接口失败 | 显示“预检执行失败”，保留重试按钮 |
| 初始化重复提交 | 后端返回 `ALREADY_INITIALIZED`，前端刷新 bootstrap 并跳登录页 |
| 配置校验失败 | 按字段展示错误 |
| 必需组件缺失 | 阻塞安装 |
| 可选组件异常 | 警告但允许继续 |
| k3s 不可用 | 阻塞安装 |
| 保存配置失败 | 不更新前端状态，展示后端错误 |
| 存在待生效配置 | 页面顶部提示，不阻塞普通使用 |

## 14. 架构落点

后端：

- 安装/预检/Server 配置能力放在 `internal/server/platform`。
- IAM 继续负责 admin 用户、密码 hash、角色权限和 session/token。
- `cmd/workstation-server` 只补 route binding 和薄 adapter。
- 数据库通过 migration + sqlc query 落地，不手写分散 SQL 到 `cmd`。

前端：

- 新增 `InstallWizardPage`。
- 新增或扩展 `PlatformServerStatusPage`。
- API client 新增 install 和 platform server config 相关方法。
- 类型定义放在 `frontend/src/types.ts` 或按现有模式拆分。

## 15. 测试验收

后端测试：

- 未初始化状态返回 install state。
- Docker 预检结果能区分通过、警告、阻塞。
- 配置校验覆盖 URL、目录、端口、只读项、需重启项。
- `install/complete` 能创建 admin、写入配置、标记 initialized。
- 已初始化后重复 complete 被拒绝。
- Server 状态配置 API 需要认证和权限。

前端测试：

- 未初始化时从任意路由跳到 `#/install`。
- 安装向导阻塞项存在时不能完成安装。
- admin 密码校验错误可见。
- 完成安装后跳转登录页。
- Server 状态配置页展示当前值和待生效值。
- 只读字段不能编辑。
- 保存需重启配置后展示待生效提示。

验收标准：

- 首次 Docker 部署后，用户不再直接看到登录页，而是看到安装引导。
- 预检能明确告诉用户为什么不能继续。
- admin 密码由用户首次设置，不使用默认密码。
- 初始化完成后，admin 可以登录控制台。
- 管理员能在单独页面看到 Server 状态、配置、组件和预检报告。
- 需重启配置不会假装立即生效。

## 16. 交付注意事项

- 生产 Docker 镜像需要继续包含 `docs`、`scripts`、`assets`、`services`、Agent 二进制。
- 预检以容器内真实可见环境为准，不承诺直接检查宿主机所有状态。
- 宿主机层信息后续可通过安装脚本报告挂载/上传到平台展示。
- k3s 必要性需要在页面中明确说明，避免用户误认为可关闭。
- 对密钥、JWT secret、refresh token 等敏感信息只展示配置完整性，不展示明文。
