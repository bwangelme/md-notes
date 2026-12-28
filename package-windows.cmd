@echo off
rem Double-click in Explorer, or run from a terminal. Pass --no-pause to skip the final prompt.
setlocal
powershell.exe -NoLogo -NoProfile -ExecutionPolicy Bypass -File "%~dp0build\windows\package.ps1"
set "code=%ERRORLEVEL%"
if /i not "%~1"=="--no-pause" pause
exit /b %code%
