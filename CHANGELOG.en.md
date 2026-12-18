# Changelog — Chase

[Español](CHANGELOG.md) · [English](CHANGELOG.en.md)

Author: Lucas Mateo Tabares Franco · MIT license

[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) format. Each release links its full bilingual note in `docs/`.

## [0.53.1] — Normal agent: no filita chatter

Note: [docs/version-0.53.1.en.md](docs/version-0.53.1.en.md)

## [0.53.0] — Parallel filita: orders and deploys subagents, never hijacks

Note: [docs/version-0.53.0.en.md](docs/version-0.53.0.en.md)

## [0.52.0] — Finishes tasks: real model probing and filita deadline

Note: [docs/version-0.52.0.en.md](docs/version-0.52.0.en.md)

## [0.51.0] — Platform expert

Note: [docs/version-0.51.0.en.md](docs/version-0.51.0.en.md)

## [0.50.0] — Hermes self-improvement

Note: [docs/version-0.50.0.en.md](docs/version-0.50.0.en.md)

## [0.49.0] — Harvest and desktop

Note: [docs/version-0.49.0.en.md](docs/version-0.49.0.en.md)

## [0.48.0] — Web search first

Note: [docs/version-0.48.0.en.md](docs/version-0.48.0.en.md)

## [0.47.0] — Reno7 revive

Note: [docs/version-0.47.0.en.md](docs/version-0.47.0.en.md)

## [0.46.0] — Documents without loops

Note: [docs/version-0.46.0.en.md](docs/version-0.46.0.en.md)

## [0.45.0] — Wasm plasmid platform Phase 0

Note: [docs/version-0.45.0.en.md](docs/version-0.45.0.en.md)

## [0.44.0] — Wasm plasmids in the core (wazero)

Note: [docs/version-0.44.0.en.md](docs/version-0.44.0.en.md)

## [0.43.0] — Backend P2

Note: [docs/version-0.43.0.en.md](docs/version-0.43.0.en.md)

## [0.42.0] — Frontend and installers

Note: [docs/version-0.42.0.en.md](docs/version-0.42.0.en.md)

## [0.40.0] — Updated deliverable

Note: [docs/version-0.40.0.en.md](docs/version-0.40.0.en.md)

## [0.38.0] — Deliverables integrated

Note: [docs/version-0.38.0.en.md](docs/version-0.38.0.en.md)

## [0.35.0] — 12 priorities

Note: [docs/version-0.35.0.en.md](docs/version-0.35.0.en.md)

## [0.34.0] — API report repair

Note: [docs/version-0.34.0.en.md](docs/version-0.34.0.en.md)

## [0.32.0] — /api and /cli

Note: [docs/version-0.32.0.en.md](docs/version-0.32.0.en.md)

## [0.31.0] — Dual API + CLI

Note: [docs/version-0.31.0.en.md](docs/version-0.31.0.en.md)

## [0.30.0] — Root fix: model first

Note: [docs/version-0.30.0.en.md](docs/version-0.30.0.en.md)

## [0.29.0] — Natural conversation

Note: [docs/version-0.29.0.en.md](docs/version-0.29.0.en.md)

## [0.28.0] — Stage 1 sealed

Note: [docs/version-0.28.0.en.md](docs/version-0.28.0.en.md)

## [0.27.0] — Adversarial 1000 battery

Note: [docs/version-0.27.0.en.md](docs/version-0.27.0.en.md)

## [0.26.0] — Phase 3: field, judgment and quality

Full note: [docs/version-0.26.0.en.md](docs/version-0.26.0.en.md)

### Added
- Offline field mode without Ollama, 6-role self-critique, SHA-256 audit chain and Golden Evals 32/32.

## [0.25.0] — Phase 2: reliability and control

Full note: [docs/version-0.25.0.en.md](docs/version-0.25.0.en.md)

### Added
- Durable inbox/outbox, priority queue with pruning every 50, typed DAG plans and difficulty escalation.

## [0.24.0] — Phase 1: agent leap

Full note: [docs/version-0.24.0.en.md](docs/version-0.24.0.en.md)

### Added
- Closed JSON tool loop, semantic skills index and deterministic verifier before delivery.

## [0.23.0] — Evidence loop, merged notes and graceful degradation

Full note: [docs/version-0.23.0.en.md](docs/version-0.23.0.en.md)

### Added
- Bounded evidence loop after "me falta X", citation verification, notes vault in open questions, plain degradation without a model, Spanish resistance battery and bilingual license matrix.

## [0.22.9] — Full audit and repair across six fronts

Full note: [docs/version-0.22.9.en.md](docs/version-0.22.9.en.md)

### Fixed
- Recent context being lost, a prompt promising tools that did not exist, desktop without token, self-granted confirmation, a planted `chase.env` disabling brakes, long text without declared cost or bounded output, secrets that could reach the model, a brain that never refreshed, a leaking backup, WhatsApp/Telegram/Android losing messages or hanging, and releases building the wrong branch. Details and declared pending work in the version note.

