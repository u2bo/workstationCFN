#!/usr/bin/env bash
set -uo pipefail

CONTROL_PLANE_URL="${CONTROL_PLANE_URL:-http://localhost:63382}"
EVIDENCE_DIR="${EVIDENCE_DIR:-exports/p0-evidence-$(date +%Y%m%d-%H%M%S)}"
PREFLIGHT_DIRS="${PREFLIGHT_DIRS:-}"
FAILURE_DRILL_DIR="${FAILURE_DRILL_DIR:-}"
WORKSTATION_TOKEN="${WORKSTATION_TOKEN:-}"
OLLAMA_URL="${OLLAMA_URL:-}"
OLLAMA_MODEL="${OLLAMA_MODEL:-}"
OLLAMA_DEPLOYMENT="${OLLAMA_DEPLOYMENT:-ollama}"
OLLAMA_SERVICE="${OLLAMA_SERVICE:-ollama}"
OPENWEBUI_URL="${OPENWEBUI_URL:-}"
OPENWEBUI_DEPLOYMENT="${OPENWEBUI_DEPLOYMENT:-}"
OPENWEBUI_SERVICE="${OPENWEBUI_SERVICE:-openwebui}"
OPENWEBUI_MODEL_CALL_FILE="${OPENWEBUI_MODEL_CALL_FILE:-}"
P0_ACCEPTANCE_REPORT_FILE="${P0_ACCEPTANCE_REPORT_FILE:-}"
WORKSTATION_NAMESPACE="${WORKSTATION_NAMESPACE:-workstation-system}"
EMBEDDING_URL="${EMBEDDING_URL:-}"
EMBEDDING_MODEL="${EMBEDDING_MODEL:-BAAI/bge-m3}"
EMBEDDING_DEPLOYMENT="${EMBEDDING_DEPLOYMENT:-bge-embedding}"
EMBEDDING_SERVICE="${EMBEDDING_SERVICE:-bge-embedding}"
RERANK_URL="${RERANK_URL:-}"
RERANK_MODEL="${RERANK_MODEL:-BAAI/bge-reranker-v2-m3}"
RERANK_DEPLOYMENT="${RERANK_DEPLOYMENT:-bge-rerank}"
RERANK_SERVICE="${RERANK_SERVICE:-bge-rerank}"
EXPECTED_NPU_NODES="${EXPECTED_NPU_NODES:-0}"
EXPECTED_GPU_NODES="${EXPECTED_GPU_NODES:-1}"
GPU_VENDOR="${GPU_VENDOR:-nvidia}"
AGENT_INSTALL_EVIDENCE_DIRS="${AGENT_INSTALL_EVIDENCE_DIRS:-}"

mkdir -p "$EVIDENCE_DIR"

gpu_vendor_normalized="$(printf '%s' "$GPU_VENDOR" | tr '[:upper:]' '[:lower:]')"
if [[ "$gpu_vendor_normalized" != "amd" && "$gpu_vendor_normalized" != "rocm" ]]; then
  gpu_vendor_normalized="nvidia"
fi
gpu_resource_name="nvidia.com/gpu"
gpu_smi_evidence_file="nvidia-smi.txt"
gpu_vendor_label="NVIDIA"
if [[ "$gpu_vendor_normalized" == "amd" || "$gpu_vendor_normalized" == "rocm" ]]; then
  gpu_resource_name="amd.com/gpu"
  gpu_smi_evidence_file="amd-smi.txt or rocm-smi.txt"
  gpu_vendor_label="AMD"
fi

pass_count=0
fail_count=0
warn_count=0

record_pass() {
  pass_count=$((pass_count + 1))
  printf '[PASS] %s\n' "$1"
}

record_fail() {
  fail_count=$((fail_count + 1))
  printf '[FAIL] %s\n' "$1" >&2
}

record_warn() {
  warn_count=$((warn_count + 1))
  printf '[WARN] %s\n' "$1" >&2
}

capture() {
  local name="$1"
  shift
  local file="$EVIDENCE_DIR/$name"
  {
    printf '$'
    printf ' %q' "$@"
    printf '\n\n'
    "$@"
  } >"$file" 2>&1
  local code=$?
  if [[ "$code" -eq 0 ]]; then
    record_pass "$name"
  else
    record_fail "$name exited with $code"
  fi
  return 0
}

capture_optional() {
  local name="$1"
  shift
  if command -v "$1" >/dev/null 2>&1; then
    capture "$name" "$@"
  else
    record_warn "$name skipped; missing command: $1"
    printf 'missing command: %s\n' "$1" >"$EVIDENCE_DIR/$name"
  fi
}

