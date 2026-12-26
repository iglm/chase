<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### L'agent personnel léger qui travaille avec ses mains et n'utilise sa bouche que lorsque c'est nécessaire

**[⬇️ Installer](#-instalar-chase--un-solo-comando)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[Fournisseurs](docs/proveedores.md) ·
[Technologies de l'auteur](docs/tecnologias-del-autor.md) ·
[État](docs/ESTADO.md) ·
[Petite file](docs/filita.md) · [File intelligente](docs/cola-inteligente.md) · [Conception bactérienne](docs/diseno-bacteriano.md) ·
[📱 Expert Termux](docs/termux-experto.md) · [🖥️ Expert sur toutes les plateformes](docs/plataformas-experto.md) ·
[🎬 Vidéos tutoriels](docs/videos-tutoriales.md)

**Auteur : Lucas Mateo Tabares Franco · Licence MIT · Go · Un seul binaire**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Vitrine](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, le vrai Shih Tzu de Lucas Mateo Tabares Franco](docs/assets/hero-chase.webp)

*Chase porte le nom du Shih Tzu de Lucas : petit, fidèle et
toujours attentif. Il n'aboie pas pour tout. D'abord il regarde, calcule,
cherche dans sa mémoire… et seulement si nécessaire, il parle au modèle.*

</div>

<div align="center">

> **Nouveau en 0.70 — dix fronts Go pur à 0 jeton et modules câblés :** auto-amélioration renforcée, RAG persistant, `fuzzy-match`, `simhash-dup`, `extraer-claves`, `json-patch`, `grafico-svg` avec dispersion, `walkforward-paper`, `cola-mmc` et `html-a-md`, sur les 115 modules atteignables avec allowlist sûre de la 0.69. Compte réel : **156 entrées / 275 noms invocables** en local. Installateurs publiés : v0.69 (21 fichiers) et ISO ChaseOS v0.69-debian ; la v0.70 se clôture au même standard. Détail en fin de ce README et dans [docs/version-0.70.en.md](docs/version-0.70.en.md).

## ⬇️ Installer Chase — une seule commande

**Copier, coller, Entrée. Pas d'URL compliquées, rien à compiler.**
À la fin, la configuration guidée s'ouvre toute seule ; ensuite, juste `chase`.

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

### 🤖 Android — APK direct

**Android : [⬇️ Télécharger Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** — APK signé avec la clé stable de Chase ; ouvrez-le sur votre téléphone et autorisez l'installation depuis le navigateur si Android le demande.
· Toutes les plateformes et versions :
[Releases](https://github.com/iglm/chase/releases)

### 📦 Téléchargement direct des installateurs (sans commandes)

| Votre appareil | Télécharger | Ce que vous faites |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-windows-amd64.zip)** | Décompressez et exécutez `chase.exe setup` ; puis `chase.exe` |
| 🤖 Android (téléphone) | **[⬇️ Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** | Téléchargez, ouvrez le fichier et installez par-dessus le précédent : vos données et votre configuration sont conservées |
| 💾 USB portable | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-usb-portable.zip)** | Décompressez sur l'USB, ouvrez le lanceur Telegram/Desktop ; guide : [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB mini système d'exploitation | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chaseusb.apkovl.tar.gz)** | Démarrez un PC x86_64 depuis l'USB avec Alpine minimal et Chase en console ; guide : [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/serveur | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.deb)** | Décompressez (ou `sudo apt install ./chase-linux-amd64.deb`) et `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-arm64.tar.gz)** | Décompressez et `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-amd64.tar.gz)** | Décompressez et `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-termux-android-arm64.tar.gz)** | Ou une commande courte dans Termux : `curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh \| sh`, votre premier succès est l'audit en lecture seule `chase plataforma` (alias `chase termux`, depuis 0.01) puis `chase setup` ; guide : [docs/termux-experto.md](docs/termux-experto.md) · [toutes les plateformes](docs/plataformas-experto.md) |
| 📱 iPhone (PWA) | Sans boutique : Safari → Partager → Ajouter à l'écran d'accueil | Guide : [docs/pwa-iphone.md](docs/pwa-iphone.md) |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.deb)** | Décompressez ou installez le `.deb` et `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-386.tar.gz)** | Vieux appareils et petites cartes |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-s390x.tar.gz)** | Serveurs et architectures spéciales |
| 🔐 Vérifier le téléchargement | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/download/v0.70/SHA256SUMS.txt)** | Comparez le SHA-256 de votre fichier |
| 🗂️ Toutes les versions | **[Releases](https://github.com/iglm/chase/releases)** | Historique complet des installateurs |

> Vous avez déjà Chase installé : ne téléchargez rien, écrivez **`/update`**
> dans le chat et il monte tout seul à la dernière version stable.

<div align="center">

À la fin, sur tout système :

La configuration guidée s'ouvre toute seule à l'installation : écran court
avec MODÈLE LOCAL RECOMMANDÉ PAR CHASE, 7API préconfiguré,
OpenRouter et Custom → **`chase`** ouvre le chat · **`chase desktop`** celui de
bureau. Telegram est optionnel, jamais requis. Avant le gros téléchargement du modèle local, la configuration guidée propose les modèles auxiliaires selon votre RAM.
Une fois installé, il se met à jour tout seul avec **`/update`**.

Détail par plateforme : [docs/instalacion.md](docs/instalacion.md) · Sur Linux l'installateur crée le raccourci **Chase** dans votre menu d'applications et avertit si `~/.local/bin` manque dans votre PATH ; désinstaller : `sh ~/.local/share/chase/uninstall.sh` (conserve votre configuration et votre cerveau).

🎬 **Vous préférez le voir en vidéo ?** Parcours tutoriel interactif de 30 vidéos, dans l'ordre d'apprentissage et avec pratique après chacune : [Chase depuis zéro — playlist de vidéos tutoriels](docs/videos-tutoriales.md)

</div>

## 📊 Chase v0.70 et ChaseOS v0.69-debian : versions, plateformes et installateurs réels

Data verified against the real releases on 2026-12-23: [Chase v0.70](https://github.com/iglm/chase/releases/tag/v0.70) (2026-12-23, 21 files) is the standalone agent; [ChaseOS v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) (2026-12-22, 5 files) is the bootable operating system and ships Chase v0.69 preloaded. They are different versions and are not mixed. Every link is direct and versioned, with each file's real size in bytes.

### Current versions compared

| Piece | Version and date | What it is | Where |
|---|---|---|---|
| **Chase** | v0.70 · 2026-12-26 | The lightweight personal agent (single Go binary) for your everyday system | [iglm/chase](https://github.com/iglm/chase) · [release v0.70](https://github.com/iglm/chase/releases/tag/v0.70) |
| **ChaseOS** | v0.69-debian · 2026-12-25 | Bootable Debian operating system with Chase v0.69 preloaded | [iglm/chase-os](https://github.com/iglm/chase-os) · [release v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) |
| **Vitrina / Showcase** | 2026-12-26 | chase.lucasmateo.cloud | [chase.lucasmateo.cloud](https://chase.lucasmateo.cloud/) · [site/](https://github.com/iglm/chase-os/tree/main/site) |

### Every Chase v0.70 installer (21 files, real sizes)

| Plateforme | Fichier (téléchargement direct) | Taille réelle |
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

### Que voulez-vous ? Où est-ce ? Comment faire ?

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

## 🧪 Benchmark adversarial : 1 000/1 000

Le 2026-12-17 Chase a passé une vraie batterie adversariale contre le binaire compilé : **1 000/1 000 cas en modèle payant et 1 000/1 000 en modèle local** (Qwen2.5-1.5B avec llama.cpp, sans Ollama), 10 catégories × 100, holdout caché 100/100 sur les deux moteurs et 30/30 tâches lourdes. Là où Go calcule, cherche ou agrège, le local égale le payant. État honnête : Linux + Telegram testés par batterie ; ChaseOS validé en machine virtuelle, matériel réel en attente.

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

## 🚀 Nouveautés 0.44 — les délais annulent vraiment et aucun effet incertain n'est répété à l'aveugle

Durcissement interne en langage simple : quand le délai d'une mission expire, Chase annule maintenant vraiment le travail (avant, il cessait seulement d'attendre et l'orphelin continuait de dépenser), l'essaim de sous-agents a un délai global et ne se bloque pas, et les canaux encaissent les rafales sans accumuler de travail sans limite. De plus, chaque effet vers l'extérieur —un SMS, un appel, un message Telegram ou WhatsApp, un ordre— est consigné dans un registre durable avant de partir : si le réseau tombe sans confirmation, Chase ne le répète pas à l'aveugle ; il le laisse en quarantaine visible pour que le propriétaire le résolve avec une phrase exacte (`chase efectos`), et là où il y a une sonde (Binance), il vérifie seul. Honnête : l'annulation est coopérative, sans sonde l'ambigu attend ta phrase, et cette version n'est pas encore validée sur du matériel réel (Reno7 sans signal, Xbox, Linux+Telegram) ; ChaseOS reste en 0.39. Détails : [docs/version-0.44.md](docs/version-0.44.md) · [docs/efectos-inciertos.md](docs/efectos-inciertos.md).

## 🚀 Nouveautés 0.40–0.43 — l'APK et Termux, testés sur un vrai téléphone

Testé par le propriétaire sur son OPPO Reno7 (2026-12-21) : l'APK détecte Termux tout seul, importe la configuration que vous aviez déjà dans Termux (n'importe quel fournisseur du catalogue, chiffrée dans le Keystore, sans écraser votre propre configuration) et fonctionne avec ou sans Termux. Accorder l'autorisation de commandes de Termux déclenche l'import et le redémarrage ; le bouton « Importer la configuration de Termux » indique ce qui a été importé ou quel maillon manquait, sans afficher de secrets. `/update` dans Termux installe dans le bon chemin accessible en écriture, « améliore mon téléphone » diagnostique le téléphone avec zéro token, et l'APK intègre un bouton pour rechercher et appliquer les mises à jour en vérifiant le SHA-256. Détails : [docs/version-0.43.md](docs/version-0.43.md) · [docs/apk-termux.md](docs/apk-termux.md).

## 🚀 Nouveautés 0.34 — /status et /restart réels, jeu complet de commandes

Registre central unique de 23 commandes générant l'aide, le menu Telegram, la liste WhatsApp et les modèles du bureau. `/restart` redémarre vraiment et prévient au retour ; `/status` montre une santé prouvée ; `/doctor` diagnostique avec des sondes réelles. Détail : [docs/comandos.en.md](docs/comandos.en.md).

## 🚀 Nouveautés 0.30 — vagues 2, 3 et 4 : 117 nouvelles capacités

Récolte de paquets Python vers Go natif, sans porter des paquets entiers ni mettre un interpréteur Python : **117 capacités** (102 évaluées + 15 nouvelles du terrain et de l'éditorial) en 12 modules internes, bibliothèque standard uniquement, sans cgo ni nouvelles dépendances, chacune avec parité prouvée contre Python comme oracle.

- **Documents :** PDF extraire/fusionner/diviser/générer, Excel xlsx, Word docx, PowerPoint pptx, analyse OCR.
- **Texte et web :** Markdown→HTML, frontmatter, article propre, RSS/Atom, détection de langue, TF-IDF, TextRank, entités, lisibilité Fernández-Huerta, DOI/ISBN/ORCID/BibTeX.
- **Réseau et formats :** HTTP avec réessais, sitemaps, robots, DNS, sous-réseaux IP, RDAP, REST, GraphQL, WebSockets, MQTT ; JSON Schema, YAML sûr, TOML, XML/XPath, CSV colombien, protobuf, MessagePack, gabarits, surveillance.
- **Terrain :** unités, finances VAN/TRI, jours fériés de Colombie, récurrences, degrés-jours, ET0 Penman-Monteith, bilan hydrique, NPK, amendements, irrigation, sol USDA, qualité de l'eau FAO 29, phénologie BBCH.
- **Média et utilitaires :** images, EXIF, WAV, QR et codes-barres maison, crypto/TOTP, compression anti zip-slip, MIME, ICS, vCard, format es-CO.
- **Apprentissage et optimisation :** k-moyennes, kNN, CART, forêt, logistique, Naive Bayes, PCA/SVD, DBSCAN, validation croisée ; Holt-Winters, simplexe, hongrois, TSP, Monte Carlo, Dijkstra/A*, PageRank, sac à dos.
- **Nouvelles, non envisagées :** récolte cerise→export, fenêtre de travaux, journal de terrain par lot, incidence rouille/scolyte avec intervalles de Wilson, échantillonnage, limites, registre de pluies, coûts et seuil de rentabilité caféier, comparateur d'intrants, post-récolte, pépinière, magasin FEFO, incohérences de manuscrit, références croisées et fiche Zenodo validée.

Tout est câblé : outils du modèle en mots ordinaires (`herramienta_campo`, `herramienta_documentos`, `herramienta_texto`, `herramienta_red`, `herramienta_ml`, `herramienta_nuevas`), répartition explicite par famille (`campo: festivos 2026`, `citas: doi …`, `red: subred 192.168.1.0/24`) et catalogue mis à jour. Wasm avec wazero seulement là où c'est pertinent avec un moteur mûr signé ; dans cette vague Go natif était objectivement meilleur et c'est déclaré ainsi. Détail : [docs/version-0.30.md](docs/version-0.30.md).

**0.29 :** le secours déterministe de science des données revendique aussi sans modèle. **0.28 :** science des données locale (test t, ANOVA, régression avec p, séries, géo IDW, graphiques). **0.27 :** « descárgalo » déterministe avant le modèle. **0.26 :** vrai Excel avec formules vivantes et sélecteur `/api`. Histoire complète dans [CHANGELOG.md](CHANGELOG.md).

## 🔓 Sans censure propre

Chase ne met pas de filtres propres sur le contenu adulte légal entre adultes, par décision expresse de son propriétaire. Les seules limites sont légales et opérationnelles : mineurs, non consenti et illégal sont toujours rejetés ; le destructif demande confirmation. Détail dans [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

## L'idée en une phrase

Chase est un agent personnel dans un seul binaire Go : le modèle pense et converse ; Go exécute en local, de façon déterministe et à 0 tokens tout ce que le code fait mieux —calculer, chercher, agréger, convertir, valider— et ne dépense des tokens que lorsqu'il faut du jugement ou du langage.

## Ce qu'il est et ce qu'il n'est pas

C'est un agent avec de vraies mains : mémoire, notes, agenda, documents, données, web, canaux (Telegram, WhatsApp), bureau, API et CLI pour le connecter aux plateformes, modèle local sans dépendre de personne et outils déterministes. Ce n'est pas un chatbot déguisé, ce n'est pas un moteur de résultats et il n'invente ni chiffres ni citations : s'il n'a pas de preuve, il le déclare.

## Philosophie

Efficacité des tokens comme mode de vie ; matériel humble d'abord (vieux PC, Termux, USB) en montant vers le haut de gamme ; code ouvert MIT et documentation multilingue ; autonomie avec freins (paiements, publication, suppressions et signatures demandent confirmation ; secrets jamais dans les dépôts ni le chat) ; honnêteté technique avec preuve nommée.

## Capacités et comptage honnête

Comptage réel et vérifiable : `Catalog()` contient **133 entrées** ; une répartit le maître de 120 sous-outils, de sorte qu'il y a **252 noms invocables** locaux à 0 tokens, plus les outils du modèle découvrables. Guides : [fournisseurs](docs/proveedores.md) · [installation](docs/instalacion.md) · [expert Termux](docs/termux-experto.md) · [plateformes](docs/plataformas-experto.md) · [état](docs/ESTADO.md).

## Connecter Chase à votre plateforme (API ou CLI)

Dans Chase écrivez `/api` et il génère le bloc complet prêt à copier (Display name, Base URL publique HTTPS, API key et un seul modèle `chase` qui monte en échelle à l'intérieur) ; `/cli` génère la commande avec ses arguments en champs séparés. Guide : [docs/conectar-plataforma.md](docs/conectar-plataforma.md).

## Modèle local sans dépendre de personne

Chase détecte votre RAM, recommande le modèle local adapté et le télécharge sur l'ordre fermé du propriétaire (« descárgalo ») exécuté par le runtime avant le modèle. Sans API et sans nuage, les outils déterministes continuent de travailler à 0 tokens.

## État et limites honnêtes

Chase 0.44 publié avec des installateurs pour toutes les plateformes (21 fichiers dans la release) et déployé sur le serveur du propriétaire, vérifié à destination. L'APK et Termux ont été testés sur l'OPPO Reno7 du propriétaire : il a importé sa configuration Termux et démarré avec un modèle. Limites déclarées : ChaseOS reste en 0.39 et son ISO n'a pas été testée sur du matériel réel ; l'OCR complet reste une interface sans moteur signé ; le test du propriétaire sous Linux et Telegram reste le critère de passage. Vue complète dans [docs/ESTADO.md](docs/ESTADO.md).

## Écosystème

[iglm/chase](https://github.com/iglm/chase) l'agent · [iglm/chase-os](https://github.com/iglm/chase-os) le système d'exploitation USB/ISO · [lucasmateo.cloud](https://lucasmateo.cloud) la vitrine éditoriale de l'auteur.

## Licence

MIT. Auteur : **Lucas Mateo Tabares Franco**.

- Safe GemBridge pairing (0.53): `chase pair connect <url>` approves in your GemBridge, read-only by default, no copied tokens; `pause`/`revoke` cut locally. See [docs/version-0.53.en.md](docs/version-0.53.en.md).

---

<!-- m374-mapa-visual -->
## 🗺️ Carte visuelle du dépôt

[![Last commit](https://img.shields.io/github/last-commit/iglm/chase?style=flat-square)](https://github.com/iglm/chase/commits) [![Repo size](https://img.shields.io/github/repo-size/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![Top language](https://img.shields.io/github/languages/top/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square)](LICENSE) [![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/iglm/chase?style=flat-square)](https://github.com/iglm/chase/releases/latest)

Cette carte résume seulement ce que le dépôt contient vraiment aujourd'hui : 2310 fichiers dans l'arbre, langage principal Go et licence MIT. Les badges ci-dessus sont dynamiques (dernier commit, taille et langage), pas des chiffres écrits à la main ; si le dépôt change, le badge change tout seul.

### Architecture et flux, en un coup d'œil

```mermaid
flowchart LR
  U["Utilisateur"]
  R["Demande en langage naturel"]
  T["Outils locaux d'abord (0 jeton)"]
  M["Mémoire cerveau en Markdown"]
  AI["Modèle d'IA, seulement si besoin"]
  CH["Canaux : terminal, Android, API/CLI"]
  A["Réponse avec preuves"]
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

