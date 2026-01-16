# V2raySignted Windows Build Script

param(
    [switch]$Clean,
    [switch]$Release,
    [string]$Target = "x86_64-pc-windows-msvc"
)

# Configuration
$ProjectRoot = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$BuildDir = Join-Path $ProjectRoot "build"
$WindowsBuildDir = Join-Path $BuildDir "windows"
$BinDir = Join-Path $WindowsBuildDir "bin"
$DistDir = Join-Path $WindowsBuildDir "dist"

# Ensure directories exist
New-Item -ItemType Directory -Force -Path $BinDir | Out-Null
New-Item -ItemType Directory -Force -Path $DistDir | Out-Null

# Clean build artifacts if requested
if ($Clean) {
    Write-Host "Cleaning build artifacts..." -ForegroundColor Yellow
    Remove-Item -Recurse -Force $WindowsBuildDir -ErrorAction SilentlyContinue
    New-Item -ItemType Directory -Force -Path $BinDir | Out-Null
    New-Item -ItemType Directory -Force -Path $DistDir | Out-Null
}

# Build Go core
Write-Host "Building Go core..." -ForegroundColor Green
Push-Location (Join-Path $ProjectRoot "src\core")

$GoBuildCmd = "go build -o $BinDir\v2raysignted-core.exe"
if ($Release) {
    $GoBuildCmd += " -ldflags=""-s -w"""
}

Invoke-Expression $GoBuildCmd

if ($LASTEXITCODE -ne 0) {
    Write-Error "Go build failed"
    exit 1
}

Pop-Location

# Build Tauri application
Write-Host "Building Tauri application..." -ForegroundColor Green
Push-Location $ProjectRoot

$BuildArgs = @("build", "--target", $Target)
if ($Release) {
    $BuildArgs += @("--release")
}

& npm run tauri $BuildArgs

if ($LASTEXITCODE -ne 0) {
    Write-Error "Tauri build failed"
    exit 1
}

Pop-Location

# Copy core binary to Tauri bundle
Write-Host "Copying core binary to bundle..." -ForegroundColor Green
$TauriTargetDir = Join-Path $ProjectRoot "src-tauri\target\$Target"
if ($Release) {
    $TauriTargetDir = Join-Path $TauriTargetDir "release"
} else {
    $TauriTargetDir = Join-Path $TauriTargetDir "debug"
}

$BundleDir = Get-ChildItem -Path $TauriTargetDir -Directory | Where-Object { $_.Name -like "*bundle*" } | Select-Object -First 1
if ($BundleDir) {
    $BundleBinDir = Join-Path $BundleDir.FullName "V2raySignted_1.0.0_x64_en-US"
    if (Test-Path $BundleBinDir) {
        Copy-Item "$BinDir\v2raysignted-core.exe" $BundleBinDir
        Write-Host "Core binary copied to bundle" -ForegroundColor Green
    }
}

# Create installer if requested
if ($Release) {
    Write-Host "Creating Windows installer..." -ForegroundColor Green

    # This would typically use tools like WiX, NSIS, or Advanced Installer
    # For now, we'll create a simple zip
    $InstallerName = "V2raySignted-1.0.0-windows-x64.zip"
    $InstallerPath = Join-Path $DistDir $InstallerName

    Compress-Archive -Path $BundleDir.FullName -DestinationPath $InstallerPath -Force
    Write-Host "Installer created: $InstallerPath" -ForegroundColor Green
}

Write-Host "Windows build completed successfully!" -ForegroundColor Green
Write-Host "Output location: $WindowsBuildDir" -ForegroundColor Cyan