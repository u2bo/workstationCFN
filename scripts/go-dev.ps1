$ErrorActionPreference = "Stop"

& (Join-Path $PSScriptRoot "build-agents.ps1")
if ($LASTEXITCODE -ne 0) {
  exit $LASTEXITCODE
}

& (Join-Path $PSScriptRoot "go-env.ps1") run ./cmd/workstation-server
