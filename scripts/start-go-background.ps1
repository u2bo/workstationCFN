$ErrorActionPreference = "Stop"

$Root = Resolve-Path (Join-Path $PSScriptRoot "..")
$GoRoot = "D:\AppGallery\Software\go"
$GoExe = Join-Path $GoRoot "bin\go.exe"
$Npm = (Get-Command npm.cmd -ErrorAction Stop).Source
$CacheDir = Join-Path $Root ".cache"
$Binary = Join-Path $CacheDir "workstation-server.exe"
$Launcher = Join-Path $PSScriptRoot "run-control-plane.ps1"
$OutLog = Join-Path $Root "server.out.log"
$ErrLog = Join-Path $Root "server.err.log"
$Port = if ($env:WORKSTATION_PORT) { [int]$env:WORKSTATION_PORT } else { 63382 }
$PublicDir = Join-Path $Root "frontend\build"

function Normalize-ProcessPathEnvironment {
  $pathValue = [System.Environment]::GetEnvironmentVariable("Path", "Process")
  if (-not $pathValue) {
    $pathValue = [System.Environment]::GetEnvironmentVariable("PATH", "Process")
  }
  [System.Environment]::SetEnvironmentVariable("PATH", $null, "Process")
  [System.Environment]::SetEnvironmentVariable("Path", $pathValue, "Process")
}

function Test-FrontendBuildFresh {
  param(
    [Parameter(Mandatory = $true)][string]$Root,
    [Parameter(Mandatory = $true)][string]$PublicDir
  )

  $indexPath = Join-Path $PublicDir "index.html"
  if (-not (Test-Path $indexPath)) {
    return $false
  }

  $buildTime = (Get-Item $indexPath).LastWriteTimeUtc
  $inputPaths = @(
    (Join-Path $Root "frontend\src"),
    (Join-Path $Root "frontend\index.html"),
    (Join-Path $Root "frontend\vite.config.ts"),
    (Join-Path $Root "frontend\package.json"),
    (Join-Path $Root "frontend\tsconfig.json"),
    (Join-Path $Root "frontend\tsconfig.app.json"),
    (Join-Path $Root "frontend\tsconfig.node.json"),
    (Join-Path $Root "package.json")
  )

  foreach ($inputPath in $inputPaths) {
    if (-not (Test-Path $inputPath)) {
      continue
    }

    $item = Get-Item $inputPath
    if ($item.PSIsContainer) {
      $newerSource = Get-ChildItem -Path $inputPath -Recurse -File |
        Where-Object { $_.LastWriteTimeUtc -gt $buildTime } |
        Select-Object -First 1
      if ($newerSource) {
        return $false
      }
    } elseif ($item.LastWriteTimeUtc -gt $buildTime) {
      return $false
    }
  }

  return $true
}

Normalize-ProcessPathEnvironment
$env:GOROOT = $GoRoot
$env:Path = "$(Join-Path $GoRoot 'bin');$env:Path"
Normalize-ProcessPathEnvironment
$env:GOCACHE = Join-Path $CacheDir "go-build"
$env:GOMODCACHE = Join-Path $CacheDir "go-mod"

New-Item -ItemType Directory -Force $CacheDir | Out-Null
New-Item -ItemType Directory -Force $env:GOCACHE | Out-Null
New-Item -ItemType Directory -Force $env:GOMODCACHE | Out-Null

if (-not (Test-FrontendBuildFresh -Root $Root -PublicDir $PublicDir)) {
  & $Npm run "frontend:build"
  if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
  }
}

$listeners = Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue | Select-Object -ExpandProperty OwningProcess -Unique
foreach ($ownerProcessId in $listeners) {
  $owner = Get-Process -Id $ownerProcessId -ErrorAction SilentlyContinue
  if ($owner -and ($owner.Path -eq $Binary -or $owner.ProcessName -like "workstation-server*")) {
    Stop-Process -Id $ownerProcessId -Force
    Start-Sleep -Milliseconds 500
  } elseif ($owner) {
    throw "Port $Port is already used by pid $ownerProcessId ($($owner.ProcessName)); refusing to stop an unrelated process."
  }
}

& (Join-Path $PSScriptRoot "build-agents.ps1")
if ($LASTEXITCODE -ne 0) {
  exit $LASTEXITCODE
}

& $GoExe build -o $Binary ./cmd/workstation-server
if ($LASTEXITCODE -ne 0) {
  exit $LASTEXITCODE
}

$process = Start-Process -FilePath "powershell.exe" `
  -ArgumentList "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", $Launcher, "-Root", $Root, "-Binary", $Binary, "-PublicDir", $PublicDir, "-Port", "$Port" `
  -WorkingDirectory $Root `
  -WindowStyle Hidden `
  -RedirectStandardOutput $OutLog `
  -RedirectStandardError $ErrLog `
  -PassThru
Write-Output "WorkstationCFN Go dev server requested in background at http://localhost:$Port (pid $($process.Id))"
