# WorkstationCFN 试点部署手册

更新时间：2026-05-23

## 1. 试点目标

在 1 台主节点 + 3 台子节点的可互通网络中，完成：

- 主控安装与管理员初始化。
- Linux GPU/CPU/NPU 节点接入。
- Windows 节点接入。
- Ollama、OpenWebUI、Embedding 或 Rerank 模板部署。
- 节点离线、服务失败、端口冲突的异常可见性验证。

## 2. 环境要求

主节点：

- Ubuntu 22.04 LTS 或兼容 Linux。
- 4 CPU / 8 GB 内存 / 100 GB 磁盘以上。
- 能访问子节点 6443、63382 和 NodePort 端口段。
- 可访问 `https://get.k3s.io`，或已准备离线 k3s 安装包。

子节点：

- Linux 节点优先，推荐 Ubuntu 22.04。
- GPU 节点需安装 NVIDIA 驱动和 `nvidia-smi`。
- Windows 节点用于基础 Agent 接入验证。
- 节点能访问主节点 `http://<master>:63382` 和 `https://<master>:6443`。

Windows 节点接入前可先执行：

```powershell
powershell -ExecutionPolicy Bypass -File scripts\p0-windows-preflight.ps1 -Role agent -ControlPlaneUrl http://<master-ip>:63382
```

## 3. 主节点安装

安装前先在主节点执行预检：

```bash
PREFLIGHT_ROLE=control-plane \
PRECHECK_REPORT_DIR=exports/preflight-control-plane-$(date +%Y%m%d-%H%M%S) \
bash scripts/p0-site-preflight.sh
```

预检会检查 Ubuntu/兼容系统、root 权限提示、主机 IP、CPU/内存/磁盘、63382/6443 端口占用、`K3S_INSTALL_URL` 连通性和 `kubectl` 当前状态。预检报告写入 `p0-site-preflight-report.md`，失败项为 0 后再继续安装。

在主节点仓库目录执行：

```bash
sudo bash scripts/install-control-plane.sh
```

可选参数：

```bash
sudo INSTALL_DIR=/opt/workstation-cfn DATA_DIR=/var/lib/workstation-cfn WORKSTATION_PORT=63382 bash scripts/install-control-plane.sh
```

安装脚本会在启动 systemd 服务后等待 `/healthz` 返回成功，默认等待 120 秒。可按现场机器性能调整：

```bash
sudo WAIT_TIMEOUT_SECONDS=180 bash scripts/install-control-plane.sh
```

安装证据默认写入：

```text
/var/lib/workstation-cfn/install-evidence
```

该目录包含：

- `install-report.md`
- `healthz.json`
- `workstation-cfn.status.txt`
- `workstation-cfn.journal.txt`
- `kubectl-nodes-wide.txt`
- `kubectl-pods-all-wide.txt`

如需自定义证据目录：

```bash
sudo INSTALL_LOG_DIR=/tmp/workstation-install-evidence bash scripts/install-control-plane.sh
```

如已有外部 k3s 或暂不安装 k3s：

```bash
sudo SKIP_K3S=1 bash scripts/install-control-plane.sh
```

Windows 控制面仅建议用于控制台/演示验证，k3s 主控仍推荐 Linux。Windows 安装示例：

```powershell
powershell -ExecutionPolicy Bypass -File scripts\p0-windows-preflight.ps1 -Role control-plane -ControlPlaneUrl http://127.0.0.1:63382 -Port 63382
powershell -ExecutionPolicy Bypass -File scripts\install-control-plane.ps1 -Port 63382 -WaitTimeoutSeconds 120
```

安装脚本会等待 `http://127.0.0.1:63382/healthz` 成功，并在默认目录写入安装证据：

```text
C:\ProgramData\WorkstationCFN\data\install-evidence
```

该目录包含：

- `install-report.md`
- `healthz.json`
- `workstation-cfn-task.txt`
- `workstation-cfn-task-info.txt`
- `kubectl-nodes-wide.txt`（如果本机存在 kubectl）
- `kubectl-pods-all-wide.txt`（如果本机存在 kubectl）

安装完成后打开：

```text
http://<master-ip>:63382
```

默认首次初始化建议：

- 用户名：`admin`
- 密码：现场设置强密码，不建议继续使用开发默认值。

## 4. 子节点接入

接入前先在目标 Linux worker 上执行预检。普通 worker：

```bash
PREFLIGHT_ROLE=worker \
MASTER_URL=http://<master-ip>:63382 \
MASTER_K3S_URL=https://<master-ip>:6443 \
PRECHECK_REPORT_DIR=exports/preflight-worker-$(date +%Y%m%d-%H%M%S) \
bash scripts/p0-site-preflight.sh
```

GPU worker：

