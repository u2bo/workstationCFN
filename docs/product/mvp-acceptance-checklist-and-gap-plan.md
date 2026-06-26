# WorkstationCFN MVP 验收清单与缺口修复计划

更新时间：2026-06-08
工作区：`D:\opc\WorkstationCFN`

## 0. 当前验收结论

当前版本已经达到“演示 MVP 可验收、现场试点待验证”的状态。

| 验收层级 | 当前结论 | 判定说明 |
|---|---|---|
| 本地工程验收 | 通过 | Go 后端、Go Agent、React 前端、BGE 服务源码、发布包脚本均可构建或测试 |
| 演示 MVP | Go | 可演示控制台、节点接入命令、资源状态、服务模板部署、服务详情、日志、事件和异常链路 |
| 现场试点 MVP | Conditional No-Go | 还缺真实 1 主控 + 3 子节点、GPU/NPU runtime、真实服务部署和严格证据包 |
| 产品化 MVP | No-Go | 仍需试点稳定性、离线交付、升级回滚、告警和售后流程沉淀 |

一句话判断：当前版本已经可以进入现场验收；现场验收通过前，不应对外宣称“小规模试点 MVP 已通过”。

## 1. 本地工程验证记录

本次文档更新前已完成以下本地验证：

```text
npm test
npm run go:test
npm run frontend:build
npm run services:check
npm run agent:build
```

当前结果：

| 命令 | 结果 |
|---|---|
| `npm test` | 通过，99/99 |
| `npm run go:test` | 通过，Go control plane 与 Go Agent 测试通过 |
| `npm run frontend:build` | 通过，React + TypeScript + Vite 构建成功 |
| `npm run services:check` | 通过，BGE Embedding/Rerank Python 源码语法检查通过 |
| `npm run agent:build` | 通过，Linux/Windows amd64 Agent 二进制生成到 `.cache/agents` |

现场验收前建议再执行：

```powershell
npm test
npm run go:test
npm run frontend:build
npm run services:check
npm run agent:build
npm run release:package
```

## 2. MVP 范围基线

MVP 一句话目标：面向 AI 工作站、一体机和边缘盒子的轻量私有化 AI 部署与纳管平台。

MVP 核心承诺：用 1 台主节点 + 3 到 10 台 GPU/NPU/CPU 子节点，在可视化界面中完成设备接入、资源查看、推理服务部署与基础运维。

当前支持矩阵：

| 类别 | MVP 口径 | 当前状态 |
|---|---|---|
| 控制面 | Go 后端 + React 控制台 + SQLite | 已实现 |
| 数据访问 | sqlc + goose/migrate 兼容迁移 | 已实现 |
| 算力池化 | 算力池、队列、额度、准入规则和异构资源映射 | 已实现，待现场验证 |
| 编排底座 | k3s 轻量 Kubernetes | 已实现基础集成，待现场验证 |
| 节点 Agent | Go 单二进制 Agent | 已实现 |
| 节点系统 | Linux 优先，Windows 基础接入 | 已实现基础能力 |
| 加速器 | NVIDIA GPU 优先，AMD ROCm GPU 独立 Phase 支持，Huawei Ascend NPU 试点 | NVIDIA/Ascend 已实现采集/预检路径；AMD 已补 Agent 采集、PCIe/NUMA 拓扑链路、资源映射、预检脚本和 P0 证据门禁，待真实 ROCm worker 验证 |
| 服务模板 | Ollama、OpenWebUI、BGE-M3 Embedding、BGE Reranker v2 M3 | 已实现 |
| 网络 | 同局域网或可互通网络 | 待现场验证 |
| 权限 | 单管理员/简单 session | 已实现 |

## 3. 已实现功能清单

### 3.1 控制台与主节点

