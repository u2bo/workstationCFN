#!/usr/bin/env bash
set -uo pipefail

PREFLIGHT_ROLE="${PREFLIGHT_ROLE:-control-plane}"
PRECHECK_REPORT_DIR="${PRECHECK_REPORT_DIR:-exports/p0-site-preflight-$(date +%Y%m%d-%H%M%S)}"
MASTER_URL="${MASTER_URL:-}"
MASTER_K3S_URL="${MASTER_K3S_URL:-}"
K3S_INSTALL_URL="${K3S_INSTALL_URL:-https://get.k3s.io}"
WORKSTATION_PORT="${WORKSTATION_PORT:-63382}"
K3S_PORT="${K3S_PORT:-6443}"
MIN_CPU_CORES="${MIN_CPU_CORES:-4}"
MIN_MEM_KB="${MIN_MEM_KB:-8000000}"
MIN_DISK_KB="${MIN_DISK_KB:-100000000}"

mkdir -p "$PRECHECK_REPORT_DIR"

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
  {
    printf '$'
    printf ' %q' "$@"
    printf '\n\n'
    "$@"
  } >"$PRECHECK_REPORT_DIR/$name" 2>&1
}

has_cmd() {
  command -v "$1" >/dev/null 2>&1
}

check_role() {
  case "$PREFLIGHT_ROLE" in
    control-plane|worker|gpu|npu)
      pass "PREFLIGHT_ROLE is $PREFLIGHT_ROLE"
      ;;
    *)
      fail "PREFLIGHT_ROLE must be control-plane|worker|gpu|npu"
      ;;
  esac
}

check_os() {
  if [[ -f /etc/os-release ]]; then
    capture "os-release.txt" cat /etc/os-release
    if grep -Eiq 'Ubuntu|ID=ubuntu' /etc/os-release; then
      pass "OS is Ubuntu or Ubuntu-compatible"
    else
      warn "OS is not Ubuntu; MVP field guide recommends Ubuntu 22.04"
    fi
  else
    fail "/etc/os-release was not found"
  fi
}

check_identity_and_network() {
  if [[ "$(id -u)" -eq 0 ]]; then
    pass "running as root"
  else
    warn "not running as root; install scripts require sudo/root"
  fi

  if has_cmd hostname; then
    capture "hostname-ip.txt" hostname -I
    if hostname -I | awk '{print $1}' | grep -Eq '^[0-9]+\.'; then
      pass "primary IP is discoverable via hostname -I"
    else
      warn "hostname -I did not return an IPv4 address"
    fi
  else
    fail "hostname command is missing"
  fi
}

check_capacity() {
  local cpu_cores
  cpu_cores="$(getconf _NPROCESSORS_ONLN 2>/dev/null || echo 0)"
  if [[ "${cpu_cores:-0}" -ge "$MIN_CPU_CORES" ]]; then
    pass "CPU cores $cpu_cores >= $MIN_CPU_CORES"
  else
    warn "CPU cores $cpu_cores lower than recommended $MIN_CPU_CORES"
  fi

  if [[ -r /proc/meminfo ]]; then
    local mem_kb
    mem_kb="$(awk '/MemTotal/ {print $2}' /proc/meminfo)"
    capture "meminfo.txt" cat /proc/meminfo
    if [[ "${mem_kb:-0}" -ge "$MIN_MEM_KB" ]]; then
      pass "MemTotal ${mem_kb}KB >= ${MIN_MEM_KB}KB"
    else
      warn "MemTotal ${mem_kb}KB lower than recommended ${MIN_MEM_KB}KB"
    fi
  else
    fail "/proc/meminfo was not found"
  fi

  local disk_kb
  disk_kb="$(df -Pk . | awk 'NR==2 {print $4}')"
  capture "disk.txt" df -Pk .
  if [[ "${disk_kb:-0}" -ge "$MIN_DISK_KB" ]]; then
    pass "available disk ${disk_kb}KB >= ${MIN_DISK_KB}KB"
  else
    warn "available disk ${disk_kb}KB lower than recommended ${MIN_DISK_KB}KB"
  fi
}

check_commands() {
  for cmd in curl awk grep sed df; do
    if has_cmd "$cmd"; then
      pass "$cmd is available"
    else
      fail "$cmd is missing"
    fi
  done
}

check_ports_for_control_plane() {
  if [[ "$PREFLIGHT_ROLE" != "control-plane" ]]; then
    return 0
  fi

  if has_cmd ss; then
    capture "listening-ports.txt" ss -lntp
    if ss -lntp | grep -Eq ":${WORKSTATION_PORT}\b"; then
      warn "port $WORKSTATION_PORT is already listening; control-plane install may conflict"
    else
      pass "port $WORKSTATION_PORT is not currently listening"
    fi
    if ss -lntp | grep -Eq ":${K3S_PORT}\b"; then
      warn "port $K3S_PORT is already listening; existing k3s may be present"
    else
      pass "port $K3S_PORT is not currently listening"
    fi
  else
    warn "ss is missing; skipped port checks for 63382 and 6443"
  fi
}

