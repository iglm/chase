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

**Android: [⬇️ Download Chase.apk](https://github.com/iglm/chase/releases/latest/download/Chase.apk)** — APK signed with Chase's stable key; open it on your phone and allow installation from the browser if Android asks.
· Every platform and version:
[Releases](https://github.com/iglm/chase/releases)

### 📦 Direct installer downloads (no commands)

| Your device | Download | What you do |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/latest/download/chase-windows-amd64.zip)** | Unzip and run `chase.exe setup`; then `chase.exe` |
| 🤖 Android (phone) | **[⬇️ Chase.apk](https://github.com/iglm/chase/releases/latest/download/Chase.apk)** | Download, open the file and install; if you had an old Chase APK, uninstall it first |
| 💾 Portable USB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/latest/download/chase-usb-portable.zip)** | Unzip onto the USB drive, open the Telegram/Desktop launcher; guide: [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB mini operating system | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/latest/download/chaseusb.apkovl.tar.gz)** | Boot an x86_64 PC from USB with minimal Alpine and Chase in the console; guide: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/server | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.deb)** | Unzip (or `sudo apt install ./chase-linux-amd64.deb`) and `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-arm64.tar.gz)** | Unzip and `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-amd64.tar.gz)** | Unzip and `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-termux-android-arm64.tar.gz)** | Or a short command in Termux: `curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh \| sh`, your first success is the read-only audit `chase plataforma` (alias `chase termux`, since 0.01) and then `chase setup`; guide: [docs/termux-experto.md](docs/termux-experto.md) · [every platform](docs/plataformas-experto.md) |
| 📱 iPhone (PWA) | No store: Safari → Share → Add to Home Screen | Guide: [docs/pwa-iphone.md](docs/pwa-iphone.md) |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.deb)** | Unzip or install the `.deb` and `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/latest/download/chase-linux-386.tar.gz)** | Old devices and small boards |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/latest/download/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/latest/download/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/latest/download/chase-linux-s390x.tar.gz)** | Servers and special architectures |
| 🔐 Verify download | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/latest/download/SHA256SUMS.txt)** | Compare your file's SHA-256 |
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

---


## 🧪 Adversarial benchmark: 1,000/1,000

On 2026-12-17 Chase passed a real adversarial battery against the compiled binary: **1,000/1,000 cases on a paid model and 1,000/1,000 on a local model** (Qwen2.5-1.5B with llama.cpp, without Ollama), 10 categories × 100, hidden holdout 100/100 on both engines and 30/30 heavy tasks. Where Go calculates, searches or aggregates, the local model matches the paid one. Honest status: Linux + Telegram tested by battery; ChaseOS validated in a virtual machine, real hardware pending.

## 🚀 What's new in 0.39 — offline hybrid field mode and one visual door

Chase works with no signal and scales when coverage returns: local-first hybrid field mode on every surface, Termux at maximum with the APK wired without destroying the app, atomic single-use approvals, 25 embedded skills, a governed recursive harness in quarantine and a local panel with three-step onboarding and views with no raw JSON. Generic router over the whole live provider catalog. Detail: [docs/version-0.39.en.md](docs/version-0.39.en.md) · start at [START_HERE.en.md](START_HERE.en.md).

## 🚀 What's new in 0.38 — single daemon and RAM that returns

The jcode RAM adoption, reconciled onto 0.37 losing no front: `chase daemon` runs telegram, scheduler, WhatsApp and API/desktop in **one process** with one shared agent and cerebro (the classic modes stay the same; the daemon is not activated in production in this version). Generous soft memory limit on server too, heap returned to the OS after heavy tables and idle, idle cache hibernation, skills and local engine on demand, and declared input ceilings. Measured: post-table PSS for 200k×8 from 351,092 to 36,516 KiB (−89.6%); the peak does not drop, by design. Detail: [docs/version-0.38.en.md](docs/version-0.38.en.md). Installers and ISO await the owner's word.

## 🚀 What's new in 0.37 — reconciled tree, no front lost

Single coordinated repair: waves 5-9, 0.34 commands, management, local tools with model-free discovery, bare-number /model and the price Excel with the HTTP 400 fixed live in one main, with the 0.33 red-CI fixes (management race, memory hijacking the swarm, help missing swarm, battery against live network). Detail: [docs/version-0.37.en.md](docs/version-0.37.en.md). Installers and ISO await the owner's word.

## 🚀 What's new in 0.34 — real /status and /restart, full command set

