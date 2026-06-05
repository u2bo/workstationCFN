$ErrorActionPreference = "Stop"

$Root = Resolve-Path (Join-Path $PSScriptRoot "..")
$Version = if ($env:WORKSTATION_RELEASE_VERSION) { $env:WORKSTATION_RELEASE_VERSION } else { "0.1.0" }
$OutRoot = Join-Path $Root "exports"
$ReleaseDir = Join-Path $OutRoot "workstation-cfn-$Version"
$Go = "D:\AppGallery\Software\go\bin\go.exe"
$Npm = (Get-Command npm.cmd -ErrorAction Stop).Source
$GoCache = Join-Path $Root ".cache\go-build-release"
$GoModCache = Join-Path $Root ".cache\go-mod"

function Invoke-GoBuild {
  param(
    [string]$Goos,
    [string]$Goarch,
    [string]$Output,
    [string]$Package
  )
  $env:GOOS = $Goos
  $env:GOARCH = $Goarch
  & $Go build -o $Output $Package
  if ($LASTEXITCODE -ne 0) {
    throw "go build failed for $Package ($Goos/$Goarch)"
  }
}

New-Item -ItemType Directory -Force $OutRoot | Out-Null
New-Item -ItemType Directory -Force $GoCache | Out-Null
New-Item -ItemType Directory -Force $GoModCache | Out-Null
if (Test-Path $ReleaseDir) {
  Remove-Item -Recurse -Force $ReleaseDir
}
New-Item -ItemType Directory -Force $ReleaseDir | Out-Null
New-Item -ItemType Directory -Force (Join-Path $ReleaseDir "bin") | Out-Null
New-Item -ItemType Directory -Force (Join-Path $ReleaseDir "agents") | Out-Null
New-Item -ItemType Directory -Force (Join-Path $ReleaseDir "frontend") | Out-Null
New-Item -ItemType Directory -Force (Join-Path $ReleaseDir "assets") | Out-Null

Push-Location $Root
try {
  & $Npm run "frontend:build"
  if ($LASTEXITCODE -ne 0) {
    throw "frontend build failed"
  }
  $env:GOCACHE = $GoCache
  $env:GOMODCACHE = $GoModCache
  Invoke-GoBuild -Goos "linux" -Goarch "amd64" -Output (Join-Path $ReleaseDir "bin\workstation-server-linux-amd64") -Package "./cmd/workstation-server"
  Invoke-GoBuild -Goos "linux" -Goarch "amd64" -Output (Join-Path $ReleaseDir "agents\workstation-agent-linux-amd64") -Package "./cmd/workstation-agent"
  Invoke-GoBuild -Goos "windows" -Goarch "amd64" -Output (Join-Path $ReleaseDir "agents\workstation-agent-windows-amd64.exe") -Package "./cmd/workstation-agent"
}
finally {
  Pop-Location
  Remove-Item Env:\GOOS -ErrorAction SilentlyContinue
  Remove-Item Env:\GOARCH -ErrorAction SilentlyContinue
  Remove-Item Env:\GOCACHE -ErrorAction SilentlyContinue
  Remove-Item Env:\GOMODCACHE -ErrorAction SilentlyContinue
}

