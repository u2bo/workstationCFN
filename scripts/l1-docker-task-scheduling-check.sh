#!/usr/bin/env bash
set -uo pipefail

CONTROL_PLANE_URL="${CONTROL_PLANE_URL:-http://localhost:63382}"
WORKSTATION_TOKEN="${WORKSTATION_TOKEN:-}"
L1_RUN_DIR="${L1_RUN_DIR:-exports/l1-task-scheduling-$(date +%Y%m%d-%H%M%S)}"
L1_DRY_RUN="${L1_DRY_RUN:-0}"
L1_SUBMIT_TASK="${L1_SUBMIT_TASK:-0}"
L1_TASK_TEMPLATE_ID="${L1_TASK_TEMPLATE_ID:-ctpl_ocr_batch}"
L1_TASK_NAME="${L1_TASK_NAME:-l1-docker-scheduling-smoke}"
L1_TASK_DEVICE_TYPE="${L1_TASK_DEVICE_TYPE:-cpu}"
L1_TASK_CPU_CORES="${L1_TASK_CPU_CORES:-1}"
L1_TASK_MEMORY_GB="${L1_TASK_MEMORY_GB:-1}"
L1_K3D_CLUSTER_NAME="${L1_K3D_CLUSTER_NAME:-}"
L1_KUBECONFIG="${L1_KUBECONFIG:-}"

if [[ -n "$L1_KUBECONFIG" ]]; then
  export KUBECONFIG="$L1_KUBECONFIG"
fi

mkdir -p "$L1_RUN_DIR"

REPORT_FILE="$L1_RUN_DIR/l1-task-scheduling-report.md"
TASK_PAYLOAD_FILE="$L1_RUN_DIR/compute-task-payload.json"
TASK_ID_FILE="$L1_RUN_DIR/created-task-id.txt"

pass_count=0
fail_count=0
skip_count=0
warn_count=0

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

record_warn() {
  warn_count=$((warn_count + 1))
  printf '[WARN] %s\n' "$1" >&2
}

write_command_line() {
  printf '$'
  printf ' %q' "$@"
  printf '\n\n'
}

