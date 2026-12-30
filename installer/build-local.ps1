# Build in user space. Never install, elevate, change policy or upload files.
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
if (!$IsWindows -or [Runtime.InteropServices.RuntimeInformation]::OSArchitecture -ne 'X64') {
    throw 'Build.bat targets Windows x64.'
}
foreach ($tool in 'git.exe','go.exe','node.exe','npm.cmd','rustc.exe','cargo.exe') {
    if (!(Get-Command $tool -CommandType Application -ErrorAction SilentlyContinue)) {
        throw "Missing $tool. See README.md for the build tools."
    }
}
if ([int](node.exe -p 'parseInt(process.versions.node)') -lt 24) { throw 'Use Node.js 24 or newer.' }
if ((rustc.exe -vV) -notcontains 'host: x86_64-pc-windows-msvc') { throw 'Use the x64 MSVC Rust toolchain.' }
$root = Split-Path $PSScriptRoot
$work = Join-Path $root 'local-build'
$rev = 'a25a29ad6805d742bb5235651ebdebfc8dd390c8'
$patches = 'all-in-one.patch','04-achievements-and-selection.patch','05-imported-sync.patch','06-ally-game-bar.patch','07-hydra-install.patch' | ForEach-Object { Join-Path $root "patches/$_" }
$key = ($patches | ForEach-Object { (Get-FileHash -LiteralPath $_).Hash.Substring(0,16) }) -join '-'
$src = Join-Path $work "src-$($rev.Substring(0,10))-$key"
$env:CARGO_TARGET_DIR = Join-Path $work 'target'
$env:CARGO_PROFILE_RELEASE_LTO = 'false'
$env:CARGO_PROFILE_RELEASE_CODEGEN_UNITS = '16'
$env:TAURI_CONFIG = '{"bundle":{"resources":[]}}'
$exe = Join-Path $env:CARGO_TARGET_DIR 'release/aster.exe'
$reader = Join-Path $work 'AsterLibraries.exe'
$stamp = Join-Path $src '.built-sha256'
$out = Join-Path $work (Get-Date -Format 'yyyyMMdd-HHmmss-fff')
Write-Host "Building locally under $work. Git, npm, Cargo and Go may download dependencies."
New-Item -ItemType Directory -Force -Path $out | Out-Null
function Run([string]$tool, [string[]]$arguments) {
    & $tool @arguments
    if ($LASTEXITCODE -ne 0) { throw "$tool failed ($LASTEXITCODE)" }
}
Push-Location -LiteralPath (Join-Path $root 'hydra/bridge')
try {
    Run go.exe @('test','./...')
    Run go.exe @('build','-trimpath','-buildvcs=false','-o',$reader,'.')
} finally { Pop-Location }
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
& (Join-Path $PSScriptRoot 'package.ps1') -Aster $exe -Reader $reader -OutDir $package
$zip = Join-Path $out 'Aster-patched-1.3.5.zip'
[IO.Compression.ZipFile]::CreateFromDirectory($package,$zip)
Write-Host "Ready: $zip"
Write-Host 'SHA-256:' (Get-FileHash -LiteralPath $zip).Hash
Invoke-Item -LiteralPath $out