## [0.22.8] — Chase only, Linux only: the file no longer splits into a swarm

Full note: [docs/version-0.22.8.md](docs/version-0.22.8.md) (Spanish; English note pending)

### Fixed
- M-329 "read the file X.xlsx and tell me what it says" no longer splits into sub-agents that read nothing: a message about a file/document is a single task and is actually read. "Sum kilos in datos.csv" (without "by") gives the direct total at 0 tokens, without suggesting another phrasing. Linux-only stage by Lucas's order: APK/.exe/macOS/Termux/ISO are updated when he tests and says perfect.

## [0.22.7] — 500,000 rows without loading the table into RAM

Full note: [docs/version-0.22.7.en.md](docs/version-0.22.7.en.md)

### Fixed
- M-328 the data route no longer loads the whole CSV/TSV/JSON into an in-memory table before checking intent: reading/auditing goes through the streaming office parser (500,000 rows: ~35 MB RSS, ~0.4 s measured); the in-memory table loads only when you ask for sum/average/group-by. Ficha word count without large allocations.

## [0.22.6] — No artificial limits: 777-entry Excel and 500,000 rows

Full note: [docs/version-0.22.6.en.md](docs/version-0.22.6.en.md)

### Fixed
- M-328 the 777-ZIP-entry tracking workbook now reads (the artificial cap was 512; now 8192), decompressing only the relevant sheets. 500,000-row CSV/XLSX in streaming: counts, totals/averages and search over every row at 0 tokens, bounded sample in RAM, progress and a time bound with declared partial results. Only real safety remains: zip-bomb guards (2 GiB decompressed + 500:1 ratio), a hard visible daily API budget (raised, environment-configurable), confirmation for consequential actions, and secrets. Full limits table in the version note.

## [0.22.5] — "descárgalo" really downloads the local model

Full note: [docs/version-0.22.5.en.md](docs/version-0.22.5.en.md)

### Fixed
- M-328 local-model offer persisted to a file (survives restarts/clones); bare "descárgalo" recommends by RAM and downloads model+engine, tests, switches live and persists; immediate ack, progress via "cómo va la descarga" and clear retry on failure.

## [0.22.4] — Switch API/model in one tap + local algorithms

Full note: [docs/version-0.22.4.en.md](docs/version-0.22.4.en.md)

### Added
- M-328 easy provider/model switching in natural language ("cambia de proveedor", "la API falló, cambia", "qué modelo estás usando", reply with the number) and a visible desktop selector with connection test; applies live and persists, keys by variable name only.
- M-328 automatic fallback with a clear notice: if the main API fails, the configured/local backup answers and the reply says what failed and who answered.
- M-328 `internal/algoritmos` from scratch (Aho-Corasick, Levenshtein, Dijkstra, LRU) in natural language at 0 tokens. Guides: [docs/cambiar-proveedor-modelo.en.md](docs/cambiar-proveedor-modelo.en.md), [docs/algoritmos-locales.en.md](docs/algoritmos-locales.en.md).

### Changed
- Sober startup, desktop and icons with no repeated photo spam; the official photo lives only in the repo/page.

## [0.22.3] — Never hand the task back: gold, documents, and freer AI

Full note: [docs/version-0.22.3.en.md](docs/version-0.22.3.en.md)

### Fixed
- M-317 gold and markets: the natural question goes straight to cited web research with current price and trend, without asking the user to rephrase the request.
- M-318/M-319 document in the thread: a Telegram document is read from its bytes, never as a temporary path treated as a command; the follow-up question answers from the bounded content kept in the thread.
- M-320 freer AI: local still comes first, but with no image/voice auxiliary Chase delivers a local result now instead of handing the task back; open budget 4000/1500 with the same hard daily cap.

## [0.22.2] — Never hand the task back (first publication)

Full note: [docs/version-0.22.2.en.md](docs/version-0.22.2.en.md)

### Fixed
- First publication of M-317/M-318/M-319/M-320; v0.22.3 is the stable backup release of the same fix.

## [0.22.1] — Bacterial design + Business and paper trading analytics

Full note: [docs/version-0.22.1.en.md](docs/version-0.22.1.en.md)

### Added
- M-258 bacterial design wired in: checksummed spore, CRISPR signature memory (hashes only), restricted skill plasmids, chemotaxis in the fallback chain, "estado bacteriano" at 0 tokens.
- M-316 Business (CPM/PERT/earned value/health/KPI/Pareto/RFM/break-even) and paper trading analytics (indicators, rolling correlation, calendar bands, honest AR(p) baseline, paper ledger with costs), 0-token chat, ES/EN docs. No premium, no prices.

## [0.22.0] — Big integration: swarm, queue, smart planning, field offline

