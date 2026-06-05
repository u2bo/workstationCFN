#!/usr/bin/env bash
set -uo pipefail

CONTROL_PLANE_URL="${CONTROL_PLANE_URL:-http://localhost:63382}"
P0_RUN_DIR="${P0_RUN_DIR:-exports/p0-field-run-$(date +%Y%m%d-%H%M%S)}"
P0_PHASES="${P0_PHASES:-preflight,evidence,acceptance,drill,troubleshooting,verify}"
P0_RUN_DRY_RUN="${P0_RUN_DRY_RUN:-0}"
PREFLIGHT_ROLE="${PREFLIGHT_ROLE:-control-plane}"
PREFLIGHT_ROLES="${PREFLIGHT_ROLES:-control-plane,gpu}"
WORKSTATION_TOKEN="${WORKSTATION_TOKEN:-}"
WORKSTATION_NAMESPACE="${WORKSTATION_NAMESPACE:-workstation-system}"
RUN_VERIFY="${RUN_VERIFY:-1}"
STRICT_SITE="${STRICT_SITE:-1}"
EXPECTED_NODES="${EXPECTED_NODES:-4}"
EXPECTED_GPU_NODES="${EXPECTED_GPU_NODES:-1}"
EXPECTED_NPU_NODES="${EXPECTED_NPU_NODES:-0}"

mkdir -p "$P0_RUN_DIR"

PREFLIGHT_DIR_OVERRIDE="${PREFLIGHT_DIR:-}"
PREFLIGHT_DIR="${PREFLIGHT_DIR_OVERRIDE:-$P0_RUN_DIR/preflight-$PREFLIGHT_ROLE}"
EVIDENCE_DIR="${EVIDENCE_DIR:-$P0_RUN_DIR/p0-evidence}"
FAILURE_DRILL_DIR="${FAILURE_DRILL_DIR:-$P0_RUN_DIR/failure-drill}"
TROUBLESHOOTING_DIR="${TROUBLESHOOTING_DIR:-$P0_RUN_DIR/troubleshooting-bundle}"
WINDOWS_PREFLIGHT_DIR="${WINDOWS_PREFLIGHT_DIR:-}"
INSTALL_EVIDENCE_DIR="${INSTALL_EVIDENCE_DIR:-}"
AGENT_INSTALL_EVIDENCE_DIRS="${AGENT_INSTALL_EVIDENCE_DIRS:-}"
P0_ACCEPTANCE_REPORT_FILE="${P0_ACCEPTANCE_REPORT_FILE:-}"
UI_SCREENSHOT_DIR="${UI_SCREENSHOT_DIR:-}"
ACCEPTANCE_OUTPUT="${ACCEPTANCE_OUTPUT:-$P0_RUN_DIR/p0-acceptance-check.txt}"
VERIFY_OUTPUT="${VERIFY_OUTPUT:-$P0_RUN_DIR/p0-verify.txt}"
GAP_REPORT="${GAP_REPORT:-$P0_RUN_DIR/p0-evidence-gap-report.md}"
REPORT_FILE="$P0_RUN_DIR/p0-field-run-report.md"

pass_count=0
fail_count=0
skip_count=0
preflight_dirs=()

append_npu_preflight_role() {
  if ! [[ "$EXPECTED_NPU_NODES" =~ ^[0-9]+$ ]] || [[ "$EXPECTED_NPU_NODES" -le 0 ]]; then
    return 0
  fi
  case ",${PREFLIGHT_ROLES//[[:space:]]/}," in
    *,npu,*) return 0 ;;
    *) PREFLIGHT_ROLES="$PREFLIGHT_ROLES,npu" ;;
  esac
}

has_phase() {
  local phase="$1"
  case ",$P0_PHASES," in
    *",$phase,"*) return 0 ;;
    *) return 1 ;;
  esac
}

join_by_path_delimiter() {
  local joined=""
  local item
  for item in "$@"; do
    if [[ -z "$joined" ]]; then
      joined="$item"
    else
      joined="$joined:$item"
    fi
  done
  printf '%s' "$joined"
}