| 验收项 | 验收标准 | 状态 | 证据/说明 |
|---|---|---|---|
| Web 控制台 | 浏览器可访问主要页面 | 已实现 | React + TypeScript + Vite + Ant Design 已构建 |
| 首次安装向导 | 未初始化系统自动进入安装向导 | 已实现 | `#/install` 页面展示环境预检、存储配置、组件状态、管理员密码设置和确认步骤 |
| 阻塞预检保护 | 预检存在 blocked 项时不能完成安装 | 已实现 | 安装向导根据 `/api/v1/install/preflight` 禁用完成按钮 |
| 初始化管理员 | 首次启动可创建管理员 | 已实现 | 安装向导设置 admin 密码，完成后使用 admin 登录系统 |
| 登录/登出 | 管理员可登录、登出，session 可失效 | 已实现 | API 和 UI 均已覆盖 |
| 首页总览 | 展示节点、服务、任务、异常摘要 | 已实现 | Dashboard API 与 UI 已实现 |
| 节点列表 | 展示状态、系统、IP、CPU、内存、心跳 | 已实现 | API/UI 已实现 |
| 节点详情 | 展示资源、加速器、诊断、标签、承载服务 | 已实现 | API/UI 已实现 |
| 服务列表 | 展示服务状态、模板、节点、镜像、健康状态 | 已实现 | API/UI 已实现 |
| 服务详情 | 展示运行状态、资源、参数、日志、事件 | 已实现 | API/UI 已实现 |
| 告警中心 | 展示统一告警、筛选、确认、恢复和详情 | 已实现 | `#/alerts` 页面与 `/api/v1/alerts*` API 已实现 |
| 日志中心 | 展示统一日志检索、摘要、筛选和分页 | 已实现 | `#/logs` 页面与 `/api/v1/logs*` API 已实现 |
| 运维工作台 | 汇总待处理告警、异常节点/服务、失败任务和关键日志 | 已实现 | `#/ops` 页面与 `/api/v1/ops/workbench` API 已实现 |
| 深度发现增强 | 展示扫描任务历史、识别证据、置信度、管理协议、开放端口 | 已实现 | `#/nodes/discovery` 页面已增强，后端新增 discovery jobs/detail API |
| 服务状态配置 | 管理员可查看控制台运行状态、组件、配置和预检报告 | 已实现 | `#/platform/server` 页面与 `/api/v1/platform/server-*` API 已实现 |
| 待重启配置提示 | 修改需重启配置时展示 pending 状态 | 已实现 | `platform_server_config.pending_value` 与页面“待重启生效”提示已实现 |
| 发布包 | 包含 server、agent、frontend、scripts、services、docs、migrations | 已实现 | `npm run release:package` 生成发布包 |

### 3.2 子节点纳管

| 验收项 | 验收标准 | 状态 | 证据/说明 |
|---|---|---|---|
| Linux 接入命令 | 生成 `curl + bash` 接入命令 | 已实现 | 携带 server、token、node type、k3s 参数 |
| Windows 接入命令 | 生成 PowerShell 接入命令 | 已实现 | 下载并执行 `install-agent.ps1`，由脚本完成预检、注册和 Windows Service 安装 |
| 节点类型选择 | 支持 GPU/NPU/CPU | 已实现 | UI 和 API 均支持 |
| Agent 注册 | token 注册节点并保存配置 | 已实现 | Go 测试覆盖 |
| 心跳保活 | 后端可判断在线/离线 | 已实现 | Go 测试覆盖 |
| CPU/内存/磁盘 | 节点详情展示基础资源 | 已实现 | Agent/API/UI 已实现 |
| NVIDIA GPU 采集 | 型号、显存、利用率、温度、驱动 | 待现场验证 | 依赖真实 `nvidia-smi` |
| AMD GPU 采集 | 型号、显存、利用率、温度、功耗、功耗上限、风扇、驱动/ROCm runtime、PCIe bus、`amd.com/gpu` 映射 | 待现场验证 | Linux 优先，依赖真实 `amd-smi` 或 `rocm-smi`；Windows 仅基础采集展示 |
| AMD/NVIDIA 拓扑链路 | GPU `pci_bus_id` 可参与 PCIe/NUMA 解析，生成 GPU/NIC 同 NUMA 链路 | 已实现，待现场验证 | 复用统一 `Accelerators()` + `buildTopologyDeviceLinks`；不包含 NVLink 或厂商专用拓扑矩阵 |
| NPU 采集 | 至少支持一类 NPU 指标 | 待现场验证 | Huawei Ascend 路径已准备 |
| Docker/runtime 诊断 | Docker、kubectl、nvidia-smi/amd-smi/rocm-smi/npu-smi 状态可见 | 已实现基础能力 | AMD 可通过 `GPU_VENDOR=amd scripts/gpu-runtime-preflight.sh` 或 `scripts/amd-gpu-runtime-preflight.sh` 预检 |
| 节点标签 | 可编辑和保存标签 | 已实现 | API/UI 已实现 |

### 3.3 推理服务部署

