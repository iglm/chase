@echo off
setlocal
cd /d "%~dp0"
set "CHASE_PORTABLE_DIR=%~dp0"
set "CHASE_CEREBRO=%~dp0cerebro"
set "CHASE_ENV_FILE=%~dp0config\chase.env"
if not exist "config\chase.env" (
  echo Primera vez: configurando Chase en esta USB...
  "bin\windows-amd64\chase.exe" setup
  if errorlevel 1 goto :error
)
echo Chase Telegram activo desde USB. Deja esta ventana abierta.
echo Cierra con Ctrl+C antes de retirar la memoria.
"bin\windows-amd64\chase.exe" -telegram
goto :eof
:error
echo No se pudo configurar Chase.
pause
