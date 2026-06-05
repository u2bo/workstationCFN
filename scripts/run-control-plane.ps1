param(
  [string]$Root,
  [string]$Binary,
  [string]$PublicDir,
  [int]$Port = 63382,
  [string]$DBPath = ""
)

$ErrorActionPreference = "Stop"

Set-Location $Root
$env:PORT = "$Port"
$env:WORKSTATION_ADDR = "0.0.0.0:$Port"
$env:WORKSTATION_PUBLIC_DIR = $PublicDir
if (-not [string]::IsNullOrWhiteSpace($DBPath)) {
  $env:WORKSTATION_DB = $DBPath
}

& $Binary
exit $LASTEXITCODE
