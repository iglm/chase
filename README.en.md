# Chase — lightweight Go agent, cerebro memory and token budget

[Español](README.md) · [English](README.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

> Chase is named after Lucas's Shih Tzu: small, loyal and always attentive, without overspending.

A personal agent that **does not burn tokens**: frequent requests are
answered by deterministic scripts (0 tokens), memory lives in
cerebro-style Markdown files, and only the snippets that fit a hard
budget enter the prompt. Go, standard library only, single binary.

## Why heavy agents burn tokens

1. They stuff the full history into every turn.
2. They load every skill and tool always, used or not.
3. They call the model even to tell the time.
4. They have no budget: context grows, the bill grows.

Full architecture, installer and conversation fixes:
[docs/arquitectura.en.md](docs/arquitectura.en.md) · [docs/setup.en.md](docs/setup.en.md).

## How this design avoids it

| Piece | What it does | Saving |
|---|---|---|
| Deterministic router | Time, date, budget, memory search without a model | 100% on frequent asks |
| Cerebro memory | `MEMORY.md` index <10 KB + topics + dailies + handoff + letter | Nothing loads whole |
| BM25 search | Only relevant snippets, byte-capped | Minimal context |
| Packer | Prompt = system line + snippets that fit + question | Hard budget |
| Budget | Per-turn and per-day caps, JSONL ledger, fail-closed | No surprise spend |
| Tiered models | Cheap for daily turns, strong only on request | Cost per task |
| On-demand skills | One-line index; body loads only on trigger match | No giant catalog |

## Usage

```bash
go build -o chase ./cmd/chase
./chase setup                          # guided installer, Hermes-style: API, Telegram, WhatsApp, owner, GemBridge
./chase "what time is it?"              # deterministic, 0 tokens
./chase "search: token budget"          # memory, 0 tokens
./chase -dry "how do I save tokens?"    # shows prompt + estimate
CHASE_API_KEY=... CHASE_MODEL_CHEAP=... ./chase "open question"
```

Default provider: **7API** (`https://7api.st/v1`, OpenAI-compatible),
daily model `glm-5.3-flash`. The key comes only from the
`SEVENAPI_API_KEY` environment variable, never from files or chat;
`.env.example` lists names only. Without a key, the agent runs
deterministic + memory only. Override with `CHASE_API_BASE`,
`CHASE_MODEL_CHEAP` and `CHASE_MODEL_STRONG`.

## Layout

```
cmd/chase/        CLI
internal/router/   deterministic intents (0 tokens)
internal/memory/   Markdown cerebro + BM25
internal/packer/   minimal prompt under budget, on-demand skills
internal/budget/   token caps and ledger
internal/model/    OpenAI-compatible client, cheap/strong tiers
internal/agent/    shared CLI/Telegram core
internal/telegram/ Telegram channel, owner-approved pairing
internal/whatsapp/ WhatsApp channel, webhook + allowlist
internal/gembridge/ optional GemBridge MCP, read-only + local fallback
internal/setup/    bilingual guided installer (chase setup), hidden secrets, 0600 env
examples/cerebro/  example memory (fictional)
docs/              full design ES/EN
```

## Status

Stable release v0.10.0 tested with `go vet`, `go test ./...` and a `-dry`
run in CI. Telegram channel ready (long polling, private chats,
pairing: the owner approves codes/IDs with `/approve` from their
own Telegram, like Hermes): see [docs/telegram.en.md](docs/telegram.en.md). It needs its
own BotFather bot; never reuse another running bot's token. WhatsApp ready in parallel (localhost webhook, allowlist): see [docs/whatsapp.en.md](docs/whatsapp.en.md). Optional GemBridge ready (hands on the server, read-only, local
fallback with no dependency): see [docs/gembridge.en.md](docs/gembridge.en.md).
Guided installer ready (see [docs/setup.en.md](docs/setup.en.md)): walks
through API, channels, owner and GemBridge step by step and writes the
environment file with 0600. Greetings, identity, "what model are you?" and `/status` answer
naturally and truthfully at 0 tokens; memory only enters when relevant
(never contaminating greetings or unrelated questions) and the ledger
never stores question text. Pending: own number, write tools with
approval, session compaction.

