# PredictBall local dev launcher.
# Starts the Go API (:8080 + mock :8081) and the Angular UI (:4200) in separate
# windows. Run from the repo root:  .\dev-start.ps1
#
# Flags:
#   -Rebuild   rebuild the API binary before starting (default: reuse if present)
#   -ApiOnly   start only the API
#   -UiOnly    start only the UI

param(
    [switch]$Rebuild,
    [switch]$ApiOnly,
    [switch]$UiOnly
)

$ErrorActionPreference = 'Stop'
$root = $PSScriptRoot
$apiDir = Join-Path $root 'api'
$uiDir = Join-Path $root 'ui\predictball'

# Go may not be on PATH; resolve it from common install locations.
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    foreach ($candidate in @(
            "$env:USERPROFILE\go\bin\go.exe",
            'C:\Program Files\Go\bin\go.exe',
            'C:\Go\bin\go.exe',
            "$env:LOCALAPPDATA\Programs\Go\bin\go.exe")) {
        if (Test-Path $candidate) {
            $env:Path = "$(Split-Path $candidate);$env:Path"
            break
        }
    }
}

function Test-Port($port) {
    return [bool](Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue)
}

if (-not $UiOnly) {
    if (Test-Port 8080) {
        Write-Warning 'Port 8080 already in use — assuming the API is already running. Skipping.'
    } else {
        $exe = Join-Path $apiDir 'predictball-api.exe'
        if ($Rebuild -or -not (Test-Path $exe)) {
            Write-Host 'Building API...'
            Push-Location $apiDir
            & go build -o predictball-api.exe .
            Pop-Location
        }
        Write-Host 'Starting API on :8080 (mock :8081)...'
        Start-Process -FilePath $exe -WorkingDirectory $apiDir
    }
}

if (-not $ApiOnly) {
    if (Test-Port 4200) {
        Write-Warning 'Port 4200 already in use — assuming the UI is already running. Skipping.'
    } else {
        if (-not (Test-Path (Join-Path $uiDir 'node_modules'))) {
            Write-Host 'Installing UI dependencies (npm ci)...'
            Push-Location $uiDir
            npm ci
            Pop-Location
        }
        Write-Host 'Starting UI dev server on :4200...'
        Start-Process -FilePath 'cmd.exe' -ArgumentList '/k', 'npm start' -WorkingDirectory $uiDir
    }
}

Write-Host ''
Write-Host 'PredictBall is starting:'
Write-Host '  UI   -> http://localhost:4200   (log in, then open /basketball)'
Write-Host '  API  -> http://localhost:8080'
Write-Host '  Mock -> http://localhost:8081'