capture_gpu_smi() {
  if [[ "$gpu_vendor_normalized" == "amd" || "$gpu_vendor_normalized" == "rocm" ]]; then
    if command -v amd-smi >/dev/null 2>&1; then
      capture "amd-smi.txt" amd-smi metric --json
    elif command -v rocm-smi >/dev/null 2>&1; then
      capture "rocm-smi.txt" rocm-smi --showproductname --showbus --showmeminfo vram --showuse --showtemp --showpower --showuniqueid
    else
      record_warn "AMD GPU SMI evidence skipped; missing command: amd-smi or rocm-smi"
      printf 'missing command: amd-smi or rocm-smi\n' >"$EVIDENCE_DIR/amd-smi.txt"
    fi
    return 0
  fi
  capture_optional "nvidia-smi.txt" nvidia-smi
}

capture_optional "healthz.json" curl -fsS "$CONTROL_PLANE_URL/healthz"
capture_optional "kubectl-nodes-wide.txt" kubectl get nodes -o wide
capture_optional "kubectl-pods-workstation-system-wide.txt" kubectl get pods -n workstation-system -o wide
capture_optional "kubectl-describe-nodes.txt" kubectl describe nodes
capture_optional "kubectl-all-pods-wide.txt" kubectl get pods -A -o wide
capture_optional "kubectl-events-workstation-system.txt" kubectl get events -n workstation-system --sort-by=.lastTimestamp
if command -v kubectl >/dev/null 2>&1; then
  {
    printf '$ kubectl top pods -n %s --containers\n\n' "$WORKSTATION_NAMESPACE"
    kubectl top pods -n "$WORKSTATION_NAMESPACE" --containers 2>&1
    printf '\n\n$ kubectl describe pods -n %s\n\n' "$WORKSTATION_NAMESPACE"
    kubectl describe pods -n "$WORKSTATION_NAMESPACE" 2>&1
  } >"$EVIDENCE_DIR/service-resource-usage.txt"
  record_pass "service-resource-usage.txt"
else
  record_warn "service-resource-usage.txt skipped; missing command: kubectl"
  printf 'missing command: kubectl\n' >"$EVIDENCE_DIR/service-resource-usage.txt"
fi
capture_gpu_smi
if [[ "$EXPECTED_GPU_NODES" -gt 0 ]]; then
  if [[ -f "scripts/gpu-runtime-preflight.sh" ]]; then
    capture "gpu-runtime-preflight.txt" env EXPECTED_GPU_NODES="$EXPECTED_GPU_NODES" GPU_VENDOR="$gpu_vendor_normalized" bash scripts/gpu-runtime-preflight.sh
  else
    record_warn "gpu-runtime-preflight.txt skipped; scripts/gpu-runtime-preflight.sh was not found from current directory"
    printf 'missing script: scripts/gpu-runtime-preflight.sh\n' >"$EVIDENCE_DIR/gpu-runtime-preflight.txt"
  fi
fi
if [[ "$EXPECTED_NPU_NODES" -gt 0 ]]; then
  if [[ -f "scripts/npu-runtime-preflight.sh" ]]; then
    capture "npu-runtime-preflight.txt" env EXPECTED_NPU_NODES="$EXPECTED_NPU_NODES" bash scripts/npu-runtime-preflight.sh
  else
    record_warn "npu-runtime-preflight.txt skipped; scripts/npu-runtime-preflight.sh was not found from current directory"
    printf 'missing script: scripts/npu-runtime-preflight.sh\n' >"$EVIDENCE_DIR/npu-runtime-preflight.txt"
  fi
  capture_optional "npu-smi.txt" npu-smi info
fi

if [[ -n "$AGENT_INSTALL_EVIDENCE_DIRS" ]]; then
  mkdir -p "$EVIDENCE_DIR/agent-install-evidence"
  IFS=':' read -r -a agent_evidence_dirs <<<"$AGENT_INSTALL_EVIDENCE_DIRS"
  for agent_dir in "${agent_evidence_dirs[@]}"; do
    if [[ -d "$agent_dir" ]]; then
      cp -a "$agent_dir/." "$EVIDENCE_DIR/agent-install-evidence/"
      record_pass "agent-install-evidence from $agent_dir"
    else
      record_fail "agent install evidence directory was provided but not found: $agent_dir"
    fi
  done
else
  record_warn "agent install evidence skipped; set AGENT_INSTALL_EVIDENCE_DIRS to archive child node install reports"
fi

