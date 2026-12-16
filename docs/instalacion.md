# Instalar Chase en Linux, Windows, macOS y Termux (Android)

[Español](instalacion.md) · [English](instalacion.en.md)

Chase es **un solo binario en Go, sin Python y sin dependencias**: no
necesitas instalar Python, Node ni compilar nada. Descargas el binario de
tu sistema desde [Releases](https://github.com/iglm/chase/releases),
lo ejecutas y `chase setup` te guía paso a paso (API, Telegram,
WhatsApp, dueño, GemBridge opcional), como Hermes.

## Descarga directa por sistema

| Sistema | Archivo en Releases |
|---|---|
| Linux PC/servidor (x86_64) | `chase-linux-amd64.tar.gz` |
| Linux ARM (Raspberry Pi, VPS ARM) | `chase-linux-arm64.tar.gz` |
| Windows 10/11 | `chase-windows-amd64.zip` |
| macOS Intel | `chase-macos-amd64.tar.gz` |
| macOS Apple Silicon (M1/M2/M3/M4) | `chase-macos-arm64.tar.gz` |
| Android con Termux | `chase-termux-android-arm64.tar.gz` |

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

## Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/iglm/chase/main/scripts/install.ps1 | iex
chase setup
chase
```

El instalador agrega Chase al PATH de tu usuario y crea el acceso
directo **Chase** en el Escritorio: `chase` abre el chat en terminal
(como Hermes) y `chase desktop` el chat de escritorio. Hablar con
Chase no requiere Telegram ni WhatsApp. Si PowerShell ya estaba
abierto, ciérralo y abre uno nuevo para que tome el PATH.

O manual: descarga `chase-windows-amd64.zip`, descomprime y ejecuta
`chase.exe setup`. Si SmartScreen avisa: «Más información» → «Ejecutar
de todas formas» (binario sin firma comercial; verifica el SHA-256).

## Android con Termux

1. Instala Termux desde F-Droid (no Play Store, versión vieja).
2. En Termux:

```bash
pkg install curl tar
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
chase setup
```

El binario Android ARM64 corre nativo en Termux sin root. Para que
Chase siga vivo con la pantalla apagada: `termux-wake-lock` y desactiva
la optimización de batería de Termux en ajustes de Android.

## Desde el código (opcional)

```bash
git clone https://github.com/iglm/chase && cd chase
go build -o chase ./cmd/chase && ./chase setup
```

## Después de instalar

`chase setup` pide, en orden: proveedor/modelo (OpenRouter recomendado u otro oficial/local
compatible con OpenAI, o sin modelo), bot de Telegram propio
(BotFather), WhatsApp opcional, ID del dueño y GemBridge opcional.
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
