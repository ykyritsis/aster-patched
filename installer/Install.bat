@echo off
setlocal
set "APP_DIGEST=__APP_SHA__"
if "%APP_DIGEST:~0,1%"=="_" (
  "%~dp0..\Install.bat"
)
rem Installs the two local files after checking the version and hashes.
rem No network, no policy changes, no background tasks and no process termination.
call "%~dp0Patch.bat" install
exit /b %errorlevel%