Full note: [docs/version-0.22.0.en.md](docs/version-0.22.0.en.md)

### Added
- M-289 to M-315 integrated: Telegram local-model fix, visible thoughts, local auxiliaries, automatic Swarm, person-like queue, chainlog, 60 tools, smart queue and field offline reserve without touching your API.

## [0.21.16] — Complete frontend: add connectors and MCP from the interface

Full note: [docs/version-0.21.16.en.md](docs/version-0.21.16.en.md)

### Added
- Desktop Connectors is no longer a text list: cards with real status and Test / Use in chat / Include / Enable / Disable / Delete buttons. "＋ Include connector / MCP" form (MCP HTTP, local MCP, CLI, API) saved to `connectors.json` 0600 without pasting secrets (only the token variable name), with anti-shell validation. Connector search is real free text (`correo`, `nube`, `git`). Permanent dead-button test.

## [0.21.15] — Local model from chat, just like the terminal

Full note: [docs/version-0.21.15.en.md](docs/version-0.21.15.en.md)

### Fixed
- From Telegram (and any channel) "which local model fits this machine?" recommends by real RAM and "download it" / "use a local model" downloads model + own engine, smoke-tests, switches live and persists. Never tells you to install Ollama or external runtimes. On Telegram, downloading/switching is owner-only.

## [0.21.14] — Own local engine: no Ollama, nothing to install

Full note: [docs/version-0.21.14.en.md](docs/version-0.21.14.en.md)

### Added
- `chase modelo-local` downloads the model for your RAM **and Chase's own engine** (pinned llama.cpp b13361, MIT, SHA-256 verified), smoke-tests it and leaves it ready. Opening `chase` starts the engine invisibly on 127.0.0.1 and stops it on exit. No Ollama or any program you must install or start by hand; those engines remain an option under `--motores`.

## [0.21.13] — OpenRouter scan: real auxiliaries

Full note: [docs/version-0.21.13.en.md](docs/version-0.21.13.en.md)

### Added
- Full OpenRouter catalog by modality, decisions through `/decisions`, paid-stable ranking and the auxiliary pack suggested in `chase setup`. Scan: [docs/openrouter-auxiliary-models.en.md](docs/openrouter-auxiliary-models.en.md).

## [0.21.12] — Monetizable licenses: Qwen2.5 3B removed

Full note: [docs/version-0.21.12.en.md](docs/version-0.21.12.en.md)

### Fixed
- Qwen2.5 3B left the local catalog: its weights are Qwen Research (non-commercial), not Apache-2.0. At 8 GB+ the Apache-2.0 1.5B is recommended. License gate and third-party notices: [docs/licensing-monetization.en.md](docs/licensing-monetization.en.md).

## [0.21.11] — Hugging Face and local engines, no llama bias

Full note: [docs/version-0.21.11.en.md](docs/version-0.21.11.en.md)

### Added
- `chase modelo-local --motores` and detection of an already-running local engine (Ollama, LM Studio, Jan, GPT4All, LocalAI, vLLM, llama.cpp; FreeLLM/freelm gateways marked non-offline). Hugging Face as model library and Inference Providers in the selector.

## [0.21.9] — Mini agent OS USB

Full note: [docs/version-0.21.9.en.md](docs/version-0.21.9.en.md)

### Added
- `chaseusb.apkovl.tar.gz` in every release: Alpine diskless overlay to boot an x86_64 PC from USB with Chase on console, wired DHCP networking and `CHASEDATA`/`ChaseUSB` persistence; chat mode keeps Telegram on `standby` by default. Guide: [docs/usb-mini-sistema-operativo.en.md](docs/usb-mini-sistema-operativo.en.md).

## [0.21.8] — Clean improvements report

Full note: [docs/version-0.21.8.en.md](docs/version-0.21.8.en.md)

### Fixed
- The improvements report no longer drags the language link or author line from the version document.

## [0.21.7] — /update without oversharing, report kept

Full note: [docs/version-0.21.7.en.md](docs/version-0.21.7.en.md)

### Fixed
- `/update` without unnecessary narration (tokens, checksum, backup, duplicated tag); the improvements report stays and is also available on request ("informe de mejoras", "qué cambió").

## [0.21.6] — Greeting without token narration

Full note: [docs/version-0.21.6.en.md](docs/version-0.21.6.en.md)

### Fixed
- Greeting, thanks, goodbye and unknown command no longer mention tokens or budget at the source.

## [0.21.5] — Silent internal routing

Full note: [docs/version-0.21.5.en.md](docs/version-0.21.5.en.md)

### Changed
- Less local-tool/model friction: routing is internal and not narrated ("0 tokens", "local tool") unless status/model/budget/help is explicitly asked; gates, blockers, sources and measurement unchanged. Guide: [docs/ruta-interna-silenciosa.en.md](docs/ruta-interna-silenciosa.en.md).

## [0.21.4] — Work behaviours without breaking the scheme

