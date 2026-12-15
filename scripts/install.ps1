# Chase installer for Windows (PowerShell). No Python needed.
# After this: `chase setup` once, then just `chase` (terminal chat)
# or `chase desktop`. Telegram/WhatsApp are optional, never required.
$ErrorActionPreference = "Stop"
$Dest = Join-Path $env:LOCALAPPDATA "Chase"
New-Item -ItemType Directory -Force $Dest | Out-Null
$Url = "https://github.com/iglm/chase/releases/latest/download/chase-windows-amd64.zip"
$Zip = Join-Path $env:TEMP "chase.zip"
Write-Host "Descargando Chase (windows-amd64)..."
Invoke-WebRequest $Url -OutFile $Zip
Expand-Archive $Zip -DestinationPath $env:TEMP -Force
Copy-Item (Join-Path $env:TEMP "chase\*") $Dest -Recurse -Force
# PATH: so `chase` works in any new PowerShell, like Hermes.
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$Dest*") {
  [Environment]::SetEnvironmentVariable("Path", "$UserPath;$Dest", "User")
  $env:Path = "$env:Path;$Dest"
}
# Desktop + Start Menu shortcuts to the desktop chat.
$Shell = New-Object -ComObject WScript.Shell
foreach ($Dir in @([Environment]::GetFolderPath("Desktop"),
                   (Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs"))) {
  $Lnk = $Shell.CreateShortcut((Join-Path $Dir "Chase.lnk"))
  $Lnk.TargetPath = Join-Path $Dest "chase.exe"
  $Lnk.Arguments = "desktop"
  $Lnk.WorkingDirectory = $Dest
  $Lnk.Description = "Chase - chat local, sin Telegram ni WhatsApp"
  $Lnk.Save()
}
Write-Host "Chase instalado en $Dest\chase.exe (acceso directo Chase en el Escritorio)"
Write-Host "Siguiente paso, una sola vez: chase setup"
Write-Host "Despues, hablar con Chase:  chase          (chat en terminal)"
Write-Host "                            chase desktop  (chat de escritorio)"