| 验收项 | 验收标准 | 状态 | 证据/说明 |
|---|---|---|---|
| 模板库 | 内置 3 到 5 个模板 | 已实现 | Ollama、OpenWebUI、Embedding、Rerank |
| BGE 默认模型 | Embedding 使用 BGE-M3，Rerank 使用 BGE Reranker v2 M3 | 已实现 | 服务源码和测试覆盖 |
| 部署向导 | 选择模板、节点和参数 | 已实现 | React 页面已实现 |
| 参数填写 | 名称、镜像、端口、卷、设备类型、模型名等 | 已实现 | 后端 schema 驱动渲染 |
| 部署前检查 | 校验模板、节点、端口、k3s、OpenWebUI 依赖或外部地址 | 已实现 | API/UI 已实现 |
| OpenWebUI 内置 Ollama | 默认连接平台内 Ollama | 已实现，待现场验证 | 注入 k3s Service DNS |
| OpenWebUI 外部地址 | 允许填写外部模型服务地址并连通检查 | 已实现 | API/UI 已实现 |
| k3s manifest | Deployment/Service/nodeSelector/env/volume/NodePort | 已实现 | Go 测试覆盖 |
| GPU resource | GPU 任务/服务按算力池资源映射声明 `nvidia.com/gpu` 或 `amd.com/gpu` | 已实现，待现场验证 | 真实调度依赖 NVIDIA/AMD device plugin 暴露对应 runtime resource |
| kubectl apply | apply 后等待 rollout | 已实现，待现场验证 | 真实集群链路待跑通 |
| 生命周期操作 | 启动、停止、重启、删除 | 已实现 | API/UI 已实现 |
| 服务日志 | 查看最近日志和错误 | 已实现 | 数据库日志与 kubectl logs 路径已实现 |
| 健康检查 | 服务健康状态可见 | 已实现 | health loop 已实现 |

### 3.4 算力池化与调度治理

| 验收项 | 验收标准 | 状态 | 证据/说明 |
|---|---|---|---|
| 算力池管理 | 管理员可创建、编辑、删除算力池 | 已实现 | `#/compute-pools` 页面和 `/api/v1/compute-pools*` API 已覆盖 |
| 准入规则配置 | 管理员可配置是否可调度、维护窗口、允许任务类型和默认队列 | 已实现 | 前端表单、后端持久化和 Go 测试覆盖 |
| 维护窗口硬拦截 | 维护窗口内任务和服务提交被后端阻断 | 已实现 | 返回 `POOL_IN_MAINTENANCE`，任务/服务路径共用准入判断 |
| 任务类型硬拦截 | 不允许的任务类型不能绕过前端提交 | 已实现 | 返回 `TASK_TYPE_NOT_ALLOWED` |
| 默认队列生效 | 算力池配置默认队列后，任务提交自动关联；队列不可用时阻断 | 已实现 | 返回 `DEFAULT_QUEUE_UNAVAILABLE` |
| 统一资源模型 | 算力池详情展示 CPU、内存、磁盘、GPU/NPU、runtime resource 汇总 | 已实现 | `resource_model` 由节点、指标、加速器和预留数据聚合，不单独落库 |
| 异构资源映射 | 支持配置 GPU runtime resource name 等资源映射 | 已实现 | 默认支持 `nvidia.com/gpu`，AMD ROCm 支持 `amd.com/gpu`，后续可扩展 NPU resource name |
| 拓扑状态展示 | 资源拓扑按算力池准入状态显示颜色和原因 | 已实现 | `#/topology` 默认拓扑图展示池、节点、服务、任务关系 |

## 4. 现场验收 Go/No-Go 门禁

现场试点 MVP 必须全部满足以下条件，才可判定为 Go：

1. 主节点在干净 Ubuntu 22.04 环境 30 分钟内安装完成。
2. 至少 3 台子节点在 10 分钟内完成 Agent 注册和 k3s worker 加入。
3. `kubectl get nodes -o wide` 可看到 1 台 Ready 主节点，且带 `control-plane` 或 `master` 角色。
4. `kubectl get nodes -o wide` 可看到至少 3 台 Ready 子节点。
5. 至少 1 台 NVIDIA 或 AMD GPU Linux 子节点展示 GPU 型号、显存、利用率、温度和驱动版本；AMD 节点还应展示 ROCm runtime 与 `amd.com/gpu` 映射。
6. `scripts/gpu-runtime-preflight.sh` 输出 0 failure，并归档为 `gpu-runtime-preflight.txt`；AMD 场景使用 `GPU_VENDOR=amd EXPECTED_GPU_NODES=1 bash scripts/gpu-runtime-preflight.sh`。
7. 如本次包含 NPU，`scripts/npu-runtime-preflight.sh` 输出 0 failure，并归档为 `npu-runtime-preflight.txt`。
8. Ollama 在 GPU 节点真实部署成功，Deployment rollout 成功，Service 暴露 11434，`/api/tags` 和一次 `/api/generate` 可用。
9. OpenWebUI 默认连接平台内 Ollama，Deployment rollout 成功，Service 暴露 HTTP 端口，并完成一次模型调用。
10. Embedding 或 Rerank 至少一个 BGE 服务真实部署成功，并返回有效模型响应。
11. 节点离线、部署失败、服务健康失败三类异常可在首页和详情页看到。
12. UI 截图、API 输出、kubectl 输出、安装报告、Agent 报告、故障演练报告、排障包全部归档。
13. `npm run p0:verify -- <evidence-dir> --strict-site ...` 返回 exit 0。
14. `p0-acceptance-report.md` 或外部签核报告明确写入 `Go`，且签核人和日期为真实值。