Full note: [docs/version-0.21.4.en.md](docs/version-0.21.4.en.md)

### Added
- `internal/workstyle`: goal autonomy, independent judgement, 4-dimension scoring + 2 rounds, facts/assumptions/unknowns, six roles, 7-day income validation and manual/automate/eliminate workflow, at 0 tokens with no routing, budget or channel change. Guide: [docs/comportamientos-trabajo.en.md](docs/comportamientos-trabajo.en.md).

## [0.21.3] — USB swap explained honestly

Full note: [docs/version-0.21.3.en.md](docs/version-0.21.3.en.md)

### Added
- `chase swap` and printed safe Linux plan, bilingual swap-usb guide.

## [0.21.2] — Portable USB and remote Telegram

Full note: [docs/version-0.21.2.en.md](docs/version-0.21.2.en.md)

## [0.21.1] — "yes" runs your goal

Full note: [docs/version-0.21.1.en.md](docs/version-0.21.1.en.md)

### Fixed
- After `/goal`, saying "sí"/"yes" (or "dale", "hazlo", "ejecuta la meta") now actually runs the planned goal: web searches return the cited listing at 0 model tokens, typos like "githun" → GitHub are fixed, and steps are only marked done when it really succeeded. Before, "sí" fell into the generic greeting.
- With no active goal, "sí" asks "yes to what?" instead of a robot greeting.

## [0.21.0] — Chase 0.21.0 — a real desktop, prices in plain sight, and Chase's photo

Full note: [docs/version-0.21.0.en.md](docs/version-0.21.0.en.md)

### Added
- `/model` with your API prices and `/model baratos` sorted by price.
- Functional Chase Desktop: live summary, brain notes, `Ctrl+K` palette, attachments, templates, export, pinned chats and settings; big colorful photo and Windows icon matching the APK.
- Local statistical charts at 0 tokens (bars, lines, histogram, pie, scatter) from chat or CSV.
- Phase A/B: incremental index, encrypted vault/backup, doctor, privacy firewall and new local tools.
- Binance Spot OCO orders with guardrails; table of 6 real small models tested.

### Fixed
- `/update` validates SHA-256 against the exact line and no longer dies on a read-only install folder.

## [0.20.1] — Chase 0.20.1 — generic fieldwork and visible installers

Full note: [docs/version-0.20.1.en.md](docs/version-0.20.1.en.md)

### Added
- Generic, local fieldwork at 0 tokens (`internal/fieldwork`): farm registry/spreadsheets/CSV joined by code, S/N visit programming, travel allowances, follow-ups and pending items in natural language.
- Direct per-platform installer download table in the README, next to the one-command installs.

### Changed
- Fieldwork naming is 100% generic across code, tests and docs; work data lives only in the authorized local folder.
- Capability-map statuses updated to available in stable.

## [0.20.0] — Chase 0.20.0 — graph, semantic memory, offline, Binance, trading, casework and mission queue

Full note: [docs/version-0.20.0.en.md](docs/version-0.20.0.en.md)

### Added
- Integral bilingual documentation: capability map in README, `docs/ARCHITECTURE.md`, `docs/OFFLINE_AND_MODELS.md`, `docs/GRAPH_ENGINEERING.md` and `docs/TRADING.md` guides (ES/EN), and this changelog.
- Local interconnection graph (desktop/Android/terminal, 0 tokens) and semantic memory with the author's turbovec-companion, now stable via `/update`.
- Safe read-only Binance Spot + `binance_order_test`, trading/TA engine with safe MT4/MT5 bridge, small offline models and credits/donations activated (Binance and crypto).
- Local casework, S/M/L mission queue, DOI check, continuity status and evidence hash invocable from chat at 0 tokens (`internal/casework`, `internal/missionqueue`, `internal/research`, `internal/recovery`, `internal/opsverify` wired in `internal/agent`).

### Fixed
- Tailscale fixture uses an example IP (never the real one) and test state stays out of the repo: notes/agenda/backup without a state path go to a temp folder.

## [0.19.6] — Chase 0.19.6 — test marathon, 20 languages, no built-in content filters

Nota completa / Full note: [docs/version-0.19.6.en.md](docs/version-0.19.6.en.md)

- **Real-task test marathon:** 353 tasks across four fronts (router, local hands and security, CLI/setup/desktop and a final battery), at 0 tokens and without keys. Failures found were fixed with regression tests: typo-tolerant arithmetic and worded operations, units, market/notes/agenda no longer hijacking each…
- **Setup in 20 languages:** Spanish, English, Portuguese, French, German, Italian, Dutch, Russian, Chinese, Japanese, Khmer, Korean, Hindi, Arabic, Vietnamese, Thai, Indonesian, Turkish, Polish and Ukrainian, plus any other language declared by its ISO code. The choice is saved (`CHASE_LANG`) and applied to chat,…
- **No built-in content filters:** Chase does not block topics or lecture; only operational-safety and real-legality guardrails remain (secrets, confirmation for destructive actions, anti-SSRF, no covert shell). If the chosen provider or model refuses something, Chase declares it as that provider/model's decision and…
- **OpenRouter recommended first** in setup and Android, with official APIs and local models as suggested alternatives; compatibility with existing configurations keeps working silently, without recommending them.
- Full-tree consolidation (local tools, auxiliary models by category, desktop, long text, Windows update and bilingual docs) with full `go vet ./...` and `go test ./...` green before publishing. Linux, Windows, macOS and Termux installers, .deb packages and the Android APK with SHA-256 checksums; an installed Chase…

