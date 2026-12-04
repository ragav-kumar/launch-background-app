# Builds background_app.exe in this folder. Requires Go 1.21+ (https://go.dev/dl/).
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    $env:GOOS = 'windows'; $env:GOARCH = 'amd64'
    go build -ldflags "-H=windowsgui -s -w" -o background_app.exe .
    Write-Host "Built $PSScriptRoot\background_app.exe"
} finally { Pop-Location }