在以上门禁全部通过前，当前版本只能标记为“演示 MVP Go / 现场试点 MVP Conditional No-Go”。

## 5. 现场验收前准备

### 5.1 机器与网络

| 准备项 | 要求 |
|---|---|
| 主节点 | Ubuntu 22.04，建议 8C/16G/200G 以上，可访问子节点 |
| 子节点 | 至少 3 台 Linux/Windows 节点，建议至少 1 台 NVIDIA 或 AMD GPU Linux 节点 |
| GPU 节点 | NVIDIA 驱动或 AMD ROCm、container runtime、对应 device plugin 条件可安装或已安装 |
| NPU 节点 | 如验 NPU，准备 Huawei Ascend 或指定 NPU 环境 |
| 网络 | 主节点与子节点互通，63382、6443、服务 NodePort 可访问 |
| 镜像 | Ollama、OpenWebUI、BGE 镜像可拉取，或已准备内网 registry |
| 模型 | 至少准备一个可快速拉起的 LLM 模型和 BGE 模型 |

### 5.2 验收资料

| 文件/目录 | 用途 |
|---|---|
| `exports/workstation-cfn-0.1.0` | 发布包目录 |
| `docs/operations/pilot-deployment-guide.md` | 现场部署手册 |
| `docs/operations/p0-acceptance-report-template.md` | 验收报告模板 |
| `scripts/p0-site-preflight.sh` | Linux 现场预检 |
| `scripts/p0-windows-preflight.ps1` | Windows 预检 |
| `scripts/p0-field-runner.sh` | 现场验收执行器 |
| `scripts/collect-p0-evidence.sh` | 证据采集脚本 |
| `scripts/p0-failure-drill.sh` | 异常演练脚本 |
| `scripts/collect-troubleshooting-bundle.sh` | 排障证据包脚本 |
| `scripts/verify-p0-evidence.cjs` | P0 证据门禁 |

## 6. 现场验收执行顺序

建议按以下顺序执行：

1. 准备 1 台 Ubuntu 22.04 主节点和至少 3 台子节点，其中至少 1 台为 NVIDIA 或 AMD GPU Linux 节点。
2. 主节点执行 control-plane 预检。
3. GPU 节点执行 gpu 预检。
4. 如包含 NPU，NPU 节点执行 npu 预检。
5. 主节点执行 `sudo bash scripts/install-control-plane.sh`。
6. 浏览器打开控制台，进入 `#/install` 安装向导，完成预检、配置确认和 admin 密码设置。
7. 使用 admin 登录控制台，并在“平台管理 / 服务状态配置”确认运行状态、组件状态和预检报告。
8. 在控制台生成 Linux/Windows 节点接入命令。
9. 接入 3 台子节点，确认 Agent 在线和 k3s Ready。
10. 执行 GPU runtime 预检并修复所有 failure。
11. 部署 Ollama，并完成 `/api/tags` 和 `/api/generate` 调用。
12. 部署 OpenWebUI，默认连接平台内 Ollama，并完成一次模型调用。
13. 部署 BGE-M3 Embedding 或 BGE Reranker v2 M3，并完成一次 API 调用。
14. 执行异常演练，覆盖节点离线、部署失败、服务健康失败。
15. 采集排障证据包。
16. 填写并签核 P0 验收报告。
17. 执行 strict-site 证据门禁，确认 exit 0。

## 7. 推荐现场命令

### 7.1 主节点预检

```bash
PREFLIGHT_ROLE=control-plane bash scripts/p0-site-preflight.sh
```

### 7.2 GPU 节点预检

```bash
PREFLIGHT_ROLE=gpu MASTER_URL=http://<control-plane-ip>:63382 bash scripts/p0-site-preflight.sh
EXPECTED_GPU_NODES=1 bash scripts/gpu-runtime-preflight.sh

# AMD ROCm GPU 场景
GPU_VENDOR=amd EXPECTED_GPU_NODES=1 bash scripts/gpu-runtime-preflight.sh
```

### 7.3 NPU 节点预检

```bash
PREFLIGHT_ROLE=npu MASTER_URL=http://<control-plane-ip>:63382 bash scripts/p0-site-preflight.sh
EXPECTED_NPU_NODES=1 bash scripts/npu-runtime-preflight.sh
```

### 7.4 Windows 预检

