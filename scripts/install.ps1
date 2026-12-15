# Chase installer for Windows (PowerShell). No Python needed.
$ErrorActionPreference = "Stop"
$Dest = Join-Path $env:LOCALAPPDATA "Chase"
New-Item -ItemType Directory -Force $Dest | Out-Null
$Url = "https://github.com/iglm/chase/releases/latest/download/chase-windows-amd64.zip"
$Zip = Join-Path $env:TEMP "chase.zip"
Write-Host "Descargando Chase (windows-amd64)..."
Invoke-WebRequest $Url -OutFile $Zip
Expand-Archive $Zip -DestinationPath $env:TEMP -Force
Copy-Item (Join-Path $env:TEMP "chase\*") $Dest -Recurse -Force
Write-Host "Chase instalado en $Dest\chase.exe"
Write-Host "Siguiente paso: $Dest\chase.exe setup"
