#!/usr/bin/env bash
set -euo pipefail

SERVER=""
TOKEN=""
NODE_TYPE="gpu"
K3S_SERVER=""
K3S_TOKEN=""
SKIP_K3S="0"
UPGRADE_ONLY="0"
CONFIG_PATH="${CONFIG_PATH:-/etc/workstation-cfn/agent.json}"
LOG_PATH="${LOG_PATH:-/var/log/workstation-cfn/agent.log}"
K3S_VERSION="${K3S_VERSION:-v1.35.5+k3s1}"
INSTALL_DIR="${INSTALL_DIR:-/opt/workstation-cfn}"
INSTALL_LOG_DIR="${INSTALL_LOG_DIR:-/var/lib/workstation-cfn/agent-install-evidence}"
UPGRADE_SCRIPT_PATH="${UPGRADE_SCRIPT_PATH:-/opt/workstation-cfn/upgrade-agent.sh}"
UNINSTALL_SCRIPT_PATH="${UNINSTALL_SCRIPT_PATH:-/opt/workstation-cfn/uninstall-agent.sh}"
CONFIG_DIR="$(dirname "$CONFIG_PATH")"
LOG_DIR="$(dirname "$LOG_PATH")"
INSTALL_STARTED_AT="$(date -Iseconds)"
INSTALL_START_EPOCH="$(date +%s)"
REGISTRATION_STATUS="not_run"
K3S_JOIN_STATUS="skipped"
PREFLIGHT_STATUS="not_run"
MAINTENANCE_STATUS="not_run"
INSTALL_RESULT="failed"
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
REQUESTED_INSTALL_LOG_DIR="$INSTALL_LOG_DIR"
K3S_ASSET_URL=""
K3S_AIRGAP_URL=""

prepare_install_report_dir() {
  local requested="$INSTALL_LOG_DIR"
  local fallback=""
  local marker=""

  if mkdir -p "$requested" 2>/dev/null; then
    marker="$requested/.workstation-cfn-report-test"
    if touch "$marker" 2>/dev/null; then
      rm -f "$marker"
      return 0
    fi
  fi

  fallback="$(mktemp -d "${TMPDIR:-/tmp}/workstation-cfn-agent-install.XXXXXX")"
  INSTALL_LOG_DIR="$fallback"
}

write_agent_install_report() {
  local result="$1"
  local finished_at
  local finish_epoch
  local elapsed_seconds
  local node_name
  local markdown_report_path
  local json_report_path
  finished_at="$(date -Iseconds)"
  finish_epoch="$(date +%s)"
  elapsed_seconds=$((finish_epoch - INSTALL_START_EPOCH))
  node_name="$(hostname)"
  prepare_install_report_dir
  systemctl status workstation-cfn-agent.service --no-pager >"$INSTALL_LOG_DIR/workstation-cfn-agent.status.txt" 2>&1 || true
  journalctl -u workstation-cfn-agent.service -n 200 --no-pager >"$INSTALL_LOG_DIR/workstation-cfn-agent.journal.txt" 2>&1 || true
  tail -n 200 "$LOG_PATH" >"$INSTALL_LOG_DIR/workstation-cfn-agent.log.tail.txt" 2>&1 || true
  markdown_report_path="$INSTALL_LOG_DIR/agent-install-report.md"
  json_report_path="$INSTALL_LOG_DIR/agent-install-report.json"
  cat >"$markdown_report_path" <<EOF
# WorkstationCFN Agent Install Report

Started at: $INSTALL_STARTED_AT
Finished at: $finished_at
Elapsed seconds: $elapsed_seconds
Result: $result

## Node

Node name: $node_name
Node type: $NODE_TYPE
Server: $SERVER
Config path: $CONFIG_PATH
Log path: $LOG_PATH
Install dir: $INSTALL_DIR
Report dir: $INSTALL_LOG_DIR
Upgrade script: $UPGRADE_SCRIPT_PATH
Uninstall script: $UNINSTALL_SCRIPT_PATH
Daemon manager: systemd

## Checks

Preflight: $PREFLIGHT_STATUS
Agent registration: $REGISTRATION_STATUS
k3s worker join: $K3S_JOIN_STATUS
Maintenance scripts: $MAINTENANCE_STATUS

## Evidence files

- agent-install-report.md
- agent-install-report.json
- workstation-cfn-agent.status.txt
- workstation-cfn-agent.journal.txt
- workstation-cfn-agent.log.tail.txt
EOF
  cat >"$json_report_path" <<EOF
{
  "action": "install",
  "result": $(json_quote "$result"),
  "started_at": $(json_quote "$INSTALL_STARTED_AT"),
  "finished_at": $(json_quote "$finished_at"),
  "elapsed_seconds": $elapsed_seconds,
  "node": {
    "hostname": $(json_quote "$node_name"),
    "node_type": $(json_quote "$NODE_TYPE")
  },
  "paths": {
    "install_dir": $(json_quote "$INSTALL_DIR"),
    "config_path": $(json_quote "$CONFIG_PATH"),
    "log_path": $(json_quote "$LOG_PATH"),
    "report_dir": $(json_quote "$INSTALL_LOG_DIR"),
    "upgrade_script": $(json_quote "$UPGRADE_SCRIPT_PATH"),
    "uninstall_script": $(json_quote "$UNINSTALL_SCRIPT_PATH")
  },
  "control_plane": {
    "server": $(json_quote "$SERVER")
  },
  "checks": {
    "preflight": $(json_quote "$PREFLIGHT_STATUS"),
    "registration": $(json_quote "$REGISTRATION_STATUS"),
    "k3s_join": $(json_quote "$K3S_JOIN_STATUS"),
    "maintenance_scripts": $(json_quote "$MAINTENANCE_STATUS")
  }
}
EOF
}

