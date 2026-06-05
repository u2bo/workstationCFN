# WorkstationCFN 故障排查手册

更新时间：2026-05-23

## 快速采集排障证据包

现场遇到控制台、节点、k3s、GPU/NPU 或推理服务异常时，先在主控机或问题节点执行：

```bash
CONTROL_PLANE_URL=http://<master>:63382 \
WORKSTATION_TOKEN=<admin-token> \
bash scripts/collect-troubleshooting-bundle.sh
```

可选参数：

```bash
TROUBLESHOOTING_DIR=exports/troubleshooting-$(date +%Y%m%d-%H%M%S)
WORKSTATION_NAMESPACE=workstation-system
```

脚本会采集：

- 控制面 `/healthz`。
- `workstation-cfn`、`workstation-cfn-agent`、`k3s` 的 systemd 状态与最近日志。
- k3s 节点、Pod、事件、节点描述。
- `nvidia-smi` 与 `npu-smi info`。
- 节点、服务、首页异常摘要 API。
- `troubleshooting-report.md` 汇总报告。

脚本会对 `Authorization` token 和接入 token 做基础脱敏。提交外部支持前仍需人工复核敏感信息。

## 0. 安装前预检失败

先执行对应角色预检：

```bash
PREFLIGHT_ROLE=control-plane bash scripts/p0-site-preflight.sh
PREFLIGHT_ROLE=worker MASTER_URL=http://<master>:63382 MASTER_K3S_URL=https://<master>:6443 bash scripts/p0-site-preflight.sh
PREFLIGHT_ROLE=gpu MASTER_URL=http://<master>:63382 MASTER_K3S_URL=https://<master>:6443 bash scripts/p0-site-preflight.sh
```

常见处理：

- `K3S_INSTALL_URL` 不可访问：准备离线 k3s 安装包或内网镜像源。
- 63382 端口占用：释放端口或设置 `WORKSTATION_PORT`。
- 6443 端口占用：确认是否已有 k3s，避免重复安装。
- worker 无法访问 `MASTER_URL/healthz`：检查防火墙、路由、主控服务状态。
- GPU 节点缺少 `nvidia-smi`：先安装 NVIDIA 驱动。

## 1. 控制台无法访问

检查服务状态：

```bash
sudo systemctl status workstation-cfn.service
sudo journalctl -u workstation-cfn.service -n 200 --no-pager
```

Windows 控制面检查计划任务：

```powershell
Get-ScheduledTask -TaskName "WorkstationCFN Control Plane"
Get-ScheduledTaskInfo -TaskName "WorkstationCFN Control Plane"
Get-Content C:\ProgramData\WorkstationCFN\data\install-evidence\healthz.err
```

检查端口：

```bash
ss -lntp | grep 63382
```

常见原因：

- `WORKSTATION_DB` 指向的目录无写权限。
- `WORKSTATION_PUBLIC_DIR` 缺少前端文件。
- 63382 端口被占用。

## 2. k3s 状态异常

检查：

```bash
kubectl get nodes -o wide
sudo systemctl status k3s
sudo journalctl -u k3s -n 200 --no-pager
```

常见原因：

- 主节点无法访问 k3s API。
- kubeconfig 权限不足。
- 子节点网络无法访问 6443。

## 3. 子节点接入失败

检查命令参数：

- `--server` 是否为主控地址。
- `--token` 是否过期或使用次数耗尽。
- `--node-type` 是否为 `gpu`、`npu`、`cpu`。
- Linux worker 是否能通过平台地址访问 `/api/agent/v1/k3s-join-config`，并且控制节点的 `6443` k3s 端口可达。

Agent 日志：

```bash
sudo systemctl status workstation-cfn-agent.service
sudo journalctl -u workstation-cfn-agent.service -n 200 --no-pager
```

## 4. GPU 指标没有显示

在 GPU 节点检查：

```bash
nvidia-smi
docker version
```

常见原因：

- NVIDIA 驱动未安装或版本异常。
- 容器 runtime 未配置 GPU 支持。
- Agent 没有执行 `nvidia-smi` 的权限。

## 5. NPU 指标没有显示

在 Huawei Ascend NPU 节点检查：

```bash
npu-smi info
EXPECTED_NPU_NODES=1 bash scripts/npu-runtime-preflight.sh
```

常见原因：

- Ascend 驱动、固件或 CANN/toolkit 未安装。
- `npu-smi` 不在 Agent 或当前 shell 的 `PATH` 中。
- k3s 未安装 Ascend device plugin。
- `kubectl describe nodes` 中没有 `huawei.com/Ascend910`、`huawei.com/ascend` 或 NPU capacity。

## 6. 服务部署失败

查看服务详情中的最近错误，再检查：

```bash
kubectl get pods -n workstation-system -o wide
kubectl describe pod -n workstation-system <pod-name>
kubectl logs -n workstation-system <pod-name> --tail=200
```

常见原因：

- 镜像无法拉取。
- NodePort 端口冲突。
- 目标节点不在线或没有加入 k3s。
- GPU 服务缺少 NVIDIA runtime/device plugin。
- 数据目录权限不足。

## 7. OpenWebUI 无法连接 Ollama

检查部署参数：

- 模型服务来源为“平台内 Ollama”时，需要已有运行中的 Ollama 服务。
- 外部模型地址必须以 `http://` 或 `https://` 开头。

检查 Pod 环境变量：

```bash
kubectl exec -n workstation-system deploy/<openwebui-workload> -- printenv | grep OLLAMA
```

## 8. 首页没有异常摘要

异常摘要来源：

- 节点离线或高负载。
- 服务异常或健康检查失败。
- 最近失败任务。

如果服务失败但首页无异常，检查：

```bash
curl -H "Authorization: Bearer <token>" http://<master>:63382/api/v1/dashboard/overview
```

## 9. 回滚

停止控制面：

```bash
sudo systemctl stop workstation-cfn.service
```

删除试点服务：

```bash
kubectl delete namespace workstation-system
```

保留数据备份：

```bash
sudo cp /var/lib/workstation-cfn/workstation.db /var/lib/workstation-cfn/workstation.db.bak
```
