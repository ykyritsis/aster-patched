@echo off
setlocal
echo This is the Aster 1.4.0 source repository, not the prebuilt release ZIP.
echo For a 1-click install without building from source, download Aster-patched-1.4.0.zip from:
echo   https://github.com/ykyritsis/aster-patched/releases/latest
echo.
echo Or continue below to build Aster 1.4.0 locally (no PowerShell 7 required).
choice /C YN /M "Build locally now"
if errorlevel 2 exit /b 0
call "%~dp0Build.bat"
exit /b %errorlevel%
