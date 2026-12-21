# Install Chase on Linux, Windows, macOS and Termux (Android)

[Español](instalacion.md) · [English](instalacion.en.md)

Chase is **a single Go binary, no Python and no dependencies**: you do
not need Python, Node or a compiler. Download the binary for your
system from [Releases](https://github.com/iglm/chase/releases), run it,
and `chase setup` guides you step by step (model, auxiliaries, Telegram,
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
| Android without Termux (app) | `Chase.apk` |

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

On **desktop Linux** the installer also creates a **Chase**
launcher in your applications menu
(`~/.local/share/applications/chase.desktop`, with icon): it
opens Chase Desktop without a terminal. If `~/.local/bin` is
not on your `PATH`, the installer warns you and prints the exact
line for your shell (bash/zsh/fish) plus the full path to use
meanwhile; it never edits your shell files on its own.

## Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/iglm/chase/main/scripts/install.ps1 | iex
chase setup
chase
```

The installer adds Chase to your user PATH and creates a **Chase**
desktop shortcut: `chase` opens the terminal chat (Hermes-style) and
`chase desktop` the desktop chat. Talking to Chase needs no Telegram
Reopen PowerShell so it picks up the PATH.

Or manually: download `chase-windows-amd64.zip`, unzip and run
`chase.exe setup`. If SmartScreen warns: "More info" → "Run anyway"
(unsigned binary; verify the SHA-256).

## Android with Termux (one short command)

1. Install Termux from F-Droid (not Play Store, outdated there).
2. In Termux, one short command (installs dependencies,
   downloads Chase verifying its SHA-256, leaves you ready):

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh | sh
chase setup
```

The Android ARM64 binary runs natively in Termux without root. The
installer is idempotent (a second run does not re-download or touch
the binary; offline it keeps what is installed), verifies the arm64
asset's SHA-256 and leaves `chase-arranque`: wake-lock + phone
limits (Wasm 4 MiB/2 s, soft `GOMEMLIMIT`) to keep Chase alive with
the screen off. ColorOS/Reno7 guide with diagnosis and safe
step-by-step cleanup:
[termux-reno7-coloros.en.md](termux-reno7-coloros.en.md).

The installer and Chase in Termux enable the bridge to the APK
by themselves (`allow-external-apps=true`, idempotent and
reversible; after the first update, close Termux completely and
reopen it once). If you also install `Chase.apk`, the app detects
Termux, requests the command permission on open and, when you
grant it, imports the configuration you already made in
`chase setup` (any provider in the catalog, encrypted in the
Keystore, never overwriting the APK's own configuration): you do
not configure twice. The APK also works without Termux,
configuring inside. Detail: [android.en.md](android.en.md) ·
[apk-termux.en.md](apk-termux.en.md).

## From source (optional)

```bash
git clone https://github.com/iglm/chase && cd chase
go build -o chase ./cmd/chase && ./chase setup
```

## After installing

`chase setup` asks, in order: provider/model (OpenRouter recommended or any official/local
OpenAI-compatible API, or no model), your own Telegram bot (BotFather),
owner ID and optional GemBridge. Before downloading the local model it offers auxiliary models based on your RAM. Without an API key,
Chase still answers deterministic questions and searches its memory at
0 tokens. Chase is capable and cheap on its own, no server required;
GemBridge only unlocks extra resources for those who have it.

## Every Linux: static binary and architectures

The Linux binary is built with `CGO_ENABLED=0`: **100% static**, with no
glibc or musl dependency. The same binary runs on Debian, Ubuntu,
Fedora, Arch, Alpine, openSUSE and any distro of its architecture,
with no libraries to install.

Linux architectures in every release: `amd64` (PC/server), `arm64`
(Raspberry Pi 4/5, ARM VPS), `armv7` (Raspberry Pi 2/3, ARM boards),
`armv6` (Raspberry Pi 1/Zero), `386` (old 32-bit PC), `riscv64`,
`ppc64le` and `s390x`. The terminal installer detects your architecture
automatically (`uname -m`).

`.deb` packages for Debian/Ubuntu and derivatives (amd64, arm64, armhf,
i386): download `chase-linux-<arch>.deb` from Releases and run:

```bash
sudo apt install ./chase-linux-amd64.deb
chase setup
```

On Fedora/RHEL/Arch/Alpine use the `.tar.gz` for your architecture or
the terminal installer: being static, it needs no native package.

## iPhone (PWA, no store)

Chase Desktop installs on the iPhone home screen from Safari
(Share → Add to Home Screen), no App Store. Full guide and
token security: [pwa-iphone.en.md](pwa-iphone.en.md).

## Uninstall

```bash
sh ~/.local/share/chase/uninstall.sh
```

Removes the binary, the `PATH` link and the `.desktop`
launcher. Your configuration (`~/.config/chase`) and cerebro
are kept; to delete those too:
`sh ~/.local/share/chase/uninstall.sh --purge` (asks you to type
`BORRAR`). Same script on Termux.
