#Requires -Version 5.1

$ErrorActionPreference = "Continue"

$ControlPlaneUrl = if ($env:CONTROL_PLANE_URL) { $env:CONTROL_PLANE_URL } else { "http://localhost:63382" }
$WorkstationToken = if ($env:WORKSTATION_TOKEN) { $env:WORKSTATION_TOKEN } else { "" }
$L1RunDir = if ($env:L1_RUN_DIR) { $env:L1_RUN_DIR } else { "exports/l1-task-scheduling-$(Get-Date -Format yyyyMMdd-HHmmss)" }
$L1DryRun = if ($env:L1_DRY_RUN) { $env:L1_DRY_RUN } else { "0" }
$L1SubmitTask = if ($env:L1_SUBMIT_TASK) { $env:L1_SUBMIT_TASK } else { "0" }
$L1TaskTemplateId = if ($env:L1_TASK_TEMPLATE_ID) { $env:L1_TASK_TEMPLATE_ID } else { "ctpl_ocr_batch" }
$L1TaskName = if ($env:L1_TASK_NAME) { $env:L1_TASK_NAME } else { "l1-docker-scheduling-smoke" }
$L1TaskDeviceType = if ($env:L1_TASK_DEVICE_TYPE) { $env:L1_TASK_DEVICE_TYPE } else { "cpu" }
$L1TaskCpuCores = if ($env:L1_TASK_CPU_CORES) { [int]$env:L1_TASK_CPU_CORES } else { 1 }
$L1TaskMemoryGb = if ($env:L1_TASK_MEMORY_GB) { [int]$env:L1_TASK_MEMORY_GB } else { 1 }
$L1K3dClusterName = if ($env:L1_K3D_CLUSTER_NAME) { $env:L1_K3D_CLUSTER_NAME } else { "" }
$L1Kubeconfig = if ($env:L1_KUBECONFIG) { $env:L1_KUBECONFIG } else { "" }

if (-not [string]::IsNullOrWhiteSpace($L1Kubeconfig)) {
  $env:KUBECONFIG = $L1Kubeconfig
}

New-Item -ItemType Directory -Force -Path $L1RunDir | Out-Null

$ReportFile = Join-Path $L1RunDir "l1-task-scheduling-report.md"
$TaskPayloadFile = Join-Path $L1RunDir "compute-task-payload.json"
$TaskIdFile = Join-Path $L1RunDir "created-task-id.txt"

$script:PassCount = 0
$script:FailCount = 0
$script:SkipCount = 0
$script:WarnCount = 0

function Record-Pass {
  param([string]$Message)
  $script:PassCount += 1
  Write-Host "[PASS] $Message"
}

function Record-Fail {
  param([string]$Message)
  $script:FailCount += 1
  Write-Error "[FAIL] $Message"
}

function Record-Skip {
  param([string]$Message)
  $script:SkipCount += 1
  Write-Host "[SKIP] $Message"
}

function Record-Warn {
  param([string]$Message)
  $script:WarnCount += 1
  Write-Warning "[WARN] $Message"
}

function Write-CommandLine {
  param([string]$Display, [string]$Path)
  "`$ $Display`r`n" | Set-Content -Encoding UTF8 -Path $Path
}

function Capture-Command {
  param(
    [string]$Name,
    [string]$Display,
    [string[]]$Command
  )
  $output = Join-Path $L1RunDir $Name
  if ($L1DryRun -eq "1") {
    Write-CommandLine -Display $Display -Path $output
    Record-Skip "$Name dry-run"
    return
  }
  Write-CommandLine -Display $Display -Path $output
  $exe = $Command[0]
  $args = @()
  if ($Command.Count -gt 1) {
    $args = $Command[1..($Command.Count - 1)]
  }
  try {
    & $exe @args *>> $output
    $code = if ($null -ne $LASTEXITCODE) { $LASTEXITCODE } else { 0 }
    if ($code -eq 0) {
      Record-Pass $Name
    } else {
      Record-Fail "$Name exited with $code; see $output"
    }
  } catch {
    $_ | Out-String | Add-Content -Encoding UTF8 -Path $output
    Record-Fail "$Name failed; see $output"
  }
}