Copy-Item -Recurse -Force (Join-Path $Root "frontend\build\*") (Join-Path $ReleaseDir "frontend")
Copy-Item -Recurse -Force (Join-Path $Root "migrations") (Join-Path $ReleaseDir "migrations")
Copy-Item -Recurse -Force (Join-Path $Root "scripts") (Join-Path $ReleaseDir "scripts")
Copy-Item -Recurse -Force (Join-Path $Root "services") (Join-Path $ReleaseDir "services")
Copy-Item -Recurse -Force (Join-Path $Root "docs") (Join-Path $ReleaseDir "docs")
if (Test-Path (Join-Path $Root "assets")) {
  Copy-Item -Recurse -Force (Join-Path $Root "assets\*") (Join-Path $ReleaseDir "assets")
}
Copy-Item -Force (Join-Path $Root "README.md") (Join-Path $ReleaseDir "README.md")
Copy-Item -Force (Join-Path $Root "go.mod") (Join-Path $ReleaseDir "go.mod")
Copy-Item -Force (Join-Path $Root "go.sum") (Join-Path $ReleaseDir "go.sum")
Copy-Item -Force (Join-Path $Root "package.json") (Join-Path $ReleaseDir "package.json")
Copy-Item -Force (Join-Path $Root "Dockerfile") (Join-Path $ReleaseDir "Dockerfile")
Copy-Item -Force (Join-Path $Root "docker-compose.yml") (Join-Path $ReleaseDir "docker-compose.yml")
Copy-Item -Force (Join-Path $Root "Dockerfile.production") (Join-Path $ReleaseDir "Dockerfile.production")
Copy-Item -Force (Join-Path $Root "docker-compose.production.yml") (Join-Path $ReleaseDir "docker-compose.production.yml")
Copy-Item -Force (Join-Path $Root ".dockerignore") (Join-Path $ReleaseDir ".dockerignore")

foreach ($ProductionScript in @(
  "build-production-image.ps1",
  "push-production-image.ps1",
  "package-production-offline.ps1",
  "load-production-image.ps1",
  "load-production-image.sh"
)) {
  $ProductionScriptPath = Join-Path $ReleaseDir "scripts\$ProductionScript"
  if (-not (Test-Path $ProductionScriptPath)) {
    throw "production delivery script missing from release: $ProductionScript"
  }
}

Get-ChildItem -Path $ReleaseDir -Directory -Recurse -Filter "__pycache__" | Remove-Item -Recurse -Force
Get-ChildItem -Path $ReleaseDir -Directory -Recurse -Filter ".tmp-tests" | Remove-Item -Recurse -Force

$Manifest = @{
  name = "workstation-cfn"
  version = $Version
  created_at = (Get-Date).ToUniversalTime().ToString("o")
  binaries = @(
    "bin/workstation-server-linux-amd64",
    "agents/workstation-agent-linux-amd64",
    "agents/workstation-agent-windows-amd64.exe"
  )
  k3s_version = "v1.35.5+k3s1"
  k3s_assets = @(
    "assets/k3s/v1.35.5+k3s1/k3s-linux-amd64",
    "assets/k3s/v1.35.5+k3s1/k3s-airgap-images-amd64.tar.zst"
  )
  install = "scripts/install-control-plane.sh"
  production_dockerfile = "Dockerfile.production"
  production_compose = "docker-compose.production.yml"
  production_image = "swr.cn-east-3.myhuaweicloud.com/cfn-ws/workstation-cfn:$Version"
  production_offline_packager = "scripts/package-production-offline.ps1"
  acceptance = "scripts/p0-acceptance-check.sh"
  field_runner = "scripts/p0-field-runner.sh"
  preflight = "scripts/p0-site-preflight.sh"
  evidence_collector = "scripts/collect-p0-evidence.sh"
  failure_drill = "scripts/p0-failure-drill.sh"
  troubleshooting_bundle = "scripts/collect-troubleshooting-bundle.sh"
  evidence_verifier = "scripts/verify-p0-evidence.cjs"
  gpu_runtime_preflight = "scripts/gpu-runtime-preflight.sh"
  npu_runtime_preflight = "scripts/npu-runtime-preflight.sh"
  windows_preflight = "scripts/p0-windows-preflight.ps1"
} | ConvertTo-Json -Depth 4
$Manifest | Set-Content -Encoding UTF8 (Join-Path $ReleaseDir "release.json")

Compress-Archive -Path (Join-Path $ReleaseDir "*") -DestinationPath (Join-Path $OutRoot "workstation-cfn-$Version.zip") -Force
Write-Host "Release package created: $ReleaseDir"