```bash
PREFLIGHT_ROLE=gpu \
MASTER_URL=http://<master-ip>:63382 \
MASTER_K3S_URL=https://<master-ip>:6443 \
PRECHECK_REPORT_DIR=exports/preflight-gpu-$(date +%Y%m%d-%H%M%S) \
bash scripts/p0-site-preflight.sh
```

GPU 角色会额外检查 `nvidia-smi`。预检失败项清零后再执行控制台生成的接入命令。

NPU worker：

```bash
PREFLIGHT_ROLE=npu \
MASTER_URL=http://<master-ip>:63382 \
MASTER_K3S_URL=https://<master-ip>:6443 \
PRECHECK_REPORT_DIR=exports/preflight-npu-$(date +%Y%m%d-%H%M%S) \
bash scripts/p0-site-preflight.sh
```

NPU 角色会额外检查 `npu-smi info` 和 Huawei Ascend/NPU 输出线索。预检失败项清零后再执行控制台生成的接入命令。

在控制台进入“节点 -> 接入节点”：

1. 选择系统：Linux 或 Windows。
2. 选择节点类型：GPU、NPU 或 CPU。
3. 生成接入命令。
4. 在目标节点执行命令。

Linux 命令会包含：

- WorkstationCFN Agent 下载与注册。
- k3s worker join 配置由平台通过受保护接口下发，接入命令不直接暴露 k3s server 或 k3s token。
- systemd Agent 服务安装。

如只验证 Agent，不加入 k3s，可在命令末尾追加：

```bash
--skip-k3s
```

Agent 安装脚本的现场注意事项：

- 必须使用 root 或 `sudo` 执行。
- `--node-type` 只接受 `gpu`、`npu`、`cpu`。
- 如需使用内网 k3s 安装源，可设置 `K3S_INSTALL_URL`。
- 首次安装必须传 `--server` 和 `--token`。
- 升级时可以显式传 `--server`，也可以依赖已有 `/etc/workstation-cfn/agent.json` 中保存的 server。

Agent 升级示例：

```bash
sudo bash scripts/upgrade-agent.sh
```

使用自定义配置路径升级：

```bash
sudo bash scripts/upgrade-agent.sh --config /etc/workstation-cfn/agent.json
```

## 5. 服务部署

推荐顺序：

1. 在 GPU 节点部署 Ollama。
2. 在 CPU 或 GPU 节点部署 OpenWebUI，默认选择“平台内 Ollama”。
3. 部署 Embedding 或 Rerank，验证 BGE-M3/BGE Reranker v2 M3 模板。

OpenWebUI 选择“平台内 Ollama”时，控制面会把 `OLLAMA_BASE_URL` 注入为 k3s 集群内 Service DNS，格式如下：

```text
http://<ollama-service-name>.workstation-system.svc.cluster.local:<ollama-port>
```

这条链路用于集群内 Pod 到 Pod 访问；浏览器或外部系统访问 Ollama 仍使用服务详情中的节点 IP + NodePort 地址。

Embedding/Rerank 使用平台自维护镜像。试点前在可访问 registry 的构建机执行：

```bash
REGISTRY_PREFIX=<registry>/<namespace> PUSH_IMAGES=1 bash scripts/build-bge-images.sh
```

如果只在本机 k3s 节点验证，可直接构建默认镜像名：

```bash
bash scripts/build-bge-images.sh
```

在部署 GPU 服务前，建议先在 GPU 节点或主节点执行 GPU runtime 预检：

```bash
EXPECTED_GPU_NODES=1 bash scripts/gpu-runtime-preflight.sh
```

该脚本会检查：

- `nvidia-smi` 是否可用。
- `kubectl` 是否可访问 k3s 节点。
- `kubectl describe nodes` 是否出现 `nvidia.com/gpu` capacity。
- NVIDIA device plugin Pod 是否可见。
- k3s/containerd 配置中是否能看到 NVIDIA runtime 线索。

如果预检失败，先修复 NVIDIA 驱动、NVIDIA container runtime、k3s device plugin，再部署 Ollama 或其他 GPU workload。

如果试点包含 Huawei Ascend NPU 节点，执行 NPU runtime 预检：

```bash
EXPECTED_NPU_NODES=1 bash scripts/npu-runtime-preflight.sh
```

该脚本会检查：

- `npu-smi info` 是否可用。
- 输出中是否能看到 Huawei/Ascend/NPU 信息。
- `kubectl describe nodes` 是否出现 `huawei.com/Ascend910`、`huawei.com/ascend` 或 NPU capacity 线索。
- Ascend device plugin Pod 是否可见。

如果 NPU 预检失败，先修复 Ascend 驱动、CANN/toolkit、device plugin 和 k3s 节点资源上报，再做 NPU 模板或 NPU 节点指标验收。

控制面在执行 `kubectl apply` 后会等待 Deployment rollout 完成。默认超时时间为 300 秒，可在主控服务环境变量中调整：