```powershell
powershell -ExecutionPolicy Bypass -File scripts\p0-windows-preflight.ps1 -Role control-plane
powershell -ExecutionPolicy Bypass -File scripts\p0-windows-preflight.ps1 -Role agent -ControlPlaneUrl http://<control-plane-ip>:63382
```

### 7.5 现场执行器

推荐优先使用现场执行器串联预检、证据采集、异常演练、排障包和最终门禁：

```bash
STRICT_SITE=1 \
EXPECTED_NODES=4 \
EXPECTED_GPU_NODES=1 \
EXPECTED_NPU_NODES=0 \
WORKSTATION_URL=http://<control-plane-ip>:63382 \
WORKSTATION_TOKEN=<admin-token> \
INSTALL_EVIDENCE_DIR=/var/lib/workstation-cfn/install-evidence \
AGENT_INSTALL_EVIDENCE_DIRS=/path/to/agent-gpu-01,/path/to/agent-cpu-01,/path/to/agent-cpu-02 \
P0_ACCEPTANCE_REPORT_FILE=/path/to/signed-p0-acceptance-report.md \
bash scripts/p0-field-runner.sh
```

### 7.6 单独执行最终门禁

```bash
npm run p0:verify -- exports/p0-evidence-<timestamp> \
  --gpu-vendor nvidia \
  --strict-site \
  --failure-drill-dir exports/p0-failure-drill-<timestamp> \
  --preflight-dir exports/preflight-control-plane-<timestamp> \
  --preflight-dir exports/preflight-gpu-<timestamp> \
  --troubleshooting-dir exports/troubleshooting-bundle-<timestamp> \
  --install-evidence-dir /var/lib/workstation-cfn/install-evidence \
  --acceptance-report-file exports/signed-p0-acceptance-report.md \
  --agent-install-evidence-dir exports/agent-install-evidence-gpu-01 \
  --agent-install-evidence-dir exports/agent-install-evidence-cpu-01 \
  --agent-install-evidence-dir exports/agent-install-evidence-cpu-02 \
  --gap-report exports/p0-evidence-gap-report.md

# AMD ROCm GPU 场景将 --gpu-vendor nvidia 替换为：
# --gpu-vendor amd
```

如现场包含 Windows 预检，再追加：

```bash
--windows-preflight-dir exports/p0-windows-preflight-<timestamp>
```

如现场包含 NPU，再追加：

```bash
--npu-runtime-preflight-file exports/p0-evidence-<timestamp>/npu-runtime-preflight.txt
```

## 8. 证据包清单

最终证据包至少应包含：

| 证据 | 文件建议 | 必须性 |
|---|---|---|
| 主控健康 | `healthz.json` | 必须 |
| k3s 节点 | `kubectl-nodes-wide.txt` | 必须 |
| Pod 状态 | `kubectl-pods-workstation-system.txt` | 必须 |
| 控制台总览 API | `api-dashboard-overview.json` | 必须 |
| 节点 API | `api-nodes.json` | 必须 |
| 服务 API | `api-services.json` | 必须 |
| 主节点安装报告 | `install-report.md` | 必须 |
| 3 台子节点 Agent 安装报告 | `agent-install-evidence-*` | 必须 |
| GPU runtime 预检 | `gpu-runtime-preflight.txt` | GPU 场景必须 |
| NPU runtime 预检 | `npu-runtime-preflight.txt` | NPU 场景必须 |
| Ollama rollout | `ollama-rollout.txt` | 必须 |
| Ollama service | `ollama-service.txt` | 必须 |
| Ollama 调用 | `ollama-tags.json`、`ollama-generate.json` | 必须 |
| OpenWebUI rollout | `openwebui-rollout.txt` | 必须 |
| OpenWebUI service | `openwebui-service.txt` | 必须 |
| OpenWebUI 模型调用 | `openwebui-model-call.txt` | 必须 |
| OpenWebUI Ollama 环境 | `openwebui-ollama-env.txt` | 必须 |
| BGE rollout/service | `bge-rollout.txt`、`bge-service.txt` | 必须 |
| Embedding 响应 | `embedding-health.txt`、`embedding-response.json` | Embedding 场景必须 |
| Rerank 响应 | `rerank-health.txt`、`rerank-response.json` | Rerank 场景必须 |
| 服务资源占用 | `service-resource-usage.txt` | 必须 |
| 异常演练报告 | `failure-drill-report.md` | 必须 |
| 节点离线证据 | `node-offline-evidence.txt` | 必须 |
| 排障包报告 | `troubleshooting-report.md` | 必须 |
| UI 首页截图 | `ui-dashboard-overview.png` | 必须 |
| UI 节点截图 | `ui-nodes-list.png` | 必须 |
| UI 服务截图 | `ui-services-list.png` | 必须 |
| UI 异常演练截图 | `ui-failure-drill.png` | 必须 |
| 签核验收报告 | `signed-p0-acceptance-report.md` | 必须 |
| gap report | `p0-evidence-gap-report.md` | 建议 |

