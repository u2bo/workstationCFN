# WorkstationCFN P0 试点验收报告模板

项目：

验收日期：

主节点 IP：

子节点：

| 节点 | 系统 | 类型 | IP | GPU/NPU | 接入结果 | k3s 节点状态 |
|---|---|---|---|---|---|---|
| master | Ubuntu | control-plane |  |  |  |  |
| node-01 |  | GPU |  |  |  |  |
| node-02 |  | GPU/NPU/CPU |  |  |  |  |
| node-03 |  | Windows/CPU |  |  |  |  |

## 1. 主节点安装验收

主节点预检报告目录：

| 项目 | 结果 | 证据 |
|---|---|---|
| 主节点预检失败项为 0 | 通过/不通过 |  |
| 30 分钟内完成安装 | 通过/不通过 |  |
| 控制台可访问 | 通过/不通过 |  |
| `/healthz` 返回 k3s 状态 | 通过/不通过 |  |
| Windows 控制面安装证据归档 | 通过/不通过/不适用 |  |

## 2. 节点接入验收

子节点预检报告目录：

| 项目 | 结果 | 证据 |
|---|---|---|
| worker/GPU 预检失败项为 0 | 通过/不通过 |  |
| Linux GPU 节点 10 分钟内接入 | 通过/不通过 |  |
| Windows 节点 10 分钟内接入 | 通过/不通过 |  |
| `kubectl get nodes` 可见子节点 | 通过/不通过 |  |
| GPU 指标显示型号/显存/利用率/温度 | 通过/不通过 |  |

## 3. 服务部署验收

| 服务 | 目标节点 | 结果 | 访问地址 | 证据 |
|---|---|---|---|---|
| Ollama |  | 通过/不通过 |  |  |
| OpenWebUI |  | 通过/不通过 |  |  |
| OpenWebUI 内置 Ollama 连接 |  | 通过/不通过 | `OLLAMA_BASE_URL` 包含 `.svc.cluster.local` |  |
| Embedding 或 Rerank |  | 通过/不通过 |  |  |

## 4. 异常演练

异常演练证据目录：

| 异常 | 操作 | 预期 | 结果 | 证据 |
|---|---|---|---|---|
| 节点离线 | 停止 Agent 或断网 | 首页和节点列表显示离线 |  |  |
| 端口冲突 | 复用已占用端口部署 | 部署前检查失败 |  |  |
| 服务失败 | 使用错误镜像部署 | 服务异常和任务失败可见 |  |  |
| 服务健康失败 | 缩容 Deployment 到 0 或让健康检查失败 | 服务详情和首页异常摘要显示异常 |  |  |

建议使用 `scripts/p0-failure-drill.sh` 生成 `failure-drill-report.md`，并将节点离线、部署失败、服务健康失败三类截图和 API/kubectl 输出放入同一证据目录。

## 5. 排障证据包

排障证据目录：

| 项目 | 结果 | 证据 |
|---|---|---|
| `troubleshooting-report.md` 已生成 | 通过/不通过/不适用 |  |
| 控制面、Agent、k3s 日志已采集 | 通过/不通过/不适用 |  |
| k3s 事件和 Pod 状态已采集 | 通过/不通过/不适用 |  |
| GPU/NPU tooling 输出已采集 | 通过/不通过/不适用 |  |
| token 脱敏证明已归档 | 通过/不通过/不适用 |  |

建议使用：

```bash
CONTROL_PLANE_URL=http://<master>:63382 \
WORKSTATION_TOKEN=<admin-token> \
TROUBLESHOOTING_DIR=exports/troubleshooting-bundle-$(date +%Y%m%d-%H%M%S) \
bash scripts/collect-troubleshooting-bundle.sh
```

## 6. 结论

证据门禁：

```text
npm run p0:verify -- <evidence-dir> [--failure-drill-dir <failure-drill-dir>] [--troubleshooting-dir <troubleshooting-dir>] [--preflight-dir <preflight-dir>...]
```

门禁结果：通过/不通过

试点 MVP Go/No-Go：

签核人：

签核日期：

> strict-site 门禁要求以上 Go/No-Go、签核人和签核日期均为真实值，不能保留 `待填写`、`待判定`、`TBD`、`N/A` 等占位值。
> strict-site 门禁还要求证据目录包含 `ui-dashboard-overview.png`、`ui-nodes-list.png`、`ui-services-list.png`、`ui-failure-drill.png` 四张非空控制台截图。

遗留问题：

下一步动作：