One central registry of 25 commands generating help, the Telegram menu, the WhatsApp list and desktop templates. `/restart` truly restarts itself and reports back in the same chat; `/status` shows probed health; `/doctor` runs real probes. Detail: [docs/comandos.en.md](docs/comandos.en.md) · [docs/version-0.34.en.md](docs/version-0.34.en.md).

## 🚀 What's new in 0.31 — waves 5 to 9: core, science, live field, data/GIS and gated autonomy

Joint declared closure of waves 5 to 9, integrated in sequence and verified per wave (vet, tests and race): **49 new Go packages** under `internal/nucleo`, `internal/cienciageneral`, `internal/campovivo`, `internal/datosgis` and `internal/autonomia`, standard library only, no cgo, no new dependencies, all in the single binary. Chase is for the planet: general tools for every domain, agriculture is one use case among many; Wasm only as a declared signed plasmid. Wave 5: multiuser RAG with per-user collections, citations and abstention, lazy BM25 store with measured RAM budget. Wave 6: general statistics and science (MILP declared out, signed plasmid). Wave 7: live field and perception, conditionals behind a signed gate only. Wave 8: data/GIS/editorial for every domain. Wave 9: gated autonomy; real actuation is impossible by construction. Wired as model tools (`herramienta_nucleo`, `herramienta_ciencia`, `herramienta_campovivo`, `herramienta_datosgis`, `herramienta_autonomia`) and explicit family dispatch also without a model; open conversation is never hijacked. Installers and ISO wait for the owner's word and were not touched. Detail: [docs/version-0.31.md](docs/version-0.31.md).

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

**0.29:** the deterministic data-science fallback also claims requests without a model. **0.28:** local data science (t-test, ANOVA, regression with p, series, IDW geo, charts). **0.27:** deterministic "descárgalo" before the model. **0.26:** real Excel with live formulas and `/api` selector. Full history in [CHANGELOG.md](CHANGELOG.md).

## 🔓 No censorship of its own

Chase places no filters of its own on legal adult content between adults, by its owner's express decision. The only limits are legal and operational ones: minors, non-consensual and illegal content are always rejected; destructive actions ask for confirmation. Detail in [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

## The idea in one sentence

Chase is a personal agent in a single Go binary: the model thinks and converses; Go executes locally, deterministically and at 0 tokens everything code does better —calculate, search, aggregate, convert, validate— and spends tokens only when judgment or language is needed.

## What it is and what it is not

It is an agent with real hands: memory, notes, calendar, documents, data, web, channels (Telegram, WhatsApp), desktop, API and CLI to connect it to platforms, a local model dependent on nobody, and deterministic tools. It is not a chatbot in disguise, it is not a results search engine, and it invents neither figures nor citations: if it has no evidence, it declares so.

## Philosophy

Token efficiency as a way of life; humble hardware first (old PC, Termux, USB) scaling to high-end; MIT open source and multilingual documentation; autonomy with brakes (payments, publishing, deletions and signatures ask for confirmation; secrets never in repos or chat); technical honesty with named proof.

## Capabilities and honest count

Real, verifiable count: `Catalog()` holds **133 entries**; one dispatches the master of 120 sub-tools, so there are **252 invocable names** locally at 0 tokens, plus the discoverable model tools. Guides: [providers](docs/proveedores.md) · [installation](docs/instalacion.md) · [Termux expert](docs/termux-experto.md) · [platforms](docs/plataformas-experto.md) · [status](docs/ESTADO.md).

## Connect Chase to your platform (API or CLI)

Inside Chase type `/api` and it generates the complete copy-ready block for you (Display name, public HTTPS Base URL, API key and a single `chase` model that scales inside); `/cli` generates the command with its arguments in separate fields. Guide: [docs/conectar-plataforma.md](docs/conectar-plataforma.md).

## Local model dependent on nobody

Chase detects your RAM, recommends the suitable local model and downloads it on the owner's closed order ("descárgalo") executed by the runtime before the model. Without an API and without the cloud, the deterministic tools keep working at 0 tokens.

## Honest status and limits

Chase 0.30 deployed on the owner's server and published on main. Declared limits: ISO/ChaseOS untested on real hardware; Termux tested on the owner's OPPO Reno 7a, not on every brand; full OCR is still an interface without a signed engine; the owner's real test on Linux and Telegram is the gate. The 0.30 installers and ISO await the owner's word. Full picture in [docs/ESTADO.md](docs/ESTADO.md).

## Ecosystem

[iglm/chase](https://github.com/iglm/chase) the agent · [iglm/chase-os](https://github.com/iglm/chase-os) the USB/ISO operating system · [lucasmateo.cloud](https://lucasmateo.cloud) the author's editorial showcase.

## License

MIT. Author: **Lucas Mateo Tabares Franco**.
