# 资源采集 Phase 2：硬件拓扑与能耗温度闭环设计

日期：2026-06-08
状态：已实现，Phase 2 最小闭环完成
适用范围：WorkstationCFN Agent、节点管理、资源拓扑、算力池化、调度预留、运维告警

## 1. 背景

当前平台已经完成了节点接入、心跳、基础资源采集、GPU/NPU 基础指标上报、节点详情展示、算力池化和资源拓扑的第一版能力。现有资源采集可以支撑 MVP 演示中的“哪台节点在线、CPU/内存/磁盘/GPU/NPU 是否可见、加速卡利用率和温度是否可看”的基础场景。

但对照联想 Workstation 算力管理需求，资源采集还没有形成完整闭环，主要差在两类能力：

1. **拓扑信息采集**：采集 GPU 与 CPU、NUMA、PCIe、网卡和高速网络的关系，为拓扑感知调度预留数据。
2. **能耗与温度墙监测**：展示 GPU 功耗、温度、风扇和节点能耗，用于容量判断和安全运维。

当前系统中的“资源拓扑”页面是平台对象拓扑，展示算力池、节点、服务、任务、队列、额度、告警之间的关系，不等同于硬件拓扑。硬件拓扑需要由 Agent 在节点本地采集并上报，再由控制面进行存储、API 输出、页面展示和后续调度消费。

### 1.1 实施结果更新

截至 2026-06-08，本设计中的 Phase 2 最小闭环已落地：

- Agent 已上报网络收发指标 `network_rx_bytes`、`network_tx_bytes`。
- NVIDIA 加速器已扩展 `pci_bus_id`、`numa_node`、`fan_speed_percent`、`power_limit_watts`、`energy_joules` 等字段。
- 后端已新增并写入 `node_hardware_topology_snapshots`、`node_network_interfaces`、`node_device_links`。
- 节点详情已展示 network、能耗温度、PCI、NUMA、网卡和设备关系。
- 资源拓扑与算力池已展示 hardware topology readiness、高速网卡和 RDMA 摘要。
- 首页总览已展示硬件风险数量，并将温度、功耗和硬件拓扑采集失败作为运维可见信号。
- 本阶段仍不启用基于 hardware topology 的硬调度、抢占、迁移或自动亲和绑定。

## 2. 当前能力判断

### 2.1 已经实现

| 能力 | 当前状态 | 说明 |
|---|---|---|
| CPU 使用率 | 已实现 | Linux 基于 `/proc/loadavg`，Windows 基于 WMI/CIM |
| 内存使用量 | 已实现 | Linux `/proc/meminfo`，Windows `Win32_OperatingSystem` |
| 磁盘使用量 | 已实现 | Linux `df`，Windows 系统盘 CIM |
| NVIDIA GPU 发现 | 已实现 | `nvidia-smi --query-gpu` |
| GPU 显存 | 已实现 | 总显存、已用显存 |
| GPU 利用率 | 已实现 | `utilization.gpu` |
| GPU 温度 | 已实现 | `temperature.gpu` |
| GPU 功耗 | 已实现 | `power.draw` |
| GPU 风扇 | 已实现 | `fan_speed_percent` 来自 `fan.speed`，采集不到时保持 null |
| GPU 功率上限 | 已实现 | `power_limit_watts` 来自 `power.limit`，用于判断是否接近功耗墙 |
| GPU PCI/NUMA 字段 | 已实现 | `pci_bus_id`、`numa_node`、`vbios_version`、`compute_mode`、`mig_mode` |
| Huawei Ascend NPU 试点采集 | 已实现第一版 | 基于 `npu-smi info` 解析 |
| 加速器存储 | 已实现 | `accelerators` 和 `accelerator_metrics` |
| 节点详情加速器展示 | 已实现 | 显示型号、显存、利用率、温度、功耗、风扇、功率上限、PCI、NUMA、驱动、runtime |
| 网络流量闭环 | 已实现 | Agent 上报并由后端写入 `network_rx_bytes/network_tx_bytes` |
| 硬件拓扑快照 | 已实现 | `node_hardware_topology_snapshots` 保存 status、summary、raw evidence |
| 网卡清单 | 已实现 | `node_network_interfaces` 保存网卡名、MAC、IP、速率、驱动、PCI、NUMA、RDMA、rx/tx |
| 设备关系 | 已实现 | `node_device_links` 保存 GPU/NIC/NUMA 等关系和 distance_score |
| 页面闭环 | 已实现 | 节点详情、资源拓扑、算力池资源模型、首页硬件风险均已消费 hardware topology 数据 |

