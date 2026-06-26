#!/usr/bin/env bash
set -uo pipefail

EXPECTED_GPU_NODES="${EXPECTED_GPU_NODES:-1}"
AMD_RESOURCE_NAME="${AMD_RESOURCE_NAME:-amd.com/gpu}"

fail_count=0
warn_count=0

pass() {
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

has_cmd() {
  command -v "$1" >/dev/null 2>&1
}

if has_cmd amd-smi; then
  if amd-smi metric --json >/tmp/workstation-cfn-amd-smi.json 2>/tmp/workstation-cfn-amd-smi.err; then
    pass "amd-smi metric --json is available"
    cat /tmp/workstation-cfn-amd-smi.json
  elif amd-smi list --json >/tmp/workstation-cfn-amd-smi.json 2>/tmp/workstation-cfn-amd-smi.err; then
    pass "amd-smi list --json is available"
    cat /tmp/workstation-cfn-amd-smi.json
  else
    fail "amd-smi exists but failed"
    cat /tmp/workstation-cfn-amd-smi.err >&2
  fi
elif has_cmd rocm-smi; then
  if rocm-smi --showproductname --showbus --showmeminfo vram --showuse --showtemp --showpower --showuniqueid >/tmp/workstation-cfn-rocm-smi.txt 2>&1; then
    pass "rocm-smi is available"
    cat /tmp/workstation-cfn-rocm-smi.txt
  else
    fail "rocm-smi exists but failed"
    cat /tmp/workstation-cfn-rocm-smi.txt >&2
  fi
else
  fail "amd-smi or rocm-smi is missing; install ROCm first"
fi

if [[ -e /dev/kfd ]]; then
  pass "/dev/kfd exists"
else
  fail "/dev/kfd is missing; ROCm workloads cannot access AMD GPU compute devices"
fi

if [[ -d /dev/dri ]]; then
  pass "/dev/dri exists"
else
  fail "/dev/dri is missing; ROCm workloads cannot access AMD render devices"
fi

if has_cmd rocminfo; then
  if rocminfo >/tmp/workstation-cfn-rocminfo.txt 2>&1; then
    pass "rocminfo is available"
    head -n 80 /tmp/workstation-cfn-rocminfo.txt
  else
    warn "rocminfo exists but failed"
    cat /tmp/workstation-cfn-rocminfo.txt >&2
  fi
else
  warn "rocminfo is missing; ROCm runtime evidence is incomplete"
fi

if has_cmd kubectl; then
  if kubectl get nodes -o wide; then
    pass "kubectl can access k3s nodes"
  else
    fail "kubectl cannot access k3s nodes"
  fi

  gpu_capacity_count="$(kubectl describe nodes 2>/dev/null | grep -c "$AMD_RESOURCE_NAME" || true)"
  if [[ "$gpu_capacity_count" -ge "$EXPECTED_GPU_NODES" ]]; then
    pass "k3s node capacity exposes $AMD_RESOURCE_NAME"
  else
    fail "k3s reports $gpu_capacity_count $AMD_RESOURCE_NAME capacity entries; expected at least $EXPECTED_GPU_NODES"
  fi

  if kubectl get pods -A 2>/dev/null | grep -Eiq 'amd.*device.*plugin|rocm.*device.*plugin|device-plugin'; then
    pass "AMD device-plugin pod is visible"
    kubectl get pods -A | grep -Ei 'amd.*device.*plugin|rocm.*device.*plugin|device-plugin'
  else
    warn "AMD device-plugin pod was not found; GPU scheduling may not work"
  fi
else
  fail "kubectl is missing; install k3s/kubectl first"
fi

printf 'AMD GPU runtime preflight completed with %s failure(s), %s warning(s).\n' "$fail_count" "$warn_count"
if [[ "$fail_count" -gt 0 ]]; then
  exit 1
fi
