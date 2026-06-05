#Requires -Version 5.1
param(
  [Parameter(Mandatory = $true)]
  [string]$Server,
  [Parameter(Mandatory = $true)]
  [string]$Token,
  [ValidateSet("gpu", "npu", "cpu")]
  [string]$NodeType = "gpu",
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
$logDir = Split-Path -Parent $LogPath
$serviceName = "WorkstationCFNAgent"
$displayName = "WorkstationCFN Agent"
$startedAt = (Get-Date).ToUniversalTime().ToString("o")
$installResult = "failed"
$preflightStatus = "not_run"
$registrationStatus = "not_run"
$scriptRefreshStatus = "not_run"
$serviceStatus = "not_run"

function Download-Artifact {
  param([string]$Uri, [string]$Destination)
  Invoke-WebRequest -UseBasicParsing -Uri $Uri -OutFile $Destination
}

function Ensure-Directories {
  New-Item -ItemType Directory -Force -Path $InstallDir, $logDir, $ReportDir | Out-Null
}

function Write-InstallReport {
  param([string]$Result)
  $finishedAt = (Get-Date).ToUniversalTime().ToString("o")
  $payload = [pscustomobject]@{
    action = "install"
    result = $Result
    started_at = $startedAt
    finished_at = $finishedAt
    inputs = [pscustomobject]@{
      server = $Server
      node_type = $NodeType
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
      preflight = $preflightStatus
      registration = $registrationStatus
      script_refresh = $scriptRefreshStatus
      windows_service = $serviceStatus
    }
  }
  @(
    "# WorkstationCFN Agent Install Report",
    "",
    "Started at: $startedAt",
    "Finished at: $finishedAt",
    "Result: $Result",
    "",
    "## Inputs",
    "",
    "- Server: $Server",
    "- Node type: $NodeType",
    "- Install dir: $InstallDir",
    "- Config path: $ConfigPath",
    "- Log path: $LogPath",
    "- Report dir: $ReportDir",
    "- Install script: $InstallScriptPath",
    "- Preflight script: $PreflightScriptPath",
    "- Upgrade script: $UpgradeScriptPath",
    "- Uninstall script: $UninstallScriptPath",
    "",
    "## Checks",
    "",
    "- Preflight: $preflightStatus",
    "- Registration: $registrationStatus",
    "- Script refresh: $scriptRefreshStatus",
    "- Windows service: $serviceStatus",
    "",
    "## Evidence files",
    "",
    "- agent-install-report.md",
    "- agent-install-report.json"
  ) | Set-Content -Encoding UTF8 -Path (Join-Path $ReportDir "agent-install-report.md")
  $payload | ConvertTo-Json -Depth 6 | Set-Content -Encoding UTF8 -Path (Join-Path $ReportDir "agent-install-report.json")
}

function Upload-InstallReport {
  param(
    [string]$Phase,
    [string]$Status,
    [string]$Summary,
    [string]$Remediation
  )
  try {
    if ([string]::IsNullOrWhiteSpace($Server) -or [string]::IsNullOrWhiteSpace($Token)) {
      return
    }
    $payload = [pscustomobject]@{
      registration_token = $Token
      hostname = $env:COMPUTERNAME
      os_type = "windows"
      node_type = $NodeType
      phase = $Phase
      status = $Status
      summary = $Summary
      checks = @(
        [pscustomobject]@{ key = "preflight"; status = $preflightStatus; message = "preflight status" },
        [pscustomobject]@{ key = "registration"; status = $registrationStatus; message = "agent registration status" },
        [pscustomobject]@{ key = "script_refresh"; status = $scriptRefreshStatus; message = "maintenance scripts status" },
        [pscustomobject]@{ key = "windows_service"; status = $serviceStatus; message = "Windows service status" }
      )
      remediation = $Remediation
    }
    Invoke-RestMethod `
      -Method Post `
      -Uri ($Server.TrimEnd("/") + "/api/agent/v1/install-reports") `
      -ContentType "application/json" `
      -Body ($payload | ConvertTo-Json -Depth 8) | Out-Null
  } catch {
    # Report upload must not turn a local installation into a failed installation.
  }
}

try {
  Ensure-Directories
  Upload-InstallReport -Phase "install" -Status "running" -Summary "WorkstationCFN agent install started" -Remediation "Wait for install completion or inspect local evidence if the node does not register."
  Download-Artifact -Uri ($Server.TrimEnd("/") + "/install-agent.ps1") -Destination $InstallScriptPath
  Download-Artifact -Uri ($Server.TrimEnd("/") + "/preflight-agent.ps1") -Destination $PreflightScriptPath
  Download-Artifact -Uri ($Server.TrimEnd("/") + "/upgrade-agent.ps1") -Destination $UpgradeScriptPath
  Download-Artifact -Uri ($Server.TrimEnd("/") + "/uninstall-agent.ps1") -Destination $UninstallScriptPath
  Download-Artifact -Uri ($Server.TrimEnd("/") + "/agent/workstation-agent-windows-amd64.exe") -Destination $agentPath
  $scriptRefreshStatus = "passed"

  & powershell.exe -NoProfile -ExecutionPolicy Bypass -File $PreflightScriptPath -Server $Server -NodeType $NodeType -ConfigPath $ConfigPath -LogPath $LogPath -InstallDir $InstallDir -ReportDir $ReportDir
  $preflightStatus = "passed"

  & $agentPath --server $Server --token $Token --node-type $NodeType --config $ConfigPath --log-file $LogPath --once
  $registrationStatus = "passed"

  $binaryPath = ('"{0}" --config "{1}" --log-file "{2}"' -f $agentPath, $ConfigPath, $LogPath)
  $existing = Get-Service -Name $serviceName -ErrorAction SilentlyContinue
  if ($existing) {
    Stop-Service -Name $serviceName -Force -ErrorAction SilentlyContinue
    & sc.exe config $serviceName binPath= $binaryPath start= auto | Out-Null
  } else {
    New-Service -Name $serviceName -DisplayName $displayName -BinaryPathName $binaryPath -StartupType Automatic | Out-Null
  }
  & sc.exe description $serviceName "WorkstationCFN node agent" | Out-Null
  Start-Service -Name $serviceName
  $serviceStatus = "passed"
  $installResult = "passed"
} finally {
  Write-InstallReport -Result $installResult
  if ($installResult -eq "passed") {
    Upload-InstallReport -Phase "install" -Status "succeeded" -Summary "WorkstationCFN agent installed and service started" -Remediation "No remediation required."
  } else {
    Upload-InstallReport -Phase "install" -Status "failed" -Summary "WorkstationCFN agent install failed" -Remediation "Review local install evidence and rerun the install command after fixing failed checks."
  }
}

if ($installResult -ne "passed") {
  exit 1
}