upload_install_report() {
  local phase="$1"
  local status="$2"
  local summary="$3"
  local remediation="${4:-}"
  local node_name
  local payload
  if [[ -z "$SERVER" || -z "$TOKEN" ]]; then
    return 0
  fi
  if ! declare -F json_quote >/dev/null 2>&1; then
    return 0
  fi
  node_name="$(hostname 2>/dev/null || true)"
  payload="$(cat <<EOF
{
  "registration_token": $(json_quote "$TOKEN"),
  "hostname": $(json_quote "$node_name"),
  "os_type": "linux",
  "node_type": $(json_quote "$NODE_TYPE"),
  "phase": $(json_quote "$phase"),
  "status": $(json_quote "$status"),
  "summary": $(json_quote "$summary"),
  "checks": [
    {"key": "preflight", "status": $(json_quote "$PREFLIGHT_STATUS"), "message": "preflight status"},
    {"key": "registration", "status": $(json_quote "$REGISTRATION_STATUS"), "message": "agent registration status"},
    {"key": "k3s_join", "status": $(json_quote "$K3S_JOIN_STATUS"), "message": "k3s worker join status"},
    {"key": "maintenance_scripts", "status": $(json_quote "$MAINTENANCE_STATUS"), "message": "maintenance scripts status"}
  ],
  "remediation": $(json_quote "$remediation")
}
EOF
)"
  curl -fsSL \
    -H "Content-Type: application/json" \
    -X POST \
    -d "$payload" \
    "$SERVER/api/agent/v1/install-reports" >/dev/null 2>&1 || true
}

on_exit() {
  local exit_code=$?
  if [[ "$INSTALL_RESULT" != "passed" ]]; then
    write_agent_install_report "failed"
    upload_install_report "install" "failed" "WorkstationCFN agent install failed" "Review local install evidence and rerun the install command after fixing failed checks."
  fi
  exit "$exit_code"
}

usage() {
  echo "Usage: install-agent.sh --server http://<control-plane>:63382 --token <join-token> [--node-type gpu|npu|cpu] [--skip-k3s] [--upgrade] [--config /path/agent.json] [--log-file /path/agent.log]" >&2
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
  local tmp_file
  tmp_file="$(mktemp)"
  curl -fsSL "$url" -o "$tmp_file"
  install -m 0755 "$tmp_file" "$destination"
  rm -f "$tmp_file"
}

run_preflight() {
  local preflight_script
  preflight_script="$(mktemp)"
  curl -fsSL "$SERVER/preflight-agent.sh" -o "$preflight_script"
  chmod +x "$preflight_script"
  if [[ -n "$AGENT_COMMON_SOURCE_PATH" && -f "$AGENT_COMMON_SOURCE_PATH" ]]; then
    if AGENT_SCRIPT_COMMON="$AGENT_COMMON_SOURCE_PATH" bash "$preflight_script" \
      --server "$SERVER" \
      --node-type "$NODE_TYPE" \
      --config "$CONFIG_PATH" \
      --log-file "$LOG_PATH" \
      --install-dir "$INSTALL_DIR" \
      --report-dir "$INSTALL_LOG_DIR"; then
      PREFLIGHT_STATUS="passed"
    else
      PREFLIGHT_STATUS="failed"
      rm -f "$preflight_script"
      return 1
    fi
  elif bash "$preflight_script" \
    --server "$SERVER" \
    --node-type "$NODE_TYPE" \
    --config "$CONFIG_PATH" \
    --log-file "$LOG_PATH" \
    --install-dir "$INSTALL_DIR" \
    --report-dir "$INSTALL_LOG_DIR"; then
    PREFLIGHT_STATUS="passed"
  else
    PREFLIGHT_STATUS="failed"
    rm -f "$preflight_script"
    return 1
  fi
  rm -f "$preflight_script"
}

