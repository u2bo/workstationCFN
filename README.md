# WorkstationCFN MVP

面向 AI 工作站、一体机和边缘盒子的轻量私有化 AI 部署与纳管平台。

当前工程已经迁移为 Go 控制面主实现，旧 Node 控制面仅保留为历史回归测试与兜底参考。MVP 目标是在一台主节点和 3 到 10 台 GPU/NPU 子节点的小规模环境中，完成设备接入、资源查看、推理服务部署与基础运维闭环。

## 架构规范

后续新增功能、修复跨模块问题和整理代码时，应遵循 [WorkstationCFN 项目架构规范](docs/architecture/project-architecture-guidelines.md)。

关键约束：

- `cmd/*` 只做进程入口、依赖装配、路由绑定和薄适配。
- 业务规则沉到 `internal/server/*` 或 `internal/agent/*`。
- 按服务模块组织代码，不按单函数、单 helper、单 read model 拆碎文件。
- Go 测试默认与被测包同目录；`internal/architecture` 负责架构门禁。
- 数据库变更通过 migration + sqlc query 落地，生成代码不手改。

## 已实现能力

- 控制台：初始化管理员、登录、登出、总览、节点、服务、部署向导。
- 持久化：SQLite 数据库，默认路径 `data/workstation-cfn-go.db`。
- 数据访问：`sqlc` 生成查询代码，`goose` 兼容迁移脚本。
- Agent：Go 单二进制，支持节点注册、心跳、CPU/内存/磁盘、NVIDIA GPU、Huawei Ascend NPU 试点采集、诊断状态上报。
- 服务部署：内置 Ollama、OpenWebUI、Embedding、Rerank 模板。
- k3s/Kubernetes：通过 `kubectl` 渲染并提交资源；无集群时会记录部署失败，而不是静默成功。
- 运维动作：服务启动、停止、重启、删除、任务状态、服务日志、SSE 状态推送。

## 运行

```bash
npm run dev
```

默认访问地址：

```text
http://localhost:63382
```

首次访问会进入初始化页面，创建管理员账号后进入控制台。

如需启动旧 Node 控制面：

```bash
npm run dev:node
```

后台启动 Go 控制面：

```bash
npm run dev:background
```

## 容器化部署

项目提供根目录 `Dockerfile` 和 `docker-compose.yml`，用于构建 Go 控制面 + React 静态资源的一体化镜像：

```bash
docker build -t workstation-cfn .
docker compose up -d
```

默认容器端口为 `63382`，数据文件写入 Docker volume `workstation-cfn-data` 中的 `/data/workstation-cfn-go.db`。
如果需要连接宿主机或集群内的 k3s/kubectl，请在 compose 中额外挂载 kubeconfig 或按现场部署脚本安装控制面。

生产镜像与离线安装包使用 `Dockerfile.production`、`docker-compose.production.yml` 和 `scripts/package-production-offline.ps1`，默认镜像仓库为 `swr.cn-east-3.myhuaweicloud.com/cfn-ws/workstation-cfn:<版本号>`。完整构建、推送、离线加载和一键启动流程见 `docs/operations/production-offline-docker-deployment.md`。

## Go 工具链

Go 已安装在：

```text
D:\AppGallery\Software\go
```

项目脚本会固定使用这个路径，并把 Go 缓存放在项目 `.cache` 目录下：

```bash
npm run go:version
npm run go:fmt
npm run go:test
npm run services:check
npm run sqlc:generate
npm run goose:version
npm run agent:build
npm run release:package
```

## 测试

```bash
npm run go:test
npm test
```

测试覆盖：

- 管理员初始化、登录、登出和 session 失效。
- 服务模板初始化和 BGE-M3 默认参数。
- 节点接入令牌、Agent 注册、心跳、指标、加速器和诊断上报。
- Linux/Windows 接入命令生成和节点类型保存。
- 节点详情、服务列表、任务列表和空状态。
- 部署前检查、服务创建、服务启停重启、日志读取。
- kubectl/k3s 不可用时，服务异常和失败任务会被持久化记录。

