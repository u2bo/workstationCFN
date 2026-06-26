#!/usr/bin/env bash
set -uo pipefail

CONTROL_PLANE_URL="${CONTROL_PLANE_URL:-http://localhost:63382}"
TROUBLESHOOTING_DIR="${TROUBLESHOOTING_DIR:-exports/troubleshooting-bundle-$(date +%Y%m%d-%H%M%S)}"
WORKSTATION_TOKEN="${WORKSTATION_TOKEN:-}"
WORKSTATION_NAMESPACE="${WORKSTATION_NAMESPACE:-workstation-system}"
GPU_VENDOR="${GPU_VENDOR:-nvidia}"

mkdir -p "$TROUBLESHOOTING_DIR"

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

redact_file() {
  local file="$1"
  if [[ -f "$file" ]]; then
    sed -i -E \
      -e 's/(Authorization:[[:space:]]*Bearer[[:space:]]+)[^[:space:]"]+/\1REDACTED/g' \
      -e 's/(--token[=[:space:]]+)[^[:space:]"]+/\1REDACTED/g' \
      -e 's/(WORKSTATION_TOKEN=)[^[:space:]"]+/\1REDACTED/g' \
      "$file"
  fi
}

capture() {
  local name="$1"
  shift
  local file="$TROUBLESHOOTING_DIR/$name"
  {
    printf '$'
    printf ' %q' "$@"
    printf '\n\n'
    "$@"
  } >"$file" 2>&1
  local code=$?
  redact_file "$file"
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
    printf 'missing command: %s\n' "$1" >"$TROUBLESHOOTING_DIR/$name"
  fi
}

capture_shell() {
  local name="$1"
  shift
  local file="$TROUBLESHOOTING_DIR/$name"
  {
    printf '$ %s\n\n' "$*"
    "$@"
  } >"$file" 2>&1
  local code=$?
  redact_file "$file"
  if [[ "$code" -eq 0 ]]; then
    record_pass "$name"
  else
    record_fail "$name exited with $code"
  fi
  return 0
}

capture_optional "healthz.json" curl -fsS "$CONTROL_PLANE_URL/healthz"
capture_optional "hostname.txt" hostname
capture_optional "ip-addresses.txt" hostname -I
capture_optional "disk.txt" df -h
capture_optional "memory.txt" free -h
capture_optional "os-release.txt" cat /etc/os-release

if command -v systemctl >/dev/null 2>&1; then
  capture "systemctl-workstation-cfn.txt" systemctl status workstation-cfn.service --no-pager
  capture "systemctl-workstation-agent.txt" systemctl status workstation-cfn-agent.service --no-pager
else
  record_warn "systemctl evidence skipped; systemctl is unavailable"
fi

if command -v journalctl >/dev/null 2>&1; then
  capture "journal-workstation-cfn.txt" journalctl -u workstation-cfn.service -n 300 --no-pager
  capture "journal-workstation-agent.txt" journalctl -u workstation-cfn-agent.service -n 300 --no-pager
  capture "journal-k3s.txt" journalctl -u k3s -n 300 --no-pager
else
  record_warn "journal evidence skipped; journalctl is unavailable"
fi

if command -v kubectl >/dev/null 2>&1; then
  capture "kubectl-nodes-wide.txt" kubectl get nodes -o wide
  capture "kubectl-pods-all-wide.txt" kubectl get pods -A -o wide
  capture "kubectl-pods-workstation-system-wide.txt" kubectl get pods -n "$WORKSTATION_NAMESPACE" -o wide
  capture "kubectl-describe-nodes.txt" kubectl describe nodes
  capture "kubectl-events-all.txt" kubectl get events -A --sort-by=.lastTimestamp
else
  record_warn "kubectl evidence skipped; kubectl is unavailable"
fi

capture_optional "nvidia-smi.txt" nvidia-smi
if command -v amd-smi >/dev/null 2>&1; then
  capture "amd-smi.txt" amd-smi metric --json
elif command -v rocm-smi >/dev/null 2>&1; then
  capture "rocm-smi.txt" rocm-smi --showproductname --showbus --showmeminfo vram --showuse --showtemp --showpower --showuniqueid
elif [[ "${GPU_VENDOR,,}" == "amd" || "${GPU_VENDOR,,}" == "rocm" ]]; then
  record_warn "AMD GPU SMI evidence skipped; missing command: amd-smi or rocm-smi"
  printf 'missing command: amd-smi or rocm-smi\n' >"$TROUBLESHOOTING_DIR/amd-smi.txt"
fi
if command -v npu-smi >/dev/null 2>&1; then
  capture "npu-smi.txt" npu-smi info
else
  record_warn "npu-smi evidence skipped; npu-smi is unavailable"
  printf 'missing command: npu-smi\n' >"$TROUBLESHOOTING_DIR/npu-smi.txt"
fi

if [[ -n "$WORKSTATION_TOKEN" ]] && command -v curl >/dev/null 2>&1; then
  capture "api-dashboard-overview.json" curl -fsS -H "Authorization: Bearer $WORKSTATION_TOKEN" "$CONTROL_PLANE_URL/api/v1/dashboard/overview"
  capture "api-nodes.json" curl -fsS -H "Authorization: Bearer $WORKSTATION_TOKEN" "$CONTROL_PLANE_URL/api/v1/nodes"
  capture "api-services.json" curl -fsS -H "Authorization: Bearer $WORKSTATION_TOKEN" "$CONTROL_PLANE_URL/api/v1/services"
  printf 'Authorization: Bearer REDACTED\n' >"$TROUBLESHOOTING_DIR/auth-redaction-proof.txt"
else
  record_warn "authenticated API evidence skipped; WORKSTATION_TOKEN is empty or curl is missing"
fi

cat >"$TROUBLESHOOTING_DIR/troubleshooting-report.md" <<EOF
# WorkstationCFN 排障证据包

生成时间：$(date -Iseconds)

## 环境

- 控制面地址：$CONTROL_PLANE_URL
- namespace：$WORKSTATION_NAMESPACE
- 证据目录：$TROUBLESHOOTING_DIR

## 自动采集摘要

- 通过项：$pass_count
- 失败项：$fail_count
- 跳过/警告项：$warn_count

## 核心证据文件

- healthz.json
- systemctl-workstation-cfn.txt
- journal-workstation-cfn.txt
- systemctl-workstation-agent.txt
- journal-workstation-agent.txt
- journal-k3s.txt
- kubectl-nodes-wide.txt
- kubectl-pods-all-wide.txt
- kubectl-describe-nodes.txt
- kubectl-events-all.txt
- nvidia-smi.txt
- amd-smi.txt / rocm-smi.txt
- npu-smi.txt
- api-dashboard-overview.json
- api-nodes.json
- api-services.json

## 使用方式

把本目录随 P0 验收报告一起归档。脚本会对 Authorization token 和接入 token 做基础脱敏，但提交外部支持前仍需人工复核敏感信息。
EOF

printf 'Troubleshooting bundle written to %s\n' "$TROUBLESHOOTING_DIR"
if [[ "$fail_count" -gt 0 ]]; then
  exit 1
fi