## [0.19.5] — Chase 0.19.5 — OpenRouter recommended, no grey-area platforms

Nota completa / Full note: [docs/version-0.19.5.en.md](docs/version-0.19.5.en.md)

- **OpenRouter is the recommended provider** and first in `chase setup` and Android Settings: Enter picks it, the URL is automatic and you only paste your key.
- Chase suggests **OpenRouter**, each platform's **official API** (Google, OpenAI, Groq, Together, DeepSeek, Mistral, xAI), or a **local model** on your machine (Ollama, LM Studio, llama.cpp, LocalAI, vLLM, Jan, GPT4All).
- **Grey-area platforms are not named or recommended** in setup, Android, the README or current documentation.
- An existing compatible configuration **keeps working silently** so nothing breaks, under a generic name in status and identity; when reconfiguring, the suggestion is to migrate to OpenRouter, an official API or a local model.
- Includes the previous batch's auxiliary models by category and anticipatory local tools, always with local tools first.
- **Termux fixed:** `chase setup` no longer answers "I don't know /data/data/com.termux/... yet". The Termux binary is now static linux/arm64 (the Android one received its own path as first argument) and Chase also drops that duplicated path if a launcher inserts it.

## [0.19.4] — Chase 0.19.4 — improvements report with real notes

Nota completa / Full note: [docs/version-0.19.4.en.md](docs/version-0.19.4.en.md)

- **Real improvements report**: `/update` builds the report first from the tag's version document (`docs/version-X.Y.Z.md`), not from the generic text the release body used to carry; release notes remain the fallback.
- **Releases with real notes**: the publish workflow uses `docs/version-X.Y.Z.md` as the release body, so the report Lucas sees on update is that version's own.
- Includes everything from 0.19.3: plain `/update` updates by itself, small improvements report, and the Shih Tzu face in code on startup, with Windows free of Access denied.

## [0.19.3] — Chase 0.19.3 — plain /update, improvements report, Shih Tzu face

Nota completa / Full note: [docs/version-0.19.3.en.md](docs/version-0.19.3.en.md)

- **Plain `/update` updates by itself**: no "/update aplicar" step (the old alias still works). "check for updates" only queries and reports.
- **Small improvements report on update**: title and bullets from the release notes; if the GitHub API answered 403, they come from the tag's `docs/version-X.Y.Z.md` document. It also shows when you are already current. It never blocks the update.
- **Shih Tzu face in code** when the terminal chat or desktop starts, topknot, long ears and beard, no images.
- **Windows without Access denied** (M-197 consolidation): the running executable is moved aside to a unique name with retries, and if Windows will not move it, the new version is staged and applies by itself when Chase exits.

## [0.19.2] — Chase 0.19.2 — deep error audit

Nota completa / Full note: [docs/version-0.19.2.en.md](docs/version-0.19.2.en.md)

- **Shopping list**: one canonical name; items added "al mercado" are read back with "lista del mercado"; "anota leche en la lista del mercado" goes to the list, not a loose note.
- **Route hijacks**: a PDF with an action verb (delete, copy, move, open) goes to local hands, not the PDF card; "quiero empezar a cultivar café" no longer lands in onboarding; fertilizer spending no longer lands in the token budget; "una tarea grande en gestión" without a verb no longer creates a Gemini task; "borra…
- **Local hands**: "muéstrame / dime qué hay / qué archivos hay / abre descargas / en mi carpeta" list the right folder at 0 tokens.
- **Local-hands security**: `Run` denies interpreters (python/node/pwsh…), `printenv`/`env`, sensitive or out-of-root arguments, and the child runs without keys in its environment. Symlinks: a linked ancestor with a missing tail can no longer write outside; `Search` does not follow links. Trash uses unique names and…
- **Config**: the per-user `chase.env` wins over a stale one in the current folder; `CHASE_UPDATE_*` is never taken from a file; setup and memory live in per-user data on Linux/macOS/Windows.
- **Installers**: verify SHA-256 against `SHA256SUMS.txt` before expanding (Windows and Linux/macOS/Termux), current-session PATH always, exact segments, unique temp dir, TLS 1.2 and a 64-bit check on Windows.

## [0.19.1] — Chase 0.19.1: mail, clouds, and Tailscale

