@echo off
setlocal
where pwsh.exe >nul 2>&1
if not errorlevel 1 (
  pwsh.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0installer\build-local.ps1"
) else (
  "%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -ExecutionPolicy Bypass -File "%~dp0installer\build-local.ps1"
)
set "result=%errorlevel%"
if not "%result%"=="0" echo Build failed. See the error above.
pause
exit /b %result%
