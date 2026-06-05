#!/usr/bin/env bash
set -euo pipefail

SERVER=""
NODE_TYPE="gpu"
CONFIG_PATH="${CONFIG_PATH:-/etc/workstation-cfn/agent.json}"
LOG_PATH="${LOG_PATH:-/var/log/workstation-cfn/agent.log}"
INSTALL_DIR="${INSTALL_DIR:-/opt/workstation-cfn}"
REPORT_DIR="${REPORT_DIR:-/var/lib/workstation-cfn/agent-install-evidence}"
CONFIG_DIR="$(dirname "$CONFIG_PATH")"
LOG_DIR="$(dirname "$LOG_PATH")"
PREFLIGHT_STARTED_AT="$(date -Iseconds)"
PREFLIGHT_START_EPOCH="$(date +%s)"
RESULT="passed"
resolve_script_dir() {
  local source_path="${BASH_SOURCE[0]:-}"
  if [[ -n "$source_path" && "$source_path" != "bash" && "$source_path" != "-" ]]; then
    cd "$(dirname "$source_path")" && pwd
    return 0
  fi
  pwd
}

SCRIPT_DIR="$(resolve_script_dir)"
REQUESTED_REPORT_DIR="$REPORT_DIR"
AGENT_COMMON_SOURCE_PATH=""

ROOT_STATUS="failed"
ROOT_MESSAGE="Not checked"
SYSTEMCTL_STATUS="failed"
SYSTEMCTL_MESSAGE="Not checked"
SYSTEMD_STATUS="failed"
SYSTEMD_MESSAGE="Not checked"
CURL_STATUS="failed"
CURL_MESSAGE="Not checked"
INSTALL_DIR_STATUS="failed"
INSTALL_DIR_MESSAGE="Not checked"
CONFIG_DIR_STATUS="failed"
CONFIG_DIR_MESSAGE="Not checked"
LOG_DIR_STATUS="failed"
LOG_DIR_MESSAGE="Not checked"
REPORT_DIR_STATUS="failed"
REPORT_DIR_MESSAGE="Not checked"
HEALTHZ_STATUS="failed"
HEALTHZ_MESSAGE="Not checked"
NODE_TYPE_STATUS="failed"
NODE_TYPE_MESSAGE="Not checked"

usage() {
  echo "Usage: preflight-agent.sh --server http://<control-plane>:63382 [--node-type gpu|npu|cpu] [--config /path/agent.json] [--log-file /path/agent.log] [--install-dir /path] [--report-dir /path]" >&2
}

resolve_agent_script_common_path() {
  local candidate
  for candidate in \
    "${AGENT_SCRIPT_COMMON:-}" \
    "$SCRIPT_DIR/lib/agent-script-common.sh" \
    "/opt/workstation-cfn/lib/agent-script-common.sh"; do
    if [[ -n "$candidate" && -f "$candidate" ]]; then
      printf '%s\n' "$candidate"
      return 0
    fi
  done
  return 1
}

source_agent_script_common() {
  local helper_path="$1"
  . "$helper_path"
  AGENT_COMMON_SOURCE_PATH="$helper_path"
}

load_agent_script_common_from_server() {
  local tmp_helper
  if [[ -z "$SERVER" ]]; then
    return 1
  fi
  tmp_helper="$(mktemp)"
  curl -fsSL "$SERVER/lib/agent-script-common.sh" -o "$tmp_helper"
  source_agent_script_common "$tmp_helper"
}

ensure_agent_script_common_loaded() {
  local helper_path
  if declare -F json_quote >/dev/null 2>&1; then
    return 0
  fi
  if helper_path="$(resolve_agent_script_common_path)"; then
    source_agent_script_common "$helper_path"
    return 0
  fi
  load_agent_script_common_from_server
}

mark_failed() {
  RESULT="failed"
}

prepare_report_dir() {
  local requested="$REPORT_DIR"
  local fallback=""
  local marker=""

  if install -d "$requested" 2>/dev/null; then
    marker="$requested/.workstation-cfn-report-test.$$"
    if : >"$marker" 2>/dev/null; then
      rm -f "$marker"
      REPORT_DIR_STATUS="passed"
      REPORT_DIR_MESSAGE="report_dir is writable"
      return 0
    fi
  fi

  fallback="$(mktemp -d "${TMPDIR:-/tmp}/workstation-cfn-agent-preflight.XXXXXX")"
  REPORT_DIR="$fallback"
  REPORT_DIR_STATUS="failed"
  REPORT_DIR_MESSAGE="Requested report_dir $requested could not be created or written; using fallback $fallback"
  mark_failed
}

