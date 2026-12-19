# JampD Windows Code Signing Script
# Usage: .\sign.ps1 [certificate_path] [password]
# Example: .\sign.ps1 cert.pfx "password123"

param(
    [string]$CertPath = "",
    [string]$Password = ""
)

$ErrorActionPreference = "Stop"

$ProjectRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$BuildDir = "$ProjectRoot\build"

Write-Host "=== JampD Code Signing ===" -ForegroundColor Cyan

# Проверка параметров
if ($CertPath -eq "") {
    Write-Host "Usage: .\sign.ps1 [certificate.pfx] [password]" -ForegroundColor Yellow
    Write-Host "`nSkipping signing (no certificate provided)" -ForegroundColor Yellow
    Write-Host "To sign, you need a code signing certificate (.pfx)" -ForegroundColor Yellow
    exit 0
}

# Проверка существования сертификата
if (-not (Test-Path $CertPath)) {
    Write-Host "ERROR: Certificate not found: $CertPath" -ForegroundColor Red
    exit 1
}

# Поиск бинарников для подписи
$binaries = Get-ChildItem -Path $BuildDir -Recurse -Filter "*.exe" | Select-Object -ExpandProperty FullName

if ($binaries.Count -eq 0) {
    Write-Host "No .exe files found in $BuildDir" -ForegroundColor Yellow
    exit 0
}

Write-Host "Found $($binaries.Count) executable(s) to sign" -ForegroundColor Cyan

# Подпись каждого бинарника
foreach ($bin in $binaries) {
    Write-Host "`nSigning: $bin" -ForegroundColor Yellow

    # Использование signtool (требуется Windows SDK)
    $signtool = "${env:ProgramFiles(x86)}\Windows Kits\10\bin\x64\signtool.exe"

    if (Test-Path $signtool) {
        & $signtool sign /f $CertPath /p $Password /tr http://timestamp.sectigo.com /td sha256 /fd sha256 "$bin"
        if ($LASTEXITCODE -eq 0) {
            Write-Host "  Signed successfully" -ForegroundColor Green
        } else {
            Write-Host "  signtool failed, trying osslsigncode..." -ForegroundColor Yellow
            # Fallback на osslsigncode если доступен
            Write-Host "  ERROR: Signing failed" -ForegroundColor Red
        }
    } else {
        Write-Host "  signtool not found at: $signtool" -ForegroundColor Yellow
        Write-Host "  Install Windows SDK to enable signing" -ForegroundColor Yellow
    }
}

Write-Host "`n=== Signing Complete ===" -ForegroundColor Cyan
