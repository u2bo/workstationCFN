#!/usr/bin/env bash
set -euo pipefail

INSTALL_DIR="${INSTALL_DIR:-/opt/workstation-cfn}"
CONFIG_DIR="${CONFIG_DIR:-/etc/workstation-cfn}"
CONFIG_PATH="${CONFIG_PATH:-${CONFIG_DIR}/agent.json}"
LOG_PATH="${LOG_PATH:-/var/log/workstation-cfn/agent.log}"
LOG_DIR="$(dirname "$LOG_PATH")"
REPORT_DIR="${REPORT_DIR:-/var/lib/workstation-cfn/agent-install-evidence}"
PRESERVE_CONFIG="${PRESERVE_CONFIG:-1}"
REMOVE_K3S_AGENT="${REMOVE_K3S_AGENT:-0}"
FULL_CLEANUP="${FULL_CLEANUP:-0}"
UPGRADE_SCRIPT_PATH="${UPGRADE_SCRIPT_PATH:-/opt/workstation-cfn/upgrade-agent.sh}"
UNINSTALL_SCRIPT_PATH="${UNINSTALL_SCRIPT_PATH:-/opt/workstation-cfn/uninstall-agent.sh}"
COMMON_SCRIPT_PATH="${COMMON_SCRIPT_PATH:-/opt/workstation-cfn/lib/agent-script-common.sh}"
UNINSTALL_STARTED_AT="$(date -Iseconds)"
UNINSTALL_START_EPOCH="$(date +%s)"
SERVICE_STOP_STATUS="not_run"
CONFIG_STATUS="not_run"
K3S_REMOVE_STATUS="skipped"
LOCAL_SCRIPT_STATUS="preserved"
UNINSTALL_RESULT="failed"
resolve_script_dir() {
  local source_path="${BASH_SOURCE[0]:-}"
  if [[ -n "$source_path" && "$source_path" != "bash" && "$source_path" != "-" ]]; then
    cd "$(dirname "$source_path")" && pwd
    return 0
  fi
  pwd
}

SCRIPT_DIR="$(resolve_script_dir)"
AGENT_COMMON_SOURCE_PATH=""

usage() {
  echo "Usage: uninstall-agent.sh [--config /path/agent.json] [--log-file /path/agent.log] [--report-dir /path] [--purge]" >&2
}

