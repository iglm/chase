# Instalar Chase en Linux, Windows, macOS y Termux (Android)

[Español](instalacion.md) · [English](instalacion.en.md)

Chase es **un solo binario en Go, sin Python y sin dependencias**: no
necesitas instalar Python, Node ni compilar nada. Descargas el binario de
tu sistema desde [Releases](https://github.com/iglm/chase/releases),
lo ejecutas y `chase setup` te guía paso a paso (API, Telegram,
dueño, GemBridge opcional), como Hermes. Antes de descargar el modelo local ofrece los modelos auxiliares según tu RAM.

## Descarga directa por sistema

| Sistema | Archivo en Releases |
|---|---|
| Linux PC/servidor (x86_64) | `chase-linux-amd64.tar.gz` |
| Linux ARM (Raspberry Pi, VPS ARM) | `chase-linux-arm64.tar.gz` |
| Windows 10/11 | `chase-windows-amd64.zip` |
| macOS Intel | `chase-macos-amd64.tar.gz` |
| macOS Apple Silicon (M1/M2/M3/M4) | `chase-macos-arm64.tar.gz` |
| Android con Termux | `chase-termux-android-arm64.tar.gz` |
| Android sin Termux (app) | `Chase.apk` |

Cada release trae `SHA256SUMS.txt` para verificar la descarga.

## Linux y macOS (una línea)

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
chase setup
```

El instalador detecta tu sistema y arquitectura, descarga el binario
correcto y lo deja en `~/.local/bin/chase`. En macOS, si Gatekeeper
bloquea el binario la primera vez: clic derecho → Abrir, o
`xattr -d com.apple.quarantine ~/.local/share/chase/chase`.

En **Linux con escritorio** el instalador además crea el acceso
directo **Chase** en tu menú de aplicaciones
(`~/.local/share/applications/chase.desktop`, con icono): abre
Chase Desktop sin terminal. Si `~/.local/bin` no está en tu
`PATH`, el instalador lo avisa y te da la línea exacta para tu
shell (bash/zsh/fish) y la ruta completa para usarlo mientras
tanto; no edita tus archivos de shell por su cuenta.

## Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/iglm/chase/main/scripts/install.ps1 | iex
chase setup
chase
```

El instalador agrega Chase al PATH de tu usuario y crea el acceso
directo **Chase** en el Escritorio: `chase` abre el chat en terminal
(como Hermes) y `chase desktop` el chat de escritorio. Hablar con
Chase no requiere Telegram. Si PowerShell ya estaba
abierto, ciérralo y abre uno nuevo para que tome el PATH.

O manual: descarga `chase-windows-amd64.zip`, descomprime y ejecuta
`chase.exe setup`. Si SmartScreen avisa: «Más información» → «Ejecutar
de todas formas» (binario sin firma comercial; verifica el SHA-256).

## Android con Termux (un comando corto)

1. Instala Termux desde F-Droid (no Play Store, versión vieja).
2. En Termux, un solo comando corto (instala dependencias,
   descarga Chase verificando su SHA-256 y te deja listo):

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh | sh
chase setup
```

El binario Android ARM64 corre nativo en Termux sin root. El
instalador es idempotente (segunda corrida no re-descarga ni toca
el binario; sin red conserva lo instalado), verifica el SHA-256
del asset arm64 y deja `chase-arranque`: wake-lock + límites de
celular (Wasm 4 MiB/2 s, `GOMEMLIMIT` suave) para que Chase siga
vivo con la pantalla apagada. Guía ColorOS/Reno7 con diagnóstico
y limpieza segura paso a paso:
[termux-reno7-coloros.md](termux-reno7-coloros.md).

El instalador y Chase en Termux activan solos el puente con la
APK (`allow-external-apps=true`, idempotente y reversible; tras
la primera actualización cierra Termux por completo y vuelve a
abrirlo una vez). Si además instalas `Chase.apk`, la app detecta
Termux, pide el permiso de comandos al abrir y, al concederlo,
importa la configuración que ya hiciste en `chase setup`
(cualquier proveedor del catálogo, cifrada en el Keystore, sin
pisar una configuración propia de la APK): no configuras dos
veces. La APK también sirve sin Termux, configurando adentro.
Detalle: [android.md](android.md) · [apk-termux.md](apk-termux.md).

## Desde el código (opcional)

```bash
git clone https://github.com/iglm/chase && cd chase
go build -o chase ./cmd/chase && ./chase setup
```

## Después de instalar

`chase setup` pide, en orden: proveedor/modelo (OpenRouter recomendado u otro oficial/local
compatible con OpenAI, o sin modelo), bot de Telegram propio
(BotFather), ID del dueño y GemBridge opcional.
Sin clave de API, Chase igual responde lo determinista y busca en su
memoria con 0 tokens. Chase es capaz y económico solo, sin servidor;
GemBridge solo desbloquea recursos extra para quien lo tenga.

## Todos los Linux: binario estático y arquitecturas

El binario Linux se compila con `CGO_ENABLED=0`: es **100 % estático**,
sin dependencia de glibc ni de musl. El mismo binario corre en Debian,
Ubuntu, Fedora, Arch, Alpine, openSUSE, NixOS (con `nix-ld` o empaquetado)
y cualquier distro de su arquitectura, sin instalar librerías.

Arquitecturas Linux en cada release: `amd64` (PC/servidor), `arm64`
(Raspberry Pi 4/5, VPS ARM), `armv7` (Raspberry Pi 2/3, placas ARM),
`armv6` (Raspberry Pi 1/Zero), `386` (PC viejo 32 bits), `riscv64`,
`ppc64le` y `s390x`. El instalador por terminal detecta la arquitectura
solo (`uname -m`).

Paquetes `.deb` para Debian/Ubuntu y derivados (amd64, arm64, armhf,
i386): descarga `chase-linux-<arquitectura>.deb` de Releases y:

```bash
sudo apt install ./chase-linux-amd64.deb
chase setup
```

En Fedora/RHEL/Arch/Alpine usa el `.tar.gz` de tu arquitectura o el
instalador por terminal: al ser estático, no necesita paquete nativo.

## iPhone (PWA, sin tienda)

Chase Desktop se instala en la pantalla de inicio del iPhone
desde Safari (Compartir → Añadir a pantalla de inicio), sin App
Store. Guía completa y seguridad del token:
[pwa-iphone.md](pwa-iphone.md).

## Desinstalar

```bash
sh ~/.local/share/chase/uninstall.sh
```

Quita el binario, el enlace en `PATH` y el acceso directo
`.desktop`. Tu configuración (`~/.config/chase`) y tu cerebro se
conservan; para borrarlos también: `sh ~/.local/share/chase/uninstall.sh --purge`
(pide escribir `BORRAR`). En Termux es el mismo script.