function Capture-OptionalCommand {
  param(
    [string]$Name,
    [string]$Display,
    [string[]]$Command
  )
  if ($L1DryRun -eq "1") {
    Capture-Command -Name $Name -Display $Display -Command $Command
    return
  }
  if (Get-Command $Command[0] -ErrorAction SilentlyContinue) {
    Capture-Command -Name $Name -Display $Display -Command $Command
  } else {
    "missing command: $($Command[0])" | Set-Content -Encoding UTF8 -Path (Join-Path $L1RunDir $Name)
    Record-Fail "$Name skipped; missing command: $($Command[0])"
  }
}

function Check-Dependencies {
  $output = Join-Path $L1RunDir "dependency-checks.txt"
  if ($L1DryRun -eq "1") {
    @(
      '$ Get-Command docker',
      '$ Get-Command k3d',
      '$ Get-Command kubectl',
      '$ Get-Command Invoke-WebRequest'
    ) | Set-Content -Encoding UTF8 -Path $output
    Record-Skip "dependency checks dry-run"
    return
  }

  try {
    '$ Get-Command docker' | Set-Content -Encoding UTF8 -Path $output
    Get-Command docker *>> $output
    '$ Get-Command k3d' | Add-Content -Encoding UTF8 -Path $output
    Get-Command k3d *>> $output
    '$ Get-Command kubectl' | Add-Content -Encoding UTF8 -Path $output
    Get-Command kubectl *>> $output
    '$ Get-Command Invoke-WebRequest' | Add-Content -Encoding UTF8 -Path $output
    Get-Command Invoke-WebRequest *>> $output
    Record-Pass "dependency-checks.txt"
  } catch {
    $_ | Out-String | Add-Content -Encoding UTF8 -Path $output
    Record-Fail "dependency-checks.txt failed; install Docker, k3d, kubectl and PowerShell web cmdlets for full L1 validation"
  }
}

function Capture-WebGet {
  param([string]$Name, [string]$Path, [switch]$Auth)
  $output = Join-Path $L1RunDir $Name
  $url = "$ControlPlaneUrl$Path"
  if ($Auth -and [string]::IsNullOrWhiteSpace($WorkstationToken)) {
    "WORKSTATION_TOKEN is empty; authenticated API check skipped: $Path" | Set-Content -Encoding UTF8 -Path $output
    Record-Skip "$Name requires WORKSTATION_TOKEN"
    return
  }
  if ($L1DryRun -eq "1") {
    Write-CommandLine -Display "Invoke-WebRequest -UseBasicParsing -Uri $url" -Path $output
    Record-Skip "$Name dry-run"
    return
  }
  try {
    $headers = @{}
    if ($Auth) {
      $headers["Authorization"] = "Bearer $WorkstationToken"
    }
    $response = Invoke-WebRequest -UseBasicParsing -Headers $headers -Uri $url
    $response.Content | Set-Content -Encoding UTF8 -Path $output
    Record-Pass $Name
  } catch {
    $_ | Out-String | Set-Content -Encoding UTF8 -Path $output
    Record-Fail "$Name failed; see $output"
  }
}

