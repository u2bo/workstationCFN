---
artifact: adr
version: "1.0"
created: 2026-05-22
status: accepted
---

# ADR-001：使用 k3s 作为 MVP 编排底座

## 状态

已接受

**日期：** 2026-05-22

**决策人：** 产品负责人、Codex

## 背景

本产品的 MVP 是一个面向 AI 工作站、一体机和边缘盒子的轻量私有化 AI 部署与纳管平台。第一版需要支持一台主控节点加 3 到 10 台 GPU/NPU/CPU 子节点，并在可视化界面中完成设备接入、资源查看、推理服务部署与基础运维。

最初方案考虑使用 Docker Engine API 加自研 Agent 来完成全部控制能力。这个方案安装轻、产品行为简单，但随着多节点部署、服务状态管理、重启策略、服务暴露、日志、升级回滚、批量部署、节点标签和简单调度能力逐步出现，产品需要自己实现越来越多编排能力。

本产品不应该做成通用 Kubernetes 管理平台。目标用户是 AI 工作站/一体机厂商、集成商、方案交付团队和内部私有化 AI 项目团队。他们需要的是一个比脚本稳定、比完整 Kubernetes 平台更简单的 AI 服务部署和设备纳管控制台。

这个决策中的主要约束如下：

- MVP 必须能在小规模私有化环境中安装、演示和交付。
- 产品应避免自研完整多节点容器编排层。
- 用户体验仍应聚焦节点、资源、服务模板、健康状态和日志。
- 后续版本可能需要滚动升级、基于标签的部署约束、批量部署、服务发现、存储集成和 GPU 感知调度。
- NVIDIA GPU 是第一版重点支持对象，k3s 可以复用 Kubernetes device plugin 等成熟模式。
- k3s 会引入 Kubernetes 运维复杂度，因此必须由产品层隐藏这部分复杂度。

## 决策

MVP 采用 **k3s 作为编排底座**。

MVP 架构包括：

- 主控节点安装 k3s server。
- 子节点安装 k3s agent 并加入集群。
- 产品控制台和产品后端部署在主控节点。
- 每个节点保留轻量产品 Agent，用于硬件资源采集、环境检查、加速器详情采集和产品诊断。
- 产品后端通过 Kubernetes API 部署和管理推理服务。
- 产品服务模板渲染为 Kubernetes 资源，例如 Deployment、Service、ConfigMap、Secret、PVC，必要时包括 Ingress。

产品 UI 不以 Kubernetes 作为用户心智模型。用户主要管理：

- 节点。
- 硬件资源。
- 服务模板。
- 服务实例。
- 健康状态。
- 日志。
- 部署、启动、停止、重启、删除等基础操作。

默认情况下，UI 不要求用户理解或编辑：

- Pod。
- Deployment。
- StatefulSet。
- Service YAML。
- Helm chart 内部结构。
- Kubernetes namespace。

Kubernetes 概念后续只能出现在高级诊断或工程支持视图中。

即使采用 k3s，轻量产品 Agent 仍然保留。k3s 负责工作负载编排，产品 Agent 负责产品级节点智能和硬件环境诊断。

## 影响

### 正向影响

- 产品不需要自研完整多节点容器编排层。
- 服务生命周期可以复用 Kubernetes 的 Deployment、Pod 状态、重启策略、Service 发现和日志能力。
- 后续做滚动升级、基于标签的部署、批量部署和存储集成更自然。
- k3s 相比完整 Kubernetes 发行版更适合工作站和边缘环境。
- 架构具备更清晰的升级路径，后续可以逐步增强调度和集群能力。
- NVIDIA GPU 可以沿用 Kubernetes device plugin 相关生态。
- 服务模板可以成为结构化、可重复部署的单元，而不是拼接 Docker 命令。

### 负向影响

- 安装和故障排查会比纯 Docker 加 Agent 方案更复杂。
- 离线安装需要打包 k3s 二进制、系统镜像、业务镜像、模板资源和 GPU 相关组件。
- 故障可能涉及 k3s、containerd、CNI、CoreDNS、kubelet、device plugin 或存储层。
- 产品必须主动隐藏 Kubernetes 复杂度，避免变成通用 Kubernetes 控制台。
- GPU/NPU 可用性仍依赖宿主机驱动、runtime 配置和安装前置检查。