```text
WORKSTATION_ROLLOUT_TIMEOUT=600s
```

如果镜像拉取慢、模型镜像较大或 GPU runtime 初始化较慢，建议先调大该值。rollout 超时会被记录为部署失败，服务不会被误标记为运行中。

部署前必须点击“部署前检查”，检查项包括：

- 模板存在。
- 节点存在。
- 节点在线。
- Agent 在线。
- 端口未冲突。
- OpenWebUI 依赖可用或外部模型服务地址可连通。

## 6. 验收步骤

1. 主节点 30 分钟内安装完成。
2. Linux 子节点 10 分钟内出现在控制台。
3. Windows 子节点 10 分钟内出现在控制台。
4. 至少 1 台 GPU 节点展示 GPU 型号、显存、利用率、温度。
5. Ollama 服务状态为运行中，健康检查通过。
6. OpenWebUI 可打开，并能连接 Ollama。
7. Embedding 或 Rerank 至少一个服务可部署并健康检查通过。
8. 断开一个节点或模拟服务失败，首页异常摘要可见。

也可以在主节点使用 P0 现场执行器把预检、证据采集、P0 冒烟验收、异常演练、排障包和门禁串成一个执行目录：

```bash
CONTROL_PLANE_URL=http://<master-ip>:63382 \
WORKSTATION_TOKEN=<admin-session-token> \
PREFLIGHT_ROLES=control-plane,gpu \
INSTALL_EVIDENCE_DIR=/var/lib/workstation-cfn/install-evidence \
AGENT_INSTALL_EVIDENCE_DIRS=/path/to/gpu-01-agent-evidence:/path/to/cpu-01-agent-evidence:/path/to/cpu-02-agent-evidence \
P0_ACCEPTANCE_REPORT_FILE=/path/to/signed-p0-acceptance-report.md \
STRICT_SITE=1 \
P0_RUN_DIR=exports/p0-field-run-$(date +%Y%m%d-%H%M%S) \
bash scripts/p0-field-runner.sh
```

如果本次试点包含 NPU 节点，设置 `EXPECTED_NPU_NODES=1` 后，现场执行器会自动把 `npu` 追加到预检角色中；也可以显式写成：

```bash
PREFLIGHT_ROLES=control-plane,gpu,npu \
EXPECTED_NPU_NODES=1 \
bash scripts/p0-field-runner.sh
```

常用参数：

```bash
P0_PHASES=preflight,evidence,acceptance,drill,troubleshooting,verify
PREFLIGHT_ROLES=control-plane,gpu
P0_RUN_DRY_RUN=1
RUN_VERIFY=0
STRICT_SITE=1
WINDOWS_PREFLIGHT_DIR=exports/p0-windows-preflight-<timestamp>
INSTALL_EVIDENCE_DIR=/var/lib/workstation-cfn/install-evidence
AGENT_INSTALL_EVIDENCE_DIRS=<worker1-evidence-dir>:<worker2-evidence-dir>:<worker3-evidence-dir>
P0_ACCEPTANCE_REPORT_FILE=<signed-p0-acceptance-report.md>
GAP_REPORT=exports/p0-field-run-<timestamp>/p0-evidence-gap-report.md
OLLAMA_DEPLOYMENT=ollama
OLLAMA_SERVICE=ollama
OPENWEBUI_DEPLOYMENT=openwebui
OPENWEBUI_SERVICE=openwebui
EMBEDDING_DEPLOYMENT=bge-embedding
EMBEDDING_SERVICE=bge-embedding
RERANK_DEPLOYMENT=bge-rerank
RERANK_SERVICE=bge-rerank
```

`PREFLIGHT_ROLES=control-plane,gpu` 是现场执行器默认值，会分别生成 `preflight-control-plane/` 和 `preflight-gpu/`。当 `EXPECTED_NPU_NODES>0` 时，执行器会自动追加 `npu`，生成 `preflight-npu/`。`STRICT_SITE=1` 也是默认值，会让最终门禁自动追加 `--strict-site`，并强制要求主控安装证据、子节点 Agent 安装证据、排障证据包、GPU/NPU 角色预检报告和对应 runtime preflight 证据。只做开发调试时可以临时设置 `STRICT_SITE=0`，但试点 MVP Go/No-Go 不应关闭。

主控安装证据来自 `INSTALL_EVIDENCE_DIR`，其中 `install-report.md` 必须包含 `Elapsed seconds`，且 strict-site 要求不超过 1800 秒。每个 Linux 子节点执行 `install-agent.sh` 后，会在 `/var/lib/workstation-cfn/agent-install-evidence` 下生成 `<node>-agent-install-report.md`；把这些目录复制回主节点，或用 `AGENT_INSTALL_EVIDENCE_DIRS` 传给现场执行器。strict-site 要求至少 3 份来自不同 `Node name` 的子节点报告，每份都必须包含 `Agent registration: passed`、`k3s worker join: passed` 和不超过 600 秒的 `Elapsed seconds`，不能用同一节点报告复制多份替代 3 台真实子节点；这些 `Node name` 还必须出现在 `kubectl-nodes-wide.txt` 的 Ready 节点列表中。

