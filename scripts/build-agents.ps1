$ErrorActionPreference = "Stop"

$Root = Resolve-Path (Join-Path $PSScriptRoot "..")
$GoRoot = "D:\AppGallery\Software\go"
$GoExe = Join-Path $GoRoot "bin\go.exe"
$OutDir = Join-Path $Root ".cache\agents"

$env:GOROOT = $GoRoot
$env:Path = "$(Join-Path $GoRoot 'bin');$env:Path"
$env:GOCACHE = Join-Path $Root ".cache\go-build"
$env:GOMODCACHE = Join-Path $Root ".cache\go-mod"

New-Item -ItemType Directory -Force $OutDir | Out-Null
New-Item -ItemType Directory -Force $env:GOCACHE | Out-Null
New-Item -ItemType Directory -Force $env:GOMODCACHE | Out-Null

$env:GOOS = "linux"
$env:GOARCH = "amd64"
& $GoExe build -o (Join-Path $OutDir "workstation-agent-linux-amd64") ./cmd/workstation-agent
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$env:GOOS = "windows"
$env:GOARCH = "amd64"
& $GoExe build -o (Join-Path $OutDir "workstation-agent-windows-amd64.exe") ./cmd/workstation-agent
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Remove-Item Env:\GOOS -ErrorAction SilentlyContinue
Remove-Item Env:\GOARCH -ErrorAction SilentlyContinue

Write-Output "Built Go agent binaries in $OutDir"
