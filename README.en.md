# Chase — a lightweight Go agent that does not burn tokens

[Español](README.md) · [English](README.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

> Chase is named after Lucas's Shih Tzu: small, loyal and always
> attentive, without overspending.

Chase is a personal agent in **a single Go binary** built around
one rule: **the hands do the work; the mouth only explains**.
Frequent work is handled by local deterministic tools at
**0 tokens**; memory lives in brain-style Markdown files and only
relevant fragments that fit a hard budget enter the prompt. The
model comes last, sparingly.

**Chase does not depend on a server, on GemBridge or on Gemini.**
It works complete and alone, offline for frequent work. GemBridge
is an **optional** external hand for large assignments.

Current code version: **0.15.0**
([notes](docs/version-0.15.0.en.md)). Installers and the APK are
published per stable release on
[Releases](https://github.com/iglm/chase/releases); an installed
Chase updates with `/update` (verified SHA-256, previous version
backed up, no checksum means no install).

![Chase architecture](docs/assets/arquitectura-chase.svg)

![Tokens: Chase versus Hermes](docs/assets/tokens-chase-vs-hermes.svg)

![120 deterministic tools](docs/assets/herramientas-120.svg)

![Optional GemBridge](docs/assets/gembridge-opcional.svg)

![Platforms](docs/assets/plataformas-chase.svg)

## Why it does not burn tokens

| Piece | What it does |
|---|---|
| Deterministic router | Time, date, status, budget and memory search without a model |
| Local tools first | Exact calculation, data, documents and planning in Go, 0 tokens |
| Brain memory | `MEMORY.md` index <10 KB + topics + journals; local BM25/semantic search |
| Budgeted packer | Short system + thread + fragments that fit; caps and JSONL ledger, fails closed |
| Tiered models | Cheap daily, strong only sparingly; probe-verified fallback chain |
| On-demand skills | One-line index; body loads only on topic match |
| Plan before executing | 5-field plan, steps with evidence, batched local steps, done-check |

Public reproducible evidence: same measured task, **772 tokens
versus Hermes's 15,565**
([docs/chase-vs-hermes.en.md](docs/chase-vs-hermes.en.md));
**1,000 offline tests at 1,000/1,000**
([docs/pruebas-1000.en.md](docs/pruebas-1000.en.md)); professional
benchmark with failures documented
([docs/benchmark-profesional.en.md](docs/benchmark-profesional.en.md));
honest agent comparison
([docs/comparativa-agentes.en.md](docs/comparativa-agentes.en.md)).

## What it ships today

- **Natural language, no commands to learn**; `/update`, `/goal`
  and `/status` exist but are never required.
- **Preloaded Go tools**: calculator and conversions (Colombian
  arroba, coffee carga, fanegada), multi-step chaining, **120
  deterministic tools**, universal and advanced Excel/PDF/repo
  suites. All local, no shell.
- **Data, formats, heavy books**: CSV/TSV/JSON with Colombian
  numbers, office files, SHA-256 conversion records, PDF with
  per-page citations, EPUB and whole-folder reading with local
  semantic memory.
- **Cited internet**: public-link reading without account or
  cookies, keyless search, [1][2] sources with an invented-citation
  gate; weather, RSS and official TRM with source and time.
- **Daily use**: reminders, notes/lists/tasks, local calendar,
  documents, project mode, local mail that never sends on its own,
  shell-free automations, declared voice transcription.
- **Channels**: CLI, native Android APK (Keystore settings,
  on-device Spanish voice/OCR), Telegram owner pairing, WhatsApp
  fail-closed allowlist, safe cron.
- **Optional Gemini delegation via GemBridge**:
  `chase-gembridge-v1` contract, atomic lease, heartbeat, evidence
  delivery, mechanical verification. Producer ≠ verifier.
  [docs/contrato-chase-gembridge.en.md](docs/contrato-chase-gembridge.en.md)

## Model and keys

Default provider **7API** (`https://7api.st/v1`, OpenAI-compatible),
daily `glm-5.3-flash`, sparing strong `gpt-6.3-astra`, alternative
`claude-opus-5-5`, automatic fallback. Any OpenAI-compatible API
works; Google's free tier is only a configurable option.
[docs/modelos-7api.en.md](docs/modelos-7api.en.md)

Keys go **only through environment variables**
(`SEVENAPI_API_KEY`), never in repo files or chat. Without a key,
Chase works deterministic + memory at 0 tokens.

## Install and use

[docs/instalacion.en.md](docs/instalacion.en.md) ·
[docs/android.en.md](docs/android.en.md) ·
[docs/plataformas.en.md](docs/plataformas.en.md)

```bash
go build -o chase ./cmd/chase
./chase setup
./chase "what time is it?"
./chase "convierte 2 cargas a kilos"
```

## Layout

```
cmd/chase/     CLI and services
internal/      46 packages: router, tools, memory, plan, goal,
               budget, model, library, pdfread, delegate…
android/       native APK; same Go binary as libchase.so
docs/          bilingual ES/EN documentation (52 pairs)
benchmarks/    reproducible harness and raw data
examples/      fictional example brain
deploy/        sample systemd units
scripts/       one-line installers
```

Go 1.23, standard library; sole dependency
`github.com/iglm/lectura-web-universal`. No arbitrary shell, no
session cookies, anti-SSRF, fail-closed allowlists, atomic 0600
state. [docs/endurecimiento.en.md](docs/endurecimiento.en.md)

## Status and honest limits

[docs/ESTADO.en.md](docs/ESTADO.en.md) ·
[docs/arquitectura.en.md](docs/arquitectura.en.md) ·
[docs/herramientas-locales.en.md](docs/herramientas-locales.en.md)

Pending, declared: dedicated WhatsApp number, voice/OCR on the
owner's real phone, iPhone designed not built, locally signed APK
(no store dependency), real 14-day savings measurement in
progress. Pruning audit:
[docs/auditoria-poda-repo.en.md](docs/auditoria-poda-repo.en.md).