capture() {
  local name="$1"
  shift
  local output="$L1_RUN_DIR/$name"
  if [[ "$L1_DRY_RUN" = "1" ]]; then
    write_command_line "$@" >"$output"
    record_skip "$name dry-run"
    return 0
  fi
  {
    write_command_line "$@"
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

capture_optional() {
  local name="$1"
  shift
  local cmd="$1"
  if [[ "$L1_DRY_RUN" = "1" ]]; then
    capture "$name" "$@"
    return 0
  fi
  if command -v "$cmd" >/dev/null 2>&1; then
    capture "$name" "$@"
  else
    printf 'missing command: %s\n' "$cmd" >"$L1_RUN_DIR/$name"
    record_fail "$name skipped; missing command: $cmd"
  fi
}

auth_args() {
  if [[ -n "$WORKSTATION_TOKEN" ]]; then
    printf '%s\n' -H "Authorization: Bearer $WORKSTATION_TOKEN"
  fi
}

capture_api_get() {
  local name="$1"
  local path="$2"
  if [[ -z "$WORKSTATION_TOKEN" ]]; then
    printf 'WORKSTATION_TOKEN is empty; authenticated API check skipped: %s\n' "$path" >"$L1_RUN_DIR/$name"
    record_skip "$name requires WORKSTATION_TOKEN"
    return 0
  fi
  capture "$name" curl -fsS -H "Authorization: Bearer $WORKSTATION_TOKEN" "$CONTROL_PLANE_URL$path"
}

capture_api_post_json() {
  local name="$1"
  local path="$2"
  local body_file="$3"
  if [[ -z "$WORKSTATION_TOKEN" ]]; then
    printf 'WORKSTATION_TOKEN is empty; authenticated API check skipped: %s\n' "$path" >"$L1_RUN_DIR/$name"
    record_skip "$name requires WORKSTATION_TOKEN"
    return 0
  fi
  capture "$name" curl -fsS -H "Authorization: Bearer $WORKSTATION_TOKEN" -H "Content-Type: application/json" -d "@$body_file" "$CONTROL_PLANE_URL$path"
}

check_dependencies() {
  if [[ "$L1_DRY_RUN" = "1" ]]; then
    {
      printf '$ command -v docker\n'
      printf '$ command -v k3d\n'
      printf '$ command -v kubectl\n'
      printf '$ command -v curl\n'
    } >"$L1_RUN_DIR/dependency-checks.txt"
    record_skip "dependency checks dry-run"
    return 0
  fi

  {
    printf '$ command -v docker\n'
    command -v docker
    printf '\n$ command -v k3d\n'
    command -v k3d
    printf '\n$ command -v kubectl\n'
    command -v kubectl
    printf '\n$ command -v curl\n'
    command -v curl
  } >"$L1_RUN_DIR/dependency-checks.txt" 2>&1
  local code=$?
  if [[ "$code" -eq 0 ]]; then
    record_pass "dependency-checks.txt"
  else
    record_fail "dependency-checks.txt exited with $code; install Docker, k3d, kubectl and curl for full L1 validation"
  fi
}

write_task_payload() {
  cat >"$TASK_PAYLOAD_FILE" <<EOF
{
  "name": "$L1_TASK_NAME",
  "template_id": "$L1_TASK_TEMPLATE_ID",
  "scheduling_mode": "auto",
  "priority": 50,
  "parameters": {
    "input_source": "/tmp/workstation-cfn/l1-input",
    "output_dir": "/tmp/workstation-cfn/l1-output",
    "language": "zh,en"
  },
  "resource_request": {
    "device_type": "$L1_TASK_DEVICE_TYPE",
    "gpu_count": 0,
    "cpu_cores": $L1_TASK_CPU_CORES,
    "memory_gb": $L1_TASK_MEMORY_GB
  }
}
EOF
}

extract_task_id() {
  local response_file="$1"
  if [[ ! -s "$response_file" ]]; then
    return 0
  fi
  node -e "const fs=require('fs'); const raw=fs.readFileSync(process.argv[1],'utf8'); const j=JSON.parse(raw); const id=j.id || (j.data && j.data.id) || ''; if (id) console.log(id);" "$response_file" 2>/dev/null || true
}

run_control_plane_checks() {
  capture_optional "healthz.json" curl -fsS "$CONTROL_PLANE_URL/healthz"
}

run_k3d_checks() {
  capture_optional "docker-version.txt" docker version
  capture_optional "k3d-clusters.txt" k3d cluster list
  if [[ -n "$L1_K3D_CLUSTER_NAME" ]]; then
    capture_optional "k3d-kubeconfig.txt" k3d kubeconfig get "$L1_K3D_CLUSTER_NAME"
  fi
  capture_optional "kubectl-nodes-wide.txt" kubectl get nodes -o wide
  capture_optional "kubectl-pods-all-wide.txt" kubectl get pods -A -o wide
  capture_optional "kubectl-events-all.txt" kubectl get events -A --sort-by=.lastTimestamp
}

run_compute_task_api_checks() {
  write_task_payload
  capture_api_get "api-compute-task-templates.json" "/api/v1/compute-task-templates"
  capture_api_get "api-compute-tasks-overview.json" "/api/v1/compute-tasks/overview"
  capture_api_get "api-compute-tasks-before.json" "/api/v1/compute-tasks"
  capture_api_get "api-compute-reservations-before.json" "/api/v1/compute-reservations"
  capture_api_post_json "api-compute-task-validate.json" "/api/v1/compute-tasks/validate" "$TASK_PAYLOAD_FILE"

  if [[ "$L1_SUBMIT_TASK" != "1" ]]; then
    printf 'L1_SUBMIT_TASK is not 1; task creation skipped.\n' >"$L1_RUN_DIR/api-compute-task-create.json"
    record_skip "api-compute-task-create.json disabled by L1_SUBMIT_TASK=$L1_SUBMIT_TASK"
    return 0
  fi

  capture_api_post_json "api-compute-task-create.json" "/api/v1/compute-tasks" "$TASK_PAYLOAD_FILE"
  local task_id
  task_id="$(extract_task_id "$L1_RUN_DIR/api-compute-task-create.json")"
  printf '%s\n' "$task_id" >"$TASK_ID_FILE"
  if [[ -z "$task_id" ]]; then
    record_warn "created task id was not found; detail/log checks skipped"
    return 0
  fi
  capture_api_get "api-compute-task-detail.json" "/api/v1/compute-tasks/$task_id"
  capture_api_get "api-compute-task-logs.json" "/api/v1/compute-tasks/$task_id/logs?tail=200"
  capture_api_get "api-compute-reservations-after.json" "/api/v1/compute-reservations"
  capture_api_get "api-compute-tasks-after.json" "/api/v1/compute-tasks"
}

write_report() {
  cat >"$REPORT_FILE" <<EOF
# WorkstationCFN L1 模拟验收报告

生成时间：$(date -Iseconds)

## 验收定位

这是 **L1 模拟验收**，用于本机 Docker/k3d 环境下验证任务调度核心链路。

- 不替代真实 Linux worker 验收。
- 不验证真实 GPU/NPU。
- 不证明多物理节点网络、驱动、device plugin、存储挂载或离线交付能力。

## 输入

- 控制台地址：$CONTROL_PLANE_URL
- 输出目录：$L1_RUN_DIR
- dry-run：$L1_DRY_RUN
- 提交真实任务：$L1_SUBMIT_TASK
- 任务模板：$L1_TASK_TEMPLATE_ID
- 任务名称：$L1_TASK_NAME
- 设备类型：$L1_TASK_DEVICE_TYPE
- k3d 集群名：${L1_K3D_CLUSTER_NAME:-未指定}
- kubeconfig：${KUBECONFIG:-未指定}
- WORKSTATION_TOKEN：$(if [[ -n "$WORKSTATION_TOKEN" ]]; then printf '已提供'; else printf '未提供'; fi)

## 检查摘要

- 通过项：$pass_count
- 失败项：$fail_count
- 跳过项：$skip_count
- 警告项：$warn_count

## 关键证据

- dependency-checks.txt
- healthz.json
- docker-version.txt
- k3d-clusters.txt
- kubectl-nodes-wide.txt
- kubectl-pods-all-wide.txt
- kubectl-events-all.txt
- compute-task-payload.json
- api-compute-task-templates.json
- api-compute-tasks-overview.json
- api-compute-task-validate.json
- api-compute-task-create.json
- api-compute-task-detail.json
- api-compute-task-logs.json
- api-compute-reservations-before.json
- api-compute-reservations-after.json

## 判定建议

- L1 Go：依赖检查、控制台健康、k3d/kubectl、任务模板、调度预检均通过；如果 `L1_SUBMIT_TASK=1`，任务创建后能看到详情、日志接口和 reservation 快照。
- L1 No-Go：控制台不可访问、k3d/kubectl 不可用、调度预检接口失败、创建任务后无法读取任务详情。

EOF
}

check_dependencies
run_control_plane_checks
run_k3d_checks
run_compute_task_api_checks
write_report

printf 'L1 task scheduling report written to %s\n' "$REPORT_FILE"

if [[ "$fail_count" -gt 0 ]]; then
  exit 1
fi