check_urls() {
  if has_cmd curl; then
    if curl -fsS --connect-timeout 5 "$K3S_INSTALL_URL" >/dev/null 2>"$PRECHECK_REPORT_DIR/k3s-install-url.err"; then
      pass "K3S_INSTALL_URL is reachable"
    else
      warn "K3S_INSTALL_URL is not reachable; prepare offline k3s package or internal mirror"
    fi

    if [[ "$PREFLIGHT_ROLE" != "control-plane" ]]; then
      if [[ -z "$MASTER_URL" ]]; then
        fail "MASTER_URL is required for worker/gpu/npu preflight"
      elif curl -fsS --connect-timeout 5 "$MASTER_URL/healthz" >"$PRECHECK_REPORT_DIR/master-healthz.json" 2>"$PRECHECK_REPORT_DIR/master-healthz.err"; then
        pass "MASTER_URL healthz is reachable"
      else
        fail "MASTER_URL healthz is not reachable"
      fi

      if [[ -n "$MASTER_K3S_URL" ]]; then
        if curl -kfsS --connect-timeout 5 "$MASTER_K3S_URL" >"$PRECHECK_REPORT_DIR/master-k3s.txt" 2>"$PRECHECK_REPORT_DIR/master-k3s.err"; then
          pass "MASTER_K3S_URL is reachable"
        else
          warn "MASTER_K3S_URL is not reachable with curl; verify TCP 6443 between nodes"
        fi
      fi
    fi
  fi
}

check_gpu() {
  if [[ "$PREFLIGHT_ROLE" != "gpu" ]]; then
    return 0
  fi

  if has_cmd nvidia-smi; then
    if nvidia-smi >"$PRECHECK_REPORT_DIR/nvidia-smi.txt" 2>&1; then
      pass "nvidia-smi is available"
    else
      fail "nvidia-smi exists but failed"
    fi
  else
    fail "nvidia-smi is missing on GPU node"
  fi
}

check_npu() {
  if [[ "$PREFLIGHT_ROLE" != "npu" ]]; then
    return 0
  fi

  if has_cmd npu-smi; then
    if npu-smi info >"$PRECHECK_REPORT_DIR/npu-smi.txt" 2>&1; then
      pass "npu-smi info is available"
      if grep -Eiq 'Ascend|Huawei|NPU' "$PRECHECK_REPORT_DIR/npu-smi.txt"; then
        pass "Huawei Ascend/NPU output is visible"
      else
        warn "npu-smi output did not include Ascend/Huawei/NPU keywords"
      fi
    else
      fail "npu-smi info exists but failed"
    fi
  else
    fail "npu-smi is missing on NPU node"
  fi
}

check_kubectl() {
  if has_cmd kubectl; then
    if kubectl get nodes >"$PRECHECK_REPORT_DIR/kubectl-nodes.txt" 2>&1; then
      pass "kubectl get nodes succeeded"
    else
      warn "kubectl get nodes failed; expected before install, but must pass after k3s join"
    fi
  else
    warn "kubectl is missing; expected before install, but must exist after k3s join"
  fi
}

check_role
check_os
check_identity_and_network
check_capacity
check_commands
check_ports_for_control_plane
check_urls
check_gpu
check_npu
check_kubectl

cat >"$PRECHECK_REPORT_DIR/p0-site-preflight-report.md" <<EOF
# WorkstationCFN P0 现场预检报告

生成时间：$(date -Iseconds)

## 参数

- 角色：$PREFLIGHT_ROLE
- 控制面地址：${MASTER_URL:-未提供}
- k3s 地址：${MASTER_K3S_URL:-未提供}
- k3s 安装源：$K3S_INSTALL_URL
- 控制台端口：$WORKSTATION_PORT
- k3s 端口：$K3S_PORT

## 摘要

- 通过项：$pass_count
- 失败项：$fail_count
- 警告项：$warn_count

## 结论

- [ ] 失败项已清零。
- [ ] 警告项已确认可接受或已修复。
- [ ] 可以进入安装/接入/部署验收。
EOF

printf 'P0 site preflight report written to %s\n' "$PRECHECK_REPORT_DIR"
printf 'P0 site preflight completed with %s failure(s), %s warning(s).\n' "$fail_count" "$warn_count"
if [[ "$fail_count" -gt 0 ]]; then
  exit 1
fi
