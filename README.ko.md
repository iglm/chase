<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### 손으로 일하고 필요할 때만 입을 쓰는 가벼운 개인 에이전트

**[⬇️ 설치](#-instalar-chase--un-solo-comando)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[제공자](docs/proveedores.md) ·
[저자의 기술](docs/tecnologias-del-autor.md) ·
[상태](docs/ESTADO.md) ·
[작은 큐](docs/filita.md) · [스마트 큐](docs/cola-inteligente.md) · [세균식 설계](docs/diseno-bacteriano.md) ·
[📱 Termux 전문가](docs/termux-experto.md) · [🖥️ 모든 플랫폼 전문가](docs/plataformas-experto.md) ·
[🎬 튜토리얼 영상](docs/videos-tutoriales.md)

**저자: Lucas Mateo Tabares Franco · MIT 라이선스 · Go · 단일 바이너리**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![쇼케이스](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, Lucas Mateo Tabares Franco의 진짜 시추](docs/assets/hero-chase.webp)

*Chase는 Lucas의 시추 이름을 따왔습니다. 작고, 충실하며
항상 주의 깊습니다. 모든 것에 짖지 않습니다. 먼저 보고, 계산하고,
기억을 찾고… 필요할 때만 모델과 이야기합니다.*

</div>

<div align="center">

> **0.70 신규 — 토큰 0 순수 Go 10개 영역과 연결된 모듈:** 강화된 자기개선, 영구 RAG, `fuzzy-match`, `simhash-dup`, `extraer-claves`, `json-patch`, 산점도 포함 `grafico-svg`, `walkforward-paper`, `cola-mmc`, `html-a-md`. 0.69의 안전한 allowlist를 가진 도달 가능한 115개 모듈 위에 구축. 실제 개수: 로컬 **156개 항목 / 호출 가능 275개 이름**. 공개된 설치 파일: v0.69(21개 파일)와 ChaseOS v0.69-debian ISO. v0.70은 같은 기준으로 마무리 중. 자세한 내용은 이 README 끝과 [docs/version-0.70.en.md](docs/version-0.70.en.md) 참조.

## ⬇️ Chase 설치 — 명령 하나

**복사, 붙여넣기, Enter. 복잡한 URL 없이, 컴파일할 것 없이.**
끝나면 가이드 설정이 저절로 열립니다. 그 뒤에는 `chase`만 입력하면 됩니다.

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

### 🤖 Android — 직접 APK

**Android: [⬇️ Chase.apk 다운로드](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** — Chase의 안정 키로 서명된 APK입니다. 전화에서 열고 Android가 요청하면 브라우저에서 설치를 허용하세요.
· 모든 플랫폼과 버전:
[Releases](https://github.com/iglm/chase/releases)

### 📦 설치 프로그램 직접 다운로드 (명령 없이)

| 당신의 기기 | 다운로드 | 당신이 할 일 |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-windows-amd64.zip)** | 압축을 풀고 `chase.exe setup` 실행. 그다음 `chase.exe` |
| 🤖 Android (전화) | **[⬇️ Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** | 다운로드하고 파일을 열어 덮어 설치하세요. 데이터와 설정은 유지됩니다 |
| 💾 휴대용 USB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-usb-portable.zip)** | USB에 압축을 풀고 Telegram/Desktop 런처 열기. 가이드: [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB 미니 운영체제 | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chaseusb.apkovl.tar.gz)** | 최소 Alpine과 콘솔의 Chase로 x86_64 PC를 USB에서 부팅. 가이드: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/서버 | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.deb)** | 압축 해제(또는 `sudo apt install ./chase-linux-amd64.deb`) 후 `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-arm64.tar.gz)** | 압축 해제 후 `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-amd64.tar.gz)** | 압축 해제 후 `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-termux-android-arm64.tar.gz)** | 또는 Termux에서 짧은 명령: `curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh \| sh`, 첫 성공은 읽기 전용 감사 `chase plataforma`(별칭 `chase termux`, 0.01부터), 그다음 `chase setup`. 가이드: [docs/termux-experto.md](docs/termux-experto.md) · [모든 플랫폼](docs/plataformas-experto.md) |
| 📱 iPhone (PWA) | 스토어 없이: Safari → 공유 → 홈 화면에 추가 | 가이드: [docs/pwa-iphone.md](docs/pwa-iphone.md) |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.deb)** | 압축 해제 또는 `.deb` 설치 후 `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-386.tar.gz)** | 오래된 기기와 작은 보드 |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-s390x.tar.gz)** | 서버와 특수 아키텍처 |
| 🔐 다운로드 검증 | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/download/v0.70/SHA256SUMS.txt)** | 파일의 SHA-256 비교 |
| 🗂️ 모든 버전 | **[Releases](https://github.com/iglm/chase/releases)** | 설치 프로그램 전체 이력 |

> 이미 Chase가 설치되어 있다면 아무것도 다운로드하지 말고 채팅 안에서 **`/update`**를
> 쓰세요. 최신 안정 버전으로 저절로 올라갑니다.

<div align="center">

끝나면, 어떤 시스템에서든:

가이드 설정은 설치할 때 저절로 열립니다. 짧은 화면에
CHASE가 추천하는 로컬 모델, 사전 설정된 7API,
OpenRouter, Custom → **`chase`**는 채팅을, **`chase desktop`**은 데스크톱용을 엽니다.
Telegram은 선택 사항이며 결코 필수가 아닙니다. 큰 로컬 모델을 다운로드하기 전에 가이드 설정은 RAM에 따라 보조 모델을 제공합니다.
설치된 뒤에는 **`/update`**로 저절로 업데이트됩니다.

플랫폼별 상세: [docs/instalacion.md](docs/instalacion.md) · Linux에서는 설치 프로그램이 애플리케이션 메뉴에 **Chase** 바로가기를 만들고 PATH에 `~/.local/bin`이 없으면 알립니다. 제거: `sh ~/.local/share/chase/uninstall.sh`(설정과 두뇌는 보존).

🎬 **영상으로 보고 싶나요?** 학습 순서대로 배열되고 각 영상 뒤에 연습이 있는 30개 영상의 인터랙티브 튜토리얼 경로: [제로부터 Chase — 튜토리얼 영상 플레이리스트](docs/videos-tutoriales.md)

</div>

## 📊 Chase v0.70 및 ChaseOS v0.69-debian: 실제 버전, 플랫폼 및 설치 파일

Data verified against the real releases on 2026-12-23: [Chase v0.70](https://github.com/iglm/chase/releases/tag/v0.70) (2026-12-23, 21 files) is the standalone agent; [ChaseOS v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) (2026-12-22, 5 files) is the bootable operating system and ships Chase v0.69 preloaded. They are different versions and are not mixed. Every link is direct and versioned, with each file's real size in bytes.

### Current versions compared

| Piece | Version and date | What it is | Where |
|---|---|---|---|
| **Chase** | v0.70 · 2026-12-26 | The lightweight personal agent (single Go binary) for your everyday system | [iglm/chase](https://github.com/iglm/chase) · [release v0.70](https://github.com/iglm/chase/releases/tag/v0.70) |
| **ChaseOS** | v0.69-debian · 2026-12-25 | Bootable Debian operating system with Chase v0.69 preloaded | [iglm/chase-os](https://github.com/iglm/chase-os) · [release v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) |
| **Vitrina / Showcase** | 2026-12-26 | chase.lucasmateo.cloud | [chase.lucasmateo.cloud](https://chase.lucasmateo.cloud/) · [site/](https://github.com/iglm/chase-os/tree/main/site) |

### Every Chase v0.70 installer (21 files, real sizes)

| 플랫폼 | 파일(직접 다운로드) | 실제 크기 |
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

### 무엇을 원하나요? 어디에 있나요? 어떻게 사용하나요?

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

## 🧪 적대적 벤치마크: 1,000/1,000

2026-12-17 Chase는 컴파일된 바이너리에 대한 실제 적대적 테스트를 통과했습니다: **유료 모델 1,000/1,000 케이스, 로컬 모델 1,000/1,000 케이스**(llama.cpp를 갖춘 Qwen2.5-1.5B, Ollama 없이), 10개 카테고리 × 100, 두 엔진 모두 숨겨진 홀드아웃 100/100, 무거운 작업 30/30. Go가 계산, 검색, 집계하는 곳에서는 로컬이 유료와 동등합니다. 정직한 상태: Linux + Telegram은 테스트로 검증됨. ChaseOS는 가상 머신에서 검증됨, 실제 하드웨어는 대기 중.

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

## 🚀 0.44 새 소식 — 기한이 정말로 취소하고, 불확실한 효과는 맹목적으로 반복되지 않습니다

쉬운 말로 내부 강화: 미션 기한이 만료되면 Chase는 이제 작업을 정말로 취소합니다(이전에는 기다리기를 멈출 뿐 고아가 계속 지출했습니다). 서브에이전트 무리에는 전체 기한이 있어 멈추지 않고, 채널은 무제한으로 작업을 쌓지 않고도 폭주를 견딥니다. 또한 밖으로 나가는 모든 효과(SMS, 통화, Telegram이나 WhatsApp 메시지, 주문)는 나가기 전에 영구 레지스트리에 기록됩니다. 확인 없이 네트워크가 끊겨도 Chase는 맹목적으로 반복하지 않습니다. 소유자가 정확한 문구(`chase efectos`)로 해결할 수 있도록 보이는 격리 상태에 남기고, 프로브가 있는 곳(Binance)에서는 스스로 확인합니다. 솔직히: 취소는 협력적이고, 프로브가 없으면 모호한 것은 당신의 문구를 기다리며, 이 버전은 아직 실제 하드웨어(신호 없는 Reno7, Xbox, Linux+Telegram)에서 검증되지 않았습니다. ChaseOS는 여전히 0.39입니다. 자세히: [docs/version-0.44.md](docs/version-0.44.md) · [docs/efectos-inciertos.md](docs/efectos-inciertos.md).

## 🚀 0.40–0.43 새 소식 — APK와 Termux, 실제 휴대전화에서 테스트 완료

소유자가 OPPO Reno7에서 테스트했습니다(2026-12-21). APK는 Termux를 스스로 찾아내고, Termux에 이미 있던 설정을 가져오며(카탈로그의 어떤 제공업체든 가능, Keystore에 암호화되어 저장, 본인의 설정을 덮어쓰지 않음), Termux가 있어도 없어도 작동합니다. Termux 명령 권한을 부여하면 가져오기와 재시작이 이루어지고, «Termux에서 설정 가져오기» 버튼은 무엇을 가져왔는지 또는 어떤 연결 고리가 빠졌는지를 비밀을 표시하지 않고 알려 줍니다. Termux의 `/update`는 올바른 쓰기 가능 경로에 설치하고, «내 휴대전화 개선해 줘»는 토큰 0개로 휴대전화를 진단하며, APK에는 SHA-256을 검증하면서 업데이트를 찾아 적용하는 버튼이 있습니다. 자세한 내용: [docs/version-0.43.md](docs/version-0.43.md) · [docs/apk-termux.md](docs/apk-termux.md).

## 🚀 0.34 새 기능 — 실제 /status와 /restart, 전체 명령 세트

23개 명령의 중앙 레지스트리가 도움말, Telegram 메뉴, WhatsApp 목록, 데스크톱 템플릿을 생성합니다. `/restart`는 실제로 재시작하고 같은 채팅에서 돌아왔음을 알리며, `/status`는 탐침으로 확인한 건강 상태를, `/doctor`는 실제 탐침 진단을 보여줍니다. 상세: [docs/comandos.en.md](docs/comandos.en.md)。

## 🚀 0.30 새 기능 — 2, 3, 4차 파동: 새 능력 117개

Python 패키지 전체를 이식하거나 Python 인터프리터를 넣지 않고 네이티브 Go로 수확: **능력 117개**(평가된 102개 + 현장과 편집에서 온 새 15개)를 내부 모듈 12개에, 표준 라이브러리만, cgo 없이, 새 의존성 없이, 각각 Python을 오라클로 동등성이 증명됨.

- **문서:** PDF 추출/병합/분할/생성, Excel xlsx, Word docx, PowerPoint pptx, OCR 파싱.
- **텍스트와 웹:** Markdown→HTML, frontmatter, 깨끗한 기사, RSS/Atom, 언어 감지, TF-IDF, TextRank, 엔터티, Fernández-Huerta 가독성, DOI/ISBN/ORCID/BibTeX.
- **네트워크와 형식:** 재시도 있는 HTTP, 사이트맵, robots, DNS, IP 서브넷, RDAP, REST, GraphQL, WebSockets, MQTT; JSON Schema, 안전한 YAML, TOML, XML/XPath, 콜롬비아 CSV, protobuf, MessagePack, 템플릿, 모니터링.
- **현장:** 단위, NPV/IRR 재무, 콜롬비아 공휴일, 반복, 도일, Penman-Monteith ET0, 물 수지, NPK, 개량제, 관개, USDA 토양, FAO 29 수질, BBCH 생물계절.
- **미디어와 유틸리티:** 이미지, EXIF, WAV, 자체 QR과 바코드, 암호/TOTP, zip-slip 방지 압축, MIME, ICS, vCard, es-CO 형식.
- **학습과 최적화:** k-means, kNN, CART, 포레스트, 로지스틱, Naive Bayes, PCA/SVD, DBSCAN, 교차 검증; Holt-Winters, 심플렉스, 헝가리안, TSP, Monte Carlo, Dijkstra/A*, PageRank, 배낭.
- **새로운, 예상 못 한 것:** 체리→수출급 수확, 작업 창, 로트별 현장 일지, Wilson 구간을 갖춘 녹병/천공충 발생률, 샘플링, 경계, 강우 기록, 커피 비용과 손익분기점, 투입재 비교기, 수확 후 처리, 묘목장, FEFO 창고, 원고 불일치, 상호 참조, 검증된 Zenodo 시트.

전부 연결됨: 일상 언어로 된 모델 도구(`herramienta_campo`, `herramienta_documentos`, `herramienta_texto`, `herramienta_red`, `herramienta_ml`, `herramienta_nuevas`), 패밀리별 명시적 디스패치(`campo: festivos 2026`, `citas: doi …`, `red: subred 192.168.1.0/24`), 업데이트된 카탈로그. wazero를 쓴 Wasm은 성숙한 서명 엔진이 있고 관련 있을 때만. 이 파동에서는 네이티브 Go가 객관적으로 더 나았고 그렇게 선언합니다. 상세: [docs/version-0.30.md](docs/version-0.30.md).

**0.29:** 결정론적 데이터 과학 폴백은 모델 없이도 맡습니다. **0.28:** 로컬 데이터 과학(t 검정, ANOVA, p 있는 회귀, 시계열, IDW 지리, 그래프). **0.27:** 모델 앞의 결정론적 "descárgalo". **0.26:** 살아 있는 수식을 가진 진짜 Excel과 `/api` 선택기. 전체 이력은 [CHANGELOG.md](CHANGELOG.md)에.

## 🔓 자체 검열 없음

소유자의 명시적 결정으로 Chase는 성인 간 합법적인 성인 콘텐츠에 자체 필터를 두지 않습니다. 유일한 한계는 법적·운영상 한계입니다: 미성년자, 비동의, 불법은 항상 거부됩니다. 파괴적인 것은 확인을 요청합니다. 상세는 [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md)에.

## 한 문장으로 본 아이디어

Chase는 단일 Go 바이너리 안의 개인 에이전트입니다. 모델이 생각하고 대화합니다. Go는 코드가 더 잘하는 모든 것—계산, 검색, 집계, 변환, 검증—을 로컬에서 결정론적으로 0 토큰으로 실행하고, 판단이나 언어가 필요할 때만 토큰을 씁니다.

## 무엇이고 무엇이 아닌가

진짜 손을 가진 에이전트입니다: 기억, 메모, 일정, 문서, 데이터, 웹, 채널(Telegram, WhatsApp), 데스크톱, 플랫폼에 연결하는 API와 CLI, 누구에게도 의존하지 않는 로컬 모델, 결정론적 도구. 변장한 챗봇이 아니고, 결과 검색 엔진이 아니며, 숫자나 인용을 지어내지 않습니다. 증거가 없으면 그렇게 선언합니다.

## 철학

삶의 방식으로서의 토큰 효율. 소박한 하드웨어 우선(오래된 PC, Termux, USB)에서 고급형까지 확장. MIT 오픈 소스와 다국어 문서. 브레이크 있는 자율성(결제, 게시, 삭제, 서명은 확인 요청. 비밀은 저장소에도 채팅에도 절대 넣지 않음). 이름 있는 증거를 갖춘 기술적 정직함.

## 능력과 정직한 개수

실제 검증 가능한 개수: `Catalog()`에는 **항목 133개**가 있습니다. 하나가 하위 도구 120개의 마스터를 디스패치하므로 로컬에 0 토큰으로 **호출 가능한 이름 252개**가 있고, 거기에 발견 가능한 모델 도구가 더해집니다. 가이드: [제공자](docs/proveedores.md) · [설치](docs/instalacion.md) · [Termux 전문가](docs/termux-experto.md) · [플랫폼](docs/plataformas-experto.md) · [상태](docs/ESTADO.md).

## Chase를 당신의 플랫폼에 연결 (API 또는 CLI)

Chase 안에서 `/api`를 쓰면 복사 가능한 완전한 블록(Display name, 공개 HTTPS Base URL, API key, 내부에서 확장되는 단일 `chase` 모델)을 생성합니다. `/cli`는 인수가 별도 필드에 있는 명령을 생성합니다. 가이드: [docs/conectar-plataforma.md](docs/conectar-plataforma.md).

## 누구에게도 의존하지 않는 로컬 모델

Chase는 RAM을 감지하고, 적합한 로컬 모델을 추천하며, 소유자의 닫힌 명령("descárgalo")으로 모델보다 먼저 런타임이 다운로드합니다. API 없이, 클라우드 없이도 결정론적 도구는 0 토큰으로 계속 일합니다.

## 정직한 상태와 한계

Chase 0.44은 모든 플랫폼용 설치 프로그램(release에 파일 21개)과 함께 공개되었고, 소유자의 서버에 배포되어 대상에서 검증되었습니다. APK와 Termux는 소유자의 OPPO Reno7에서 테스트되었습니다. Termux 설정을 가져와 모델로 진입했습니다. 선언된 한계: ChaseOS는 여전히 0.39이며 그 ISO는 실제 하드웨어에서 테스트되지 않았습니다. 완전한 OCR은 여전히 서명된 엔진이 없는 인터페이스입니다. 소유자의 Linux 및 Telegram 테스트가 여전히 관문입니다. 전체 그림은 [docs/ESTADO.md](docs/ESTADO.md)에 있습니다.

## 생태계

[iglm/chase](https://github.com/iglm/chase) 에이전트 · [iglm/chase-os](https://github.com/iglm/chase-os) USB/ISO 운영체제 · [lucasmateo.cloud](https://lucasmateo.cloud) 저자의 편집 쇼케이스.

## 라이선스

MIT. 저자: **Lucas Mateo Tabares Franco**.

- Safe GemBridge pairing (0.53): `chase pair connect <url>` approves in your GemBridge, read-only by default, no copied tokens; `pause`/`revoke` cut locally. See [docs/version-0.53.en.md](docs/version-0.53.en.md).

---

<!-- m374-mapa-visual -->
## 🗺️ 저장소 비주얼 맵

[![Last commit](https://img.shields.io/github/last-commit/iglm/chase?style=flat-square)](https://github.com/iglm/chase/commits) [![Repo size](https://img.shields.io/github/repo-size/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![Top language](https://img.shields.io/github/languages/top/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square)](LICENSE) [![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/iglm/chase?style=flat-square)](https://github.com/iglm/chase/releases/latest)

이 맵은 저장소가 오늘 실제로 담고 있는 것만 요약합니다: 트리의 파일 2310개, 주 언어 Go, 라이선스 MIT. 위 배지는 손으로 쓴 숫자가 아니라 GitHub 동적 배지(마지막 커밋, 크기, 언어)이며, 저장소가 바뀌면 배지도 자동으로 바뀝니다.

### 아키텍처와 흐름 한눈에 보기

```mermaid
flowchart LR
  U["사용자"]
  R["자연어 요청"]
  T["로컬 도구 우선(0 토큰)"]
  M["Markdown 두뇌 메모리"]
  AI["AI 모델, 필요할 때만"]
  CH["채널: 터미널, Android, API/CLI"]
  A["증거 있는 답변"]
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

| 찾는 것 | 어디에 있는지 | 사용법/들어가는 법 |
|---|---|---|
| `START_HERE.en.md` | [`START_HERE.en.md`](START_HERE.en.md) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| `START_HERE.md` | [`START_HERE.md`](START_HERE.md) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| 채널: 터미널, Android, API/CLI | [`android/`](android/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| 리소스와 아이콘(assets/) | [`assets/`](assets/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| 검증과 증거 | [`benchmarks/`](benchmarks/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| 채널: 터미널, Android, API/CLI | [`bridges/`](bridges/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| 소스 코드 | [`cmd/`](cmd/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| 격리된 Docker 컨테이너 | [`deploy/`](deploy/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| 문서(docs/) | [`docs/`](docs/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| 예제 | [`examples/`](examples/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| `go.mod` | [`go.mod`](go.mod) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| 소스 코드 | [`internal/`](internal/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| USB 드라이브 또는 ISO | [`portable-os/`](portable-os/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| USB 드라이브 또는 ISO | [`portable/`](portable/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| 자체 스크립트(scripts/) | [`scripts/`](scripts/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| 방법과 기록된 오류 | [`strategies/`](strategies/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| 템플릿과 도구 | [`tools/`](tools/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |
| 브라우저 게임(PWA) | [`xbox/`](xbox/) | 링크된 폴더나 파일을 열고 그 README나 가이드를 따르세요. |

### 실제 형태, 플랫폼, 버전

| 형태/플랫폼 | 어디에 있는지 | 솔직한 메모 |
|---|---|---|
| Windows 10/11 (zip / PowerShell) | [Releases](https://github.com/iglm/chase/releases/latest) | 링크된 releases 페이지에서 다운로드와 노트를 확인하세요. |
| Android APK + Termux | [Releases](https://github.com/iglm/chase/releases/latest) | 링크된 releases 페이지에서 다운로드와 노트를 확인하세요. |
| Linux / macOS (install.sh) | [scripts/](scripts/) | 이 README 위쪽 섹션에 단계별 설명이 있습니다. |
| USB portable / ChaseOS | [iglm/chase-os](https://github.com/iglm/chase-os) | 이 README 위쪽 섹션에 단계별 설명이 있습니다. |
| v0.54 · v0.53 · v0.52 | [Releases](https://github.com/iglm/chase/releases) | 링크된 releases 페이지에서 다운로드와 노트를 확인하세요. |

저자: **Lucas Mateo Tabares Franco** · 라이선스 MIT · 저장소: [`iglm/chase`](https://github.com/iglm/chase)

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
