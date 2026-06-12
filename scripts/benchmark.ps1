$ErrorActionPreference = "Stop"

param(
  [string]$BaseUrl = "http://localhost:8081",
  [int]$Iterations = 50
)

Set-Location $PSScriptRoot\..

$results = [System.Collections.Generic.List[object]]::new()
for ($i = 0; $i -lt $Iterations; $i++) {
  $sw = [System.Diagnostics.Stopwatch]::StartNew()
  Invoke-RestMethod "$BaseUrl/services" | Out-Null
  $sw.Stop()
  $results.Add([pscustomobject]@{ iteration = $i; latency_ms = [math]::Round($sw.Elapsed.TotalMilliseconds, 2) })
}
$results | ConvertTo-Json -Depth 4 | Out-File benchmarks\results.json -Encoding utf8
Write-Host "Wrote benchmarks/results.json"