function Capture-WebPostJson {
  param([string]$Name, [string]$Path, [string]$BodyFile)
  $output = Join-Path $L1RunDir $Name
  $url = "$ControlPlaneUrl$Path"
  if ([string]::IsNullOrWhiteSpace($WorkstationToken)) {
    "WORKSTATION_TOKEN is empty; authenticated API check skipped: $Path" | Set-Content -Encoding UTF8 -Path $output
    Record-Skip "$Name requires WORKSTATION_TOKEN"
    return
  }
  if ($L1DryRun -eq "1") {
    Write-CommandLine -Display "Invoke-WebRequest -UseBasicParsing -Method POST -Uri $url -InFile $BodyFile" -Path $output
    Record-Skip "$Name dry-run"
    return
  }
  try {
    $headers = @{ Authorization = "Bearer $WorkstationToken" }
    $body = Get-Content -Raw -Path $BodyFile
    $response = Invoke-WebRequest -UseBasicParsing -Method POST -Headers $headers -ContentType "application/json" -Body $body -Uri $url
    $response.Content | Set-Content -Encoding UTF8 -Path $output
    Record-Pass $Name
  } catch {
    $_ | Out-String | Set-Content -Encoding UTF8 -Path $output
    Record-Fail "$Name failed; see $output"
  }
}

function Write-TaskPayload {
  $payload = @{
    name = $L1TaskName
    template_id = $L1TaskTemplateId
    scheduling_mode = "auto"
    priority = 50
    parameters = @{
      input_source = "/tmp/workstation-cfn/l1-input"
      output_dir = "/tmp/workstation-cfn/l1-output"
      language = "zh,en"
    }
    resource_request = @{
      device_type = $L1TaskDeviceType
      gpu_count = 0
      cpu_cores = $L1TaskCpuCores
      memory_gb = $L1TaskMemoryGb
    }
  }
  $payload | ConvertTo-Json -Depth 8 | Set-Content -Encoding UTF8 -Path $TaskPayloadFile
}

function Extract-TaskId {
  param([string]$ResponseFile)
  if (-not (Test-Path $ResponseFile)) {
    return ""
  }
  try {
    $json = Get-Content -Raw -Path $ResponseFile | ConvertFrom-Json
    if ($json.id) { return [string]$json.id }
    if ($json.data -and $json.data.id) { return [string]$json.data.id }
  } catch {
    return ""
  }
  return ""
}

function Run-K3dChecks {
  Capture-OptionalCommand -Name "docker-version.txt" -Display "docker version" -Command @("docker", "version")
  Capture-OptionalCommand -Name "k3d-clusters.txt" -Display "k3d cluster list" -Command @("k3d", "cluster", "list")
  if (-not [string]::IsNullOrWhiteSpace($L1K3dClusterName)) {
    Capture-OptionalCommand -Name "k3d-kubeconfig.txt" -Display "k3d kubeconfig get $L1K3dClusterName" -Command @("k3d", "kubeconfig", "get", $L1K3dClusterName)
  }
  Capture-OptionalCommand -Name "kubectl-nodes-wide.txt" -Display "kubectl get nodes -o wide" -Command @("kubectl", "get", "nodes", "-o", "wide")
  Capture-OptionalCommand -Name "kubectl-pods-all-wide.txt" -Display "kubectl get pods -A -o wide" -Command @("kubectl", "get", "pods", "-A", "-o", "wide")
  Capture-OptionalCommand -Name "kubectl-events-all.txt" -Display "kubectl get events -A --sort-by=.lastTimestamp" -Command @("kubectl", "get", "events", "-A", "--sort-by=.lastTimestamp")
}