preflight_dir_for_role() {
  local role="$1"
  if [[ -n "$PREFLIGHT_DIR_OVERRIDE" && "$role" = "$PREFLIGHT_ROLE" ]]; then
    printf '%s' "$PREFLIGHT_DIR_OVERRIDE"
  else
    printf '%s' "$P0_RUN_DIR/preflight-$role"
  fi
}

record_pass() {
  pass_count=$((pass_count + 1))
  printf '[PASS] %s\n' "$1"
}

record_fail() {
  fail_count=$((fail_count + 1))
  printf '[FAIL] %s\n' "$1" >&2
}

record_skip() {
  skip_count=$((skip_count + 1))
  printf '[SKIP] %s\n' "$1"
}

copy_ui_screenshots() {
  if [[ -z "$UI_SCREENSHOT_DIR" ]]; then
    return 0
  fi
  if [[ "$P0_RUN_DRY_RUN" = "1" ]]; then
    record_skip "UI screenshot copy dry-run"
    return 0
  fi
  if [[ ! -d "$UI_SCREENSHOT_DIR" ]]; then
    record_fail "UI_SCREENSHOT_DIR was provided but not found: $UI_SCREENSHOT_DIR"
    return 1
  fi
  mkdir -p "$EVIDENCE_DIR"
  local missing=0
  local name
  for name in ui-dashboard-overview.png ui-nodes-list.png ui-services-list.png ui-failure-drill.png; do
    if [[ ! -s "$UI_SCREENSHOT_DIR/$name" ]]; then
      record_fail "UI screenshot evidence missing or empty: $UI_SCREENSHOT_DIR/$name"
      missing=1
      continue
    fi
    cp "$UI_SCREENSHOT_DIR/$name" "$EVIDENCE_DIR/$name"
  done
  if [[ "$missing" -eq 0 ]]; then
    record_pass "UI screenshots copied into evidence directory"
  fi
  return "$missing"
}

run_step() {
  local name="$1"
  shift
  local output="$P0_RUN_DIR/$name.txt"
  if [[ "$P0_RUN_DRY_RUN" = "1" ]]; then
    {
      printf '$'
      printf ' %q' "$@"
      printf '\n'
    } >"$output"
    record_skip "$name dry-run"
    return 0
  fi
  {
    printf '$'
    printf ' %q' "$@"
    printf '\n\n'
    "$@"
  } >"$output" 2>&1
  local code=$?
  if [[ "$code" -eq 0 ]]; then
    record_pass "$name"
  else
    record_fail "$name exited with $code; see $output"
  fi
  return 0
}

write_report() {
  cat >"$REPORT_FILE" <<EOF
# WorkstationCFN P0 现场执行报告

生成时间：$(date -Iseconds)

## 输入

- 控制面地址：$CONTROL_PLANE_URL
- 执行目录：$P0_RUN_DIR
- 执行阶段：$P0_PHASES
- 预检角色：$PREFLIGHT_ROLES
- dry-run：$P0_RUN_DRY_RUN
- RUN_VERIFY：$RUN_VERIFY
- STRICT_SITE：$STRICT_SITE
- EXPECTED_NODES：$EXPECTED_NODES
- EXPECTED_GPU_NODES：$EXPECTED_GPU_NODES
- EXPECTED_NPU_NODES：$EXPECTED_NPU_NODES
- namespace：$WORKSTATION_NAMESPACE
- WORKSTATION_TOKEN：$(if [[ -n "$WORKSTATION_TOKEN" ]]; then printf '已提供'; else printf '未提供'; fi)

## 输出目录

- 预检目录：$(join_by_path_delimiter "${preflight_dirs[@]}")
- P0 证据目录：$EVIDENCE_DIR
- 异常演练目录：$FAILURE_DRILL_DIR
- 排障证据目录：$TROUBLESHOOTING_DIR
- 安装证据目录：${INSTALL_EVIDENCE_DIR:-未提供}
- Agent 安装证据目录：${AGENT_INSTALL_EVIDENCE_DIRS:-未提供}
- 外部已签核验收报告：${P0_ACCEPTANCE_REPORT_FILE:-未提供}
- UI 截图目录：${UI_SCREENSHOT_DIR:-未提供}
- Windows 预检目录：${WINDOWS_PREFLIGHT_DIR:-未提供}
- P0 冒烟验收输出：$ACCEPTANCE_OUTPUT
- 证据门禁输出：$VERIFY_OUTPUT
- 证据缺口报告：$GAP_REPORT

## 自动执行摘要

- 通过项：$pass_count
- 失败项：$fail_count
- 跳过项：$skip_count

## Go / No-Go

只有 `npm run p0:verify` 输出通过，并且现场截图与人工验收记录补齐后，才能判定试点 MVP Go。
EOF
}

