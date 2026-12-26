<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### O agente pessoal leve que trabalha com as mãos e só usa a boca quando é preciso

**[⬇️ Instalar](#-instalar-chase--un-solo-comando)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[Provedores](docs/proveedores.md) ·
[Tecnologias do autor](docs/tecnologias-del-autor.md) ·
[Estado](docs/ESTADO.md) ·
[Filinha](docs/filita.md) · [Fila inteligente](docs/cola-inteligente.md) · [Desenho bacteriano](docs/diseno-bacteriano.md) ·
[📱 Termux especialista](docs/termux-experto.md) · [🖥️ Especialista em todas as plataformas](docs/plataformas-experto.md) ·
[🎬 Vídeos tutoriais](docs/videos-tutoriales.md)

**Autor: Lucas Mateo Tabares Franco · Licença MIT · Go · Um único binário**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Vitrine](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, o Shih Tzu verdadeiro de Lucas Mateo Tabares Franco](docs/assets/hero-chase.webp)

*Chase leva o nome do Shih Tzu de Lucas: pequeno, fiel e
sempre atento. Não late por tudo. Primeiro olha, calcula,
busca na memória… e só se for preciso fala com o modelo.*

</div>

<div align="center">

> **Novidade 0.70 — dez frentes Go puro a 0 tokens e módulos conectados:** automelhoria reforçada, RAG persistente, `fuzzy-match`, `simhash-dup`, `extraer-claves`, `json-patch`, `grafico-svg` com dispersão, `walkforward-paper`, `cola-mmc` e `html-a-md`, sobre os 115 módulos alcançáveis com allowlist segura da 0.69. Contagem real: **156 entradas / 275 nomes invocáveis** locais. Instaladores publicados: v0.69 (21 arquivos) e ISO ChaseOS v0.69-debian; a v0.70 está em fechamento no mesmo padrão. Detalhe no fim deste README e em [docs/version-0.70.en.md](docs/version-0.70.en.md).

## ⬇️ Instalar o Chase — um único comando

**Copiar, colar, Enter. Sem URLs complicadas, sem compilar nada.**
Ao terminar, a configuração guiada abre sozinha; depois, só `chase`.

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

### 🤖 Android — APK direto

