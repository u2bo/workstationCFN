#!/usr/bin/env sh
set -eu

VERSION="${WORKSTATION_VERSION:-0.1.0}"
REGISTRY="${WSCFN_REGISTRY:-swr.cn-east-3.myhuaweicloud.com/cfn-ws}"
IMAGE_NAME="${WSCFN_IMAGE_NAME:-workstation-cfn}"
SCRIPT_DIR="$(CDPATH= cd "$(dirname "$0")" && pwd)"
IMAGE_TAR="${1:-$SCRIPT_DIR/workstation-cfn-production-$VERSION.tar}"

if [ ! -f "$IMAGE_TAR" ]; then
  echo "Image tar not found: $IMAGE_TAR" >&2
  exit 1
fi

docker load -i "$IMAGE_TAR"

if [ "${LOAD_ONLY:-0}" != "1" ]; then
  export WORKSTATION_VERSION="$VERSION"
  export WSCFN_REGISTRY="$REGISTRY"
  export WSCFN_IMAGE_NAME="$IMAGE_NAME"
  docker compose -f "$SCRIPT_DIR/docker-compose.production.yml" up -d
fi

echo "Production image loaded: $REGISTRY/$IMAGE_NAME:$VERSION"
if [ "${LOAD_ONLY:-0}" != "1" ]; then
  echo "WorkstationCFN is starting on http://localhost:63382"
fi
