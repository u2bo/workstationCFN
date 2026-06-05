#!/usr/bin/env bash
set -uo pipefail

CONTROL_PLANE_URL="${CONTROL_PLANE_URL:-http://localhost:63382}"
WORKSTATION_TOKEN="${WORKSTATION_TOKEN:-}"
FAILURE_DRILL_DIR="${FAILURE_DRILL_DIR:-exports/p0-failure-drill-$(date +%Y%m%d-%H%M%S)}"
CONFIRM_FAILURE_DRILL="${CONFIRM_FAILURE_DRILL:-0}"
NAMESPACE="${NAMESPACE:-workstation-system}"
NODE_NAME="${NODE_NAME:-}"
SERVICE_NAME="${SERVICE_NAME:-}"
HEALTH_DEPLOYMENT_NAME="${HEALTH_DEPLOYMENT_NAME:-$SERVICE_NAME}"
ROLLBACK_REPLICAS="${ROLLBACK_REPLICAS:-1}"
ENABLE_DEPLOYMENT_FAILURE_DRILL="${ENABLE_DEPLOYMENT_FAILURE_DRILL:-0}"
FAILURE_DEPLOYMENT_NAME="${FAILURE_DEPLOYMENT_NAME:-workstation-cfn-p0-imagepull-failure}"
FAILURE_DEPLOYMENT_IMAGE="${FAILURE_DEPLOYMENT_IMAGE:-workstation-cfn/p0-intentional-image-pull-failure:missing}"

mkdir -p "$FAILURE_DRILL_DIR"

pass_count=0
fail_count=0
warn_count=0

pass() {
  pass_count=$((pass_count + 1))
  printf '[PASS] %s\n' "$1"
}

fail() {
  fail_count=$((fail_count + 1))
  printf '[FAIL] %s\n' "$1" >&2
}

warn() {
  warn_count=$((warn_count + 1))
  printf '[WARN] %s\n' "$1" >&2
}

capture() {
  local name="$1"
  shift
  local file="$FAILURE_DRILL_DIR/$name"
  {
    printf '$'
    printf ' %q' "$@"
    printf '\n\n'
    "$@"
  } >"$file" 2>&1
  local code=$?
  if [[ "$code" -eq 0 ]]; then
    pass "$name"
  else
    fail "$name exited with $code"
  fi
  return 0
}

capture_optional() {
  local name="$1"
  shift
  if command -v "$1" >/dev/null 2>&1; then
    capture "$name" "$@"
  else
    warn "$name skipped; missing command: $1"
    printf 'missing command: %s\n' "$1" >"$FAILURE_DRILL_DIR/$name"
  fi
}

api_capture() {
  local name="$1"
  local path="$2"
  if [[ -z "$WORKSTATION_TOKEN" ]]; then
    warn "$name skipped; WORKSTATION_TOKEN is empty"
    printf 'WORKSTATION_TOKEN is empty\n' >"$FAILURE_DRILL_DIR/$name"
    return 0
  fi
  capture_optional "$name" curl -fsS -H "Authorization: Bearer $WORKSTATION_TOKEN" "$CONTROL_PLANE_URL$path"
}