**Android: [⬇️ Baixar Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** — APK assinado com a chave estável do Chase; abra-o no telefone e permita instalar a partir do navegador se o Android pedir.
· Todas as plataformas e versões:
[Releases](https://github.com/iglm/chase/releases)

### 📦 Download direto de instaladores (sem comandos)

| Seu equipamento | Baixar | O que você faz |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-windows-amd64.zip)** | Descompacte e execute `chase.exe setup`; depois `chase.exe` |
| 🤖 Android (telefone) | **[⬇️ Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** | Baixe, abra o arquivo e instale por cima do anterior: seus dados e sua configuração são mantidos |
| 💾 USB portátil | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-usb-portable.zip)** | Descompacte no USB, abra o lançador Telegram/Desktop; guia: [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB mini sistema operacional | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chaseusb.apkovl.tar.gz)** | Inicie um PC x86_64 a partir do USB com Alpine mínimo e Chase no console; guia: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/servidor | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.deb)** | Descompacte (ou `sudo apt install ./chase-linux-amd64.deb`) e `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-arm64.tar.gz)** | Descompacte e `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-amd64.tar.gz)** | Descompacte e `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-termux-android-arm64.tar.gz)** | Ou um comando curto no Termux: `curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh \| sh`, seu primeiro sucesso é a auditoria somente leitura `chase plataforma` (alias `chase termux`, desde 0.01) e depois `chase setup`; guia: [docs/termux-experto.md](docs/termux-experto.md) · [todas as plataformas](docs/plataformas-experto.md) |
| 📱 iPhone (PWA) | Sem loja: Safari → Compartilhar → Adicionar à Tela de Início | Guia: [docs/pwa-iphone.md](docs/pwa-iphone.md) |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.deb)** | Descompacte ou instale o `.deb` e `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-386.tar.gz)** | Equipamentos antigos e placas pequenas |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-s390x.tar.gz)** | Servidores e arquiteturas especiais |
| 🔐 Verificar download | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/download/v0.70/SHA256SUMS.txt)** | Compare o SHA-256 do seu arquivo |
| 🗂️ Todas as versões | **[Releases](https://github.com/iglm/chase/releases)** | Histórico completo de instaladores |

> Já tem o Chase instalado: não baixe nada, escreva **`/update`**
> dentro do chat e ele sobe sozinho para a última versão estável.

<div align="center">

Ao terminar, em qualquer sistema:

A configuração guiada abre sozinha ao instalar: tela curta
com MODELO LOCAL RECOMENDADO PELO CHASE, 7API pré-configurado,
OpenRouter e Custom → **`chase`** abre o chat · **`chase desktop`** o de
desktop. Telegram é opcional, nunca requisito. Antes do download grande do modelo local, a configuração guiada oferece os modelos auxiliares conforme sua RAM.
Já instalado, atualiza-se sozinho com **`/update`**.

Detalhe por plataforma: [docs/instalacion.md](docs/instalacion.md) · No Linux o instalador cria o atalho **Chase** no menu de aplicativos e avisa se faltar `~/.local/bin` no PATH; desinstalar: `sh ~/.local/share/chase/uninstall.sh` (conserva sua configuração e cérebro).

🎬 **Prefere ver em vídeo?** Rota tutorial interativa de 30 vídeos, em ordem de aprendizagem e com prática depois de cada um: [Chase do zero — playlist de vídeos tutoriais](docs/videos-tutoriales.md)

</div>

## 📊 Chase v0.70 e ChaseOS v0.69-debian: versões, plataformas e instaladores reais

Data verified against the real releases on 2026-12-23: [Chase v0.70](https://github.com/iglm/chase/releases/tag/v0.70) (2026-12-23, 21 files) is the standalone agent; [ChaseOS v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) (2026-12-22, 5 files) is the bootable operating system and ships Chase v0.69 preloaded. They are different versions and are not mixed. Every link is direct and versioned, with each file's real size in bytes.

### Current versions compared

| Piece | Version and date | What it is | Where |
|---|---|---|---|
| **Chase** | v0.70 · 2026-12-26 | The lightweight personal agent (single Go binary) for your everyday system | [iglm/chase](https://github.com/iglm/chase) · [release v0.70](https://github.com/iglm/chase/releases/tag/v0.70) |
| **ChaseOS** | v0.69-debian · 2026-12-25 | Bootable Debian operating system with Chase v0.69 preloaded | [iglm/chase-os](https://github.com/iglm/chase-os) · [release v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) |
| **Vitrina / Showcase** | 2026-12-26 | chase.lucasmateo.cloud | [chase.lucasmateo.cloud](https://chase.lucasmateo.cloud/) · [site/](https://github.com/iglm/chase-os/tree/main/site) |

### Every Chase v0.70 installer (21 files, real sizes)

| Plataforma | Arquivo (download direto) | Tamanho real |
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

### O que você quer? Onde está? Como se usa?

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

## 🧪 Benchmark adversarial: 1.000/1.000

Em 2026-12-17 o Chase passou uma bateria adversarial real contra o binário compilado: **1.000/1.000 casos em modelo pago e 1.000/1.000 em modelo local** (Qwen2.5-1.5B com llama.cpp, sem Ollama), 10 categorias × 100, holdout oculto 100/100 nos dois motores e 30/30 tarefas pesadas. Onde Go calcula, busca ou agrega, o local iguala o pago. Estado honesto: Linux + Telegram testados por bateria; ChaseOS validado em máquina virtual, pendente hardware real.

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

## 🚀 Novidades 0.44 — os prazos cancelam de verdade e nenhum efeito incerto se repete às cegas

Fortalecimento interno em linguagem simples: quando o prazo de uma missão vence, o Chase agora cancela o trabalho de verdade (antes só parava de esperar e o órfão continuava gastando), o enxame de subagentes tem prazo global e não trava, e os canais aguentam rajadas sem acumular trabalho sem limite. Além disso, cada efeito para fora —um SMS, uma chamada, uma mensagem de Telegram ou WhatsApp, uma ordem— é registrado num registro durável antes de sair: se a rede cair sem confirmação, o Chase não o repete às cegas; deixa-o em quarentena visível para o dono resolver com uma frase exata (`chase efectos`), e onde há sonda (Binance) verifica sozinho. Honesto: o cancelamento é cooperativo, sem sonda o ambíguo espera a tua frase, e esta versão ainda não foi validada em hardware real (Reno7 sem sinal, Xbox, Linux+Telegram); o ChaseOS continua em 0.39. Detalhe: [docs/version-0.44.md](docs/version-0.44.md) · [docs/efectos-inciertos.md](docs/efectos-inciertos.md).

## 🚀 Novidades 0.40–0.43 — o APK e o Termux, testados em celular real

Testado pelo dono no seu OPPO Reno7 (2026-12-21): o APK encontra o Termux sozinho, importa a configuração que você já tinha no Termux (qualquer provedor do catálogo, criptografada no Keystore, sem sobrescrever sua configuração própria) e funciona com e sem o Termux. Conceder a permissão de comandos do Termux importa e reinicia; o botão «Importar configuração do Termux» declara o que importou ou qual elo faltou, sem mostrar segredos. O `/update` no Termux instala no caminho gravável correto, «melhore meu celular» diagnostica o telefone com zero tokens, e o APK traz um botão para buscar e aplicar atualizações verificando o SHA-256. Detalhes: [docs/version-0.43.md](docs/version-0.43.md) · [docs/apk-termux.md](docs/apk-termux.md).

## 🚀 Novidades 0.34 — /status e /restart reais, conjunto completo de comandos

Registro central único de 25 comandos que gera ajuda, menu do Telegram, lista do WhatsApp e modelos do desktop. `/restart` reinicia de verdade e avisa ao voltar no mesmo chat; `/status` mostra saúde provada; `/doctor` diagnostica com sondas reais. Detalhe: [docs/comandos.en.md](docs/comandos.en.md).

## 🚀 Novidades 0.30 — ondas 2, 3 e 4: 117 capacidades novas

Colheita de pacotes Python para Go nativo, sem portar pacotes inteiros nem meter um interpretador Python: **117 capacidades** (102 avaliadas + 15 novas de campo e editorial) em 12 módulos internos, só biblioteca padrão, sem cgo nem dependências novas, cada uma com paridade provada contra Python como oráculo.

- **Documentos:** PDF extrair/unir/dividir/gerar, Excel xlsx, Word docx, PowerPoint pptx, parse de OCR.
- **Texto e web:** Markdown→HTML, frontmatter, artigo limpo, RSS/Atom, detecção de idioma, TF-IDF, TextRank, entidades, legibilidade Fernández-Huerta, DOI/ISBN/ORCID/BibTeX.
- **Rede e formatos:** HTTP com repetições, sitemaps, robots, DNS, sub-redes IP, RDAP, REST, GraphQL, WebSockets, MQTT; JSON Schema, YAML seguro, TOML, XML/XPath, CSV colombiano, protobuf, MessagePack, modelos, monitoramento.
- **Campo:** unidades, finanças VPL/TIR, feriados da Colômbia, recorrências, graus-dia, ET0 Penman-Monteith, balanço hídrico, NPK, correções, irrigação, solo USDA, qualidade de água FAO 29, fenologia BBCH.
- **Mídia e utilidades:** imagens, EXIF, WAV, QR e códigos de barras próprios, cripto/TOTP, compressão anti zip-slip, MIME, ICS, vCard, formato es-CO.
- **Aprendizagem e otimização:** k-médias, kNN, CART, floresta, logística, Naive Bayes, PCA/SVD, DBSCAN, validação cruzada; Holt-Winters, simplex, húngaro, TSP, Monte Carlo, Dijkstra/A*, PageRank, mochila.
- **Novas, não contempladas:** colheita cereja→exportação, janela de tarefas, diário de campo por lote, incidência de ferrugem/broca com intervalos de Wilson, amostragem, limites, registro de chuvas, custos e ponto de equilíbrio cafeeiro, comparador de insumos, pós-colheita, viveiro, armazém FEFO, inconsistências de manuscrito, referências cruzadas e ficha Zenodo validada.

Tudo conectado: ferramentas do modelo em palavras comuns (`herramienta_campo`, `herramienta_documentos`, `herramienta_texto`, `herramienta_red`, `herramienta_ml`, `herramienta_nuevas`), despacho explícito por família (`campo: festivos 2026`, `citas: doi …`, `red: subred 192.168.1.0/24`) e catálogo atualizado. Wasm com wazero só onde for pertinente com motor maduro assinado; nesta onda Go nativo foi objetivamente melhor e assim se declara. Detalhe: [docs/version-0.30.md](docs/version-0.30.md).

**0.29:** o respaldo determinístico de ciência de dados também reivindica sem modelo. **0.28:** ciência de dados local (teste t, ANOVA, regressão com p, séries, geo IDW, gráficos). **0.27:** «descárgalo» determinístico antes do modelo. **0.26:** Excel real com fórmulas vivas e `/api` seletor. História completa em [CHANGELOG.md](CHANGELOG.md).

## 🔓 Sem censura própria

O Chase não põe filtros próprios sobre conteúdo adulto legal entre adultos, por decisão expressa do dono. Os únicos limites são legais e operacionais: menores, não consentido e ilegal são sempre rejeitados; o destrutivo pede confirmação. Detalhe em [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

## A ideia em uma frase

Chase é um agente pessoal em um único binário Go: o modelo pensa e conversa; Go executa local, determinístico e a 0 tokens tudo o que o código faz melhor —calcular, buscar, agregar, converter, validar— e só gasta tokens quando é preciso julgamento ou linguagem.

## O que é e o que não é

É um agente com mãos reais: memória, notas, agenda, documentos, dados, web, canais (Telegram, WhatsApp), desktop, API e CLI para conectá-lo a plataformas, modelo local sem depender de ninguém e ferramentas determinísticas. Não é um chatbot disfarçado, não é um buscador de resultados e não inventa números nem citações: se não tem evidência, declara.

## Filosofia

Eficiência de tokens como modo de vida; hardware humilde primeiro (PC antigo, Termux, USB) escalando até gama alta; código aberto MIT e documentação multilíngue; autonomia com freios (pagamentos, publicação, exclusões e assinaturas pedem confirmação; segredos nunca em repos nem em chat); honestidade técnica com prova nomeada.

## Capacidades e contagem honesta

Contagem real e verificável: `Catalog()` traz **133 entradas**; uma despacha o mestre de 120 subferramentas, de modo que há **252 nomes invocáveis** locais a 0 tokens, mais as ferramentas do modelo descobríveis. Guias: [provedores](docs/proveedores.md) · [instalação](docs/instalacion.md) · [Termux especialista](docs/termux-experto.md) · [plataformas](docs/plataformas-experto.md) · [estado](docs/ESTADO.md).

## Conectar o Chase à sua plataforma (API ou CLI)

Dentro do Chase escreva `/api` e ele gera o bloco completo pronto para copiar (Display name, Base URL pública HTTPS, API key e um único modelo `chase` que escala por dentro); `/cli` gera o comando com seus argumentos em campos separados. Guia: [docs/conectar-plataforma.md](docs/conectar-plataforma.md).

## Modelo local sem depender de ninguém

O Chase detecta sua RAM, recomenda o modelo local adequado e o baixa com a ordem fechada do dono («descárgalo») executada pelo runtime antes do modelo. Sem API e sem nuvem, as ferramentas determinísticas continuam trabalhando a 0 tokens.

## Estado e limites honestos

Chase 0.47 publicado com instaladores para todas as plataformas (21 arquivos na release) e implantado no servidor do dono, verificado no destino. O APK e o Termux foram testados no OPPO Reno7 do dono: importou sua configuração do Termux e entrou com modelo. Limites declarados: o ChaseOS continua em 0.39 e sua ISO não foi testada em hardware real; o OCR completo continua sendo uma interface sem motor assinado; o teste do dono no Linux e no Telegram continua sendo a porta de aprovação. Foto completa em [docs/ESTADO.md](docs/ESTADO.md).

## Ecossistema

[iglm/chase](https://github.com/iglm/chase) o agente · [iglm/chase-os](https://github.com/iglm/chase-os) o sistema operacional USB/ISO · [lucasmateo.cloud](https://lucasmateo.cloud) a vitrine editorial do autor.

## Licença

MIT. Autor: **Lucas Mateo Tabares Franco**.

- Safe GemBridge pairing (0.53): `chase pair connect <url>` approves in your GemBridge, read-only by default, no copied tokens; `pause`/`revoke` cut locally. See [docs/version-0.53.en.md](docs/version-0.53.en.md).

---

<!-- m374-mapa-visual -->
## 🗺️ Mapa visual do repositório

[![Last commit](https://img.shields.io/github/last-commit/iglm/chase?style=flat-square)](https://github.com/iglm/chase/commits) [![Repo size](https://img.shields.io/github/repo-size/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![Top language](https://img.shields.io/github/languages/top/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square)](LICENSE) [![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/iglm/chase?style=flat-square)](https://github.com/iglm/chase/releases/latest)

Este mapa resume só o que o repositório contém de verdade hoje: 2310 arquivos na árvore, linguagem principal Go e licença MIT. Os selos acima são dinâmicos do GitHub (último commit, tamanho e linguagem), não números escritos à mão; se o repo mudar, o selo muda sozinho.

### Arquitetura e fluxo, num relance

```mermaid
flowchart LR
  U["Usuário"]
  R["Pedido em linguagem natural"]
  T["Ferramentas locais primeiro (0 tokens)"]
  M["Memória cérebro em Markdown"]
  AI["Modelo de IA, só quando preciso"]
  CH["Canais: terminal, Android, API/CLI"]
  A["Resposta com evidência"]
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

| O que você quer | Onde está | Como usar / entrar |
|---|---|---|
| `START_HERE.en.md` | [`START_HERE.en.md`](START_HERE.en.md) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| `START_HERE.md` | [`START_HERE.md`](START_HERE.md) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Canais: terminal, Android, API/CLI | [`android/`](android/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Recursos e ícones (assets/) | [`assets/`](assets/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Verificação e evidência | [`benchmarks/`](benchmarks/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Canais: terminal, Android, API/CLI | [`bridges/`](bridges/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Código-fonte | [`cmd/`](cmd/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Contêiner Docker isolado | [`deploy/`](deploy/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Documentação (docs/) | [`docs/`](docs/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Exemplos | [`examples/`](examples/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| `go.mod` | [`go.mod`](go.mod) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Código-fonte | [`internal/`](internal/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Pen drive ou ISO gravada | [`portable-os/`](portable-os/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Pen drive ou ISO gravada | [`portable/`](portable/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Scripts da casa (scripts/) | [`scripts/`](scripts/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Método e erros documentados | [`strategies/`](strategies/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Modelos e ferramentas | [`tools/`](tools/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |
| Jogo no navegador (PWA) | [`xbox/`](xbox/) | Abra a pasta ou arquivo ligado e siga o seu README ou guia. |

### Formas, plataformas e versões reais

| Forma / plataforma | Onde está | Nota honesta |
|---|---|---|
| Windows 10/11 (zip / PowerShell) | [Releases](https://github.com/iglm/chase/releases/latest) | Download e notas na página de releases ligada. |
| Android APK + Termux | [Releases](https://github.com/iglm/chase/releases/latest) | Download e notas na página de releases ligada. |
| Linux / macOS (install.sh) | [scripts/](scripts/) | Detalhe passo a passo nas seções acima deste README. |
| USB portable / ChaseOS | [iglm/chase-os](https://github.com/iglm/chase-os) | Detalhe passo a passo nas seções acima deste README. |
| v0.54 · v0.53 · v0.52 | [Releases](https://github.com/iglm/chase/releases) | Download e notas na página de releases ligada. |

Autor: **Lucas Mateo Tabares Franco** · Licença MIT · Repositório: [`iglm/chase`](https://github.com/iglm/chase)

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
