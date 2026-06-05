param(
  [ValidateSet("control-plane", "agent")]
  [string]$Role = "agent",
  [string]$ControlPlaneUrl = "http://localhost:63382",
  [int]$Port = 63382,
  [string]$PrecheckReportDir = "exports\p0-windows-preflight-$(Get-Date -Format yyyyMMdd-HHmmss)"
)

$ErrorActionPreference = "Continue"

New-Item -ItemType Directory -Force $PrecheckReportDir | Out-Null

$PassCount = 0
$FailCount = 0
$WarnCount = 0

function Record-Pass {
  param([string]$Message)
  $script:PassCount += 1
  Write-Host "[PASS] $Message"
}

function Record-Fail {
  param([string]$Message)
  $script:FailCount += 1
  Write-Host "[FAIL] $Message"
}

function Record-Warn {
  param([string]$Message)
  $script:WarnCount += 1
  Write-Host "[WARN] $Message"
}

function Save-Text {
  param([string]$Name, [string]$Content)
  $Content | Out-File -Encoding UTF8 (Join-Path $PrecheckReportDir $Name)
}

function Invoke-Capture {
  param(
    [string]$Name,
    [string]$CommandText,
    [scriptblock]$ScriptBlock,
    [switch]$Optional
  )
  $File = Join-Path $PrecheckReportDir $Name
  try {
    "$ $CommandText`n" | Out-File -Encoding UTF8 $File
    & $ScriptBlock *>> $File
    if ($LASTEXITCODE -and $LASTEXITCODE -ne 0) {
      if ($Optional) {
        Record-Warn "$Name exited with $LASTEXITCODE"
      } else {
        Record-Fail "$Name exited with $LASTEXITCODE"
      }
    } else {
      Record-Pass $Name
    }
  } catch {
    $_ | Out-File -Encoding UTF8 -Append $File
    if ($Optional) {
      Record-Warn "$Name failed: $($_.Exception.Message)"
    } else {
      Record-Fail "$Name failed: $($_.Exception.Message)"
    }
  }
}

Invoke-Capture -Name "computer-info.txt" -CommandText "Get-ComputerInfo" -ScriptBlock {
  Get-ComputerInfo
} -Optional

Invoke-Capture -Name "os.txt" -CommandText "Get-CimInstance Win32_OperatingSystem" -ScriptBlock {
  Get-CimInstance Win32_OperatingSystem
} -Optional

Invoke-Capture -Name "disk.txt" -CommandText "Get-PSDrive -PSProvider FileSystem" -ScriptBlock {
  Get-PSDrive -PSProvider FileSystem
} -Optional

$Uri = [Uri]$ControlPlaneUrl
$TargetHost = $Uri.Host
$TargetPort = if ($Uri.Port -gt 0) { $Uri.Port } else { $Port }

Invoke-Capture -Name "control-plane-port.txt" -CommandText "Test-NetConnection $TargetHost -Port $TargetPort" -ScriptBlock {
  Test-NetConnection $TargetHost -Port $TargetPort
} -Optional

if ($Role -eq "control-plane") {
  Invoke-Capture -Name "local-port.txt" -CommandText "Test-NetConnection 127.0.0.1 -Port $Port" -ScriptBlock {
    Test-NetConnection 127.0.0.1 -Port $Port
  } -Optional

  Invoke-Capture -Name "healthz.json" -CommandText "Invoke-WebRequest $ControlPlaneUrl/healthz" -ScriptBlock {
    Invoke-WebRequest -UseBasicParsing "$ControlPlaneUrl/healthz" | Select-Object -ExpandProperty Content
  } -Optional

  Invoke-Capture -Name "workstation-cfn-control-plane-task.txt" -CommandText "Get-ScheduledTask -TaskName 'WorkstationCFN Control Plane'" -ScriptBlock {
    Get-ScheduledTask -TaskName "WorkstationCFN Control Plane"
  } -Optional
}

if ($Role -eq "agent") {
  Invoke-Capture -Name "workstation-cfn-agent-service.txt" -CommandText "Get-Service -Name 'WorkstationCFNAgent'" -ScriptBlock {
    Get-Service -Name "WorkstationCFNAgent"
  } -Optional

  Invoke-Capture -Name "workstation-cfn-agent-service-detail.txt" -CommandText "Get-CimInstance Win32_Service -Filter `"Name='WorkstationCFNAgent'`"" -ScriptBlock {
    Get-CimInstance Win32_Service -Filter "Name='WorkstationCFNAgent'" | Format-List *
  } -Optional

  Invoke-Capture -Name "agent-config.txt" -CommandText "Get-Content `$env:ProgramData\WorkstationCFN\agent.json" -ScriptBlock {
    Get-Content "$env:ProgramData\WorkstationCFN\agent.json"
  } -Optional

  Invoke-Capture -Name "agent-log-tail.txt" -CommandText "Get-Content `$env:ProgramData\WorkstationCFN\logs\agent.log -Tail 200" -ScriptBlock {
    Get-Content "$env:ProgramData\WorkstationCFN\logs\agent.log" -Tail 200
  } -Optional
}

Invoke-Capture -Name "docker-version.txt" -CommandText "docker version" -ScriptBlock {
  docker version
} -Optional

Invoke-Capture -Name "kubectl-nodes-wide.txt" -CommandText "kubectl get nodes -o wide" -ScriptBlock {
  kubectl get nodes -o wide
} -Optional

# 失败项
$Report = "# WorkstationCFN Windows P0 preflight report`n"
$Report += "`nGenerated at: $(Get-Date -Format o)`n"
$Report += "`n## Input`n"
$Report += "`n- Role: $Role"
$Report += "`n- Control plane URL: $ControlPlaneUrl"
$Report += "`n- Port: $Port"
$Report += "`n- Report directory: $PrecheckReportDir`n"
$Report += "`n## Summary`n"
$Report += "`n- Pass count: $PassCount"
$Report += "`n- Failure count: $FailCount"
$Report += "`n- Warning count: $WarnCount`n"
$Report += "`n## Evidence files`n"
$Report += "`n- computer-info.txt"
$Report += "`n- os.txt"
$Report += "`n- disk.txt"
$Report += "`n- control-plane-port.txt"
$Report += "`n- local-port.txt"
$Report += "`n- healthz.json"
$Report += "`n- workstation-cfn-control-plane-task.txt"
$Report += "`n- workstation-cfn-agent-service.txt"
$Report += "`n- workstation-cfn-agent-service-detail.txt"
$Report += "`n- agent-config.txt"
$Report += "`n- agent-log-tail.txt"
$Report += "`n- docker-version.txt"
$Report += "`n- kubectl-nodes-wide.txt`n"
$Report += "`n## Decision`n"
$Report += "`nContinue Windows control-plane install or Windows Agent onboarding only when failure count is 0."

Save-Text -Name "p0-windows-preflight-report.md" -Content $Report
Write-Host "Windows P0 preflight report written to $PrecheckReportDir"

if ($FailCount -gt 0) {
  exit 1
}
