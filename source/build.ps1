# Builds ..\LineofSight.exe from main.go, embedding ..\LineofSight.html.
# Run from anywhere:  powershell -ExecutionPolicy Bypass -File build.ps1
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
Copy-Item ..\LineofSight.html .\LineofSight.html -Force
if (-not (Test-Path go.mod)) { go mod init lineofsight | Out-Null }
go build -trimpath -ldflags "-H windowsgui -s -w" -o ..\LineofSight.exe .
if ($LASTEXITCODE -ne 0) { throw "go build failed" }
Write-Host "Built $(Resolve-Path ..\LineofSight.exe)"