resolve_agent_script_common_path() {
  local candidate
  for candidate in \
    "${AGENT_SCRIPT_COMMON:-}" \
    "$SCRIPT_DIR/lib/agent-script-common.sh" \
    "$COMMON_SCRIPT_PATH"; do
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

ensure_agent_script_common_loaded() {
  local helper_path
  if declare -F json_quote >/dev/null 2>&1; then
    return 0
  fi
  if helper_path="$(resolve_agent_script_common_path)"; then
    source_agent_script_common "$helper_path"
    return 0
  fi
  echo "Unable to load lib/agent-script-common.sh from the script directory or $COMMON_SCRIPT_PATH" >&2
  return 1
}

prepare_uninstall_report_dir() {
  local requested="$REPORT_DIR"
  local fallback=""
  local marker=""

  if mkdir -p "$requested" 2>/dev/null; then
    marker="$requested/.workstation-cfn-report-test.$$"
    if : >"$marker" 2>/dev/null; then
      rm -f "$marker"
      return 0
    fi
  fi

  fallback="$(mktemp -d "${TMPDIR:-/tmp}/workstation-cfn-agent-uninstall.XXXXXX")"
  REPORT_DIR="$fallback"
}

write_agent_uninstall_report() {
  local result="$1"
  local finished_at
  local finish_epoch
  local elapsed_seconds

  finished_at="$(date -Iseconds)"
  finish_epoch="$(date +%s)"
  elapsed_seconds=$((finish_epoch - UNINSTALL_START_EPOCH))
  prepare_uninstall_report_dir

  cat >"$REPORT_DIR/agent-uninstall-report.md" <<EOF
# WorkstationCFN Agent Uninstall Report

Started at: $UNINSTALL_STARTED_AT
Finished at: $finished_at
Elapsed seconds: $elapsed_seconds
Result: $result

## Inputs

- Install dir: $INSTALL_DIR
- Config path: $CONFIG_PATH
- Log path: $LOG_PATH
- Report dir: $REPORT_DIR
- Preserve config: $PRESERVE_CONFIG
- Remove k3s agent: $REMOVE_K3S_AGENT
- Full cleanup: $FULL_CLEANUP
- Upgrade script: $UPGRADE_SCRIPT_PATH
- Uninstall script: $UNINSTALL_SCRIPT_PATH

## Checks

- Service stop: $SERVICE_STOP_STATUS
- Config cleanup: $CONFIG_STATUS
- k3s agent removal: $K3S_REMOVE_STATUS
- Local maintenance scripts: $LOCAL_SCRIPT_STATUS

## Evidence files

- agent-uninstall-report.md
- agent-uninstall-report.json
EOF

  cat >"$REPORT_DIR/agent-uninstall-report.json" <<EOF
{
  "action": "uninstall",
  "result": $(json_quote "$result"),
  "started_at": $(json_quote "$UNINSTALL_STARTED_AT"),
  "finished_at": $(json_quote "$finished_at"),
  "elapsed_seconds": $elapsed_seconds,
  "paths": {
    "install_dir": $(json_quote "$INSTALL_DIR"),
    "config_path": $(json_quote "$CONFIG_PATH"),
    "log_path": $(json_quote "$LOG_PATH"),
    "report_dir": $(json_quote "$REPORT_DIR"),
    "upgrade_script": $(json_quote "$UPGRADE_SCRIPT_PATH"),
    "uninstall_script": $(json_quote "$UNINSTALL_SCRIPT_PATH")
  },
  "checks": {
    "service_stop": $(json_quote "$SERVICE_STOP_STATUS"),
    "config_cleanup": $(json_quote "$CONFIG_STATUS"),
    "k3s_agent_removal": $(json_quote "$K3S_REMOVE_STATUS"),
    "local_maintenance_scripts": $(json_quote "$LOCAL_SCRIPT_STATUS")
  }
}
EOF
}

on_exit() {
  local exit_code=$?
  if [[ "$UNINSTALL_RESULT" != "passed" ]]; then
    write_agent_uninstall_report "failed"
  fi
  exit "$exit_code"
}

remove_local_maintenance_scripts() {
  rm -f "$UPGRADE_SCRIPT_PATH" "$UNINSTALL_SCRIPT_PATH" "$COMMON_SCRIPT_PATH"
  rmdir "$(dirname "$COMMON_SCRIPT_PATH")" 2>/dev/null || true
  rmdir "$INSTALL_DIR" 2>/dev/null || true
  LOCAL_SCRIPT_STATUS="removed"
}

while [[ $# -gt 0 ]]; do
  case "$1" in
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
    --report-dir)
      REPORT_DIR="$2"
      shift 2
      ;;
    --purge)
      FULL_CLEANUP="1"
      shift
      ;;
    *)
      echo "Unknown argument: $1" >&2
      usage
      exit 1
      ;;
  esac
done

if ! ensure_agent_script_common_loaded; then
  exit 1
fi

trap on_exit EXIT

if [[ "$(id -u)" -ne 0 ]]; then
  echo "Please run as root or via sudo." >&2
  exit 1
fi

if systemctl list-unit-files workstation-cfn-agent.service >/dev/null 2>&1; then
  systemctl disable --now workstation-cfn-agent.service || true
  SERVICE_STOP_STATUS="passed"
else
  SERVICE_STOP_STATUS="not_found"
fi

rm -f /etc/systemd/system/workstation-cfn-agent.service
systemctl daemon-reload
rm -f "$INSTALL_DIR/workstation-agent"

if [[ "$PRESERVE_CONFIG" == "1" ]]; then
  CONFIG_STATUS="preserved"
else
  rm -rf "$CONFIG_DIR"
  CONFIG_STATUS="removed"
fi

if [[ "$REMOVE_K3S_AGENT" == "1" ]]; then
  if [[ -x /usr/local/bin/k3s-agent-uninstall.sh ]]; then
    /usr/local/bin/k3s-agent-uninstall.sh
    K3S_REMOVE_STATUS="removed"
  else
    K3S_REMOVE_STATUS="not_found"
  fi
fi

if [[ "$FULL_CLEANUP" == "1" ]]; then
  rm -f "$LOG_PATH"
  rmdir "$LOG_DIR" 2>/dev/null || true
  remove_local_maintenance_scripts
fi

UNINSTALL_RESULT="passed"
write_agent_uninstall_report "passed"
echo "WorkstationCFN agent uninstalled. PRESERVE_CONFIG=$PRESERVE_CONFIG FULL_CLEANUP=$FULL_CLEANUP"