Internet, official X/Facebook and safe cron: [docs/internet-social-cron.en.md](docs/internet-social-cron.en.md) — `web:`, `fetch:`, `research:`, `x:`, `facebook:`, `schedule: daily 07:00 :: web: …`, `chase -scheduler`. Every public link is read by the [lectura-web-universal](https://github.com/iglm/lectura-web-universal) engine (metadata first, 0 tokens).

## Install

Linux, Windows, macOS and Termux/Android, no Python: [docs/instalacion.en.md](docs/instalacion.en.md). Binaries in [Releases](https://github.com/iglm/chase/releases).

No commands to learn: natural intent (web, links, cron, Gemini) and chunked long text: [docs/natural-y-texto-largo.en.md](docs/natural-y-texto-largo.en.md).

Native Android (APK, no Termux): [docs/android.en.md](docs/android.en.md) — chat, Keystore-encrypted settings and Telegram/cron service on the phone.

Your choice of API/model (7API by default, any OpenAI-compatible API, no infinite list) plus a Hermes-style **automatic fallback chain**: `CHASE_FALLBACK_MODELS` and `CHASE_FALLBACKS` (`base|model|key`).

Hardening (second opinion) and configurable official free Gemini option (7API stays the preset): [docs/endurecimiento.en.md](docs/endurecimiento.en.md) — atomic state with locks, staged PDF, anti-injection, validated cron and circuit-breaker fallback, essence intact.

Daily use (round 2): reminders with snooze, notes/lists/tasks vault, voice notes, weather/headlines/TRM, office files and one-phrase backup: [docs/uso-diario.en.md](docs/uso-diario.en.md).

Local tools embedded in Go (tool-first router, source citations, same `libchase.so` on Android with no rebuild except at release): [docs/herramientas-locales.en.md](docs/herramientas-locales.en.md).

Chase as a mini operating system inside the installable (layers, router kernel, permissions, memory, channels, updates and Android/Play limits): [docs/sistema-operativo-chase.en.md](docs/sistema-operativo-chase.en.md).

Chase on every platform (Linux, macOS, Windows, Android APK and Termux: powerful everywhere, honest Android limits not imposed on the desktop, Termux freer than the APK, a what-to-expect table per platform): [docs/plataformas.en.md](docs/plataformas.en.md).

Universal and mobile without depending on any store (Android: AlarmManager, WorkManager and foreground service piece by piece, own-signed sideload APK, F-Droid, Termux and PWA/companion; future iPhone with `gomobile bind` → XCFramework and a SwiftUI shell, App Store/TestFlight/AltStore EU and iOS background limits upfront; Go `GOOS`/`GOARCH` build table; file size does not matter, the token budget does): [docs/universal-movil.en.md](docs/universal-movil.en.md).

Current status (tools in the binary today, how it cites its sources, and what is still pending, announcing nothing that does not exist): [docs/ESTADO.en.md](docs/ESTADO.en.md).

Stable release v0.10.0 notes: [docs/version-0.10.0.en.md](docs/version-0.10.0.en.md). Documents/project/agenda/mail: [docs/documentos-proyecto-agenda-correo.en.md](docs/documentos-proyecto-agenda-correo.en.md). v0.9.0 notes: [docs/version-0.9.0.en.md](docs/version-0.9.0.en.md). Previous notes: [docs/version-0.8.0.en.md](docs/version-0.8.0.en.md).

Local semantic memory for heavy folders/books (BM25 + ES/EN concepts, persistent int8 vectors, 0 tokens) and a 2-minute first folder with no commands ("my first folder is ~/Books" → "search fertilizer in my folder"): [docs/memoria-semantica-primera-carpeta.en.md](docs/memoria-semantica-primera-carpeta.en.md).
Real 14-day savings measurement (ledger with turns and provider spend, natural-language and CLI report, estimated avoidance with a declared baseline): [docs/medicion-ahorro.en.md](docs/medicion-ahorro.en.md).

Native voice and OCR on Android (system dictation and speech, on-device Tesseract OCR bundleable at the stable release, no token inflation, honest limits): [docs/voz-ocr-android.en.md](docs/voz-ocr-android.en.md).
## Why Chase against the top agents

Chase wins where cost per turn matters: local tools first, offline for frequent work, minimal context and a frontier model only sparingly. In the same measured task it spent 772 tokens versus Hermes at 15,565. Honest agent-by-agent comparison, weaknesses included: [docs/comparativa-agentes.en.md](docs/comparativa-agentes.en.md).

Master catalog of 120 deterministic tools (12 families, dispatch by name, 0 tokens): [docs/version-0.13.0.en.md](docs/version-0.13.0.en.md).
