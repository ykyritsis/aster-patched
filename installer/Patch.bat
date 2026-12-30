@echo off
setlocal
rem Only use the Windows PowerShell modules for this process, including when called by pwsh.
set "PSModulePath=%SystemRoot%\System32\WindowsPowerShell\v1.0\Modules"
rem Both SHA-256 values are filled by the build from the actual binaries.
rem Inspect this file before running. All file changes are under Program Files\Aster.
set "PATCH_DIR=%~dp0"
set "PATCH_MODE=%~1"
set "APP_SHA=__APP_SHA__"
set "READER_SHA=__READER_SHA__"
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
 "function CheckClosed { if (Get-Process -Name aster,AsterLibraries -ErrorAction SilentlyContinue) {throw 'Quit Aster and try again.'} };" ^
 "function NoLink($p) { if ((Test-Path -LiteralPath $p) -and ((Get-Item -LiteralPath $p -Force).Attributes -band [IO.FileAttributes]::ReparsePoint)) {throw ('Refusing a linked path: '+$p)} };" ^
 "if ($env:PATCH_MODE -notin 'install','restore') {throw 'Use Install.bat or Restore.bat.'};" ^
 "if ($env:APP_SHA -notmatch '^[0-9a-f]{64}$' -or $env:READER_SHA -notmatch '^[0-9a-f]{64}$') {throw 'Download the built Windows package. This is the source template.'};" ^
 "$dir=Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'Aster';" ^
 "$app=Join-Path $dir 'aster.exe'; $reader=Join-Path $dir 'AsterLibraries.exe';" ^
 "$bak=Join-Path $dir 'aster-original-1.3.5.bak'; $stamp=$bak+'.sha256';" ^
 "$src=Join-Path $env:PATCH_DIR 'aster.exe'; $tool=Join-Path $env:PATCH_DIR 'AsterLibraries.exe';" ^
 "$prefs=Join-Path $dir 'aster-patches.txt'; foreach($p in @($dir,$app,$reader,$bak,$stamp,$prefs)){NoLink $p};" ^
 "if (!(Test-Path -LiteralPath $app -PathType Leaf)){throw ('Aster 1.3.5 was not found at '+$app)};" ^
 "$version=(Get-Item -LiteralPath $app).VersionInfo.FileVersion;" ^
 "if ($version -notmatch '^1\.3\.5(\.0)?$') {throw ('Expected Aster 1.3.5. Found '+$version)};" ^
 "CheckClosed; $current=HashFile $app; $install=$env:PATCH_MODE -eq 'install';" ^
 "Write-Host 'Aster 1.3.5' $env:PATCH_MODE; Write-Host 'Target:' $dir; Write-Host 'Current SHA256:' $current;" ^
 "if ($install) {" ^
 " AssertFile $src $env:APP_SHA; AssertFile $tool $env:READER_SHA;" ^
 " $change=$current -eq $env:APP_SHA;" ^
 " if ($change){AssertFile $reader $env:READER_SHA; AssertFile $bak (Get-Content -LiteralPath $stamp -Raw).Trim()} else {" ^
 " foreach($p in @($bak,$stamp,$reader,$prefs)){if(Test-Path -LiteralPath $p){throw ('Restore the previous patch first. Existing file: '+$p)}};" ^
 " Write-Host 'Back up aster.exe and its hash, replace aster.exe and add AsterLibraries.exe.'; };" ^
 " Write-Host 'A = All    1 Hydra Neo    2 Kryoto    3 Ascendara    4 RecompLauncher    5 Steam hidden games    6 Xbox Game Bar (Ally)';" ^
 " [Console]::WriteLine('Choose A or numbers together (e.g. 124). Enter cancels.'); $pick=[Console]::ReadLine();" ^
 " if (!$pick){exit 0}; if ($pick -match '^(a|all)$'){$pick='123456'}; if ($pick -notmatch '^[1-6]+$'){throw 'Invalid selection'};" ^
 " $names=@('hydra','kryoto','ascendara','recomp','steam','gamebar'); $selected=($names | Where-Object {$pick.Contains([string]([array]::IndexOf($names,$_)+1))}) -join ' ';" ^
 " Write-Host 'Save enabled modules in' $prefs ':' $selected; Write-Host 'Patched SHA256:' $env:APP_SHA; Write-Host 'Reader SHA256:' $env:READER_SHA;" ^
 "} else {" ^
 " AssertFile $app $env:APP_SHA; AssertFile $reader $env:READER_SHA; $original=(Get-Content -LiteralPath $stamp -Raw).Trim(); AssertFile $bak $original;" ^
 " Write-Host 'Restore the verified original and remove the patch reader, selection and backup files.'; Write-Host 'Original SHA256:' $original;" ^
 "};" ^
 "if (!([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {throw 'Program Files needs administrator access. Right-click the BAT and choose Run as administrator.'};" ^
 "[Console]::WriteLine('Type YES to continue'); if ([Console]::ReadLine() -cne 'YES') {Write-Host 'Cancelled.';exit 0};" ^
 "CheckClosed; AssertFile $app $current;" ^
 "if ($install) {" ^
 " if ($change){AssertFile $reader $env:READER_SHA; [IO.File]::WriteAllText($prefs,$selected); Write-Host 'Selection updated. Refresh the library.'; exit 0};" ^
 " [IO.File]::Copy($app,$bak); AssertFile $bak $current; [IO.File]::WriteAllText($stamp,$current);" ^
 " try { [IO.File]::Copy($tool,$reader); AssertFile $reader $env:READER_SHA; [IO.File]::Copy($src,$app,$true); AssertFile $app $env:APP_SHA; [IO.File]::WriteAllText($prefs,$selected) }" ^
 " catch { AssertFile $bak $current; [IO.File]::Copy($bak,$app,$true); AssertFile $app $current; if ((Test-Path -LiteralPath $reader) -and (HashFile $reader) -eq $env:READER_SHA) { [IO.File]::Delete($reader) }; throw }" ^
 "} else {" ^
 " AssertFile $bak $original; AssertFile $reader $env:READER_SHA; [IO.File]::Copy($bak,$app,$true); AssertFile $app $original;" ^
 " [IO.File]::Delete($reader); [IO.File]::Delete($prefs); [IO.File]::Delete($stamp); [IO.File]::Delete($bak)" ^
 "}; Write-Host 'Done. Open Aster normally.'" ^
 "} catch {Write-Host 'Stopped:' $_.Exception.Message; exit 1}"
set "RESULT=%errorlevel%"
pause
exit /b %RESULT%