`kubectl get nodes -o wide` 证据必须证明真实 1 主 + 3 子结构。strict-site 会检查 `kubectl-nodes-wide.txt` 中 Ready 节点数量不少于 `EXPECTED_NODES`，并且至少有 1 个 Ready 节点的角色包含 `control-plane` 或 `master`。

服务部署证据不只看 API 是否能访问。现场执行器会根据 `OLLAMA_DEPLOYMENT`、`OPENWEBUI_DEPLOYMENT`、`EMBEDDING_DEPLOYMENT`、`RERANK_DEPLOYMENT` 采集 `kubectl rollout status`，并根据对应 Service 名称采集 `kubectl get service -o wide`。strict-site 会要求 Ollama、OpenWebUI 以及通过验收的 BGE 服务同时具备 rollout 成功证据和 Service 端口证据，且证据内容必须包含对应工作负载/Service 名称。

服务资源占用证据来自 `service-resource-usage.txt`。采集脚本会写入 `kubectl top pods -n <namespace> --containers` 和 `kubectl describe pods -n <namespace>` 输出。strict-site 会要求该文件包含 Ollama、OpenWebUI、BGE 的 CPU/内存指标；如果 `EXPECTED_GPU_NODES>0`，还必须包含 `nvidia.com/gpu` 分配线索，用于证明哪个服务占用了 GPU 资源。

控制台 API 证据来自 `api-nodes.json`、`api-services.json` 和 `api-dashboard-overview.json`。执行 `collect-p0-evidence.sh` 或 `p0-field-runner.sh` 时必须设置 `WORKSTATION_TOKEN`；strict-site 在 GPU 场景下会要求 `api-nodes.json` 至少包含 1 个平台可见 GPU 加速器，并具备型号、显存总量/已用显存、利用率、温度和驱动版本。若设置 `EXPECTED_NPU_NODES>0`，strict-site 还会要求 `npu-runtime-preflight.txt` 0 failure，并要求 `api-nodes.json` 至少包含 1 个平台可见 NPU 加速器，具备型号、内存/显存总量、已用内存/显存、利用率和温度。带 GPU/NPU 指标的 `api-nodes.json` 节点名必须同时出现在 `kubectl-nodes-wide.txt` Ready 节点列表和 Agent 安装报告 `Node name` 中，避免用未接入或未 Ready 的节点拼凑加速器指标。`api-dashboard-overview.json` 必须包含 `node_health`、`service_health` 和 `incidents`，证明首页总览 API 能返回节点、服务和异常摘要。`api-services.json` 必须包含 Ollama、OpenWebUI、BGE 的运行状态、健康状态、所属节点、镜像和端口，且服务所属节点名也必须同时出现在 Ready 节点列表和 Agent 安装报告中，证明服务列表 API 能支撑售后定位。这个门禁用于证明 Agent 已经把硬件指标、服务状态和运维摘要上报到控制台，而不只是底层命令能看到加速器。

因此，`p0-field-runner.sh` 会先校验 `EXPECTED_NODES`、`EXPECTED_GPU_NODES` 和 `EXPECTED_NPU_NODES` 是否为合法整数，其中 `EXPECTED_NODES` 必须大于 0。`STRICT_SITE=1` 且执行阶段包含 `evidence` 时，`WORKSTATION_TOKEN` 是必填输入；未提供时会立即失败并写入 `p0-field-run-report.md`，避免跑完后才发现 `api-nodes.json` 缺失。若 `STRICT_SITE=1` 且执行阶段包含 `verify`，`INSTALL_EVIDENCE_DIR`、`AGENT_INSTALL_EVIDENCE_DIRS` 和 `P0_ACCEPTANCE_REPORT_FILE` 也会被前置校验；缺少主控安装证据目录、`EXPECTED_NODES` 对应的子节点 Agent 安装证据目录，或已签核验收报告未提供时，执行器会立即失败并在报告中标出缺失项。

如果现场已经在 Windows 控制面或 Windows Agent 上执行过 `scripts/p0-windows-preflight.ps1`，把生成目录传给 `WINDOWS_PREFLIGHT_DIR`，执行器会在最终 `npm run p0:verify` 阶段自动追加 `--windows-preflight-dir`。

