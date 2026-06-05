#Requires -Version 5.1
param(
  [Parameter(Mandatory = $true)]
  [string]$Server,
  [ValidateSet("gpu", "npu", "cpu")]
  [string]$NodeType = "gpu",
  [string]$ConfigPath = "C:\ProgramData\WorkstationCFN\agent.json",
  [string]$LogPath = "C:\ProgramData\WorkstationCFN\logs\agent.log",
  [string]$InstallDir = "C:\ProgramData\WorkstationCFN",
  [string]$ReportDir = "C:\ProgramData\WorkstationCFN\install-evidence"
)

$ErrorActionPreference = "Stop"

function Test-IsAdministrator {
  $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
  $principal = New-Object Security.Principal.WindowsPrincipal($identity)
  return $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
}

function Add-Check {
  param(
    [System.Collections.Generic.List[object]]$Checks,
    [string]$Name,
    [string]$Status,
    [string]$Message
  )
  $Checks.Add([pscustomobject]@{
      name    = $Name
      status  = $Status
      message = $Message
    }) | Out-Null
}

function Test-WritableDirectory {
  param([string]$Path)
  New-Item -ItemType Directory -Force -Path $Path | Out-Null
  $probe = Join-Path $Path ".workstation-cfn-write-test"
  Set-Content -Encoding UTF8 -Path $probe -Value "ok"
  Remove-Item -Force $probe
}

$checks = New-Object 'System.Collections.Generic.List[object]'
$result = "passed"
$startedAt = (Get-Date).ToUniversalTime().ToString("o")
$configDir = Split-Path -Parent $ConfigPath
$logDir = Split-Path -Parent $LogPath

New-Item -ItemType Directory -Force -Path $ReportDir | Out-Null

if (Test-IsAdministrator) {
  Add-Check -Checks $checks -Name "administrator" -Status "passed" -Message "Running as administrator"
} else {
  Add-Check -Checks $checks -Name "administrator" -Status "failed" -Message "Run PowerShell as administrator"
  $result = "failed"
}

try {
  Test-WritableDirectory -Path $InstallDir
  Test-WritableDirectory -Path $configDir
  Test-WritableDirectory -Path $logDir
  Test-WritableDirectory -Path $ReportDir
  Add-Check -Checks $checks -Name "programdata" -Status "passed" -Message "C:\ProgramData\WorkstationCFN paths are writable"
} catch {
  Add-Check -Checks $checks -Name "programdata" -Status "failed" -Message $_.Exception.Message
  $result = "failed"
}

try {
  Get-Service -Name "LanmanServer" -ErrorAction Stop | Out-Null
  Add-Check -Checks $checks -Name "service-manager" -Status "passed" -Message "Get-Service is available"
} catch {
  Add-Check -Checks $checks -Name "service-manager" -Status "failed" -Message "Get-Service could not query local services"
  $result = "failed"
}

try {
  & sc.exe query type= service | Out-Null
  Add-Check -Checks $checks -Name "sc-exe" -Status "passed" -Message "sc.exe is available"
} catch {
  Add-Check -Checks $checks -Name "sc-exe" -Status "failed" -Message "sc.exe is unavailable"
  $result = "failed"
}

try {
  $health = Invoke-WebRequest -UseBasicParsing -Uri ($Server.TrimEnd("/") + "/healthz") -TimeoutSec 10
  $health.Content | Set-Content -Encoding UTF8 -Path (Join-Path $ReportDir "control-plane-healthz.json")
  Add-Check -Checks $checks -Name "control-plane-healthz" -Status "passed" -Message "Invoke-WebRequest reached /healthz"
} catch {
  $_.Exception.Message | Set-Content -Encoding UTF8 -Path (Join-Path $ReportDir "control-plane-healthz.err")
  Add-Check -Checks $checks -Name "control-plane-healthz" -Status "failed" -Message $_.Exception.Message
  $result = "failed"
}

$finishedAt = (Get-Date).ToUniversalTime().ToString("o")
$report = [pscustomobject]@{
  action = "preflight"
  result = $result
  started_at = $startedAt
  finished_at = $finishedAt
  inputs = [pscustomobject]@{
    server = $Server
    node_type = $NodeType
    install_dir = $InstallDir
    config_path = $ConfigPath
    log_path = $LogPath
    report_dir = $ReportDir
  }
  checks = $checks
}

@(
  "# WorkstationCFN Agent Preflight Report",
  "",
  "Started at: $startedAt",
  "Finished at: $finishedAt",
  "Result: $result",
  "",
  "## Inputs",
  "",
  "- Server: $Server",
  "- Node type: $NodeType",
  "- Install dir: $InstallDir",
  "- Config path: $ConfigPath",
  "- Log path: $LogPath",
  "- Report dir: $ReportDir",
  "",
  "## Checks",
  ""
) + ($checks | ForEach-Object { "- $($_.name): $($_.status) - $($_.message)" }) |
  Set-Content -Encoding UTF8 -Path (Join-Path $ReportDir "agent-preflight-report.md")

$report | ConvertTo-Json -Depth 6 | Set-Content -Encoding UTF8 -Path (Join-Path $ReportDir "agent-preflight-report.json")

if ($result -ne "passed") {
  exit 1
}
