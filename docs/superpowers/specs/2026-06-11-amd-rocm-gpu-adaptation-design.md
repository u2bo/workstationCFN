# AMD ROCm GPU 适配设计

日期：2026-06-11
状态：已确认，进入实施
适用范围：WorkstationCFN Agent、节点资源采集、算力池化、K3s 任务调度、节点预检与 MVP 验收

## 1. 背景

联想 workstation 场景明确要求支持 AMD GPU。当前平台已经具备 NVIDIA GPU 和 Huawei Ascend NPU 的第一版采集与展示能力，但 AMD GPU 只停留在模型预留阶段：

- Agent 加速器采集只调用 `nvidia-smi` 和 `npu-smi`。
- K3s Job Manifest 的 GPU 资源名写死为 `nvidia.com/gpu`。
- 算力池资源模型有 `vendor`、`runtime_resource_name` 字段，但 fallback 仍默认 NVIDIA。
- 预检脚本只覆盖 NVIDIA GPU runtime，不覆盖 ROCm、`/dev/kfd`、`/dev/dri` 和 AMD device plugin。

因此 AMD GPU 需要作为独立 Phase 补齐，避免继续把“GPU”默认等同于 NVIDIA。

## 2. 目标

1. Linux AMD GPU 节点可以被 Agent 自动识别并上报结构化加速器信息。
2. 算力池和节点详情可以展示 AMD GPU 厂商、型号、显存、利用率、温度、功耗、功耗上限、风扇、驱动和 ROCm runtime 信息。
3. 任务调度不再写死 `nvidia.com/gpu`，支持按任务、算力池或默认规则生成 AMD runtime resource name。
4. Linux 预检脚本可以判断 AMD GPU 节点是否具备 ROCm 与 K3s 调度条件。
5. Linux 硬件拓扑采集把 AMD GPU 的 `pci_bus_id` 纳入 GPU/NIC 同 NUMA 关系计算。
6. MVP 验收文档和证据门禁纳入 AMD GPU worker 验收路径。

## 3. 非目标

第一阶段不做：

- Windows AMD GPU 作为 K3s GPU worker 的调度闭环。
- ROCm 容器镜像兼容性矩阵。
- 多 AMD GPU 型号性能等价换算。
- MIG 类似的细粒度切分能力。
- 自动安装 AMD ROCm driver 或 AMD device plugin。

Windows 节点本阶段只做基础识别和展示；调度闭环以 Linux ROCm worker 为准。

## 4. 方案选择

采用 **Linux AMD ROCm 完整闭环 + Windows AMD 基础采集展示**。

原因：

- Linux ROCm + K3s 是生产调度闭环的最小可控路径。
- AMD 官方 Kubernetes device plugin 通常通过扩展资源名暴露 GPU，平台应以 runtime resource name 抽象接入，而不是硬编码某个厂商。
- Windows workstation 更适合第一阶段作为管理视图，不宜承诺 K3s GPU 调度。

## 5. 核心行为

### 5.1 Agent AMD 采集

Linux Agent 按优先级尝试：

1. `amd-smi`
2. `rocm-smi`

采集输出归一为平台加速器对象：

```json
{
  "type": "gpu",
  "vendor": "AMD",
  "model": "AMD Instinct MI210",
  "device_index": 0,
  "uuid": "GPU-...",
  "pci_bus_id": "00000000:65:00.0",
  "memory_total_bytes": 68719476736,
  "memory_used_bytes": 2147483648,
  "utilization_percent": 35,
  "temperature_celsius": 61,
  "power_watts": 180,
  "power_limit_watts": 300,
  "fan_speed_percent": 42,
  "driver_version": "amdgpu",
  "runtime_version": "ROCm 6.x",
  "runtime_resource_name": "amd.com/gpu"
}
```

如果命令不存在或输出不可解析，Agent 不伪造 AMD GPU 数据，只保持空加速器列表并依赖预检报告指出缺口。

### 5.2 资源模型归一

算力池资源模型继续使用现有字段：

- `accelerators[].type`
- `accelerators[].vendor`
- `accelerators[].runtime_resource_name`
- `runtime_resources`
- `gpu_count`
- `gpu_memory_bytes`

归一规则：

