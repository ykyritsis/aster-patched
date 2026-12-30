param([Parameter(Mandatory)][string]$Aster,[Parameter(Mandatory)][string]$Reader,[Parameter(Mandatory)][string]$OutDir)
$ErrorActionPreference='Stop'
New-Item -ItemType Directory -Path $OutDir | Out-Null
Copy-Item -LiteralPath $Aster -Destination (Join-Path $OutDir 'aster.exe')
Copy-Item -LiteralPath $Reader -Destination (Join-Path $OutDir 'AsterHydra.exe')
$appHash=(Get-FileHash -LiteralPath $Aster -Algorithm SHA256).Hash
$readerHash=(Get-FileHash -LiteralPath $Reader -Algorithm SHA256).Hash
foreach($name in 'Patch.bat','Install.bat','Restore.bat') {
  $body=(Get-Content -LiteralPath (Join-Path $PSScriptRoot $name) -Raw).Replace('__APP_SHA__',$appHash).Replace('__READER_SHA__',$readerHash)
  $body=$body -replace '\r?\n',"`r`n"
  if ($name -eq 'Patch.bat') {
    $pieces=($body -split '\r?\n') | Where-Object { $_ -match '^ "' } | ForEach-Object { $_ -replace '^ "', '' -replace '"( \^)?$', '' }
    if (!$pieces -or $pieces.Count -lt 20) {throw 'Unexpected installer structure'}
    [void][scriptblock]::Create(($pieces -join ' '))
  }
  [IO.File]::WriteAllText((Join-Path $OutDir $name),$body,[Text.Encoding]::ASCII)
}
Copy-Item "$PSScriptRoot/../NOTICE.md" $OutDir
Copy-Item "$PSScriptRoot/../LICENSE" $OutDir
Copy-Item "$PSScriptRoot/../README.md" $OutDir
Copy-Item "$PSScriptRoot/../hydra/licenses" $OutDir -Recurse
