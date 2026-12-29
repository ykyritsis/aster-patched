@echo off
setlocal
rem Installs the two local files after checking the version and hashes.
rem No network, no policy changes, no background tasks and no process termination.
call "%~dp0Patch.bat" install
exit /b %errorlevel%