注意：UI 截图必须是真实 PNG/JPEG 图片文件，不能用文本文件占位。

## 9. 现场验收检查表

### 9.1 控制面检查

| 编号 | 检查项 | 通过标准 | 结果 |
|---|---|---|---|
| CP-01 | 主节点安装 | 30 分钟内完成，`/healthz` 200 | 待验收 |
| CP-02 | 控制台访问 | 浏览器可打开登录页和首页 | 待验收 |
| CP-03 | 首次安装向导 | 未初始化时进入 `#/install`，预检、配置、组件、admin 密码和确认步骤可用 | 待验收 |
| CP-04 | 阻塞预检保护 | 制造 blocked 预检项时不能完成安装 | 待验收 |
| CP-05 | 管理员登录 | 完成安装后可使用设置的 admin 密码登录和登出 | 待验收 |
| CP-06 | 服务状态配置 | `#/platform/server` 展示 runtime/config/components/reports，pending restart 清晰可见 | 待验收 |
| CP-07 | k3s 状态 | `/healthz` 返回 k3s 状态，服务状态配置页可见 k3s 摘要 | 待验收 |
| CP-08 | 发布包完整性 | 发布包包含 server、agent、frontend、scripts、services、docs、migrations | 待验收 |

### 9.2 节点检查

| 编号 | 检查项 | 通过标准 | 结果 |
|---|---|---|---|
| ND-01 | Linux 节点接入 | 控制台生成命令，节点 10 分钟内上线 | 待验收 |
| ND-02 | Windows 节点接入 | PowerShell 命令可下载并执行 `install-agent.ps1`，完成预检、注册和 Windows Service 安装 | 待验收 |
| ND-03 | k3s worker join | 3 台子节点 Ready | 待验收 |
| ND-04 | CPU/内存/磁盘 | 控制台展示基础资源 | 待验收 |
| ND-05 | GPU 指标 | 展示 NVIDIA 或 AMD GPU 型号、显存、利用率、温度、驱动/runtime；AMD Linux 节点可见 `amd.com/gpu` 映射 | 待验收 |
| ND-06 | NPU 指标 | 如验 NPU，展示 NPU 型号、内存/显存、利用率、温度 | 待验收 |
| ND-07 | 节点标签 | 可保存并刷新显示 | 待验收 |

### 9.3 服务部署检查

| 编号 | 检查项 | 通过标准 | 结果 |
|---|---|---|---|
| SV-01 | Ollama 部署 | rollout 成功，API 可调用 | 待验收 |
| SV-02 | OpenWebUI 部署 | rollout 成功，默认连接平台内 Ollama | 待验收 |
| SV-03 | BGE Embedding/Rerank | 至少一个 BGE 服务可用并返回有效响应 | 待验收 |
| SV-04 | 部署前检查 | 节点、端口、k3s、模型依赖检查可见 | 待验收 |
| SV-05 | 服务生命周期 | 启动、停止、重启、删除可执行 | 待验收 |
| SV-06 | 服务详情 | 运行状态、健康、日志、事件、资源占用可见 | 待验收 |

### 9.4 异常和运维检查

| 编号 | 检查项 | 通过标准 | 结果 |
|---|---|---|---|
| OP-01 | 节点离线 | 停止 Agent 后首页/详情可见离线或异常 | 待验收 |
| OP-02 | 部署失败 | 故意制造失败，任务和服务错误可见 | 待验收 |
| OP-03 | 服务健康失败 | 健康检查失败后状态和事件可见 | 待验收 |
| OP-04 | 告警中心 | 告警列表、确认、恢复状态流转可见 | 待验收 |
| OP-05 | 日志中心 | 可按关键字、来源、级别检索统一日志 | 待验收 |
| OP-06 | 运维工作台 | 未处理告警、异常节点/服务、失败任务、关键日志可集中查看 | 待验收 |
| OP-07 | 发现证据 | 可查看扫描任务历史、候选节点证据、开放端口和置信度 | 待验收 |
| OP-08 | 证据采集 | `collect-p0-evidence.sh` 生成完整证据包 | 待验收 |
| OP-09 | 排障包 | `collect-troubleshooting-bundle.sh` 生成排障包且不泄漏 token | 待验收 |
| OP-10 | 最终门禁 | `p0:verify --strict-site` exit 0 | 待验收 |

### 9.5 算力池化与调度治理检查