if [[ -n "$WORKSTATION_TOKEN" ]] && command -v curl >/dev/null 2>&1; then
  capture "api-nodes.json" curl -fsS -H "Authorization: Bearer $WORKSTATION_TOKEN" "$CONTROL_PLANE_URL/api/v1/nodes"
  capture "api-services.json" curl -fsS -H "Authorization: Bearer $WORKSTATION_TOKEN" "$CONTROL_PLANE_URL/api/v1/services"
  capture "api-dashboard-overview.json" curl -fsS -H "Authorization: Bearer $WORKSTATION_TOKEN" "$CONTROL_PLANE_URL/api/v1/dashboard/overview"
else
  record_warn "authenticated API evidence skipped; WORKSTATION_TOKEN is empty or curl is missing"
fi

if [[ -n "$OLLAMA_URL" ]]; then
  if [[ -n "$OLLAMA_DEPLOYMENT" ]]; then
    capture_optional "ollama-rollout.txt" kubectl rollout status -n "$WORKSTATION_NAMESPACE" "deploy/$OLLAMA_DEPLOYMENT" --timeout=180s
  fi
  if [[ -n "$OLLAMA_SERVICE" ]]; then
    capture_optional "ollama-service.txt" kubectl get service -n "$WORKSTATION_NAMESPACE" "$OLLAMA_SERVICE" -o wide
  fi
  capture_optional "ollama-tags.json" curl -fsS "$OLLAMA_URL/api/tags"
  if [[ -n "$OLLAMA_MODEL" ]]; then
    ollama_payload="$(printf '{"model":"%s","prompt":"Reply with pong.","stream":false}' "$OLLAMA_MODEL")"
    capture_optional "ollama-generate.json" curl -fsS -H "Content-Type: application/json" -d "$ollama_payload" "$OLLAMA_URL/api/generate"
  else
    record_warn "Ollama generate evidence skipped; OLLAMA_MODEL is empty"
  fi
fi

if [[ -n "$OPENWEBUI_URL" ]]; then
  if [[ -n "$OPENWEBUI_DEPLOYMENT" ]]; then
    capture_optional "openwebui-rollout.txt" kubectl rollout status -n "$WORKSTATION_NAMESPACE" "deploy/$OPENWEBUI_DEPLOYMENT" --timeout=180s
  fi
  if [[ -n "$OPENWEBUI_SERVICE" ]]; then
    capture_optional "openwebui-service.txt" kubectl get service -n "$WORKSTATION_NAMESPACE" "$OPENWEBUI_SERVICE" -o wide
  fi
  capture_optional "openwebui-health.txt" curl -fsS "$OPENWEBUI_URL/health"
fi

if [[ -n "$OPENWEBUI_MODEL_CALL_FILE" ]]; then
  if [[ -f "$OPENWEBUI_MODEL_CALL_FILE" ]]; then
    cp "$OPENWEBUI_MODEL_CALL_FILE" "$EVIDENCE_DIR/openwebui-model-call.txt"
    record_pass "openwebui-model-call.txt"
  else
    record_fail "OPENWEBUI_MODEL_CALL_FILE was provided but not found: $OPENWEBUI_MODEL_CALL_FILE"
  fi
else
  record_warn "OpenWebUI model call evidence skipped; set OPENWEBUI_MODEL_CALL_FILE to archive openwebui-model-call.txt"
fi

if [[ -n "$OPENWEBUI_DEPLOYMENT" ]]; then
  capture_optional "openwebui-ollama-env.txt" kubectl exec -n "$WORKSTATION_NAMESPACE" "deploy/$OPENWEBUI_DEPLOYMENT" -- printenv
else
  record_warn "OpenWebUI OLLAMA_BASE_URL evidence skipped; OPENWEBUI_DEPLOYMENT is empty"
fi

if [[ -n "$EMBEDDING_URL" ]]; then
  if [[ -n "$EMBEDDING_DEPLOYMENT" ]]; then
    capture_optional "bge-embedding-rollout.txt" kubectl rollout status -n "$WORKSTATION_NAMESPACE" "deploy/$EMBEDDING_DEPLOYMENT" --timeout=180s
  fi
  if [[ -n "$EMBEDDING_SERVICE" ]]; then
    capture_optional "bge-embedding-service.txt" kubectl get service -n "$WORKSTATION_NAMESPACE" "$EMBEDDING_SERVICE" -o wide
  fi
  capture_optional "embedding-health.txt" curl -fsS "$EMBEDDING_URL/health"
  embedding_payload="$(printf '{"model":"%s","input":["hello workstation"]}' "$EMBEDDING_MODEL")"
  capture_optional "embedding-response.json" curl -fsS -H "Content-Type: application/json" -d "$embedding_payload" "$EMBEDDING_URL/v1/embeddings"
