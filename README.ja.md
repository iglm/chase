<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### 手で働き、必要なときだけ口を使う軽量な個人エージェント

**[⬇️ インストール](#-instalar-chase--un-solo-comando)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[プロバイダー](docs/proveedores.md) ·
[作者の技術](docs/tecnologias-del-autor.md) ·
[状態](docs/ESTADO.md) ·
[小さなキュー](docs/filita.md) · [スマートキュー](docs/cola-inteligente.md) · [細菌的設計](docs/diseno-bacteriano.md) ·
[📱 Termux エキスパート](docs/termux-experto.md) · [🖥️ 全プラットフォームのエキスパート](docs/plataformas-experto.md) ·
[🎬 チュートリアル動画](docs/videos-tutoriales.md)

**作者：Lucas Mateo Tabares Franco · MIT ライセンス · Go · 単一バイナリ**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![ショーケース](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase、Lucas Mateo Tabares Franco の本物のシーズー](docs/assets/hero-chase.webp)

*Chase は Lucas のシーズーにちなんで名付けられました。小さく、忠実で、
いつも注意深い。何にでも吠えません。まず見て、計算し、
記憶を探し……必要なときだけモデルと話します。*

</div>

<div align="center">

> **0.70 の新機能 — トークン0の純Go10分野と配線済みモジュール:** 強化された自己改善、永続RAG、`fuzzy-match`、`simhash-dup`、`extraer-claves`、`json-patch`、散布図付き `grafico-svg`、`walkforward-paper`、`cola-mmc`、`html-a-md`。0.69の安全なallowlistを持つ到達可能な115モジュールの上に構築。実数: ローカル **156項目 / 呼び出し可能275名**。公開済みインストーラー: v0.69（21ファイル）とChaseOS v0.69-debian ISO。v0.70は同じ基準で仕上げ中。詳細は本README末尾と [docs/version-0.70.en.md](docs/version-0.70.en.md)。

## ⬇️ Chase をインストール — コマンドひとつ

**コピー、貼り付け、Enter。複雑な URL なし、コンパイル不要。**
終わるとガイド付き設定が自動で開きます。その後は `chase` だけです。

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

### 🤖 Android — 直接 APK

**Android：[⬇️ Chase.apk をダウンロード](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** — Chase の安定鍵で署名された APK。電話で開き、Android が求めたらブラウザからのインストールを許可してください。
· 全プラットフォームと全バージョン：
[Releases](https://github.com/iglm/chase/releases)

### 📦 インストーラーの直接ダウンロード（コマンド不要）

| あなたの機器 | ダウンロード | すること |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-windows-amd64.zip)** | 解凍して `chase.exe setup` を実行。次に `chase.exe` |
| 🤖 Android（電話） | **[⬇️ Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** | ダウンロードし、ファイルを開いて上書きインストール。データと設定は保持されます |
| 💾 ポータブル USB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-usb-portable.zip)** | USB に解凍し、Telegram/Desktop ランチャーを開く。ガイド：[docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB ミニ OS | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chaseusb.apkovl.tar.gz)** | 最小 Alpine とコンソールの Chase で x86_64 PC を USB から起動。ガイド：[docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/サーバー | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.deb)** | 解凍（または `sudo apt install ./chase-linux-amd64.deb`）して `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-arm64.tar.gz)** | 解凍して `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-amd64.tar.gz)** | 解凍して `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-termux-android-arm64.tar.gz)** | または Termux で短いコマンド：`curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh \| sh`、最初の成功は読み取り専用監査 `chase plataforma`（別名 `chase termux`、0.01 以降）、次に `chase setup`。ガイド：[docs/termux-experto.md](docs/termux-experto.md) · [全プラットフォーム](docs/plataformas-experto.md) |
| 📱 iPhone (PWA) | ストア不要：Safari → 共有 → ホーム画面に追加 | ガイド：[docs/pwa-iphone.md](docs/pwa-iphone.md) |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.deb)** | 解凍または `.deb` をインストールして `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-386.tar.gz)** | 古い機器と小さなボード |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-s390x.tar.gz)** | サーバーと特殊なアーキテクチャ |
| 🔐 ダウンロードを検証 | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/download/v0.70/SHA256SUMS.txt)** | ファイルの SHA-256 を比較 |
| 🗂️ 全バージョン | **[Releases](https://github.com/iglm/chase/releases)** | インストーラーの全履歴 |

> すでに Chase をインストール済みなら、何もダウンロードせず、チャット内で **`/update`** と
> 書いてください。最新安定版へ自動で上がります。

<div align="center">

終わったら、どのシステムでも：

ガイド付き設定はインストール時に自動で開きます。短い画面に
CHASE が推奨するローカルモデル、事前設定済み 7API、
OpenRouter、Custom → **`chase`** でチャット、**`chase desktop`** でデスクトップ版を開きます。
Telegram は任意で、決して必須ではありません。大きなローカルモデルのダウンロード前に、ガイド付き設定は RAM に応じて補助モデルを提示します。
インストール後は **`/update`** で自動更新します。

プラットフォーム別詳細：[docs/instalacion.md](docs/instalacion.md) · Linux ではインストーラーがアプリメニューに **Chase** ショートカットを作り、PATH に `~/.local/bin` がなければ警告します。アンインストール：`sh ~/.local/share/chase/uninstall.sh`（設定と脳は保持）。

🎬 **動画で見たいですか？** 学習順に並び、各動画の後に練習がある 30 本のインタラクティブなチュートリアル：[ゼロから Chase — チュートリアル動画プレイリスト](docs/videos-tutoriales.md)

</div>

## 📊 Chase v0.70 と ChaseOS v0.69-debian：実際のバージョン、プラットフォーム、インストーラー

Data verified against the real releases on 2026-12-23: [Chase v0.70](https://github.com/iglm/chase/releases/tag/v0.70) (2026-12-23, 21 files) is the standalone agent; [ChaseOS v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) (2026-12-22, 5 files) is the bootable operating system and ships Chase v0.69 preloaded. They are different versions and are not mixed. Every link is direct and versioned, with each file's real size in bytes.

### Current versions compared

| Piece | Version and date | What it is | Where |
|---|---|---|---|
| **Chase** | v0.70 · 2026-12-26 | The lightweight personal agent (single Go binary) for your everyday system | [iglm/chase](https://github.com/iglm/chase) · [release v0.70](https://github.com/iglm/chase/releases/tag/v0.70) |
| **ChaseOS** | v0.69-debian · 2026-12-25 | Bootable Debian operating system with Chase v0.69 preloaded | [iglm/chase-os](https://github.com/iglm/chase-os) · [release v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) |
| **Vitrina / Showcase** | 2026-12-26 | chase.lucasmateo.cloud | [chase.lucasmateo.cloud](https://chase.lucasmateo.cloud/) · [site/](https://github.com/iglm/chase-os/tree/main/site) |

### Every Chase v0.70 installer (21 files, real sizes)

| プラットフォーム | ファイル（直接ダウンロード） | 実際のサイズ |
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

### 何が欲しい？ どこにある？ どう使う？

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

## 🧪 敵対的ベンチマーク：1,000/1,000

2026-12-17、Chase はコンパイル済みバイナリに対する実際の敵対的テストに合格しました：**有料モデルで 1,000/1,000 ケース、ローカルモデルで 1,000/1,000 ケース**（llama.cpp 付き Qwen2.5-1.5B、Ollama なし）、10 カテゴリ × 100、両エンジンで隠しホールドアウト 100/100、重いタスク 30/30。Go が計算、検索、集計する場面では、ローカルは有料に並びます。正直な状態：Linux + Telegram はテストで検証済み。ChaseOS は仮想マシンで検証済み、実ハードウェアは未検証。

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

## 🚀 0.44 の新機能 — 期限は本当にキャンセルし、不確かな効果は盲目的に繰り返されません

平易な言葉での内部強化：ミッションの期限が切れると、Chase は今や作業を本当にキャンセルします（以前は待つのをやめるだけで、孤児が支出を続けていました）。サブエージェントの群れには全体期限があり、ハングしません。チャネルは無制限に作業を溜め込むことなくバーストに耐えます。さらに、外向きのすべての効果（SMS、通話、Telegram や WhatsApp のメッセージ、注文）は、出ていく前に永続的なレジストリに記録されます。確認なしにネットワークが落ちても、Chase は盲目的に繰り返しません。所有者が正確なフレーズ（`chase efectos`）で解決できるよう、見える隔離状態に残し、プローブがある場所（Binance）では自分で確認します。正直に言うと、キャンセルは協調的であり、プローブがない場合、曖昧なものはあなたのフレーズを待ち、このバージョンはまだ実ハードウェア（信号なしの Reno7、Xbox、Linux+Telegram）で検証されていません。ChaseOS は 0.39 のままです。詳細：[docs/version-0.44.md](docs/version-0.44.md) · [docs/efectos-inciertos.md](docs/efectos-inciertos.md)。

## 🚀 0.40–0.43 の新機能 — APK と Termux、実機でテスト済み

所有者が OPPO Reno7 でテスト（2026-12-21）：APK は Termux を自動で検出し、Termux に既にあった設定をインポートします（カタログ内の任意のプロバイダー、Keystore に暗号化して保存し、自身の設定を上書きしません）。Termux の有無にかかわらず動作します。Termux のコマンド権限を許可するとインポートして再起動します。「Termux から設定をインポート」ボタンは、何をインポートしたか、またはどのリンクが欠けていたかを表示し、秘密情報は表示しません。Termux の `/update` は正しい書き込み可能なパスにインストールし、「スマホを改善して」はトークンゼロで電話を診断し、APK には SHA-256 を検証しながら更新を確認・適用するボタンが付いています。詳細：[docs/version-0.43.md](docs/version-0.43.md) · [docs/apk-termux.md](docs/apk-termux.md)。

## 🚀 0.34 の新機能 — 本物の /status と /restart、完全なコマンドセット

23 コマンドの中央レジストリがヘルプ、Telegram メニュー、WhatsApp リスト、デスクトップテンプレートを生成します。`/restart` は本当に再起動して同じチャットで報告し、`/status` は探査済みの健康状態を示し、`/doctor` は実プローブで診断します。詳細: [docs/comandos.en.md](docs/comandos.en.md)。

## 🚀 0.30 の新機能 — 第2、3、4波：117 の新能力

Python パッケージ全体を移植したり Python インタプリタを埋め込んだりせず、ネイティブ Go へ収穫：**117 の能力**（評価済み 102 + フィールドと編集からの新 15）を 12 の内部モジュールに、標準ライブラリのみ、cgo なし、新しい依存なし、各能力は Python をオラクルとして同等性が証明済み。

- **ドキュメント：** PDF 抽出/結合/分割/生成、Excel xlsx、Word docx、PowerPoint pptx、OCR 解析。
- **テキストとウェブ：** Markdown→HTML、frontmatter、クリーンな記事、RSS/Atom、言語検出、TF-IDF、TextRank、エンティティ、Fernández-Huerta 可読性、DOI/ISBN/ORCID/BibTeX。
- **ネットワークと形式：** リトライ付き HTTP、サイトマップ、robots、DNS、IP サブネット、RDAP、REST、GraphQL、WebSockets、MQTT；JSON Schema、安全な YAML、TOML、XML/XPath、コロンビア CSV、protobuf、MessagePack、テンプレート、監視。
- **フィールド：** 単位、NPV/IRR 財務、コロンビアの祝日、繰り返し、度日、Penman-Monteith ET0、水収支、NPK、改良材、灌漑、USDA 土壌、FAO 29 水質、BBCH フェノロジー。
- **メディアとユーティリティ：** 画像、EXIF、WAV、自前 QR とバーコード、暗号/TOTP、zip-slip 対策圧縮、MIME、ICS、vCard、es-CO 形式。
- **学習と最適化：** k-means、kNN、CART、フォレスト、ロジスティック、Naive Bayes、PCA/SVD、DBSCAN、交差検証；Holt-Winters、シンプレックス、ハンガリアン、TSP、Monte Carlo、Dijkstra/A*、PageRank、ナップサック。
- **新規、想定外だったもの：** チェリー→輸出級収穫、作業ウィンドウ、ロット別フィールド日誌、Wilson 区間付きさび病/コーヒー穿孔虫発生率、サンプリング、境界、降雨記録、コーヒー費用と損益分岐点、投入材比較、収穫後処理、苗床、FEFO 倉庫、原稿の不整合、相互参照、検証済み Zenodo シート。

すべて配線済み：通常の言葉のモデルツール（`herramienta_campo`、`herramienta_documentos`、`herramienta_texto`、`herramienta_red`、`herramienta_ml`、`herramienta_nuevas`）、ファミリーによる明示的ディスパッチ（`campo: festivos 2026`、`citas: doi …`、`red: subred 192.168.1.0/24`）、更新されたカタログ。wazero による Wasm は成熟した署名済みエンジンがあり関連する場合のみ。この波ではネイティブ Go が客観的により良く、そのように宣言します。詳細：[docs/version-0.30.md](docs/version-0.30.md)。

**0.29：** 決定論的データサイエンスのフォールバックはモデルなしでも引き受けます。**0.28：** ローカルデータサイエンス（t 検定、ANOVA、p 付き回帰、系列、IDW 地理、グラフ）。**0.27：** モデル前の決定論的「descárgalo」。**0.26：** 生きた数式を持つ本物の Excel と `/api` セレクター。全履歴は [CHANGELOG.md](CHANGELOG.md) に。

## 🔓 自前の検閲なし

所有者の明示的な決定により、Chase は成人間の合法的な成人コンテンツに自前のフィルターを置きません。唯一の制限は法的・運用的なものです：未成年、非同意、違法は常に拒否。破壊的なものは確認を求めます。詳細は [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md)。

## 一文でいうアイデア

Chase は単一 Go バイナリの個人エージェントです。モデルが考え、会話します。Go はコードが得意なすべて——計算、検索、集計、変換、検証——をローカルで決定論的に 0 トークンで実行し、判断や言語が必要なときだけトークンを使います。

## 何であり、何でないか

本物の手を持つエージェントです：記憶、メモ、予定、ドキュメント、データ、ウェブ、チャネル（Telegram、WhatsApp）、デスクトップ、プラットフォームへ接続する API と CLI、誰にも依存しないローカルモデル、決定論的ツール。変装したチャットボットではなく、結果検索エンジンではなく、数字や引用を捏造しません。証拠がなければ、そう宣言します。

## 哲学

生き方としてのトークン効率。質素なハードウェア優先（古い PC、Termux、USB）から高級機までスケール。MIT オープンソースと多言語ドキュメント。ブレーキ付き自律性（支払い、公開、削除、署名は確認を求める。秘密はリポジトリにもチャットにも決して入れない）。名前のある証明による技術的正直さ。

## 能力と正直な数

実在し検証可能な数：`Catalog()` には **133 エントリ**。1つが 120 サブツールのマスターをディスパッチするので、ローカルに 0 トークンで **252 の呼び出し可能な名前**があり、さらに発見可能なモデルツールがあります。ガイド：[プロバイダー](docs/proveedores.md) · [インストール](docs/instalacion.md) · [Termux エキスパート](docs/termux-experto.md) · [プラットフォーム](docs/plataformas-experto.md) · [状態](docs/ESTADO.md)。

## Chase をあなたのプラットフォームへ接続（API または CLI）

Chase 内で `/api` と書くと、コピー可能な完全ブロック（Display name、公開 HTTPS Base URL、API key、内部でスケールする単一 `chase` モデル）を生成します。`/cli` は引数を別フィールドにしたコマンドを生成します。ガイド：[docs/conectar-plataforma.md](docs/conectar-plataforma.md)。

## 誰にも依存しないローカルモデル

Chase は RAM を検出し、適したローカルモデルを推奨し、所有者の閉じた命令（「descárgalo」）でモデルより前にランタイムがダウンロードします。API なし、クラウドなしでも、決定論的ツールは 0 トークンで働き続けます。

## 正直な状態と限界

Chase 0.44 は全プラットフォーム向けインストーラー（release に 21 ファイル）とともに公開され、所有者のサーバーにデプロイされ、デプロイ先で検証済みです。APK と Termux は所有者の OPPO Reno7 でテスト済みです。Termux の設定をインポートし、モデルで起動しました。宣言済みの制限：ChaseOS は 0.39 のままで、その ISO は実ハードウェアでは未テストです。完全な OCR は署名済みエンジンのないインターフェースのままです。所有者による Linux と Telegram でのテストが引き続き関門です。全体像は [docs/ESTADO.md](docs/ESTADO.md)。

## エコシステム

[iglm/chase](https://github.com/iglm/chase) エージェント · [iglm/chase-os](https://github.com/iglm/chase-os) USB/ISO OS · [lucasmateo.cloud](https://lucasmateo.cloud) 作者の編集ショーケース。

## ライセンス

MIT。作者：**Lucas Mateo Tabares Franco**。

- Safe GemBridge pairing (0.53): `chase pair connect <url>` approves in your GemBridge, read-only by default, no copied tokens; `pause`/`revoke` cut locally. See [docs/version-0.53.en.md](docs/version-0.53.en.md).

---

<!-- m374-mapa-visual -->
## 🗺️ リポジトリのビジュアルマップ

[![Last commit](https://img.shields.io/github/last-commit/iglm/chase?style=flat-square)](https://github.com/iglm/chase/commits) [![Repo size](https://img.shields.io/github/repo-size/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![Top language](https://img.shields.io/github/languages/top/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square)](LICENSE) [![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/iglm/chase?style=flat-square)](https://github.com/iglm/chase/releases/latest)

このマップは、リポジトリが今日実際に含むものだけをまとめます：ツリー内の 2310 ファイル、主言語 Go、ライセンス MIT。上のバッジはGitHubの動的バッジ（最終コミット、サイズ、言語）で、手書きの数字ではありません。リポジトリが変わればバッジも自動で変わります。

### アーキテクチャと流れの概要

```mermaid
flowchart LR
  U["ユーザー"]
  R["自然言語のリクエスト"]
  T["ローカルツール優先（0トークン）"]
  M["Markdownの脳メモリ"]
  AI["AIモデル、必要なときだけ"]
  CH["チャネル：ターミナル、Android、API/CLI"]
  A["証拠付きの回答"]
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

| 探しているもの | どこにあるか | 使い方／入り方 |
|---|---|---|
| `START_HERE.en.md` | [`START_HERE.en.md`](START_HERE.en.md) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| `START_HERE.md` | [`START_HERE.md`](START_HERE.md) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| チャネル：ターミナル、Android、API/CLI | [`android/`](android/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| リソースとアイコン（assets/） | [`assets/`](assets/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| 検証と証拠 | [`benchmarks/`](benchmarks/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| チャネル：ターミナル、Android、API/CLI | [`bridges/`](bridges/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| ソースコード | [`cmd/`](cmd/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| 分離されたDockerコンテナ | [`deploy/`](deploy/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| ドキュメント（docs/） | [`docs/`](docs/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| 例 | [`examples/`](examples/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| `go.mod` | [`go.mod`](go.mod) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| ソースコード | [`internal/`](internal/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| USBメモリまたはISO | [`portable-os/`](portable-os/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| USBメモリまたはISO | [`portable/`](portable/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| 自前スクリプト（scripts/） | [`scripts/`](scripts/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| 方法と記録された失敗 | [`strategies/`](strategies/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| テンプレートとツール | [`tools/`](tools/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |
| ブラウザゲーム（PWA） | [`xbox/`](xbox/) | リンク先のフォルダやファイルを開き、そのREADMEやガイドに従ってください。 |

### 実際の形態・プラットフォーム・バージョン

| 形態／プラットフォーム | どこにあるか | 正直な注記 |
|---|---|---|
| Windows 10/11 (zip / PowerShell) | [Releases](https://github.com/iglm/chase/releases/latest) | リンク先のreleasesページでダウンロードと注記を確認してください。 |
| Android APK + Termux | [Releases](https://github.com/iglm/chase/releases/latest) | リンク先のreleasesページでダウンロードと注記を確認してください。 |
| Linux / macOS (install.sh) | [scripts/](scripts/) | このREADMEの上のセクションに手順の詳細があります。 |
| USB portable / ChaseOS | [iglm/chase-os](https://github.com/iglm/chase-os) | このREADMEの上のセクションに手順の詳細があります。 |
| v0.54 · v0.53 · v0.52 | [Releases](https://github.com/iglm/chase/releases) | リンク先のreleasesページでダウンロードと注記を確認してください。 |

著者：**Lucas Mateo Tabares Franco** · ライセンス MIT · リポジトリ：[`iglm/chase`](https://github.com/iglm/chase)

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
