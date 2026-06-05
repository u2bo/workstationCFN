#!/usr/bin/env bash
set -euo pipefail

INSTALL_DIR="${INSTALL_DIR:-/opt/workstation-cfn}"
DATA_DIR="${DATA_DIR:-/var/lib/workstation-cfn}"
PRESERVE_DATA="${PRESERVE_DATA:-1}"
REMOVE_K3S="${REMOVE_K3S:-0}"

if [[ "$(id -u)" -ne 0 ]]; then
  echo "Please run as root or via sudo." >&2
  exit 1
fi

if systemctl list-unit-files workstation-cfn.service >/dev/null 2>&1; then
  systemctl disable --now workstation-cfn.service || true
fi

rm -f /etc/systemd/system/workstation-cfn.service
systemctl daemon-reload
rm -rf "$INSTALL_DIR"

if [[ "$PRESERVE_DATA" != "1" ]]; then
  rm -rf "$DATA_DIR"
fi

if [[ "$REMOVE_K3S" == "1" && -x /usr/local/bin/k3s-uninstall.sh ]]; then
  /usr/local/bin/k3s-uninstall.sh
fi

echo "WorkstationCFN control plane uninstalled. PRESERVE_DATA=$PRESERVE_DATA"