Nota completa / Full note: [docs/version-0.19.1.en.md](docs/version-0.19.1.en.md)

- **Read-only IMAP mail** (`EXAMINE` + `BODY.PEEK`, never sends or marks read): Gmail, Outlook, Yahoo, iCloud, and Zoho are detected from the domain; you only add mail and app password to `chase.env`. "revisa mi correo", "correos sin leer".
- **WebDAV cloud** (Nextcloud/ownCloud): "lista mi nube".
- **Drive/OneDrive/Dropbox/S3 via rclone** already configured by the owner: "lista mis nubes", "nube drive". Read-only.
- **Tailscale** via local CLI with zero configuration, or the official API where there is no CLI: "estado de tailscale".
- Catalog entries under "conectores", variables in `.env.example`, bilingual docs. Credentials only in `chase.env` (600), never printed.

## [0.19.0] — Chase 0.19.0 — Diverse connectors, MCP and CLI

Nota completa / Full note: [docs/version-0.19.0.en.md](docs/version-0.19.0.en.md)

- One `internal/connectors` registry shared by terminal, desktop, Android, Termux and Linux: connectors, MCP HTTP/stdio with disabled templates, and detected local CLI.
- Chat: `conectores`, `lista mcp`, `lista cli` at 0 tokens; `mcp <id> [tool {json}]` read-only by default with confirmation to act; `cli git status` with confirmation, no shell.
- Terminal `chase connectors/mcp/cli`, desktop button and `/api/connectors`, Android button and encrypted settings. APK: MCP HTTP yes, system stdio/CLI no (sandbox); Termux: yes.
- Own config via `CHASE_CONNECTORS_JSON`/`CHASE_CONNECTORS_FILE`; secrets only through named env vars.

## [0.18.3] — Chase 0.18.3 — /model: your API's models, live switching

Nota completa / Full note: [docs/version-0.18.3.en.md](docs/version-0.18.3.en.md)

- `/model` reads the live catalog from the configured API (`GET {base}/models` with your key, 0 model tokens) and shows it numbered, with price per 1M tokens when the API publishes it (OpenRouter does) and a `← actual` marker. No hardcoded lists that rot: what you see is what your key can use.
- `/model <word>` filters (e.g. `/model flash`, `/model deepseek`, `/model free`); over 50 matches it shows 50 and asks for a filter.
- `/model <number>` or `/model <exact-id>` switches the daily model; `/model fuerte <number|id>` switches the strong one. Natural language works too (Spanish): "qué modelos hay", "cambia el modelo a X", "modelo actual".
- The switch applies **live, no restart**, and persists to `chase.env` (`CHASE_MODEL_CHEAP` / `CHASE_MODEL_STRONG`), preserving the rest of the file and its keys (0600). The last numbered list is cached next to the ledger (`model-list.json`), so numbers work in the next message or on Telegram too.
- With no API configured it guides you to `chase setup` instead of failing. If the API does not answer, it declares the error and changes nothing.
- New tests `TestModelCommandListFilterSwitchPersist` and `TestModelCommandNoAPI` (fake catalog with auth and pricing: list, filter, switch by number and ID, strong, persist without touching the key, natural language) green on the server, with clean `go vet` in model/envfile/agent.

## [0.18.2] — Chase 0.18.2 — listing Downloads without notes/onboarding hijack

Nota completa / Full note: [docs/version-0.18.2.en.md](docs/version-0.18.2.en.md)


## [0.18.1] — Chase 0.18.1 — /update without depending on the GitHub API quota

Nota completa / Full note: [docs/version-0.18.1.en.md](docs/version-0.18.1.en.md)


## [0.18.0] — Chase 0.18.0 — safe local hands

Nota completa / Full note: [docs/version-0.18.0.en.md](docs/version-0.18.0.en.md)


## [0.17.2] — Chase 0.17.2 — OpenRouter model selector in `chase setup`

Nota completa / Full note: [docs/version-0.17.2.en.md](docs/version-0.17.2.en.md)

- When you pick **OpenRouter** in the guided installer, Chase now asks which models you want, as Lucas requested after testing on Windows: first the **daily model** (Enter = `openrouter/auto`, or DeepSeek V4.1 Flash, Gemini 3.5 Flash, GPT-4o mini, Claude Haiku 5.5, or any exact catalog ID), then the **optional strong…
- No new friction: the URL stays automatic, you only paste your key, and two Enters keep the previous behavior (`openrouter/auto`, no strong model).
- Your picks are saved as `CHASE_MODEL_CHEAP` / `CHASE_MODEL_STRONG` in your `chase.env`.
- Update with `/update` or re-run your system's installer.

## [0.17.1] — Chase 0.17.1 — Windows panic fix when opening `chase`

Nota completa / Full note: [docs/version-0.17.1.en.md](docs/version-0.17.1.en.md)

