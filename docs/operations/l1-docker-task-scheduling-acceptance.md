# L1 Docker/k3d 任务调度模拟验收

本文档用于在没有真实 Linux worker、真实 GPU/NPU 设备时，对 WorkstationCFN 的任务调度链路做本机模拟验收。

## 验收分层

**L1：本机 Docker/k3d 模拟验收**

目标是验证平台任务调度的核心软件链路：控制台健康、k3d/kubectl 可访问、任务模板可读、调度预检可执行、任务可选提交、任务详情/日志/资源预留接口可读。

**L2：真实 Linux worker 验收**

目标是验证真实节点接入、Agent、k3s worker、Job/Pod 生命周期、日志回写、状态回写和资源释放。

**L3：真实 GPU/NPU 验收**

目标是验证 NVIDIA/Ascend 等真实加速器、device plugin、驱动/runtime、模型镜像、显存/温度/利用率采集和真实模型任务。

L1 不替代真实硬件验收，也不替代最终交付验收。

## 前置条件

本机需要具备：

- Docker Desktop 或 Docker Engine
- k3d
- kubectl
- curl
- 已启动 WorkstationCFN 控制台，默认地址为 `http://localhost:63382`

如需执行认证 API 和任务预检，需要提供 `WORKSTATION_TOKEN`。

## 快速执行

只做 dry-run，不访问本机 Docker/k3d/API：

```bash
L1_DRY_RUN=1 npm run l1:task-scheduling
```

执行基础 L1 检查，但不创建任务：

```bash
npm run l1:task-scheduling
```

带 token 执行任务模板、总览、预检等 API 检查：

```bash
WORKSTATION_TOKEN=<access-token> npm run l1:task-scheduling
```

带 token 并真实提交一个 CPU 小任务：

```bash
WORKSTATION_TOKEN=<access-token> L1_SUBMIT_TASK=1 npm run l1:task-scheduling
```

## 常用环境变量

| 变量 | 默认值 | 说明 |
|---|---|---|
| `CONTROL_PLANE_URL` | `http://localhost:63382` | 控制台地址 |
| `WORKSTATION_TOKEN` | 空 | 访问认证 API 的 Bearer token |
| `L1_RUN_DIR` | `exports/l1-task-scheduling-<timestamp>` | 证据输出目录 |
| `L1_DRY_RUN` | `0` | 为 `1` 时只记录命令，不执行检查 |
| `L1_SUBMIT_TASK` | `0` | 为 `1` 时创建一个任务 |
| `L1_TASK_TEMPLATE_ID` | `ctpl_ocr_batch` | 默认使用 CPU OCR 批处理模板，避免依赖 GPU |
| `L1_TASK_NAME` | `l1-docker-scheduling-smoke` | 创建任务名称 |
| `L1_TASK_DEVICE_TYPE` | `cpu` | 任务设备类型 |
| `L1_TASK_CPU_CORES` | `1` | 任务 CPU 请求 |
| `L1_TASK_MEMORY_GB` | `1` | 任务内存请求 |
| `L1_K3D_CLUSTER_NAME` | 空 | 可选，指定后额外导出 k3d kubeconfig |
| `L1_KUBECONFIG` | 空 | 可选，指定 kubectl 使用的 kubeconfig；不填时沿用当前 `KUBECONFIG` 或默认配置 |

## 证据文件

脚本会生成 `l1-task-scheduling-report.md`，并尽量采集：

- `dependency-checks.txt`
- `healthz.json`
- `docker-version.txt`
- `k3d-clusters.txt`
- `kubectl-nodes-wide.txt`
- `kubectl-pods-all-wide.txt`
- `kubectl-events-all.txt`
- `compute-task-payload.json`
- `api-compute-task-templates.json`
- `api-compute-tasks-overview.json`
- `api-compute-task-validate.json`
- `api-compute-task-create.json`
- `api-compute-task-detail.json`
- `api-compute-task-logs.json`
- `api-compute-reservations-before.json`
- `api-compute-reservations-after.json`

## Go / No-Go

L1 Go 建议满足：

- 控制台 `/healthz` 可访问。
- Docker/k3d/kubectl 均可用。
- `kubectl get nodes -o wide` 可返回节点。
- 任务模板、任务总览、资源预留接口可访问。
- 调度预检接口可执行，并返回明确可行或不可行原因。
- 如果开启 `L1_SUBMIT_TASK=1`，任务创建后可读取详情、日志接口和资源预留快照。

L1 No-Go 包括：

- 控制台不可访问。
- k3d/kubectl 不可用。
- 调度预检接口失败且无明确错误。
- 任务创建成功后无法读取详情。

## 常见环境问题

如果 `docker version` 只显示 Client 或提示 named pipe 权限问题，说明当前命令环境无法访问 Docker Desktop Linux Engine，需要在有权限的终端执行。

如果 `kubectl get nodes -o wide` 提示 `x509: certificate signed by unknown authority`，通常是当前 kubeconfig 指向了旧的 k3s/k3d 证书。可以重新导出 k3d kubeconfig，或显式设置：

```bash
L1_KUBECONFIG=<kubeconfig-path> npm run l1:task-scheduling
```

Windows PowerShell 可使用：

```powershell
$env:L1_KUBECONFIG = "<kubeconfig-path>"
npm run l1:task-scheduling
```

## 已知限制

- L1 只能证明软件链路基本可用，不证明真实 Linux worker 的稳定性。
- L1 不验证真实 GPU/NPU 调度、驱动、显存、温度、利用率和 device plugin。
- L1 不验证多物理节点网络、DNS、镜像仓库速度、存储挂载和离线安装包。
- 默认不创建任务，避免在开发环境留下额外 Job；需要完整闭环时显式设置 `L1_SUBMIT_TASK=1`。
