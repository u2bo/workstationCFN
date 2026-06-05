#!/usr/bin/env bash
set -euo pipefail

SERVER=""
CONFIG_PATH="${CONFIG_PATH:-/etc/workstation-cfn/agent.json}"
LOG_PATH="${LOG_PATH:-/var/log/workstation-cfn/agent.log}"
INSTALL_DIR="${INSTALL_DIR:-/opt/workstation-cfn}"
REPORT_DIR="${REPORT_DIR:-/var/lib/workstation-cfn/agent-install-evidence}"
UPGRADE_SCRIPT_PATH="${UPGRADE_SCRIPT_PATH:-/opt/workstation-cfn/upgrade-agent.sh}"
UNINSTALL_SCRIPT_PATH="${UNINSTALL_SCRIPT_PATH:-/opt/workstation-cfn/uninstall-agent.sh}"
UPGRADE_STARTED_AT="$(date -Iseconds)"
UPGRADE_START_EPOCH="$(date +%s)"
BINARY_REFRESH_STATUS="not_run"
SCRIPT_REFRESH_STATUS="not_run"
SERVICE_RESTART_STATUS="not_run"
UPGRADE_RESULT="failed"
resolve_script_dir() {
  local source_path="${BASH_SOURCE[0]:-}"
  if [[ -n "$source_path" && "$source_path" != "bash" && "$source_path" != "-" ]]; then
    cd "$(dirname "$source_path")" && pwd
    return 0
  fi
  pwd
}

SCRIPT_DIR="$(resolve_script_dir)"
COMMON_SCRIPT_PATH="${INSTALL_DIR}/lib/agent-script-common.sh"
AGENT_COMMON_SOURCE_PATH=""
REQUESTED_REPORT_DIR="$REPORT_DIR"
TMP_AGENT_PATH=""

usage() {
  echo "Usage: upgrade-agent.sh [--server http://<control-plane>:63382] [--config /path/agent.json] [--log-file /path/agent.log] [--install-dir /path] [--report-dir /path]" >&2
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
  if declare -F json_quote >/dev/null 2>&1 && declare -F extract_server_from_config >/dev/null 2>&1; then
    return 0
  fi
  if helper_path="$(resolve_agent_script_common_path)"; then
    source_agent_script_common "$helper_path"
    return 0
  fi
  load_agent_script_common_from_server
}

download_to_path() {
  local url="$1"
  local destination="$2"
  local mode="$3"
  local tmp_file
  tmp_file="$(mktemp)"
  curl -fsSL "$url" -o "$tmp_file"
  install -m "$mode" "$tmp_file" "$destination"
  rm -f "$tmp_file"
}

refresh_local_maintenance_scripts() {
  install -d "$(dirname "$COMMON_SCRIPT_PATH")"
  download_to_path "$SERVER/lib/agent-script-common.sh" "$COMMON_SCRIPT_PATH" 0755
  download_to_path "$SERVER/upgrade-agent.sh" "$UPGRADE_SCRIPT_PATH" 0755
  download_to_path "$SERVER/uninstall-agent.sh" "$UNINSTALL_SCRIPT_PATH" 0755
  SCRIPT_REFRESH_STATUS="passed"
}

download_agent_binary_to_temp() {
  local tmp_agent
  tmp_agent="$(mktemp)"
  curl -fsSL "$SERVER/agent/workstation-agent-linux-amd64" -o "$tmp_agent"
  chmod 0755 "$tmp_agent"
  TMP_AGENT_PATH="$tmp_agent"
}

replace_running_agent_binary() {
  local tmp_agent="$1"
  systemctl stop workstation-cfn-agent.service
  mv -f "$tmp_agent" "$INSTALL_DIR/workstation-agent"
  TMP_AGENT_PATH=""
  BINARY_REFRESH_STATUS="passed"
  systemctl daemon-reload
  systemctl start workstation-cfn-agent.service
  SERVICE_RESTART_STATUS="passed"
}

prepare_upgrade_report_dir() {
  local requested="$REPORT_DIR"
  local fallback=""
  local marker=""

  if mkdir -p "$requested" 2>/dev/null; then
    marker="$requested/.workstation-cfn-report-test"
    if touch "$marker" 2>/dev/null; then
      rm -f "$marker"
      return 0
    fi
  fi

  fallback="$(mktemp -d "${TMPDIR:-/tmp}/workstation-cfn-agent-upgrade.XXXXXX")"
  REPORT_DIR="$fallback"
}

