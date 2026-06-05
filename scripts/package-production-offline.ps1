param(
  [string]$Version = $(if ($env:WORKSTATION_VERSION) { $env:WORKSTATION_VERSION } else { "0.1.0" }),
  [string]$ImageName = "workstation-cfn",
  [string]$Registry = $(if ($env:WSCFN_REGISTRY) { $env:WSCFN_REGISTRY } else { "swr.cn-east-3.myhuaweicloud.com/cfn-ws" }),
  [string]$K3sVersion = $(if ($env:WORKSTATION_K3S_VERSION) { $env:WORKSTATION_K3S_VERSION } else { "v1.35.5+k3s1" }),
  [string]$OutputRoot = $(if ($env:WORKSTATION_EXPORTS_DIR) { $env:WORKSTATION_EXPORTS_DIR } else { "" }),
  [switch]$SkipBuild,
  [switch]$NoLatest
)

$ErrorActionPreference = "Stop"

$Root = Resolve-Path (Join-Path $PSScriptRoot "..")
if (-not $OutputRoot) {
  $OutputRoot = Join-Path $Root "exports"
}

$Image = "${Registry}/${ImageName}:${Version}"
$PackageDir = Join-Path $OutputRoot "workstation-cfn-production-offline-$Version"
$ImageTarName = "workstation-cfn-production-$Version.tar"
$ImageTar = Join-Path $PackageDir $ImageTarName
$ZipFile = Join-Path $OutputRoot "workstation-cfn-production-offline-$Version.zip"

New-Item -ItemType Directory -Force $OutputRoot | Out-Null
if (Test-Path $PackageDir) {
  Remove-Item -Recurse -Force $PackageDir
}
New-Item -ItemType Directory -Force $PackageDir | Out-Null

if (-not $SkipBuild) {
  & (Join-Path $PSScriptRoot "build-production-image.ps1") -Version $Version -ImageName $ImageName -Registry $Registry -K3sVersion $K3sVersion -NoLatest:$NoLatest
  if ($LASTEXITCODE -ne 0) {
    throw "production image build failed before offline packaging"
  }
}

docker image inspect $Image | Out-Null
if ($LASTEXITCODE -ne 0) {
  throw "image not found locally: $Image"
}

docker save -o $ImageTar $Image
if ($LASTEXITCODE -ne 0) {
  throw "docker save failed for $Image"
}

Copy-Item -Force (Join-Path $Root "docker-compose.production.yml") (Join-Path $PackageDir "docker-compose.production.yml")
Copy-Item -Force (Join-Path $Root "scripts\load-production-image.ps1") (Join-Path $PackageDir "load-production-image.ps1")
Copy-Item -Force (Join-Path $Root "scripts\load-production-image.sh") (Join-Path $PackageDir "load-production-image.sh")
Copy-Item -Force (Join-Path $Root "docs\operations\production-offline-docker-deployment.md") (Join-Path $PackageDir "production-offline-docker-deployment.md")

$K3sAssetDir = Join-Path $Root "assets\k3s\$K3sVersion"
$Manifest = @{
  name = "workstation-cfn-production-offline"
  version = $Version
  image = $Image
  registry = $Registry
  image_tar = $ImageTarName
  compose = "docker-compose.production.yml"
  kubeconfig_hint = "/data/k3s-kubeconfig.yaml"
  k3s_version = $K3sVersion
  k3s_assets = @(
    @{
      path = "assets/k3s/$K3sVersion/k3s-linux-amd64"
      present = Test-Path (Join-Path $K3sAssetDir "k3s-linux-amd64")
    },
    @{
      path = "assets/k3s/$K3sVersion/k3s-airgap-images-amd64.tar.zst"
      present = Test-Path (Join-Path $K3sAssetDir "k3s-airgap-images-amd64.tar.zst")
    }
  )
  install_scripts = @(
    "load-production-image.ps1",
    "load-production-image.sh"
  )
  created_at = (Get-Date).ToUniversalTime().ToString("o")
} | ConvertTo-Json -Depth 5

$Manifest | Set-Content -Encoding UTF8 (Join-Path $PackageDir "offline-manifest.json")

if (Test-Path $ZipFile) {
  Remove-Item -Force $ZipFile
}
Compress-Archive -Path (Join-Path $PackageDir "*") -DestinationPath $ZipFile -Force

Write-Host "Offline package created: $ZipFile"
