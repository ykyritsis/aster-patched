@echo off
setlocal
title ROG Ally repair (optional)
set "SELF=%~f0"
if "%~1"=="services" goto services

echo Only for a ROG Ally. Both steps are optional.
echo.
choice /c YN /m "Stop Xbox mode starting by itself (it opens the Xbox app when a side button starts Explorer)"
if errorlevel 2 goto armoury
reg add "HKCU\Software\Microsoft\Windows\CurrentVersion\GamingConfiguration" /v StartupToGamingHome /t REG_DWORD /d 0 /f >nul
echo   Done. Undo it in Settings, Gaming, Xbox mode.
:armoury
echo.
choice /c YN /m "Turn Armoury Crate's services back on (Scarlett switches them off)"
if errorlevel 2 goto end
powershell -NoProfile -Command "Start-Process -FilePath $env:SELF -ArgumentList services -Verb RunAs"
exit /b

:services
for %%S in (ArmouryCrateSEService ArmouryCrateControlInterface) do call :service %%S
powershell -NoProfile -Command "$k='HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\GamingConfiguration'; $c=(Get-ItemProperty $k -ErrorAction SilentlyContinue).OEMGameBarWidget; if ((Test-Path $k) -and ($c -like 'ScarlettWidget*')) { Set-ItemProperty $k OEMGameBarWidget 'B9ECED6F.ASUSCommandCenter_qmba6cd70vzyy'; '  Command Center put back in Game Bar.' }"
echo.
echo Done. Restart the Ally now.
goto end

:service
sc query %1 >nul 2>&1
if errorlevel 1 echo   %1: not installed & exit /b
sc config %1 start= auto >nul
sc start %1 >nul 2>&1
echo   %1: turned back on
exit /b

:end
echo.
pause
