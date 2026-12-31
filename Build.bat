@echo off
setlocal
where pwsh.exe >nul 2>&1
if errorlevel 1 (
  echo PowerShell 7 is required. See docs/guide.md for the Windows build tools.
  pause
  exit /b 1
)
pwsh.exe -NoProfile -File "%~dp0installer\build-local.ps1"
set "result=%errorlevel%"
if not "%result%"=="0" echo Build failed. See the error above.
pause
exit /b %result%
