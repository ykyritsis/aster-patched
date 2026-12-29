@echo off
setlocal
rem Source ZIP entry point. No elevation, policy changes or downloaded code execution.
echo Download the Windows ZIP from https://github.com/ykyritsis/aster-patched/releases/latest
echo Verify its SHA-256 against GitHub, extract to Downloads and show the folder.
choice /C YN /M "Continue"
if errorlevel 2 exit /b 0
"%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NoLogo -Command ^
 "$ErrorActionPreference='Stop'; try {" ^
 "$release=Invoke-RestMethod 'https://api.github.com/repos/ykyritsis/aster-patched/releases/latest';" ^
 "$asset=$release.assets | Where-Object name -eq 'Aster-patched-1.3.5.zip';" ^
 "if (!$asset -or $asset.digest -notmatch '^sha256:[a-f0-9]{64}$' -or $asset.browser_download_url -notlike 'https://github.com/ykyritsis/aster-patched/releases/download/*'){throw 'No verified Windows release available yet.'};" ^
 "$folder=Join-Path $env:USERPROFILE ('Downloads\Aster-patched-'+[Guid]::NewGuid().ToString('N').Substring(0,8));" ^
 "$zip=$folder+'.zip'; $ProgressPreference='SilentlyContinue'; Invoke-WebRequest -UseBasicParsing $asset.browser_download_url -OutFile $zip;" ^
 "if (('sha256:'+(Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash) -ne $asset.digest){throw 'ZIP checksum mismatch. Do not install.'};" ^
 "Expand-Archive -LiteralPath $zip -DestinationPath $folder; Write-Host 'Right-click Install.bat in the new folder and run as administrator.'; Invoke-Item -LiteralPath $folder" ^
 "}catch{Write-Host 'Stopped:' $_.Exception.Message;exit 1}"
if errorlevel 1 pause
