param(
  [string]$Version = $(if ($env:WORKSTATION_VERSION) { $env:WORKSTATION_VERSION } else { "0.1.0" }),
  [string]$ImageName = "workstation-cfn",
  [string]$Registry = $(if ($env:WSCFN_REGISTRY) { $env:WSCFN_REGISTRY } else { "swr.cn-east-3.myhuaweicloud.com/cfn-ws" }),
  [string]$K3sVersion = $(if ($env:WORKSTATION_K3S_VERSION) { $env:WORKSTATION_K3S_VERSION } else { "v1.35.5+k3s1" }),
  [switch]$NoLatest
)

$ErrorActionPreference = "Stop"

$Root = Resolve-Path (Join-Path $PSScriptRoot "..")
$Image = "${Registry}/${ImageName}:${Version}"
$LatestImage = "${Registry}/${ImageName}:latest"

Push-Location $Root
try {
  docker build -f Dockerfile.production --build-arg "K3S_VERSION=$K3sVersion" -t $Image .
  if ($LASTEXITCODE -ne 0) {
    throw "docker build failed for $Image"
  }

  if (-not $NoLatest) {
    docker tag $Image $LatestImage
    if ($LASTEXITCODE -ne 0) {
      throw "docker tag failed for $LatestImage"
    }
  }
}
finally {
  Pop-Location
}

Write-Host "Production image built: $Image"
if (-not $NoLatest) {
  Write-Host "Production image tagged: $LatestImage"
}