refresh_maintenance_scripts() {
  install -d "$(dirname "$COMMON_SCRIPT_PATH")"
  download_to_path "$SERVER/lib/agent-script-common.sh" "$COMMON_SCRIPT_PATH"
  download_to_path "$SERVER/upgrade-agent.sh" "$UPGRADE_SCRIPT_PATH"
  download_to_path "$SERVER/uninstall-agent.sh" "$UNINSTALL_SCRIPT_PATH"
  MAINTENANCE_STATUS="passed"
}

k3s_version_matches() {
  command -v k3s >/dev/null 2>&1 && k3s --version 2>/dev/null | grep -F "$K3S_VERSION" >/dev/null 2>&1
}

download_optional_to_path() {
  local url="$1"
  local destination="$2"
  local tmp_file
  local tmp_error
  tmp_file="$(mktemp)"
  tmp_error="$(mktemp)"
  if curl -fsSL "$url" -o "$tmp_file" 2>"$tmp_error"; then
    install -m 0644 "$tmp_file" "$destination"
  else
    echo "Optional asset skipped: $url; continuing without it." >&2
  fi
  rm -f "$tmp_file" "$tmp_error"
}

install_offline_k3s_agent() {
  local k3s_url="${K3S_ASSET_URL:-$SERVER/assets/k3s/$K3S_VERSION/k3s-linux-amd64}"
  local airgap_url="${K3S_AIRGAP_URL:-$SERVER/assets/k3s/$K3S_VERSION/k3s-airgap-images-amd64.tar.zst}"
  install -d /usr/local/bin /etc/systemd/system /var/lib/rancher/k3s/agent/images
  if ! k3s_version_matches; then
    download_to_path "$k3s_url" /usr/local/bin/k3s
  fi
  ln -sf /usr/local/bin/k3s /usr/local/bin/kubectl
  ln -sf /usr/local/bin/k3s /usr/local/bin/crictl
  ln -sf /usr/local/bin/k3s /usr/local/bin/ctr
  download_optional_to_path "$airgap_url" "/var/lib/rancher/k3s/agent/images/k3s-airgap-images-amd64.tar.zst"
  cat >/etc/systemd/system/k3s-agent.service <<EOF
[Unit]
Description=Lightweight Kubernetes Agent
Documentation=https://k3s.io
Wants=network-online.target
After=network-online.target

[Install]
WantedBy=multi-user.target

[Service]
Type=exec
Environment=K3S_URL=$K3S_SERVER
Environment=K3S_TOKEN=$K3S_TOKEN
ExecStart=/usr/local/bin/k3s agent
KillMode=process
Delegate=yes
LimitNOFILE=1048576
Restart=always
RestartSec=5s
EOF
  systemctl daemon-reload
  systemctl enable --now k3s-agent.service
}

json_get_string() {
  local key="$1"
  local file="$2"
  sed -n "s/.*\"$key\"[[:space:]]*:[[:space:]]*\"\([^\"]*\)\".*/\1/p" "$file" | head -n 1
}

json_get_bool() {
  local key="$1"
  local file="$2"
  sed -n "s/.*\"$key\"[[:space:]]*:[[:space:]]*\(true\|false\).*/\1/p" "$file" | head -n 1
}