### 2.2 尚未完全闭环

| 能力 | 当前缺口 | 影响 |
|---|---|---|
| 节点整机能耗 | 未采集 IPMI/Redfish/PDU/CPU RAPL | 暂不能展示节点级功耗和累计能耗 |
| 拓扑感知硬调度 | 仅展示和预留，不参与强制调度决策 | 还不能自动根据 NUMA/PCIe/GPU-NIC 距离做亲和、抢占或迁移 |
| Windows 完整硬件拓扑 | 当前仅基础资源、网卡基础画像和可用 NVIDIA 指标 | Windows 节点不能与 Linux worker 等价验收 hardware topology |
| 多厂商全覆盖 | NVIDIA/Linux 为主，NPU 和其他 GPU/NIC 仍是试点或待扩展 | 生产交付前需要按客户硬件矩阵补采集器和验收样例 |
| 交换机/机架网络拓扑 | 仅采节点本机网卡和设备关系 | 不能表达跨节点链路、交换机、机架级带宽瓶颈 |

## 3. 目标

本阶段目标是把资源采集从“基础监控指标”升级为“可解释的硬件资源画像”。

1. Agent 支持 Linux 优先的硬件拓扑采集，包括 NUMA、PCIe、GPU、网卡和设备关系。
2. Agent 补齐网络流量、GPU 风扇、GPU 功率上限等能耗温度相关指标。
3. 后端建立硬件拓扑与采集状态的数据模型，避免把采集失败静默展示为 0。
4. 节点详情页展示硬件拓扑、网卡、PCIe、NUMA、能耗温度和采集状态。
5. 资源拓扑和算力池化页面展示硬件拓扑摘要，为后续调度预留数据。
6. 第一版只做采集、展示、告警信号和调度预留，不直接启用复杂自动调度。

## 4. 非目标

第一版不做：

- 不做完整 NUMA/PCIe 亲和自动调度。
- 不做 GPU 与 GPU 间复杂性能评分。
- 不做所有厂商 GPU/NPU/网卡兼容。
- 不承诺 Windows 与 Linux 等价采集。
- 不做高频时序监控系统替代 Prometheus。
- 不做训练任务拓扑调度。
- 不做跨节点网络拓扑发现，例如交换机、机架、链路聚合全量拓扑。
- 不在本阶段引入 Slurm、Volcano、Kueue 等成熟批调度系统。

## 5. 已确认方案

采用 **Linux NVIDIA 优先 + 结构化摘要 + 原始证据保留 + 调度预留字段** 的方案。

含义：

- Linux worker 是硬件拓扑采集的主目标。
- NVIDIA GPU 是第一优先级，Huawei Ascend NPU 保持现有试点能力并预留扩展。
- 采集结果分为两层：
  - 结构化字段：用于页面、API、算力池资源模型和后续调度。
  - 原始证据：保留命令输出摘要或 JSON，便于现场排障和验收。
- 采集失败必须有状态和原因，不使用 0 值假装成功。
- 本阶段只让调度器“看得见这些字段”，不直接基于拓扑自动迁移或抢占。

## 6. 采集分层

### 6.1 快速指标层

快速指标随现有 `metrics_interval_seconds` 上报，默认 30 秒。

采集内容：

| 类别 | 指标 |
|---|---|
| CPU | 使用率 |
| 内存 | 总量、已用 |
| 磁盘 | 总量、已用 |
| 网络 | 总接收字节、总发送字节、主要网卡收发速率 |
| GPU/NPU | 利用率、显存使用量、温度、功耗、风扇、功率上限 |

