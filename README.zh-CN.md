<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### 轻量个人智能体：用双手干活，只在必要时才开口

**[⬇️ 安装](#-instalar-chase--un-solo-comando)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[服务提供商](docs/proveedores.md) ·
[作者的技术](docs/tecnologias-del-autor.md) ·
[状态](docs/ESTADO.md) ·
[小队列](docs/filita.md) · [智能队列](docs/cola-inteligente.md) · [细菌式设计](docs/diseno-bacteriano.md) ·
[📱 Termux 专家](docs/termux-experto.md) · [🖥️ 全平台专家](docs/plataformas-experto.md) ·
[🎬 教学视频](docs/videos-tutoriales.md)

**作者：Lucas Mateo Tabares Franco · MIT 许可证 · Go · 单个二进制文件**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![展示站](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase，Lucas Mateo Tabares Franco 真正的西施犬](docs/assets/hero-chase.webp)

*Chase 以 Lucas 的西施犬命名：小巧、忠诚，
始终警觉。它不会对什么都叫。先观察、计算、
搜索自己的记忆……只有必要时才与模型交谈。*

</div>

<div align="center">

> **0.70 新内容 — 十个纯 Go 零 token 方向与已接线模块：** 强化自改进、持久 RAG、`fuzzy-match`、`simhash-dup`、`extraer-claves`、`json-patch`、带散点图的 `grafico-svg`、`walkforward-paper`、`cola-mmc` 和 `html-a-md`，建立在 0.69 安全 allowlist 的 115 个可达模块之上。真实计数：本地 **156 条目 / 275 个可调用名称**。已发布安装包：v0.69（21 个文件）与 ChaseOS v0.69-debian ISO；v0.70 正按同一标准收尾。详情见本 README 末尾与 [docs/version-0.70.en.md](docs/version-0.70.en.md)。

## ⬇️ 安装 Chase——一条命令

**复制、粘贴、回车。没有复杂的 URL，无需编译任何东西。**
完成后引导式配置会自动打开；之后只需输入 `chase`。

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

### 🤖 Android——直接 APK

**Android：[⬇️ 下载 Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)**——使用 Chase 稳定密钥签名的 APK；在手机上打开它，如 Android 要求，允许从浏览器安装。
· 所有平台和版本：
[Releases](https://github.com/iglm/chase/releases)

### 📦 直接下载安装程序（无需命令）

| 你的设备 | 下载 | 你要做的事 |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-windows-amd64.zip)** | 解压并运行 `chase.exe setup`；然后运行 `chase.exe` |
| 🤖 Android（手机） | **[⬇️ Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** | 下载、打开文件并覆盖安装：你的数据和配置都会保留 |
| 💾 便携 USB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-usb-portable.zip)** | 解压到 USB，打开 Telegram/Desktop 启动器；指南：[docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB 迷你操作系统 | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chaseusb.apkovl.tar.gz)** | 从 USB 启动 x86_64 电脑，带极简 Alpine 和控制台中的 Chase；指南：[docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux 电脑/服务器 | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.deb)** | 解压（或 `sudo apt install ./chase-linux-amd64.deb`）并运行 `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-arm64.tar.gz)** | 解压并运行 `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-amd64.tar.gz)** | 解压并运行 `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-termux-android-arm64.tar.gz)** | 或在 Termux 中用一条短命令：`curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh \| sh`，你的第一个成功是只读审计 `chase plataforma`（别名 `chase termux`，自 0.01 起），然后 `chase setup`；指南：[docs/termux-experto.md](docs/termux-experto.md) · [所有平台](docs/plataformas-experto.md) |
| 📱 iPhone (PWA) | 无需商店：Safari → 分享 → 添加到主屏幕 | 指南：[docs/pwa-iphone.md](docs/pwa-iphone.md) |
| 🐧 Linux ARM64 / Raspberry Pi 64 位 | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.deb)** | 解压或安装 `.deb` 并运行 `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-386.tar.gz)** | 旧设备和小板子 |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-s390x.tar.gz)** | 服务器和特殊架构 |
| 🔐 验证下载 | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/download/v0.70/SHA256SUMS.txt)** | 比较你文件的 SHA-256 |
| 🗂️ 所有版本 | **[Releases](https://github.com/iglm/chase/releases)** | 安装程序完整历史 |

> 你已安装 Chase：什么都不用下载，在聊天中输入 **`/update`**，
> 它会自行升级到最新稳定版。

<div align="center">

完成后，在任何系统上：

引导式配置在安装时自动打开：一个短屏幕，
包含 CHASE 推荐的本地模型、预配置的 7API、
OpenRouter 和 Custom → **`chase`** 打开聊天 · **`chase desktop`** 打开桌面版。
Telegram 是可选的，绝非必需。在下载大型本地模型之前，引导式配置会根据你的 RAM 提供辅助模型。
安装后，它用 **`/update`** 自行更新。

各平台详情：[docs/instalacion.md](docs/instalacion.md) · 在 Linux 上，安装程序会在应用程序菜单中创建 **Chase** 快捷方式，并提醒 PATH 中是否缺少 `~/.local/bin`；卸载：`sh ~/.local/share/chase/uninstall.sh`（保留你的配置和大脑）。

🎬 **更想看视频？** 30 个视频的互动教学路线，按学习顺序排列，每个之后都有练习：[从零开始学 Chase——教学视频播放列表](docs/videos-tutoriales.md)

</div>

## 📊 Chase v0.70 与 ChaseOS v0.69-debian：真实版本、平台与安装包

Data verified against the real releases on 2026-12-23: [Chase v0.70](https://github.com/iglm/chase/releases/tag/v0.70) (2026-12-23, 21 files) is the standalone agent; [ChaseOS v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) (2026-12-22, 5 files) is the bootable operating system and ships Chase v0.69 preloaded. They are different versions and are not mixed. Every link is direct and versioned, with each file's real size in bytes.

### Current versions compared

| Piece | Version and date | What it is | Where |
|---|---|---|---|
| **Chase** | v0.70 · 2026-12-26 | The lightweight personal agent (single Go binary) for your everyday system | [iglm/chase](https://github.com/iglm/chase) · [release v0.70](https://github.com/iglm/chase/releases/tag/v0.70) |
| **ChaseOS** | v0.69-debian · 2026-12-25 | Bootable Debian operating system with Chase v0.69 preloaded | [iglm/chase-os](https://github.com/iglm/chase-os) · [release v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) |
| **Vitrina / Showcase** | 2026-12-26 | chase.lucasmateo.cloud | [chase.lucasmateo.cloud](https://chase.lucasmateo.cloud/) · [site/](https://github.com/iglm/chase-os/tree/main/site) |

### Every Chase v0.70 installer (21 files, real sizes)

| 平台 | 文件（直接下载） | 真实大小 |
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

### 你想要什么？在哪里？怎么用？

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

## 🧪 对抗基准：1,000/1,000

2026-12-17，Chase 针对编译好的二进制文件通过了真实对抗测试：**付费模型 1,000/1,000 例，本地模型 1,000/1,000 例**（Qwen2.5-1.5B 配 llama.cpp，不用 Ollama），10 类 × 100，两个引擎的隐藏留出集均为 100/100，重任务 30/30。在 Go 计算、搜索或聚合的地方，本地模型与付费模型持平。诚实状态：Linux + Telegram 已由测试验证；ChaseOS 已在虚拟机中验证，真实硬件待测。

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

## 🚀 0.44 新功能 — 期限真正取消，不确定的效果绝不盲目重复

用通俗的话说内部强化：当任务期限到期时，Chase 现在真正取消工作（以前只是停止等待，孤儿仍在继续消耗），子代理群有全局期限且不会挂起，通道能承受突发而不会无限制堆积工作。此外，每一个向外的效果——一条短信、一次通话、一条 Telegram 或 WhatsApp 消息、一个订单——在发出之前都会记录在一个持久登记册中：如果网络在没有确认的情况下中断，Chase 不会盲目重复它；它会将其留在可见的隔离区，让机主用一句确切的话（`chase efectos`）来解决，而在有探针的地方（Binance），它会自行核查。诚实地说：取消是协作式的，没有探针时，含糊的情况会等待你的那句话，而且此版本尚未在真实硬件上验证（无信号的 Reno7、Xbox、Linux+Telegram）；ChaseOS 仍为 0.39。详情：[docs/version-0.44.md](docs/version-0.44.md) · [docs/efectos-inciertos.md](docs/efectos-inciertos.md)。

## 🚀 0.40–0.43 新功能 — APK 与 Termux，已在真机上测试

由机主于其 OPPO Reno7 上测试（2026-12-21）：APK 会自动找到 Termux，导入你已在 Termux 中保存的配置（目录中的任一提供商，加密存储于 Keystore，且不会覆盖你自己的配置），无论有没有 Termux 都能使用。授予 Termux 命令权限后即会导入并重启；“从 Termux 导入配置”按钮会说明导入了什么或缺少哪个环节，且不显示任何密钥。Termux 中的 `/update` 会安装到正确的可写路径，“优化我的手机”可零 token 诊断手机，APK 还带有查找并应用更新的按钮，并会校验 SHA-256。详情：[docs/version-0.43.md](docs/version-0.43.md) · [docs/apk-termux.md](docs/apk-termux.md)。

## 🚀 0.34 新功能 — 真正的 /status 与 /restart，完整命令集

一个包含 23 条命令的中央注册表，生成帮助、Telegram 菜单、WhatsApp 列表和桌面模板。`/restart` 真正重启并在同一聊天中报告回来；`/status` 显示经探测的健康状态；`/doctor` 用真实探针诊断。详情：[docs/comandos.en.md](docs/comandos.en.md)。

## 🚀 0.30 新功能——第 2、3、4 波：117 项新能力

将 Python 包收割为原生 Go，不移植整个包，也不嵌入 Python 解释器：**117 项能力**（102 项已评估 + 15 项来自田间和编辑工作的新能力），分布在 12 个内部模块中，仅用标准库，无 cgo、无新依赖，每项都以 Python 为预言机证明了等价性。

- **文档：** PDF 提取/合并/拆分/生成、Excel xlsx、Word docx、PowerPoint pptx、OCR 解析。
- **文本与网络：** Markdown→HTML、frontmatter、干净文章、RSS/Atom、语言检测、TF-IDF、TextRank、实体、Fernández-Huerta 可读性、DOI/ISBN/ORCID/BibTeX。
- **网络与格式：** 带重试的 HTTP、站点地图、robots、DNS、IP 子网、RDAP、REST、GraphQL、WebSockets、MQTT；JSON Schema、安全 YAML、TOML、XML/XPath、哥伦比亚 CSV、protobuf、MessagePack、模板、监控。
- **田间：** 单位、NPV/IRR 财务、哥伦比亚节假日、重复规则、度日、Penman-Monteith ET0、水量平衡、NPK、改良剂、灌溉、USDA 土壤、FAO 29 水质、BBCH 物候。
- **媒体与实用工具：** 图像、EXIF、WAV、自研 QR 和条形码、加密/TOTP、防 zip-slip 压缩、MIME、ICS、vCard、es-CO 格式。
- **学习与优化：** k-means、kNN、CART、森林、逻辑回归、Naive Bayes、PCA/SVD、DBSCAN、交叉验证；Holt-Winters、单纯形法、匈牙利算法、TSP、Monte Carlo、Dijkstra/A*、PageRank、背包。
- **新增、此前未考虑的：** 咖啡果→出口级收成、农事窗口、按地块的田间日记、带 Wilson 区间的锈病/蛀虫发生率、抽样、地界、降雨记录、咖啡成本与盈亏平衡点、投入品比较器、采后处理、苗圃、FEFO 仓库、稿件不一致、交叉引用和经验证的 Zenodo 记录表。

全部接线：用日常语言的模型工具（`herramienta_campo`、`herramienta_documentos`、`herramienta_texto`、`herramienta_red`、`herramienta_ml`、`herramienta_nuevas`）、按家族显式分发（`campo: festivos 2026`、`citas: doi …`、`red: subred 192.168.1.0/24`）和更新的目录。Wasm 配 wazero 仅在有成熟签名引擎且相关时使用；这一波中原生 Go 客观上更好，并如此声明。详情：[docs/version-0.30.md](docs/version-0.30.md)。

**0.29：** 确定性数据科学后备方案无模型时也能接管请求。**0.28：** 本地数据科学（t 检验、ANOVA、带 p 值的回归、序列、IDW 地理、图表）。**0.27：** 模型之前的确定性“descárgalo”。**0.26：** 带活公式的真 Excel 和 `/api` 选择器。完整历史见 [CHANGELOG.md](CHANGELOG.md)。

## 🔓 无自有审查

按其所有者的明确决定，Chase 不对成人之间合法的成人内容设置自有过滤器。唯一的限制是法律和操作限制：未成年人、非自愿和非法内容一律拒绝；破坏性操作要求确认。详情见 [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md)。

## 一句话讲清这个想法

Chase 是单个 Go 二进制文件中的个人智能体：模型负责思考和对话；Go 在本地以确定性方式、0 token 执行代码更擅长的一切——计算、搜索、聚合、转换、验证——只在需要判断或语言时才花 token。

## 它是什么、不是什么

它是有真手的智能体：记忆、笔记、日程、文档、数据、网络、渠道（Telegram、WhatsApp）、桌面版、连接平台的 API 和 CLI、不依赖任何人的本地模型，以及确定性工具。它不是伪装的聊天机器人，不是结果搜索引擎，也不编造数字或引用：没有证据时，它会声明。

## 理念

以 token 效率为生活方式；简陋硬件优先（旧电脑、Termux、USB），可扩展到高端；MIT 开源和多语言文档；带刹车的自主性（付款、发布、删除和签名要求确认；密钥永不进仓库或聊天）；以具名证据为凭的技术诚实。

## 能力与诚实计数

真实可验证的计数：`Catalog()` 有 **133 个条目**；其中一个分发 120 个子工具的主控，因此本地有 **252 个可调用名称**，0 token，外加可发现的模型工具。指南：[服务提供商](docs/proveedores.md) · [安装](docs/instalacion.md) · [Termux 专家](docs/termux-experto.md) · [平台](docs/plataformas-experto.md) · [状态](docs/ESTADO.md)。

## 把 Chase 连接到你的平台（API 或 CLI）

在 Chase 中输入 `/api`，它会为你生成完整的可复制块（Display name、公开 HTTPS Base URL、API key 和内部扩展的单个 `chase` 模型）；`/cli` 生成参数分字段的命令。指南：[docs/conectar-plataforma.md](docs/conectar-plataforma.md)。

## 不依赖任何人的本地模型

Chase 检测你的 RAM，推荐合适的本地模型，并在所有者的封闭命令（“descárgalo”）下由运行时在模型之前下载它。没有 API、没有云，确定性工具仍以 0 token 工作。

## 诚实的状态与限制

Chase 0.44 已发布，提供适用于所有平台的安装程序（release 中共 21 个文件），并已部署到机主的服务器上，经目标端验证。APK 与 Termux 已在机主的 OPPO Reno7 上测试：它导入了其 Termux 配置并以模型成功启动。已声明的限制：ChaseOS 仍为 0.39，其 ISO 尚未在真实硬件上测试；完整的 OCR 仍只是没有已签名引擎的界面；机主在 Linux 和 Telegram 上的测试仍是把关环节。完整情况见 [docs/ESTADO.md](docs/ESTADO.md)。

## 生态系统

[iglm/chase](https://github.com/iglm/chase) 智能体 · [iglm/chase-os](https://github.com/iglm/chase-os) USB/ISO 操作系统 · [lucasmateo.cloud](https://lucasmateo.cloud) 作者的编辑展示站。

## 许可证

MIT。作者：**Lucas Mateo Tabares Franco**。

- Safe GemBridge pairing (0.53): `chase pair connect <url>` approves in your GemBridge, read-only by default, no copied tokens; `pause`/`revoke` cut locally. See [docs/version-0.53.en.md](docs/version-0.53.en.md).

---

<!-- m374-mapa-visual -->
## 🗺️ 仓库可视化地图

[![Last commit](https://img.shields.io/github/last-commit/iglm/chase?style=flat-square)](https://github.com/iglm/chase/commits) [![Repo size](https://img.shields.io/github/repo-size/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![Top language](https://img.shields.io/github/languages/top/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square)](LICENSE) [![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/iglm/chase?style=flat-square)](https://github.com/iglm/chase/releases/latest)

这张地图只总结仓库今天真实包含的内容：树中 2310 个文件、主要语言 Go、许可证 MIT。上方徽章是 GitHub 动态徽章（最后提交、大小和语言），不是手写数字；仓库变化时徽章会自动变化。

### 架构与流程一览

```mermaid
flowchart LR
  U["用户"]
  R["自然语言请求"]
  T["本地工具优先（0 token）"]
  M["Markdown 大脑记忆"]
  AI["AI 模型，仅在需要时"]
  CH["渠道：终端、Android、API/CLI"]
  A["带证据的回答"]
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

| 你想找什么 | 在哪里 | 如何使用／进入 |
|---|---|---|
| `START_HERE.en.md` | [`START_HERE.en.md`](START_HERE.en.md) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| `START_HERE.md` | [`START_HERE.md`](START_HERE.md) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| 渠道：终端、Android、API/CLI | [`android/`](android/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| 资源与图标（assets/） | [`assets/`](assets/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| 验证与证据 | [`benchmarks/`](benchmarks/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| 渠道：终端、Android、API/CLI | [`bridges/`](bridges/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| 源代码 | [`cmd/`](cmd/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| 隔离的 Docker 容器 | [`deploy/`](deploy/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| 文档（docs/） | [`docs/`](docs/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| 示例 | [`examples/`](examples/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| `go.mod` | [`go.mod`](go.mod) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| 源代码 | [`internal/`](internal/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| U 盘或刻录的 ISO | [`portable-os/`](portable-os/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| U 盘或刻录的 ISO | [`portable/`](portable/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| 本项目脚本（scripts/） | [`scripts/`](scripts/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| 方法与已记录的错误 | [`strategies/`](strategies/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| 模板与工具 | [`tools/`](tools/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |
| 浏览器游戏（PWA） | [`xbox/`](xbox/) | 打开链接的文件夹或文件，并按其 README 或指南操作。 |

### 真实的形态、平台与版本

| 形态／平台 | 在哪里 | 诚实说明 |
|---|---|---|
| Windows 10/11 (zip / PowerShell) | [Releases](https://github.com/iglm/chase/releases/latest) | 在链接的 releases 页面下载并查看说明。 |
| Android APK + Termux | [Releases](https://github.com/iglm/chase/releases/latest) | 在链接的 releases 页面下载并查看说明。 |
| Linux / macOS (install.sh) | [scripts/](scripts/) | 本 README 上方章节有逐步详情。 |
| USB portable / ChaseOS | [iglm/chase-os](https://github.com/iglm/chase-os) | 本 README 上方章节有逐步详情。 |
| v0.54 · v0.53 · v0.52 | [Releases](https://github.com/iglm/chase/releases) | 在链接的 releases 页面下载并查看说明。 |

作者：**Lucas Mateo Tabares Franco** · 许可证 MIT · 仓库：[`iglm/chase`](https://github.com/iglm/chase)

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