| 编号 | 检查项 | 通过标准 | 结果 |
|---|---|---|---|
| CPOL-01 | 准入规则配置 | 新建或编辑算力池时可配置可调度开关、维护窗口、允许任务类型、默认队列和资源映射 | 待验收 |
| CPOL-02 | 维护窗口拦截 | 将维护窗口设置为覆盖当前时间后，任务创建和服务部署前检查均返回 `POOL_IN_MAINTENANCE` | 待验收 |
| CPOL-03 | 任务类型拦截 | 只允许 `embedding_batch` 后提交 `llm_batch`，后端返回 `TASK_TYPE_NOT_ALLOWED` | 待验收 |
| CPOL-04 | 默认队列 | 算力池绑定可用默认队列后，任务提交自动带入默认队列；队列禁用时返回 `DEFAULT_QUEUE_UNAVAILABLE` | 待验收 |
| CPOL-05 | 资源模型 | 算力池详情和 API 可见 `resource_model`，NVIDIA/AMD GPU 与 NPU runtime resource 与节点能力一致 | 待验收 |
| CPOL-08 | AMD ROCm 映射 | AMD 算力池配置 `amd.com/gpu` 后，GPU 任务 manifest 使用 `amd.com/gpu`，不再写死 `nvidia.com/gpu` | 待验收 |
| CPOL-06 | 拓扑状态 | 资源拓扑默认图视图能用颜色区分可调度、维护中、不可调度和资源未知状态 | 待验收 |
| CPOL-07 | 前端防误选 | 任务管理和服务管理创建页面展示被阻断算力池但禁用选择，并显示阻断原因 | 待验收 |

## 10. P0 缺口修复计划

P0 目标：把“演示 MVP”推进到“现场试点 MVP”。

| 编号 | 模块 | 当前缺口 | 修复/验证任务 | 验收标准 | 优先级 |
|---|---|---|---|---|---|
| P0-01 | Linux 主节点安装 | 尚未在真实 Ubuntu 主机跑完整安装 | 执行预检和 `install-control-plane.sh` | 30 分钟内可访问控制台，安装报告齐全 | P0 |
| P0-02 | Linux Agent 接入 | 真实 3 子节点 join 未验收 | 在 3 台子节点执行接入命令 | 3 份不同 Node name 的 Agent 报告，均 Ready | P0 |
| P0-03 | GPU runtime | 缺真实 NVIDIA/AMD runtime 证据 | NVIDIA 执行默认 GPU 预检；AMD 执行 `GPU_VENDOR=amd scripts/gpu-runtime-preflight.sh` 或 `scripts/amd-gpu-runtime-preflight.sh` | 对应 `gpu-runtime-preflight.txt` 或 `amd-gpu-runtime-preflight.txt` 0 failure | P0 |
| P0-04 | NPU runtime | NPU 是试点能力，缺硬件验证 | 如本次包含 NPU，执行 NPU 预检 | `npu-runtime-preflight.txt` 0 failure，API 可见 NPU 指标 | P0 |
| P0-05 | Ollama 真实部署 | manifest 已测，真实集群未验 | 在 GPU 节点部署 Ollama | rollout 成功，API 调用成功 | P0 |
| P0-06 | OpenWebUI 真实部署 | 默认内置 Ollama 链路待验 | 部署 OpenWebUI 并做一次模型调用 | WebUI 可访问，`OLLAMA_BASE_URL` 指向平台内 Service DNS | P0 |
| P0-07 | BGE 真实部署 | BGE 源码已验，真实镜像/模型待验 | 部署 Embedding 或 Rerank | health 与 response 有效 | P0 |
| P0-08 | 自动部署失败演练 | 缺现场异常截图/API 输出 | 执行 `ENABLE_DEPLOYMENT_FAILURE_DRILL=1 bash scripts/p0-failure-drill.sh`，覆盖节点离线、自动部署失败演练、服务健康失败 | 三类异常都有报告、API 证据和 UI 截图 | P0 |
| P0-09 | 证据包 | 缺完整现场证据目录 | 执行 `collect-p0-evidence.sh` | 证据文件齐全，能被 strict-site 检查 | P0 |
| P0-10 | 最终门禁 | 缺 strict-site 通过记录 | 执行 `npm run p0:verify -- ... --strict-site` | exit 0，gap report 无 P0 阻断项 | P0 |
| P0-11 | 人工签核 | 缺真实验收报告 | 填写并签核验收报告 | 明确 `Go`，签核人和日期真实 | P0 |
| P0-12 | 操作文档校准 | 文档未被现场完整走通 | 按 `pilot-deployment-guide.md` 跑一遍 | 交付工程师无需临时问开发补命令 | P0 |
| P0-13 | 发布包验证 | 需要现场使用发布包而不是源码目录 | 使用 `exports/workstation-cfn-0.1.0` 交付 | 发布包安装、接入、验收流程跑通 | P0 |
| P0-14 | 服务资源占用 | 需要真实服务 CPU/内存/GPU 证据 | 采集 `service-resource-usage.txt` | Ollama/OpenWebUI/BGE 均有资源证据 | P0 |
| P0-15 | UI 证据 | 缺真实控制台截图 | 截取首页、节点、服务、异常演练页面 | 4 张真实 PNG/JPEG 截图通过门禁 | P0 |
| P0-16 | 现场执行器 | 需要减少人工漏步 | 使用 `p0-field-runner.sh` 串联执行 | 生成 field run report 与 gap report | P0 |
| P0-17 | 发布包入口清单 | 交付包需要清晰入口 | 检查 `release.json` | field runner、preflight、evidence、failure drill、troubleshooting 均列出 | P0 |
| P0-18 | Windows 预检 | Windows 控制面/Agent 场景需标准报告 | 执行 `p0-windows-preflight.ps1` | 生成 `p0-windows-preflight-report.md`，失败项为 0 | P0 |