validate_required_inputs() {
  local invalid=0
  if ! [[ "$EXPECTED_NODES" =~ ^[0-9]+$ ]] || [[ "$EXPECTED_NODES" -lt 1 ]]; then
    record_fail "EXPECTED_NODES must be a positive integer"
    invalid=1
  fi
  if ! [[ "$EXPECTED_GPU_NODES" =~ ^[0-9]+$ ]]; then
    record_fail "EXPECTED_GPU_NODES must be a non-negative integer"
    invalid=1
  fi
  if ! [[ "$EXPECTED_NPU_NODES" =~ ^[0-9]+$ ]]; then
    record_fail "EXPECTED_NPU_NODES must be a non-negative integer"
    invalid=1
  fi
  if [[ "$P0_RUN_DRY_RUN" != "1" ]] && [[ "$STRICT_SITE" = "1" ]] && has_phase evidence && [[ -z "$WORKSTATION_TOKEN" ]]; then
    record_fail "WORKSTATION_TOKEN is required when STRICT_SITE=1 and evidence phase is enabled; api-nodes.json cannot be collected without it"
    invalid=1
  fi
  if [[ "$P0_RUN_DRY_RUN" != "1" ]] && [[ "$STRICT_SITE" = "1" ]] && [[ "$RUN_VERIFY" = "1" ]] && has_phase verify; then
    if [[ -z "$INSTALL_EVIDENCE_DIR" ]]; then
      record_fail "INSTALL_EVIDENCE_DIR is required when STRICT_SITE=1 and verify phase is enabled; control-plane install evidence cannot be verified without it"
      invalid=1
    fi
    local expected_child_nodes=0
    if [[ "$EXPECTED_NODES" =~ ^[0-9]+$ ]] && [[ "$EXPECTED_NODES" -gt 1 ]]; then
      expected_child_nodes=$((EXPECTED_NODES - 1))
    fi
    if [[ "$expected_child_nodes" -gt 0 ]] && [[ -z "$AGENT_INSTALL_EVIDENCE_DIRS" ]]; then
      record_fail "AGENT_INSTALL_EVIDENCE_DIRS is required when STRICT_SITE=1 and EXPECTED_NODES=$EXPECTED_NODES; agent install evidence cannot be verified without it"
      invalid=1
    fi
    if [[ -z "$P0_ACCEPTANCE_REPORT_FILE" ]]; then
      record_fail "P0_ACCEPTANCE_REPORT_FILE is required when STRICT_SITE=1 and verify phase is enabled; p0-acceptance-report.md is generated as an unchecked template otherwise"
      invalid=1
    elif [[ ! -f "$P0_ACCEPTANCE_REPORT_FILE" ]]; then
      record_fail "P0_ACCEPTANCE_REPORT_FILE was provided but not found: $P0_ACCEPTANCE_REPORT_FILE"
      invalid=1
    fi
  fi
  if [[ "$invalid" -ne 0 ]]; then
    write_report
    return 1
  fi
  return 0
}

if ! validate_required_inputs; then
  printf 'P0 field run report written to %s\n' "$REPORT_FILE"
  exit 1
fi

append_npu_preflight_role

