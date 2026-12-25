# Chase installer for Windows (PowerShell). No Python needed.
# After this: `chase setup` once, then just `chase` (terminal chat)
# or `chase desktop`. Telegram is optional, never required.
$ErrorActionPreference = "Stop"
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
if (-not [Environment]::Is64BitOperatingSystem) { throw "Chase para Windows necesita Windows de 64 bits." }
if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { throw "Chase aún no publica instalador Windows ARM64 nativo; no instalo el binario amd64 a ciegas." }
$Dest = Join-Path $env:LOCALAPPDATA "Chase"
New-Item -ItemType Directory -Force $Dest | Out-Null
$Repo = "iglm/chase"
try {
  $Latest = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -Headers @{ "User-Agent" = "chase-installer" }
  $Tag = $Latest.tag_name
} catch {
  throw "No pude resolver la última versión de Chase: $_"
}
if (-not $Tag -or -not ($Tag -match '^v')) { throw "Tag de release inválido: '$Tag'" }
$Base = "https://github.com/$Repo/releases/download/$Tag"
$Url = "$Base/chase-windows-amd64.zip"
$Tmp = Join-Path $env:TEMP ("chase-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force $Tmp | Out-Null
$Zip = Join-Path $Tmp "chase.zip"
Write-Host "Descargando Chase $Tag (windows-amd64)..."
Invoke-WebRequest $Url -OutFile $Zip
# Verify SHA-256 against the same pinned release sums before expanding.
$Sums = Join-Path $Tmp "SHA256SUMS.txt"
Invoke-WebRequest "$Base/SHA256SUMS.txt" -OutFile $Sums
$Expected = $null
foreach ($Line in Get-Content $Sums) {
  if ($Line -match '^\s*([0-9a-fA-F]{64})\s+\*?chase-windows-amd64\.zip\s*$') {
    $Expected = $Matches[1].ToLower()
    break
  }
}
if (-not $Expected) { throw "SHA256SUMS.txt no trae un checksum válido para chase-windows-amd64.zip: no instalo un binario sin verificar." }
$Actual = (Get-FileHash $Zip -Algorithm SHA256).Hash.ToLower()
if ($Actual -ne $Expected) { throw "SHA-256 no coincide: no instalo un binario sin verificar." }
Expand-Archive $Zip -DestinationPath $Tmp -Force
# Windows no deja pisar un chase.exe en uso (Access denied): si
# Chase está abierto desde el destino, pedir cerrarlo en vez de
# morir con un error críptico a mitad de la copia.
$ExeDest = Join-Path $Dest "chase.exe"
$Running = Get-Process chase -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $ExeDest }
if ($Running) {
  throw "Chase está abierto: ciérralo (escribe salir en su chat) y repite el instalador. Tu configuración no se pierde."
}
Copy-Item (Join-Path $Tmp "chase\*") $Dest -Recurse -Force
Remove-Item $Tmp -Recurse -Force -ErrorAction SilentlyContinue
# PATH: so `chase` works in any new PowerShell, like Hermes.
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (($UserPath -split ";") -notcontains $Dest) {
  $NewPath = if ([string]::IsNullOrEmpty($UserPath)) { $Dest } else { "$UserPath;$Dest" }
  [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
}
# Current session too, even if the user PATH already had it:
# an old PowerShell must find `chase` right after installing.
if (($env:Path -split ";") -notcontains $Dest) { $env:Path = "$env:Path;$Dest" }
# Desktop + Start Menu shortcuts to the desktop chat.
$Shell = New-Object -ComObject WScript.Shell
foreach ($Dir in @([Environment]::GetFolderPath("Desktop"),
                   (Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs"))) {
  $Lnk = $Shell.CreateShortcut((Join-Path $Dir "Chase.lnk"))
  $Lnk.TargetPath = Join-Path $Dest "chase.exe"
  $Lnk.Arguments = "desktop"
  $Lnk.WorkingDirectory = $Dest
  $Lnk.Description = "Chase - chat local, sin Telegram"
  $Lnk.Save()
}
Write-Host "Chase instalado en $Dest\chase.exe (acceso directo Chase en el Escritorio)"
Write-Host "Ahora se abre la configuracion guiada, una sola vez. Si la cierras, puedes repetirla con: chase setup"
& (Join-Path $Dest "chase.exe") setup
Write-Host "Despues, hablar con Chase:  chase          (chat en terminal)"
Write-Host "                            chase desktop  (chat de escritorio)"
