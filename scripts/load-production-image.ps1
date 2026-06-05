param(
  [string]$Version = $(if ($env:WORKSTATION_VERSION) { $env:WORKSTATION_VERSION } else { "0.1.0" }),
  [string]$ImageTar = "",
  [string]$Registry = $(if ($env:WSCFN_REGISTRY) { $env:WSCFN_REGISTRY } else { "swr.cn-east-3.myhuaweicloud.com/cfn-ws" }),
  [string]$ImageName = "workstation-cfn",
  [switch]$LoadOnly
)

$ErrorActionPreference = "Stop"

$PackageDir = Split-Path -Parent $MyInvocation.MyCommand.Path
if (-not $ImageTar) {
  $ImageTar = Join-Path $PackageDir "workstation-cfn-production-$Version.tar"
}

if (-not (Test-Path $ImageTar)) {
  throw "Image tar not found: $ImageTar"
}

docker load -i $ImageTar
if ($LASTEXITCODE -ne 0) {
  throw "docker load failed for $ImageTar"
}

if (-not $LoadOnly) {
  $env:WORKSTATION_VERSION = $Version
  $env:WSCFN_REGISTRY = $Registry
  $env:WSCFN_IMAGE_NAME = $ImageName
  docker compose -f (Join-Path $PackageDir "docker-compose.production.yml") up -d
  if ($LASTEXITCODE -ne 0) {
    throw "docker compose up failed"
  }
}

Write-Host "Production image loaded: ${Registry}/${ImageName}:${Version}"
if (-not $LoadOnly) {
  Write-Host "WorkstationCFN is starting on http://localhost:63382"
}