用途：

- 首页、节点列表、节点详情实时状态。
- 告警判断。
- 服务和任务资源占用展示。

### 6.2 拓扑画像层

拓扑画像低频采集，建议：

- Agent 启动后立即采集一次。
- 默认每 10 分钟采集一次。
- 管理员可在节点详情手动触发刷新。

采集内容：

| 类别 | 指标 |
|---|---|
| CPU/NUMA | socket 数、NUMA 节点、CPU 核分布、NUMA 内存 |
| PCIe | PCI Bus ID、设备类别、厂商、型号、链路宽度、链路速率、NUMA node |
| GPU | GPU UUID、PCI Bus ID、NUMA node、MIG 状态、NVLink/拓扑摘要 |
| 网卡 | 名称、MAC、IP、状态、速率、驱动、PCI Bus ID、NUMA node、RDMA/RoCE/IB 能力 |
| 设备关系 | GPU 到 NUMA、NIC 到 NUMA、GPU 到 NIC 距离或同 PCIe root complex |

用途：

- 节点详情硬件拓扑展示。
- 算力池异构资源模型增强。
- 后续拓扑感知调度、网卡亲和、GPU/CPU/NUMA 绑定预留。

### 6.3 诊断证据层

诊断证据按需采集或随拓扑画像附带摘要。

采集内容：

- 命令是否存在。
- 权限是否足够。
- 原始命令输出摘要。
- 采集耗时。
- 采集错误码。
- 采集器版本。

用途：

- 现场验收。
- 售后排障。
- 告警中心和日志中心定位。

## 7. Linux 采集来源

### 7.1 NVIDIA GPU

优先扩展现有 `nvidia-smi` 查询。

建议查询字段：

```text
index
uuid
name
pci.bus_id
memory.total
memory.used
utilization.gpu
temperature.gpu
power.draw
power.limit
fan.speed
driver_version
vbios_version
compute_mode
```

可选增强：

```bash
nvidia-smi topo -m
nvidia-smi nvlink --status
```

如果字段不可用：

- 字段值保持 `null`。
- `collection_status` 标记 `partial`。
- `missing_fields` 写入缺失字段名。

### 7.2 NUMA

优先来源：

```bash
lscpu -J
numactl --hardware
/sys/devices/system/node/
```

采集内容：

- NUMA node ID。
- 每个 NUMA node 的 CPU 核列表。
- 每个 NUMA node 的内存总量和可用量。
- CPU socket、core、thread 摘要。

### 7.3 PCIe

优先来源：

```bash
lspci -Dmm
lspci -Dvmm
/sys/bus/pci/devices/<bus-id>/
```

采集内容：

- PCI Bus ID。
- 设备类型。
- 厂商和型号。
- NUMA node。
- 当前链路速率。
- 当前链路宽度。
- 最大链路速率。
- 最大链路宽度。
- driver。

### 7.4 网卡

优先来源：

```bash
/sys/class/net
ip -j addr
ethtool <iface>
ethtool -i <iface>
cat /sys/class/net/<iface>/statistics/rx_bytes
cat /sys/class/net/<iface>/statistics/tx_bytes
```

采集内容：

- interface name。
- MAC。
- IP 列表。
- up/down。
- link speed。
- duplex。
- mtu。
- driver。
- PCI Bus ID。
- NUMA node。
- rx/tx bytes。
- RDMA/RoCE/IB 能力摘要。

### 7.5 节点整机能耗

第一版作为可选能力，不作为验收硬门槛。

可选来源：

```bash
ipmitool sensor
ipmitool dcmi power reading
redfish API
/sys/class/powercap/intel-rapl
```

策略：

- 有能力就采集。
- 没有能力就标记 `unsupported`。
- 不把 unsupported 展示成 0W。

## 8. Windows 采集范围

Windows 第一版保持基础资源和网卡基础画像，不承诺完整 k3s worker 和硬件拓扑。

Windows 可采集：

