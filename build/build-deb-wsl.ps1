# JampD Server — Сборка deb-пакета через WSL
# Запускать из PowerShell в Windows

$ErrorActionPreference = "Stop"

Write-Host "=== JampD Server — WSL Deb Builder ===" -ForegroundColor Cyan
Write-Host ""

# Проверка WSL
Write-Host "[1/6] Checking WSL..." -ForegroundColor Yellow
$wslDistros = wsl --list --quiet 2>$null
if ($LASTEXITCODE -ne 0 -or -not $wslDistros) {
    Write-Host "ERROR: WSL is not installed or no distributions found" -ForegroundColor Red
    Write-Host "Install WSL: wsl --install" -ForegroundColor Yellow
    exit 1
}
Write-Host "  ✓ WSL is available" -ForegroundColor Green

# Определение дистрибутива
Write-Host "[2/6] Detecting WSL distribution..." -ForegroundColor Yellow
$defaultDistro = wsl --list --quiet | Select-Object -First 1
if (-not $defaultDistro) {
    Write-Host "ERROR: No WSL distribution found" -ForegroundColor Red
    exit 1
}
Write-Host "  Using: $defaultDistro" -ForegroundColor Green

# Проверка Go в WSL
Write-Host "[3/6] Checking Go in WSL..." -ForegroundColor Yellow
$goVersion = wsl -d $defaultDistro go version 2>$null
if ($LASTEXITCODE -ne 0) {
    Write-Host "  Installing Go in WSL..." -ForegroundColor Yellow
    wsl -d $defaultDistro sudo apt-get update -qq > $null 2>&1
    wsl -d $defaultDistro sudo apt-get install -y -qq golang-go > $null 2>&1
    Write-Host "  ✓ Go installed" -ForegroundColor Green
} else {
    Write-Host "  $goVersion" -ForegroundColor Green
}

# Проверка build-инструментов
Write-Host "[4/6] Checking build tools in WSL..." -ForegroundColor Yellow
$hasDebuild = wsl -d $defaultDistro which debuild 2>$null
if (-not $hasDebuild) {
    Write-Host "  Installing build tools in WSL..." -ForegroundColor Yellow
    wsl -d $defaultDistro sudo apt-get install -y -qq build-essential devscripts debhelper dh-make > $null 2>&1
    Write-Host "  ✓ Build tools installed" -ForegroundColor Green
} else {
    Write-Host "  ✓ Build tools available" -ForegroundColor Green
}

# Копирование проекта в WSL
Write-Host "[5/6] Copying project to WSL..." -ForegroundColor Yellow
$projectPath = Split-Path -Parent $MyInvocation.MyCommand.Path
$wslProjectPath = "/home/$defaultDistro/jampd-server-0.1.0-1"

# Копируем в WSL (в ext4 — быстрее)
wsl -d $defaultDistro rm -rf "$wslProjectPath" > $null 2>&1
wsl -d $defaultDistro mkdir -p /home > $null 2>&1

# Копируем через cat (надёжно)
$files = Get-ChildItem -Path $projectPath -Recurse -File | Where-Object {
    $_.FullName -notmatch '\\\\(git|build|jampd\.exe|jampd-server\.exe)' -and
    $_.Extension -ne '.log'
}

foreach ($file in $files) {
    $relativePath = $file.FullName.Substring($projectPath.Length + 1)
    $wslFilePath = "$wslProjectPath/$relativePath"
    $wslDir = Split-Path $wslFilePath -Parent
    wsl -d $defaultDistro mkdir -p "$wslDir" > $null 2>&1
    Copy-Item -Path $file.FullName -Destination $wslFilePath -Force
}

Write-Host "  ✓ Project copied to WSL: $wslProjectPath" -ForegroundColor Green

# Сборка deb-пакета
Write-Host "[6/6] Building deb package in WSL..." -ForegroundColor Yellow
Write-Host "  This may take a few minutes..." -ForegroundColor Gray
Write-Host ""

$buildOutput = wsl -d $defaultDistro bash -c @"
cd $wslProjectPath/debian
debuild -us -uc -b 2>&1
"@

if ($LASTEXITCODE -eq 0) {
    # Находим собранный пакет
    $debFile = wsl -d $defaultDistro ls -1t "$wslProjectPath"/*.deb 2>$null | Select-Object -First 1
    if ($debFile) {
        # Копируем результат обратно в Windows
        $outputDir = "$projectPath\output"
        New-Item -ItemType Directory -Force -Path $outputDir | Out-Null

        $debName = Split-Path $debFile -Leaf
        $outputPath = "$outputDir\$debName"

        wsl -d $defaultDistro cp "$debFile" "/mnt/c$($outputPath.Replace('C:\', '').Replace('\', '/'))" 2>$null

        if (Test-Path $outputPath) {
            $size = (Get-Item $outputPath).Length
            $sizeMB = [math]::Round($size / 1MB, 2)

            Write-Host ""
            Write-Host "=== Build Complete ===" -ForegroundColor Green
            Write-Host ""
            Write-Host "Package: $debName" -ForegroundColor Cyan
            Write-Host "Size:    ${sizeMB} MB" -ForegroundColor Cyan
            Write-Host "Path:    $outputPath" -ForegroundColor Cyan
            Write-Host ""
            Write-Host "Install on Ubuntu:" -ForegroundColor Yellow
            Write-Host "  sudo dpkg -i $outputPath" -ForegroundColor White
            Write-Host ""
            Write-Host "Or use quick install:" -ForegroundColor Yellow
            Write-Host "  sudo bash build/install-jampd.sh" -ForegroundColor White
        } else {
            Write-Host "ERROR: Package not found in WSL" -ForegroundColor Red
            exit 1
        }
    } else {
        Write-Host "ERROR: Build failed - no .deb file found" -ForegroundColor Red
        Write-Host ""
        Write-Host "Build output:" -ForegroundColor Red
        Write-Host $buildOutput
        exit 1
    }
} else {
    Write-Host ""
    Write-Host "ERROR: Build failed" -ForegroundColor Red
    Write-Host ""
    Write-Host "Build output:" -ForegroundColor Red
    Write-Host $buildOutput
    exit 1
}