## Agent 构建与分发

正式技术规划要求 Agent 使用 Go 单二进制。当前实现提供两个 MVP 构建产物：

```text
.cache/agents/workstation-agent-linux-amd64
.cache/agents/workstation-agent-windows-amd64.exe
```

构建命令：

```bash
npm run agent:build
```

`npm run dev` 和 `npm run dev:background` 会先构建 Agent 二进制，再启动控制面。控制面通过以下地址分发 Agent：

```text
/agent/workstation-agent-linux-amd64
/agent/workstation-agent-windows-amd64.exe
```

## 数据库迁移

主迁移文件：

```text
migrations/0001_init_schema.sql
```

Go 运行时会自动执行 Up 迁移并种子化内置服务模板。也可以用 goose 做独立验证：

```bash
D:\AppGallery\Software\go\bin\goose.exe -dir migrations sqlite3 .cache\goose-smoke.db up
```

## 节点接入

在控制台进入 `节点 -> 接入节点`，先选择节点系统和节点类型：

- 节点系统：Linux、Windows。
- 节点类型：GPU、NPU、CPU。

Linux 节点会生成 `curl + bash` 命令：

```bash
curl -fsSL http://<control-plane>:63382/install-agent.sh | sudo bash -s -- --server http://<control-plane>:63382 --token <join-token> --node-type gpu
```