fi

if [[ -n "$RERANK_URL" ]]; then
  if [[ -n "$RERANK_DEPLOYMENT" ]]; then
    capture_optional "bge-rerank-rollout.txt" kubectl rollout status -n "$WORKSTATION_NAMESPACE" "deploy/$RERANK_DEPLOYMENT" --timeout=180s
  fi
  if [[ -n "$RERANK_SERVICE" ]]; then
    capture_optional "bge-rerank-service.txt" kubectl get service -n "$WORKSTATION_NAMESPACE" "$RERANK_SERVICE" -o wide
  fi
  capture_optional "rerank-health.txt" curl -fsS "$RERANK_URL/health"
  rerank_payload="$(printf '{"model":"%s","query":"hello workstation","documents":["hello workstation","unrelated text"]}' "$RERANK_MODEL")"
  capture_optional "rerank-response.json" curl -fsS -H "Content-Type: application/json" -d "$rerank_payload" "$RERANK_URL/v1/rerank"
fi

if [[ -f "scripts/p0-acceptance-check.sh" ]]; then
  capture "p0-acceptance-check.txt" bash scripts/p0-acceptance-check.sh
else
  record_warn "p0-acceptance-check.sh skipped; script was not found from current directory"
fi

cat >"$EVIDENCE_DIR/p0-acceptance-report.md" <<EOF
# WorkstationCFN P0 现场验收报告

生成时间：$(date -Iseconds)

## 环境

- 控制面地址：$CONTROL_PLANE_URL
- 证据目录：$EVIDENCE_DIR
- 预检目录：${PREFLIGHT_DIRS:-未提供}
- 异常演练目录：${FAILURE_DRILL_DIR:-未提供}
- Agent 安装证据目录：${AGENT_INSTALL_EVIDENCE_DIRS:-未提供}
- Ollama URL：${OLLAMA_URL:-未提供}
- Ollama 模型：${OLLAMA_MODEL:-未提供}
- Ollama Deployment：${OLLAMA_DEPLOYMENT:-未提供}
- Ollama Service：${OLLAMA_SERVICE:-未提供}
- OpenWebUI URL：${OPENWEBUI_URL:-未提供}
- OpenWebUI Deployment：${OPENWEBUI_DEPLOYMENT:-未提供}
- OpenWebUI Service：${OPENWEBUI_SERVICE:-未提供}
- OpenWebUI 模型调用证据文件：${OPENWEBUI_MODEL_CALL_FILE:-未提供}
- 外部已签核验收报告：${P0_ACCEPTANCE_REPORT_FILE:-未提供}
- Workstation namespace：$WORKSTATION_NAMESPACE
- Embedding URL：${EMBEDDING_URL:-未提供}
- Embedding 模型：${EMBEDDING_MODEL:-未提供}
- Embedding Deployment：${EMBEDDING_DEPLOYMENT:-未提供}
- Embedding Service：${EMBEDDING_SERVICE:-未提供}
- Rerank URL：${RERANK_URL:-未提供}
- Rerank 模型：${RERANK_MODEL:-未提供}
- Rerank Deployment：${RERANK_DEPLOYMENT:-未提供}
- Rerank Service：${RERANK_SERVICE:-未提供}
- 预期 GPU 节点数：$EXPECTED_GPU_NODES
- 预期 NPU 节点数：$EXPECTED_NPU_NODES

## 自动采集摘要

- 通过项：$pass_count
- 失败项：$fail_count
- 跳过/警告项：$warn_count

## 证据文件

- healthz.json
- kubectl-nodes-wide.txt
- kubectl-pods-workstation-system-wide.txt
- kubectl-describe-nodes.txt
- kubectl-all-pods-wide.txt
- kubectl-events-workstation-system.txt
- service-resource-usage.txt
- $gpu_smi_evidence_file
- gpu-runtime-preflight.txt
- api-nodes.json
- api-services.json
- api-dashboard-overview.json
- npu-smi.txt
- npu-runtime-preflight.txt
- agent-install-evidence/
- ollama-rollout.txt
- ollama-service.txt
- openwebui-rollout.txt
- openwebui-service.txt
- bge-embedding-rollout.txt
- bge-embedding-service.txt
- bge-rerank-rollout.txt
- bge-rerank-service.txt
- openwebui-ollama-env.txt
- openwebui-model-call.txt
- ollama-generate.json
- embedding-health.txt
- embedding-response.json
- rerank-health.txt
- rerank-response.json
- p0-acceptance-check.txt
- ui-dashboard-overview.png
- ui-nodes-list.png
- ui-services-list.png
- ui-failure-drill.png