check_writable_dir() {
  local path="$1"
  local name="$2"
  local status_var="$3"
  local message_var="$4"
  local marker

  if install -d "$path" 2>/dev/null; then
    marker="$path/.workstation-cfn-write-test.$$"
    if : >"$marker" 2>/dev/null; then
      rm -f "$marker"
      printf -v "$status_var" '%s' "passed"
      printf -v "$message_var" '%s' "$name is writable"
      return 0
    fi
  else
    printf -v "$status_var" '%s' "failed"
    printf -v "$message_var" '%s' "$name could not be created"
    return 1
  fi

  printf -v "$status_var" '%s' "failed"
  printf -v "$message_var" '%s' "$name is not writable"
  return 1
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --server)
      SERVER="$2"
      shift 2
      ;;
    --node-type)
      NODE_TYPE="$2"
      shift 2
      ;;
    --config)
      CONFIG_PATH="$2"
      CONFIG_DIR="$(dirname "$CONFIG_PATH")"
      shift 2
      ;;
    --log-file)
      LOG_PATH="$2"
      LOG_DIR="$(dirname "$LOG_PATH")"
      shift 2
      ;;
    --install-dir)
      INSTALL_DIR="$2"
      shift 2
      ;;
    --report-dir)
      REPORT_DIR="$2"
      REQUESTED_REPORT_DIR="$REPORT_DIR"
      shift 2
      ;;
    *)
      echo "Unknown argument: $1" >&2
      usage
      exit 1
      ;;
  esac
done

if ! ensure_agent_script_common_loaded; then
  echo "Unable to load lib/agent-script-common.sh locally or from $SERVER/lib/agent-script-common.sh" >&2
  exit 1
fi

prepare_report_dir

case "$NODE_TYPE" in
  gpu|npu|cpu)
    NODE_TYPE_STATUS="passed"
    NODE_TYPE_MESSAGE="Node type $NODE_TYPE is supported"
    ;;
  *)
    NODE_TYPE_STATUS="failed"
    NODE_TYPE_MESSAGE="Invalid --node-type: $NODE_TYPE. Expected gpu|npu|cpu."
    mark_failed
    ;;
esac

if [[ "$(id -u)" -eq 0 ]]; then
  ROOT_STATUS="passed"
  ROOT_MESSAGE="Running as root"
else
  ROOT_STATUS="failed"
  ROOT_MESSAGE="Run as root or via sudo"
  mark_failed
fi

if command -v systemctl >/dev/null 2>&1; then
  SYSTEMCTL_STATUS="passed"
  SYSTEMCTL_MESSAGE="systemctl is available"
else
  SYSTEMCTL_STATUS="failed"
  SYSTEMCTL_MESSAGE="systemctl is required"
  mark_failed
fi

if [[ "$(ps -p 1 -o comm= 2>/dev/null)" == "systemd" ]]; then
  SYSTEMD_STATUS="passed"
  SYSTEMD_MESSAGE="PID 1 is systemd"
else
  SYSTEMD_STATUS="failed"
  SYSTEMD_MESSAGE="systemd is not the active init system"
  mark_failed
fi

if command -v curl >/dev/null 2>&1; then
  CURL_STATUS="passed"
  CURL_MESSAGE="curl is available"
else
  CURL_STATUS="failed"
  CURL_MESSAGE="curl is required"
  mark_failed
fi

check_writable_dir "$INSTALL_DIR" "install_dir" INSTALL_DIR_STATUS INSTALL_DIR_MESSAGE || mark_failed
check_writable_dir "$CONFIG_DIR" "config_dir" CONFIG_DIR_STATUS CONFIG_DIR_MESSAGE || mark_failed
check_writable_dir "$LOG_DIR" "log_dir" LOG_DIR_STATUS LOG_DIR_MESSAGE || mark_failed

if [[ -z "$SERVER" ]]; then
  HEALTHZ_STATUS="failed"
  HEALTHZ_MESSAGE="Missing --server for control-plane /healthz check"
  mark_failed
elif [[ "$CURL_STATUS" == "passed" ]]; then
  if curl -fsS "$SERVER/healthz" >"$REPORT_DIR/control-plane-healthz.json" 2>"$REPORT_DIR/control-plane-healthz.err"; then
    HEALTHZ_STATUS="passed"
    HEALTHZ_MESSAGE="Control-plane /healthz responded"
  else
    HEALTHZ_STATUS="failed"
    HEALTHZ_MESSAGE="Control-plane /healthz did not respond successfully"
    mark_failed
  fi
fi

PREFLIGHT_FINISHED_AT="$(date -Iseconds)"
PREFLIGHT_FINISH_EPOCH="$(date +%s)"
PREFLIGHT_ELAPSED_SECONDS=$((PREFLIGHT_FINISH_EPOCH - PREFLIGHT_START_EPOCH))

