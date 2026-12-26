<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### The lightweight personal agent that works with its hands and uses its mouth only when needed

**[⬇️ Install](#-instalar-chase--un-solo-comando)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[Providers](docs/proveedores.md) ·
[Author's technologies](docs/tecnologias-del-autor.md) ·
[Status](docs/ESTADO.md) ·
[Little queue](docs/filita.md) · [Smart queue](docs/cola-inteligente.md) · [Bacterial design](docs/diseno-bacteriano.md) ·
[📱 Termux expert](docs/termux-experto.md) · [🖥️ Expert on every platform](docs/plataformas-experto.md) ·
[🎬 Tutorial videos](docs/videos-tutoriales.md)

**Author: Lucas Mateo Tabares Franco · MIT License · Go · A single binary**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Showcase](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, the real Shih Tzu of Lucas Mateo Tabares Franco](docs/assets/hero-chase.webp)

*Chase is named after Lucas's Shih Tzu: small, loyal and
always attentive. He does not bark at everything. First he looks, calculates,
searches his memory… and only if needed does he speak to the model.*

</div>

<div align="center">

> **New in 0.70 — ten pure-Go zero-token fronts and wired modules:** reinforced self-improvement, persistent RAG, `fuzzy-match`, `simhash-dup`, `extraer-claves`, `json-patch`, `grafico-svg` with scatter, `walkforward-paper`, `cola-mmc` and `html-a-md`, on top of the 115 reachable modules with the safe allowlist from 0.69. Real count: **156 entries / 275 invocable names** locally. Published installers: v0.69 (21 files) and ChaseOS v0.69-debian ISO; v0.70 is closing under the same standard. Details at the end of this README and in [docs/version-0.70.en.md](docs/version-0.70.en.md).

## ⬇️ Install Chase — a single command

**Copy, paste, Enter. No complicated URLs, nothing to compile.**
When it finishes, the guided setup opens by itself; after that, just `chase`.

</div>

### 🪟 Windows — PowerShell

```powershell
irm https://raw.githubusercontent.com/iglm/chase/main/scripts/install.ps1 | iex
```

### 📱 Termux (Android)

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
```

### 🐧 Linux · 🍎 macOS

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
```

### 🤖 Android — direct APK

**Android: [⬇️ Download Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** — APK signed with Chase's stable key; open it on your phone and allow installation from the browser if Android asks.
· Every platform and version:
[Releases](https://github.com/iglm/chase/releases)

### 📦 Direct installer downloads (no commands)

| Your device | Download | What you do |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-windows-amd64.zip)** | Unzip and run `chase.exe setup`; then `chase.exe` |
| 🤖 Android (phone) | **[⬇️ Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** | Download, open the file and install over the previous one: your data and configuration are kept |
| 💾 Portable USB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-usb-portable.zip)** | Unzip onto the USB drive, open the Telegram/Desktop launcher; guide: [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB mini operating system | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chaseusb.apkovl.tar.gz)** | Boot an x86_64 PC from USB with minimal Alpine and Chase in the console; guide: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/server | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.deb)** | Unzip (or `sudo apt install ./chase-linux-amd64.deb`) and `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-arm64.tar.gz)** | Unzip and `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-amd64.tar.gz)** | Unzip and `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-termux-android-arm64.tar.gz)** | Or a short command in Termux: `curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh \| sh`, your first success is the read-only audit `chase plataforma` (alias `chase termux`, since 0.01) and then `chase setup`; guide: [docs/termux-experto.md](docs/termux-experto.md) · [every platform](docs/plataformas-experto.md) |
| 📱 iPhone (PWA) | No store: Safari → Share → Add to Home Screen | Guide: [docs/pwa-iphone.md](docs/pwa-iphone.md) |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.deb)** | Unzip or install the `.deb` and `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-386.tar.gz)** | Old devices and small boards |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-s390x.tar.gz)** | Servers and special architectures |
| 🔐 Verify download | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/download/v0.70/SHA256SUMS.txt)** | Compare your file's SHA-256 |
| 🗂️ Every version | **[Releases](https://github.com/iglm/chase/releases)** | Complete installer history |

> You already have Chase installed: download nothing, type **`/update`**
> inside the chat and it upgrades itself to the latest stable version.

<div align="center">

When it finishes, on any system:

The guided setup opens by itself on install: a short screen
with LOCAL MODEL RECOMMENDED BY CHASE, preconfigured 7API,
OpenRouter and Custom → **`chase`** opens the chat · **`chase desktop`** the desktop
one. Telegram is optional, never a requirement. Before the large local-model download, the guided setup offers the auxiliary models according to your RAM.
Once installed, it updates itself with **`/update`**.

Detail by platform: [docs/instalacion.md](docs/instalacion.md) · On Linux the installer creates the **Chase** shortcut in your applications menu and warns if `~/.local/bin` is missing from your PATH; uninstall: `sh ~/.local/share/chase/uninstall.sh` (it keeps your configuration and brain).

🎬 **Prefer to watch it on video?** Interactive tutorial route of 30 videos, in learning order and with practice after each one: [Chase from zero — tutorial video playlist](docs/videos-tutoriales.md)

</div>

## 📊 Chase v0.70 and ChaseOS v0.69-debian: real versions, platforms and installers

Data verified against the real releases on 2026-12-25: [Chase v0.70](https://github.com/iglm/chase/releases/tag/v0.70) (2026-12-25, 21 files) is the standalone agent; [ChaseOS v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) (2026-12-25, 2 files) is the bootable operating system and ships Chase v0.69 preloaded. They are different versions and are not mixed. Every link is direct and versioned, with each file's real size in bytes.

### Current versions compared

| Piece | Version and date | What it is | Where |
|---|---|---|---|
| **Chase** | v0.70 · 2026-12-26 | The lightweight personal agent (single Go binary) for your everyday system | [iglm/chase](https://github.com/iglm/chase) · [release v0.70](https://github.com/iglm/chase/releases/tag/v0.70) |
| **ChaseOS** | v0.69-debian · 2026-12-25 | Bootable Debian operating system with Chase v0.69 preloaded | [iglm/chase-os](https://github.com/iglm/chase-os) · [release v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) |
| **Vitrina / Showcase** | 2026-12-26 | chase.lucasmateo.cloud | [chase.lucasmateo.cloud](https://chase.lucasmateo.cloud/) · [site/](https://github.com/iglm/chase-os/tree/main/site) |

### Every Chase v0.70 installer (21 files, real sizes)

| Platform | File (direct download) | Real size |
|---|---|---|
| Windows 10/11 amd64 | [chase-windows-amd64.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-windows-amd64.zip) | 10 844 862 B |
| Android APK | [Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk) | 14 386 864 B |
| Android APK SHA-256 | [Chase.apk.sha256](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk.sha256) | 76 B |
| Termux arm64 | [chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-termux-android-arm64.tar.gz) | 10 049 417 B |
| macOS arm64 | [chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-arm64.tar.gz) | 9 964 915 B |
| macOS amd64 | [chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-amd64.tar.gz) | 10 762 085 B |
| Linux amd64 .deb | [chase-linux-amd64.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.deb) | 8 554 210 B |
| Linux amd64 .tar.gz | [chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.tar.gz) | 10 604 078 B |
| Linux arm64 .deb | [chase-linux-arm64.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.deb) | 7 657 622 B |
| Linux arm64 .tar.gz | [chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.tar.gz) | 9 617 283 B |
| Linux armv7 .deb | [chase-linux-armv7.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv7.deb) | 7 565 292 B |
| Linux armv7 .tar.gz | [chase-linux-armv7.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv7.tar.gz) | 9 734 852 B |
| Linux armv6 .tar.gz | [chase-linux-armv6.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv6.tar.gz) | 9 752 134 B |
| Linux 386 .deb | [chase-linux-386.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-386.deb) | 7 732 338 B |
| Linux 386 .tar.gz | [chase-linux-386.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-386.tar.gz) | 9 749 821 B |
| Linux ppc64le | [chase-linux-ppc64le.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-ppc64le.tar.gz) | 9 240 575 B |
| Linux riscv64 | [chase-linux-riscv64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-riscv64.tar.gz) | 9 614 068 B |
| Linux s390x | [chase-linux-s390x.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-s390x.tar.gz) | 9 936 247 B |
| USB portable | [chase-usb-portable.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-usb-portable.zip) | 51 321 190 B |
| USB overlay Alpine | [chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chaseusb.apkovl.tar.gz) | 10 625 834 B |
| SHA256SUMS | [SHA256SUMS.txt](https://github.com/iglm/chase/releases/download/v0.70/SHA256SUMS.txt) | 1 706 B |

### What do you want? Where is it? How is it used?

| What you want | Where | How |
|---|---|---|
| Chase v0.70 (Windows/Linux/macOS/Android/Termux) | [release v0.70](https://github.com/iglm/chase/releases/tag/v0.70) | `chase setup` → `chase` |
| ISO ChaseOS v0.69-debian | [release v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) | USB → live → `chase-semaforo` 🟢🟡🔴 → `chase-install` |
| `chaseusb.apkovl.tar.gz` | [Chase v0.70](https://github.com/iglm/chase/releases/download/v0.70/chaseusb.apkovl.tar.gz) | Alpine diskless + overlay + `CHASEDATA` · [guía USB](https://github.com/iglm/chase-os/blob/main/docs/guia-usb.md) |
| `chase-usb-portable.zip` | [Chase v0.70](https://github.com/iglm/chase/releases/download/v0.70/chase-usb-portable.zip) | Windows/Linux/macOS · [guía](https://github.com/iglm/chase/blob/main/docs/usb-portable.md) |
| Vitrina / Showcase | [chase.lucasmateo.cloud](https://chase.lucasmateo.cloud/) | [site/](https://github.com/iglm/chase-os/tree/main/site) |

### Chase architecture and flow

```mermaid
flowchart TD
    U["Usuario / User"] --> C["Chase v0.70 · binario Go único"]
    C --> H{"¿Manos locales? / Local tools?"}
    H -->|"sí / yes · 0 tokens"| T["Herramientas locales exactas"]
    H -->|"no"| M["Modelo elegido / Chosen model"]
    T --> V["Verificación con evidencia"]
    M --> V
    V --> U
    C --- MEM["Memoria Markdown tuya"]
    C --- CH["Terminal · Desktop · Telegram · WhatsApp · Android"]
    C -.->|"opcional / optional"| GB["GemBridge"]
```

---

## 🧪 Adversarial benchmark: 1,000/1,000

On 2026-12-17 Chase passed a real adversarial battery against the compiled binary: **1,000/1,000 cases on a paid model and 1,000/1,000 on a local model** (Qwen2.5-1.5B with llama.cpp, without Ollama), 10 categories × 100, hidden holdout 100/100 on both engines and 30/30 heavy tasks. Where Go calculates, searches or aggregates, the local model matches the paid one. Honest status: Linux + Telegram tested by battery; ChaseOS validated in a virtual machine, real hardware pending.

## 🚀 What's new in 0.54 — Defensive security: approved plan with scope

Patterns harvested from Decepticon (Apache-2.0) and inverted to defense, with no offensive capability: an operator-approved plan with goal, allowlisted folders, allowed actions and expiry, rejecting `../` escapes and symlinks leaving the scope, plus a SHA-256 hash-chained audit that detects tampering. Read-only, 0-token surface: `chase seguridad plan <plan.json> <action> [path]` and `chase seguridad auditoria <auditoria.json>`. Details: [docs/version-0.54.en.md](docs/version-0.54.en.md).

## 🚀 What's new in 0.53 — Secure pairing with GemBridge

`chase emparejar conectar <your-GemBridge-url>`: dynamic OAuth2 registration with PKCE S256, owner approval in their own GemBridge and a read-only `/mcp/ro` resource by default; nobody copies or pastes tokens. Local `0600` state, local pause and revocation, protected categories (banking, payments, health, government, main email and messaging, authenticators and passwords are refused) and a `0600` JSONL audit without tokens. Honest limit: the first connection against a real GemBridge is still pending. Details: [docs/version-0.53.en.md](docs/version-0.53.en.md).

## 🚀 What's new in 0.52 — Safe file explorer

`chase archivos listar|previa|archivo|buscar|copiar|mover|cuarentena|restaurar`: paginated listing without following links, bounded preview with hash, read-only zip/tar/tar.gz listing with path-escape and bomb defenses, copy/move with plan and receipt that never overwrites by default, and reversible deletion with a manifest. Reimplemented in Go (standard library only) from audited RustyFiles patterns (MIT); no file is ever executed. Details: [docs/version-0.52.en.md](docs/version-0.52.en.md).

## 🚀 What's new in 0.51 — Fix: the chosen model governs every channel

From Lucas's live report (he typed "gpt-6.3-astra", Chase announced it saved and active, yet the next answer called the old environment model): each channel saved the choice to its own relative chase.env and on restart the systemd environment won. Now the choice lives in one shared state every channel reads before each turn and at startup, so a switch in one channel governs the next call in all of them with no restart and survives restarts; /model and /status show the effective model and its source, and the fallback notice names the real chosen primary. Honest: ChaseOS reached 0.49 and this fix enters on its next pass, not yet tested on the real Reno7. Detail: [docs/version-0.51.en.md](docs/version-0.51.en.md).

## 🚀 What's new in 0.50 — Fix: no more spinning in silence

From Lucas's live report ("chase is not answering"): one turn requested the same tool 19 times with varying arguments, in silence. Now the same tool runs at most four times per turn for status tools, three hard errors in a row cut the loop, and Chase answers synthesizing the evidence with the gap declared; no cut delivers raw JSON and Telegram renews "typing…" while it works. Honest: ChaseOS reached 0.49 and this fix enters on its next pass, not yet tested on the real Reno7. Detail: [docs/version-0.50.en.md](docs/version-0.50.en.md).

## 🚀 What's new in 0.49 — TOON, Rustyard and the performance harvest

Chase spends fewer tokens and gains Rust hands: tabular data passed to the model goes as TOON only when it measures smaller than compact JSON (home-measured: price table 539→288 bytes), large tool outputs are compressed per family keeping failures and evidence with the original recoverable, the "gain" board sums home measurements only, and concision is internal only, because with you it is always complete sentences. With Rustyard it searches and compares Rust alternatives read-only ("busca alternativa rust para grep") and installs only with your exact phrase naming the app ("confirmo instalar ripgrep con rustyard"), checksum verified. Try `/toon`, `/rustyard`, `/gain` or in the terminal `chase toon`, `chase rustyard`, `chase gain`. Honest: not yet tested on the real Reno7, Rustyard requires its CLI installed, ChaseOS is at v0.53 (with Chase v0.67 preloaded) until its front. Detail: [docs/version-0.49.en.md](docs/version-0.49.en.md).

## 🚀 What's new in 0.48 — scheduled autonomous learning

Chase learns on its own, long-term: at 08:00 and 20:00 it searches for quality Muse content on X and its web mirror (Spanish, English, Chinese and Japanese, 12-hour window), filters duplicates, ads and already-mastered material, reads sources at destination, keeps a categorized knowledge base with real links, proposes skills in quarantine installing nothing, and delivers the 22:00 report with unverified items apart. Turn it on with «activa el aprendizaje autonomo», pause it with «pausa aprendizaje», change topics with «aprendizaje temas: …». Honest: without the X API, X itself may not be visible and some findings are web mirrors; not yet tested on the real Reno7, ChaseOS is at v0.53 (with Chase v0.67 preloaded). Detail: [docs/version-0.48.en.md](docs/version-0.48.en.md).

## 🚀 What's new in 0.47 — button pruning: six controls and a single menu

From the owner's screenshot: the app was full of duplicated buttons (139 + 15 cards, the same action up to six times). The main screen now has six controls (☰, New chat, Panel, Dictate, Photo/Attach, Send) and everything else lives in a single list inside ☰, with the Ctrl+K palette on desktop; misleading buttons are gone (📊 Status that opened Budget, Restart as an unconfirmed card) and no capability is lost. The “Start now, no key” welcome no longer reappears with a provider configured (the “already seen” flag lives on the server) and a network failure shows “Chase is restarting…” with retry, never the raw “Failed to fetch” error. Honest: not yet tested on the real Reno7, ChaseOS is at v0.53 (with Chase v0.67 preloaded). Detail: [docs/version-0.47.en.md](docs/version-0.47.en.md).

## 🚀 What's new in 0.46 — independent verifier

Chase produces, another process verifies as an adversary and no delivery put through the gate ships as finished unless it passes deterministic criteria with evidence: producer different from verifier, local zero-token layer ruling over any model (it can block, never approve alone), claim without evidence and external effect without receipt block, secret blocked without showing the value, `pass`/`fail`/`needs_human` verdicts and at most two automatic rounds. Activation: `chase verificar ejemplo`, `chase verificar <caso.json>`, `/verificar` and `herramienta_verificador`. Honest: PDF pages approximate, adversarial model off by default, ChaseOS is at v0.53 (with Chase v0.67 preloaded). Detail: [docs/version-0.46.en.md](docs/version-0.46.en.md) · [docs/verificador-independiente.en.md](docs/verificador-independiente.en.md).

## 🚀 What's new in 0.45 — boost the phone by taking load off it

Your phone gets fast by asking less of it: heavy work —transcription, OCR, video, long PDFs, price Excel, large models— offloads to your own server and the phone only captures and shows; with no signal or no server it queues offline instead of choking the device. “desahoga mi celular” previews what weighs most and only moves to Chase's trash what you confirm with an exact phrase, never permanent deletion; “guía coloros” sets 0.5× animations, fixed 90 Hz and unrestricted battery with verification. Honest: without a special permission Chase does not sleep other apps, and your real Reno7 test is still owed; ChaseOS is at v0.53 (with Chase v0.67 preloaded). Detail: [docs/version-0.45.en.md](docs/version-0.45.en.md) · [docs/potencia-celular.en.md](docs/potencia-celular.en.md).

## 🚀 What's new in 0.44 — deadlines really cancel and no uncertain effect is blindly repeated

Internal hardening in plain language: when a mission's deadline expires, Chase now really cancels the work (before it only stopped waiting and the orphan kept spending), the subagent swarm has a global deadline and does not hang, and the channels withstand bursts without piling up unbounded work. Also, every outward effect —an SMS, a call, a Telegram or WhatsApp message, an order— is recorded in a durable registry before it leaves: if the network drops without confirmation, Chase does not blindly repeat it; it leaves it in visible quarantine for the owner to resolve with an exact phrase (`chase efectos`), and where a probe exists (Binance) it checks by itself. Honest: cancellation is cooperative, without a probe ambiguous outcomes wait for your phrase, and this release is not yet validated on real hardware (Reno7 with no signal, Xbox, Linux+Telegram); ChaseOS is at v0.53 (with Chase v0.67 preloaded). Detail: [docs/version-0.44.en.md](docs/version-0.44.en.md) · [docs/efectos-inciertos.en.md](docs/efectos-inciertos.en.md).

## 🚀 What's new in 0.43 — granting the Termux permission imports, proven on a real phone

Tested by the owner on his OPPO Reno7 on 2026-12-21 and confirmed by him: **it worked**. The APK grabs Termux by itself and imports the configuration you already had in Termux —any provider in the catalog, stored encrypted in the Keystore and never overwriting your own configuration— and it works with and without Termux. Granting the Termux command permission (RUN_COMMAND) imports and restarts the binary right then; every open with no configuration of its own and the permission already granted imports by itself declaring the result; the "Importar configuración de Termux" button in the Termux panel, in "Configurar Chase" and on the startup screen says what it imported or which link was missing, without showing secrets. Gemini alone rules as the google provider. Detail: [docs/version-0.43.en.md](docs/version-0.43.en.md) · guide [docs/apk-termux.en.md](docs/apk-termux.en.md).

## 🚀 What's new in 0.42 — the APK grabs Termux by itself and works with and without Termux

The installer and Chase on Termux enable the bridge (`allow-external-apps=true`) by themselves, idempotently and reversibly; the APK requests the command permission on open when Termux is installed and it has no configuration of its own; the import carries every provider-catalog key with its fallback chain, encrypted and without overwriting its own configuration, and the imported provider is not overwritten with another provider's values. Without Termux the interface still opens, deterministic tools work at zero tokens and configuration happens inside; the error screen scrolls with always-visible buttons. "/uodate" and bare "update" are recognized as `/update`. Detail: [docs/version-0.42.en.md](docs/version-0.42.en.md).

## 🚀 What's new in 0.41 — the APK opens and shares the Termux configuration

The APK launched the embedded binary with the mode behind the flags and "desktop" fell through as a chat message: now a known subcommand after known flags is reordered to the front and the interface opens. Since the APK and Termux live in different sandboxes, the APK imports the Termux configuration through a fixed command on the official bridge and stores it encrypted in the Keystore; the error screen carries buttons to import or configure and never traps you. "Mejor celular" and variants enter the deterministic zero-token diagnostic. Detail: [docs/version-0.41.en.md](docs/version-0.41.en.md).

## 🚀 What's new in 0.40 — Termux update fixed and phone care

`/update` on Termux resolved the executable as the system linker and tried to back up into a read-only path: now it installs to Termux's writable path, never to a system path, and the message invents neither systemd nor sudo. "Mejor mi celular" and "hazte cargo del celular" enter the deterministic zero-token phone diagnostic, with daily-care activation. "⬇ Buscar y aplicar actualizaciones" button in the panel: in the APK it downloads `Chase.apk`, verifies its SHA-256 against `SHA256SUMS.txt` and launches the Android installer for you to confirm; on a computer it leaves `/update` ready. Detail: [docs/version-0.40.en.md](docs/version-0.40.en.md).

## 🚀 What's new in 0.39 — offline hybrid field mode and one visual door

Chase works with no signal and scales when coverage returns: local-first hybrid field mode on every surface, Termux at maximum with the APK wired without destroying the app, atomic single-use approvals, 25 embedded skills, a governed recursive harness in quarantine and a local panel with three-step onboarding and views with no raw JSON. Generic router over the whole live provider catalog. Detail: [docs/version-0.39.en.md](docs/version-0.39.en.md) · start at [START_HERE.en.md](START_HERE.en.md).

## 🚀 What's new in 0.38 — single daemon and RAM that returns

The jcode RAM adoption, reconciled onto 0.37 losing no front: `chase daemon` runs telegram, scheduler, WhatsApp and API/desktop in **one process** with one shared agent and cerebro (the classic modes stay the same; the daemon is not activated in production in this version). Generous soft memory limit on server too, heap returned to the OS after heavy tables and idle, idle cache hibernation, skills and local engine on demand, and declared input ceilings. Measured: post-table PSS for 200k×8 from 351,092 to 36,516 KiB (−89.6%); the peak does not drop, by design. Detail: [docs/version-0.38.en.md](docs/version-0.38.en.md).

## 🚀 What's new in 0.37 — reconciled tree, no front lost

Single coordinated repair: waves 5-9, 0.34 commands, management, local tools with model-free discovery, bare-number /model and the price Excel with the HTTP 400 fixed live in one main, with the 0.33 red-CI fixes (management race, memory hijacking the swarm, help missing swarm, battery against live network). Detail: [docs/version-0.37.en.md](docs/version-0.37.en.md).

## 🚀 What's new in 0.34 — real /status and /restart, full command set

One central registry of 25 commands generating help, the Telegram menu, the WhatsApp list and desktop templates. `/restart` truly restarts itself and reports back in the same chat; `/status` shows probed health; `/doctor` runs real probes. Detail: [docs/comandos.en.md](docs/comandos.en.md) · [docs/version-0.34.en.md](docs/version-0.34.en.md).

## 🚀 What's new in 0.31 — waves 5 to 9: core, science, live field, data/GIS and gated autonomy

Joint declared closure of waves 5 to 9, integrated in sequence and verified per wave (vet, tests and race): **49 new Go packages** under `internal/nucleo`, `internal/cienciageneral`, `internal/campovivo`, `internal/datosgis` and `internal/autonomia`, standard library only, no cgo, no new dependencies, all in the single binary. Chase is for the planet: general tools for every domain, agriculture is one use case among many; Wasm only as a declared signed plasmid. Wave 5: multiuser RAG with per-user collections, citations and abstention, lazy BM25 store with measured RAM budget. Wave 6: general statistics and science (MILP declared out, signed plasmid). Wave 7: live field and perception, conditionals behind a signed gate only. Wave 8: data/GIS/editorial for every domain. Wave 9: gated autonomy; real actuation is impossible by construction. Wired as model tools (`herramienta_nucleo`, `herramienta_ciencia`, `herramienta_campovivo`, `herramienta_datosgis`, `herramienta_autonomia`) and explicit family dispatch also without a model; open conversation is never hijacked. Detail: [docs/version-0.31.md](docs/version-0.31.md).

## 🚀 What's new in 0.30 — waves 2, 3 and 4: 117 new capabilities

Harvest of Python packages into native Go, without porting whole packages or embedding a Python interpreter: **117 capabilities** (102 evaluated + 15 new from field and editorial work) in 12 internal modules, standard library only, no cgo and no new dependencies, each with parity proven against Python as oracle.

- **Documents:** PDF extract/merge/split/generate, Excel xlsx, Word docx, PowerPoint pptx, OCR parsing.
- **Text and web:** Markdown→HTML, frontmatter, clean article, RSS/Atom, language detection, TF-IDF, TextRank, entities, Fernández-Huerta readability, DOI/ISBN/ORCID/BibTeX.
- **Network and formats:** HTTP with retries, sitemaps, robots, DNS, IP subnets, RDAP, REST, GraphQL, WebSockets, MQTT; JSON Schema, safe YAML, TOML, XML/XPath, Colombian CSV, protobuf, MessagePack, templates, monitoring.
- **Field:** units, NPV/IRR finance, Colombian holidays, recurrences, degree-days, Penman-Monteith ET0, water balance, NPK, amendments, irrigation, USDA soil, FAO 29 water quality, BBCH phenology.
- **Media and utilities:** images, EXIF, WAV, home-grown QR and barcodes, crypto/TOTP, anti zip-slip compression, MIME, ICS, vCard, es-CO formatting.
- **Learning and optimization:** k-means, kNN, CART, forest, logistic, Naive Bayes, PCA/SVD, DBSCAN, cross-validation; Holt-Winters, simplex, Hungarian, TSP, Monte Carlo, Dijkstra/A*, PageRank, knapsack.
- **New, not previously contemplated:** cherry→export-grade harvest, task window, field diary by lot, rust/borer incidence with Wilson intervals, sampling, boundaries, rainfall log, coffee costs and break-even point, input comparator, post-harvest, nursery, FEFO warehouse, manuscript inconsistencies, cross-references and validated Zenodo record sheet.

Everything wired up: model tools in ordinary words (`herramienta_campo`, `herramienta_documentos`, `herramienta_texto`, `herramienta_red`, `herramienta_ml`, `herramienta_nuevas`), explicit dispatch by family (`campo: festivos 2026`, `citas: doi …`, `red: subred 192.168.1.0/24`) and an updated catalog. Wasm with wazero only where pertinent with a mature signed engine; in this wave native Go was objectively better and that is declared as such. Detail: [docs/version-0.30.md](docs/version-0.30.md).

**0.29:** the deterministic data-science fallback also claims requests without a model. **0.28:** local data science (t-test, ANOVA, regression with p, series, IDW geo, charts). **0.27:** deterministic "descárgalo" before the model. **0.26:** real Excel with live formulas. Today `/api` is the copy-ready connection block and the provider selector lives in `/provider`. Full history in [CHANGELOG.md](CHANGELOG.md).

## 🔓 No censorship of its own

Chase places no filters of its own on legal adult content between adults, by its owner's express decision. The only limits are legal and operational ones: minors, non-consensual and illegal content are always rejected; destructive actions ask for confirmation. Detail in [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

## The idea in one sentence

Chase is a personal agent in a single Go binary: the model thinks and converses; Go executes locally, deterministically and at 0 tokens everything code does better —calculate, search, aggregate, convert, validate— and spends tokens only when judgment or language is needed.

## What it is and what it is not

It is an agent with real hands: memory, notes, calendar, documents, data, web, channels (Telegram, WhatsApp), desktop, API and CLI to connect it to platforms, a local model dependent on nobody, and deterministic tools. It is not a chatbot in disguise, it is not a results search engine, and it invents neither figures nor citations: if it has no evidence, it declares so.

## Philosophy

Token efficiency as a way of life; humble hardware first (old PC, Termux, USB) scaling to high-end; MIT open source and multilingual documentation; autonomy with brakes (payments, publishing, deletions and signatures ask for confirmation; secrets never in repos or chat); technical honesty with named proof.

## Capabilities and honest count

Real, verifiable count: `Catalog()` holds **156 entries**; one dispatches the master of 120 sub-tools, so there are **275 invocable names** locally at 0 tokens, plus the discoverable model tools. Guides: [providers](docs/proveedores.md) · [installation](docs/instalacion.md) · [Termux expert](docs/termux-experto.md) · [platforms](docs/plataformas-experto.md) · [status](docs/ESTADO.md).

## Connect Chase to your platform (API or CLI)

Inside Chase type `/api` and it generates the complete copy-ready block for you (Display name, public HTTPS Base URL, API key and a single `chase` model that scales inside); `/cli` generates the command with its arguments in separate fields. Guide: [docs/conectar-plataforma.md](docs/conectar-plataforma.md).

## Local model dependent on nobody

Chase detects your RAM, recommends the suitable local model and downloads it on the owner's closed order ("descárgalo") executed by the runtime before the model. Without an API and without the cloud, the deterministic tools keep working at 0 tokens.

## Honest status and limits

Chase 0.69 published with installers for every platform (21 files in the [release](https://github.com/iglm/chase/releases/tag/v0.70)) and deployed on the owner's server, verified at destination. The APK and Termux are proven on the owner's OPPO Reno7: it imported his Termux configuration and entered with a model, confirmed by him on 2026-12-21. Declared limits: ChaseOS is at v0.69-debian (with Chase v0.69 preloaded) and its ISO is untested on real hardware; full OCR is still an interface without a signed engine; the owner's test on Linux and Telegram remains the gate. Full picture in [docs/ESTADO.en.md](docs/ESTADO.en.md).

## Ecosystem

[iglm/chase](https://github.com/iglm/chase) the agent · [iglm/chase-os](https://github.com/iglm/chase-os) the USB/ISO operating system · [lucasmateo.cloud](https://lucasmateo.cloud) the author's editorial showcase.

## License

MIT. Author: **Lucas Mateo Tabares Franco**.

- Safe GemBridge pairing (0.53): `chase pair connect <url>` approves in your GemBridge, read-only by default, no copied tokens; `pause`/`revoke` cut locally. See [docs/version-0.53.en.md](docs/version-0.53.en.md).

---

<!-- m374-mapa-visual -->
## 🗺️ Visual map of the repository

[![Last commit](https://img.shields.io/github/last-commit/iglm/chase?style=flat-square)](https://github.com/iglm/chase/commits) [![Repo size](https://img.shields.io/github/repo-size/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![Top language](https://img.shields.io/github/languages/top/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square)](LICENSE) [![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/iglm/chase?style=flat-square)](https://github.com/iglm/chase/releases/latest)

This map summarises only what the repository really contains today: ~2,030 tracked files in the tree, main language Go and MIT licence. The badges above are dynamic GitHub badges (last commit, size and language), not hand-written figures; if the repo changes, the badge changes by itself.

### Architecture and flow at a glance

```mermaid
flowchart LR
  U["User"]
  R["Natural-language request"]
  T["Local tools first (0 tokens)"]
  M["Markdown cerebro memory"]
  AI["AI model, only when needed"]
  CH["Channels: terminal, Android, API/CLI"]
  A["Answer with evidence"]
  U --> R
  R --> T
  T --> A
  R --> M
  M --> T
  R --> AI
  AI --> A
  CH --> R
  A --> CH
```

| What you want | Where it is | How to use it / get in |
|---|---|---|
| `START_HERE.en.md` | [`START_HERE.en.md`](START_HERE.en.md) | Open the linked folder or file and follow its own README or guide. |
| `START_HERE.md` | [`START_HERE.md`](START_HERE.md) | Open the linked folder or file and follow its own README or guide. |
| Native Android app (APK) | [`android/`](android/) | Open the linked folder or file and follow its own README or guide. |
| Resources and icons (assets/) | [`assets/`](assets/) | Open the linked folder or file and follow its own README or guide. |
| Verification and evidence | [`benchmarks/`](benchmarks/) | Open the linked folder or file and follow its own README or guide. |
| MetaTrader MT4/MT5 bridges | [`bridges/`](bridges/) | Open the linked folder or file and follow its own README or guide. |
| Source code | [`cmd/`](cmd/) | Open the linked folder or file and follow its own README or guide. |
| Hardened `systemd` units | [`deploy/`](deploy/) | Open the linked folder or file and follow its own README or guide. |
| Documentation (docs/) | [`docs/`](docs/) | Open the linked folder or file and follow its own README or guide. |
| Examples | [`examples/`](examples/) | Open the linked folder or file and follow its own README or guide. |
| `go.mod` | [`go.mod`](go.mod) | Open the linked folder or file and follow its own README or guide. |
| Source code | [`internal/`](internal/) | Open the linked folder or file and follow its own README or guide. |
| USB drive or burned ISO | [`portable-os/`](portable-os/) | Open the linked folder or file and follow its own README or guide. |
| USB drive or burned ISO | [`portable/`](portable/) | Open the linked folder or file and follow its own README or guide. |
| House scripts (scripts/) | [`scripts/`](scripts/) | Open the linked folder or file and follow its own README or guide. |
| Method and documented mistakes | [`strategies/`](strategies/) | Open the linked folder or file and follow its own README or guide. |
| Templates and tools | [`tools/`](tools/) | Open the linked folder or file and follow its own README or guide. |
| Game in the browser (PWA) | [`xbox/`](xbox/) | Open the linked folder or file and follow its own README or guide. |

### Real forms, platforms and versions

| Form / platform | Where it is | Honest note |
|---|---|---|
| Windows 10/11 (zip / PowerShell) | [Releases](https://github.com/iglm/chase/releases/latest) | Download and notes on the linked releases page. |
| Android APK + Termux | [Releases](https://github.com/iglm/chase/releases/latest) | Download and notes on the linked releases page. |
| Linux / macOS (install.sh) | [scripts/](scripts/) | Step-by-step detail in the sections above in this README. |
| USB portable / ChaseOS | [iglm/chase-os](https://github.com/iglm/chase-os) | Step-by-step detail in the sections above in this README. |
| v0.67 · v0.66 · v0.65 · v0.64 | [Releases](https://github.com/iglm/chase/releases) | Download and notes on the linked releases page. |

Author: **Lucas Mateo Tabares Franco** · MIT licence · Repository: [`iglm/chase`](https://github.com/iglm/chase)

## OpenRouter auxiliaries in one step (0.62)

Putting your OpenRouter API key in is enough: Chase discovers the full catalog and `/model auxiliares activar` leaves the balanced per-class pack configured (embeddings, rerank, decisions, transcription, speech, image, video and more), with a declared monthly cap, an audit log and a privacy gate. With no API, Chase stays local. Details: [docs/version-0.62.md](docs/version-0.62.md).

## Local catalog beyond Qwen by hardware (0.63)

Chase recommends local models by RAM tier beyond Qwen (SmolLM2, Phi-3.5 mini, Mistral 7B, Granite 3.1 8B on 16 GB), only permissive licenses with exact size and SHA-256, plus local auxiliaries per class and tier including embeddings in several families/dimensions, decision, rerank, transcription and speech. Nothing preloaded; download only after confirmation. Details: [docs/version-0.63.md](docs/version-0.63.md).

## Audit and Pi harvest (0.64)

Chase fixes real concurrency (per-mission clone, write barriers, global filita cap, auxiliaries with context and timeout) and harvests Pi concepts (MIT) reimplemented in Go: `/tools -name` disables a tool and `/tools +name` re-enables it without bypassing permissions, project-trust quarantine, correction queue, structured compaction and session branches. No Node code copied and Pi no-permissions stance not adopted. Details: [docs/version-0.64.en.md](docs/version-0.64.en.md).

## Automatic premortem (0.65)

Chase imagines failure 6 months ahead before long or irreversible missions: it auto-activates with deterministic 0-token detection and also via `/premortem <plan>`. It requires 5 to 7 scored failure stories, early signal, prevention, contingency, owner, hidden assumption, a cheap test of at most 7 days and measurable kill criteria. Own Go package `internal/premortem`, inspired by Gary Klein's method and the MIT premortem project without copying text. Full v0.66 installers: Linux, Windows, macOS, Termux, Android APK and portable USB with SHA-256. Details: [docs/version-0.65.en.md](docs/version-0.65.en.md).

## Safe network and audit gate (0.66)

Chase applies the safe free-home-line pattern without third-party proxies: unmeasured reputation is declared unverified, if no verified and patrolled source passes it fails closed, speed is not trust, sensitive use never goes through a third-party exit, and free quotas declare their expiry. The `/redsegura` command (34 commands) carries the audit gate for the seven candidates verified on 2026-12-25: MIT harvests a rewritten concept with credit, CC BY-NC and special licenses are idea-only, no license means blocked, and nothing installs or runs without audit and owner confirmation. Own Go package `internal/redsegura`, no network, no credentials. No residential proxy, no multi-account, no account creation. Full v0.66 installers: Linux, Windows, macOS, Termux, Android APK and portable USB with SHA-256. Details: [docs/version-0.66.en.md](docs/version-0.66.en.md).

## Evidence guardians (0.67)

Chase never claims delivery without evidence: lease heartbeat with formal unknown state for long tasks, bounded idempotent retry, evidence gate with a planted bad canary, judge against the real log, QA rounds where regression blocks delivery, sensitive permissions only with the owner's explicit word and never auto-approval, quota with declared freshness, and active learning that persists only on confirmation. The `/guardianes` command (35 commands) lives in the own Go package `internal/guardianes`, deterministic at 0 tokens, no network, no credentials. Ten repos license-checked: MIT/Apache concepts rewritten with credit, no-license and AGPL rejected for installation, none installed. Full v0.67 installers: Linux, Windows, macOS, Termux, Android APK and portable USB with SHA-256, plus the ChaseOS ISO. Details: [docs/version-0.67.en.md](docs/version-0.67.en.md).

## What is new in 0.68–0.70 — wired modules, safe allowlist and ten pure-Go fronts

### 0.70 — ten new zero-token fronts, wired from the binary

| New capability | Invocable name | What it does, spending zero tokens |
|---|---|---|
| Reinforced self-improvement | (internal, `mi uso`) | Success/failure rates per route, detection of repeated LLM queries (≥2) and idempotent `promover-0-tokens-<hash>` proposals with atomic `0600` persistence; nothing self-applies without owner approval |
| Persistent RAG | (internal) | Concurrent local store with SHA-256 deduplication, delete-by-source, filters, atomic JSONL `0600` saving and hybrid search |
| Fuzzy & phonetics | `fuzzy-match` | Levenshtein, Jaro-Winkler and Soundex to find similar names even when misspelled |
| SimHash & Bloom | `simhash-dup` | SimHash64 + Hamming distance + FNV-1a Bloom filter to detect near-duplicates without reading everything |
| MultiMatch Trie | `extraer-claves` | Aho-Corasick (FlashText style) with Unicode word boundaries to extract many keys in one pass |
| JSON Pointer/Diff/Patch | `json-patch` | RFC 6901 + RFC 6902 (`add`/`remove`/`replace`) for exact, reversible JSON patching |
| Unified SVG charts | `grafico-svg` | Bars, lines and new `tipo=dispersion`, reusing the same chart engine |
| Paper walk-forward | `walkforward-paper` | In-sample vs out-of-sample, drawdown and overfitting alert; analysis only, never real money |
| M/M/c queues | `cola-mmc` | Erlang-C for capacity and waiting-time operations (basic simpy style) |
| HTML to Markdown | `html-a-md` | Strips `script`/`style`/`nav`/`footer`/`svg` and `utm_*` parameters, leaving clean text |

Real count after 0.70: **156 entries / 275 invocable names** locally at zero tokens. Chase native subagents already existed with tests. What is not viable in pure Go (heavy OCR, ML/GPU, full LibreOffice) stays out of the base binary, with optional isolated fallback in `internal/pybridge`. Details: [docs/version-0.70.en.md](docs/version-0.70.en.md).

### 0.69 — 115 reachable modules and a safe allowlist for the model

The 115 formerly orphan packages are wired through `internal/modulos`: `chase modulos help` in terminal, `modulo: <cmd>` and `modulos help` in chat (CLI, Desktop, Telegram, WhatsApp and Android) at zero tokens, and a single model tool, `ejecutar_modulo`, without putting 115 schemas in the prompt. That tool goes through a **safe allowlist** of pure in-memory computation: arbitrary disk reads, network/SSRF, `storage-gc` and WASM execution are blocked from the model (`PERMISSION_DENIED`) and available only via the owner's CLI. Android/Termux recognizes the same subcommands (`config`, `repomap`, `patch`, `filosofia`, `modulos`, `compact`). Orphan gate: `checkreach` green (0 new orphans).

### 0.68 — panel security and real local tools

Panel with protected cookie and nonce CSP, sandbox measuring real ZIP bytes, repository map, patch preview with rollback, compactor, BM25 search, typed configuration and SHA-pinned CI with govulncheck, lint and fuzzing. Honest count: the "100 improvements" are 100 commitments backed by distinct implementations, not 100 separate pieces.

### Honest status and limits (updated)

Chase v0.70 published with 21 installers and ChaseOS v0.69-debian ISO; v0.70 closing under the same standard (21 installers, ISO, showcase and 10 READMEs synced with real sizes). Declared limits: Ed25519 release signing optional until the owner loads the key; physical tests on phone, HP, Windows, macOS and USB pending from the owner — CI/QEMU do not replace real hardware; own-kernel WiFi still waiting for real hardware.
