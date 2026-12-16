@echo off
setlocal
cd /d "%~dp0"
set "CHASE_PORTABLE_DIR=%~dp0"
set "CHASE_CEREBRO=%~dp0cerebro"
set "CHASE_ENV_FILE=%~dp0config\chase.env"
if not exist "config\chase.env" "bin\windows-amd64\chase.exe" setup
"bin\windows-amd64\chase.exe" desktop
pause
