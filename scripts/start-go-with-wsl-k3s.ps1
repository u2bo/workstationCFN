param(
  [string]$Distro = "Ubuntu",
  [int]$Port = 63382,
  [int]$WaitTimeoutSeconds = 90
)

$ErrorActionPreference = "Stop"

$Root = Resolve-Path (Join-Path $PSScriptRoot "..")
$Npm = (Get-Command npm.cmd -ErrorAction Stop).Source

function Invoke-WslText {
  param(
    [Parameter(Mandatory = $true)]
    [string]$Command
  )

  $output = & wsl.exe -d $Distro -- sh -lc $Command
  if ($LASTEXITCODE -ne 0) {
    throw "wsl.exe command failed with exit code ${LASTEXITCODE}: $Command"
  }
  return (($output | Where-Object { -not [string]::IsNullOrWhiteSpace($_) }) -join "`n").Trim()
}

function Get-RequiredWslValue {
  param(
    [string]$Label,
    [string]$Command
  )

  $value = Invoke-WslText -Command $Command
  if ([string]::IsNullOrWhiteSpace($value)) {
    throw "Unable to read $Label from WSL distro '$Distro'."
  }
  return $value.Trim()
}

function Get-HealthData {
  param([object]$Response)

  if ($null -ne $Response.data) {
    return $Response.data
  }
  return $Response
}

Set-Location $Root

$k3sIP = Get-RequiredWslValue `
  -Label "k3s server IP" `
  -Command "ip -4 route get 1.1.1.1 | sed -n 's/.* src \([0-9.]*\).*/\1/p' | head -n 1"

$parsedIP = [System.Net.IPAddress]::None
if (-not [System.Net.IPAddress]::TryParse($k3sIP, [ref]$parsedIP)) {
  throw "Invalid k3s server IP read from WSL: $k3sIP"
}

$rawToken = Get-RequiredWslValue `
  -Label "k3s node token" `
  -Command "sudo cat /var/lib/rancher/k3s/server/node-token"
$token = (($rawToken -split "(`r`n|`n|`r)") | Where-Object { $_ -match "::server:" } | Select-Object -First 1).Trim()
if ([string]::IsNullOrWhiteSpace($token)) {
  throw "k3s node token was readable but did not look like a server join token."
}

$nodeName = Get-RequiredWslValue `
  -Label "k3s node name" `
  -Command "sudo k3s kubectl get nodes -o jsonpath='{.items[0].metadata.name}'"

$env:WORKSTATION_K3S_SERVER = "https://${k3sIP}:6443"
$env:WORKSTATION_K3S_TOKEN = $token
$env:WORKSTATION_K3S_NODE_NAME = $nodeName
$env:WORKSTATION_PORT = "$Port"

Write-Host "WSL k3s detected: server=$($env:WORKSTATION_K3S_SERVER), node=$nodeName, token=present(length $($token.Length))"
Write-Host "Restarting WorkstationCFN platform server at http://localhost:$Port ..."

& $Npm run "dev:background"
if ($LASTEXITCODE -ne 0) {
  exit $LASTEXITCODE
}

$healthUri = "http://127.0.0.1:$Port/healthz"
$deadline = (Get-Date).AddSeconds($WaitTimeoutSeconds)
$lastError = $null

while ((Get-Date) -lt $deadline) {
  try {
    $response = Invoke-RestMethod -Uri $healthUri -TimeoutSec 3
    $data = Get-HealthData -Response $response
    $k3s = $data.k3s_status
    if ($null -ne $k3s -and $k3s.has_join_token -eq $true) {
      Write-Host "Platform health is ready: status=$($data.status), k3s_status=$($k3s.status), server_url=$($k3s.server_url), has_join_token=$($k3s.has_join_token)"
      if ($k3s.status -ne "ready") {
        Write-Warning "Platform started with k3s metadata, but kubectl check is '$($k3s.status)': $($k3s.message)"
      }
      exit 0
    }
    $lastError = "healthz did not include k3s join token yet"
  } catch {
    $lastError = $_.Exception.Message
  }
  Start-Sleep -Seconds 2
}

throw "Platform server did not become ready at $healthUri within $WaitTimeoutSeconds seconds. Last error: $lastError"