- CPU 使用率。
- 内存。
- 系统盘。
- 网卡名称、MAC、IP、状态、速率。
- NVIDIA GPU 基础指标，如果 Windows 上存在 `nvidia-smi`。

Windows 暂不承诺：

- NUMA 与 PCIe 完整拓扑。
- GPU/NIC 距离关系。
- RDMA/RoCE/IB 细节。
- 节点级 IPMI/Redfish 采集。

页面需要显示“Windows 当前支持基础采集，硬件拓扑能力有限”，避免用户误解。

## 9. Agent 设计

### 9.1 Collector 边界

建议在 `internal/agent/collector` 下拆分采集器：

```text
collector/
  resources.go              # 现有 CPU/内存/磁盘/主 IP
  network.go                # 网络流量和网卡基础信息
  nvidia.go                 # GPU 快速指标和 inventory
  ascend.go                 # NPU 快速指标和 inventory
  numa_linux.go             # Linux NUMA
  pcie_linux.go             # Linux PCIe
  topology_linux.go         # Linux 设备关系归一
  hardware_snapshot.go      # 聚合结构
  collection_status.go      # 采集状态和错误归一
```

原则：

- 每个采集器只负责一个硬件领域。
- 命令执行和解析分离，解析函数可单元测试。
- 采集器返回结构化数据和状态，不直接写日志或发 HTTP。
- Agent app 层负责调度采集周期和上报。

### 9.2 上报周期

新增配置：

| 配置 | 默认 | 说明 |
|---|---:|---|
| `metrics_interval_seconds` | 30 | 快速指标 |
| `topology_interval_seconds` | 600 | 硬件拓扑 |
| `topology_collect_on_startup` | true | 启动后立即采集 |
| `topology_command_timeout_seconds` | 10 | 单命令超时 |

### 9.3 失败处理

采集状态枚举：

| 状态 | 含义 |
|---|---|
| `ok` | 完整采集成功 |
| `partial` | 部分字段成功，部分失败 |
| `unsupported` | 当前 OS/硬件/命令不支持 |
| `permission_denied` | 权限不足 |
| `command_missing` | 命令不存在 |
| `timeout` | 命令超时 |
| `failed` | 其他失败 |

失败原则：

- 不吞掉错误。
- 不用 0 表示未知。
- 对用户展示可理解原因。
- 对日志记录可排障原因。

## 10. 数据模型设计

### 10.1 扩展现有 node_metrics

现有表已有字段：

```sql
network_rx_bytes INTEGER
network_tx_bytes INTEGER
```

本阶段补齐：

- Agent 上报。
- 后端写入。
- API 输出。
- 页面展示。

可选新增：

```sql
network_rx_bytes_per_second REAL
network_tx_bytes_per_second REAL
```

速率也可以由后端按相邻两条指标动态计算，第一版建议先动态计算，避免新增重复事实来源。

### 10.2 扩展 accelerators

建议新增 inventory 字段：

```sql
ALTER TABLE accelerators ADD COLUMN pci_bus_id TEXT;
ALTER TABLE accelerators ADD COLUMN numa_node INTEGER;
ALTER TABLE accelerators ADD COLUMN vbios_version TEXT;
ALTER TABLE accelerators ADD COLUMN compute_mode TEXT;
ALTER TABLE accelerators ADD COLUMN mig_mode TEXT;
ALTER TABLE accelerators ADD COLUMN topology_json TEXT NOT NULL DEFAULT '{}';
```

说明：

- `pci_bus_id` 是硬件拓扑关联关键字段。
- `numa_node` 用于 CPU/NUMA/GPU 亲和展示。
- `topology_json` 保留少量厂商特有拓扑摘要，不作为主要查询入口。

### 10.3 扩展 accelerator_metrics

建议新增动态指标：

```sql
ALTER TABLE accelerator_metrics ADD COLUMN fan_speed_percent REAL;
ALTER TABLE accelerator_metrics ADD COLUMN power_limit_watts REAL;
ALTER TABLE accelerator_metrics ADD COLUMN energy_joules REAL;
```

