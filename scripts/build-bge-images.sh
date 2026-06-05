#!/usr/bin/env bash
set -euo pipefail

DEFAULT_EMBEDDING_IMAGE="workstation/bge-m3-embedding:latest"
DEFAULT_RERANK_IMAGE="workstation/bge-reranker-v2-m3:latest"
REGISTRY_PREFIX="${REGISTRY_PREFIX:-workstation}"
if [[ -z "${EMBEDDING_IMAGE+x}" ]]; then
  EMBEDDING_IMAGE="$DEFAULT_EMBEDDING_IMAGE"
  if [[ "$REGISTRY_PREFIX" != "workstation" ]]; then
    EMBEDDING_IMAGE="$REGISTRY_PREFIX/bge-m3-embedding:latest"
  fi
fi
if [[ -z "${RERANK_IMAGE+x}" ]]; then
  RERANK_IMAGE="$DEFAULT_RERANK_IMAGE"
  if [[ "$REGISTRY_PREFIX" != "workstation" ]]; then
    RERANK_IMAGE="$REGISTRY_PREFIX/bge-reranker-v2-m3:latest"
  fi
fi
PUSH_IMAGES="${PUSH_IMAGES:-0}"

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

docker build -t "$EMBEDDING_IMAGE" "$ROOT_DIR/services/bge-embedding"
docker build -t "$RERANK_IMAGE" "$ROOT_DIR/services/bge-rerank"

if [[ "$PUSH_IMAGES" == "1" ]]; then
  docker push "$EMBEDDING_IMAGE"
  docker push "$RERANK_IMAGE"
fi

echo "Built BGE images:"
echo "  $EMBEDDING_IMAGE"
echo "  $RERANK_IMAGE"
