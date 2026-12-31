@echo off
setlocal
rem Only use the Windows PowerShell modules for this process, including when called by pwsh.
set "PSModulePath=%SystemRoot%\System32\WindowsPowerShell\v1.0\Modules"
rem The SHA-256 value is filled by the build from the actual executable.
rem Inspect this file before running. All file changes are under Program Files\Aster.
set "PATCH_DIR=%~dp0"
set "PATCH_MODE=%~1"
set "APP_SHA=__APP_SHA__"
if "%PATCH_MODE%"=="" set "PATCH_MODE=install"
rem Auto-elevate on double-click (skip when running under test.ps1).
if "%TEST_ASTER_PARENT%"=="" (
  net session >nul 2>&1
  if errorlevel 1 (
    "%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -Command "Start-Process -FilePath '%~f0' -ArgumentList '%PATCH_MODE%' -Verb RunAs"
    exit /b %errorlevel%
  )
)
"%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe" -NoLogo -NoProfile -Command ^
 "$ErrorActionPreference='Stop';" ^
 "try {" ^
 "function HashFile($p) {" ^
 " $sha=[System.Security.Cryptography.SHA256]::Create();" ^
 " try { $stream=[IO.File]::OpenRead($p);" ^
 "   try { return [BitConverter]::ToString($sha.ComputeHash($stream)).Replace('-','') }" ^
 "   finally { $stream.Dispose() }" ^
 " } finally { $sha.Dispose() }" ^
 "};" ^
 "function AssertFile($p,$digest) { if ((HashFile $p) -ne $digest) { throw ('Unexpected file or checksum mismatch: '+$p) } };" ^
 "function CheckClosed { if (Get-Process -Name aster -ErrorAction SilentlyContinue) {throw 'Quit Aster and try again.'} };" ^
 "function NoLink($p) { if ((Test-Path -LiteralPath $p) -and ((Get-Item -LiteralPath $p -Force).Attributes -band [IO.FileAttributes]::ReparsePoint)) {throw ('Refusing a linked path: '+$p)} };" ^
 "if ($env:PATCH_MODE -notin 'install','restore') {throw 'Use Install.bat or Restore.bat.'};" ^
 "if ($env:APP_SHA -notmatch '^[0-9a-f]{64}$') {throw 'Download the built Windows package. This is the source template.'};" ^
 "$dir=Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'Aster';" ^
 "$app=Join-Path $dir 'aster.exe';" ^
 "$bak=Join-Path $dir 'aster-original-1.4.0.bak'; $stamp=$bak+'.sha256';" ^
 "$src=Join-Path $env:PATCH_DIR 'aster.exe';" ^
 "$prefs=Join-Path $dir 'aster-patches-1.4.0.txt'; foreach($p in @($dir,$app,$bak,$stamp,$prefs)){NoLink $p};" ^
 "if (!(Test-Path -LiteralPath $app -PathType Leaf)){throw ('Aster 1.4.0 was not found at '+$app)};" ^
 "$version=(Get-Item -LiteralPath $app).VersionInfo.FileVersion;" ^
 "if ($version -notmatch '^1\.4\.0(\.0)?$') {throw ('Expected Aster 1.4.0. Found '+$version)};" ^
 "CheckClosed; $current=HashFile $app; $install=$env:PATCH_MODE -eq 'install';" ^
 "Write-Host 'Aster 1.4.0' $env:PATCH_MODE; Write-Host 'Target:' $dir; Write-Host 'Current SHA256:' $current;" ^
 "if ($install) {" ^
 " AssertFile $src $env:APP_SHA;" ^
 " $same=$current -eq $env:APP_SHA; $upgrade=$false;" ^
 " if ($same){AssertFile $bak (Get-Content -LiteralPath $stamp -Raw).Trim(); Write-Host 'Already up to date.'; exit 0}" ^
 " elseif ((Test-Path -LiteralPath $bak) -and (Test-Path -LiteralPath $stamp)) {" ^
 "   $original=(Get-Content -LiteralPath $stamp -Raw).Trim(); AssertFile $bak $original; $upgrade=$true;" ^
 "   Write-Host 'Previous patch detected. Keeping verified original backup and upgrading in place.';" ^
 " } else {" ^
 "   foreach($p in @($bak,$stamp)){if(Test-Path -LiteralPath $p){throw ('Restore the previous patch first. Existing file: '+$p)}};" ^
 "   Write-Host 'Backing up original aster.exe and installing patched build...';" ^
 " };" ^
 " Write-Host 'Patched SHA256:' $env:APP_SHA;" ^
 "} else {" ^
 " AssertFile $app $env:APP_SHA; $original=(Get-Content -LiteralPath $stamp -Raw).Trim(); AssertFile $bak $original;" ^
 " Write-Host 'Restoring verified original aster.exe...'; Write-Host 'Original SHA256:' $original;" ^
 "};" ^
 "if (!([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {throw 'Program Files needs administrator access. Right-click the BAT and choose Run as administrator.'};" ^
 "CheckClosed; AssertFile $app $current;" ^
 "if ($install) {" ^
 " if ($upgrade){" ^
 "   try { [IO.File]::Copy($src,$app,$true); AssertFile $app $env:APP_SHA; if (Test-Path -LiteralPath $prefs) { [IO.File]::Delete($prefs) } }" ^
 "   catch { AssertFile $bak $original; [IO.File]::Copy($bak,$app,$true); AssertFile $app $original; throw }" ^
 " } else {" ^
 "   [IO.File]::Copy($app,$bak); AssertFile $bak $current; [IO.File]::WriteAllText($stamp,$current);" ^
 "   try { [IO.File]::Copy($src,$app,$true); AssertFile $app $env:APP_SHA; if (Test-Path -LiteralPath $prefs) { [IO.File]::Delete($prefs) } }" ^
 "   catch { AssertFile $bak $current; [IO.File]::Copy($bak,$app,$true); AssertFile $app $current; throw }" ^
 " }" ^
 "} else {" ^
 " AssertFile $bak $original; [IO.File]::Copy($bak,$app,$true); AssertFile $app $original;" ^
 " if (Test-Path -LiteralPath $prefs) { [IO.File]::Delete($prefs) }; [IO.File]::Delete($stamp); [IO.File]::Delete($bak)" ^
 "}; Write-Host 'Done. Open Aster normally.'" ^
 "} catch {Write-Host 'Stopped:' $_.Exception.Message; exit 1}"
set "RESULT=%errorlevel%"
pause
exit /b %RESULT%
