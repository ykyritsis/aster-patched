# Build in user space. Never install, elevate, change policy or upload files.
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
if ($env:OS -ne 'Windows_NT' -or [Runtime.InteropServices.RuntimeInformation]::OSArchitecture -ne 'X64') {
    throw 'Build.bat targets Windows x64.'
}
foreach ($tool in 'git.exe','node.exe','npm.cmd','rustc.exe','cargo.exe') {
    if (!(Get-Command $tool -CommandType Application -ErrorAction SilentlyContinue)) {
        throw "Missing $tool. See docs/guide.md for the build tools."
    }
}
if ([int](node.exe -p 'parseInt(process.versions.node)') -lt 24) { throw 'Use Node.js 24 or newer.' }
# Pick an x64 MSVC toolchain that is 1.100 or newer (Aster 1.4.0's locked crates require Rust 1.100+).
function Get-RustInfo {
    $lines = rustc.exe -vV
    $hostTriple = ($lines | Where-Object { $_ -like 'host:*' } | Select-Object -First 1) -replace '^host:\s*', ''
    $release = ($lines | Where-Object { $_ -like 'release:*' } | Select-Object -First 1) -replace '^release:\s*', ''
    [pscustomobject]@{ Host = $hostTriple; Version = [version](($release -split '-')[0]) }
}
$rust = Get-RustInfo
if ($rust.Host -ne 'x86_64-pc-windows-msvc' -or $rust.Version -lt [version]'1.100.0') {
    $installed = @()
    $rustupCmd = Get-Command rustup.exe -CommandType Application -ErrorAction SilentlyContinue
    if ($rustupCmd) {
        $rustupExe = $rustupCmd.Source
    } else {
        $rustupSibling = Join-Path (Split-Path (Get-Command rustc.exe -CommandType Application).Source) 'rustup.exe'
        if (Test-Path -LiteralPath $rustupSibling) { $rustupExe = $rustupSibling }
    }
    if ($rustupExe) {
        $installed = & $rustupExe toolchain list | ForEach-Object { ($_ -split '\s+')[0] }
    }
    foreach ($candidate in '1.100.0-x86_64-pc-windows-msvc','stable-x86_64-pc-windows-msvc') {
        if ($installed -contains $candidate) {
            $env:RUSTUP_TOOLCHAIN = $candidate
            $rust = Get-RustInfo
            if ($rust.Host -eq 'x86_64-pc-windows-msvc' -and $rust.Version -ge [version]'1.100.0') { break }
        }
    }
}
if ($rust.Host -ne 'x86_64-pc-windows-msvc' -or $rust.Version -lt [version]'1.100.0') {
    throw "Use the x64 MSVC Rust toolchain 1.100 or newer (found $($rust.Host) $($rust.Version)). Run: rustup toolchain install 1.100.0-x86_64-pc-windows-msvc"
}
$root = Split-Path $PSScriptRoot
$work = Join-Path $root 'local-build'
$rev = 'f452b5703689ad9f461e12cdbff5f66e0a17eb35'
$patches = '00-selection.patch','06-ally-game-bar.patch','07-launcher-handoff.patch','08-ally-companion.patch','09-ally-xbox-hold.patch','10-apps-launchers.patch','11-steam-big-picture-guard.patch','12-vertical-cover-no-square.patch','13-launcher-polish.patch' | ForEach-Object { Join-Path $root "patches/$_" }
$key = ($patches | ForEach-Object { (Get-FileHash -LiteralPath $_).Hash.Substring(0,16) }) -join '-'
$src = Join-Path $work "src-$($rev.Substring(0,10))-$key"
$env:CARGO_TARGET_DIR = Join-Path $work 'target'
$env:CARGO_INCREMENTAL = '1'
$env:CARGO_PROFILE_RELEASE_LTO = 'false'
$env:CARGO_PROFILE_RELEASE_OPT_LEVEL = '2'
$env:CARGO_PROFILE_RELEASE_CODEGEN_UNITS = '64'
$env:TAURI_CONFIG = '{"bundle":{"resources":[]}}'
$exe = Join-Path $env:CARGO_TARGET_DIR 'release/aster.exe'
$stamp = Join-Path $src '.built-sha256'
$out = Join-Path $work (Get-Date -Format 'yyyyMMdd-HHmmss-fff')
Write-Host "Building locally under $work. Git, npm and Cargo may download dependencies."
New-Item -ItemType Directory -Force -Path $out | Out-Null
function Run([string]$tool, [string[]]$arguments) {
    & $tool @arguments
    if ($LASTEXITCODE -ne 0) { throw "$tool failed ($LASTEXITCODE)" }
}
if (!(Test-Path -LiteralPath $src)) {
    $stage = Join-Path $out 'source'
    Run git.exe @('init','-q',$stage)
    Run git.exe @('-C',$stage,'fetch','--depth=1','https://github.com/LoZazaMastro/Aster.git',$rev)
    Run git.exe @('-C',$stage,'-c','core.autocrlf=false','checkout','--detach',$rev)
    foreach ($patch in $patches) { Run git.exe @('-C',$stage,'apply',$patch) }
    Move-Item -LiteralPath $stage -Destination $src
}
if ((Test-Path -LiteralPath $stamp) -and (Test-Path -LiteralPath $exe) -and
    (Get-Content -LiteralPath $stamp -Raw).Trim() -eq (Get-FileHash -LiteralPath $exe).Hash) {
    Write-Host 'Same upstream and patches. Reusing the local Aster executable.'
} else {
    Push-Location -LiteralPath $src
    try {
        Run npm.cmd @('ci')
        Run npm.cmd @('run','build')
        Run node.exe @('--test','--test-concurrency=3','src/*.test.mjs')
        Run cargo.exe @('build','--locked','--release','--manifest-path','src-tauri/Cargo.toml','--features','tauri/custom-protocol')
        Set-Content -LiteralPath $stamp -Value (Get-FileHash -LiteralPath $exe).Hash
    } finally { Pop-Location }
}
$package = Join-Path $out 'package'
& (Join-Path $PSScriptRoot 'package.ps1') -Aster $exe -OutDir $package
$zip = Join-Path $out 'Aster-patched-1.4.0.zip'
Add-Type -AssemblyName System.IO.Compression.FileSystem
[IO.Compression.ZipFile]::CreateFromDirectory($package,$zip)
Write-Host "Ready: $zip"
Write-Host 'SHA-256:' (Get-FileHash -LiteralPath $zip).Hash
Invoke-Item -LiteralPath $out