Windows 节点会生成 PowerShell 命令，下载 Go Agent 并常驻运行：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -Command '& { $script = Join-Path $env:TEMP ''install-agent.ps1''; Invoke-WebRequest -UseBasicParsing ''http://<control-plane>:63382/install-agent.ps1'' -OutFile $script; & powershell -NoProfile -ExecutionPolicy Bypass -File $script -Server ''http://<control-plane>:63382'' -Token ''<join-token>'' -NodeType ''gpu'' }'
```

Agent 安装后会写入：

```text
/opt/workstation-cfn/workstation-agent
/etc/workstation-cfn/agent.json
/etc/systemd/system/workstation-cfn-agent.service
```

Windows 节点默认写入：

```text
%ProgramData%\WorkstationCFN\workstation-agent-windows-amd64.exe
%ProgramData%\WorkstationCFN\agent.json
%ProgramData%\WorkstationCFN\upgrade-agent.ps1
%ProgramData%\WorkstationCFN\uninstall-agent.ps1
```

## 服务模板

内置模板：

- Ollama：默认 `ollama/ollama:latest`，模型默认 `llama3.1:8b`。
- OpenWebUI：默认连接平台内已部署 Ollama，也支持填写外部模型服务地址。
- Embedding：默认 `BAAI/bge-m3`。
- Rerank：默认 `BAAI/bge-reranker-v2-m3`。

BGE 服务镜像源码位于：

```text
services/bge-embedding
services/bge-rerank
```

构建默认镜像：

```bash
bash scripts/build-bge-images.sh
```

推送到私有 registry：

```bash
REGISTRY_PREFIX=<registry>/<namespace> PUSH_IMAGES=1 bash scripts/build-bge-images.sh
```

部署使用 k3s/Kubernetes 资源。演示成功链路可以启用 dry-run：

```powershell
$env:WORKSTATION_DRY_RUN='1'
npm run dev
```

不启用 dry-run 时，如果本机 kubeconfig/k3s 不可用，部署任务会失败，并在服务详情里展示错误。

部署前检查会校验 k3s API 可用性；如果 `kubectl get nodes` 不可用，会阻断部署并在检查结果里显示 `k3s.api` 失败。

试点交付包：

```bash
npm run release:package
```

产物位于：

```text
exports/workstation-cfn-0.1.0
exports/workstation-cfn-0.1.0.zip
```

发布包中的 `release.json` 会标出安装、预检、现场执行、证据采集、P0 冒烟验收、异常演练、排障包和证据门禁入口。现场优先使用：

```bash
CONTROL_PLANE_URL=http://<master-ip>:63382 \
WORKSTATION_TOKEN=<admin-session-token> \
PREFLIGHT_ROLES=control-plane,gpu \
INSTALL_EVIDENCE_DIR=/var/lib/workstation-cfn/install-evidence \
AGENT_INSTALL_EVIDENCE_DIRS=/path/to/gpu-01-agent-evidence:/path/to/cpu-01-agent-evidence:/path/to/cpu-02-agent-evidence \
P0_ACCEPTANCE_REPORT_FILE=/path/to/signed-p0-acceptance-report.md \
UI_SCREENSHOT_DIR=/path/to/ui-screenshots \
STRICT_SITE=1 \
P0_RUN_DIR=exports/p0-field-run-$(date +%Y%m%d-%H%M%S) \
bash scripts/p0-field-runner.sh
```

该执行器会串联 `p0-site-preflight.sh`、`collect-p0-evidence.sh`、`p0-acceptance-check.sh`、`p0-failure-drill.sh`、`collect-troubleshooting-bundle.sh` 和 `npm run p0:verify`，生成统一的 `p0-field-run-report.md`。`PREFLIGHT_ROLES=control-plane,gpu` 和 `STRICT_SITE=1` 是默认值，会在最终门禁中追加多个 `--preflight-dir` 和 `--strict-site`，强制要求主控安装证据、子节点 Agent 安装证据、排障证据包、GPU 角色预检报告和 `gpu-runtime-preflight.txt`。

如果试点包含 NPU 节点，设置 `EXPECTED_NPU_NODES=1` 后现场执行器会自动追加 `preflight-npu`；也可以显式设置 `PREFLIGHT_ROLES=control-plane,gpu,npu`。

主控安装脚本会在 `INSTALL_EVIDENCE_DIR` 下写入 `install-report.md`，其中 `Elapsed seconds` 必须不超过 1800。Linux Agent 安装脚本会在 `/var/lib/workstation-cfn/agent-install-evidence` 下写入 `<node>-agent-install-report.md`，其中必须包含唯一 `Node name`、`Agent registration: passed`、`k3s worker join: passed` 和不超过 600 的 `Elapsed seconds`。现场执行器可通过 `AGENT_INSTALL_EVIDENCE_DIRS` 归档这些子节点证据；strict-site 会拒绝用同一节点报告复制多份来凑 3 台子节点，也会拒绝 Agent 报告里的 `Node name` 没有出现在 `kubectl-nodes-wide.txt` Ready 节点列表中的证据包。

`kubectl-nodes-wide.txt` 也会被 strict-site 校验：不仅要满足 `EXPECTED_NODES` 对应的 Ready 节点数量，还必须至少包含 1 个 Ready 且角色为 `control-plane` 或 `master` 的主节点，避免用 4 个 worker 节点误判为“1 主 + 3 子”。

当 `EXPECTED_GPU_NODES>0` 时，`collect-p0-evidence.sh` 会自动运行 `scripts/gpu-runtime-preflight.sh` 并把结果归档为 `gpu-runtime-preflight.txt`。strict-site 门禁会校验该文件的完成摘要、`nvidia-smi`、`nvidia.com/gpu` capacity 和 NVIDIA device plugin 线索，failure 数必须为 0。

OpenWebUI 试点验收不只检查 `/health`。完成一次 WebUI 对话后，将截图说明、浏览器响应摘要或 API 记录保存为文本文件，并通过 `OPENWEBUI_MODEL_CALL_FILE=<file>` 传给现场执行器或 `collect-p0-evidence.sh`，归档为 `openwebui-model-call.txt`。strict-site 门禁会要求该文件包含模型响应线索。

BGE 试点验收需要 health 与模型响应成对归档。Embedding 使用 `embedding-health.txt + embedding-response.json`，响应里需要包含至少一个非空数值向量；Rerank 使用 `rerank-health.txt + rerank-response.json`，响应里需要包含至少一个带数值分数的结果。

服务真实部署验收还会检查 Kubernetes 证据。strict-site 要求 Ollama、OpenWebUI 和通过验收的 BGE 服务都有 rollout 成功文件和 Service 端口文件，例如 `ollama-rollout.txt`、`ollama-service.txt`、`openwebui-rollout.txt`、`openwebui-service.txt`、`bge-embedding-rollout.txt` 或 `bge-rerank-rollout.txt`；这些文件内容还必须包含对应工作负载/Service 名称，避免用其他 deployment 或 service 的输出替代。现场执行器可通过 `OLLAMA_DEPLOYMENT`、`OPENWEBUI_DEPLOYMENT`、`EMBEDDING_DEPLOYMENT`、`RERANK_DEPLOYMENT` 以及对应 Service 变量指定名称。

服务资源占用验收会检查 `service-resource-usage.txt`。采集脚本会写入 `kubectl top pods --containers` 和 `kubectl describe pods` 输出；strict-site 要求能看到 Ollama、OpenWebUI、BGE 的 CPU/内存指标，并在 GPU 场景看到 `nvidia.com/gpu` 分配线索。

GPU/NPU 指标验收还会检查控制台 API 证据。执行现场采集时需要设置 `WORKSTATION_TOKEN`，让采集脚本写入 `api-nodes.json`；strict-site 在 `EXPECTED_GPU_NODES>0` 时会要求其中至少 1 个 GPU 加速器包含型号、显存总量/已用显存、利用率、温度和驱动版本。如果设置 `EXPECTED_NPU_NODES>0`，还会要求 `npu-runtime-preflight.txt` 0 failure，并要求至少 1 个 NPU 加速器包含型号、内存/显存总量、已用内存/显存、利用率和温度。带 GPU/NPU 指标的 `api-nodes.json` 节点名还必须同时出现在 `kubectl-nodes-wide.txt` Ready 节点列表和 Agent 安装报告 `Node name` 中，证明加速器指标来自真实接入并已加入 k3s 的节点。

首页总览验收会检查 `api-dashboard-overview.json`。strict-site 要求该文件包含 `node_health`、`service_health` 和 `incidents`，证明首页总览 API 能返回节点、服务和异常摘要；异常演练后，`after-deployment-failure-dashboard-overview.json` 与 `after-health-failure-dashboard-overview.json` 还必须包含对应 dashboard incident 信号。

服务列表验收会检查 `api-services.json`。strict-site 要求该文件至少包含 Ollama、OpenWebUI、BGE 三类服务，并且每个服务都有运行状态、健康状态、所属节点、镜像和端口数据；服务所属节点名还必须同时出现在 `kubectl-nodes-wide.txt` Ready 节点列表和 Agent 安装报告 `Node name` 中，证明控制台服务总览不是只依赖底层 kubectl 文件，也不是挂在未接入节点上的假状态。

UI 可视化验收需要人工补齐 4 张控制台截图：`ui-dashboard-overview.png`、`ui-nodes-list.png`、`ui-services-list.png`、`ui-failure-drill.png`。可以直接放入证据目录，也可以放入独立目录并通过 `UI_SCREENSHOT_DIR=<dir>` 交给现场执行器在 verify 前复制。strict-site 会检查这些文件存在、非空，且必须是带真实 PNG/JPEG 文件头的图片，用来证明首页总览、节点列表、服务列表和异常演练在界面中可见。

现场执行器会前置校验 `EXPECTED_NODES`、`EXPECTED_GPU_NODES` 和 `EXPECTED_NPU_NODES` 必须是合法整数，其中 `EXPECTED_NODES` 必须大于 0。`STRICT_SITE=1` 且包含 `evidence` 阶段时会前置校验 `WORKSTATION_TOKEN`。没有 token 会立即失败并生成 `p0-field-run-report.md`，因为后续 strict-site 必须依赖 `api-nodes.json` 验证控制台 API 中的 GPU/NPU 指标。若 `STRICT_SITE=1` 且包含 `verify` 阶段，执行器也会把 `INSTALL_EVIDENCE_DIR`、`AGENT_INSTALL_EVIDENCE_DIRS` 和 `P0_ACCEPTANCE_REPORT_FILE` 作为必填输入；缺少主控安装证据、3 台不同子节点的 Agent 安装证据或已签核验收报告时会立即失败，避免跑完后才发现试点 Go/No-Go 证据不完整。

若最终门禁失败，执行器会同时生成 `p0-evidence-gap-report.md`，用于归档缺失证据、阻塞项和下一步修复动作，并提示需要重新执行的现场脚本。

strict-site 还会校验 `p0-acceptance-report.md` 的 Go/No-Go 手工判定清单。现场采集脚本会先生成带未勾选项的报告模板，交付人员必须根据截图、API 输出和命令证据逐项改为 `- [x]`；只要仍存在 `- [ ]` 未勾选项，最终门禁就会失败。报告还必须覆盖主控安装、3 台子节点、GPU runtime、首页 API、服务列表 API、Ollama、OpenWebUI、BGE、服务资源占用、UI 截图和异常演练等关键手工验收项，不能只写一个笼统的 Go 结论。报告还必须包含明确的 `试点 MVP Go/No-Go：Go`、真实 `签核人` 和真实 `签核日期`，不能保留 `待填写`、`待判定`、`TBD`、`N/A` 等占位值。若使用一键现场执行器跑完整 `verify` 阶段，建议先把已签核报告保存为独立文件，并通过 `P0_ACCEPTANCE_REPORT_FILE` 传入；最终门禁也可用 `--acceptance-report-file <file>` 指向该文件。

主控安装证据是试点 Go/No-Go 的严格门禁项，建议始终传入：

```bash
INSTALL_EVIDENCE_DIR=/var/lib/workstation-cfn/install-evidence \
bash scripts/p0-field-runner.sh
```

安装证据目录应包含 `install-report.md`、`healthz.json`，以及 Linux `workstation-cfn.status.txt` 或 Windows `workstation-cfn-task.txt`。

如果已经有 Windows 预检证据目录，可让现场执行器自动接入最终门禁：

```bash
WINDOWS_PREFLIGHT_DIR=exports/p0-windows-preflight-<timestamp> \
bash scripts/p0-field-runner.sh
```

若现场包含 Windows 控制面或 Windows Agent 预检证据，可在最终门禁中追加：

```bash
npm run p0:verify -- exports/p0-evidence-<timestamp> \
  --strict-site \
  --troubleshooting-dir exports/troubleshooting-bundle-<timestamp> \
  --install-evidence-dir /var/lib/workstation-cfn/install-evidence \
  --acceptance-report-file /path/to/signed-p0-acceptance-report.md \
  --agent-install-evidence-dir exports/agent-install-evidence-gpu-01 \
  --agent-install-evidence-dir exports/agent-install-evidence-cpu-01 \
  --agent-install-evidence-dir exports/agent-install-evidence-cpu-02 \
  --windows-preflight-dir exports/p0-windows-preflight-<timestamp>
```

安装证据也可单独传给门禁做快速检查：

```bash
npm run p0:verify -- exports/p0-evidence-<timestamp> --install-evidence-dir /var/lib/workstation-cfn/install-evidence
```

也可以单独生成缺口报告：

```bash
npm run p0:verify -- exports/p0-evidence-<timestamp> \
  --strict-site \
  --troubleshooting-dir exports/troubleshooting-bundle-<timestamp> \
  --install-evidence-dir /var/lib/workstation-cfn/install-evidence \
  --agent-install-evidence-dir exports/agent-install-evidence-gpu-01 \
  --agent-install-evidence-dir exports/agent-install-evidence-cpu-01 \
  --agent-install-evidence-dir exports/agent-install-evidence-cpu-02 \
  --gap-report exports/p0-evidence-gap-report.md
```

## 路由

```text
#/setup
#/login
#/dashboard
#/nodes
#/nodes/join
#/nodes/:id
#/services
#/services/deploy
#/services/:id
```
