# WorkstationCFN 生产 Docker 镜像与离线部署说明

本文档用于生产环境交付 WorkstationCFN 控制面 Docker 镜像，并生成可复制到离线现场的一键安装包。

## 1. 交付边界

生产镜像包含：

- Go 控制面服务：`/app/workstation-server`
- React 前端静态资源：`/app/frontend/build`
- 数据库迁移：`/app/migrations`
- 节点接入、预检、升级、卸载脚本：`/app/scripts`
- Linux / Windows Agent 二进制：`/app/agents`
- k3s 离线资产目录：`/app/assets/k3s`
- 服务模板与运维文档：`/app/services`、`/app/docs`

需要特别说明：镜像负责运行平台控制面并分发 Agent/k3s 安装资产；k3s server 和 worker 仍作为主机级服务安装运行，不在平台容器内部嵌套启动。这样更符合生产现场的网络、存储、GPU/NPU runtime 和 systemd 管理方式。

镜像会把内置的 `k3s-linux-amd64` 软链为 `/usr/local/bin/kubectl`。如果需要在容器内直接部署服务或算力任务，请把可访问现场 k3s API 的 kubeconfig 放入容器内 `/data/k3s-kubeconfig.yaml`，生产 compose 已默认设置 `WORKSTATION_KUBECONFIG=/data/k3s-kubeconfig.yaml`。

当前默认 k3s 版本为 `v1.35.5+k3s1`。如果要完整离线安装 k3s worker，请提前把 `k3s-airgap-images-amd64.tar.zst` 放到：

```text
assets/k3s/v1.35.5+k3s1/k3s-airgap-images-amd64.tar.zst
```

## 2. 镜像仓库

默认镜像地址：

```text
swr.cn-east-3.myhuaweicloud.com/cfn-ws/workstation-cfn:<版本号>
```

脚本默认使用：

```text
swr.cn-east-3.myhuaweicloud.com/cfn-ws
```

不要把仓库密码写入脚本、compose 或文档。推送脚本只读取以下环境变量：

```powershell
$env:WSCFN_REGISTRY_USER = "<SWR 用户名>"
$env:WSCFN_REGISTRY_PASSWORD = "<SWR 密码>"
```

## 3. 在线构建镜像

在有网络、可访问 npm/go/docker 基础镜像的构建机上执行：

```powershell
powershell -ExecutionPolicy Bypass -File scripts\build-production-image.ps1 -Version 0.1.0
```

等价的完整参数：

```powershell
powershell -ExecutionPolicy Bypass -File scripts\build-production-image.ps1 `
  -Version 0.1.0 `
  -Registry swr.cn-east-3.myhuaweicloud.com/cfn-ws `
  -ImageName workstation-cfn `
  -K3sVersion v1.35.5+k3s1
```

构建完成后会得到：

```text
swr.cn-east-3.myhuaweicloud.com/cfn-ws/workstation-cfn:0.1.0
swr.cn-east-3.myhuaweicloud.com/cfn-ws/workstation-cfn:latest
```

## 4. 推送镜像

设置仓库凭据后执行：

```powershell
$env:WSCFN_REGISTRY_USER = "<SWR 用户名>"
$env:WSCFN_REGISTRY_PASSWORD = "<SWR 密码>"
powershell -ExecutionPolicy Bypass -File scripts\push-production-image.ps1 -Version 0.1.0
```

脚本使用 `docker login --password-stdin`，不会在命令行参数里暴露密码。

如果你已经手动完成 `docker login`，可跳过登录：

```powershell
powershell -ExecutionPolicy Bypass -File scripts\push-production-image.ps1 -Version 0.1.0 -SkipLogin
```

## 5. 生成离线安装包

在构建机上执行：

```powershell
powershell -ExecutionPolicy Bypass -File scripts\package-production-offline.ps1 -Version 0.1.0
```

脚本会：

1. 构建生产镜像。
2. 执行 `docker save` 导出镜像 tar。
3. 复制 `docker-compose.production.yml`、离线加载脚本和本说明文档。
4. 写入 `offline-manifest.json`。
5. 生成 zip 包。

默认输出：

```text
exports/workstation-cfn-production-offline-0.1.0.zip
```

如果镜像已经提前构建好，可以跳过构建：

```powershell
powershell -ExecutionPolicy Bypass -File scripts\package-production-offline.ps1 -Version 0.1.0 -SkipBuild
```

## 6. 离线现场安装

把 `workstation-cfn-production-offline-0.1.0.zip` 复制到目标服务器并解压。

Windows / PowerShell：

```powershell
powershell -ExecutionPolicy Bypass -File .\load-production-image.ps1 -Version 0.1.0
```

Linux：

```bash
chmod +x ./load-production-image.sh
WORKSTATION_VERSION=0.1.0 ./load-production-image.sh
```

脚本会执行：

```text
docker load -i workstation-cfn-production-0.1.0.tar
docker compose -f docker-compose.production.yml up -d
```

启动后访问：

```text
http://<服务器IP>:63382
```

如果只想加载镜像，不立即启动：

```powershell
powershell -ExecutionPolicy Bypass -File .\load-production-image.ps1 -Version 0.1.0 -LoadOnly
```

```bash
LOAD_ONLY=1 WORKSTATION_VERSION=0.1.0 ./load-production-image.sh
```

## 7. 节点接入与 k3s 资产

控制面启动后，节点接入命令仍从 Web 控制台生成。生产容器会直接提供以下下载入口：

```text
http://<服务器IP>:63382/install-agent.sh
http://<服务器IP>:63382/install-agent.ps1
http://<服务器IP>:63382/agent/workstation-agent-linux-amd64
http://<服务器IP>:63382/agent/workstation-agent-windows-amd64.exe
http://<服务器IP>:63382/assets/k3s/
```

Linux worker 执行控制台生成的命令后，Agent 会注册到平台；如果未使用 `--skip-k3s`，安装脚本会继续按平台返回的 join 配置加入 k3s 集群。

## 8. 验收检查

离线现场至少检查：

```powershell
docker ps
docker logs workstation-cfn-workstation-cfn-1
```

或 Linux：

```bash
docker ps
docker logs workstation-cfn-workstation-cfn-1
```

浏览器访问：

```text
http://<服务器IP>:63382/healthz
```

应返回控制面健康信息。随后在控制台完成管理员初始化、节点接入和服务部署验证。
