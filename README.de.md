<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### Der leichte persönliche Agent, der mit den Händen arbeitet und den Mund nur benutzt, wenn es nötig ist

**[⬇️ Installieren](#-instalar-chase--un-solo-comando)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[Anbieter](docs/proveedores.md) ·
[Technologien des Autors](docs/tecnologias-del-autor.md) ·
[Status](docs/ESTADO.md) ·
[Kleine Warteschlange](docs/filita.md) · [Intelligente Warteschlange](docs/cola-inteligente.md) · [Bakterielles Design](docs/diseno-bacteriano.md) ·
[📱 Termux-Experte](docs/termux-experto.md) · [🖥️ Experte auf allen Plattformen](docs/plataformas-experto.md) ·
[🎬 Tutorialvideos](docs/videos-tutoriales.md)

**Autor: Lucas Mateo Tabares Franco · MIT-Lizenz · Go · Eine einzige Binärdatei**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Schaufenster](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, der echte Shih Tzu von Lucas Mateo Tabares Franco](docs/assets/hero-chase.webp)

*Chase ist nach Lucas' Shih Tzu benannt: klein, treu und
immer aufmerksam. Er bellt nicht wegen allem. Zuerst schaut er, rechnet,
sucht in seinem Gedächtnis… und nur wenn nötig spricht er mit dem Modell.*

</div>

<div align="center">

> **Neu in 0.70 — zehn Pure-Go-Fronten mit 0 Tokens und verdrahtete Module:** verstärkte Selbstverbesserung, persistentes RAG, `fuzzy-match`, `simhash-dup`, `extraer-claves`, `json-patch`, `grafico-svg` mit Streudiagramm, `walkforward-paper`, `cola-mmc` und `html-a-md`, auf den 115 erreichbaren Modulen mit sicherer Allowlist aus 0.69. Echte Zahl: **156 Einträge / 275 aufrufbare Namen** lokal. Veröffentlichte Installer: v0.69 (21 Dateien) und ChaseOS v0.69-debian ISO; v0.70 wird nach demselben Standard abgeschlossen. Details am Ende dieser README und in [docs/version-0.70.en.md](docs/version-0.70.en.md).

## ⬇️ Chase installieren — ein einziger Befehl

**Kopieren, einfügen, Enter. Keine komplizierten URLs, nichts zu kompilieren.**
Am Ende öffnet sich die geführte Einrichtung von selbst; danach nur `chase`.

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

### 🤖 Android — direktes APK

