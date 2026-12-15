# Install Chase on Linux, Windows, macOS and Termux (Android)

[Español](instalacion.md) · [English](instalacion.en.md)

Chase is **a single Go binary, no Python and no dependencies**: you do
not need Python, Node or a compiler. Download the binary for your
system from [Releases](https://github.com/iglm/chase/releases), run it,
and `chase setup` guides you step by step (API, Telegram, WhatsApp,
owner, optional GemBridge), like Hermes.

## Direct download per system

| System | Release asset |
|---|---|
| Linux PC/server (x86_64) | `chase-linux-amd64.tar.gz` |
| Linux ARM (Raspberry Pi, ARM VPS) | `chase-linux-arm64.tar.gz` |
| Windows 10/11 | `chase-windows-amd64.zip` |
| macOS Intel | `chase-macos-amd64.tar.gz` |
| macOS Apple Silicon (M1/M2/M3/M4) | `chase-macos-arm64.tar.gz` |
| Android with Termux | `chase-termux-android-arm64.tar.gz` |

Each release ships `SHA256SUMS.txt` to verify your download.

## Linux and macOS (one line)

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
chase setup
```

The installer detects your system and architecture, downloads the right
binary and puts it in `~/.local/bin/chase`. On macOS, if Gatekeeper
blocks it the first time: right-click → Open, or
`xattr -d com.apple.quarantine ~/.local/share/chase/chase`.

## Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/iglm/chase/main/scripts/install.ps1 | iex
& "$env:LOCALAPPDATA\Chase\chase.exe" setup
```

Or manually: download `chase-windows-amd64.zip`, unzip and run
`chase.exe setup`. If SmartScreen warns: "More info" → "Run anyway"
(unsigned binary; verify the SHA-256).

## Android with Termux

1. Install Termux from F-Droid (not Play Store, outdated there).
2. In Termux:

```bash
pkg install curl tar
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
chase setup
```

The Android ARM64 binary runs natively in Termux without root. To keep
Chase alive with the screen off: `termux-wake-lock` and disable battery
optimization for Termux in Android settings.

## From source (optional)

```bash
git clone https://github.com/iglm/chase && cd chase
go build -o chase ./cmd/chase && ./chase setup
```

## After installing

`chase setup` asks, in order: provider/model (7API by default or any
OpenAI-compatible API, or no model), your own Telegram bot (BotFather),
optional WhatsApp, owner ID and optional GemBridge. Without an API key,
Chase still answers deterministic questions and searches its memory at
0 tokens. Chase is capable and cheap on its own, no server required;
GemBridge only unlocks extra resources for those who have it.
