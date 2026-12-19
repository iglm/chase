<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### The lightweight personal agent that works with its hands and spends its mouth only when it must

**[⬇️ Install](#-install-chase--one-command)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[Providers](docs/proveedores.en.md) ·
[Author technologies](docs/tecnologias-del-autor.en.md) ·
[Status](docs/ESTADO.en.md) ·
[Little queue](docs/filita.en.md) · [Smart queue](docs/cola-inteligente.en.md) · [Bacterial design](docs/diseno-bacteriano.en.md) ·
[📱 Termux expert](docs/termux-experto.en.md) · [🖥️ Expert on every platform](docs/plataformas-experto.en.md) ·
[🎬 Tutorial videos](docs/videos-tutoriales.en.md)

**Author: Lucas Mateo Tabares Franco · MIT License · Go · One binary**


[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Showcase](https://img.shields.io/badge/showcase-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, the real Shih Tzu of Lucas Mateo Tabares Franco](docs/assets/hero-chase.webp)

*Chase is named after Lucas's Shih Tzu: small, loyal and always
attentive. He does not bark at everything. First he looks,
calculates and searches his memory… and only if needed does he
talk to the model.*

</div>

<div align="center">

## ⬇️ Install Chase — one command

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

**Android: current APK not published (keystore blocker); use Termux or WhatsApp/Telegram**
· Every platform and version:
[Releases](https://github.com/iglm/chase/releases)

### 📦 Direct installer downloads (no commands)

| Your device | Download | Then |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/latest/download/chase-windows-amd64.zip)** | Unzip and run `chase.exe setup`; then `chase.exe` |
| 🤖 Android (phone) | APK no publicado aún — Termux | Use Termux or Telegram/WhatsApp |
| 💾 Portable USB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/latest/download/chase-usb-portable.zip)** | Extract to USB, open the Telegram/Desktop launcher; guide: [docs/usb-portable.en.md](docs/usb-portable.en.md) |
| 🐶 Mini OS USB | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/latest/download/chaseusb.apkovl.tar.gz)** | Boot an x86_64 PC from USB into minimal Alpine with Chase on console; guide: [docs/usb-mini-sistema-operativo.en.md](docs/usb-mini-sistema-operativo.en.md) |
| 🐧 Linux PC/server | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.deb)** | Unzip (or `sudo apt install ./chase-linux-amd64.deb`) and `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-arm64.tar.gz)** | Unzip and `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-amd64.tar.gz)** | Unzip and `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-termux-android-arm64.tar.gz)** | Or one short command in Termux: `curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh \| sh`, your first success is the read-only audit `chase plataforma` (alias `chase termux`, from 0.01), then `chase setup`; guide: [docs/termux-experto.en.md](docs/termux-experto.en.md) · [every platform](docs/plataformas-experto.en.md) |
| 📱 iPhone (PWA) | No store: Safari → Share → Add to Home Screen | Guide: [docs/pwa-iphone.en.md](docs/pwa-iphone.en.md) |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.deb)** | Unpack or install the `.deb`, then `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/latest/download/chase-linux-386.tar.gz)** | Old machines and small boards |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/latest/download/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/latest/download/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/latest/download/chase-linux-s390x.tar.gz)** | Servers and special architectures |
| 🔐 Verify download | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/latest/download/SHA256SUMS.txt)** | Compare your file's SHA-256 |
| 🗂️ Every version | **[Releases](https://github.com/iglm/chase/releases)** | Full installer history |

> Already have Chase installed: download nothing, type **`/update`**
> inside the chat and it upgrades itself to the latest stable.

<div align="center">

When it finishes, on any system:

**`chase setup`** → pick a provider (OpenRouter ready, just paste
the key) → **`chase`** opens the chat · **`chase desktop`** the
desktop one. Telegram and WhatsApp are optional, never required.
Once installed, it updates itself with **`/update`**.

Per-platform detail: [docs/instalacion.en.md](docs/instalacion.en.md) · On Linux the installer creates the **Chase** launcher in your applications menu and warns if `~/.local/bin` is missing from your PATH; uninstall: `sh ~/.local/share/chase/uninstall.sh` (keeps your configuration and cerebro).

🎬 **Prefer to watch it?** Interactive 30-video tutorial route, in learning order with a practice after each one: [Chase from zero — tutorial video playlist](docs/videos-tutoriales.en.md)

</div>

---

## 🧪 Adversarial benchmark: 1,000/1,000

On 2026-12-17 Chase passed a real adversarial battery against the compiled binary: **1,000/1,000 cases on a paid model (7API) and 1,000/1,000 on a local model** (Qwen2.5-1.5B with llama.cpp, no Ollama), 10 categories × 100 cases, plus a **hidden holdout 100/100 on both engines** and 30/30 heavy tasks (500,001-row CSV, 200-page document, 100k-line logs). Where Go computes, searches or aggregates, local matches paid; the 1.5B ceiling is long open-ended generation. Honest status: Linux + Telegram battery-tested; ChaseOS validated in a VM, real hardware pending. Download: [latest release](https://github.com/iglm/chase/releases/latest) (0.06 deployed; new 0.01–0.06 series, latest release only).




## 🚀 What's new in 0.01–0.06 (new series, 0.06 deployed)

By order of Lucas Mateo Tabares Franco (2026-12-18) the previous releases were deleted and numbering started over: **0.01 → 0.02 → 0.03 → 0.04 → 0.05 → 0.06**, and only the latest release stays published. Per-version notes in [CHANGELOG.en.md](CHANGELOG.en.md) and [docs/version-0.06.en.md](docs/version-0.06.en.md).

- **0.02 · PyBot rules, shadow referee**: a deterministic 0-token referee watches every turn, logs it and leaves a truthful footer, but never hijacks or blocks the conversation; safety and anti-injection always win, knowledge travels as data with source, validity and hash and fails closed if expired or unsourced, and a curator prunes the excess ([PyBot rules](docs/reglas-pybot.en.md)).
- **0.03 · Fluid-conversation condensate, model-first**: the model converses, tools are the hands and rules accelerate without gatekeeping; four-layer memory (history, state, structured summary and long term), 12 broad hands, follow-ups that inherit typed state with its origin, validated idempotent tool calls with timeouts, and never silence: failures are declared ([fluid conversation](docs/conversacion-fluida.en.md)).
- **0.04 · Desktop control center**: `chase desktop` is a control center inspired by Hermes without copying its code, with **102 wired buttons** for the little queue, tools, memory, files and budget, sessions you can duplicate, clear and export, system theme, shortcuts and accessibility, and anti-symlink, anti-secret file confinement ([desktop](docs/desktop-chats.en.md)).
- **0.05 · Installer repaired and simple Step 1**: Termux gets a real Android binary (PIE, goodbye "e_type 2", verified before shipping), the installer opens the guided setup by itself and Step 1 is a short Hermes-style screen with our own options highlighted: MODELO LOCAL RECOMENDADO POR CHASE by real machine memory with local auxiliaries by capacity, preconfigured 7API to just paste the key and guided Custom; one-line language, skippable channels and a plain-words summary ([0.05](docs/version-0.05.en.md)).
- **0.06 · Real phone diagnosis, live thread and legal adult content without censorship**: say "diagnose my phone" and Chase reads the device it runs on (model, Android, RAM, storage, battery when readable, big folders) at 0 tokens with no model, tells you whether it still serves without buying a new one, what is slowing it down, and a safe step-by-step improvement plan; nothing is deleted without your confirmation. The recent thread travels as a conversation being continued —"that", "the previous one" and "keep going" resolve against what was said, even after a fallback-model switch— with a per-turn token cap. And legal adult content between adults is not censored: search keeps your query exactly as you wrote it and a model refusal is never the final answer ([0.06](docs/version-0.06.en.md)).
- **Parallel subagent little queue that never blocks**: ask for something else while it works and it acknowledges instantly with your place in line, quick deterministic work resolves at 0 tokens without stopping the mission, different chats run in parallel and, inside a mission, the swarm parallelizes independent parts ([little queue](docs/filita.en.md) · [swarm](docs/swarm-subagentes.en.md)).
- **Expert on Termux and every platform**: read-only audit first (`chase plataforma`, alias `chase termux`), reversible confirmed changes, no root and no proot, and per-platform guides for PC, server, USB and phone ([Termux expert](docs/termux-experto.en.md) · [every platform](docs/plataformas-experto.en.md)).
- **Web search first**: for a current-events question Chase searches the web before answering, with a second engine and query reformulation if the first fails, cites the sources used and a gate blocks invented citations; with no live source, it says so instead of filling in.
- **Live-catalog fallback**: the fallback chain is built from the models actually available in your API's live catalog, probe-verified (strong → cheap → local → rules); over the API there is one visible model, `chase`, scaling internally.
- **Wasm plasmids**: small portable skills in a WebAssembly box (wazero, pure Go) with manifest, SHA-256 and allowlisted capabilities; no network, no files, no secrets, memory and time caps, 0 tokens ([Wasm plasmids](docs/plasmidos-wasm.en.md)).
- **Hermes-style self-improvement, with brakes**: Chase can propose and prepare improvements to itself, but nothing consequential is applied without the owner's confirmation, the producer never approves itself and every improvement is tested with evidence before it is sealed.

**Honest status of the series**: no APK is published (keystore blocker; on Android use Termux or Telegram/WhatsApp), the ISO/ChaseOS is validated in a virtual machine and **untested on real hardware**, and the Termux package already installed successfully on the owner's real OPPO Reno 7a, though it is not tested on every model of every brand: your phone's audit rules over what the guide assumes. Full picture in [docs/ESTADO.en.md](docs/ESTADO.en.md).
## 🔓 No censorship of its own: Chase does not limit legal adult content

**Chase adds no filters of its own and no censorship over legal adult
content between adults.** This is the express, permanent decision of its
owner, Lucas Mateo Tabares Franco: Chase does not limit, lecture or
refuse legal adult topics asked for by an adult; search keeps the query
exactly as the person wrote it and, if an external model refuses that
content, Chase tries another route instead of delivering the refusal as
the final answer. The only limits Chase keeps are legal and operational:
minors, non-consensual content and anything illegal are always refused,
and destructive or consequential actions ask for the owner's
confirmation. This policy must not be reverted without the owner's
express word; the record and detail live in
[docs/sin-filtros-propios.en.md](docs/sin-filtros-propios.en.md).

---

## The idea in one sentence

> **The hands do the work; the mouth only explains.**

A heavy agent stuffs the whole history into every turn, loads
every skill always and calls the model even to tell the time.
Chase does the opposite, like a well-run farm: the scale
weighs, the calculator calculates, the notebook remembers and
the steward only explains what the hands already did.

| On the farm | In Chase | Cost |
|---|---|---:|
| The scale does not opine on coffee weight | Exact Go tools: calculation, data, documents, plans | **0 tokens** |
| The notebook keeps only what matters | Brain memory in Markdown, relevant fragments | **0 tokens** |
| Known paths are not asked about | Deterministic router: time, status, budget, memory | **0 tokens** |
| The boss is called only to decide | Cheap daily model, strong sparingly and explicitly | Hard budget |
| The storehouse door has a lock | Allowlist, anti-SSRF, no shell, 0600 state | Safety first |

**Chase does not depend on a server, on GemBridge or on
Gemini.** It works complete and alone, offline for frequent
work, on your PC, server or phone. GemBridge is an **optional**
external hand for large assignments; without it, Chase carries
on and the assignment waits.

The current version is always the badge above and
[Releases](https://github.com/iglm/chase/releases/latest) — this
README does not freeze a number that goes stale tomorrow; history
and per-version notes in [CHANGELOG.en.md](CHANGELOG.en.md)
> Talking to Chase needs no Telegram or WhatsApp: `chase` opens the terminal chat and `chase desktop` the local desktop chat.

Installers and the APK
are published per stable release on
[Releases](https://github.com/iglm/chase/releases); an installed
Chase updates with `/update` —verified SHA-256, previous
version backed up, and no checksum means no install— so no
client stays old without knowing.

## What Chase is and is not

| Chase is | Chase is not |
|---|---|
| A personal agent in one Go binary, local first | A cloud service or an account to create |
| Deterministic hands at 0 tokens, model only for language and judgment | Its own language model or an API reseller |
| Markdown brain memory the owner can read and edit | A black box keeping your data on someone else's server |
| Autonomy with brakes: consequential actions ask first | An autopilot that pays, publishes or deletes alone |
| Complete without GemBridge, Telegram or WhatsApp | Dependent on a server, GemBridge or Gemini |
| MIT open source, installable on humble hardware | A plugin store or an installer with telemetry |

## Philosophy (non-negotiable)

1. **Token efficiency as a way of life and work**: deterministic
   work runs locally at 0 tokens and the model enters only for
   language and judgment, under a hard budget and ledger.
2. **Open source is indispensable**: MIT, bilingual docs.
3. **Humble hardware first**: old PCs, little RAM, USB and Termux
   first, scaling to high-end machines.
4. **Accessible to the general public**: natural language and a
   simple choice between a local model or your own API.
5. **No friction between layers**: Go agent, ChaseOS Alpine today
   and native by stages, with explicit contracts between pieces.
6. **Autonomy with brakes**: payments, publishing, deletions and
   signatures need prior authorization; secrets never go in repos
   or chat.
7. **Technical honesty**: facts, assumptions and unknowns are kept
   apart, and nothing is announced without verifiable proof.

## Budget and brakes

- Per-turn and per-day caps, a JSONL ledger that never stores your
  question text, and fail-closed behavior: without budget, a
  deterministic answer or a declared refusal, never silent spend.
- Expensive work is estimated and declared before spending; the
  provider-reported cost is recorded.
- No arbitrary shell, fail-closed allowlist, anti-SSRF, atomic
  0600 state and confirmation bound to the exact order for
  destructive or consequential actions.
- Licenses for every piece, what is redistributed and what is not:
  [docs/licencias.en.md](docs/licencias.en.md).

## Evidence, not smoke

![Tokens: Chase versus Hermes](docs/assets/tokens-chase-vs-hermes.svg)

- Same task measured on 2026-12-15: **Chase 772 tokens versus
  Hermes's 15,565**. Honest scope: one task, one run per agent and
  different models; it measures the context each loads per turn,
  not general superiority
  ([docs/chase-vs-hermes.en.md](docs/chase-vs-hermes.en.md)).
- **1,000 offline tests at 1,000/1,000** on 2026-12-15. Honest
  scope: the same battery used to fix it (729 → 1,000), no held-out
  set, and it does not run in CI; it proves those 1,000
  deterministic tasks, not all of Chase
  ([docs/pruebas-1000.en.md](docs/pruebas-1000.en.md)).
- Professional benchmark with failures documented, not hidden
  ([docs/benchmark-profesional.en.md](docs/benchmark-profesional.en.md)).
- Honest agent-by-agent comparison, weaknesses included
  ([docs/comparativa-agentes.en.md](docs/comparativa-agentes.en.md)).
- Model head-to-head with cost per correct answer

## How it works inside

![Chase architecture](docs/assets/arquitectura-chase.svg)

1. **Model-first fluid conversation with a shadow referee** —
   the model converses, PyBot rules accelerate without
   gatekeeping and deterministic work (time, date, status,
   budget, memory) resolves without a model; for current
   events, web search first with cited sources.
2. **Local tools first** — exact calculation, conversion, data,
   documents and planning in Go.
3. **Brain memory** — `MEMORY.md` index <10 KB + topics +
   journals; local BM25/semantic search, relevant fragments
   only.
4. **Budgeted packer** — short system + thread + fragments that
   fit + question; per-turn and per-day caps, JSONL ledger,
   fails closed.
5. **Plan before executing** — 5-field plan, steps with state
   and evidence, batched local steps, done-check.
6. **Tiered models** — cheap daily, strong only sparingly;
   probe-verified automatic fallback chain.
7. **On-demand skills** — one-line index; the body loads only
   on topic match.

## Capability map and guides

| Capability | Status | Guide |
|---|---|---|
| Go stdlib architecture, 0 local tokens, minimal model | Available | [docs/ARCHITECTURE.en.md](docs/ARCHITECTURE.en.md) |
| Author's own repository technologies, with credits | Available | [docs/tecnologias-del-autor.en.md](docs/tecnologias-del-autor.en.md) |
| Own-repository Go integration (wave 1) | Available | [docs/ARCHITECTURE.en.md](docs/ARCHITECTURE.en.md) |
| Universal skills: case files, timelines, evidence (0 tokens) | Available | [docs/habilidades-universales.en.md](docs/habilidades-universales.en.md) |
| Phase A/B: hardening + local tools (duplicates, tables, ledger, photo GPS, encrypted backup, doctor) | Next stable via `/update` | [docs/fase-a-b-blindaje-herramientas.en.md](docs/fase-a-b-blindaje-herramientas.en.md) |
| Fieldwork: farm registry/spreadsheets, visit programming, travel allowances (0 tokens) | Available | [docs/trabajo-de-campo.en.md](docs/trabajo-de-campo.en.md) |
| Local interconnection graph (desktop/Android) | Available | [docs/GRAPH_ENGINEERING.en.md](docs/GRAPH_ENGINEERING.en.md) |
| Offline with tiny models + frontier without fear | Available | [docs/OFFLINE_AND_MODELS.en.md](docs/OFFLINE_AND_MODELS.en.md) |
| Auxiliary models by class: definition, local with no API, live prices | Available | [docs/modelos-auxiliares.en.md](docs/modelos-auxiliares.en.md) · [docs/auxiliares-locales.en.md](docs/auxiliares-locales.en.md) |
| Safe Binance Spot, read-only by default | Available | [docs/TRADING.en.md](docs/TRADING.en.md) |
| Universal trading and technical-analysis engine (optional module) | Available, paper/read-only by default | [docs/TRADING.en.md](docs/TRADING.en.md) |
| Chase Business: CPM/PERT, earned value, KPIs, Pareto/RFM, break-even (local and free) | Available, 0 tokens | [docs/negocios.en.md](docs/negocios.en.md) |
| Paper trading analytics: rolling correlation, calendar windows, AR(p) baseline, record with costs | Available, analysis/paper only | [docs/TRADING.en.md](docs/TRADING.en.md) |
| Connectors, MCP and CLI | Available | [docs/conectores-mcp-cli.en.md](docs/conectores-mcp-cli.en.md) |
| Binance/crypto donations | Active | [Support Chase](#support-chase) · [.github/FUNDING.yml](.github/FUNDING.yml) |
| PyBot shadow-referee rules (0.02) | Available | [docs/reglas-pybot.en.md](docs/reglas-pybot.en.md) |
| Model-first fluid conversation, 4-layer memory (0.03) | Available | [docs/conversacion-fluida.en.md](docs/conversacion-fluida.en.md) |
| Desktop control center, 102 wired buttons (0.04) | Available | [docs/desktop-chats.en.md](docs/desktop-chats.en.md) |
| Parallel subagent little queue, never blocks | Available | [docs/filita.en.md](docs/filita.en.md) · [docs/swarm-subagentes.en.md](docs/swarm-subagentes.en.md) |
| Termux and every-platform expert | Available | [docs/termux-experto.en.md](docs/termux-experto.en.md) · [docs/plataformas-experto.en.md](docs/plataformas-experto.en.md) |
| Wasm plasmids in an isolated box, 0 tokens | Available | [docs/plasmidos-wasm.en.md](docs/plasmidos-wasm.en.md) |
| Real phone and device diagnosis, 0 tokens (0.06) | Available | [docs/version-0.06.en.md](docs/version-0.06.en.md) |
| Live conversation thread with token cap (0.06) | Available | [docs/hilo.en.md](docs/hilo.en.md) |
| Legal adult content with no censorship of its own (0.06) | Available | [docs/sin-filtros-propios.en.md](docs/sin-filtros-propios.en.md) |
| Short Step 1 selector and guided setup that opens by itself (0.05) | Available | [docs/setup.en.md](docs/setup.en.md) |
| Release history | Up to date (0.06) | [CHANGELOG.en.md](CHANGELOG.en.md) |

## What is in the backpack

![120 deterministic tools](docs/assets/herramientas-120.svg)

- **Natural language, no commands to learn**: search, read a
  link, remember, schedule, create a project or assign Gemini
  work in normal sentences. `/update`, `/goal` and `/status`
  exist but are never required.
- **Preloaded Go tools**: calculator and conversions —Colombian
  arroba, coffee carga and fanegada included—, multi-step
  finance, statistics and agriculture chaining, a master
  catalog of **120 deterministic tools**, universal and
  advanced Excel/PDF/repo suites. All local, no shell.
  Real, verifiable count: `Catalog()` holds **116 entries**;
  one of them dispatches the 120-tool master catalog, so
  there are **235 callable names** (115 + 120, no overlaps).
  A test ties these figures to the real catalog so they
  cannot inflate silently.
- **Data, formats and heavy books**: CSV/TSV/JSON with
  Colombian numbers, office files, SHA-256 conversion records,
  PDF with per-page citations —ToUnicode map, never cites
  unreadable text—, EPUB and whole-folder reading with local
  semantic memory and per-document citations.
- **Cited internet**: public-link reading without account or
  cookies via
  [lectura-web-universal](https://github.com/iglm/lectura-web-universal),
  keyless search by default, [1][2] sources with an
  invented-citation gate. Weather, RSS headlines and official
  TRM always with source and time.
- **Daily use**: reminders with snooze, notes, lists and
  tasks, local calendar with `.ics` export, documents, project
  mode, local mail that **never sends on its own**, shell-free
  automations and declared voice notes.
- **Diverse connectors, MCP and CLI**: one registry on desktop, Android, Termux and Linux; say “conectores” and Chase lists what is active on that device at 0 tokens ([docs/conectores-mcp-cli.en.md](docs/conectores-mcp-cli.en.md)).
- **Safe Binance Spot**: native Go stdlib client, testnet and read-only by default, withdrawals blocked in code; “saldo binance”, “precio binance BTCUSDT” and test orders at 0 tokens ([docs/BINANCE.en.md](docs/BINANCE.en.md)).
- **Channels**: terminal CLI, local desktop, Telegram with
  owner-approved pairing, WhatsApp with a fail-closed allowlist
  and safe shell-free cron. The native Android APK code exists in
  the repo —chat, Keystore-encrypted settings, Spanish voice and
  OCR— but the APK is **not published** because of the stable
  keystore blocker; on Android today you use Termux or
  Telegram/WhatsApp.
- **`/goal`, planner and prompt improver**: persistent planned
  goal, plan engine with dependencies and mandatory evidence,
  and a 0-token request translator. Good planning saves hours.
- **Optional Gemini delegation via GemBridge**:
  `chase-gembridge-v1` contract, atomic lease and heartbeat,
  evidence-and-hash delivery, mechanical verification in Chase.
  Producer ≠ verifier.
  [docs/contrato-chase-gembridge.en.md](docs/contrato-chase-gembridge.en.md)

![Optional GemBridge](docs/assets/gembridge-opcional.svg)

## Pick your door: the short Step 1 selector

![Chase choosing a provider among several doors](docs/assets/proveedores-chase.webp)

Chase speaks **OpenAI-compatible Chat Completions**, so you are
not married to one API. On install, the guided setup opens by
itself and its Step 1 is a short six-option screen, not an endless
list: **OpenRouter** recommended with Enter, the **LOCAL MODEL
RECOMMENDED BY CHASE** for your machine's real memory,
preconfigured **7API** where you only paste the key, guided
**Custom**, see every provider with search by name, or continue
with no model for now. It accepts a number or a name —`local`,
`7api`, `custom`, `ollama`, `groq`— and the full list below lives
behind "see all":

**OpenRouter** (recommended) · Google Gemini · OpenAI · Groq ·
Together AI · DeepSeek · Mistral AI · xAI · **OmniRouter.app** ·
local **9Router** · local **OmniRoute** · LiteLLM Proxy ·
Ollama Cloud · local Ollama · LM Studio · FreeLLM/freelm ·
llama.cpp · LocalAI · vLLM · Jan · GPT4All · any other
OpenAI-compatible API.

Chase suggests **OpenRouter**, each platform's **official API**,
or a **local model** on your machine; it does not recommend
grey-area platforms. An existing compatible configuration keeps
working without appearing as a recommendation.

```bash
CHASE_PROVIDER=openrouter
OPENROUTER_API_KEY=your-key

# or a local gateway running on your machine:
CHASE_PROVIDER=9router
NINE_ROUTER_API_KEY=your-key
```

One provider's key is never silently sent to another host, and
changing doors does not open the wallet: hard budget and
ledger rule the same. Full table, look-alike names explained
and rules: [docs/proveedores.en.md](docs/proveedores.en.md).

Without a key, Chase works deterministic + memory at 0 tokens.
Keys go only through the environment or Android Keystore,
never in repo files or chat; the ledger never stores question
text.

## Install and first test

> ⬆️ The one-step install commands are **at the very top, in
> [Install Chase](#-install-chase--one-command)**. This section
> is the detail and building from source.

![Chase platforms](docs/assets/plataformas-chase.svg)

Linux, macOS, Windows, Termux and Android APK:
[docs/instalacion.en.md](docs/instalacion.en.md) ·
[docs/android.en.md](docs/android.en.md) ·
[docs/plataformas.en.md](docs/plataformas.en.md) —what to
expect per platform, honest Android limits without imposing
them on desktop—.

```bash
go build -o chase ./cmd/chase
./chase setup                  # guided setup, short Step 1 selector
./chase "diagnose my phone"     # local device diagnosis, 0 tokens
./chase "what time is it?"      # deterministic, 0 tokens
./chase "convierte 2 cargas a kilos"
./chase "planifica: vender mi libro sin gastar tokens"
./chase -dry "how do I save tokens?"   # shows prompt and estimate
```

And on Telegram, no commands to learn:

```text
lee la carpeta /path/to/my/books
busca fertilización en café en mi carpeta
recuérdame mañana a las 7 buscar el precio del café
/goal vender mi libro sin gastar tokens
/update
```

## Repository layout

```
cmd/chase/     CLI and services (Telegram, WhatsApp, scheduler)
internal/      110 packages: router, tools, memory, plan, goal,
               budget, model, library, pdfread, datatable,
               delegate, gembridge, telegram, whatsapp, updater…
android/       native APK code (not published yet); same Go binary as libchase.so
docs/          bilingual ES/EN docs with images and diagrams
benchmarks/    reproducible harness and raw data
examples/      fictional example brain
deploy/        sample systemd units
scripts/       one-line installers
```

Go 1.23, standard library and two dependencies declared in
`go.mod`: `github.com/iglm/lectura-web-universal`, our own
web-reading engine, and `github.com/tetratelabs/wazero` for the
sandboxed Wasm plasmids. No arbitrary shell, no session cookies, no downloadable
plugins, anti-SSRF, fail-closed allowlists and atomic 0600
state. Full hardening:
[docs/endurecimiento.en.md](docs/endurecimiento.en.md) ·
[docs/blindaje-integral-chase-go.en.md](docs/blindaje-integral-chase-go.en.md).

## Technologies from the author's other repositories

Chase brings together technologies created by **Lucas Mateo
Tabares Franco** in his other repositories, adapted to Go and one
binary:
[lectura-web-universal](https://github.com/iglm/lectura-web-universal)
as its own web-reading dependency, his own
[turbovec-companion](https://github.com/iglm/turbovec-companion) in
semantic memory, account-free X/Facebook companions, optional
delegation via
[gembridge-companion-go](https://github.com/iglm/gembridge-companion-go)
and the public continuity and research method. The private brain
never enters; from the public one, only method. Canonical map with
credits, licenses, what is integrated, what is optional and how
Chase updates when the author improves a companion:
[docs/tecnologias-del-autor.en.md](docs/tecnologias-del-autor.en.md).
Wave-1 integration map (which Go repo already lives in Chase, what is
a reimplementation, what is optional and what is not claimed yet):
[docs/integracion-repos-go.en.md](docs/integracion-repos-go.en.md).
Cerebro interconnection graph, local and at 0 tokens
(desktop, Android and `chase graph`):
[docs/grafo-interconexiones.en.md](docs/grafo-interconexiones.en.md).

## Tiny offline models and frontier without fear

Because Chase spends so few tokens, a tiny local model with no
agentic skills can carry it **offline** —Chase is the agent:
local tools first, a micro-task with shrunk context, a strict
contract, cleaning and one repair— and a **frontier** model is
used without fear, rarely and with minimal context. **6 models
from 360M to 3B actually tested with a 2048 context** (RAM, disk,
tokens and result per model): 2 GB RAM → Qwen2.5-0.5B, 4 GB or more →
Qwen2.5-1.5B (Apache-2.0; the 3B was dropped over its research-only license). Recipe, `tiny`/`frontier`
profiles and honest limits:
[docs/modelos-pequenos-offline-frontera.en.md](docs/modelos-pequenos-offline-frontera.en.md).

## Chase ecosystem: which repo does what

| Piece | What it is | Link |
|---|---|---|
| **Chase** (this repo) | The agent: single Go binary, Markdown brain, local hands, model only when needed | [iglm/chase](https://github.com/iglm/chase) · [showcase](https://chase.lucasmateo.cloud) |
| **ChaseOS** | Boot shell: Alpine USB today, native Rust kernel tomorrow; no agent logic in boot | [iglm/chase-os](https://github.com/iglm/chase-os) |
| **lectura-web-universal** | Own web-reading dependency: read public links with no account or cookies | [iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal) |
| **GemBridge** (optional) | External hand for large Gemini tasks; Chase is complete without it | [docs/gembridge.en.md](docs/gembridge.en.md) |
| **Tutorial videos** | 30 videos in learning order with practice | [docs/videos-tutoriales.en.md](docs/videos-tutoriales.en.md) |
| **Blockchain with judgment** | Signed hash chain, did:key identity, free Bitcoin anchoring, ERC-8004 and x402; no token, no personal data on-chain | [docs/blockchain.en.md](docs/blockchain.en.md) |

## Local model without depending on anyone

Chase **downloads and runs by itself** the local model that fits
your RAM, with its own SHA-256-verified engine: no Ollama and no
manual installs. Same in terminal, desktop and Telegram, in
natural language:

| Your RAM | Recommended model | How |
|---|---|---|
| Under 2 GB | Cheap API or 0-token deterministic mode | `chase setup` |
| 2 GB | Qwen2.5 0.5B (Apache-2.0) | Say “download it” or `chase modelo-local` |
| 4 GB or more | Qwen2.5 1.5B (Apache-2.0) | Say “download it” or `chase modelo-local` |

Details, optional engines and limits:
[docs/local-model-by-hardware.en.md](docs/local-model-by-hardware.en.md)
· [docs/OFFLINE_AND_MODELS.en.md](docs/OFFLINE_AND_MODELS.en.md).

## Frontend, connectors and MCP

Since 0.04 `chase desktop` is a control center inspired by
Hermes without copying its code, with **102 wired buttons** for
the little queue, tools, memory, files and budget, sessions you
can duplicate, clear and export, system theme, shortcuts and
accessibility: main chat and parallel chats, connectors and MCP
servers addable from the interface itself, graph, notes and
settings. Guide:
[docs/desktop-chats.en.md](docs/desktop-chats.en.md) ·
[docs/conectores-mcp-cli.en.md](docs/conectores-mcp-cli.en.md).

## Connect Chase to your platform (API or CLI)

Chase plugs into multi-agent platforms through both doors.
Intuitive step-by-step guide for the typical platform form
(Display name, Base URL, API key, Model name, Fetch Models,
Save agent; plus the Local CLI tab):
[docs/conectar-plataforma.en.md](docs/conectar-plataforma.en.md). What each channel promises and how parity between API, CLI and the simulated channel is tested: [docs/matriz-canales.en.md](docs/matriz-canales.en.md).

**OpenAI-compatible API** (`POST /v1/chat/completions`,
`GET /v1/models`, single model `chase` with automatic internal escalation, SSE streaming
with `"stream": true`). Session via the `X-Chase-Session` header
or the body's `user` field. With no token it answers loopback
only; for another machine or platform set the token and address:

```bash
export CHASE_AGENT_API_TOKEN="your-secret-token"
export CHASE_API_ADDR="0.0.0.0:8765"
chase api
curl http://127.0.0.1:8765/v1/chat/completions \
  -H "Authorization: Bearer $CHASE_AGENT_API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"model":"chase","user":"my-platform","messages":[{"role":"user","content":"hi, what can you do?"}]}'
```

**CLI agent** with persistent multi-turn JSON Lines (one line in,
one line out, process stays alive between turns):

```bash
chase agent
{"message":"hi","session":"my-platform"}
{"reply":"...","route":"cheap","input":10,"output":5,"session":"cli:my-platform"}
```

And the classic one-shot: `chase "your message"`.

## Status and honest limits

Full verifiable picture: [docs/ESTADO.en.md](docs/ESTADO.en.md) ·
architecture: [docs/arquitectura.en.md](docs/arquitectura.en.md) ·
tools: [docs/herramientas-locales.en.md](docs/herramientas-locales.en.md).

No topic filters or sermons of its own, and no censorship over
legal adult content between adults, by the owner's express
decision: any legal topic flows without Chase limiting it, and if
the chosen provider or model refuses it, Chase tries another
route and declares that refusal as someone else's decision, never
its own. The only limits of its own are legal —minors,
non-consensual, illegal— and operational (secrets, confirmation
for destructive/consequential actions, anti-SSRF, no covert
shell):
[docs/sin-filtros-propios.en.md](docs/sin-filtros-propios.en.md).

Declared pending items: **no published APK (keystore
blocker)**, **ISO/ChaseOS untested on real hardware** (validated
in a virtual machine); Termux already installed successfully on
the owner's real OPPO Reno 7a and the diagnosis test on that same
device is still pending, dedicated WhatsApp number for real
sending, voice/OCR test on the owner's real phone, iPhone
designed but not built —needs Mac/Xcode—, locally signed APK
—no Play Store; Chase depends on no store— and the real
14-day savings measurement to confirm the yearly projection.
Repo pruning audit:
[docs/auditoria-poda-repo.en.md](docs/auditoria-poda-repo.en.md).

## Support Chase

Chase is free and open source under the MIT license, and it will stay
that way. If you find it useful and want to support its development,
you can make a voluntary donation through the channels below. Donating is not required to use it, does not buy features or
support, and does not change the license.

- **Binance Pay ID (Binance UID):** `73300140`

<details>
<summary>Cryptocurrency donation</summary>

- **USDT (BEP20 / BNB Smart Chain network):** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (Bitcoin network):** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (Tron / TRC20 network):** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

Before sending cryptocurrency, always verify the network and the full
address in this section: sending on the wrong network can cause the
funds to be lost. For USDT, use only the BEP20 network shown above, and for TRX only
the Tron (TRC20) network; Binance TRX minimum deposit: over 0.99 TRX.

</details>

PayPal will be activated once a confirmed public `paypal.me` link
exists; for privacy, no personal email address is published.

---

<div align="center">

**Chase does not want to be the agent that talks the most.
It wants to be the one that does the most work per token.**

🐶 *Small, loyal and always attentive — without overspending.*

</div>
[Download Chase](docs/descargar.en.html) · [iPhone PWA](docs/pwa-iphone.en.md)