fetch_k3s_join_config() {
  local response_file
  local payload
  local enabled
  response_file="$(mktemp)"
  payload="{\"registration_token\":$(json_quote "$TOKEN"),\"server\":$(json_quote "$SERVER")}"
  if ! curl -fsSL \
    -H "Content-Type: application/json" \
    -X POST \
    -d "$payload" \
    "$SERVER/api/agent/v1/k3s-join-config" \
    -o "$response_file"; then
    rm -f "$response_file"
    return 1
  fi
  enabled="$(json_get_bool "enabled" "$response_file")"
  if [[ "$enabled" != "true" ]]; then
    rm -f "$response_file"
    return 1
  fi
  K3S_SERVER="$(json_get_string "server" "$response_file")"
  K3S_TOKEN="$(json_get_string "token" "$response_file")"
  K3S_VERSION="$(json_get_string "version" "$response_file")"
  rm -f "$response_file"
  if [[ -z "$K3S_SERVER" || -z "$K3S_TOKEN" ]]; then
    return 1
  fi
  if [[ -z "$K3S_VERSION" ]]; then
    K3S_VERSION="v1.35.5+k3s1"
  fi
  return 0
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --server)
      SERVER="$2"
      shift 2
      ;;
    --token)
      TOKEN="$2"
      shift 2
      ;;
    --node-type)
      NODE_TYPE="$2"
      shift 2
      ;;
    --skip-k3s)
      SKIP_K3S="1"
      shift
      ;;
    --upgrade)
      UPGRADE_ONLY="1"
      shift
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
    --report-dir)
      INSTALL_LOG_DIR="$2"
      REQUESTED_INSTALL_LOG_DIR="$INSTALL_LOG_DIR"
      shift 2
      ;;
    *)
      echo "Unknown argument: $1" >&2
      exit 1
      ;;
  esac
done

if ! ensure_agent_script_common_loaded; then
  echo "Unable to load lib/agent-script-common.sh locally or from $SERVER/lib/agent-script-common.sh" >&2
  exit 1
fi

trap on_exit EXIT

if [[ "$(id -u)" -ne 0 ]]; then
  echo "Please run as root or via sudo." >&2
  exit 1
fi

case "$NODE_TYPE" in
  gpu|npu|cpu)
    ;;
  *)
    echo "Invalid --node-type: $NODE_TYPE. Expected gpu|npu|cpu." >&2
    exit 1
    ;;
esac

if [[ "$UPGRADE_ONLY" == "1" && -z "$SERVER" ]]; then
  SERVER="$(extract_server_from_config "$CONFIG_PATH")"
fi

if [[ "$UPGRADE_ONLY" != "1" && ( -z "$SERVER" || -z "$TOKEN" ) ]]; then
  echo "first install requires --server and --token" >&2
  usage
  exit 1
fi

if [[ -z "$SERVER" ]]; then
  echo "upgrade requires --server or an existing agent config with server" >&2
  usage
  exit 1
fi

upload_install_report "install" "running" "WorkstationCFN agent install started" "Wait for install completion or inspect local evidence if the node does not register."

run_preflight

if [[ "$SKIP_K3S" == "1" ]]; then
  K3S_JOIN_STATUS="skipped"
elif [[ "$UPGRADE_ONLY" != "1" ]] && fetch_k3s_join_config; then
  if ! k3s_version_matches || ! systemctl is-active --quiet k3s-agent 2>/dev/null; then
    install_offline_k3s_agent
  fi
  K3S_JOIN_STATUS="passed"
else
  K3S_JOIN_STATUS="not_configured"
fi

prepare_install_report_dir
install -d "$INSTALL_DIR" "$CONFIG_DIR" "$INSTALL_LOG_DIR" "$LOG_DIR"
touch "$LOG_PATH"
chmod 0640 "$LOG_PATH" || true
curl -fsSL "$SERVER/agent/workstation-agent-linux-amd64" -o "$INSTALL_DIR/workstation-agent"
chmod +x "$INSTALL_DIR/workstation-agent"
refresh_maintenance_scripts

cat >/etc/systemd/system/workstation-cfn-agent.service <<EOF
[Unit]
Description=WorkstationCFN MVP Agent
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=$INSTALL_DIR/workstation-agent --config $CONFIG_PATH --log-file $LOG_PATH
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

if [[ "$UPGRADE_ONLY" != "1" ]]; then
  "$INSTALL_DIR/workstation-agent" --server "$SERVER" --token "$TOKEN" --node-type "$NODE_TYPE" --config "$CONFIG_PATH" --log-file "$LOG_PATH" --once
  REGISTRATION_STATUS="passed"
else
  REGISTRATION_STATUS="skipped"
fi
systemctl daemon-reload
systemctl enable --now workstation-cfn-agent.service
if [[ "$UPGRADE_ONLY" == "1" ]]; then
  systemctl restart workstation-cfn-agent.service
fi

INSTALL_RESULT="passed"
write_agent_install_report "passed"
upload_install_report "install" "succeeded" "WorkstationCFN agent installed and service started" "No remediation required."
echo "WorkstationCFN agent installed and started."
echo "Agent install evidence written to $INSTALL_LOG_DIR"