**Android: [⬇️ Chase.apk herunterladen](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** — APK, signiert mit dem stabilen Chase-Schlüssel; öffne es auf deinem Telefon und erlaube die Installation aus dem Browser, wenn Android danach fragt.
· Alle Plattformen und Versionen:
[Releases](https://github.com/iglm/chase/releases)

### 📦 Installationsprogramme direkt herunterladen (ohne Befehle)

| Dein Gerät | Herunterladen | Was du tust |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-windows-amd64.zip)** | Entpacken und `chase.exe setup` ausführen; dann `chase.exe` |
| 🤖 Android (Telefon) | **[⬇️ Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** | Herunterladen, Datei öffnen und über die vorherige installieren: deine Daten und Konfiguration bleiben erhalten |
| 💾 Tragbares USB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-usb-portable.zip)** | Auf dem USB entpacken, den Telegram/Desktop-Starter öffnen; Anleitung: [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB-Mini-Betriebssystem | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chaseusb.apkovl.tar.gz)** | Einen x86_64-PC von USB mit minimalem Alpine und Chase in der Konsole starten; Anleitung: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/Server | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.deb)** | Entpacken (oder `sudo apt install ./chase-linux-amd64.deb`) und `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-arm64.tar.gz)** | Entpacken und `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-amd64.tar.gz)** | Entpacken und `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-termux-android-arm64.tar.gz)** | Oder ein kurzer Befehl in Termux: `curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh \| sh`, dein erster Erfolg ist das Nur-Lese-Audit `chase plataforma` (Alias `chase termux`, seit 0.01) und dann `chase setup`; Anleitung: [docs/termux-experto.md](docs/termux-experto.md) · [alle Plattformen](docs/plataformas-experto.md) |
| 📱 iPhone (PWA) | Kein Store: Safari → Teilen → Zum Home-Bildschirm | Anleitung: [docs/pwa-iphone.md](docs/pwa-iphone.md) |
| 🐧 Linux ARM64 / Raspberry Pi 64-Bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.deb)** | Entpacken oder das `.deb` installieren und `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-386.tar.gz)** | Alte Geräte und kleine Boards |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-s390x.tar.gz)** | Server und besondere Architekturen |
| 🔐 Download prüfen | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/download/v0.70/SHA256SUMS.txt)** | Vergleiche die SHA-256 deiner Datei |
| 🗂️ Alle Versionen | **[Releases](https://github.com/iglm/chase/releases)** | Vollständige Installationsgeschichte |

> Du hast Chase schon installiert: lade nichts herunter, schreibe **`/update`**
> im Chat, und er steigt allein auf die neueste stabile Version.

<div align="center">

Am Ende, auf jedem System:

Die geführte Einrichtung öffnet sich bei der Installation von selbst: kurzer Bildschirm
mit VON CHASE EMPFOHLENEM LOKALEM MODELL, vorkonfiguriertem 7API,
OpenRouter und Custom → **`chase`** öffnet den Chat · **`chase desktop`** den für den
Desktop. Telegram ist optional, niemals Voraussetzung. Vor dem großen Download des lokalen Modells bietet die geführte Einrichtung die Hilfsmodelle nach deinem RAM an.
Einmal installiert, aktualisiert er sich allein mit **`/update`**.

Detail je Plattform: [docs/instalacion.md](docs/instalacion.md) · Unter Linux erstellt das Installationsprogramm die **Chase**-Verknüpfung in deinem Anwendungsmenü und warnt, wenn `~/.local/bin` in deinem PATH fehlt; deinstallieren: `sh ~/.local/share/chase/uninstall.sh` (behält deine Konfiguration und dein Gehirn).

🎬 **Siehst du es lieber im Video?** Interaktiver Tutorialweg aus 30 Videos, in Lernreihenfolge und mit Übung nach jedem: [Chase von null — Tutorialvideo-Playlist](docs/videos-tutoriales.md)

</div>

## 📊 Chase v0.70 und ChaseOS v0.69-debian: echte Versionen, Plattformen und Installer

Data verified against the real releases on 2026-12-23: [Chase v0.70](https://github.com/iglm/chase/releases/tag/v0.70) (2026-12-23, 21 files) is the standalone agent; [ChaseOS v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) (2026-12-22, 5 files) is the bootable operating system and ships Chase v0.69 preloaded. They are different versions and are not mixed. Every link is direct and versioned, with each file's real size in bytes.

### Current versions compared

| Piece | Version and date | What it is | Where |
|---|---|---|---|
| **Chase** | v0.70 · 2026-12-26 | The lightweight personal agent (single Go binary) for your everyday system | [iglm/chase](https://github.com/iglm/chase) · [release v0.70](https://github.com/iglm/chase/releases/tag/v0.70) |
| **ChaseOS** | v0.69-debian · 2026-12-25 | Bootable Debian operating system with Chase v0.69 preloaded | [iglm/chase-os](https://github.com/iglm/chase-os) · [release v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) |
| **Vitrina / Showcase** | 2026-12-26 | chase.lucasmateo.cloud | [chase.lucasmateo.cloud](https://chase.lucasmateo.cloud/) · [site/](https://github.com/iglm/chase-os/tree/main/site) |

### Every Chase v0.70 installer (21 files, real sizes)

| Plattform | Datei (Direktdownload) | Echte Größe |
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

### Was willst du? Wo ist es? Wie geht es?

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

## 🧪 Adversarialer Benchmark: 1.000/1.000

Am 2026-12-17 bestand Chase eine echte adversariale Batterie gegen die kompilierte Binärdatei: **1.000/1.000 Fälle im bezahlten Modell und 1.000/1.000 im lokalen Modell** (Qwen2.5-1.5B mit llama.cpp, ohne Ollama), 10 Kategorien × 100, versteckter Holdout 100/100 in beiden Engines und 30/30 schwere Aufgaben. Wo Go rechnet, sucht oder aggregiert, gleicht das lokale dem bezahlten. Ehrlicher Status: Linux + Telegram per Batterie getestet; ChaseOS in virtueller Maschine validiert, echte Hardware ausstehend.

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

## 🚀 0.46 — independent verifier

Chase produces, another process verifies as an adversary and no delivery put through the gate ships as finished unless it passes deterministic criteria with evidence: producer different from verifier, local zero-token layer ruling over any model (it can block, never approve alone), claim without evidence and external effect without receipt block, secret blocked without showing the value, `pass`/`fail`/`needs_human` verdicts and at most two automatic rounds. Activation: `chase verificar ejemplo`, `chase verificar <caso.json>`, `/verificar` and `herramienta_verificador`. Honest: PDF pages approximate, adversarial model off by default, ChaseOS is at v0.53 (with Chase v0.67 preloaded). Detail: [docs/version-0.46.en.md](docs/version-0.46.en.md) · [docs/verificador-independiente.en.md](docs/verificador-independiente.en.md).

## 🚀 0.45 — phone boost by offloading heavy work

Heavy work (transcription, OCR, video, long PDFs, price spreadsheets, large models) offloads to your own server so the phone only captures and shows; offline it queues instead of choking the device. Storage relief previews what weighs most and only moves confirmed items to Chase's trash, never permanent deletion. ColorOS guide: 0.5× animations, fixed 90 Hz, unrestricted battery, verified. Honest: without a special permission Chase cannot sleep other apps; real Reno7 test still owed; ChaseOS remains 0.39. Detail: [docs/version-0.45.md](docs/version-0.45.md) · [docs/potencia-celular.md](docs/potencia-celular.md).

## 🚀 Neuigkeiten 0.44 — Fristen brechen wirklich ab und keine unsichere Wirkung wird blind wiederholt

Interne Härtung in einfacher Sprache: Wenn die Frist einer Mission abläuft, bricht Chase die Arbeit jetzt wirklich ab (vorher hörte er nur auf zu warten und der verwaiste Rest gab weiter aus), der Subagenten-Schwarm hat eine globale Frist und hängt nicht, und die Kanäle überstehen Stöße, ohne unbegrenzt Arbeit anzuhäufen. Außerdem wird jede Wirkung nach außen —eine SMS, ein Anruf, eine Telegram- oder WhatsApp-Nachricht, eine Order— vor dem Versand in einem dauerhaften Register festgehalten: Fällt das Netz ohne Bestätigung aus, wiederholt Chase sie nicht blind; er lässt sie in sichtbarer Quarantäne, damit der Besitzer sie mit einem genauen Satz auflöst (`chase efectos`), und wo es eine Sonde gibt (Binance), prüft er selbst. Ehrlich: Der Abbruch ist kooperativ, ohne Sonde wartet Mehrdeutiges auf deinen Satz, und diese Version ist noch nicht auf echter Hardware validiert (Reno7 ohne Signal, Xbox, Linux+Telegram); ChaseOS bleibt bei 0.39. Details: [docs/version-0.44.md](docs/version-0.44.md) · [docs/efectos-inciertos.md](docs/efectos-inciertos.md).

## 🚀 Neuigkeiten 0.40–0.43 — die APK und Termux, auf einem echten Telefon getestet

Vom Besitzer auf seinem OPPO Reno7 getestet (2026-12-21): Die APK findet Termux von selbst, importiert die Konfiguration, die du bereits in Termux hattest (jeder Anbieter aus dem Katalog, im Keystore verschlüsselt, ohne deine eigene Konfiguration zu überschreiben), und funktioniert mit und ohne Termux. Das Erteilen der Termux-Befehlsberechtigung importiert und startet neu; die Schaltfläche „Konfiguration aus Termux importieren“ gibt an, was importiert wurde oder welches Glied fehlte, ohne Geheimnisse anzuzeigen. `/update` in Termux installiert in den richtigen beschreibbaren Pfad, „verbessere mein Handy“ diagnostiziert das Telefon mit null Tokens, und die APK bringt eine Schaltfläche zum Suchen und Anwenden von Updates mit SHA-256-Prüfung. Details: [docs/version-0.43.md](docs/version-0.43.md) · [docs/apk-termux.md](docs/apk-termux.md).

## 🚀 Neu in 0.34 — echtes /status und /restart, vollständiger Befehlssatz

Ein zentrales Register mit 23 Befehlen erzeugt Hilfe, Telegram-Menü, WhatsApp-Liste und Desktop-Vorlagen. `/restart` startet wirklich neu und meldet sich im selben Chat zurück; `/status` zeigt geprüfte Gesundheit; `/doctor` diagnostiziert mit echten Sonden. Details: [docs/comandos.en.md](docs/comandos.en.md).

## 🚀 Neu in 0.30 — Wellen 2, 3 und 4: 117 neue Fähigkeiten

Ernte von Python-Paketen zu nativem Go, ohne ganze Pakete zu portieren oder einen Python-Interpreter einzubetten: **117 Fähigkeiten** (102 bewertete + 15 neue aus Feld und Redaktion) in 12 internen Modulen, nur Standardbibliothek, kein cgo und keine neuen Abhängigkeiten, jede mit Parität, bewiesen gegen Python als Orakel.

- **Dokumente:** PDF extrahieren/vereinen/teilen/erzeugen, Excel xlsx, Word docx, PowerPoint pptx, OCR-Parsing.
- **Text und Web:** Markdown→HTML, Frontmatter, sauberer Artikel, RSS/Atom, Spracherkennung, TF-IDF, TextRank, Entitäten, Fernández-Huerta-Lesbarkeit, DOI/ISBN/ORCID/BibTeX.
- **Netz und Formate:** HTTP mit Wiederholungen, Sitemaps, Robots, DNS, IP-Subnetze, RDAP, REST, GraphQL, WebSockets, MQTT; JSON Schema, sicheres YAML, TOML, XML/XPath, kolumbianisches CSV, Protobuf, MessagePack, Vorlagen, Monitoring.
- **Feld:** Einheiten, Finanzen Kapitalwert/IRR, Feiertage Kolumbiens, Wiederholungen, Gradtag, ET0 Penman-Monteith, Wasserbilanz, NPK, Verbesserungen, Bewässerung, USDA-Boden, Wasserqualität FAO 29, BBCH-Phänologie.
- **Medien und Werkzeuge:** Bilder, EXIF, WAV, eigene QR- und Barcodes, Krypto/TOTP, Anti-Zip-Slip-Kompression, MIME, ICS, vCard, es-CO-Format.
- **Lernen und Optimierung:** k-Means, kNN, CART, Wald, Logistik, Naive Bayes, PCA/SVD, DBSCAN, Kreuzvalidierung; Holt-Winters, Simplex, Ungarisch, TSP, Monte Carlo, Dijkstra/A*, PageRank, Rucksack.
- **Neu, nicht vorgesehen:** Kirsche→Export-Ernte, Arbeitsfenster, Feldtagebuch je Los, Rost/Bohrer-Inzidenz mit Wilson-Intervallen, Stichproben, Grenzen, Regenregister, Kaffeekosten und Break-even-Punkt, Input-Vergleicher, Nachernte, Baumschule, FEFO-Lager, Manuskript-Inkonsistenzen, Querverweise und validiertes Zenodo-Blatt.

Alles verdrahtet: Modellwerkzeuge in gewöhnlichen Worten (`herramienta_campo`, `herramienta_documentos`, `herramienta_texto`, `herramienta_red`, `herramienta_ml`, `herramienta_nuevas`), explizites Dispatch nach Familie (`campo: festivos 2026`, `citas: doi …`, `red: subred 192.168.1.0/24`) und aktualisierter Katalog. Wasm mit wazero nur, wo es mit reifer signierter Engine pertinent ist; in dieser Welle war natives Go objektiv besser, und so wird es erklärt. Detail: [docs/version-0.30.md](docs/version-0.30.md).

**0.29:** der deterministische Data-Science-Fallback beansprucht auch ohne Modell. **0.28:** lokale Data Science (t-Test, ANOVA, Regression mit p, Reihen, IDW-Geo, Grafiken). **0.27:** deterministisches „descárgalo“ vor dem Modell. **0.26:** echtes Excel mit lebendigen Formeln und `/api`-Auswahl. Vollständige Geschichte in [CHANGELOG.md](CHANGELOG.md).

## 🔓 Keine eigene Zensur

Chase setzt keine eigenen Filter auf legalen Erwachseneninhalt zwischen Erwachsenen, nach ausdrücklicher Entscheidung seines Besitzers. Die einzigen Grenzen sind rechtliche und betriebliche: Minderjährige, Nicht-Einvernehmliches und Illegales werden immer abgelehnt; Destruktives verlangt Bestätigung. Detail in [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

## Die Idee in einem Satz

Chase ist ein persönlicher Agent in einer einzigen Go-Binärdatei: das Modell denkt und unterhält sich; Go führt lokal, deterministisch und zu 0 Tokens alles aus, was Code besser macht —rechnen, suchen, aggregieren, konvertieren, validieren— und gibt Tokens nur aus, wenn Urteil oder Sprache nötig ist.

## Was er ist und was er nicht ist

Er ist ein Agent mit echten Händen: Gedächtnis, Notizen, Agenda, Dokumente, Daten, Web, Kanäle (Telegram, WhatsApp), Desktop, API und CLI, um ihn an Plattformen zu verbinden, lokales Modell, das von niemandem abhängt, und deterministische Werkzeuge. Er ist kein verkleideter Chatbot, kein Ergebnis-Suchsystem und erfindet weder Zahlen noch Zitate: wenn er keinen Beleg hat, erklärt er es.

## Philosophie

Token-Effizienz als Lebensform; bescheidene Hardware zuerst (alter PC, Termux, USB), skalierend bis zur Oberklasse; MIT-Open-Source und mehrsprachige Dokumentation; Autonomie mit Bremsen (Zahlungen, Veröffentlichung, Löschungen und Signaturen verlangen Bestätigung; Geheimnisse niemals in Repos oder Chat); technische Ehrlichkeit mit benanntem Beweis.

## Fähigkeiten und ehrliche Zählung

Echte, prüfbare Zählung: `Catalog()` bringt **133 Einträge**; einer dispatcht den Meister von 120 Unterwerkzeugen, sodass es **252 aufrufbare Namen** lokal zu 0 Tokens gibt, plus die entdeckbaren Modellwerkzeuge. Anleitungen: [Anbieter](docs/proveedores.md) · [Installation](docs/instalacion.md) · [Termux-Experte](docs/termux-experto.md) · [Plattformen](docs/plataformas-experto.md) · [Status](docs/ESTADO.md).

## Chase an deine Plattform verbinden (API oder CLI)

Schreibe in Chase `/api`, und er erzeugt dir den vollständigen kopierfertigen Block (Display name, öffentliche HTTPS Base URL, API key und ein einziges `chase`-Modell, das innen skaliert); `/cli` erzeugt den Befehl mit seinen Argumenten in getrennten Feldern. Anleitung: [docs/conectar-plataforma.md](docs/conectar-plataforma.md).

## Lokales Modell, das von niemandem abhängt

Chase erkennt deinen RAM, empfiehlt das geeignete lokale Modell und lädt es auf den geschlossenen Befehl des Besitzers („descárgalo“) herunter, ausgeführt von der Runtime vor dem Modell. Ohne API und ohne Cloud arbeiten die deterministischen Werkzeuge weiter zu 0 Tokens.

## Ehrlicher Status und Grenzen

Chase 0.44 veröffentlicht, mit Installern für alle Plattformen (21 Dateien im Release) und auf dem Server des Besitzers bereitgestellt, am Ziel verifiziert. APK und Termux sind auf dem OPPO Reno7 des Besitzers getestet: Es importierte seine Termux-Konfiguration und startete mit einem Modell. Deklarierte Grenzen: ChaseOS bleibt bei 0.39 und seine ISO ist nicht auf echter Hardware getestet; vollständiges OCR bleibt eine Schnittstelle ohne signierte Engine; der Test des Besitzers unter Linux und Telegram bleibt die Hürde. Vollständiges Bild in [docs/ESTADO.md](docs/ESTADO.md).

## Ökosystem

[iglm/chase](https://github.com/iglm/chase) der Agent · [iglm/chase-os](https://github.com/iglm/chase-os) das USB/ISO-Betriebssystem · [lucasmateo.cloud](https://lucasmateo.cloud) das redaktionelle Schaufenster des Autors.

## Lizenz

MIT. Autor: **Lucas Mateo Tabares Franco**.

- Safe GemBridge pairing (0.53): `chase pair connect <url>` approves in your GemBridge, read-only by default, no copied tokens; `pause`/`revoke` cut locally. See [docs/version-0.53.en.md](docs/version-0.53.en.md).

---

<!-- m374-mapa-visual -->
## 🗺️ Visuelle Karte des Repositorys

[![Last commit](https://img.shields.io/github/last-commit/iglm/chase?style=flat-square)](https://github.com/iglm/chase/commits) [![Repo size](https://img.shields.io/github/repo-size/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![Top language](https://img.shields.io/github/languages/top/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square)](LICENSE) [![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/iglm/chase?style=flat-square)](https://github.com/iglm/chase/releases/latest)

Diese Karte fasst nur zusammen, was das Repository heute wirklich enthält: 2310 Dateien im Baum, Hauptsprache Go und Lizenz MIT. Die Badges oben sind dynamische GitHub-Badges (letzter Commit, Größe und Sprache), keine handgeschriebenen Zahlen; ändert sich das Repo, ändert sich das Badge von selbst.

### Architektur und Ablauf auf einen Blick

```mermaid
flowchart LR
  U["Benutzer"]
  R["Anfrage in natürlicher Sprache"]
  T["Lokale Werkzeuge zuerst (0 Token)"]
  M["Markdown-Gehirn-Gedächtnis"]
  AI["KI-Modell, nur wenn nötig"]
  CH["Kanäle: Terminal, Android, API/CLI"]
  A["Antwort mit Belegen"]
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

| Was du suchst | Wo es ist | Wie man es nutzt / hineinkommt |
|---|---|---|
| `START_HERE.en.md` | [`START_HERE.en.md`](START_HERE.en.md) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| `START_HERE.md` | [`START_HERE.md`](START_HERE.md) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| Kanäle: Terminal, Android, API/CLI | [`android/`](android/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| Ressourcen und Icons (assets/) | [`assets/`](assets/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| Prüfung und Belege | [`benchmarks/`](benchmarks/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| Kanäle: Terminal, Android, API/CLI | [`bridges/`](bridges/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| Quellcode | [`cmd/`](cmd/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| Isolierter Docker-Container | [`deploy/`](deploy/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| Dokumentation (docs/) | [`docs/`](docs/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| Beispiele | [`examples/`](examples/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| `go.mod` | [`go.mod`](go.mod) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| Quellcode | [`internal/`](internal/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| USB-Stick oder gebrannte ISO | [`portable-os/`](portable-os/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| USB-Stick oder gebrannte ISO | [`portable/`](portable/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| Hausskripte (scripts/) | [`scripts/`](scripts/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| Methode und dokumentierte Fehler | [`strategies/`](strategies/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| Vorlagen und Werkzeuge | [`tools/`](tools/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |
| Spiel im Browser (PWA) | [`xbox/`](xbox/) | Öffne den verlinkten Ordner oder die Datei und folge der eigenen README oder Anleitung. |

### Echte Formen, Plattformen und Versionen

| Form / Plattform | Wo es ist | Ehrliche Notiz |
|---|---|---|
| Windows 10/11 (zip / PowerShell) | [Releases](https://github.com/iglm/chase/releases/latest) | Download und Hinweise auf der verlinkten Releases-Seite. |
| Android APK + Termux | [Releases](https://github.com/iglm/chase/releases/latest) | Download und Hinweise auf der verlinkten Releases-Seite. |
| Linux / macOS (install.sh) | [scripts/](scripts/) | Schritt-für-Schritt-Details in den Abschnitten oben in dieser README. |
| USB portable / ChaseOS | [iglm/chase-os](https://github.com/iglm/chase-os) | Schritt-für-Schritt-Details in den Abschnitten oben in dieser README. |
| v0.54 · v0.53 · v0.52 | [Releases](https://github.com/iglm/chase/releases) | Download und Hinweise auf der verlinkten Releases-Seite. |

Autor: **Lucas Mateo Tabares Franco** · Lizenz MIT · Repository: [`iglm/chase`](https://github.com/iglm/chase)

## OpenRouter auxiliaries (0.62)

`/model auxiliares activar` — one-step optional auxiliary pack (embeddings, rerank, decisions, transcription, speech, image, video), monthly cap, audit log, privacy gate; local mode without an API. [docs/version-0.62.md](docs/version-0.62.md)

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
