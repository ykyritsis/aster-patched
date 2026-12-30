@echo off
setlocal
rem Restores only the backed-up 1.4.0 executable from this exact patch.
call "%~dp0Patch.bat" restore
exit /b %errorlevel%