`p0-acceptance-report.md` 不是单纯的占位文件。`collect-p0-evidence.sh` 会生成带 `- [ ]` 的 Go/No-Go 手工判定清单，现场负责人需要根据真实截图、API 输出和命令证据逐项改成 `- [x]`。报告必须覆盖主控安装、3 台子节点、GPU runtime、首页 API、服务列表 API、Ollama、OpenWebUI、BGE、服务资源占用、UI 截图和异常演练等关键手工验收项，不能只写一个笼统的 Go 结论。报告还必须写明 `试点 MVP Go/No-Go：Go`、真实 `签核人` 和真实 `签核日期`；`待填写`、`待判定`、`TBD`、`N/A` 等占位值必须替换。strict-site 门禁会拒绝任何仍包含未勾选项、缺少关键验收项、缺少 Go 结论、缺少签核字段或保留占位签核值的报告，避免证据包齐了但人工验收结论没有闭合。若要用 `p0-field-runner.sh` 一次跑到最终 `verify`，应先准备已签核报告并设置 `P0_ACCEPTANCE_REPORT_FILE`；单独执行门禁时也可以追加 `--acceptance-report-file <file>`。

strict-site 还要求证据目录包含 4 张非空控制台截图：`ui-dashboard-overview.png`、`ui-nodes-list.png`、`ui-services-list.png`、`ui-failure-drill.png`。这 4 张图分别对应首页总览、节点列表、服务列表和异常演练可见性；文件必须是真实 PNG/JPEG 图片，不能用文本说明改名成 `.png` 替代。`collect-p0-evidence.sh` 会在报告里列出文件名，但截图本身需要现场人工保存。若使用 `p0-field-runner.sh`，可以把这 4 张图放入独立目录并设置 `UI_SCREENSHOT_DIR=<dir>`，执行器会在 verify 前复制到证据目录。

执行器默认会把输出归档到：

- `preflight-<role>/`
- `p0-evidence/`
- `p0-acceptance-check.txt`
- `failure-drill/`
- `troubleshooting-bundle/`
- `p0-evidence-gap-report.md`
- `p0-field-run-report.md`

默认异常演练仍使用 `CONFIRM_FAILURE_DRILL=0` 的安全模式，不会主动停止 Agent 或缩容服务。需要做影响服务的演练时，先确认现场窗口，再设置 `CONFIRM_FAILURE_DRILL=1`、`NODE_NAME` 和 `SERVICE_NAME`。

可在主节点执行 P0 冒烟验收脚本，统一检查控制面、k3s 节点、GPU capacity 和已部署服务入口：

```bash
CONTROL_PLANE_URL=http://<master-ip>:63382 \
EXPECTED_NODES=4 \
EXPECTED_GPU_NODES=1 \
WORKSTATION_TOKEN=<admin-session-token> \
OLLAMA_URL=http://<node-ip>:11434 \
OLLAMA_MODEL=llama3.1:8b \
OPENWEBUI_URL=http://<node-ip>:3000 \
EMBEDDING_URL=http://<node-ip>:8000 \
RERANK_URL=http://<node-ip>:8001 \
bash scripts/p0-acceptance-check.sh
```

脚本会执行：

- Ollama `/api/tags` 健康访问。
- 如传入 `OLLAMA_MODEL`，执行一次 `/api/generate`。
- OpenWebUI `/health` 检查。
- OpenWebUI 模型调用证据归档。完成一次 WebUI 对话后，把截图说明、浏览器响应摘要或 API 记录保存为 `openwebui-model-call.txt`，并在采集时通过 `OPENWEBUI_MODEL_CALL_FILE=<file>` 传入。
- Embedding `/health` 和 `/v1/embeddings` 样例请求。
- Rerank `/health` 和 `/v1/rerank` 样例请求。

如果暂未部署某个服务，可先不传对应 URL，脚本会跳过该项并输出 warning。试点验收报告中需要记录跳过原因。若 Ollama 已部署但尚未拉取模型，可以先不传 `OLLAMA_MODEL`，待模型拉取完成后再补跑该项。

完成演练后，建议执行现场证据采集脚本，将验收材料落盘：

```bash
CONTROL_PLANE_URL=http://<master-ip>:63382 \
EXPECTED_NODES=4 \
EXPECTED_GPU_NODES=1 \
WORKSTATION_TOKEN=<admin-session-token> \
OLLAMA_URL=http://<node-ip>:11434 \
OLLAMA_MODEL=llama3.1:8b \
OPENWEBUI_URL=http://<node-ip>:3000 \
OPENWEBUI_DEPLOYMENT=<openwebui-deployment-name> \
OPENWEBUI_MODEL_CALL_FILE=exports/openwebui-model-call.txt \
EMBEDDING_URL=http://<node-ip>:8000 \
RERANK_URL=http://<node-ip>:8001 \
EVIDENCE_DIR=exports/p0-evidence-$(date +%Y%m%d-%H%M%S) \
bash scripts/collect-p0-evidence.sh
```

