# Exercise packaged Windows command parsing and the rollback path only in a fresh fixture.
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
$prefs=Join-Path $mock 'aster-patches-1.4.0.txt'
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
function Invoke-Check($name,$selection,$success) {
  $selection | & (Join-Path $work $name)
  if (($LASTEXITCODE -eq 0) -ne $success) {throw "Unexpected exit from $name"}
}
Invoke-Check 'Install.bat' '' $true
if ((Test-Path $backup) -or (Get-FileHash $target).Hash -ne $original){throw 'Cancel changed files'}
[IO.File]::AppendAllText($source,'altered package')
Invoke-Check 'Install.bat' '12' $false
if ((Test-Path $backup) -or (Test-Path $prefs) -or (Get-FileHash $target).Hash -ne $original){throw 'Bad package changed files'}
Copy-Item (Join-Path $Package 'aster.exe') $source -Force
Invoke-Check 'Install.bat' '12' $true
if ((Get-FileHash $backup).Hash -ne $original -or (Get-FileHash $target).Hash -ne (Get-FileHash $source).Hash){throw 'Backup or install mismatch'}
if ((Get-Content $prefs -Raw) -ne 'gamebar ally') {throw 'Selection mismatch'}
Invoke-Check 'Install.bat' '1' $true
if ((Get-Content $prefs -Raw) -ne 'gamebar') {throw 'Selection update mismatch'}
# Simulate upgrading in place from an older patched 1.4.0 build (different exe hash, valid original backup).
[IO.File]::AppendAllText($target,'older patch')
Invoke-Check 'Install.bat' '12' $true
if ((Get-FileHash $backup).Hash -ne $original -or (Get-FileHash $target).Hash -ne (Get-FileHash $source).Hash){throw 'Upgrade mismatch'}
if ((Get-Content $prefs -Raw) -ne 'gamebar ally') {throw 'Upgrade selection mismatch'}
[IO.File]::AppendAllText($target,'mismatch')
Invoke-Check 'Restore.bat' '' $false
Copy-Item $source $target -Force
Invoke-Check 'Restore.bat' '' $true
if ((Test-Path $backup) -or (Test-Path $prefs) -or (Get-FileHash $target).Hash -ne $original){throw 'Restore mismatch'}
Write-Host 'Installer fixture passed'
