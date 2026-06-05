#!/usr/bin/env bash
set -euo pipefail

CONTROL_PLANE_URL="${CONTROL_PLANE_URL:-http://localhost:63382}"
EXPECTED_NODES="${EXPECTED_NODES:-4}"
EXPECTED_GPU_NODES="${EXPECTED_GPU_NODES:-1}"
TOKEN="${WORKSTATION_TOKEN:-}"
OLLAMA_URL="${OLLAMA_URL:-}"
OLLAMA_MODEL="${OLLAMA_MODEL:-}"
OPENWEBUI_URL="${OPENWEBUI_URL:-}"
EMBEDDING_URL="${EMBEDDING_URL:-}"
EMBEDDING_MODEL="${EMBEDDING_MODEL:-BAAI/bge-m3}"
RERANK_URL="${RERANK_URL:-}"
RERANK_MODEL="${RERANK_MODEL:-BAAI/bge-reranker-v2-m3}"

pass() {
  printf '[PASS] %s\n' "$1"
}

fail() {
  printf '[FAIL] %s\n' "$1" >&2
  exit 1
}

warn() {
  printf '[WARN] %s\n' "$1" >&2
}

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || fail "missing command: $1"
}

curl_json() {
  curl -fsS "$@"
}

need_cmd curl
need_cmd kubectl

health="$(curl_json "$CONTROL_PLANE_URL/healthz")" || fail "control plane healthz is not reachable: $CONTROL_PLANE_URL"
printf '%s\n' "$health" | grep -q '"status"' || fail "healthz response does not include status"
printf '%s\n' "$health" | grep -q '"k3s_status"' || fail "healthz response does not include k3s_status"
pass "control plane healthz is reachable"

node_count="$(kubectl get nodes --no-headers 2>/dev/null | wc -l | tr -d ' ')"
if [[ "${node_count:-0}" -lt "$EXPECTED_NODES" ]]; then
  fail "k3s node count $node_count is lower than expected $EXPECTED_NODES"
fi
kubectl get nodes -o wide
pass "k3s has at least $EXPECTED_NODES nodes"

gpu_capacity_count="$(kubectl describe nodes 2>/dev/null | grep -c 'nvidia.com/gpu' || true)"
if [[ "$EXPECTED_GPU_NODES" -gt 0 && "$gpu_capacity_count" -lt "$EXPECTED_GPU_NODES" ]]; then
  fail "detected GPU capacity entries $gpu_capacity_count lower than expected $EXPECTED_GPU_NODES"
fi
pass "k3s reports NVIDIA GPU capacity"

kubectl get pods -n workstation-system -o wide || warn "namespace workstation-system not found yet"

if [[ -n "$TOKEN" ]]; then
  curl_json -H "Authorization: Bearer $TOKEN" "$CONTROL_PLANE_URL/api/v1/nodes" | grep -q '"status"' || fail "nodes API did not return node statuses"
  curl_json -H "Authorization: Bearer $TOKEN" "$CONTROL_PLANE_URL/api/v1/services" | grep -q '"status"' || fail "services API did not return service statuses"
  curl_json -H "Authorization: Bearer $TOKEN" "$CONTROL_PLANE_URL/api/v1/dashboard/overview" | grep -q '"incidents"' || fail "dashboard API did not return incidents"
  pass "authenticated control plane APIs are reachable"
else
  warn "WORKSTATION_TOKEN is empty; skipped authenticated API checks"
fi

if [[ -n "$OLLAMA_URL" ]]; then
  curl_json "$OLLAMA_URL/api/tags" >/dev/null || fail "Ollama API is not reachable: $OLLAMA_URL"
  pass "Ollama API is reachable"
  if [[ -n "$OLLAMA_MODEL" ]]; then
    ollama_payload="$(printf '{"model":"%s","prompt":"Reply with pong.","stream":false}' "$OLLAMA_MODEL")"
    curl_json -H "Content-Type: application/json" -d "$ollama_payload" "$OLLAMA_URL/api/generate" | grep -q '"response"' || fail "Ollama generate call did not return a response"
    pass "Ollama model generate call succeeded"
  else
    warn "OLLAMA_MODEL is empty; skipped Ollama /api/generate model call"
  fi
else
  warn "OLLAMA_URL is empty; skipped Ollama API check"
fi

if [[ -n "$OPENWEBUI_URL" ]]; then
  curl_json "$OPENWEBUI_URL/health" >/dev/null || fail "OpenWebUI health is not reachable: $OPENWEBUI_URL"
  pass "OpenWebUI health endpoint is reachable"
else
  warn "OPENWEBUI_URL is empty; skipped OpenWebUI check"
fi

if [[ -n "$EMBEDDING_URL" ]]; then
  curl_json "$EMBEDDING_URL/health" >/dev/null || fail "Embedding health is not reachable: $EMBEDDING_URL"
  pass "Embedding health endpoint is reachable"
  embedding_payload="$(printf '{"model":"%s","input":["hello workstation"]}' "$EMBEDDING_MODEL")"
  curl_json -H "Content-Type: application/json" -d "$embedding_payload" "$EMBEDDING_URL/v1/embeddings" | grep -q '"data"' || fail "Embedding /v1/embeddings did not return data"
  pass "Embedding API call succeeded"
fi

if [[ -n "$RERANK_URL" ]]; then
  curl_json "$RERANK_URL/health" >/dev/null || fail "Rerank health is not reachable: $RERANK_URL"
  pass "Rerank health endpoint is reachable"
  rerank_payload="$(printf '{"model":"%s","query":"hello workstation","documents":["hello workstation","unrelated text"]}' "$RERANK_MODEL")"
  curl_json -H "Content-Type: application/json" -d "$rerank_payload" "$RERANK_URL/v1/rerank" | grep -q '"results"' || fail "Rerank /v1/rerank did not return results"
  pass "Rerank API call succeeded"
fi

if [[ -z "$EMBEDDING_URL" && -z "$RERANK_URL" ]]; then
  warn "EMBEDDING_URL and RERANK_URL are empty; skipped BGE service check"
fi

pass "P0 acceptance smoke checks completed"
