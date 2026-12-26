<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### हल्का व्यक्तिगत एजेंट जो हाथों से काम करता है और मुँह केवल ज़रूरत पर इस्तेमाल करता है

**[⬇️ इंस्टॉल करें](#-instalar-chase--un-solo-comando)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[प्रदाता](docs/proveedores.md) ·
[लेखक की प्रौद्योगिकियाँ](docs/tecnologias-del-autor.md) ·
[स्थिति](docs/ESTADO.md) ·
[छोटी कतार](docs/filita.md) · [स्मार्ट कतार](docs/cola-inteligente.md) · [जीवाणु डिज़ाइन](docs/diseno-bacteriano.md) ·
[📱 Termux विशेषज्ञ](docs/termux-experto.md) · [🖥️ सभी प्लेटफ़ॉर्म विशेषज्ञ](docs/plataformas-experto.md) ·
[🎬 ट्यूटोरियल वीडियो](docs/videos-tutoriales.md)

**लेखक: Lucas Mateo Tabares Franco · MIT लाइसेंस · Go · एक ही बाइनरी**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![शोकेस](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, Lucas Mateo Tabares Franco का असली Shih Tzu](docs/assets/hero-chase.webp)

*Chase का नाम Lucas के Shih Tzu पर रखा गया है: छोटा, वफ़ादार और
हमेशा सतर्क। वह हर बात पर नहीं भौंकता। पहले देखता है, गणना करता है,
अपनी स्मृति में खोजता है… और केवल ज़रूरत हो तो मॉडल से बात करता है।*

</div>

<div align="center">

> **0.70 में नया — शून्य टोकन वाले दस शुद्ध-Go मोर्चे और जुड़े हुए मॉड्यूल:** मजबूत स्व-सुधार, स्थायी RAG, `fuzzy-match`, `simhash-dup`, `extraer-claves`, `json-patch`, `grafico-svg` स्कैटर सहित, `walkforward-paper`, `cola-mmc` और `html-a-md`, 0.69 की सुरक्षित allowlist वाले 115 पहुँच योग्य मॉड्यूलों पर। असली गिनती: स्थानीय **156 प्रविष्टियाँ / 275 बुलाए जा सकने वाले नाम**। प्रकाशित इंस्टॉलर: v0.69 (21 फ़ाइलें) और ChaseOS v0.69-debian ISO; v0.70 उसी मानक से बंद हो रहा है। विवरण इस README के अंत में और [docs/version-0.70.en.md](docs/version-0.70.en.md) में।

## ⬇️ Chase इंस्टॉल करें — एक ही कमांड

**कॉपी, पेस्ट, Enter। कोई जटिल URL नहीं, कुछ भी कंपाइल नहीं करना।**
ख़त्म होने पर निर्देशित सेटअप खुद खुलता है; उसके बाद केवल `chase`।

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

### 🤖 Android — सीधा APK

**Android: [⬇️ Chase.apk डाउनलोड करें](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** — Chase की स्थिर कुंजी से हस्ताक्षरित APK; इसे अपने फ़ोन पर खोलें और Android माँगे तो ब्राउज़र से इंस्टॉल की अनुमति दें।
· सभी प्लेटफ़ॉर्म और संस्करण:
[Releases](https://github.com/iglm/chase/releases)

### 📦 इंस्टॉलर सीधे डाउनलोड (कमांड के बिना)

| आपका उपकरण | डाउनलोड | आप क्या करते हैं |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-windows-amd64.zip)** | अनज़िप करें और `chase.exe setup` चलाएँ; फिर `chase.exe` |
| 🤖 Android (फ़ोन) | **[⬇️ Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** | डाउनलोड करें, फ़ाइल खोलें और पिछली के ऊपर इंस्टॉल करें: आपका डेटा और कॉन्फ़िगरेशन बने रहते हैं |
| 💾 पोर्टेबल USB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-usb-portable.zip)** | USB पर अनज़िप करें, Telegram/Desktop लॉन्चर खोलें; मार्गदर्शिका: [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB मिनी ऑपरेटिंग सिस्टम | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chaseusb.apkovl.tar.gz)** | न्यूनतम Alpine और कंसोल में Chase के साथ x86_64 PC को USB से बूट करें; मार्गदर्शिका: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/सर्वर | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.deb)** | अनज़िप करें (या `sudo apt install ./chase-linux-amd64.deb`) और `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-arm64.tar.gz)** | अनज़िप करें और `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-amd64.tar.gz)** | अनज़िप करें और `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-termux-android-arm64.tar.gz)** | या Termux में छोटा कमांड: `curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh \| sh`, आपकी पहली सफलता केवल-पढ़ने ऑडिट `chase plataforma` (उपनाम `chase termux`, 0.01 से) है और फिर `chase setup`; मार्गदर्शिका: [docs/termux-experto.md](docs/termux-experto.md) · [सभी प्लेटफ़ॉर्म](docs/plataformas-experto.md) |
| 📱 iPhone (PWA) | स्टोर के बिना: Safari → साझा करें → होम स्क्रीन पर जोड़ें | मार्गदर्शिका: [docs/pwa-iphone.md](docs/pwa-iphone.md) |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.deb)** | अनज़िप करें या `.deb` इंस्टॉल करें और `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-386.tar.gz)** | पुराने उपकरण और छोटे बोर्ड |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-s390x.tar.gz)** | सर्वर और विशेष आर्किटेक्चर |
| 🔐 डाउनलोड सत्यापित करें | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/download/v0.70/SHA256SUMS.txt)** | अपनी फ़ाइल के SHA-256 की तुलना करें |
| 🗂️ सभी संस्करण | **[Releases](https://github.com/iglm/chase/releases)** | इंस्टॉलरों का पूरा इतिहास |

> Chase पहले से इंस्टॉल है: कुछ डाउनलोड न करें, चैट के अंदर **`/update`**
> लिखें और वह खुद नवीनतम स्थिर संस्करण पर चढ़ जाता है।

<div align="center">

ख़त्म होने पर, किसी भी सिस्टम में:

निर्देशित सेटअप इंस्टॉल पर खुद खुलता है: छोटी स्क्रीन जिसमें
CHASE द्वारा अनुशंसित स्थानीय मॉडल, पूर्व-कॉन्फ़िगर 7API,
OpenRouter और Custom → **`chase`** चैट खोलता है · **`chase desktop`** डेस्कटॉप वाला।
Telegram वैकल्पिक है, कभी शर्त नहीं। स्थानीय मॉडल के बड़े डाउनलोड से पहले निर्देशित सेटअप आपकी RAM के अनुसार सहायक मॉडल देता है।
इंस्टॉल होने के बाद वह **`/update`** से खुद अपडेट होता है।

प्लेटफ़ॉर्म अनुसार विवरण: [docs/instalacion.md](docs/instalacion.md) · Linux में इंस्टॉलर आपके एप्लिकेशन मेनू में **Chase** शॉर्टकट बनाता है और PATH में `~/.local/bin` न हो तो चेतावनी देता है; अनइंस्टॉल: `sh ~/.local/share/chase/uninstall.sh` (आपकी कॉन्फ़िगरेशन और मस्तिष्क बनाए रखता है)।

🎬 **वीडियो में देखना पसंद है?** सीखने के क्रम में और हर एक के बाद अभ्यास के साथ 30 वीडियो का इंटरैक्टिव ट्यूटोरियल मार्ग: [शून्य से Chase — ट्यूटोरियल वीडियो प्लेलिस्ट](docs/videos-tutoriales.md)

</div>

## 📊 Chase v0.70 और ChaseOS v0.69-debian: वास्तविक संस्करण, प्लेटफ़ॉर्म और इंस्टॉलर

Data verified against the real releases on 2026-12-23: [Chase v0.70](https://github.com/iglm/chase/releases/tag/v0.70) (2026-12-23, 21 files) is the standalone agent; [ChaseOS v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) (2026-12-22, 5 files) is the bootable operating system and ships Chase v0.69 preloaded. They are different versions and are not mixed. Every link is direct and versioned, with each file's real size in bytes.

### Current versions compared

| Piece | Version and date | What it is | Where |
|---|---|---|---|
| **Chase** | v0.70 · 2026-12-26 | The lightweight personal agent (single Go binary) for your everyday system | [iglm/chase](https://github.com/iglm/chase) · [release v0.70](https://github.com/iglm/chase/releases/tag/v0.70) |
| **ChaseOS** | v0.69-debian · 2026-12-25 | Bootable Debian operating system with Chase v0.69 preloaded | [iglm/chase-os](https://github.com/iglm/chase-os) · [release v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) |
| **Vitrina / Showcase** | 2026-12-26 | chase.lucasmateo.cloud | [chase.lucasmateo.cloud](https://chase.lucasmateo.cloud/) · [site/](https://github.com/iglm/chase-os/tree/main/site) |

### Every Chase v0.70 installer (21 files, real sizes)

| प्लेटफ़ॉर्म | फ़ाइल (सीधा डाउनलोड) | वास्तविक आकार |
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

### आप क्या चाहते हैं? कहाँ है? कैसे उपयोग करें?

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

## 🧪 प्रतिकूल बेंचमार्क: 1,000/1,000

2026-12-17 को Chase ने संकलित बाइनरी के विरुद्ध असली प्रतिकूल बैटरी पास की: **भुगतान मॉडल में 1,000/1,000 मामले और स्थानीय मॉडल में 1,000/1,000 मामले** (llama.cpp के साथ Qwen2.5-1.5B, Ollama के बिना), 10 श्रेणियाँ × 100, दोनों इंजनों में छिपा holdout 100/100 और 30/30 भारी कार्य। जहाँ Go गणना, खोज या समुच्चय करता है, वहाँ स्थानीय भुगतान के बराबर है। ईमानदार स्थिति: Linux + Telegram बैटरी से परीक्षित; ChaseOS वर्चुअल मशीन में सत्यापित, असली हार्डवेयर बाकी।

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

## 🚀 0.44 की नई बातें — समय-सीमाएँ सचमुच रद्द करती हैं और कोई अनिश्चित प्रभाव अंधाधुंध नहीं दोहराया जाता

सरल भाषा में आंतरिक मजबूती: जब किसी मिशन की समय-सीमा खत्म होती है, तो Chase अब काम को सचमुच रद्द कर देता है (पहले वह सिर्फ़ इंतज़ार करना छोड़ देता था और अनाथ काम खर्च करता रहता था), सब-एजेंट झुंड की एक वैश्विक समय-सीमा है और वह अटकता नहीं, और चैनल बिना असीमित काम जमा किए झोंके झेल लेते हैं। इसके अलावा, बाहर जाने वाला हर प्रभाव —एक SMS, एक कॉल, Telegram या WhatsApp संदेश, एक ऑर्डर— निकलने से पहले एक स्थायी रजिस्टर में दर्ज होता है: यदि नेटवर्क बिना पुष्टि के गिर जाए, तो Chase उसे अंधाधुंध नहीं दोहराता; वह उसे दिखने वाली क्वारंटीन में छोड़ देता है ताकि मालिक उसे एक सटीक वाक्य से सुलझाए (`chase efectos`), और जहाँ जाँच उपलब्ध है (Binance), वह खुद सत्यापित करता है। ईमानदारी से: रद्दीकरण सहयोगात्मक है, जाँच के बिना अस्पष्ट मामला तुम्हारे वाक्य की प्रतीक्षा करता है, और यह संस्करण अभी असली हार्डवेयर पर मान्य नहीं है (बिना सिग्नल Reno7, Xbox, Linux+Telegram); ChaseOS अभी 0.39 पर है। विवरण: [docs/version-0.44.md](docs/version-0.44.md) · [docs/efectos-inciertos.md](docs/efectos-inciertos.md)।

## 🚀 0.40–0.43 की नई बातें — APK और Termux, असली फ़ोन पर परखे गए

मालिक ने अपने OPPO Reno7 पर परखा (2026-12-21): APK खुद Termux को पकड़ लेता है, Termux में पहले से मौजूद आपकी कॉन्फ़िगरेशन आयात करता है (कैटलॉग का कोई भी प्रदाता, Keystore में एन्क्रिप्टेड, आपकी अपनी कॉन्फ़िगरेशन को दबाए बिना) और Termux के साथ भी चलता है और उसके बिना भी। Termux कमांड अनुमति देने पर आयात और रीस्टार्ट हो जाता है; «Termux से कॉन्फ़िगरेशन आयात करें» बटन बताता है कि क्या आयात हुआ या कौन-सी कड़ी छूटी, बिना कोई रहस्य दिखाए। Termux में `/update` सही लिखने योग्य पथ पर इंस्टॉल करता है, «मेरा फ़ोन बेहतर करो» शून्य टोकन में फ़ोन का निदान करता है, और APK में SHA-256 सत्यापित करते हुए अपडेट खोजने और लागू करने का बटन है। विवरण: [docs/version-0.43.md](docs/version-0.43.md) · [docs/apk-termux.md](docs/apk-termux.md)।

## 🚀 0.34 में नया — असली /status और /restart, पूरा कमांड सेट

23 कमांडों का एक केंद्रीय रजिस्टर सहायता, Telegram मेनू, WhatsApp सूची और डेस्कटॉप टेम्पलेट बनाता है। `/restart` सच में पुनरारंभ होता है और उसी चैट में लौटने की सूचना देता है; `/status` जाँची हुई सेहत दिखाता है; `/doctor` असली प्रोब से निदान करता है। विवरण: [docs/comandos.en.md](docs/comandos.en.md)।

## 🚀 0.30 में नया — तरंग 2, 3 और 4: 117 नई क्षमताएँ

पूरे पैकेज पोर्ट किए बिना या Python इंटरप्रेटर डाले बिना Python पैकेजों की मूल Go में कटाई: **117 क्षमताएँ** (102 मूल्यांकित + क्षेत्र और संपादकीय से 15 नई) 12 आंतरिक मॉड्यूलों में, केवल मानक लाइब्रेरी, cgo नहीं और नई निर्भरताएँ नहीं, हर एक Python को ओरेकल मानकर समता सिद्ध।

- **दस्तावेज़:** PDF निकालना/मिलाना/बाँटना/बनाना, Excel xlsx, Word docx, PowerPoint pptx, OCR पार्सिंग।
- **पाठ और वेब:** Markdown→HTML, frontmatter, साफ़ लेख, RSS/Atom, भाषा पहचान, TF-IDF, TextRank, इकाइयाँ, Fernández-Huerta पठनीयता, DOI/ISBN/ORCID/BibTeX।
- **नेटवर्क और प्रारूप:** पुनः प्रयास सहित HTTP, साइटमैप, robots, DNS, IP सबनेट, RDAP, REST, GraphQL, WebSockets, MQTT; JSON Schema, सुरक्षित YAML, TOML, XML/XPath, कोलंबियाई CSV, protobuf, MessagePack, टेम्पलेट, निगरानी।
- **क्षेत्र:** इकाइयाँ, NPV/IRR वित्त, कोलंबिया की छुट्टियाँ, आवृत्तियाँ, डिग्री-दिन, Penman-Monteith ET0, जल संतुलन, NPK, संशोधक, सिंचाई, USDA मिट्टी, FAO 29 जल गुणवत्ता, BBCH फेनोलॉजी।
- **मीडिया और उपयोगिताएँ:** छवियाँ, EXIF, WAV, अपने QR और बारकोड, क्रिप्टो/TOTP, zip-slip विरोधी संपीड़न, MIME, ICS, vCard, es-CO प्रारूप।
- **सीखना और अनुकूलन:** k-means, kNN, CART, फ़ॉरेस्ट, लॉजिस्टिक, Naive Bayes, PCA/SVD, DBSCAN, क्रॉस-वैलिडेशन; Holt-Winters, सिम्प्लेक्स, हंगेरियन, TSP, Monte Carlo, Dijkstra/A*, PageRank, नैपसैक।
- **नई, पहले न सोची गई:** चेरी→निर्यात-श्रेणी कटाई, कार्य खिड़की, लॉट अनुसार क्षेत्र डायरी, Wilson अंतराल सहित रस्ट/बोरर घटना, नमूनाकरण, सीमाएँ, वर्षा पंजी, कॉफ़ी लागत और ब्रेक-ईवन बिंदु, इनपुट तुलनित्र, कटाई-पश्चात, नर्सरी, FEFO गोदाम, पांडुलिपि असंगतियाँ, क्रॉस-संदर्भ और सत्यापित Zenodo शीट।

सब जुड़ा हुआ: सामान्य शब्दों में मॉडल उपकरण (`herramienta_campo`, `herramienta_documentos`, `herramienta_texto`, `herramienta_red`, `herramienta_ml`, `herramienta_nuevas`), परिवार अनुसार स्पष्ट डिस्पैच (`campo: festivos 2026`, `citas: doi …`, `red: subred 192.168.1.0/24`) और अद्यतन कैटलॉग। wazero के साथ Wasm केवल वहाँ जहाँ परिपक्व हस्ताक्षरित इंजन के साथ प्रासंगिक हो; इस तरंग में मूल Go वस्तुतः बेहतर था और ऐसा ही घोषित किया जाता है। विवरण: [docs/version-0.30.md](docs/version-0.30.md)।

**0.29:** निर्धारक डेटा-विज्ञान फ़ॉलबैक बिना मॉडल के भी लेता है। **0.28:** स्थानीय डेटा विज्ञान (t परीक्षण, ANOVA, p सहित प्रतिगमन, श्रृंखला, IDW भू, ग्राफ़)। **0.27:** मॉडल से पहले निर्धारक "descárgalo"। **0.26:** जीवंत सूत्रों वाला असली Excel और `/api` चयनकर्ता। पूरा इतिहास [CHANGELOG.md](CHANGELOG.md) में।

## 🔓 अपनी सेंसरशिप नहीं

मालिक के स्पष्ट निर्णय से Chase वयस्कों के बीच वैध वयस्क सामग्री पर अपने फ़िल्टर नहीं लगाता। एकमात्र सीमाएँ कानूनी और परिचालन हैं: नाबालिग, गैर-सहमति और अवैध हमेशा अस्वीकृत; विनाशकारी पुष्टि माँगता है। विवरण [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md) में।

## विचार एक वाक्य में

Chase एक ही Go बाइनरी में व्यक्तिगत एजेंट है: मॉडल सोचता और बात करता है; Go वह सब जो कोड बेहतर करता है —गणना, खोज, समुच्चय, रूपांतरण, सत्यापन— स्थानीय, निर्धारक और 0 टोकन पर चलाता है और टोकन केवल तब खर्च करता है जब निर्णय या भाषा चाहिए।

## यह क्या है और क्या नहीं

यह असली हाथों वाला एजेंट है: स्मृति, नोट्स, एजेंडा, दस्तावेज़, डेटा, वेब, चैनल (Telegram, WhatsApp), डेस्कटॉप, प्लेटफ़ॉर्मों से जोड़ने के लिए API और CLI, किसी पर निर्भर न स्थानीय मॉडल और निर्धारक उपकरण। यह भेष बदला चैटबॉट नहीं है, परिणाम खोज इंजन नहीं है और न आँकड़े गढ़ता है न उद्धरण: प्रमाण न हो तो घोषित करता है।

## दर्शन

जीवन-शैली के रूप में टोकन दक्षता; पहले विनम्र हार्डवेयर (पुराना PC, Termux, USB) उच्च श्रेणी तक बढ़ते हुए; MIT खुला स्रोत और बहुभाषी दस्तावेज़ीकरण; ब्रेक सहित स्वायत्तता (भुगतान, प्रकाशन, मिटाना और हस्ताक्षर पुष्टि माँगते हैं; रहस्य कभी रेपो या चैट में नहीं); नामित प्रमाण सहित तकनीकी ईमानदारी।

## क्षमताएँ और ईमानदार गिनती

असली सत्यापनीय गिनती: `Catalog()` में **133 प्रविष्टियाँ** हैं; एक 120 उप-उपकरणों के मास्टर को डिस्पैच करती है, इसलिए स्थानीय 0 टोकन पर **252 बुलाए जा सकने वाले नाम** हैं, साथ में खोजे जा सकने वाले मॉडल उपकरण। मार्गदर्शिकाएँ: [प्रदाता](docs/proveedores.md) · [इंस्टॉलेशन](docs/instalacion.md) · [Termux विशेषज्ञ](docs/termux-experto.md) · [प्लेटफ़ॉर्म](docs/plataformas-experto.md) · [स्थिति](docs/ESTADO.md)।

## Chase को अपने प्लेटफ़ॉर्म से जोड़ें (API या CLI)

Chase के अंदर `/api` लिखें और वह पूरा कॉपी-तैयार ब्लॉक बनाता है (Display name, सार्वजनिक HTTPS Base URL, API key और अंदर बढ़ने वाला एक ही `chase` मॉडल); `/cli` अलग फ़ील्डों में तर्कों सहित कमांड बनाता है। मार्गदर्शिका: [docs/conectar-plataforma.md](docs/conectar-plataforma.md)।

## किसी पर निर्भर न स्थानीय मॉडल

Chase आपकी RAM पहचानता है, उपयुक्त स्थानीय मॉडल सुझाता है और मालिक के बंद आदेश ("descárgalo") पर मॉडल से पहले रनटाइम उसे डाउनलोड करता है। API के बिना और क्लाउड के बिना निर्धारक उपकरण 0 टोकन पर काम करते रहते हैं।

## ईमानदार स्थिति और सीमाएँ

Chase 0.44 सभी प्लेटफ़ॉर्मों के इंस्टॉलर के साथ प्रकाशित है (release में 21 फ़ाइलें) और मालिक के सर्वर पर तैनात है, गंतव्य पर सत्यापित। APK और Termux मालिक के OPPO Reno7 पर परखे गए हैं: इसने उनकी Termux कॉन्फ़िगरेशन आयात की और मॉडल के साथ प्रवेश किया। घोषित सीमाएँ: ChaseOS अभी 0.39 पर है और उसकी ISO असली हार्डवेयर पर परखी नहीं गई है; पूर्ण OCR अभी भी हस्ताक्षरित इंजन के बिना एक इंटरफ़ेस है; Linux और Telegram पर मालिक की परख अभी भी द्वार है। पूरी तस्वीर [docs/ESTADO.md](docs/ESTADO.md) में है।

## पारिस्थितिकी

[iglm/chase](https://github.com/iglm/chase) एजेंट · [iglm/chase-os](https://github.com/iglm/chase-os) USB/ISO ऑपरेटिंग सिस्टम · [lucasmateo.cloud](https://lucasmateo.cloud) लेखक का संपादकीय शोकेस।

## लाइसेंस

MIT। लेखक: **Lucas Mateo Tabares Franco**।

- Safe GemBridge pairing (0.53): `chase pair connect <url>` approves in your GemBridge, read-only by default, no copied tokens; `pause`/`revoke` cut locally. See [docs/version-0.53.en.md](docs/version-0.53.en.md).

---

<!-- m374-mapa-visual -->
## 🗺️ रिपॉज़िटरी का दृश्य मानचित्र

[![Last commit](https://img.shields.io/github/last-commit/iglm/chase?style=flat-square)](https://github.com/iglm/chase/commits) [![Repo size](https://img.shields.io/github/repo-size/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![Top language](https://img.shields.io/github/languages/top/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square)](LICENSE) [![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/iglm/chase?style=flat-square)](https://github.com/iglm/chase/releases/latest)

यह मानचित्र केवल वही सारांशित करता है जो रिपॉज़िटरी में आज सचमुच है: ट्री में 2310 फ़ाइलें, मुख्य भाषा Go और लाइसेंस MIT। ऊपर के बैज GitHub के गतिशील बैज हैं (अंतिम कमिट, आकार और भाषा), हाथ से लिखे आंकड़े नहीं; रिपॉज़िटरी बदले तो बैज अपने आप बदलता है।

### एक नज़र में आर्किटेक्चर और प्रवाह

```mermaid
flowchart LR
  U["उपयोगकर्ता"]
  R["प्राकृतिक भाषा का अनुरोध"]
  T["पहले स्थानीय उपकरण (0 टोकन)"]
  M["Markdown मस्तिष्क स्मृति"]
  AI["AI मॉडल, केवल ज़रूरत पर"]
  CH["चैनल: टर्मिनल, Android, API/CLI"]
  A["प्रमाण सहित उत्तर"]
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

| आप क्या चाहते हैं | कहाँ है | कैसे उपयोग करें / प्रवेश करें |
|---|---|---|
| `START_HERE.en.md` | [`START_HERE.en.md`](START_HERE.en.md) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| `START_HERE.md` | [`START_HERE.md`](START_HERE.md) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| चैनल: टर्मिनल, Android, API/CLI | [`android/`](android/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| संसाधन और आइकन (assets/) | [`assets/`](assets/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| सत्यापन और प्रमाण | [`benchmarks/`](benchmarks/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| चैनल: टर्मिनल, Android, API/CLI | [`bridges/`](bridges/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| स्रोत कोड | [`cmd/`](cmd/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| अलग Docker कंटेनर | [`deploy/`](deploy/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| दस्तावेज़ (docs/) | [`docs/`](docs/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| उदाहरण | [`examples/`](examples/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| `go.mod` | [`go.mod`](go.mod) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| स्रोत कोड | [`internal/`](internal/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| USB ड्राइव या ISO | [`portable-os/`](portable-os/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| USB ड्राइव या ISO | [`portable/`](portable/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| घरेलू स्क्रिप्ट (scripts/) | [`scripts/`](scripts/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| विधि और दर्ज गलतियाँ | [`strategies/`](strategies/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| टेम्पलेट और उपकरण | [`tools/`](tools/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |
| ब्राउज़र में खेल (PWA) | [`xbox/`](xbox/) | लिंक किया फ़ोल्डर या फ़ाइल खोलें और उसके README या गाइड का पालन करें। |

### वास्तविक रूप, प्लेटफ़ॉर्म और संस्करण

| रूप / प्लेटफ़ॉर्म | कहाँ है | ईमानदार टिप्पणी |
|---|---|---|
| Windows 10/11 (zip / PowerShell) | [Releases](https://github.com/iglm/chase/releases/latest) | लिंक किए releases पृष्ठ पर डाउनलोड और नोट्स देखें। |
| Android APK + Termux | [Releases](https://github.com/iglm/chase/releases/latest) | लिंक किए releases पृष्ठ पर डाउनलोड और नोट्स देखें। |
| Linux / macOS (install.sh) | [scripts/](scripts/) | इस README के ऊपर के खंडों में चरण-दर-चरण विवरण है। |
| USB portable / ChaseOS | [iglm/chase-os](https://github.com/iglm/chase-os) | इस README के ऊपर के खंडों में चरण-दर-चरण विवरण है। |
| v0.54 · v0.53 · v0.52 | [Releases](https://github.com/iglm/chase/releases) | लिंक किए releases पृष्ठ पर डाउनलोड और नोट्स देखें। |

लेखक: **Lucas Mateo Tabares Franco** · लाइसेंस MIT · रिपॉज़िटरी: [`iglm/chase`](https://github.com/iglm/chase)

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