## Go / No-Go 手工判定

- [ ] 主节点 30 分钟内安装完成。
- [ ] 至少 3 台子节点完成接入。
- [ ] 至少 3 份 Agent 安装报告显示注册和 k3s worker join 成功，且耗时不超过 600 秒。
- [ ] 至少 1 台 $gpu_vendor_label GPU 节点在 `api-nodes.json` 中展示型号、显存、利用率、温度和驱动版本。
- [ ] 如果设置 `EXPECTED_NPU_NODES>0`，`npu-runtime-preflight.txt` 显示 0 failure，且至少 1 台 NPU 节点在 `api-nodes.json` 中展示型号、内存/显存、利用率和温度。
- [ ] `api-dashboard-overview.json` 包含 `node_health`、`service_health` 和 `incidents`。
- [ ] `api-services.json` 包含 Ollama、OpenWebUI、BGE 的运行状态、健康状态、所属节点、镜像和端口。
- [ ] k3s 能看到 1 主 + 至少 3 子节点。
- [ ] Ollama 真实部署成功并可访问 API。
- [ ] OpenWebUI 可连接平台内 Ollama 并完成一次模型调用。
- [ ] Embedding 或 Rerank 至少一个 BGE 服务真实部署并健康通过，且 response 包含有效向量或分数。
- [ ] Ollama、OpenWebUI、BGE 对应 Deployment rollout 成功，Service 暴露端口正确。
- [ ] 服务资源占用证据包含 Ollama、OpenWebUI、BGE 的 CPU/内存指标，以及 GPU 服务的 `$gpu_resource_name` 分配线索。
- [ ] 已将首页总览、节点列表、服务列表和异常演练控制台截图保存为 `ui-dashboard-overview.png`、`ui-nodes-list.png`、`ui-services-list.png`、`ui-failure-drill.png`。
- [ ] 节点离线、部署失败、服务异常三类异常可见，且异常演练后的 dashboard overview 证据包含对应 incident。

试点 MVP Go/No-Go：待判定

签核人：待填写

签核日期：待填写

> strict-site 门禁要求 Go/No-Go、签核人和签核日期均替换为真实值，不能保留 待填写、待判定、TBD、N/A 等占位值。

## 证据门禁

\`\`\`bash
npm run p0:verify -- "$EVIDENCE_DIR"
\`\`\`

如果异常演练证据单独存放：

\`\`\`bash
npm run p0:verify -- "$EVIDENCE_DIR" --failure-drill-dir <failure-drill-dir>
\`\`\`

如果预检证据单独存放：

\`\`\`bash
npm run p0:verify -- "$EVIDENCE_DIR" --preflight-dir <control-plane-preflight-dir> --preflight-dir <gpu-or-worker-preflight-dir>
\`\`\`

如果异常演练和预检证据都单独存放：

\`\`\`bash
npm run p0:verify -- "$EVIDENCE_DIR" --failure-drill-dir <failure-drill-dir> --preflight-dir <control-plane-preflight-dir> --preflight-dir <gpu-or-worker-preflight-dir>
\`\`\`

如果试点包含 NPU 节点：

\`\`\`bash
EXPECTED_NPU_NODES=$EXPECTED_NPU_NODES npm run p0:verify -- "$EVIDENCE_DIR" --preflight-dir <control-plane-preflight-dir> --preflight-dir <npu-or-gpu-preflight-dir>
\`\`\`

## 问题记录

| 编号 | 问题 | 影响 | 处理结论 |
|---|---|---|---|
|  |  |  |  |
EOF

if [[ -n "$P0_ACCEPTANCE_REPORT_FILE" ]]; then
  if [[ -f "$P0_ACCEPTANCE_REPORT_FILE" ]]; then
    cp "$P0_ACCEPTANCE_REPORT_FILE" "$EVIDENCE_DIR/p0-acceptance-report.md"
    record_pass "p0-acceptance-report.md from P0_ACCEPTANCE_REPORT_FILE"
  else
    record_fail "P0_ACCEPTANCE_REPORT_FILE was provided but not found: $P0_ACCEPTANCE_REPORT_FILE"
  fi
fi

printf 'P0 evidence bundle written to %s\n' "$EVIDENCE_DIR"
if [[ "$fail_count" -gt 0 ]]; then
  exit 1
fi