cat >"$REPORT_DIR/agent-preflight-report.md" <<EOF
# WorkstationCFN Agent Preflight Report

Started at: $PREFLIGHT_STARTED_AT
Finished at: $PREFLIGHT_FINISHED_AT
Elapsed seconds: $PREFLIGHT_ELAPSED_SECONDS
Result: $RESULT

## Inputs

- Server: $SERVER
- Node type: $NODE_TYPE
- Install dir: $INSTALL_DIR
- Config path: $CONFIG_PATH
- Log path: $LOG_PATH
- Requested report dir: $REQUESTED_REPORT_DIR
- Report dir: $REPORT_DIR

## Checks

| Check | Status | Message |
| --- | --- | --- |
| node_type | $NODE_TYPE_STATUS | $NODE_TYPE_MESSAGE |
| root | $ROOT_STATUS | $ROOT_MESSAGE |
| systemctl | $SYSTEMCTL_STATUS | $SYSTEMCTL_MESSAGE |
| systemd | $SYSTEMD_STATUS | $SYSTEMD_MESSAGE |
| curl | $CURL_STATUS | $CURL_MESSAGE |
| install_dir | $INSTALL_DIR_STATUS | $INSTALL_DIR_MESSAGE |
| config_dir | $CONFIG_DIR_STATUS | $CONFIG_DIR_MESSAGE |
| log_dir | $LOG_DIR_STATUS | $LOG_DIR_MESSAGE |
| report_dir | $REPORT_DIR_STATUS | $REPORT_DIR_MESSAGE |
| control_plane_healthz | $HEALTHZ_STATUS | $HEALTHZ_MESSAGE |

## Evidence files

- agent-preflight-report.md
- agent-preflight-report.json
- control-plane-healthz.json
EOF

cat >"$REPORT_DIR/agent-preflight-report.json" <<EOF
{
  "action": "preflight",
  "result": $(json_quote "$RESULT"),
  "started_at": $(json_quote "$PREFLIGHT_STARTED_AT"),
  "finished_at": $(json_quote "$PREFLIGHT_FINISHED_AT"),
  "elapsed_seconds": $PREFLIGHT_ELAPSED_SECONDS,
  "node": {
    "hostname": $(json_quote "$(hostname)"),
    "node_type": $(json_quote "$NODE_TYPE")
  },
  "paths": {
    "install_dir": $(json_quote "$INSTALL_DIR"),
    "config_path": $(json_quote "$CONFIG_PATH"),
    "log_path": $(json_quote "$LOG_PATH"),
    "report_dir": $(json_quote "$REPORT_DIR"),
    "requested_report_dir": $(json_quote "$REQUESTED_REPORT_DIR")
  },
  "control_plane": {
    "server": $(json_quote "$SERVER"),
    "healthz_status": $(json_quote "$HEALTHZ_STATUS")
  },
  "checks": {
    "node_type": { "status": $(json_quote "$NODE_TYPE_STATUS"), "message": $(json_quote "$NODE_TYPE_MESSAGE") },
    "root": { "status": $(json_quote "$ROOT_STATUS"), "message": $(json_quote "$ROOT_MESSAGE") },
    "systemctl": { "status": $(json_quote "$SYSTEMCTL_STATUS"), "message": $(json_quote "$SYSTEMCTL_MESSAGE") },
    "systemd": { "status": $(json_quote "$SYSTEMD_STATUS"), "message": $(json_quote "$SYSTEMD_MESSAGE") },
    "curl": { "status": $(json_quote "$CURL_STATUS"), "message": $(json_quote "$CURL_MESSAGE") },
    "install_dir": { "status": $(json_quote "$INSTALL_DIR_STATUS"), "message": $(json_quote "$INSTALL_DIR_MESSAGE") },
    "config_dir": { "status": $(json_quote "$CONFIG_DIR_STATUS"), "message": $(json_quote "$CONFIG_DIR_MESSAGE") },
    "log_dir": { "status": $(json_quote "$LOG_DIR_STATUS"), "message": $(json_quote "$LOG_DIR_MESSAGE") },
    "report_dir": { "status": $(json_quote "$REPORT_DIR_STATUS"), "message": $(json_quote "$REPORT_DIR_MESSAGE") },
    "control_plane_healthz": { "status": $(json_quote "$HEALTHZ_STATUS"), "message": $(json_quote "$HEALTHZ_MESSAGE") }
  }
}
EOF

echo "Agent preflight report written to $REPORT_DIR"

if [[ "$RESULT" != "passed" ]]; then
  exit 1
fi