脚本会生成 `p0-acceptance-report.md`，并保存 `/healthz`、`kubectl get nodes -o wide`、`kubectl describe nodes`、`nvidia-smi`、`gpu-runtime-preflight.txt`、P0 冒烟脚本输出、服务健康检查结果、Ollama 生成结果、OpenWebUI 的 `OLLAMA_BASE_URL` 环境变量、`openwebui-model-call.txt`、Embedding 响应和 Rerank 响应。该目录就是现场 Go/No-Go 评审的主要证据包。

## 7. 异常演练

完成正常链路验收后，执行异常演练脚本生成标准化证据包。默认模式不会停止 Agent 或缩容服务，只会采集基线、生成手工步骤和报告模板：

```bash
WORKSTATION_TOKEN=<admin-session-token> \
FAILURE_DRILL_DIR=exports/p0-failure-drill-$(date +%Y%m%d-%H%M%S) \
bash scripts/p0-failure-drill.sh
```

确认现场允许执行影响服务的演练后，再显式开启：

```bash
CONTROL_PLANE_URL=http://<master-ip>:63382 \
WORKSTATION_TOKEN=<admin-session-token> \
NODE_NAME=<worker-node-name> \
SERVICE_NAME=<deployment-name> \
CONFIRM_FAILURE_DRILL=1 \
bash scripts/p0-failure-drill.sh
```

脚本会采集：

- `/api/v1/dashboard/overview`
- `/api/v1/services`
- `kubectl get nodes -o wide`
- `kubectl get pods -n workstation-system -o wide`
- `kubectl get events -n workstation-system --sort-by=.lastTimestamp`
- `failure-drill-report.md`

节点离线演练需要在目标子节点手工执行：

```bash
sudo systemctl stop workstation-cfn-agent
```

恢复：

```bash
sudo systemctl start workstation-cfn-agent
```

节点离线演练完成后，必须在异常演练目录补充 `node-offline-evidence.txt`。该文件可以是控制台 API 输出、截图说明或手工观察记录，但必须包含节点名，以及 `offline`、`离线`、`NotReady` 或心跳超时等线索。strict-site 门禁会校验该文件，避免只写“已演练”但没有节点离线证据。

服务健康失败演练会在确认模式下对指定 Deployment 执行：

```bash
kubectl scale deployment <deployment-name> -n workstation-system --replicas=0
kubectl rollout status deployment <deployment-name> -n workstation-system --timeout=60s
```

脚本随后会尝试恢复：

```bash
kubectl scale deployment <deployment-name> -n workstation-system --replicas=1
kubectl rollout status deployment <deployment-name> -n workstation-system --timeout=300s
```

部署失败演练建议在控制台创建一个故意失败的部署，例如不存在的镜像 tag 或错误端口配置，验收任务失败、服务错误信息、首页异常摘要是否可见。

也可以让异常演练脚本自动创建一个故意镜像拉取失败的 Deployment，采集 rollout、describe、pods、events 和控制台 API 后自动清理：

```bash
CONTROL_PLANE_URL=http://<master-ip>:63382 \
WORKSTATION_TOKEN=<admin-session-token> \
CONFIRM_FAILURE_DRILL=1 \
ENABLE_DEPLOYMENT_FAILURE_DRILL=1 \
FAILURE_DEPLOYMENT_NAME=workstation-cfn-p0-imagepull-failure \
bash scripts/p0-failure-drill.sh
```

该演练使用不存在的镜像 `workstation-cfn/p0-intentional-image-pull-failure:missing`，预期 rollout 失败并在事件中出现镜像拉取失败线索。脚本结束时会执行：

```bash
kubectl delete deployment workstation-cfn-p0-imagepull-failure -n workstation-system --ignore-not-found=true
```

## 8. 证据门禁

完成 P0 冒烟验收和异常演练后，执行证据校验门禁。若异常演练证据和 P0 证据放在同一目录：

```bash
npm run p0:verify -- exports/p0-evidence-<timestamp>
```

若异常演练证据单独存放：

```bash
npm run p0:verify -- exports/p0-evidence-<timestamp> --failure-drill-dir exports/p0-failure-drill-<timestamp>
```

若预检证据单独存放：

```bash
npm run p0:verify -- exports/p0-evidence-<timestamp> \
  --preflight-dir exports/preflight-control-plane-<timestamp> \
  --preflight-dir exports/preflight-gpu-<timestamp>
```

若预检、异常演练和 P0 证据都单独存放：

```bash
npm run p0:verify -- exports/p0-evidence-<timestamp> \
  --failure-drill-dir exports/p0-failure-drill-<timestamp> \
  --preflight-dir exports/preflight-control-plane-<timestamp> \
  --preflight-dir exports/preflight-gpu-<timestamp>
```

若同时归档了排障证据包：

