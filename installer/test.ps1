# Exercise packaged Windows command parsing, in-place upgrade, and rollback in a fresh fixture.
param([Parameter(Mandatory)][string]$Package)
$ErrorActionPreference='Stop'
$work=Join-Path ([IO.Path]::GetTempPath()) ('aster check '+[guid]::NewGuid())
$mock=Join-Path $work 'Aster'
New-Item -ItemType Directory -Path $mock | Out-Null
foreach($name in 'Install.bat','Restore.bat','Patch.bat','aster.exe'){
  Copy-Item -LiteralPath (Join-Path $Package $name) $work
}
$target=Join-Path $mock 'aster.exe'
$backup=Join-Path $mock 'aster-original-1.4.0.bak'
$source=Join-Path $work 'aster.exe'
if ((Get-Item $source).VersionInfo.FileVersion -notmatch '^1\.4\.0(\.0)?$') {throw 'Unexpected release version metadata'}
Copy-Item $source $target
[IO.File]::AppendAllText($target,'mock original')
$original=(Get-FileHash $target).Hash
$bat=Join-Path $work 'Patch.bat'
$body=Get-Content -LiteralPath $bat -Raw
$body=$body.Replace("[Environment]::GetFolderPath('ProgramFiles')",'$env:TEST_ASTER_PARENT')
$body=($body -split '\r?\n' | Where-Object {$_ -notmatch 'WindowsPrincipal|^pause$'}) -join "`r`n"
if ($body.Contains('GetFolderPath') -or !$body.Contains('$env:TEST_ASTER_PARENT')) {throw 'Test path substitution failed'}
$env:TEST_ASTER_PARENT=$work
[IO.File]::WriteAllText($bat,$body,[Text.Encoding]::ASCII)
function Invoke-Check($name,$success) {
  & (Join-Path $work $name)
  if (($LASTEXITCODE -eq 0) -ne $success) {throw "Unexpected exit from $name"}
}
# Corrupt package must fail without modifying target or creating backup.
[IO.File]::AppendAllText($source,'altered package')
Invoke-Check 'Install.bat' $false
if ((Test-Path $backup) -or (Get-FileHash $target).Hash -ne $original){throw 'Bad package changed files'}
# Fresh install.
Copy-Item (Join-Path $Package 'aster.exe') $source -Force
Invoke-Check 'Install.bat' $true
if ((Get-FileHash $backup).Hash -ne $original -or (Get-FileHash $target).Hash -ne (Get-FileHash $source).Hash){throw 'Backup or install mismatch'}
# Re-running install on same version is a clean no-op.
Invoke-Check 'Install.bat' $true
# In-place upgrade from an older patched 1.4.0 build.
[IO.File]::AppendAllText($target,'older patch')
Invoke-Check 'Install.bat' $true
if ((Get-FileHash $backup).Hash -ne $original -or (Get-FileHash $target).Hash -ne (Get-FileHash $source).Hash){throw 'Upgrade mismatch'}
# Mismatched target refuses restore.
[IO.File]::AppendAllText($target,'mismatch')
Invoke-Check 'Restore.bat' $false
# Clean restore.
Copy-Item $source $target -Force
Invoke-Check 'Restore.bat' $true
if ((Test-Path $backup) -or (Get-FileHash $target).Hash -ne $original){throw 'Restore mismatch'}
Write-Host 'Installer fixture passed'
