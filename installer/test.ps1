# Exercise packaged Windows command parsing and the rollback path only in a fresh fixture.
param([Parameter(Mandatory)][string]$Package)
$ErrorActionPreference='Stop'
$work=Join-Path ([IO.Path]::GetTempPath()) ('aster check '+[guid]::NewGuid())
$mock=Join-Path $work 'Aster'
New-Item -ItemType Directory -Path $mock | Out-Null
foreach($name in 'Install.bat','Restore.bat','Patch.bat','aster.exe','AsterHydra.exe'){
  Copy-Item -LiteralPath (Join-Path $Package $name) $work
}
$target=Join-Path $mock 'aster.exe'
$backup=Join-Path $mock 'aster-original-1.4.0.bak'
$reader=Join-Path $mock 'AsterHydra.exe'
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
function Invoke-Check($name,$answer,$success) {
  if ($name -eq 'Install.bat') { $answer = "1345`r`n$answer" }
  $answer | & (Join-Path $work $name)
  if (($LASTEXITCODE -eq 0) -ne $success) {throw "Unexpected exit from $name"}
}
Invoke-Check 'Install.bat' 'NO' $true
if ((Test-Path $backup) -or (Get-FileHash $target).Hash -ne $original){throw 'Cancel changed files'}
$tool=Join-Path $work 'AsterHydra.exe'
[IO.File]::AppendAllText($tool,'altered package')
Invoke-Check 'Install.bat' 'YES' $false
if ((Test-Path $backup) -or (Test-Path $reader) -or (Get-FileHash $target).Hash -ne $original){throw 'Bad package changed files'}
Copy-Item (Join-Path $Package 'AsterHydra.exe') $tool -Force
Invoke-Check 'Install.bat' 'YES' $true
if ((Get-FileHash $backup).Hash -ne $original -or (Get-FileHash $target).Hash -ne (Get-FileHash $source).Hash){throw 'Backup or install mismatch'}
Invoke-Check 'Install.bat' 'YES' $true
if ((Get-Content (Join-Path $mock 'aster-patches-1.4.0.txt') -Raw) -ne 'hydra ascendara kryoto ally') {throw 'Selection mismatch'}
[IO.File]::AppendAllText($reader,'mismatch')
Invoke-Check 'Restore.bat' 'YES' $false
Copy-Item (Join-Path $work 'AsterHydra.exe') $reader -Force
Invoke-Check 'Restore.bat' 'YES' $true
if ((Test-Path $backup) -or (Test-Path $reader) -or (Get-FileHash $target).Hash -ne $original){throw 'Restore mismatch'}
Write-Host 'Installer fixture passed'