if has_phase preflight; then
  IFS=',' read -r -a preflight_roles <<<"$PREFLIGHT_ROLES"
  for role in "${preflight_roles[@]}"; do
    role="${role//[[:space:]]/}"
    if [[ -z "$role" ]]; then
      continue
    fi
    role_dir="$(preflight_dir_for_role "$role")"
    preflight_dirs+=("$role_dir")
    run_step "01-preflight-$role" env \
    PRECHECK_REPORT_DIR="$role_dir" \
    PREFLIGHT_ROLE="$role" \
    CONTROL_PLANE_URL="$CONTROL_PLANE_URL" \
    MASTER_URL="${MASTER_URL:-$CONTROL_PLANE_URL}" \
    MASTER_K3S_URL="${MASTER_K3S_URL:-}" \
    bash scripts/p0-site-preflight.sh
  done
else
  IFS=',' read -r -a preflight_roles <<<"$PREFLIGHT_ROLES"
  for role in "${preflight_roles[@]}"; do
    role="${role//[[:space:]]/}"
    if [[ -n "$role" ]]; then
      preflight_dirs+=("$(preflight_dir_for_role "$role")")
    fi
  done
fi

if has_phase evidence; then
  run_step "02-collect-p0-evidence" env \
  CONTROL_PLANE_URL="$CONTROL_PLANE_URL" \
  EVIDENCE_DIR="$EVIDENCE_DIR" \
  PREFLIGHT_DIRS="$(join_by_path_delimiter "${preflight_dirs[@]}")" \
  FAILURE_DRILL_DIR="$FAILURE_DRILL_DIR" \
  WORKSTATION_TOKEN="$WORKSTATION_TOKEN" \
  WORKSTATION_NAMESPACE="$WORKSTATION_NAMESPACE" \
  OLLAMA_URL="${OLLAMA_URL:-}" \
  OLLAMA_MODEL="${OLLAMA_MODEL:-}" \
  OLLAMA_DEPLOYMENT="${OLLAMA_DEPLOYMENT:-ollama}" \
  OLLAMA_SERVICE="${OLLAMA_SERVICE:-ollama}" \
  OPENWEBUI_URL="${OPENWEBUI_URL:-}" \
  OPENWEBUI_DEPLOYMENT="${OPENWEBUI_DEPLOYMENT:-}" \
  OPENWEBUI_SERVICE="${OPENWEBUI_SERVICE:-openwebui}" \
  OPENWEBUI_MODEL_CALL_FILE="${OPENWEBUI_MODEL_CALL_FILE:-}" \
  P0_ACCEPTANCE_REPORT_FILE="$P0_ACCEPTANCE_REPORT_FILE" \
  EMBEDDING_URL="${EMBEDDING_URL:-}" \
  EMBEDDING_DEPLOYMENT="${EMBEDDING_DEPLOYMENT:-bge-embedding}" \
  EMBEDDING_SERVICE="${EMBEDDING_SERVICE:-bge-embedding}" \
  RERANK_URL="${RERANK_URL:-}" \
  RERANK_DEPLOYMENT="${RERANK_DEPLOYMENT:-bge-rerank}" \
  RERANK_SERVICE="${RERANK_SERVICE:-bge-rerank}" \
  EXPECTED_GPU_NODES="$EXPECTED_GPU_NODES" \
  EXPECTED_NPU_NODES="$EXPECTED_NPU_NODES" \
  AGENT_INSTALL_EVIDENCE_DIRS="$AGENT_INSTALL_EVIDENCE_DIRS" \
  bash scripts/collect-p0-evidence.sh
fi