function Run-ComputeTaskApiChecks {
  Write-TaskPayload
  Capture-WebGet -Name "api-compute-task-templates.json" -Path "/api/v1/compute-task-templates" -Auth
  Capture-WebGet -Name "api-compute-tasks-overview.json" -Path "/api/v1/compute-tasks/overview" -Auth
  Capture-WebGet -Name "api-compute-tasks-before.json" -Path "/api/v1/compute-tasks" -Auth
  Capture-WebGet -Name "api-compute-reservations-before.json" -Path "/api/v1/compute-reservations" -Auth
  Capture-WebPostJson -Name "api-compute-task-validate.json" -Path "/api/v1/compute-tasks/validate" -BodyFile $TaskPayloadFile

  if ($L1SubmitTask -ne "1") {
    "L1_SUBMIT_TASK is not 1; task creation skipped." | Set-Content -Encoding UTF8 -Path (Join-Path $L1RunDir "api-compute-task-create.json")
    Record-Skip "api-compute-task-create.json disabled by L1_SUBMIT_TASK=$L1SubmitTask"
    return
  }

  Capture-WebPostJson -Name "api-compute-task-create.json" -Path "/api/v1/compute-tasks" -BodyFile $TaskPayloadFile
  $taskId = Extract-TaskId -ResponseFile (Join-Path $L1RunDir "api-compute-task-create.json")
  $taskId | Set-Content -Encoding UTF8 -Path $TaskIdFile
  if ([string]::IsNullOrWhiteSpace($taskId)) {
    Record-Warn "created task id was not found; detail/log checks skipped"
    return
  }
  Capture-WebGet -Name "api-compute-task-detail.json" -Path "/api/v1/compute-tasks/$taskId" -Auth
  Capture-WebGet -Name "api-compute-task-logs.json" -Path "/api/v1/compute-tasks/$taskId/logs?tail=200" -Auth
  Capture-WebGet -Name "api-compute-reservations-after.json" -Path "/api/v1/compute-reservations" -Auth
  Capture-WebGet -Name "api-compute-tasks-after.json" -Path "/api/v1/compute-tasks" -Auth
}

function Write-Report {
  $tokenStatus = if ([string]::IsNullOrWhiteSpace($WorkstationToken)) { "not provided" } else { "provided" }
  $clusterName = if ([string]::IsNullOrWhiteSpace($L1K3dClusterName)) { "not specified" } else { $L1K3dClusterName }
  @"
# WorkstationCFN L1 Docker Task Scheduling Acceptance Report

Generated at: $(Get-Date -Format o)

## Scope

This is an L1 simulated acceptance run for local Docker/k3d task scheduling validation.

- It does not replace real Linux worker acceptance.
- It does not validate real GPU/NPU scheduling.
- It does not prove physical multi-node networking, drivers, device plugins, storage mounts, or offline delivery.

## Inputs

- Control plane URL: $ControlPlaneUrl
- Output directory: $L1RunDir
- Dry run: $L1DryRun
- Submit task: $L1SubmitTask
- Task template: $L1TaskTemplateId
- Task name: $L1TaskName
- Device type: $L1TaskDeviceType
- k3d cluster name: $clusterName
- kubeconfig: $($env:KUBECONFIG)
- WORKSTATION_TOKEN: $tokenStatus

## Summary

- Passed: $script:PassCount
- Failed: $script:FailCount
- Skipped: $script:SkipCount
- Warnings: $script:WarnCount

## Evidence

- dependency-checks.txt
- healthz.json
- docker-version.txt
- k3d-clusters.txt
- kubectl-nodes-wide.txt
- kubectl-pods-all-wide.txt
- kubectl-events-all.txt
- compute-task-payload.json
- api-compute-task-templates.json
- api-compute-tasks-overview.json
- api-compute-task-validate.json
- api-compute-task-create.json
- api-compute-task-detail.json
- api-compute-task-logs.json
- api-compute-reservations-before.json
- api-compute-reservations-after.json

## Decision Guidance

- L1 Go: dependency checks, control-plane health, k3d/kubectl, task templates, and scheduling validation pass. If L1_SUBMIT_TASK=1, task detail, logs, and reservation snapshots are readable after creation.
- L1 No-Go: the control plane is unreachable, k3d/kubectl is unavailable, scheduling validation fails unexpectedly, or a created task cannot be read.
"@ | Set-Content -Encoding UTF8 -Path $ReportFile
}

Check-Dependencies
Capture-WebGet -Name "healthz.json" -Path "/healthz"
Run-K3dChecks
Run-ComputeTaskApiChecks
Write-Report

Write-Host "L1 task scheduling report written to $ReportFile"

if ($script:FailCount -gt 0) {
  exit 1
}