write_agent_upgrade_report() {
  local result="$1"
  local finished_at
  local finish_epoch
  local elapsed_seconds
  finished_at="$(date -Iseconds)"
  finish_epoch="$(date +%s)"
  elapsed_seconds=$((finish_epoch - UPGRADE_START_EPOCH))
  prepare_upgrade_report_dir
  systemctl status workstation-cfn-agent.service --no-pager >"$REPORT_DIR/workstation-cfn-agent.status.txt" 2>&1 || true
  journalctl -u workstation-cfn-agent.service -n 200 --no-pager >"$REPORT_DIR/workstation-cfn-agent.journal.txt" 2>&1 || true
  tail -n 200 "$LOG_PATH" >"$REPORT_DIR/workstation-cfn-agent.log.tail.txt" 2>&1 || true
  cat >"$REPORT_DIR/agent-upgrade-report.md" <<EOF
# WorkstationCFN Agent Upgrade Report

Started at: $UPGRADE_STARTED_AT
Finished at: $finished_at
Elapsed seconds: $elapsed_seconds
Result: $result

## Inputs

- Server: $SERVER
- Config path: $CONFIG_PATH
- Install dir: $INSTALL_DIR
- Log path: $LOG_PATH
- Report dir: $REPORT_DIR
- Upgrade script: $UPGRADE_SCRIPT_PATH
- Uninstall script: $UNINSTALL_SCRIPT_PATH

## Checks

- Binary refresh: $BINARY_REFRESH_STATUS
- Maintenance script refresh: $SCRIPT_REFRESH_STATUS
- Service restart: $SERVICE_RESTART_STATUS

## Evidence files

- agent-upgrade-report.md
- agent-upgrade-report.json
- workstation-cfn-agent.status.txt
- workstation-cfn-agent.journal.txt
- workstation-cfn-agent.log.tail.txt
EOF
  cat >"$REPORT_DIR/agent-upgrade-report.json" <<EOF
{
  "action": "upgrade",
  "result": $(json_quote "$result"),
  "started_at": $(json_quote "$UPGRADE_STARTED_AT"),
  "finished_at": $(json_quote "$finished_at"),
  "elapsed_seconds": $elapsed_seconds,
  "node": {
    "hostname": $(json_quote "$(hostname)")
  },
  "paths": {
    "install_dir": $(json_quote "$INSTALL_DIR"),
    "config_path": $(json_quote "$CONFIG_PATH"),
    "log_path": $(json_quote "$LOG_PATH"),
    "report_dir": $(json_quote "$REPORT_DIR"),
    "upgrade_script": $(json_quote "$UPGRADE_SCRIPT_PATH"),
    "uninstall_script": $(json_quote "$UNINSTALL_SCRIPT_PATH")
  },
  "control_plane": {
    "server": $(json_quote "$SERVER")
  },
  "checks": {
    "binary_refresh": $(json_quote "$BINARY_REFRESH_STATUS"),
    "maintenance_script_refresh": $(json_quote "$SCRIPT_REFRESH_STATUS"),
    "service_restart": $(json_quote "$SERVICE_RESTART_STATUS")
  }
}
EOF
}

on_exit() {
  local exit_code=$?
  if [[ -n "$TMP_AGENT_PATH" && -f "$TMP_AGENT_PATH" ]]; then
    rm -f "$TMP_AGENT_PATH"
  fi
  if [[ "$UPGRADE_RESULT" != "passed" ]]; then
    write_agent_upgrade_report "failed"
  fi
  exit "$exit_code"
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --server)
      SERVER="$2"
      shift 2
      ;;
    --config)
      CONFIG_PATH="$2"
      shift 2
      ;;
    --log-file)
      LOG_PATH="$2"
      shift 2
      ;;
    --install-dir)
      INSTALL_DIR="$2"
      COMMON_SCRIPT_PATH="${INSTALL_DIR}/lib/agent-script-common.sh"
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
  echo "Unable to load lib/agent-script-common.sh from the script directory, $COMMON_SCRIPT_PATH, or $SERVER/lib/agent-script-common.sh" >&2
  exit 1
fi

trap on_exit EXIT

if [[ "$(id -u)" -ne 0 ]]; then
  echo "Please run as root or via sudo." >&2
  exit 1
fi

if [[ ! -f "$CONFIG_PATH" ]]; then
  echo "Existing agent config not found at $CONFIG_PATH" >&2
  exit 1
fi

if [[ -z "$SERVER" ]]; then
  SERVER="$(extract_server_from_config "$CONFIG_PATH")"
fi

if [[ -z "$SERVER" ]]; then
  echo "Unable to determine server from $CONFIG_PATH. Pass --server explicitly." >&2
  exit 1
fi

prepare_upgrade_report_dir
install -d "$INSTALL_DIR" "$REPORT_DIR" "$(dirname "$LOG_PATH")"
download_agent_binary_to_temp
refresh_local_maintenance_scripts
replace_running_agent_binary "$TMP_AGENT_PATH"

UPGRADE_RESULT="passed"
write_agent_upgrade_report "passed"
echo "WorkstationCFN agent upgraded from $SERVER"
echo "Upgrade evidence written to $REPORT_DIR"
