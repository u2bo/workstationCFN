#!/usr/bin/env bash

resolve_python_command() {
  if [[ -n "${WORKSTATION_CFN_PYTHON:-}" ]]; then
    if command -v "$WORKSTATION_CFN_PYTHON" >/dev/null 2>&1; then
      printf '%s\n' "$WORKSTATION_CFN_PYTHON"
      return 0
    fi
    echo "Configured python command '$WORKSTATION_CFN_PYTHON' was not found." >&2
    return 1
  fi

  if command -v python3 >/dev/null 2>&1; then
    printf '%s\n' "python3"
    return 0
  fi

  if command -v python >/dev/null 2>&1; then
    printf '%s\n' "python"
    return 0
  fi

  echo "python3 or python is required for WorkstationCFN agent scripts." >&2
  return 1
}

json_quote() {
  local python_cmd
  python_cmd="$(resolve_python_command)" || return 1
  "$python_cmd" -c 'import json, sys; print(json.dumps(sys.argv[1]))' "$1"
}

extract_server_from_config() {
  local config="$1"
  local python_cmd

  if [[ ! -f "$config" ]]; then
    return 0
  fi

  python_cmd="$(resolve_python_command)" || return 1
  "$python_cmd" -c 'import json, sys
path = sys.argv[1]
try:
    with open(path, "r", encoding="utf-8") as handle:
        data = json.load(handle)
except FileNotFoundError:
    sys.exit(0)
except Exception as exc:
    print(f"Failed to parse agent config at {path}: {exc}", file=sys.stderr)
    sys.exit(1)

if not isinstance(data, dict):
    print(f"Failed to parse agent config at {path}: top-level JSON value must be an object", file=sys.stderr)
    sys.exit(1)

server = data.get("server")
if server is None:
    sys.exit(0)

if not isinstance(server, str):
    print(f"Failed to parse agent config at {path}: top-level \"server\" must be a string", file=sys.stderr)
    sys.exit(1)

sys.stdout.write(server)' "$config"
}
