param(
  [string]$Version = $(if ($env:WORKSTATION_VERSION) { $env:WORKSTATION_VERSION } else { "0.1.0" }),
  [string]$ImageName = "workstation-cfn",
  [string]$Registry = $(if ($env:WSCFN_REGISTRY) { $env:WSCFN_REGISTRY } else { "swr.cn-east-3.myhuaweicloud.com/cfn-ws" }),
  [switch]$NoLatest,
  [switch]$SkipLogin
)

$ErrorActionPreference = "Stop"

$RegistryHost = ($Registry -split "/")[0]
$Image = "${Registry}/${ImageName}:${Version}"
$LatestImage = "${Registry}/${ImageName}:latest"

if (-not $SkipLogin) {
  if (-not $env:WSCFN_REGISTRY_USER -or -not $env:WSCFN_REGISTRY_PASSWORD) {
    throw "Set WSCFN_REGISTRY_USER and WSCFN_REGISTRY_PASSWORD before pushing, or pass -SkipLogin after logging in manually."
  }

  $env:WSCFN_REGISTRY_PASSWORD | docker login $RegistryHost -u $env:WSCFN_REGISTRY_USER --password-stdin
  if ($LASTEXITCODE -ne 0) {
    throw "docker login failed for $RegistryHost"
  }
}

docker push $Image
if ($LASTEXITCODE -ne 0) {
  throw "docker push failed for $Image"
}

if (-not $NoLatest) {
  docker push $LatestImage
  if ($LASTEXITCODE -ne 0) {
    throw "docker push failed for $LatestImage"
  }
}

Write-Host "Production image pushed: $Image"
if (-not $NoLatest) {
  Write-Host "Production image pushed: $LatestImage"
}
