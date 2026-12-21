$ErrorActionPreference = "Stop"
$ChaseBin = if ($env:CHASE_BIN) { $env:CHASE_BIN } else { Join-Path $env:USERPROFILE "go\bin\chase.exe" }
$Addr = if ($env:CHASE_WEB_ADDR) { $env:CHASE_WEB_ADDR } else { "127.0.0.1:8080" }
$Port = [int]($Addr.Split(":")[1])
$Url = "http://$Addr/"
$LogDir = Join-Path $env:USERPROFILE ".chase\logs"
if (-not (Test-Path $ChaseBin)) { Write-Error "No se encontro chase.exe en $ChaseBin"; exit 1 }
New-Item -ItemType Directory -Force -Path $LogDir | Out-Null
$client = New-Object System.Net.Sockets.TcpClient
$listening = $false
try { $iar = $client.BeginConnect("127.0.0.1", $Port, $null, $null); $listening = $iar.AsyncWaitHandle.WaitOne(300, $false) -and $client.Connected } catch {} finally { $client.Close() }
if (-not $listening) {
  Start-Process -FilePath $ChaseBin -ArgumentList @("webui", $Addr) -WindowStyle Hidden -RedirectStandardOutput (Join-Path $LogDir "webui.out.log") -RedirectStandardError (Join-Path $LogDir "webui.err.log")
  Start-Sleep -Seconds 1
}
Start-Process $Url