说明：

- `fan_speed_percent` 来自 GPU 风扇。
- `power_limit_watts` 用于判断功耗是否接近上限。
- `energy_joules` 可选，只有采集来源支持时写入。

### 10.4 新增硬件拓扑快照

新增表：

```sql
CREATE TABLE node_hardware_topology_snapshots (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  status TEXT NOT NULL,
  summary_json TEXT NOT NULL DEFAULT '{}',
  raw_json TEXT NOT NULL DEFAULT '{}',
  collector_version TEXT,
  collected_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL
);
```

用途：

- 保存最新和历史拓扑快照。
- `summary_json` 是结构化摘要。
- `raw_json` 是排障证据，不作为主要业务查询。

### 10.5 新增网卡清单

新增表：

```sql
CREATE TABLE node_network_interfaces (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  name TEXT NOT NULL,
  mac_address TEXT,
  ips_json TEXT NOT NULL DEFAULT '[]',
  status TEXT NOT NULL,
  speed_mbps INTEGER,
  duplex TEXT,
  mtu INTEGER,
  driver TEXT,
  pci_bus_id TEXT,
  numa_node INTEGER,
  rx_bytes INTEGER,
  tx_bytes INTEGER,
  rdma_capable INTEGER NOT NULL DEFAULT 0,
  capabilities_json TEXT NOT NULL DEFAULT '{}',
  collected_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  UNIQUE(node_id, name)
);
```

用途：

- 节点详情展示网卡。
- 后续 GPU/NIC 亲和调度使用。
- 现场排障判断高速网络是否就绪。

### 10.6 新增设备关系

新增表：

```sql
CREATE TABLE node_device_links (
  id TEXT PRIMARY KEY,
  node_id TEXT NOT NULL,
  source_type TEXT NOT NULL,
  source_id TEXT NOT NULL,
  target_type TEXT NOT NULL,
  target_id TEXT NOT NULL,
  relation_type TEXT NOT NULL,
  distance_score INTEGER,
  status TEXT NOT NULL,
  evidence_json TEXT NOT NULL DEFAULT '{}',
  collected_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  UNIQUE(node_id, source_type, source_id, target_type, target_id, relation_type)
);
```

关系类型示例：

| 类型 | 含义 |
|---|---|
| `same_numa` | 同 NUMA |
| `different_numa` | 不同 NUMA |
| `same_pcie_root` | 同 PCIe root complex |
| `gpu_nic_distance` | GPU 到网卡距离 |
| `nvlink` | GPU 间 NVLink |
| `unknown` | 无法判断 |

## 11. API 设计

### 11.1 Agent 上报硬件拓扑

新增：

```http
POST /api/agent/v1/hardware-topology
```

请求：

```json
{
  "node_id": "node_1",
  "collected_at": "2026-06-08T15:30:00+08:00",
  "collector_version": "0.1.0",
  "status": "partial",
  "capabilities": {
    "numa": "ok",
    "pcie": "ok",
    "nvidia_topology": "ok",
    "network": "ok",
    "node_power": "unsupported"
  },
  "numa_nodes": [
    {
      "id": 0,
      "cpus": [0, 1, 2, 3],
      "memory_total_bytes": 34359738368,
      "memory_free_bytes": 17179869184
    }
  ],
  "pcie_devices": [
    {
      "pci_bus_id": "0000:65:00.0",
      "class": "VGA compatible controller",
      "vendor": "NVIDIA",
      "model": "RTX 4090",
      "driver": "nvidia",
      "numa_node": 0,
      "current_link_speed": "16GT/s",
      "current_link_width": "x16"
    }
  ],
  "network_interfaces": [
    {
      "name": "ens3f0",
      "mac_address": "00:11:22:33:44:55",
      "ips": ["10.105.9.251"],
      "status": "up",
      "speed_mbps": 25000,
      "driver": "mlx5_core",
      "pci_bus_id": "0000:66:00.0",
      "numa_node": 0,
      "rdma_capable": true
    }
  ],
  "device_links": [
    {
      "source_type": "gpu",
      "source_id": "GPU-uuid",
      "target_type": "nic",
      "target_id": "ens3f0",
      "relation_type": "same_numa",
      "distance_score": 10
    }
  ],
  "raw": {
    "nvidia_smi_topo": "GPU0 NIC0 SYS...",
    "lscpu": {},
    "lspci": []
  }
}
```

