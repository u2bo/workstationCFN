#!/usr/bin/env bash
set -uo pipefail

EXPECTED_NPU_NODES="${EXPECTED_NPU_NODES:-1}"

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

if has_cmd npu-smi; then
  if npu-smi info >/tmp/workstation-cfn-npu-smi.txt 2>&1; then
    pass "npu-smi info is available"
    cat /tmp/workstation-cfn-npu-smi.txt
    if grep -Eiq 'Ascend|Huawei|NPU' /tmp/workstation-cfn-npu-smi.txt; then
      pass "Huawei Ascend NPU output is visible"
    else
      warn "npu-smi output did not include Ascend/Huawei/NPU keywords"
    fi
  else
    fail "npu-smi info exists but failed"
    cat /tmp/workstation-cfn-npu-smi.txt >&2
  fi
else
  fail "npu-smi is missing; install Huawei Ascend driver/toolkit first"
fi

if has_cmd kubectl; then
  if kubectl get nodes -o wide; then
    pass "kubectl can access k3s nodes"
  else
    fail "kubectl cannot access k3s nodes"
  fi

  describe_output="$(kubectl describe nodes 2>/dev/null || true)"
  printf '%s\n' "$describe_output" >/tmp/workstation-cfn-kubectl-describe-nodes.txt
  npu_capacity_count="$(printf '%s\n' "$describe_output" | grep -Eic 'huawei.com/Ascend910|huawei.com/ascend|npu' || true)"
  if [[ "$npu_capacity_count" -ge "$EXPECTED_NPU_NODES" ]]; then
    pass "k3s node capacity exposes Huawei Ascend/NPU resources"
  else
    fail "k3s reports $npu_capacity_count NPU capacity entries; expected at least $EXPECTED_NPU_NODES"
  fi

  if kubectl get pods -A 2>/dev/null | grep -Eiq 'ascend-device-plugin|device-plugin|npu'; then
    pass "Ascend device-plugin pod is visible"
    kubectl get pods -A | grep -Ei 'ascend-device-plugin|device-plugin|npu'
  else
    warn "Ascend device-plugin pod was not found; NPU scheduling may not work"
  fi
else
  fail "kubectl is missing; install k3s/kubectl first"
fi

printf 'NPU runtime preflight completed with %s failure(s), %s warning(s).\n' "$fail_count" "$warn_count"
if [[ "$fail_count" -gt 0 ]]; then
  exit 1
fi