```bash
npm run p0:verify -- exports/p0-evidence-<timestamp> \
  --failure-drill-dir exports/p0-failure-drill-<timestamp> \
  --troubleshooting-dir exports/troubleshooting-bundle-<timestamp> \
  --preflight-dir exports/preflight-control-plane-<timestamp> \
  --preflight-dir exports/preflight-gpu-<timestamp>
```

若现场包含 Windows 控制面或 Windows Agent 预检证据：

```bash
npm run p0:verify -- exports/p0-evidence-<timestamp> \
  --failure-drill-dir exports/p0-failure-drill-<timestamp> \
  --preflight-dir exports/preflight-control-plane-<timestamp> \
  --preflight-dir exports/preflight-gpu-<timestamp> \
  --windows-preflight-dir exports/p0-windows-preflight-<timestamp>
```

若需要把主控安装证据纳入最终门禁：

```bash
npm run p0:verify -- exports/p0-evidence-<timestamp> \
  --install-evidence-dir /var/lib/workstation-cfn/install-evidence
```

若需要把门禁失败项归档成缺口报告：

```bash
npm run p0:verify -- exports/p0-evidence-<timestamp> \
  --strict-site \
  --failure-drill-dir exports/p0-failure-drill-<timestamp> \
  --preflight-dir exports/preflight-control-plane-<timestamp> \
  --preflight-dir exports/preflight-gpu-<timestamp> \
  --troubleshooting-dir exports/troubleshooting-bundle-<timestamp> \
  --install-evidence-dir /var/lib/workstation-cfn/install-evidence \
  --agent-install-evidence-dir exports/agent-install-evidence-gpu-01 \
  --agent-install-evidence-dir exports/agent-install-evidence-cpu-01 \
  --agent-install-evidence-dir exports/agent-install-evidence-cpu-02 \
  --gap-report exports/p0-evidence-gap-report.md
```

该门禁会检查：

