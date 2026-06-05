#!/usr/bin/env bash
set -euo pipefail

INSTALL_DIR="${INSTALL_DIR:-/opt/workstation-cfn}"
DATA_DIR="${DATA_DIR:-/var/lib/workstation-cfn}"
PUBLIC_DIR="${PUBLIC_DIR:-$INSTALL_DIR/frontend}"
PORT="${WORKSTATION_PORT:-63382}"
SKIP_K3S="${SKIP_K3S:-0}"
UPGRADE_ONLY="${UPGRADE_ONLY:-0}"
K3S_VERSION="${K3S_VERSION:-v1.35.5+k3s1}"
WAIT_TIMEOUT_SECONDS="${WAIT_TIMEOUT_SECONDS:-120}"
INSTALL_LOG_DIR="${INSTALL_LOG_DIR:-$DATA_DIR/install-evidence}"
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PRIMARY_IP="$(hostname -I | awk '{print $1}')"
INSTALL_STARTED_AT="$(date -Iseconds)"
INSTALL_START_EPOCH="$(date +%s)"
PUBLIC_SOURCE_DIR="$ROOT_DIR/frontend/build"
K3S_ASSET_DIR="${K3S_ASSET_DIR:-$ROOT_DIR/assets/k3s/$K3S_VERSION}"
K3S_BINARY_PATH="${K3S_BINARY_PATH:-$K3S_ASSET_DIR/k3s-linux-amd64}"
K3S_AIRGAP_IMAGE_PATH="${K3S_AIRGAP_IMAGE_PATH:-$K3S_ASSET_DIR/k3s-airgap-images-amd64.tar.zst}"

install_offline_k3s_server() {
  if [[ ! -x "$K3S_BINARY_PATH" ]]; then
    echo "Missing bundled k3s binary: $K3S_BINARY_PATH" >&2
    echo "Place k3s $K3S_VERSION at assets/k3s/$K3S_VERSION/k3s-linux-amd64 before installing." >&2
    return 1
  fi
  install -d /usr/local/bin /etc/systemd/system /var/lib/rancher/k3s/agent/images
  install -m 0755 "$K3S_BINARY_PATH" /usr/local/bin/k3s
  ln -sf /usr/local/bin/k3s /usr/local/bin/kubectl
  ln -sf /usr/local/bin/k3s /usr/local/bin/crictl
  ln -sf /usr/local/bin/k3s /usr/local/bin/ctr
  if [[ -f "$K3S_AIRGAP_IMAGE_PATH" ]]; then
    install -m 0644 "$K3S_AIRGAP_IMAGE_PATH" "/var/lib/rancher/k3s/agent/images/$(basename "$K3S_AIRGAP_IMAGE_PATH")"
  fi
  cat >/etc/systemd/system/k3s.service <<EOF
[Unit]
Description=Lightweight Kubernetes
Documentation=https://k3s.io
Wants=network-online.target
After=network-online.target

[Install]
WantedBy=multi-user.target

[Service]
Type=notify
Environment=K3S_KUBECONFIG_MODE=644
ExecStart=/usr/local/bin/k3s server --write-kubeconfig-mode 644
KillMode=process
Delegate=yes
LimitNOFILE=1048576
Restart=always
RestartSec=5s
EOF
  systemctl daemon-reload
  systemctl enable --now k3s.service
}

k3s_version_matches() {
  command -v k3s >/dev/null 2>&1 && k3s --version 2>/dev/null | grep -F "$K3S_VERSION" >/dev/null 2>&1
}

wait_for_healthz() {
  local deadline=$((SECONDS + WAIT_TIMEOUT_SECONDS))
  while [[ "$SECONDS" -lt "$deadline" ]]; do
    if curl -fsS "http://127.0.0.1:$PORT/healthz" >"$INSTALL_LOG_DIR/healthz.json" 2>"$INSTALL_LOG_DIR/healthz.err"; then
      return 0
    fi
    sleep 2
  done
  return 1
}

write_install_evidence() {
  systemctl status workstation-cfn.service --no-pager >"$INSTALL_LOG_DIR/workstation-cfn.status.txt" 2>&1 || true
  journalctl -u workstation-cfn.service -n 200 --no-pager >"$INSTALL_LOG_DIR/workstation-cfn.journal.txt" 2>&1 || true
  if command -v kubectl >/dev/null 2>&1; then
    kubectl get nodes -o wide >"$INSTALL_LOG_DIR/kubectl-nodes-wide.txt" 2>&1 || true
    kubectl get pods -A -o wide >"$INSTALL_LOG_DIR/kubectl-pods-all-wide.txt" 2>&1 || true
  fi
}

write_install_report() {
  local result="$1"
  local finished_at
  local finish_epoch
  local elapsed_seconds
  finished_at="$(date -Iseconds)"
  finish_epoch="$(date +%s)"
  elapsed_seconds=$((finish_epoch - INSTALL_START_EPOCH))
  cat >"$INSTALL_LOG_DIR/install-report.md" <<EOF
# WorkstationCFN Control Plane Install Report

Started at: $INSTALL_STARTED_AT
Finished at: $finished_at
Elapsed seconds: $elapsed_seconds
Result: $result

## Inputs

- Install dir: $INSTALL_DIR
- Data dir: $DATA_DIR
- Public dir: $PUBLIC_DIR
- Port: $PORT
- Skip k3s: $SKIP_K3S
- k3s version: $K3S_VERSION
- k3s asset dir: $K3S_ASSET_DIR
- Upgrade only: $UPGRADE_ONLY
- Wait timeout seconds: $WAIT_TIMEOUT_SECONDS
- Control plane URL: http://$PRIMARY_IP:$PORT
- k3s server URL: https://$PRIMARY_IP:6443

## Evidence files

- install-report.md
- healthz.json
- workstation-cfn.status.txt
- workstation-cfn.journal.txt
- kubectl-nodes-wide.txt
- kubectl-pods-all-wide.txt

EOF
}