if has_phase acceptance; then
  run_step "03-p0-acceptance-check" env \
  CONTROL_PLANE_URL="$CONTROL_PLANE_URL" \
  EXPECTED_NODES="$EXPECTED_NODES" \
  EXPECTED_GPU_NODES="$EXPECTED_GPU_NODES" \
  WORKSTATION_TOKEN="$WORKSTATION_TOKEN" \
  OLLAMA_URL="${OLLAMA_URL:-}" \
  OLLAMA_MODEL="${OLLAMA_MODEL:-}" \
  OPENWEBUI_URL="${OPENWEBUI_URL:-}" \
  EMBEDDING_URL="${EMBEDDING_URL:-}" \
  EMBEDDING_MODEL="${EMBEDDING_MODEL:-BAAI/bge-m3}" \
  RERANK_URL="${RERANK_URL:-}" \
  RERANK_MODEL="${RERANK_MODEL:-BAAI/bge-reranker-v2-m3}" \
  bash scripts/p0-acceptance-check.sh
  if [[ -f "$P0_RUN_DIR/03-p0-acceptance-check.txt" ]]; then
    cp "$P0_RUN_DIR/03-p0-acceptance-check.txt" "$ACCEPTANCE_OUTPUT"
  fi
fi

if has_phase drill; then
  run_step "04-failure-drill" env \
  CONTROL_PLANE_URL="$CONTROL_PLANE_URL" \
  FAILURE_DRILL_DIR="$FAILURE_DRILL_DIR" \
  WORKSTATION_TOKEN="$WORKSTATION_TOKEN" \
  NODE_NAME="${NODE_NAME:-}" \
  SERVICE_NAME="${SERVICE_NAME:-}" \
  CONFIRM_FAILURE_DRILL="${CONFIRM_FAILURE_DRILL:-0}" \
  bash scripts/p0-failure-drill.sh
fi

if has_phase troubleshooting; then
  run_step "05-troubleshooting-bundle" env \
  CONTROL_PLANE_URL="$CONTROL_PLANE_URL" \
  TROUBLESHOOTING_DIR="$TROUBLESHOOTING_DIR" \
  WORKSTATION_TOKEN="$WORKSTATION_TOKEN" \
  WORKSTATION_NAMESPACE="$WORKSTATION_NAMESPACE" \
  bash scripts/collect-troubleshooting-bundle.sh
fi

if has_phase verify; then
  if [[ "$RUN_VERIFY" = "1" ]]; then
    copy_ui_screenshots
    verify_args=(npm run p0:verify -- "$EVIDENCE_DIR"
      --failure-drill-dir "$FAILURE_DRILL_DIR" \
      --troubleshooting-dir "$TROUBLESHOOTING_DIR" \
      --gap-report "$GAP_REPORT")
    for dir in "${preflight_dirs[@]}"; do
      verify_args+=(--preflight-dir "$dir")
    done
    if [[ "$STRICT_SITE" = "1" ]]; then
      verify_args+=(--strict-site)
    fi
    if [[ -n "$WINDOWS_PREFLIGHT_DIR" ]]; then
      verify_args+=(--windows-preflight-dir "$WINDOWS_PREFLIGHT_DIR")
    fi
    if [[ -n "$INSTALL_EVIDENCE_DIR" ]]; then
      verify_args+=(--install-evidence-dir "$INSTALL_EVIDENCE_DIR")
    fi
    if [[ -n "$P0_ACCEPTANCE_REPORT_FILE" ]]; then
      verify_args+=(--acceptance-report-file "$P0_ACCEPTANCE_REPORT_FILE")
    fi
    if [[ -n "${AGENT_INSTALL_EVIDENCE_DIRS:-}" ]]; then
      IFS=':' read -r -a agent_install_dirs <<<"$AGENT_INSTALL_EVIDENCE_DIRS"
      for dir in "${agent_install_dirs[@]}"; do
        verify_args+=(--agent-install-evidence-dir "$dir")
      done
    fi
    run_step "06-p0-verify" "${verify_args[@]}"
    if [[ -f "$P0_RUN_DIR/06-p0-verify.txt" ]]; then
      cp "$P0_RUN_DIR/06-p0-verify.txt" "$VERIFY_OUTPUT"
    fi
  else
    record_skip "verify disabled by RUN_VERIFY=$RUN_VERIFY"
  fi
fi

write_report
printf 'P0 field run report written to %s\n' "$REPORT_FILE"

if [[ "$fail_count" -gt 0 ]]; then
  exit 1
fi
