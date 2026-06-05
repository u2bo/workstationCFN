#Requires -Version 5.1
param(
  [string]$InstallDir = "C:\ProgramData\WorkstationCFN",
  [string]$ConfigPath = "C:\ProgramData\WorkstationCFN\agent.json",
  [string]$LogPath = "C:\ProgramData\WorkstationCFN\logs\agent.log",
  [string]$ReportDir = "C:\ProgramData\WorkstationCFN\install-evidence",
  [bool]$PreserveConfig = $true,
  [bool]$FullCleanup = $false,
  [string]$InstallScriptPath = "C:\ProgramData\WorkstationCFN\install-agent.ps1",
  [string]$PreflightScriptPath = "C:\ProgramData\WorkstationCFN\preflight-agent.ps1",
  [string]$UpgradeScriptPath = "C:\ProgramData\WorkstationCFN\upgrade-agent.ps1",
  [string]$UninstallScriptPath = "C:\ProgramData\WorkstationCFN\uninstall-agent.ps1"
)

$ErrorActionPreference = "Stop"
$serviceName = "WorkstationCFNAgent"
$agentPath = Join-Path $InstallDir "workstation-agent-windows-amd64.exe"
$startedAt = (Get-Date).ToUniversalTime().ToString("o")
$uninstallResult = "failed"
$serviceStatus = "not_run"
$configStatus = "preserved"
$scriptStatus = "preserved"

function Write-UninstallReport {
  param([string]$Result)
  $finishedAt = (Get-Date).ToUniversalTime().ToString("o")
  $payload = [pscustomobject]@{
    action = "uninstall"
    result = $Result
    started_at = $startedAt
    finished_at = $finishedAt
    inputs = [pscustomobject]@{
      install_dir = $InstallDir
      config_path = $ConfigPath
      log_path = $LogPath
      report_dir = $ReportDir
      preserve_config = $PreserveConfig
      full_cleanup = $FullCleanup
      upgrade_script = $UpgradeScriptPath
      uninstall_script = $UninstallScriptPath
    }
    checks = [pscustomobject]@{
      windows_service = $serviceStatus
      config_cleanup = $configStatus
      local_scripts = $scriptStatus
    }
  }
  New-Item -ItemType Directory -Force -Path $ReportDir | Out-Null
  @(
    "# WorkstationCFN Agent Uninstall Report",
    "",
    "Started at: $startedAt",
    "Finished at: $finishedAt",
    "Result: $Result",
    "",
    "## Inputs",
    "",
    "- Install dir: $InstallDir",
    "- Config path: $ConfigPath",
    "- Log path: $LogPath",
    "- Report dir: $ReportDir",
    "- Preserve config: $PreserveConfig",
    "- Full cleanup: $FullCleanup",
    "",
    "## Checks",
    "",
    "- Windows service: $serviceStatus",
    "- Config cleanup: $configStatus",
    "- Local maintenance scripts: $scriptStatus",
    "",
    "## Evidence files",
    "",
    "- agent-uninstall-report.md",
    "- agent-uninstall-report.json"
  ) | Set-Content -Encoding UTF8 -Path (Join-Path $ReportDir "agent-uninstall-report.md")
  $payload | ConvertTo-Json -Depth 6 | Set-Content -Encoding UTF8 -Path (Join-Path $ReportDir "agent-uninstall-report.json")
}

try {
  $existing = Get-Service -Name $serviceName -ErrorAction SilentlyContinue
  if ($existing) {
    Stop-Service -Name $serviceName -Force -ErrorAction SilentlyContinue
    & sc.exe delete $serviceName | Out-Null
    $serviceStatus = "removed"
  } else {
    $serviceStatus = "not_found"
  }

  Remove-Item -Force -ErrorAction SilentlyContinue $agentPath

  if (-not $PreserveConfig) {
    Remove-Item -Force -ErrorAction SilentlyContinue $ConfigPath
    $configStatus = "removed"
  }

  if ($FullCleanup) {
    Remove-Item -Force -ErrorAction SilentlyContinue $LogPath
    Remove-Item -Force -ErrorAction SilentlyContinue $InstallScriptPath, $PreflightScriptPath, $UpgradeScriptPath, $UninstallScriptPath
    $scriptStatus = "removed"
  }

  $uninstallResult = "passed"
} finally {
  Write-UninstallReport -Result $uninstallResult
}

if ($uninstallResult -ne "passed") {
  exit 1
}