### 11.2 Agent 上报快速指标扩展

扩展现有：

```http
POST /api/agent/v1/metrics
POST /api/agent/v1/accelerators
```

`metrics` 新增网络：

```json
{
  "network": {
    "rx_bytes": 123456789,
    "tx_bytes": 987654321,
    "primary_interface": "ens3f0"
  }
}
```

`accelerators` 新增字段：

```json
{
  "pci_bus_id": "0000:65:00.0",
  "numa_node": 0,
  "fan_speed_percent": 42,
  "power_limit_watts": 450,
  "vbios_version": "95.02.18.00.01",
  "compute_mode": "Default"
}
```

### 11.3 节点详情 API

扩展：

```http
GET /api/v1/nodes/{id}
```

新增：

```json
{
  "hardware_topology_summary": {
    "status": "partial",
    "last_collected_at": "2026-06-08T15:30:00+08:00",
    "numa_node_count": 2,
    "pcie_device_count": 12,
    "network_interface_count": 4,
    "high_speed_nic_count": 2,
    "rdma_capable": true,
    "warnings": ["node_power unsupported"]
  },
  "network_interfaces": [],
  "device_links": []
}
```

### 11.4 硬件拓扑详情 API

新增：

```http
GET /api/v1/nodes/{id}/hardware-topology
POST /api/v1/nodes/{id}/hardware-topology/refresh
```

说明：

- `GET` 返回完整硬件拓扑结构。
- `refresh` 触发 Agent 下次周期采集或发送刷新请求。第一版如果没有 Agent 长连接命令通道，可先记录刷新请求，Agent 下一次心跳拉取。

### 11.5 算力池资源模型扩展

扩展 `GET /api/v1/compute-pools` 和详情：

```json
{
  "resource_model": {
    "gpu_count": 2,
    "gpu_memory_bytes": 51539607552,
    "topology_ready_node_count": 1,
    "rdma_capable_node_count": 1,
    "high_speed_nic_count": 2,
    "warnings": ["1 个节点缺少硬件拓扑画像"]
  }
}
```

## 12. 页面设计

### 12.1 节点详情页

新增或调整区域：

1. **资源状态**
   - 保持 CPU、内存、磁盘。
   - 增加网络接收/发送速率。
   - 增加采集时间和采集状态。

2. **能耗与温度**
   - GPU/NPU 当前功耗。
   - GPU/NPU 温度。
   - GPU 风扇。
   - GPU 功耗上限。
   - 温度/功耗状态标识。

3. **加速器明细**
   - 增加 PCI Bus ID。
   - 增加 NUMA node。
   - 增加风扇。
   - 增加功率上限。
   - 保持长字段 ellipsis + tooltip。

4. **硬件拓扑**
   - NUMA 节点表。
   - PCIe 设备表。
   - 网卡表。
   - GPU 与网卡/NUMA 关系表。
   - 采集能力状态卡。

第一版不需要复杂硬件拓扑图，可以先用标准表格和摘要卡，避免视觉复杂度过高。后续再增加硬件拓扑小图。

### 12.2 资源拓扑页

保留现有平台对象拓扑，增加硬件摘要：

- 节点卡片显示拓扑画像状态：已采集、部分采集、未支持、失败。
- GPU 节点显示 PCIe/NUMA 摘要。
- 高速网卡节点显示 RDMA/高速网状态。
- 异常模式中可筛选“拓扑采集失败”“温度过高”“功耗接近上限”“网卡 down”。

### 12.3 算力池化页面

算力池资源模型增加：

- 拓扑画像就绪节点数。
- 高速网卡节点数。
- RDMA 节点数。
- GPU/NPU 与高速网络共同可用节点数。
- 资源采集缺口提示。