if [[ "$(id -u)" -ne 0 ]]; then
  echo "Please run as root or via sudo." >&2
  exit 1
fi

install -d "$INSTALL_DIR" "$DATA_DIR" "$PUBLIC_DIR" "$INSTALL_DIR/agents" "$INSTALL_LOG_DIR"

if [[ "$UPGRADE_ONLY" != "1" && "$SKIP_K3S" != "1" ]]; then
  if ! k3s_version_matches; then
    install_offline_k3s_server
  fi
  if command -v kubectl >/dev/null 2>&1; then
    kubectl get nodes >/dev/null
  fi
fi

if [[ -x "$ROOT_DIR/bin/workstation-server-linux-amd64" ]]; then
  install -m 0755 "$ROOT_DIR/bin/workstation-server-linux-amd64" "$INSTALL_DIR/workstation-server"
elif [[ -x "$ROOT_DIR/.cache/workstation-server-linux-amd64" ]]; then
  install -m 0755 "$ROOT_DIR/.cache/workstation-server-linux-amd64" "$INSTALL_DIR/workstation-server"
elif [[ -x "$ROOT_DIR/.cache/workstation-server" ]]; then
  install -m 0755 "$ROOT_DIR/.cache/workstation-server" "$INSTALL_DIR/workstation-server"
elif command -v go >/dev/null 2>&1; then
  (cd "$ROOT_DIR" && go build -o "$INSTALL_DIR/workstation-server" ./cmd/workstation-server)
else
  echo "Missing workstation-server binary and go is not available." >&2
  exit 1
fi

if [[ -x "$ROOT_DIR/agents/workstation-agent-linux-amd64" ]]; then
  install -m 0755 "$ROOT_DIR/agents/workstation-agent-linux-amd64" "$INSTALL_DIR/agents/workstation-agent-linux-amd64"
elif [[ -x "$ROOT_DIR/.cache/agents/workstation-agent-linux-amd64" ]]; then
  install -m 0755 "$ROOT_DIR/.cache/agents/workstation-agent-linux-amd64" "$INSTALL_DIR/agents/workstation-agent-linux-amd64"
else
  if command -v go >/dev/null 2>&1; then
    (cd "$ROOT_DIR" && GOOS=linux GOARCH=amd64 go build -o "$ROOT_DIR/.cache/agents/workstation-agent-linux-amd64" ./cmd/workstation-agent)
    install -m 0755 "$ROOT_DIR/.cache/agents/workstation-agent-linux-amd64" "$INSTALL_DIR/agents/workstation-agent-linux-amd64"
  else
    echo "Missing Linux agent binary and go is not available." >&2
    exit 1
  fi
fi

if [[ -f "$ROOT_DIR/agents/workstation-agent-windows-amd64.exe" ]]; then
  install -m 0644 "$ROOT_DIR/agents/workstation-agent-windows-amd64.exe" "$INSTALL_DIR/agents/workstation-agent-windows-amd64.exe"
elif [[ -f "$ROOT_DIR/.cache/agents/workstation-agent-windows-amd64.exe" ]]; then
  install -m 0644 "$ROOT_DIR/.cache/agents/workstation-agent-windows-amd64.exe" "$INSTALL_DIR/agents/workstation-agent-windows-amd64.exe"
fi

rm -rf "$PUBLIC_DIR"
install -d "$PUBLIC_DIR"
if [[ -f "$PUBLIC_SOURCE_DIR/index.html" ]]; then
  :
elif [[ -f "$ROOT_DIR/frontend/index.html" ]]; then
  PUBLIC_SOURCE_DIR="$ROOT_DIR/frontend"
elif command -v npm >/dev/null 2>&1; then
  (cd "$ROOT_DIR" && npm run frontend:build)
  PUBLIC_SOURCE_DIR="$ROOT_DIR/frontend/build"
else
  echo "Missing built frontend assets and npm is not available." >&2
  exit 1
fi
cp -a "$PUBLIC_SOURCE_DIR/." "$PUBLIC_DIR/"
install -m 0755 "$ROOT_DIR/scripts/install-agent.sh" "$INSTALL_DIR/install-agent.sh"

cat >/etc/systemd/system/workstation-cfn.service <<EOF
[Unit]
Description=WorkstationCFN Control Plane
After=network-online.target k3s.service
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=$INSTALL_DIR
Environment=WORKSTATION_ADDR=0.0.0.0:$PORT
Environment=WORKSTATION_DB=$DATA_DIR/workstation.db
Environment=WORKSTATION_PUBLIC_DIR=$PUBLIC_DIR
Environment=WORKSTATION_K3S_SERVER=https://$PRIMARY_IP:6443
ExecStart=$INSTALL_DIR/workstation-server
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
if [[ "$UPGRADE_ONLY" == "1" ]]; then
  systemctl restart workstation-cfn.service
else
  systemctl enable --now workstation-cfn.service
fi

if ! wait_for_healthz; then
  write_install_evidence
  write_install_report "failed"
  echo "WorkstationCFN control plane did not become healthy within ${WAIT_TIMEOUT_SECONDS}s. Evidence written to $INSTALL_LOG_DIR" >&2
  exit 1
fi
write_install_evidence
write_install_report "passed"
echo "WorkstationCFN control plane installed at http://$PRIMARY_IP:$PORT"
echo "Install evidence written to $INSTALL_LOG_DIR"
