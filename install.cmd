@echo off
setlocal
title Install patched Aster
set "SELF=%~f0"
set "SRC=%~dp0aster.exe"
set "ORIG=19DBDBD57FA4BBE734505912C46F7ACFBE1E3D2E8D4F70A48967F19D4D8C75EA"
set "OLD1=D191C8124BD66BE80BA989B924B6E5936C9B66879F25052382EF7926D5432DFB"
set "OLD2=887A5B538D0B0A8F8080B7AD6ADB562A4C8E3AF1CE30FF757E2DF40EC6EFFDCB"
set "OLD3=631B6979241B5DAE1ACDBC540F9C4FBC0658F641715D29BCFC822367B266D03D"
set "NEW=22E1A5FC8B71593F701186D07AFFA2B4E5A95E16D5674138962ADD1339AE53DF"

net session >nul 2>&1
if errorlevel 1 goto elevate

call :find
if not exist "%DIR%\aster.exe" set "MSG=Aster was not found. Install Aster 1.2.0 first." & goto fail
echo Aster folder: "%DIR%"
if not exist "%SRC%" set "MSG=aster.exe must be next to this script. Extract the whole zip first." & goto fail
call :hash "%SRC%"
if /i not "%HASH%"=="%NEW%" set "MSG=The aster.exe next to this script is not the right one. Nothing was changed." & goto fail
call :hash "%DIR%\aster.exe"
if /i "%HASH%"=="%NEW%" echo The patched Aster is already installed. & goto end
set "KNOWN="
for %%K in (%ORIG% %OLD1% %OLD2% %OLD3%) do if /i "%HASH%"=="%%K" set "KNOWN=1"
if not defined KNOWN set "MSG=The installed Aster is not version 1.2.0. Nothing was changed." & goto fail
call :closed

call :hash "%DIR%\aster.exe"
if /i not "%HASH%"=="%ORIG%" goto swap
copy /y "%DIR%\aster.exe" "%DIR%\aster-original.exe" >nul
if errorlevel 1 set "MSG=The backup could not be made. Nothing was changed." & goto fail
:swap
copy /y "%DIR%\aster.exe" "%DIR%\aster-previous.exe" >nul
if errorlevel 1 set "MSG=The backup could not be made. Nothing was changed." & goto fail
copy /y "%SRC%" "%DIR%\aster.exe" >nul
call :hash "%DIR%\aster.exe"
if /i not "%HASH%"=="%NEW%" copy /y "%DIR%\aster-previous.exe" "%DIR%\aster.exe" >nul & set "MSG=The swap failed, so the previous Aster was put back." & goto fail
del "%DIR%\aster-previous.exe" >nul 2>&1
echo.
echo Done. You can start Aster again.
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
