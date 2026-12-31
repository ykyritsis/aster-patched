# Fast local incremental build, package, self-test, and optional GitHub release script.
# Works on built-in Windows PowerShell 5.1 (no PowerShell 7 required).
param(
    [string]$WorkDir = 'C:\Users\ykyri\Downloads\aster-work',
    [switch]$SkipFrontend,
    [switch]$SkipRust,
    [switch]$RunFrontendTests,
    [string]$PublishTag = '',
    [string]$ReleaseTitle = '',
    [string]$ReleaseNotes = ''
)
$ErrorActionPreference = 'Stop'
$sw = [Diagnostics.Stopwatch]::StartNew()

$repoRoot = Split-Path $PSScriptRoot
$asterSrc = Join-Path $WorkDir 'Aster-1.4.0'
$targetDir = Join-Path $WorkDir 'target-dev'
$tmpDir = Join-Path $WorkDir 'tmp'
$pkgDir = Join-Path $WorkDir 'release-package'
$zipPath = Join-Path $WorkDir 'Aster-patched-1.4.0.zip'
$sumsPath = Join-Path $WorkDir 'SHA256SUMS.txt'
$exePath = Join-Path $targetDir 'release\aster.exe'

if (!(Test-Path -LiteralPath $tmpDir)) { New-Item -ItemType Directory -Force -Path $tmpDir | Out-Null }

# 1. Frontend build (only when needed unless -SkipFrontend is set)
if (!$SkipFrontend) {
    $distIndex = Join-Path $asterSrc 'dist\index.html'
    $needFrontend = !(Test-Path -LiteralPath $distIndex)
    if (!$needFrontend) {
        $distTime = (Get-Item -LiteralPath $distIndex).LastWriteTimeUtc
        $newer = Get-ChildItem -LiteralPath (Join-Path $asterSrc 'src') -Recurse -File |
            Where-Object { $_.LastWriteTimeUtc -gt $distTime } | Select-Object -First 1
        if ($newer) { $needFrontend = $true }
    }
    if ($needFrontend) {
        Write-Host "[1/4] Building frontend..."
        Push-Location -LiteralPath $asterSrc
        try {
            npm.cmd run build
            if ($LASTEXITCODE -ne 0) { throw "npm run build failed ($LASTEXITCODE)" }
        } finally { Pop-Location }
    } else {
        Write-Host "[1/4] Frontend up to date (skipping vite build)."
    }
    if ($RunFrontendTests) {
        Write-Host "[1b/4] Running frontend tests..."
        Push-Location -LiteralPath $asterSrc
        try {
            node.exe --test --test-concurrency=4 src/*.test.mjs
            if ($LASTEXITCODE -ne 0) { throw "frontend tests failed ($LASTEXITCODE)" }
        } finally { Pop-Location }
    }
}

# 2. Fast incremental Rust release build
if (!$SkipRust) {
    Write-Host "[2/4] Compiling aster.exe (incremental fast-release)..."
    $cargo = Join-Path $env:USERPROFILE '.cargo\bin\cargo.exe'
    if (!(Test-Path -LiteralPath $cargo)) { $cargo = 'cargo.exe' }
    $env:CARGO_TARGET_DIR = $targetDir
    $env:CARGO_INCREMENTAL = '1'
    $env:CARGO_PROFILE_RELEASE_LTO = 'false'
    $env:CARGO_PROFILE_RELEASE_OPT_LEVEL = '2'
    $env:CARGO_PROFILE_RELEASE_CODEGEN_UNITS = '64'
    $env:TAURI_CONFIG = '{"bundle":{"resources":[]}}'
    $env:TMP = $tmpDir
    $env:TEMP = $tmpDir
    Push-Location -LiteralPath $asterSrc
    try {
        & $cargo +1.100.0-x86_64-pc-windows-msvc build --locked --release --manifest-path src-tauri/Cargo.toml --features tauri/custom-protocol
        if ($LASTEXITCODE -ne 0) { throw "cargo build failed ($LASTEXITCODE)" }
    } finally { Pop-Location }
}

# 3. Package & ZIP
Write-Host "[3/4] Packaging release ZIP..."
if (Test-Path -LiteralPath $pkgDir) { Remove-Item -Recurse -Force -LiteralPath $pkgDir }
if (Test-Path -LiteralPath $zipPath) { Remove-Item -Force -LiteralPath $zipPath }
& (Join-Path $PSScriptRoot 'package.ps1') -Aster $exePath -OutDir $pkgDir
Add-Type -AssemblyName System.IO.Compression.FileSystem
[IO.Compression.ZipFile]::CreateFromDirectory($pkgDir, $zipPath, [IO.Compression.CompressionLevel]::Fastest, $false)

$zipHash = (Get-FileHash -LiteralPath $zipPath -Algorithm SHA256).Hash
$exeHash = (Get-FileHash -LiteralPath $exePath -Algorithm SHA256).Hash
Set-Content -LiteralPath $sumsPath -Value "$zipHash  Aster-patched-1.4.0.zip" -Encoding Ascii

# 4. Run installer fixture test
Write-Host "[4/4] Running installer self-test..."
& (Join-Path $PSScriptRoot 'test.ps1') -Package $pkgDir
if ($LASTEXITCODE -ne 0) { throw "installer test failed ($LASTEXITCODE)" }

Write-Host "EXE_SHA256=$exeHash"
Write-Host "ZIP_SHA256=$zipHash"
Write-Host "Elapsed: $([math]::Round($sw.Elapsed.TotalSeconds, 1))s"

if ($PublishTag) {
    $title = if ($ReleaseTitle) { $ReleaseTitle } else { "Aster Patched 1.4.0 · $PublishTag" }
    $notes = if ($ReleaseNotes) { $ReleaseNotes } else { "Download Aster-patched-1.4.0.zip below, extract, quit Aster, and double-click Install.bat (no PowerShell 7 required)." }
    gh release create $PublishTag --repo ykyritsis/aster-patched --target main --title $title --notes $notes $zipPath $sumsPath
    if ($LASTEXITCODE -ne 0) { throw "gh release create failed ($LASTEXITCODE)" }
}
