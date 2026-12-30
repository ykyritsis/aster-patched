@echo off
setlocal
echo This is the Aster 1.4.0 source package. The local build downloads dependencies.
echo No files in your installed Aster will be changed by the build.
echo Run Install.bat from the generated package to install the patches.
choice /C YN /M "Build locally now"
if errorlevel 2 exit /b 0
call "%~dp0Build.bat"
exit /b %errorlevel%
