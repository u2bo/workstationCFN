#Requires -Version 5.1
param(
  [string]$Server = "",
  [string]$InstallDir = "C:\ProgramData\WorkstationCFN",
  [string]$ConfigPath = "C:\ProgramData\WorkstationCFN\agent.json",
  [string]$LogPath = "C:\ProgramData\WorkstationCFN\logs\agent.log",
  [string]$ReportDir = "C:\ProgramData\WorkstationCFN\install-evidence",
  [string]$InstallScriptPath = "C:\ProgramData\WorkstationCFN\install-agent.ps1",
  [string]$PreflightScriptPath = "C:\ProgramData\WorkstationCFN\preflight-agent.ps1",
  [string]$UpgradeScriptPath = "C:\ProgramData\WorkstationCFN\upgrade-agent.ps1",
  [string]$UninstallScriptPath = "C:\ProgramData\WorkstationCFN\uninstall-agent.ps1"
)

$ErrorActionPreference = "Stop"
$agentPath = Join-Path $InstallDir "workstation-agent-windows-amd64.exe"
$tempAgentPath = Join-Path $env:TEMP ("workstation-agent-windows-amd64-" + [guid]::NewGuid().ToString("N") + ".exe")
$backupAgentPath = "$agentPath.bak"
$serviceName = "WorkstationCFNAgent"
$startedAt = (Get-Date).ToUniversalTime().ToString("o")
$upgradeResult = "failed"
$binaryRefreshStatus = "not_run"
$scriptRefreshStatus = "not_run"
$serviceRestartStatus = "not_run"

function Download-Artifact {
  param([string]$Uri, [string]$Destination)
  Invoke-WebRequest -UseBasicParsing -Uri $Uri -OutFile $Destination
}

function Read-AgentConfig {
  if (-not (Test-Path $ConfigPath)) {
    throw "Missing agent.json at $ConfigPath"
  }
  return Get-Content -Raw -Path $ConfigPath | ConvertFrom-Json
}

function Write-UpgradeReport {
  param([string]$Result)
  $finishedAt = (Get-Date).ToUniversalTime().ToString("o")
  $payload = [pscustomobject]@{
    action = "upgrade"
    result = $Result
    started_at = $startedAt
    finished_at = $finishedAt
    inputs = [pscustomobject]@{
      server = $Server
      install_dir = $InstallDir
      config_path = $ConfigPath
      log_path = $LogPath
      report_dir = $ReportDir
      install_script = $InstallScriptPath
      preflight_script = $PreflightScriptPath
      upgrade_script = $UpgradeScriptPath
      uninstall_script = $UninstallScriptPath
    }
    checks = [pscustomobject]@{
      binary_refresh = $binaryRefreshStatus
      script_refresh = $scriptRefreshStatus
      service_restart = $serviceRestartStatus
    }
  }
  New-Item -ItemType Directory -Force -Path $ReportDir | Out-Null
  @(
    "# WorkstationCFN Agent Upgrade Report",
    "",
    "Started at: $startedAt",
    "Finished at: $finishedAt",
    "Result: $Result",
    "",
    "## Checks",
    "",
    "- Binary refresh: $binaryRefreshStatus",
    "- Script refresh: $scriptRefreshStatus",
    "- Service restart: $serviceRestartStatus",
    "",
    "## Evidence files",
    "",
    "- agent-upgrade-report.md",
    "- agent-upgrade-report.json"
  ) | Set-Content -Encoding UTF8 -Path (Join-Path $ReportDir "agent-upgrade-report.md")
  $payload | ConvertTo-Json -Depth 6 | Set-Content -Encoding UTF8 -Path (Join-Path $ReportDir "agent-upgrade-report.json")
}

try {
  New-Item -ItemType Directory -Force -Path $InstallDir, $ReportDir | Out-Null
  $config = Read-AgentConfig
  if ([string]::IsNullOrWhiteSpace($Server)) {
    $Server = [string]$config.server
  }
  if ([string]::IsNullOrWhiteSpace($Server)) {
    throw "agent.json does not contain server"
  }

  Download-Artifact -Uri ($Server.TrimEnd("/") + "/install-agent.ps1") -Destination $InstallScriptPath
  Download-Artifact -Uri ($Server.TrimEnd("/") + "/preflight-agent.ps1") -Destination $PreflightScriptPath
  Download-Artifact -Uri ($Server.TrimEnd("/") + "/upgrade-agent.ps1") -Destination $UpgradeScriptPath
  Download-Artifact -Uri ($Server.TrimEnd("/") + "/uninstall-agent.ps1") -Destination $UninstallScriptPath
  $scriptRefreshStatus = "passed"

  Download-Artifact -Uri ($Server.TrimEnd("/") + "/agent/workstation-agent-windows-amd64.exe") -Destination $tempAgentPath
  $binaryRefreshStatus = "downloaded"

  $existing = Get-Service -Name $serviceName -ErrorAction SilentlyContinue
  if (-not $existing) {
    throw "WorkstationCFNAgent service was not found"
  }

  Stop-Service -Name $serviceName -Force
  $existing.WaitForStatus("Stopped", [TimeSpan]::FromSeconds(30))

  try {
    if (Test-Path $backupAgentPath) {
      Remove-Item -LiteralPath $backupAgentPath -Force
    }
    if (Test-Path $agentPath) {
      Move-Item -LiteralPath $agentPath -Destination $backupAgentPath -Force
    }
    Move-Item -LiteralPath $tempAgentPath -Destination $agentPath -Force
    $binaryRefreshStatus = "passed"

    Start-Service -Name $serviceName
    (Get-Service -Name $serviceName).WaitForStatus("Running", [TimeSpan]::FromSeconds(30))
    if (Test-Path $backupAgentPath) {
      Remove-Item -LiteralPath $backupAgentPath -Force
    }
  } catch {
    if ((Test-Path $backupAgentPath) -and -not (Test-Path $agentPath)) {
      Move-Item -LiteralPath $backupAgentPath -Destination $agentPath -Force
    }
    Start-Service -Name $serviceName -ErrorAction SilentlyContinue
    throw
  }
  $serviceRestartStatus = "passed"
  $upgradeResult = "passed"
} finally {
  if (Test-Path $tempAgentPath) {
    Remove-Item -LiteralPath $tempAgentPath -Force -ErrorAction SilentlyContinue
  }
  Write-UpgradeReport -Result $upgradeResult
}

if ($upgradeResult -ne "passed") {
  exit 1
}
