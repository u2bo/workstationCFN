#!/usr/bin/env bash
set -uo pipefail

EXPECTED_GPU_NODES="${EXPECTED_GPU_NODES:-1}"
GPU_VENDOR="${GPU_VENDOR:-nvidia}"

if [[ "${GPU_VENDOR,,}" == "amd" || "${GPU_VENDOR,,}" == "rocm" ]]; then
  script_dir="$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" && pwd)"
  exec "$script_dir/amd-gpu-runtime-preflight.sh"
fi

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

if has_cmd nvidia-smi; then
  if nvidia-smi >/tmp/workstation-cfn-nvidia-smi.txt 2>&1; then
    pass "nvidia-smi is available"
    cat /tmp/workstation-cfn-nvidia-smi.txt
  else
    fail "nvidia-smi exists but failed"
    cat /tmp/workstation-cfn-nvidia-smi.txt >&2
  fi
else
  fail "nvidia-smi is missing; install NVIDIA driver first"
fi

if has_cmd kubectl; then
  if kubectl get nodes -o wide; then
    pass "kubectl can access k3s nodes"
  else
    fail "kubectl cannot access k3s nodes"
  fi

  gpu_capacity_count="$(kubectl describe nodes 2>/dev/null | grep -c 'nvidia.com/gpu' || true)"
  if [[ "$gpu_capacity_count" -ge "$EXPECTED_GPU_NODES" ]]; then
    pass "k3s node capacity exposes nvidia.com/gpu"
  else
    fail "k3s reports $gpu_capacity_count nvidia.com/gpu capacity entries; expected at least $EXPECTED_GPU_NODES"
  fi

  if kubectl get pods -A 2>/dev/null | grep -Eiq 'nvidia-device-plugin|device-plugin'; then
    pass "NVIDIA device-plugin pod is visible"
    kubectl get pods -A | grep -Ei 'nvidia-device-plugin|device-plugin'
  else
    warn "NVIDIA device-plugin pod was not found; GPU scheduling may not work"
  fi

  if kubectl get runtimeclass >/tmp/workstation-cfn-runtimeclass.txt 2>&1; then
    pass "RuntimeClass query is available"
    cat /tmp/workstation-cfn-runtimeclass.txt
  else
    warn "RuntimeClass query failed or no RuntimeClass resource is available"
    cat /tmp/workstation-cfn-runtimeclass.txt >&2
  fi
else
  fail "kubectl is missing; install k3s/kubectl first"
fi

containerd_config="/var/lib/rancher/k3s/agent/etc/containerd/config.toml"
if [[ -r "$containerd_config" ]]; then
  if grep -Eiq 'nvidia|containerd.runtimes.nvidia' "$containerd_config"; then
    pass "containerd config references NVIDIA runtime"
  else
    warn "containerd config is readable but NVIDIA runtime was not found"
  fi
elif has_cmd systemctl && systemctl is-active --quiet k3s-agent; then
  warn "containerd config is not readable; rerun with sudo to inspect k3s agent runtime config"
elif has_cmd systemctl && systemctl is-active --quiet k3s; then
  warn "containerd config is not readable; rerun with sudo to inspect k3s server runtime config"
else
  warn "containerd config was not found at $containerd_config"
fi

printf 'GPU runtime preflight completed with %s failure(s), %s warning(s).\n' "$fail_count" "$warn_count"
if [[ "$fail_count" -gt 0 ]]; then
  exit 1
fi
