<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### Лёгкий личный агент, который работает руками и пользуется ртом только когда нужно

**[⬇️ Установить](#-instalar-chase--un-solo-comando)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[Провайдеры](docs/proveedores.md) ·
[Технологии автора](docs/tecnologias-del-autor.md) ·
[Состояние](docs/ESTADO.md) ·
[Маленькая очередь](docs/filita.md) · [Умная очередь](docs/cola-inteligente.md) · [Бактериальный дизайн](docs/diseno-bacteriano.md) ·
[📱 Эксперт Termux](docs/termux-experto.md) · [🖥️ Эксперт на всех платформах](docs/plataformas-experto.md) ·
[🎬 Обучающие видео](docs/videos-tutoriales.md)

**Автор: Lucas Mateo Tabares Franco · Лицензия MIT · Go · Один бинарный файл**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Витрина](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, настоящий ши-тцу Lucas Mateo Tabares Franco](docs/assets/hero-chase.webp)

*Chase назван в честь ши-тцу Lucas: маленький, верный и
всегда внимательный. Он лает не на всё. Сначала смотрит, считает,
ищет в своей памяти… и только если нужно, говорит с моделью.*

</div>

<div align="center">

> **Новое в 0.70 — десять направлений чистого Go с 0 токенов и подключённые модули:** усиленное самосовершенствование, постоянный RAG, `fuzzy-match`, `simhash-dup`, `extraer-claves`, `json-patch`, `grafico-svg` с диаграммой рассеяния, `walkforward-paper`, `cola-mmc` и `html-a-md`, поверх 115 достижимых модулей с безопасным allowlist из 0.69. Реальный счёт: **156 записей / 275 вызываемых имён** локально. Опубликованные установщики: v0.69 (21 файл) и ISO ChaseOS v0.69-debian; v0.70 завершается по тому же стандарту. Подробности в конце этого README и в [docs/version-0.70.en.md](docs/version-0.70.en.md).

## ⬇️ Установить Chase — одна команда

**Скопировать, вставить, Enter. Без сложных URL, ничего компилировать не надо.**
По завершении управляемая настройка открывается сама; после этого просто `chase`.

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

### 🤖 Android — прямой APK