## 11. P1 优化计划

| 编号 | 模块 | 任务 | 验收标准 | 优先级 |
|---|---|---|---|---|
| P1-01 | Windows Agent | 完善 Windows CPU/内存/磁盘/GPU 指标 | Windows 节点详情指标完整 | P1 |
| P1-02 | NPU 适配 | 选定 1 类 NPU 做真实适配 | NPU 型号和使用率稳定可见 | P1 |
| P1-03 | 告警体验 | 继续打磨告警分组、排序与批量处理 | 售后可快速批量处理未恢复异常 | P1 |
| P1-04 | 升级回滚 | 版本化发布包和回滚策略 | 试点环境可升级/回滚 | P1 |
| P1-05 | UI 可用性 | 表格、长文本、按钮、空态继续打磨 | 关键页面无错位、无溢出 | P1 |
| P1-06 | 离线交付 | 支持内网 registry 和离线模型/镜像 | 弱网或离线试点可部署 | P1 |
| P1-07 | 文档包 | 输出交付手册、售后手册、验收手册 | 交付团队可独立执行 | P1 |

## 12. 当前 MVP 暂缓项

以下能力不进入当前 MVP：

- 自动调度、抢占、队列、多任务优先级。
- 应用商店、插件市场、第三方模板上架。
- 多租户、组织空间、复杂 RBAC。
- 计费、配额。
- 训练任务。
- 多集群、混合云。
- 高可用控制面。
- 自动弹性扩缩容。

## 13. 验收当天 Go/No-Go 记录区

| 项目 | 记录 |
|---|---|
| 验收日期 | 待填写 |
| 验收地点/环境 | 待填写 |
| 主节点 IP | 待填写 |
| 子节点数量 | 待填写 |
| GPU 节点数量 | 待填写 |
| NPU 节点数量 | 待填写 |
| Ollama 服务状态 | 待填写 |
| OpenWebUI 服务状态 | 待填写 |
| BGE 服务状态 | 待填写 |
| strict-site 结果 | 待填写 |
| 结论 | Go / No-Go / Conditional Go |
| 签核人 | 待填写 |

## 14. 下一步建议

下一步不要继续加新功能，优先组织一次 P0 现场闭环。只要 1+3 节点、GPU runtime、Ollama、OpenWebUI、BGE、异常演练和 strict-site 证据门禁全部通过，就可以把当前版本从“演示 MVP 成立”推进到“小规模试点 MVP 成立”。
## 2026-06-02 接入验收能力更新

本次新增“节点接入现场验收闭环”，用于补齐从节点发现、接入命令执行、安装报告、Agent 注册到调度就绪状态的现场证据链。

新增能力：

- Agent 安装报告 API：`POST /api/agent/v1/install-reports`。
- 节点详情安装报告查询：`GET /api/v1/nodes/{id}/install-reports`。
- 候选节点安装报告查询：`GET /api/v1/nodes/discovery/candidates/{id}/install-reports`。
- 节点发现扫描任务详情和取消：`GET /api/v1/nodes/discovery/jobs/{id}`、`POST /api/v1/nodes/discovery/jobs/{id}/cancel`。
- 候选节点列表支持按 `scan_job_id` 过滤，避免显示上一次扫描的旧数据。
- Linux worker 与 Windows 基础采集节点的接入阶段分离展示。

验收口径：

- Windows 节点默认验收为 `basic_collection`，不默认承诺 k3s worker 能力。
- Linux worker 只有在 Agent 在线、未隔离且调度器 Ready 后，才验收为 `schedulable`。
- 调度器未 Ready 时应展示为 `scheduler_not_ready`，服务和任务创建时不能误选为可调度节点。

新增现场验收文档：

```text
docs/operations/node-onboarding-field-acceptance.md
```
