# JampD Windows Build Script
# Usage: .\build_windows.ps1 [arch]
# Example: .\build_windows.ps1 amd64

param(
    [string]$Arch = "amd64"
)

$ErrorActionPreference = "Stop"

$ProjectRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$OutputDir = "$ProjectRoot\build\windows-$Arch"
$ClientOutput = "$OutputDir\jampd.exe"
$ServerOutput = "$OutputDir\jampd-server.exe"

Write-Host "=== JampD Windows Build ===" -ForegroundColor Cyan
Write-Host "Architecture: $Arch" -ForegroundColor Yellow
Write-Host "Output directory: $OutputDir" -ForegroundColor Yellow

# Проверка Go
Write-Host "`n[1/4] Checking Go..." -ForegroundColor Cyan
$goVersion = go version
Write-Host "  $goVersion" -ForegroundColor Green

# Создание выходной директории
Write-Host "`n[2/4] Creating output directory..." -ForegroundColor Cyan
New-Item -ItemType Directory -Force -Path $OutputDir | Out-Null
Write-Host "  Created: $OutputDir" -ForegroundColor Green

# Сборка клиента
Write-Host "`n[3/4] Building client..." -ForegroundColor Cyan
$env:GOOS = "windows"
$env:GOARCH = $Arch
$env:CGO_ENABLED = "1"

go build -ldflags="-s -w" -o $ClientOutput ./cmd/jampd/
if ($LASTEXITCODE -ne 0) {
    Write-Host "ERROR: Client build failed" -ForegroundColor Red
    exit 1
}
Write-Host "  Client built: $ClientOutput" -ForegroundColor Green

# Сборка сервера
Write-Host "`n[4/4] Building server..." -ForegroundColor Cyan
go build -ldflags="-s -w" -o $ServerOutput ./cmd/jampd-server/
if ($LASTEXITCODE -ne 0) {
    Write-Host "ERROR: Server build failed" -ForegroundColor Red
    exit 1
}
Write-Host "  Server built: $ServerOutput" -ForegroundColor Green

# Очистка переменных
$env:GOOS = ""
$env:GOARCH = ""
$env:CGO_ENABLED = ""

Write-Host "`n=== Build Complete ===" -ForegroundColor Cyan
Write-Host "  Client: $ClientOutput" -ForegroundColor Green
Write-Host "  Server: $ServerOutput" -ForegroundColor Green
Write-Host "`nTo sign the binaries, run: .\sign.ps1" -ForegroundColor Yellow