- Fixed the `panic: slice bounds out of range [:-1]` in `sessionPath` when typing `chase` on Windows: the ledger path uses backslashes (`examples\cerebro\.ledger.jsonl`) and the code searched for `/` by hand. It now uses `filepath`, each system's native separator, with a regression test.
- No behavior change on Linux/macOS/Android: sessions still live next to the ledger, at 0 tokens.
- Update with `/update` or rerun your system's installer.

## [0.17.0] — Chase 0.17.0 — local chat first

Nota completa / Full note: [docs/version-0.17.0.en.md](docs/version-0.17.0.en.md)

- `chase` opens the **terminal chat**, Hermes-style. No Telegram, no WhatsApp, no bot.
- `chase desktop` opens the local **desktop chat** (127.0.0.1, browser, Windows shortcut).
- OpenRouter and other known providers come **ready** in `chase setup`: automatic URL and models, just paste the key.
- `chase.env` loads by itself; on Windows it lives in `%LOCALAPPDATA%\Chase\` and the installer adds Chase to PATH and creates a shortcut.
- Keys are no longer echoed while typing on Windows.
- Telegram, WhatsApp and GemBridge stay optional, default off.

## [0.16.0] — Chase v0.16.0 — Provider dropdown and a living README

Nota completa / Full note: [docs/version-0.16.0.en.md](docs/version-0.16.0.en.md)

- **Provider dropdown** in `chase setup` and Android **Settings**, from one canonical registry (`internal/model/providers.go`): un proveedor compatible (preset de entonces), OpenRouter, local 9Router, OmniRouter.app, Google Gemini, OpenAI, Groq, Together AI, DeepSeek, Mistral AI, xAI, local OmniRoute, LiteLLM Proxy,…
- `CHASE_PROVIDER` picks the preset; each key is read only for its own provider (`OPENROUTER_API_KEY`, `NINE_ROUTER_API_KEY`, `OMNI_API_KEY`, `OMNIROUTE_API_KEY`, …) and never silently sent to another host. Base URL and models stay editable and override the preset.
- OpenRouter gets optional `HTTP-Referer` / `X-OpenRouter-Title` attribution; keyless loopback gateways now count as an available model.
- **Creative ES/EN README** with new illustrations of Chase on the coffee farm and choosing a provider, plus the SVG diagrams for architecture, tokens, tools, optional GemBridge and platforms.

## [0.15.0] — Chase v0.15.0 — Advanced Excel/PDF/repo suite

Nota completa / Full note: [docs/version-0.15.0.en.md](docs/version-0.15.0.en.md)

- **Excel/tables:** `auditor-hojas-calculo`, `diff-planillas`, `consolidador-tablas`, `costos-desde-tabla`. Colombian `1.234,56` and standard `1,234.56` number formats.
- **PDF:** `buscar-en-pdf` with page citations, `diagnostico-pdf` with declared scanned/encrypted state and declared-heuristic `tablas-pdf`.
- **Repos:** `mapa-repo`, `extraer-reglas-repo`, `idea-a-plan-repo`, `impacto-aplicacion`, `auditor-readme-secretos` (values never shown), `auditor-cerebros-sync` (metadata only) and `selector-stack-ubuntu`.

## [0.14.2] — Chase 0.14.2 — Chase ↔ GemBridge contract v1

Nota completa / Full note: [docs/version-0.14.2.en.md](docs/version-0.14.2.en.md)

- Shared contract [contrato-chase-gembridge.en.md](docs/contrato-chase-gembridge.en.md) in both repos.
- Assignments with allowed paths and exact format; hardened mechanical verifier: evidence heading, SHA-256 hashes checked against disk or `archivos_tocados: ninguno`, secrets refused without echo, leftover temp files refused.
- Companion Go 0.11.1 refuses the same bad delivery on deliver and returns a compact dossier on claim.
- Without GemBridge, Chase stays 100 % local.

## [0.14.1] — Chase 0.14.1 — live wire with Gemini through GemBridge

Nota completa / Full note: [docs/version-0.14.1.en.md](docs/version-0.14.1.en.md)

- Gemini claims and delivers assignments through GemBridge with `workflow_chase_encargos` (Go companion 0.11.0, 50 tools): list → claim with atomic lease → heartbeat → deliver with evidence.
- Chase verifies on its own when listing assignments, 0 tokens, no messenger.
- Without GemBridge, Chase stays 100% local.

## [0.14.0] — Chase 0.14.0 — Deterministic planning and execution engine

Nota completa / Full note: [docs/version-0.14.0.en.md](docs/version-0.14.0.en.md)


## [0.13.0] — Chase 0.13.0 — Master catalog of 120 tools

Nota completa / Full note: [docs/version-0.13.0.en.md](docs/version-0.13.0.en.md)


## [0.12.0] — Chase 0.12.0 — Universal tools

Nota completa / Full note: [docs/version-0.12.0.en.md](docs/version-0.12.0.en.md)


## [0.10.4] — Chase 0.10.4

Nota completa / Full note: [docs/version-0.10.4.en.md](docs/version-0.10.4.en.md)


## [0.10.3] — Chase 0.10.3

Nota completa / Full note: [docs/version-0.10.3.en.md](docs/version-0.10.3.en.md)


## [0.10.2] — Chase 0.10.2

Nota completa / Full note: [docs/version-0.10.2.en.md](docs/version-0.10.2.en.md)


## [0.10.0] — Chase v0.10.0

Nota completa / Full note: [docs/version-0.10.0.en.md](docs/version-0.10.0.en.md)


## [0.9.1] — Chase v0.9.1 — stable patch

Nota completa / Full note: [docs/version-0.9.1.en.md](docs/version-0.9.1.en.md)

- **Spanish totals without float noise**: a total like 23.038.519,10 no longer prints as "23.038.519,1000000015". Spanish formatting uses the exact short form, dot-grouped thousands and comma decimals, including the savings report (1.234.567 tokens; English 1,234,567).
- **Loan insurance never ignored**: "seguro de vida de 15000 COP mensual" (fixed) or "seguro de 0.05% mensual sobre el saldo" (declining) enter the chain with total insurance, payment with insurance and total paid with insurance.
- **Delegated turns in the measurement**: turns handed to another agent (delegate/GemBridge) are counted apart in the 14-day report; never as 0-token turns or avoided cost.
- **Secret-safe `.gitignore`**: `.env`, `.env.*` and `*.env` are ignored; only the `.env.example` template is committed.

## [0.9.0] — Chase v0.9.0 — stable release

Nota completa / Full note: [docs/version-0.9.0.en.md](docs/version-0.9.0.en.md)

- **Multi-step chaining at 0 tokens** ([encadenamiento-multi-paso.en.md](docs/encadenamiento-multi-paso.en.md)): the serious problems that used to score 0/25 without a model — finance, regression/statistics and dosing/coffee — are now solved inside the binary, with no model and no network, numbered steps, formulas with…
- **Local semantic memory and first folder in 2 minutes** ([memoria-semantica-primera-carpeta.en.md](docs/memoria-semantica-primera-carpeta.en.md)): "my first folder is ~/Books" indexes recursively with SHA-256 dedup and "search fertilizer in my folder" answers with citations by file and page/chapter/sheet. Hybrid search…
- **Real 14-day savings measurement** ([medicion-ahorro.en.md](docs/medicion-ahorro.en.md)): the local ledger separates provider-measured spend, answered turns and estimated avoided cost with its declared baseline. Ask in natural language ("14-day savings report"), tap the APK button, or run `chase -usage-days 14`. A…
- **Native voice and OCR on Android** ([voz-ocr-android.en.md](docs/voz-ocr-android.en.md)): dictation with the system recognizer, local text-to-speech and on-device Tesseract 5 Spanish OCR, with owner confirmation before any action. In this stable release the OCR payload ships inside the APK: the release workflow…

## [0.8.0] — Chase v0.8.0 — stable release

Nota completa / Full note: [docs/version-0.8.0.en.md](docs/version-0.8.0.en.md)

- 17 embedded local Go tools at 0 tokens: calculator, conversions with coffee arroba and carga, dates, percentage, interest, planting density, fertilizer dose, rule of three, average, text, hash, UUID, password, JSON, base64 and URL. Say "tools" and Chase lists the catalog.
- Tool-first router: local tool first, then cited web, then model. Frequent work burns no tokens.
- Perplexity-style citations by default, with a deterministic gate blocking invented or missing citations, and a "sources only: <topic>" mode at 0 tokens.
- Hardening: system/user anti-injection fencing, truncation as a retryable failure and automatic fallback chain to the next cheapest model.
- Platforms without wearing Android down: APK limits are documented honestly without imposing them on Linux, Mac, Windows or Termux. Universal mobile challenge with future iPhone and no Google Play dependency; file size does not matter, token budget does.

## [0.7.0] — Chase v0.7.0 — stable release

Nota completa / Full note: [docs/version-0.7.0.en.md](docs/version-0.7.0.en.md)

- Full reminders with snooze, recurrences, and a morning summary, built on the safe no-shell scheduler.
- A notes, lists, and tasks vault separate from episodic memory, with replacement by entity and explicit deletion.
- Economical voice notes on Telegram and WhatsApp, with limits checked before download and one configurable transcription.
- Keyless weather, deduplicated RSS headlines, and the official USD exchange rate (TRM), cited with source and time.
- In-binary reading of CSV, XLSX, ODS, DOCX, ODT, and JSON files, with a summary card and totals at 0 tokens.
- Atomic state with locks and `schema_version`, per-chat ledger, indirect prompt-injection defenses, staged PDF reading with BM25, and fallback with backoff and a circuit breaker.
