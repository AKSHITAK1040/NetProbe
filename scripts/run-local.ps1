$ErrorActionPreference = "Stop"

Set-Location $PSScriptRoot\..

Write-Host "Starting NetProbe services locally..."
Write-Host "1. service-registry"
Write-Host "2. health-check"
Write-Host "3. metrics-collector"
Write-Host "4. alert-manager"
Write-Host "5. api"
Write-Host "6. dashboard"
Write-Host "7. simulators"
Write-Host ""
Write-Host "Use 'scripts/spawn-simulators.ps1' to launch 20 simulated services."