### 12.4 运维管理

告警中心新增告警来源：

- GPU 温度超过阈值。
- GPU 功耗接近上限。
- GPU 风扇异常或不可见。
- 硬件拓扑采集失败。
- 高速网卡 down。
- 节点拓扑画像过期。

日志中心新增事件：

- `hardware_topology_report_received`
- `hardware_topology_report_failed`
- `network_metrics_report_received`
- `accelerator_energy_metrics_report_received`

## 13. 后续调度使用方式

本阶段只做调度预留，不直接改变调度决策。

预留字段：

| 字段 | 后续用途 |
|---|---|
| GPU 所属 NUMA | GPU 任务优先绑定同 NUMA CPU/内存 |
| NIC 所属 NUMA | 网络密集任务优先选择同 NUMA GPU/NIC |
| GPU/NIC 距离 | 多机推理或分布式任务选择高速网络亲和节点 |
| RDMA capability | 后续任务模板声明需要 RDMA 时作为准入条件 |
| PCIe link speed/width | 识别降速或带宽异常 |
| 温度/功耗状态 | 避免继续向高温节点提交任务 |

后续调度策略可以分三步：

1. **可见性**：页面展示和告警。
2. **软建议**：任务创建时提示推荐节点。
3. **硬约束**：任务模板声明 `requires_rdma`、`same_numa_preferred`、`avoid_thermal_throttle` 后进入准入校验。

## 14. 告警与阈值

第一版使用内置阈值，后续接入告警规则配置。

建议默认：

| 告警 | 默认阈值 | 级别 |
|---|---:|---|
| GPU 温度高 | >= 80°C | warning |
| GPU 温度严重 | >= 88°C | critical |
| GPU 功耗接近上限 | power_draw / power_limit >= 90% | warning |
| GPU 风扇不可见但温度高 | 温度 >= 80°C 且 fan 缺失 | warning |
| 高速网卡 down | speed >= 10000 Mbps 且 status != up | critical |
| 拓扑画像过期 | 超过 30 分钟未更新 | warning |
| 拓扑采集失败 | 连续 3 次 failed | warning |

注意：

- 阈值用于运维提示，不作为第一版调度硬拦截。
- 不支持的指标不触发“数值异常”，只展示“不支持/未采集”。

## 15. 验收标准

### 15.1 Linux NVIDIA 节点

在一台真实 Linux NVIDIA worker 上：

- 节点详情可见 GPU 型号、显存、利用率、温度、功耗、风扇、功率上限。
- 节点详情可见 GPU PCI Bus ID。
- 节点详情可见至少一个网卡及其 MAC、IP、状态、速率。
- 若系统支持 NUMA，可见 NUMA node 与 CPU 分布。
- 若 `nvidia-smi topo -m` 可用，可见 GPU/NIC 或 GPU/NUMA 关系摘要。
- 采集失败项显示具体原因，而不是展示 0。

### 15.2 普通 Linux CPU 节点

- 节点详情可见 CPU、内存、磁盘、网络收发。
- 没有 GPU 时，加速器列表为空，状态为“未发现加速器”，不是异常。
- NUMA/PCIe 工具缺失时，显示 `command_missing` 或 `unsupported`。

### 15.3 Windows 节点

- 节点详情继续展示 CPU、内存、磁盘。
- 可见基础网卡信息。
- 如果 Windows 安装 `nvidia-smi`，可见 NVIDIA GPU 基础指标。
- 硬件拓扑区域显示 Windows 支持边界，不误报为采集失败。

### 15.4 前端体验

- 所有新增表格列支持横向滚动和固定操作栏风格。
- 长字段使用省略号和 tooltip。
- 采集状态颜色与当前平台状态风格一致。
- 页面不因网卡、PCIe、raw 字段过长而撑出屏幕。

### 15.5 工程验证

必须覆盖：

