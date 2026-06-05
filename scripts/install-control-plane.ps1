param(
  [string]$InstallDir = "C:\ProgramData\WorkstationCFN",
  [string]$DataDir = "C:\ProgramData\WorkstationCFN\data",
  [int]$Port = 63382,
  [switch]$SkipK3s,
  [int]$WaitTimeoutSeconds = 120,
  [string]$InstallLogDir = ""
)

$ErrorActionPreference = "Stop"

$Root = Resolve-Path (Join-Path $PSScriptRoot "..")
$GoRoot = "D:\AppGallery\Software\go"
$GoExe = Join-Path $GoRoot "bin\go.exe"
$Npm = (Get-Command npm.cmd -ErrorAction SilentlyContinue).Source
$ServerExe = Join-Path $InstallDir "workstation-server.exe"
$PublicDir = Join-Path $InstallDir "frontend"
$AgentDir = Join-Path $InstallDir "agents"
if ([string]::IsNullOrWhiteSpace($InstallLogDir)) {
  $InstallLogDir = Join-Path $DataDir "install-evidence"
}

function Wait-ForHealthz {
  param(
    [int]$Port,
    [int]$TimeoutSeconds,
    [string]$LogDir
  )
  $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
  while ((Get-Date) -lt $deadline) {
    try {
      $response = Invoke-WebRequest -UseBasicParsing -Uri "http://127.0.0.1:$Port/healthz" -TimeoutSec 5
      $response.Content | Set-Content -Encoding UTF8 (Join-Path $LogDir "healthz.json")
      return $true
    } catch {
      $_.Exception.Message | Set-Content -Encoding UTF8 (Join-Path $LogDir "healthz.err")
      Start-Sleep -Seconds 2
    }
  }
  return $false
}

function Write-InstallEvidence {
  param(
    [string]$TaskName,
    [string]$LogDir
  )
  Get-ScheduledTask -TaskName $TaskName | Format-List * | Out-String | Set-Content -Encoding UTF8 (Join-Path $LogDir "workstation-cfn-task.txt")
  Get-ScheduledTaskInfo -TaskName $TaskName | Format-List * | Out-String | Set-Content -Encoding UTF8 (Join-Path $LogDir "workstation-cfn-task-info.txt")
  $kubectl = Get-Command kubectl.exe -ErrorAction SilentlyContinue
  if ($kubectl) {
    & kubectl get nodes -o wide > (Join-Path $LogDir "kubectl-nodes-wide.txt") 2>&1
    & kubectl get pods -A -o wide > (Join-Path $LogDir "kubectl-pods-all-wide.txt") 2>&1
  }
}

function Write-InstallReport {
  param(
    [string]$TaskName,
    [string]$LogDir,
    [string]$Result
  )
  @(
    "# WorkstationCFN Control Plane Install Report",
    "",
    "Generated at: $((Get-Date).ToString('o'))",
    "Result: $Result",
    "",
    "## Inputs",
    "",
    "- Install dir: $InstallDir",
    "- Data dir: $DataDir",
    "- Public dir: $PublicDir",
    "- Port: $Port",
    "- Skip k3s: $($SkipK3s.IsPresent)",
    "- Wait timeout seconds: $WaitTimeoutSeconds",
    "- Control plane URL: http://localhost:$Port",
    "- Task name: $TaskName",
    "",
    "## Evidence files",
    "",
    "- install-report.md",
    "- healthz.json",
    "- workstation-cfn-task.txt",
    "- workstation-cfn-task-info.txt",
    "- kubectl-nodes-wide.txt",
    "- kubectl-pods-all-wide.txt"
  ) | Set-Content -Encoding UTF8 (Join-Path $LogDir "install-report.md")
}

New-Item -ItemType Directory -Force $InstallDir, $DataDir, $PublicDir, $AgentDir, $InstallLogDir | Out-Null

if (-not $SkipK3s) {
  $kubectl = Get-Command kubectl.exe -ErrorAction SilentlyContinue
  if (-not $kubectl) {
    Write-Warning "kubectl/k3s was not found on Windows. Install k3s on a Linux host or WSL2, then set WORKSTATION_K3S_SERVER and WORKSTATION_K3S_TOKEN before starting the service."
  }
}