**Android: [⬇️ Скачать Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** — APK, подписанный стабильным ключом Chase; откройте его на телефоне и разрешите установку из браузера, если Android попросит.
· Все платформы и версии:
[Releases](https://github.com/iglm/chase/releases)

### 📦 Прямая загрузка установщиков (без команд)

| Ваше устройство | Скачать | Что вы делаете |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-windows-amd64.zip)** | Распакуйте и запустите `chase.exe setup`; затем `chase.exe` |
| 🤖 Android (телефон) | **[⬇️ Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** | Скачайте, откройте файл и установите поверх предыдущего: ваши данные и конфигурация сохраняются |
| 💾 Портативный USB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-usb-portable.zip)** | Распакуйте на USB, откройте лаунчер Telegram/Desktop; руководство: [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB мини-операционная система | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chaseusb.apkovl.tar.gz)** | Загрузите ПК x86_64 с USB с минимальным Alpine и Chase в консоли; руководство: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux ПК/сервер | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.deb)** | Распакуйте (или `sudo apt install ./chase-linux-amd64.deb`) и `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-arm64.tar.gz)** | Распакуйте и `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-amd64.tar.gz)** | Распакуйте и `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-termux-android-arm64.tar.gz)** | Или короткая команда в Termux: `curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh \| sh`, ваш первый успех — аудит только для чтения `chase plataforma` (алиас `chase termux`, с 0.01), затем `chase setup`; руководство: [docs/termux-experto.md](docs/termux-experto.md) · [все платформы](docs/plataformas-experto.md) |
| 📱 iPhone (PWA) | Без магазина: Safari → Поделиться → На экран «Домой» | Руководство: [docs/pwa-iphone.md](docs/pwa-iphone.md) |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.deb)** | Распакуйте или установите `.deb` и `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-386.tar.gz)** | Старые устройства и маленькие платы |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-s390x.tar.gz)** | Серверы и особые архитектуры |
| 🔐 Проверить загрузку | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/download/v0.70/SHA256SUMS.txt)** | Сравните SHA-256 вашего файла |
| 🗂️ Все версии | **[Releases](https://github.com/iglm/chase/releases)** | Полная история установщиков |

> Chase уже установлен: ничего не скачивайте, напишите **`/update`**
> в чате, и он сам поднимется до последней стабильной версии.

<div align="center">

По завершении, в любой системе:

Управляемая настройка открывается сама при установке: короткий экран
с ЛОКАЛЬНОЙ МОДЕЛЬЮ, РЕКОМЕНДОВАННОЙ CHASE, предустановленным 7API,
OpenRouter и Custom → **`chase`** открывает чат · **`chase desktop`** настольный.
Telegram необязателен, никогда не требование. Перед большой загрузкой локальной модели управляемая настройка предлагает вспомогательные модели по вашей RAM.
После установки он обновляется сам через **`/update`**.

Подробности по платформам: [docs/instalacion.md](docs/instalacion.md) · В Linux установщик создаёт ярлык **Chase** в меню приложений и предупреждает, если в PATH нет `~/.local/bin`; удаление: `sh ~/.local/share/chase/uninstall.sh` (сохраняет вашу конфигурацию и мозг).

🎬 **Предпочитаете посмотреть видео?** Интерактивный обучающий маршрут из 30 видео, в порядке обучения и с практикой после каждого: [Chase с нуля — плейлист обучающих видео](docs/videos-tutoriales.md)

</div>

## 📊 Chase v0.70 и ChaseOS v0.69-debian: реальные версии, платформы и установщики

Data verified against the real releases on 2026-12-23: [Chase v0.70](https://github.com/iglm/chase/releases/tag/v0.70) (2026-12-23, 21 files) is the standalone agent; [ChaseOS v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) (2026-12-22, 5 files) is the bootable operating system and ships Chase v0.69 preloaded. They are different versions and are not mixed. Every link is direct and versioned, with each file's real size in bytes.

### Current versions compared

| Piece | Version and date | What it is | Where |
|---|---|---|---|
| **Chase** | v0.70 · 2026-12-26 | The lightweight personal agent (single Go binary) for your everyday system | [iglm/chase](https://github.com/iglm/chase) · [release v0.70](https://github.com/iglm/chase/releases/tag/v0.70) |
| **ChaseOS** | v0.69-debian · 2026-12-25 | Bootable Debian operating system with Chase v0.69 preloaded | [iglm/chase-os](https://github.com/iglm/chase-os) · [release v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) |
| **Vitrina / Showcase** | 2026-12-26 | chase.lucasmateo.cloud | [chase.lucasmateo.cloud](https://chase.lucasmateo.cloud/) · [site/](https://github.com/iglm/chase-os/tree/main/site) |

### Every Chase v0.70 installer (21 files, real sizes)

| Платформа | Файл (прямая загрузка) | Реальный размер |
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

### Что вы хотите? Где это? Как пользоваться?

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

## 🧪 Состязательный бенчмарк: 1 000/1 000

2026-12-17 Chase прошёл настоящую состязательную батарею против скомпилированного бинарного файла: **1 000/1 000 случаев на платной модели и 1 000/1 000 на локальной модели** (Qwen2.5-1.5B с llama.cpp, без Ollama), 10 категорий × 100, скрытый holdout 100/100 на обоих движках и 30/30 тяжёлых задач. Где Go считает, ищет или агрегирует, локальная равна платной. Честное состояние: Linux + Telegram проверены батареей; ChaseOS валидирован в виртуальной машине, реальное железо в ожидании.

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

## 🚀 Новшества 0.44 — сроки действительно отменяют, и ни один неопределённый эффект не повторяется вслепую

Внутреннее укрепление простым языком: когда срок миссии истекает, Chase теперь действительно отменяет работу (раньше он только переставал ждать, а сирота продолжал тратить), у роя субагентов есть глобальный срок и он не зависает, а каналы выдерживают всплески, не накапливая работу без предела. Кроме того, каждый внешний эффект —SMS, звонок, сообщение Telegram или WhatsApp, ордер— записывается в долговечный реестр перед отправкой: если сеть упадёт без подтверждения, Chase не повторит его вслепую; он оставит его в видимом карантине, чтобы владелец разрешил его точной фразой (`chase efectos`), а где есть зонд (Binance), проверит сам. Честно: отмена кооперативная, без зонда неоднозначное ждёт твоей фразы, и эта версия ещё не проверена на реальном оборудовании (Reno7 без сигнала, Xbox, Linux+Telegram); ChaseOS остаётся на 0.39. Подробности: [docs/version-0.44.md](docs/version-0.44.md) · [docs/efectos-inciertos.md](docs/efectos-inciertos.md).

## 🚀 Новшества 0.40–0.43 — APK и Termux, проверены на реальном телефоне

Проверено владельцем на его OPPO Reno7 (2026-12-21): APK сам находит Termux, импортирует конфигурацию, которая у вас уже была в Termux (любой провайдер из каталога, зашифрована в Keystore, без перезаписи вашей собственной конфигурации), и работает с Termux и без него. Предоставление разрешения на команды Termux выполняет импорт и перезапуск; кнопка «Импортировать конфигурацию из Termux» сообщает, что было импортировано или какого звена не хватило, не показывая секретов. `/update` в Termux устанавливает в правильный доступный для записи путь, «улучши мой телефон» диагностирует телефон с нулём токенов, а в APK есть кнопка поиска и применения обновлений с проверкой SHA-256. Подробности: [docs/version-0.43.md](docs/version-0.43.md) · [docs/apk-termux.md](docs/apk-termux.md).

## 🚀 Новое в 0.34 — настоящие /status и /restart, полный набор команд

Единый центральный реестр из 23 команд генерирует справку, меню Telegram, список WhatsApp и шаблоны рабочего стола. `/restart` по-настоящему перезапускается и сообщает о возвращении в тот же чат; `/status` показывает проверенное здоровье; `/doctor` диагностирует реальными зондами. Подробнее: [docs/comandos.en.md](docs/comandos.en.md).

## 🚀 Новое в 0.30 — волны 2, 3 и 4: 117 новых возможностей

Сбор урожая пакетов Python в нативный Go, без портирования целых пакетов и без встраивания интерпретатора Python: **117 возможностей** (102 оценённых + 15 новых из поля и редакции) в 12 внутренних модулях, только стандартная библиотека, без cgo и новых зависимостей, каждая с паритетом, доказанным против Python как оракула.

- **Документы:** PDF извлечь/объединить/разделить/сгенерировать, Excel xlsx, Word docx, PowerPoint pptx, разбор OCR.
- **Текст и веб:** Markdown→HTML, frontmatter, чистая статья, RSS/Atom, определение языка, TF-IDF, TextRank, сущности, читаемость Fernández-Huerta, DOI/ISBN/ORCID/BibTeX.
- **Сеть и форматы:** HTTP с повторами, sitemap, robots, DNS, IP-подсети, RDAP, REST, GraphQL, WebSockets, MQTT; JSON Schema, безопасный YAML, TOML, XML/XPath, колумбийский CSV, protobuf, MessagePack, шаблоны, мониторинг.
- **Поле:** единицы, финансы NPV/IRR, праздники Колумбии, повторения, градусо-дни, ET0 Penman-Monteith, водный баланс, NPK, мелиоранты, орошение, почва USDA, качество воды FAO 29, фенология BBCH.
- **Медиа и утилиты:** изображения, EXIF, WAV, собственные QR и штрихкоды, крипто/TOTP, сжатие против zip-slip, MIME, ICS, vCard, формат es-CO.
- **Обучение и оптимизация:** k-means, kNN, CART, лес, логистика, Naive Bayes, PCA/SVD, DBSCAN, кросс-валидация; Holt-Winters, симплекс, венгерский, TSP, Monte Carlo, Dijkstra/A*, PageRank, рюкзак.
- **Новые, не предусмотренные:** урожай вишня→экспортный сорт, окно работ, полевой дневник по партиям, заболеваемость ржавчиной/точильщиком с интервалами Wilson, выборка, границы, журнал дождей, кофейные затраты и точка безубыточности, сравниватель входов, послеуборочная обработка, питомник, склад FEFO, несогласованности рукописи, перекрёстные ссылки и валидированный лист Zenodo.

Всё подключено: инструменты модели обычными словами (`herramienta_campo`, `herramienta_documentos`, `herramienta_texto`, `herramienta_red`, `herramienta_ml`, `herramienta_nuevas`), явная диспетчеризация по семействам (`campo: festivos 2026`, `citas: doi …`, `red: subred 192.168.1.0/24`) и обновлённый каталог. Wasm с wazero только там, где уместно со зрелым подписанным движком; в этой волне нативный Go был объективно лучше, и так это и заявляется. Подробности: [docs/version-0.30.md](docs/version-0.30.md).

**0.29:** детерминированный запасной вариант науки о данных берётся и без модели. **0.28:** локальная наука о данных (t-тест, ANOVA, регрессия с p, ряды, IDW-гео, графики). **0.27:** детерминированное «descárgalo» перед моделью. **0.26:** настоящий Excel с живыми формулами и селектор `/api`. Полная история в [CHANGELOG.md](CHANGELOG.md).

## 🔓 Без собственной цензуры

По явному решению владельца Chase не ставит собственных фильтров на легальный взрослый контент между взрослыми. Единственные пределы — правовые и операционные: несовершеннолетние, несогласованное и незаконное всегда отклоняются; разрушительное просит подтверждение. Подробности в [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

## Идея в одном предложении

Chase — личный агент в одном бинарном файле Go: модель думает и беседует; Go выполняет локально, детерминированно и за 0 токенов всё, что код делает лучше, —считать, искать, агрегировать, конвертировать, валидировать— и тратит токены только когда нужно суждение или язык.

## Что это и что это не

Это агент с настоящими руками: память, заметки, расписание, документы, данные, веб, каналы (Telegram, WhatsApp), рабочий стол, API и CLI для подключения к платформам, локальная модель, не зависящая ни от кого, и детерминированные инструменты. Это не замаскированный чатбот, не поисковик результатов и он не выдумывает ни цифр, ни цитат: если доказательств нет, он так и заявляет.

## Философия

Эффективность токенов как образ жизни; скромное железо прежде всего (старый ПК, Termux, USB) с масштабированием до высокого класса; открытый код MIT и многоязычная документация; автономия с тормозами (платежи, публикация, удаления и подписи просят подтверждение; секреты никогда в репозиториях или чате); техническая честность с названным доказательством.

## Возможности и честный подсчёт

Настоящий проверяемый подсчёт: в `Catalog()` **133 записей**; одна диспетчеризует мастера из 120 под-инструментов, так что локально за 0 токенов есть **252 вызываемых имён**, плюс обнаруживаемые инструменты модели. Руководства: [провайдеры](docs/proveedores.md) · [установка](docs/instalacion.md) · [эксперт Termux](docs/termux-experto.md) · [платформы](docs/plataformas-experto.md) · [состояние](docs/ESTADO.md).

## Подключить Chase к вашей платформе (API или CLI)

Внутри Chase напишите `/api`, и он сгенерирует полный готовый к копированию блок (Display name, публичный HTTPS Base URL, API key и одна модель `chase`, масштабирующаяся внутри); `/cli` генерирует команду с аргументами в отдельных полях. Руководство: [docs/conectar-plataforma.md](docs/conectar-plataforma.md).

## Локальная модель, не зависящая ни от кого

Chase определяет вашу RAM, рекомендует подходящую локальную модель и скачивает её по закрытой команде владельца («descárgalo»), выполняемой рантаймом перед моделью. Без API и без облака детерминированные инструменты продолжают работать за 0 токенов.

## Честное состояние и пределы

Chase 0.44 опубликован с установщиками для всех платформ (21 файл в release) и развёрнут на сервере владельца, проверено в месте назначения. APK и Termux проверены на OPPO Reno7 владельца: он импортировал его конфигурацию Termux и вошёл с моделью. Заявленные ограничения: ChaseOS остаётся на 0.39, а его ISO не проверена на реальном оборудовании; полный OCR по-прежнему является интерфейсом без подписанного движка; тест владельца в Linux и Telegram по-прежнему остаётся порогом. Полная картина в [docs/ESTADO.md](docs/ESTADO.md).

## Экосистема

[iglm/chase](https://github.com/iglm/chase) агент · [iglm/chase-os](https://github.com/iglm/chase-os) операционная система USB/ISO · [lucasmateo.cloud](https://lucasmateo.cloud) редакционная витрина автора.

## Лицензия

MIT. Автор: **Lucas Mateo Tabares Franco**.

- Safe GemBridge pairing (0.53): `chase pair connect <url>` approves in your GemBridge, read-only by default, no copied tokens; `pause`/`revoke` cut locally. See [docs/version-0.53.en.md](docs/version-0.53.en.md).

---

<!-- m374-mapa-visual -->
## 🗺️ Визуальная карта репозитория

[![Last commit](https://img.shields.io/github/last-commit/iglm/chase?style=flat-square)](https://github.com/iglm/chase/commits) [![Repo size](https://img.shields.io/github/repo-size/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![Top language](https://img.shields.io/github/languages/top/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square)](LICENSE) [![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/iglm/chase?style=flat-square)](https://github.com/iglm/chase/releases/latest)

Эта карта суммирует только то, что репозиторий действительно содержит сегодня: 2310 файлов в дереве, основной язык Go и лицензию MIT. Значки выше — динамические значки GitHub (последний коммит, размер и язык), а не цифры, написанные вручную; если репозиторий изменится, значок изменится сам.

### Архитектура и поток одним взглядом

```mermaid
flowchart LR
  U["Пользователь"]
  R["Запрос на естественном языке"]
  T["Сначала локальные инструменты (0 токенов)"]
  M["Память-мозг в Markdown"]
  AI["Модель ИИ, только когда нужно"]
  CH["Каналы: терминал, Android, API/CLI"]
  A["Ответ с доказательствами"]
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

| Что вы ищете | Где это | Как пользоваться / войти |
|---|---|---|
| `START_HERE.en.md` | [`START_HERE.en.md`](START_HERE.en.md) | Откройте связанную папку или файл и следуйте его README или руководству. |
| `START_HERE.md` | [`START_HERE.md`](START_HERE.md) | Откройте связанную папку или файл и следуйте его README или руководству. |
| Каналы: терминал, Android, API/CLI | [`android/`](android/) | Откройте связанную папку или файл и следуйте его README или руководству. |
| Ресурсы и иконки (assets/) | [`assets/`](assets/) | Откройте связанную папку или файл и следуйте его README или руководству. |
| Проверка и доказательства | [`benchmarks/`](benchmarks/) | Откройте связанную папку или файл и следуйте его README или руководству. |
| Каналы: терминал, Android, API/CLI | [`bridges/`](bridges/) | Откройте связанную папку или файл и следуйте его README или руководству. |
| Исходный код | [`cmd/`](cmd/) | Откройте связанную папку или файл и следуйте его README или руководству. |
| Изолированный контейнер Docker | [`deploy/`](deploy/) | Откройте связанную папку или файл и следуйте его README или руководству. |
| Документация (docs/) | [`docs/`](docs/) | Откройте связанную папку или файл и следуйте его README или руководству. |
| Примеры | [`examples/`](examples/) | Откройте связанную папку или файл и следуйте его README или руководству. |
| `go.mod` | [`go.mod`](go.mod) | Откройте связанную папку или файл и следуйте его README или руководству. |
| Исходный код | [`internal/`](internal/) | Откройте связанную папку или файл и следуйте его README или руководству. |
| USB-накопитель или ISO | [`portable-os/`](portable-os/) | Откройте связанную папку или файл и следуйте его README или руководству. |
| USB-накопитель или ISO | [`portable/`](portable/) | Откройте связанную папку или файл и следуйте его README или руководству. |
| Домашние скрипты (scripts/) | [`scripts/`](scripts/) | Откройте связанную папку или файл и следуйте его README или руководству. |
| Метод и документированные ошибки | [`strategies/`](strategies/) | Откройте связанную папку или файл и следуйте его README или руководству. |
| Шаблоны и инструменты | [`tools/`](tools/) | Откройте связанную папку или файл и следуйте его README или руководству. |
| Игра в браузере (PWA) | [`xbox/`](xbox/) | Откройте связанную папку или файл и следуйте его README или руководству. |

### Реальные формы, платформы и версии

| Форма / платформа | Где это | Честная заметка |
|---|---|---|
| Windows 10/11 (zip / PowerShell) | [Releases](https://github.com/iglm/chase/releases/latest) | Загрузка и заметки — на связанной странице releases. |
| Android APK + Termux | [Releases](https://github.com/iglm/chase/releases/latest) | Загрузка и заметки — на связанной странице releases. |
| Linux / macOS (install.sh) | [scripts/](scripts/) | Пошаговые подробности — в разделах выше этого README. |
| USB portable / ChaseOS | [iglm/chase-os](https://github.com/iglm/chase-os) | Пошаговые подробности — в разделах выше этого README. |
| v0.54 · v0.53 · v0.52 | [Releases](https://github.com/iglm/chase/releases) | Загрузка и заметки — на связанной странице releases. |

Автор: **Lucas Mateo Tabares Franco** · Лицензия MIT · Репозиторий: [`iglm/chase`](https://github.com/iglm/chase)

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