- Agent parser 单元测试：`nvidia-smi`、`lscpu`、`lspci`、`ip -j addr`、`ethtool` 样例。
- 后端存储测试：硬件拓扑上报、网卡 upsert、设备关系 upsert、采集状态。
- API 测试：节点详情包含硬件拓扑摘要。
- 前端静态测试：节点详情展示新区域，字段名和状态文案存在。
- 构建测试：`go test ./...`、`npm test`、`npm run frontend:build`。

## 16. 实施拆分建议

### 阶段 1：补齐当前未闭环指标

目标：先把已有表结构和已采集方向补齐。

内容：

- Agent 上报 `network_rx_bytes/network_tx_bytes`。
- 后端写入 `node_metrics.network_rx_bytes/network_tx_bytes`。
- 节点详情展示网络收发。
- NVIDIA 采集增加 `pci.bus_id`、`fan.speed`、`power.limit`。
- 后端存储加速器新增字段。
- 节点详情加速器表展示新增字段。

### 阶段 2：硬件拓扑采集与存储

目标：形成拓扑画像闭环。

内容：

- Agent 增加 Linux NUMA 采集。
- Agent 增加 Linux PCIe 采集。
- Agent 增加 Linux 网卡清单采集。
- 新增 `/api/agent/v1/hardware-topology`。
- 新增硬件拓扑快照、网卡清单、设备关系表。
- 节点详情 API 输出硬件拓扑摘要。

### 阶段 3：页面与运维闭环

目标：让用户能看懂并用于排障。

内容：

- 节点详情新增硬件拓扑区域。
- 资源拓扑节点卡片增加拓扑采集状态。
- 算力池详情增加硬件拓扑就绪摘要。
- 告警中心新增温度、功耗、网卡、拓扑过期告警。
- 日志中心记录拓扑采集事件。

### 阶段 4：调度预留接入

目标：不改变调度策略，但让后续可用。

内容：

- 任务调度预览返回拓扑提示。
- 服务部署校验返回硬件拓扑 warning。
- 算力池资源模型增加 topology readiness。
- 任务模板预留 `requires_rdma`、`topology_preference` 字段，但默认不启用硬拦截。

## 17. 风险与处理

| 风险 | 影响 | 处理 |
|---|---|---|
| 不同 Linux 发行版命令输出差异 | parser 容易不稳定 | parser 以样例测试驱动，失败返回 partial，不阻塞基础指标 |
| `lspci/ethtool/numactl` 未安装 | 拓扑采集不完整 | 安装预检提示缺失命令，Agent 状态显示 command_missing |
| Windows 能力被误解 | 用户以为 Windows worker 等价 Linux | 页面和文档明确 Windows 支持边界 |
| 原始拓扑 JSON 变成第二事实来源 | 查询和展示可能不一致 | 业务展示使用结构化表，raw 仅用于证据和排障 |
| 高温功耗告警误报 | 影响现场信任 | 第一版只 warning，不做自动隔离或调度硬拦截 |
| 数据量增长 | 低频拓扑快照长期堆积 | 默认只保留最近 N 条或 7 天，后续配置化 |
| 权限不足 | IPMI/RAPL/部分 PCIe 信息不可读 | 显示 permission_denied，并在预检中提示 |

## 18. 推荐下一步

Phase 2 最小闭环已完成，下一步建议进入现场验收和 Phase 3 调度消费设计：

1. 在真实 Linux NVIDIA worker 上采集并保存 `network_rx_bytes/network_tx_bytes`、`pci_bus_id`、`fan_speed_percent`、`power_limit_watts`、`node_hardware_topology_snapshots` 证据。
2. 补一份现场验收报告，覆盖节点详情、资源拓扑、算力池和首页硬件风险展示。
3. 设计 Phase 3 拓扑感知调度，只先做“建议/评分/解释”，不直接启用强制迁移和抢占。
4. 按客户硬件矩阵补充 NPU、其他 GPU/NIC、Redfish/IPMI 能耗采集器。

这样可以把硬件拓扑（hardware topology）能力从“可视化闭环”推进到“可解释调度输入”，同时保持 MVP 的风险边界清晰。