$cachedServer = Join-Path $Root ".cache\workstation-server.exe"
if (Test-Path $cachedServer) {
  Copy-Item $cachedServer $ServerExe -Force
} elseif (Test-Path $GoExe) {
  Push-Location $Root
  try {
    & $GoExe build -o $ServerExe .\cmd\workstation-server
    if ($LASTEXITCODE -ne 0) { throw "go build workstation-server failed" }
  } finally {
    Pop-Location
  }
} else {
  throw "Missing workstation-server.exe and Go was not found at $GoExe"
}

$linuxAgent = Join-Path $Root ".cache\agents\workstation-agent-linux-amd64"
$windowsAgent = Join-Path $Root ".cache\agents\workstation-agent-windows-amd64.exe"
if (-not (Test-Path $windowsAgent) -and (Test-Path $GoExe)) {
  & (Join-Path $PSScriptRoot "build-agents.ps1")
  if ($LASTEXITCODE -ne 0) { throw "build agents failed" }
}
if (Test-Path $linuxAgent) { Copy-Item $linuxAgent (Join-Path $AgentDir "workstation-agent-linux-amd64") -Force }
if (Test-Path $windowsAgent) { Copy-Item $windowsAgent (Join-Path $AgentDir "workstation-agent-windows-amd64.exe") -Force }

$WorkspaceBuildDir = Join-Path $Root "frontend\build"
$PackagedPublicDir = Join-Path $Root "frontend"
$PublicSourceDir = ""
if (Test-Path (Join-Path $WorkspaceBuildDir "index.html")) {
  $PublicSourceDir = $WorkspaceBuildDir
} elseif (Test-Path (Join-Path $PackagedPublicDir "index.html")) {
  $PublicSourceDir = $PackagedPublicDir
} elseif ($Npm) {
  Push-Location $Root
  try {
    & $Npm run "frontend:build"
    if ($LASTEXITCODE -ne 0) { throw "frontend build failed" }
  } finally {
    Pop-Location
  }
  if (-not (Test-Path (Join-Path $WorkspaceBuildDir "index.html"))) {
    throw "frontend build completed but frontend\\build\\index.html was not produced"
  }
  $PublicSourceDir = $WorkspaceBuildDir
} else {
  throw "Missing built frontend assets and npm.cmd was not found."
}

Copy-Item (Join-Path $PublicSourceDir "*") $PublicDir -Recurse -Force
Copy-Item (Join-Path $Root "scripts\install-agent.sh") (Join-Path $InstallDir "install-agent.sh") -Force

$envFile = Join-Path $InstallDir "workstation-cfn.env.ps1"
@"
`$env:WORKSTATION_ADDR = "0.0.0.0:$Port"
`$env:WORKSTATION_DB = "$DataDir\workstation.db"
`$env:WORKSTATION_PUBLIC_DIR = "$PublicDir"
"@ | Set-Content -Encoding UTF8 $envFile

$taskName = "WorkstationCFN Control Plane"
$action = New-ScheduledTaskAction -Execute "powershell.exe" -Argument "-NoProfile -ExecutionPolicy Bypass -Command `"& '$envFile'; & '$ServerExe'`""
$trigger = New-ScheduledTaskTrigger -AtStartup
$principal = New-ScheduledTaskPrincipal -UserId "SYSTEM" -RunLevel Highest
Register-ScheduledTask -TaskName $taskName -Action $action -Trigger $trigger -Principal $principal -Force | Out-Null
Start-ScheduledTask -TaskName $taskName

if (-not (Wait-ForHealthz -Port $Port -TimeoutSeconds $WaitTimeoutSeconds -LogDir $InstallLogDir)) {
  Write-InstallEvidence -TaskName $taskName -LogDir $InstallLogDir
  Write-InstallReport -TaskName $taskName -LogDir $InstallLogDir -Result "failed"
  throw "WorkstationCFN control plane did not become healthy within ${WaitTimeoutSeconds}s. Evidence written to $InstallLogDir"
}
Write-InstallEvidence -TaskName $taskName -LogDir $InstallLogDir
Write-InstallReport -TaskName $taskName -LogDir $InstallLogDir -Result "passed"
Write-Output "WorkstationCFN control plane installed at http://localhost:$Port"
Write-Output "Install evidence written to $InstallLogDir"
