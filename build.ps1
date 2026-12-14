$ErrorActionPreference = "Stop"

$RepoRoot = $PSScriptRoot
$DistDir = Join-Path $RepoRoot "dist"
$DaemonDir = Join-Path $RepoRoot "daemon"
$CrateDir = Join-Path $RepoRoot "crates\panj-desktop"

Write-Host "[1/4] Stopping running Panj processes..." -ForegroundColor Yellow
Get-Process -Name "Panj*", "panjd*" -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Milliseconds 300

New-Item -ItemType Directory -Path $DistDir -Force | Out-Null

Write-Host "[2/4] Building Go daemon (panjd.exe)..." -ForegroundColor Yellow
Push-Location $DaemonDir
try {
    & go build -trimpath -ldflags="-s -w -H=windowsgui -buildid=" -o panjd.exe ./cmd/panjd
    if ($LASTEXITCODE -ne 0) { throw "go build panjd failed with exit code $LASTEXITCODE" }
    Copy-Item (Join-Path $DaemonDir "panjd.exe") (Join-Path $DistDir "panjd.exe") -Force
} finally {
    Pop-Location
}

Write-Host "[3/4] Building Rust desktop app (Panj.exe)..." -ForegroundColor Yellow
Push-Location $CrateDir
try {
    & cargo build --release
    if ($LASTEXITCODE -ne 0) { throw "cargo build panj-desktop failed with exit code $LASTEXITCODE" }
    $RustExe = Join-Path $CrateDir "target\release\panj-desktop.exe"
    if (-not (Test-Path $RustExe)) { throw "Missing release binary at $RustExe" }
    Copy-Item $RustExe (Join-Path $DistDir "Panj.exe") -Force

    $Loader = Get-ChildItem (Join-Path $CrateDir "target\release\build") -Filter "WebView2Loader.dll" -Recurse -ErrorAction SilentlyContinue |
        Where-Object { $_.FullName -match "\\x64\\" } |
        Select-Object -First 1
    if (-not $Loader) {
        $Loader = Get-ChildItem (Join-Path $CrateDir "target\release\build") -Filter "WebView2Loader.dll" -Recurse -ErrorAction SilentlyContinue |
            Select-Object -First 1
    }
    if (-not $Loader) { throw "WebView2Loader.dll not found in Cargo release build output" }
    Copy-Item $Loader.FullName (Join-Path $DistDir "WebView2Loader.dll") -Force
} finally {
    Pop-Location
}

Write-Host "[4/4] Staging Panj UI assets into dist\ui..." -ForegroundColor Yellow
$DistUi = Join-Path $DistDir "ui"
if (Test-Path $DistUi) { Remove-Item $DistUi -Recurse -Force }
New-Item -ItemType Directory -Path $DistUi -Force | Out-Null
Copy-Item (Join-Path $RepoRoot "ui\app") (Join-Path $DistUi "app") -Recurse -Force
Copy-Item (Join-Path $RepoRoot "ui\matte-material") (Join-Path $DistUi "matte-material") -Recurse -Force

$PanjExe = Join-Path $DistDir "Panj.exe"
$PanjSizeMB = [math]::Round((Get-Item $PanjExe).Length / 1MB, 2)
$DaemonSizeMB = [math]::Round((Get-Item (Join-Path $DistDir "panjd.exe")).Length / 1MB, 2)
Write-Host "Built successfully:" -ForegroundColor Green
Write-Host "  Panj.exe : $PanjExe ($PanjSizeMB MB)"
Write-Host "  panjd.exe: $(Join-Path $DistDir 'panjd.exe') ($DaemonSizeMB MB)"