- `healthz.json` 包含控制面和 k3s 状态。
- `kubectl-nodes-wide.txt` 至少有 4 个 Ready 节点。
- `kubectl-describe-nodes.txt` 至少有 1 个 `nvidia.com/gpu` capacity。
- `nvidia-smi.txt` 包含 NVIDIA 驱动输出。
- `gpu-runtime-preflight.txt` 在 `EXPECTED_GPU_NODES>0` 时必须包含 GPU runtime 预检完成摘要、`nvidia-smi`、`nvidia.com/gpu` 和 NVIDIA device plugin 线索，并且 failure 数为 0。
- `api-nodes.json` 在 `EXPECTED_GPU_NODES>0` 且 strict-site 模式下必须包含控制台 API 可见的 GPU 指标：型号、显存总量/已用显存、利用率、温度和驱动版本；该节点名还必须出现在 Ready 节点列表和 Agent 安装报告中。
- 如果设置 `EXPECTED_NPU_NODES>0`，`npu-runtime-preflight.txt` 显示 0 failure，`npu-smi.txt` 包含 Huawei Ascend NPU 输出，节点 capacity 中有 NPU 资源线索，并且 `api-nodes.json` 包含控制台 API 可见的 NPU 指标：型号、内存/显存总量、已用内存/显存、利用率和温度；该节点名还必须出现在 Ready 节点列表和 Agent 安装报告中。
- strict-site 模式下，`service-resource-usage.txt` 必须包含 Ollama、OpenWebUI、BGE 的 CPU/内存指标；GPU 场景还必须包含 `nvidia.com/gpu` 分配线索。
- strict-site 模式下，`api-services.json` 必须包含 Ollama、OpenWebUI、BGE 的状态、健康、节点、镜像和端口数据；每个服务所属节点名还必须出现在 Ready 节点列表和 Agent 安装报告中。
- strict-site 模式下，`ollama-rollout.txt` 必须包含 rollout 成功线索和 `ollama` 工作负载名，`ollama-service.txt` 必须包含 `ollama` Service 名称和 11434 端口。
- `ollama-generate.json` 包含一次真实模型响应。
- strict-site 模式下，`openwebui-rollout.txt` 必须包含 rollout 成功线索和 `openwebui`/`open-webui` 工作负载名，`openwebui-service.txt` 必须包含对应 Service 名称和 HTTP 端口。
- `openwebui-health.txt` 存在。
- `openwebui-ollama-env.txt` 中的 `OLLAMA_BASE_URL` 指向平台内 Ollama 的 k3s Service DNS，格式应包含 `.svc.cluster.local`。
- strict-site 模式下，`openwebui-model-call.txt` 必须存在，并包含 response、assistant、HTTP 200、模型响应、回复、成功等有效模型调用线索。
- `embedding-health.txt + embedding-response.json` 或 `rerank-health.txt + rerank-response.json` 至少一组包含有效 BGE 响应；Embedding 响应需要非空数值向量，Rerank 响应需要非空结果和数值分数。
- strict-site 模式下，通过验收的 BGE 服务还必须包含对应 `bge-embedding-rollout.txt + bge-embedding-service.txt` 或 `bge-rerank-rollout.txt + bge-rerank-service.txt`，且文件内容必须包含 `bge-embedding` 或 `bge-rerank` 工作负载/Service 名称。
- `failure-drill-report.md` 覆盖节点离线、部署失败、服务健康失败三类异常。
- strict-site 模式下，异常演练目录还必须包含 `node-offline-evidence.txt`、`deployment-failure-rollout.txt`、`deployment-failure-events.txt`、`after-deployment-failure-dashboard-overview.json`、`after-health-failure-dashboard-overview.json`、`after-health-failure-services.json` 和 `after-health-failure-events.txt`，并且这些文件需要包含对应异常线索；其中两个 dashboard overview 文件必须包含对应 dashboard incident，不能只是空 `incidents: []`。
- control-plane 预检报告存在且失败项为 0。
- GPU 或 worker 预检报告存在且失败项为 0。
- strict-site 模式下，`install-report.md` 必须包含 `Elapsed seconds <= 1800`，用于证明主节点 30 分钟内完成安装。
- strict-site 模式下，`kubectl-nodes-wide.txt` 必须包含至少 1 个 Ready 的 `control-plane` 或 `master` 节点，并满足 `EXPECTED_NODES` 对应的 Ready 总数。
- strict-site 模式下，至少 3 份来自不同 `Node name` 的 `agent-install-report.md` 必须包含 `Agent registration: passed`、`k3s worker join: passed` 和 `Elapsed seconds <= 600`，且这些 `Node name` 必须出现在 `kubectl-nodes-wide.txt` 的 Ready 节点列表中，用于证明 3 台真实子节点 10 分钟内完成接入并加入 k3s。
- `p0-acceptance-report.md` 已生成，Go/No-Go 手工判定项全部勾选，且覆盖主控安装、3 台子节点、GPU runtime、首页 API、服务列表 API、Ollama、OpenWebUI、BGE、服务资源占用、UI 截图和异常演练。
- 如果提供 `--troubleshooting-dir`，排障证据包必须包含 `troubleshooting-report.md`、`healthz.json`、`kubectl-events-all.txt` 和 token 脱敏证明。
- 如果提供 `--windows-preflight-dir`，Windows 预检证据包必须包含 `p0-windows-preflight-report.md`，并且 `Failure count` 为 0。
- 如果提供 `--install-evidence-dir`，安装证据必须包含 `install-report.md`、`healthz.json`，并包含 Linux `workstation-cfn.status.txt` 或 Windows `workstation-cfn-task.txt`。
- 如果提供 `--gap-report`，无论门禁通过或失败，都会生成 Markdown 格式的证据缺口报告，用于归档通过项、阻塞项和下一步修复动作；报告会按失败类型提示重新执行 `p0-site-preflight.sh`、`collect-p0-evidence.sh`、`p0-acceptance-check.sh`、`p0-failure-drill.sh` 或 `collect-troubleshooting-bundle.sh`。
- 如果提供 `--strict-site`，最终门禁会强制要求 `--install-evidence-dir`、子节点 Agent 安装证据、`--troubleshooting-dir`，并在 `EXPECTED_GPU_NODES>0` 时强制要求 GPU 角色预检报告和 `gpu-runtime-preflight.txt`，避免用普通 worker 预检或单独的 `nvidia-smi` 输出替代 GPU runtime 现场验收。

只有该命令返回通过，才能把现场证据包提交为试点 MVP Go 评审材料。

## 9. 交付产物

试点结束后需归档：

- 控制台首页截图。
- 节点列表与 GPU 节点详情截图。
- 服务列表与服务详情截图。
- `kubectl get nodes -o wide` 输出。
- `kubectl get pods -n workstation-system -o wide` 输出。
- `gpu-runtime-preflight.txt`，即 `scripts/gpu-runtime-preflight.sh` 的归档输出。
- `scripts/collect-p0-evidence.sh` 生成的证据目录。
- `openwebui-ollama-env.txt`，证明 OpenWebUI 默认连接平台内 Ollama。
- `openwebui-model-call.txt`，证明 OpenWebUI 已完成一次真实模型调用。
- `scripts/p0-failure-drill.sh` 生成的异常演练证据目录。
- `scripts/collect-troubleshooting-bundle.sh` 生成的排障证据目录。
- `scripts/p0-field-runner.sh` 生成的 `p0-field-run-report.md`。
- `npm run p0:verify -- <evidence-dir>` 输出。
- `scripts/p0-site-preflight.sh` 生成的主节点、worker、GPU 节点预检报告。
- 异常演练截图。
- 问题清单与修复结论。