- `vendor=AMD` 或 `vendor=amd` 的 GPU 默认 `runtime_resource_name=amd.com/gpu`。
- `vendor=NVIDIA` 或旧的 `type=nvidia_gpu` 默认 `runtime_resource_name=nvidia.com/gpu`。
- Agent 明确上报 `runtime_resource_name` 时优先使用上报值。
- 算力池配置 `resource_mapping.gpu_runtime_resource_name` 可覆盖默认值。

### 5.3 K3s Job 调度

任务 Manifest 生成 GPU limit 时按以下优先级选择资源名：

1. 任务资源请求中的 `gpu_runtime_resource_name`。
2. RunSpec 上下文中的 `GPUResourceName`。
3. 算力池资源映射中的 `gpu_runtime_resource_name`。
4. 默认 `nvidia.com/gpu`。

AMD 算力池应配置为：

```json
{
  "resource_mapping": {
    "gpu_runtime_resource_name": "amd.com/gpu"
  }
}
```

生成 Manifest 示例：

```yaml
resources:
  limits:
    amd.com/gpu: 1
```

### 5.4 预检和安装报告

新增 AMD runtime 预检能力：

- `amd-smi` 或 `rocm-smi` 是否可用。
- `/dev/kfd` 是否存在。
- `/dev/dri` 是否存在。
- `rocminfo` 是否可用，能用则采集 ROCm 证据。
- `kubectl get nodes` 是否能看到 `amd.com/gpu` capacity。
- AMD device plugin Pod 是否存在。

预检脚本不自动修复系统，只输出清晰的 pass/fail/warn 和证据文件。

### 5.6 硬件拓扑对齐

Linux `HardwareTopology` 不再只使用 `nvidia-smi` 结果生成设备链路，而是使用统一 `Accelerators()` 结果。只要 AMD GPU 采集结果包含 `pci_bus_id`，就会复用现有 PCIe/NUMA 逻辑生成 `accelerator -> network_interface` 的 `same_numa_node` 链路。

本阶段只对标 NVIDIA 当前已经实现的 PCIe/NUMA 链路能力，不新增 NVLink、`nvidia-smi topo -m` 等更深拓扑矩阵能力。

### 5.5 前端体验

算力池创建/编辑中的 GPU Runtime 资源名提供快捷选项：

- NVIDIA：`nvidia.com/gpu`
- AMD ROCm：`amd.com/gpu`
- 自定义

节点详情、算力池详情和资源拓扑复用现有 accelerator 展示，只要求能正确显示 `vendor=AMD` 和 `runtime_resource_name=amd.com/gpu`。

## 6. 数据与 API

第一阶段不新增数据库字段。

复用现有：

- 节点加速器 JSON 上报。
- 算力池 `resource_mapping_json`。
- 任务 `resource_request_json`。

需要补充的 API 合约：

- `resource_request.gpu_runtime_resource_name`
- `compute_pool.resource_mapping.gpu_runtime_resource_name`
- `accelerators[].runtime_resource_name`

## 7. 验收标准

1. Agent 单元测试覆盖 `amd-smi` 和 `rocm-smi` 样例解析。
2. `Accelerators()` 聚合结果包含 AMD GPU 采集器。
3. 算力池资源模型能把 AMD GPU 归一为 `gpu_count`、`gpu_memory_bytes` 和 `runtime_resources["amd.com/gpu"]`。
4. 任务 Manifest 可以生成 `amd.com/gpu`，同时 NVIDIA 默认行为保持不变。
5. AMD runtime 预检脚本在无 AMD 环境下能给出明确失败/警告，不假成功。
6. 前端算力池配置可选择 AMD ROCm runtime resource name。
7. AMD GPU 拓扑链路测试覆盖 PCIe bus + NUMA 同节点关系。
8. P0 证据采集和 `verify-p0-evidence.cjs` 支持 `GPU_VENDOR=amd` / `--gpu-vendor amd`，接受 `amd.com/gpu`、`amd-smi.txt` 或 `rocm-smi.txt`。
9. 文档明确 AMD 是受支持路径，但 Linux worker 调度闭环优先，Windows 仅基础采集展示。

## 8. 风险与边界

- AMD ROCm 工具输出版本差异较大，解析器必须宽容字段缺失，但不能伪造成功。
- K3s 是否能调度 AMD GPU 取决于节点是否安装 AMD device plugin 并暴露 `amd.com/gpu`。
- 任务镜像必须是 ROCm 兼容镜像，否则即使调度成功也可能运行失败。
- Windows AMD GPU 不作为本 Phase 调度验收目标，避免给交付制造错误承诺。