write_manual_instructions() {
  cat >"$FAILURE_DRILL_DIR/manual-failure-drill-steps.md" <<EOF
# P0 异常演练手工步骤

默认模式不会执行破坏性动作。确认现场已允许演练后，设置：

\`\`\`bash
CONFIRM_FAILURE_DRILL=1 NODE_NAME=<worker-node> SERVICE_NAME=<deployment-name> bash scripts/p0-failure-drill.sh
\`\`\`

## 1. 节点离线演练

在目标子节点执行：

\`\`\`bash
sudo systemctl stop workstation-cfn-agent
\`\`\`

等待 60 秒后检查控制台首页、节点列表和节点详情是否显示离线或心跳超时。
将控制台 API、截图说明或手工观察结果归档到：

\`\`\`text
$FAILURE_DRILL_DIR/node-offline-evidence.txt
\`\`\`

该文件需要包含节点名，以及 \`offline\`、\`离线\`、\`NotReady\` 或心跳超时等线索；strict-site 门禁会校验它。

恢复：

\`\`\`bash
sudo systemctl start workstation-cfn-agent
\`\`\`

## 2. 部署失败演练

在控制台创建一个故意失败的部署，例如使用不存在的镜像 tag 或占用冲突端口。期望服务任务进入失败状态，首页异常摘要和服务详情显示错误。

也可以让脚本自动创建一个故意镜像拉取失败的 Deployment：

\`\`\`bash
CONFIRM_FAILURE_DRILL=1 ENABLE_DEPLOYMENT_FAILURE_DRILL=1 bash scripts/p0-failure-drill.sh
\`\`\`

脚本会创建镜像为 \`$FAILURE_DEPLOYMENT_IMAGE\` 的 Deployment，采集 rollout、describe、pods 和 events，然后清理该 Deployment。

也可手工使用 kubectl 检查失败事件：

\`\`\`bash
kubectl rollout status deployment/<deployment-name> -n $NAMESPACE --timeout=60s
kubectl get events -n $NAMESPACE --sort-by=.lastTimestamp
\`\`\`

## 3. 服务健康失败演练

对已部署服务执行缩容到 0：

\`\`\`bash
kubectl scale deployment/<deployment-name> -n $NAMESPACE --replicas=0
\`\`\`

等待 60 秒后检查控制台服务详情、服务事件和首页异常摘要。

恢复：

\`\`\`bash
kubectl scale deployment/<deployment-name> -n $NAMESPACE --replicas=$ROLLBACK_REPLICAS
kubectl rollout status deployment/<deployment-name> -n $NAMESPACE --timeout=300s
\`\`\`
EOF
}

write_manual_instructions

capture_optional "baseline-healthz.json" curl -fsS "$CONTROL_PLANE_URL/healthz"
api_capture "baseline-dashboard-overview.json" "/api/v1/dashboard/overview"
api_capture "baseline-services.json" "/api/v1/services"
capture_optional "baseline-kubectl-nodes-wide.txt" kubectl get nodes -o wide
capture_optional "baseline-kubectl-pods-wide.txt" kubectl get pods -n "$NAMESPACE" -o wide
capture_optional "baseline-kubectl-events.txt" kubectl get events -n "$NAMESPACE" --sort-by=.lastTimestamp

if [[ "$CONFIRM_FAILURE_DRILL" != "1" ]]; then
  warn "CONFIRM_FAILURE_DRILL is not 1; collected baseline evidence and wrote manual steps only"
else
  if [[ -n "$NODE_NAME" ]]; then
    cat >"$FAILURE_DRILL_DIR/node-offline-command.txt" <<EOF
# Execute on node $NODE_NAME, not on the control-plane host:
sudo systemctl stop workstation-cfn-agent

# restore:
sudo systemctl start workstation-cfn-agent
EOF
    warn "node offline command was written for manual execution on $NODE_NAME"
  else
    warn "NODE_NAME is empty; skipped node offline drill command generation"
  fi

  if [[ "$ENABLE_DEPLOYMENT_FAILURE_DRILL" = "1" ]]; then
    capture_optional "deployment-failure-create.txt" kubectl create deployment "$FAILURE_DEPLOYMENT_NAME" -n "$NAMESPACE" --image="$FAILURE_DEPLOYMENT_IMAGE"
    capture_optional "deployment-failure-rollout.txt" kubectl rollout status deployment "$FAILURE_DEPLOYMENT_NAME" -n "$NAMESPACE" --timeout=60s
    capture_optional "deployment-failure-describe.txt" kubectl describe deployment "$FAILURE_DEPLOYMENT_NAME" -n "$NAMESPACE"
    capture_optional "deployment-failure-pods.txt" kubectl get pods -n "$NAMESPACE" -l "app=$FAILURE_DEPLOYMENT_NAME" -o wide
    capture_optional "deployment-failure-events.txt" kubectl get events -n "$NAMESPACE" --sort-by=.lastTimestamp
    api_capture "after-deployment-failure-dashboard-overview.json" "/api/v1/dashboard/overview"
    api_capture "after-deployment-failure-services.json" "/api/v1/services"
    capture_optional "cleanup-deployment-failure.txt" kubectl delete deployment "$FAILURE_DEPLOYMENT_NAME" -n "$NAMESPACE" --ignore-not-found=true
  else
    warn "ENABLE_DEPLOYMENT_FAILURE_DRILL is not 1; skipped automatic deployment failure drill"
  fi

  if [[ -n "$SERVICE_NAME" ]]; then
    capture_optional "service-scale-to-zero.txt" kubectl scale deployment "$HEALTH_DEPLOYMENT_NAME" -n "$NAMESPACE" --replicas=0
    capture_optional "service-rollout-after-scale-zero.txt" kubectl rollout status deployment "$HEALTH_DEPLOYMENT_NAME" -n "$NAMESPACE" --timeout=60s
    api_capture "after-health-failure-dashboard-overview.json" "/api/v1/dashboard/overview"
    api_capture "after-health-failure-services.json" "/api/v1/services"
    capture_optional "after-health-failure-events.txt" kubectl get events -n "$NAMESPACE" --sort-by=.lastTimestamp
    capture_optional "restore-service-replicas.txt" kubectl scale deployment "$HEALTH_DEPLOYMENT_NAME" -n "$NAMESPACE" --replicas="$ROLLBACK_REPLICAS"
    capture_optional "restore-service-rollout.txt" kubectl rollout status deployment "$HEALTH_DEPLOYMENT_NAME" -n "$NAMESPACE" --timeout=300s
  else
    warn "SERVICE_NAME is empty; skipped service health failure drill"
  fi
fi

cat >"$FAILURE_DRILL_DIR/failure-drill-report.md" <<EOF
# WorkstationCFN P0 异常演练报告

生成时间：$(date -Iseconds)

## 演练参数

- 控制面地址：$CONTROL_PLANE_URL
- 命名空间：$NAMESPACE
- 节点：${NODE_NAME:-未提供}
- 服务/Deployment：${SERVICE_NAME:-未提供}
- 确认执行破坏性动作：$CONFIRM_FAILURE_DRILL
- 自动部署失败演练：$ENABLE_DEPLOYMENT_FAILURE_DRILL
- 自动部署失败名称：$FAILURE_DEPLOYMENT_NAME
- 自动部署失败镜像：$FAILURE_DEPLOYMENT_IMAGE

## 自动采集摘要

- 通过项：$pass_count
- 失败项：$fail_count
- 跳过/警告项：$warn_count

## 必验异常

- [ ] 节点离线：停止 Agent 后，首页/节点列表/节点详情可见异常。
- [ ] 部署失败：失败任务、服务状态、错误日志可见。
- [ ] 服务健康失败：服务详情事件、健康状态、首页异常摘要可见。

## 证据文件

- baseline-healthz.json
- baseline-dashboard-overview.json
- baseline-services.json
- baseline-kubectl-nodes-wide.txt
- baseline-kubectl-pods-wide.txt
- baseline-kubectl-events.txt
- manual-failure-drill-steps.md
- node-offline-evidence.txt
- after-health-failure-dashboard-overview.json
- after-health-failure-services.json
- after-health-failure-events.txt
- deployment-failure-create.txt
- deployment-failure-rollout.txt
- deployment-failure-describe.txt
- deployment-failure-pods.txt
- deployment-failure-events.txt
- cleanup-deployment-failure.txt

## restore / 恢复检查

- [ ] 已在目标节点执行 \`sudo systemctl start workstation-cfn-agent\`。
- [ ] 已执行自动部署失败清理，或确认 \`kubectl get deployment $FAILURE_DEPLOYMENT_NAME -n $NAMESPACE\` 不存在。
- [ ] 已执行 \`kubectl scale deployment <name> -n $NAMESPACE --replicas=$ROLLBACK_REPLICAS\`。
- [ ] 已执行 \`kubectl rollout status deployment <name> -n $NAMESPACE --timeout=300s\`。
- [ ] 控制台首页无未恢复的演练异常。

## 问题记录

| 编号 | 异常类型 | 现象 | 处理结论 |
|---|---|---|---|
|  |  |  |  |
EOF

printf 'P0 failure drill bundle written to %s\n' "$FAILURE_DRILL_DIR"
if [[ "$fail_count" -gt 0 ]]; then
  exit 1
fi