### 中性影响

- 控制面后端需要接入 Kubernetes API，并维护一套产品领域模型，把 Kubernetes 资源映射为产品中的服务实例。
- Agent 仍然需要承担加速器指标、主机诊断、安装检查和错误翻译。
- MVP 支持矩阵必须明确 Linux 发行版、k3s 版本、GPU runtime 要求和服务模板范围。

## 备选方案

### 方案 A：Docker Engine API + 自研 Agent

这个方案第一版最轻，避免 Kubernetes 运维复杂度，适合非常小的 MVP 或单节点容器控制。

该方案未被选为主架构，因为产品后续很可能需要多节点部署、服务健康管理、批量操作、升级回滚和简单部署约束。如果直接基于 Docker 自研，长期会积累大量编排能力实现成本。

### 方案 B：完整 Kubernetes 管理平台

这个方案会直接暴露 Kubernetes 概念，提供更强的集群管理能力。

该方案不适合作为 MVP，因为它会把产品范围放大到通用 Kubernetes 平台。当前产品应聚焦 workstation 和边缘 AI 服务部署，而不是竞争通用 K8s Dashboard 或容器平台。

### 方案 C：只用 k3s，不保留产品 Agent

这个方案使用 Kubernetes 作为编排和观测来源，减少自研节点组件。

该方案未被采用，因为 Kubernetes 本身不能完整提供 MVP 所需的产品级硬件信息和环境诊断，尤其是 GPU/NPU 型号、温度、功耗、runtime 校验、安装前置检查和面向用户的错误解释。

## 实施说明

### 主控节点

- 安装 k3s server。
- 运行产品后端、前端和数据库。
- 存储产品领域对象，例如节点、服务模板、服务实例、任务记录和错误摘要。
- 通过 Kubernetes API 创建、更新、删除和查询工作负载。

### 子节点

- 作为 k3s agent 加入集群。
- 运行轻量产品 Agent。
- 按支持矩阵安装 GPU/NPU runtime 前置依赖。
- 向控制面上报硬件、加速器、runtime 和诊断状态。

### 服务部署

- 产品服务模板定义用户可见参数。
- 后端校验目标节点和部署参数。
- 后端根据模板渲染 Kubernetes 资源。
- Kubernetes 负责调度和运行工作负载。
- 后端把 Kubernetes 状态映射为产品服务状态，例如部署中、运行中、异常、已停止、已删除。

### 产品状态映射

产品级服务状态由 Kubernetes 状态和产品检查共同得出：

- 部署中：资源已创建，但工作负载尚未 ready。
- 运行中：工作负载 ready，健康检查通过。
- 异常：Pod failed、CrashLoopBackOff、镜像拉取失败、健康检查失败、设备不可用，或 Agent 报告必要 runtime 异常。
- 已停止：目标副本数为 0，或产品执行了等价停止操作。
- 已删除：产品实例和背后的 Kubernetes 资源已删除。

### 用户体验原则

k3s 是内部运行时细节，不是产品的外显心智。主要 UI 语言应使用产品概念：

- 用“节点”承载 Kubernetes Node 的复杂细节。
- 用“服务”承载 Deployment/Pod 的复杂细节。
- 用“模板”承载 YAML/Helm chart 的复杂细节。
- 用“健康状态”承载 readiness/liveness 的复杂细节。
- 用“日志”承载 kubectl logs 的复杂细节。

## 此决策后的 MVP 技术栈

| 领域 | 决策 |
|---|---|
| 编排底座 | k3s |
| 控制面后端 | 推荐 Go |
| 节点 Agent | 推荐 Go |
| 前端 | 推荐 React + TypeScript + Vite |
| UI 框架 | Ant Design 或 Arco Design |
| 数据库 | MVP 使用 SQLite，后续预留 PostgreSQL |
| 后端与集群集成 | Kubernetes API client |
| 节点诊断 | 轻量产品 Agent |
| 指标采集 | Agent 上报当前和近期指标 |
| GPU 集成 | NVIDIA driver/runtime + Kubernetes device plugin |
| NPU 集成 | 选择一个厂商作为有限试点 |
| 安装方式 | 主控安装脚本 + 子节点加入/安装命令 |

## 参考

- [Workstation AI Management MVP Product Plan](../product/workstation-ai-management-mvp-product-plan.md)
