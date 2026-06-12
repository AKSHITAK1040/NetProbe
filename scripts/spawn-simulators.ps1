$ErrorActionPreference = "Stop"

param(
  [int]$Count = 20,
  [int]$BasePort = 8100
)

Set-Location $PSScriptRoot\..

for ($i = 0; $i -lt $Count; $i++) {
  $port = $BasePort + $i
  $env:SERVICE_ID = "sim-$port"
  $env:SERVICE_NAME = "simulated-service-$i"
  $env:SERVICE_PORT = "$port"
  Start-Process -WindowStyle Hidden -WorkingDirectory (Get-Location) -FilePath "go" -ArgumentList "run", "./services/simulator"
}