| Ce que vous cherchez | Où c'est | Comment l'utiliser / y entrer |
|---|---|---|
| `START_HERE.en.md` | [`START_HERE.en.md`](START_HERE.en.md) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| `START_HERE.md` | [`START_HERE.md`](START_HERE.md) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Canaux : terminal, Android, API/CLI | [`android/`](android/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Ressources et icônes (assets/) | [`assets/`](assets/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Vérification et preuves | [`benchmarks/`](benchmarks/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Canaux : terminal, Android, API/CLI | [`bridges/`](bridges/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Code source | [`cmd/`](cmd/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Conteneur Docker isolé | [`deploy/`](deploy/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Documentation (docs/) | [`docs/`](docs/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Exemples | [`examples/`](examples/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| `go.mod` | [`go.mod`](go.mod) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Code source | [`internal/`](internal/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Clé USB ou ISO gravée | [`portable-os/`](portable-os/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Clé USB ou ISO gravée | [`portable/`](portable/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Scripts maison (scripts/) | [`scripts/`](scripts/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Méthode et erreurs documentées | [`strategies/`](strategies/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Modèles et outils | [`tools/`](tools/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |
| Jeu dans le navigateur (PWA) | [`xbox/`](xbox/) | Ouvrez le dossier ou fichier lié et suivez son README ou guide. |

### Formes, plateformes et versions réelles

| Forme / plateforme | Où c'est | Note honnête |
|---|---|---|
| Windows 10/11 (zip / PowerShell) | [Releases](https://github.com/iglm/chase/releases/latest) | Téléchargement et notes sur la page des releases liée. |
| Android APK + Termux | [Releases](https://github.com/iglm/chase/releases/latest) | Téléchargement et notes sur la page des releases liée. |
| Linux / macOS (install.sh) | [scripts/](scripts/) | Détail pas à pas dans les sections ci-dessus de ce README. |
| USB portable / ChaseOS | [iglm/chase-os](https://github.com/iglm/chase-os) | Détail pas à pas dans les sections ci-dessus de ce README. |
| v0.54 · v0.53 · v0.52 | [Releases](https://github.com/iglm/chase/releases) | Téléchargement et notes sur la page des releases liée. |

Auteur : **Lucas Mateo Tabares Franco** · Licence MIT · Dépôt : [`iglm/chase`](https://github.com/iglm/chase)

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
