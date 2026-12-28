@echo off
setlocal
title Put the original Aster back
set "SELF=%~f0"
set "ORIG=19DBDBD57FA4BBE734505912C46F7ACFBE1E3D2E8D4F70A48967F19D4D8C75EA"

net session >nul 2>&1
if errorlevel 1 goto elevate

call :find
if not exist "%DIR%\aster-original.exe" set "MSG=There is no aster-original.exe to put back. Reinstall Aster instead." & goto fail
call :hash "%DIR%\aster-original.exe"
if /i not "%HASH%"=="%ORIG%" set "MSG=aster-original.exe is not the original 1.2.0. Reinstall Aster instead." & goto fail
call :closed
copy /y "%DIR%\aster-original.exe" "%DIR%\aster.exe" >nul
call :hash "%DIR%\aster.exe"
if /i not "%HASH%"=="%ORIG%" set "MSG=It could not be put back. Reinstall Aster instead." & goto fail
echo.
echo Done. The original Aster is back.
goto end

:elevate
echo Asking Windows for permission...
powershell -NoProfile -Command "Start-Process -FilePath $env:SELF -Verb RunAs"
exit /b

rem The folder Aster's own setup wrote down, or its usual one.
:find
set "DIR="
for /f "usebackq delims=" %%D in (`powershell -NoProfile -Command "(Get-ItemProperty 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\Aster' -ErrorAction SilentlyContinue).InstallLocation"`) do set "DIR=%%D"
if not defined DIR set "DIR=%ProgramFiles%\Aster"
if "%DIR:~-1%"=="\" set "DIR=%DIR:~0,-1%"
exit /b

:closed
set "TOLD="
:waiting
tasklist /fi "imagename eq aster.exe" 2>nul | find /i "aster.exe" >nul
if errorlevel 1 exit /b
if not defined TOLD echo Waiting for Aster to close. Quit it from its menu, this goes on by itself.
set "TOLD=1"
timeout /t 2 /nobreak >nul
goto waiting

:hash
set "HASH="
set "FILE=%~1"
for /f "usebackq delims=" %%H in (`powershell -NoProfile -Command "(Get-FileHash -LiteralPath $env:FILE -Algorithm SHA256).Hash"`) do set "HASH=%%H"
exit /b

:fail
echo.
echo %MSG%
:end
echo.
pause
exit /b
