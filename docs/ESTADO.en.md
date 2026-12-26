# Chase's current status: tools and citations

[Español](ESTADO.md) · [English](ESTADO.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

An honest snapshot of Chase today: which tools already live in the
binary, which ones cite external sources and how, and what is still
pending. This document announces nothing that does not exist: "in
the binary" means the code lives in an `internal/` package with
tests; everything else is marked pending or candidate. Background
design: [herramientas-locales.en.md](herramientas-locales.en.md) ·
platforms: [plataformas.en.md](plataformas.en.md) · mini operating
system: [sistema-operativo-chase.en.md](sistema-operativo-chase.en.md).

## Version and base

- **Code version 0.73** (installers per stable release), tested with `go vet`, `go test ./...`
  and a `-dry` run in CI. Notes: [version-0.73.en.md](version-0.73.en.md). The version lives in `internal/buildinfo`
  (`Version = "0.73"`); this page must match that value, and
  `go run ./tools/checkversion` enforces it in CI.
- **20-module pure-Go wave wired and attachment secret guard (0.73)**: `sparkline-svg`, `area-svg`, `mann-whitney`, `saas-nrr`, `van-tir`, `var-paper` (analysis/paper only), and `pine-plantilla` (`bollinger`/`macd`/`donchian`/`supertrend` + v5 validator); `CheckAttachableText` in `crear_pdf`; `salidasTTLFromEnv()` (`CHASE_OUTPUT_TTL_DAYS`) in `carpetaSalidas()`. Real count: 163 entries / 282 local invocable names at 0 tokens. Notes: [version-0.73.en.md](version-0.73.en.md).
- **Real office suite, embedded PDF charts, persistent RAG and 105-improvement roadmap (0.72)**: new `crear_pdf` (with `GRAFICO:` directive via `internal/graficos` → JPEG), `crear_word` (`.docx`) and `crear_pptx` (`.pptx`) tools attached via `a.pendingFiles`; no-false-refusal regression test; automatic TTL cleanup of `<Cerebro>/salidas` (`salidas_gc.go`); `semsearch.LocalStore` wired into the agent (`rag-store.jsonl`); `AdaptiveBatchWorkers(ramMiB, cpus)` in `internal/tools/parallel_batch.go`; aligned PDF safety constants (`internal/documentos/pdf/limits_unify.go`); and roadmap in [100-mejoras-proxima-generacion.md](100-mejoras-proxima-generacion.md). Notes: [version-0.72.en.md](version-0.72.en.md).
- **Local+API hybrid and own auxiliaries (0.71)**: daily work runs on the downloaded local model at 0 cost and the paid API stays as strong tier and first fallback (`CHASE_HYBRID=local-api`); installing the local model also downloads the own auxiliary pack (~360 MB: Nomic embeddings, Whisper small transcription, Piper es speech, MS MARCO rerank in `auxiliares/`), embeddings starts on its own engine and `/status` declares hybrid mode and the disk-measured pack. Download with real progress: "como vam" variants, atomic state with freshness/speed/ETA, anti-duplicate, one-minute heartbeat and its own 6-hour deadline. Notes: [version-0.71.en.md](version-0.71.en.md).
- **Ten pure-Go 0-token fronts (0.70)**: reinforced self-improvement, concurrent persistent RAG, `fuzzy-match`, `simhash-dup`, `extraer-claves`, `json-patch`, `grafico-svg` with scatter, `walkforward-paper` (analysis only), `cola-mmc` and `html-a-md`; real count 156 entries / 275 local invocable names. Notes: [version-0.70.en.md](version-0.70.en.md).
- **115 pure-Go modules wired, safe `ejecutar_modulo` allowlist, standard image/video flow, pure-Go CI gates & Android/Termux alignment (0.69)**: `internal/modulos` exposes 115 real commands (`chase modulos`), shrinking `scripts/paquetes-experimentales.txt` from 117 down to 2 test-only packages (`internal/datosgis`, `internal/fakemodel`). The LLM tool `ejecutar_modulo` uses `modulos.RunSafe` (pure-compute allowlist: no disk reads, network/SSRF, `storage-gc`, or WASM execution). `internal/model/media_flow.go` and `internal/agent/media_gen.go` complete standard (non-explicit) image/video generation with job polling, bounded downloads, and SHA-256 receipts. CI gates migrated to pure Go (`tools/checkreach`, `tools/checkversion`). Fixed date-bomb in `TestPruebas1000NaturalForms`, 7 `golangci-lint` issues in `internal/modulos`, and added the 6 new subcommands to `normalizeArgs`/`reorderModeAfterFlags` for Termux/APK. Notes: [version-0.69.en.md](version-0.69.en.md).
- **Hybrid RRF+MMR rerank, calibrated decision engine, Perplexity-style citations, 100 philosophy improvements, zero-AI tools, usage-based self-improvement, 8 MCP presets and 30 skills (0.68)**: `internal/semsearch` (`RerankHybridMMR`, `Decide`), web synthesis with up to 5 domain-tagged sources `[1]..[5]` and citation validation; `internal/agent/sin_ia_tools.go` (`/sinia`, `rerank:`, `decidir:`, `/idioma`, secrets/PII/URL/honesty/brake/repomap/fastfind/git); `internal/automejora/aprendizaje_uso.go` (redacted `uso.json` with thresholds and approval-gated proposals); `internal/connectors/presets.go` (8 disabled-by-default MCP templates without secrets); 30 embedded skills; `chase filosofia`, `chase config`, `chase repomap`, `chase patch preview|apply|rollback`, `chase compact`; desktop CSP nonce, HttpOnly SameSite=Strict cookie, SSE `/api/chat/stream` and `p50`/`p95` traces. Notes: [version-0.68.en.md](version-0.68.en.md).
- **Evidence guardians (0.67, M-556/M-560)**: own Go `internal/guardianes`, `/guardianes` command (35 commands), lease heartbeat with unknown state, evidence gate with canary, judge against the real log, QA with regression, no auto-approval, quota freshness and confirmed learning; ten license-checked repos, none installed. Notes: [version-0.67.en.md](version-0.67.en.md).
- **Safe network and audit gate (0.66, M-545)**: own Go `internal/redsegura`, `/redsegura` command, declared reputation, fail-closed, patrol, expiring quotas and seven-candidate gate; no third-party proxy or multi-account. Notes: [version-0.67.en.md](version-0.67.en.md).
- **One-step OpenRouter auxiliaries and per-class local models (0.62, M-437)**: adding the OpenRouter API is enough for Chase to discover the full catalog, propose the cheap, balanced and quality option per class, and with `/model auxiliares activar` configure the balanced package (embeddings, rerank, decision, transcription, voice, image, video generation, vision, video and audio decision) from the real catalog, with a declared US$5 monthly cap, an auditable log without text or keys, and a privacy gate that never lets credentials or sensitive data reach an auxiliary; without an API, Chase stays in local mode. The same classes can run on the user's machine with per-class downloadable models from Hugging Face, only with confirmation, verified license, exact size and checked SHA-256, with optional external engines and never CGO in the binary. Notes: [version-0.62.en.md](version-0.62.en.md).
- **Closing the audit delta (0.60, M-398)**: anti-CSRF `Origin`/`Sec-Fetch` guard with capped bodies in the local web panel, allowlisted key-free environment for llama.cpp, strict Bearer with no listener/stream leaks in the desktop API, Hugging Face GGUFs without a SHA-256 fail closed, Go scripts with `GOTOOLCHAIN=local`, and the updater Ed25519 verifier as design with no private key. Notes: [version-0.60.en.md](version-0.60.en.md).
- **Gemini audit hardening (0.59, M-393)**: allowlisted shell with no symlink or flag-path escape, subprocess output bounded during execution, WASM plugins that die with the timeout, Hugging Face preserving repo/GGUF file case, CI taking the Go version from `go.mod`, and the `-race` gate widened to `agentico`, `desktop`, `fuentemodelo`, `localmodel`, `wasmplugin`, `budget` and `cmd/chase`. Notes: [version-0.59.en.md](version-0.59.en.md).
- **Model sources and agentic layer without tool-calling (0.58, M-386)**: the user chooses automatic based on the machine, Hugging Face with the license shown before downloading the GGUF and no mandatory token, detected Ollama or llama.cpp without embedding an engine or preloading, an API by pasting a key, or deterministic mode; and a model without agentic capabilities still works because it proposes text and Chase executes in Go with a deterministic planner, allowlist, approval, bounded goroutines, authorized scoped scripts, verification and retry. Surfaces: `chase modelo ayuda`, chat phrases, the Chase Desktop selector (`/api/modelo/fuentes`, `/api/modelo/fuente`) and the `modelo` block in `chase doctor --json` for ChaseOS and the assistant. Notes: [version-0.58.en.md](version-0.58.en.md).
- **Additional safe GitHub harvest P0/P1 (0.57, M-386)**: `internal/cosechagithub` in pure Go with only the standard library, no copied code and no new dependencies: allowlisted MCP with single-use per-tool approval, isolated MCP catalog by license and permissions, local BM25 memory exportable to Markdown with secret scanning, reviewable proposals and a relation graph, peso-budget gateway with cache and cost failover, approved browser plan that never evades walls complementing Lightpanda, CGO-free JSONL store as the declared equivalent pattern to SQLite, authorized-folder watching with debounce, snapshot with hash manifest and undo, keyring references without plaintext, capped backoff, resumable declarative automations, tool limits, optional Ollama/LocalAI detection, light local panel, independent verifier, reversible context compression and terminal forms. Surfaces: `chase cosecha ayuda`, `chase doctor --json` as the self-test ChaseOS and the showcase can verify, and `/api/cosecha/doctor` in Chase Desktop sharing `CHASE_COSECHA_DIR`. Honest note: CGO-free SQLite, chromedp, go-git, keyring and Charm TUI do not enter as dependencies; their safe patterns do, and the report's rejected items stay out.
- **Safe file explorer (0.53)**: RustyFiles audit patterns reimplemented in Go (`internal/archivos`, standard library only) with `chase archivos` subcommand: cancellable paged enumeration, bounded previews without following links, read-only ZIP/tar with escape/link/bomb defenses, copy/move with plan, conflicts, receipt and hash, quarantine/restore with manifest, bulk rename with preview and undo, name search with declared coverage, and effect records. It does not copy Rust/GPUI or enable Ferry. Notes: [version-0.52.en.md](version-0.52.en.md).
- **App button pruning (0.47)**: from the owner's screenshot (repeated welcome screen and “Failed to fetch”): main screen with six controls (☰, New chat, Panel, Dictate, Photo/Attach, Send) and everything else in a single list inside ☰; static buttons 139→84 (76 served with a provider configured). Duplicates and misleading buttons removed (📊 Status that opened Budget, CARDS showcase grid with unconfirmed Restart, quick accesses, mobile Sections, native field-capture and brake-tray duplicates); Notes merged into Memory; Graph/Connectors under Settings and Tools/Files/Budget in the Center; desktop keeps the Ctrl+K palette. The “Start now, no key” welcome is no longer injected when a provider is configured and the “already seen” flag persists on the server (`<brain>/.chase/primer-exito.json`), not in localStorage. A network failure no longer prints the raw English error: human message “Chase is restarting…”, automatic retry only on idempotent reads, and a Retry button. Honest: not yet tested on the real Reno7 and ChaseOS remains at 0.39. Notes: [version-0.47.en.md](version-0.47.en.md).
- **Model-switch fix (0.51)**: from Lucas's live report (2026-12-22 12:59, he typed "gpt-6.3-astra" on Telegram, Chase announced "saved in chase.env and active right away" and /model showed it as daily and strong, yet the next answer called glm-5.3-flash and the fallback notice named that as primary). Root proven on the server: each channel is a process with its own in-memory client and the choice was saved to ./chase.env relative to each service's working directory, while startup loads the systemd environment and that file never overrides an already-set variable; on restart or channel switch the engine fell back to the environment model. Now the owner's choice (daily, strong and auxiliaries) lives in one shared state `modelo-actual.json` (`CHASE_MODEL_STATE` or next to the ledger) that every channel reads before each turn and at startup: switching model in one channel governs the next call in all of them, with no restart, and survives restarts. /model and /status show the effective model and its source; a choice saved for another base is ignored and declared; the fallback notice names the real chosen primary, even when it was cooling down. Exact-case regression across channels and after restart. Honest: server WhatsApp still runs `allowlist=0 numeros` (fail-closed, known state), ChaseOS reached 0.49 and this fix enters on its next pass, not yet tested on the real Reno7. Notes: [version-0.51.en.md](version-0.51.en.md).
- **Fix for the silently spinning loop (0.50)**: from Lucas's live report (2026-12-22, "chase is not answering"): one Telegram turn requested `estado_chase` 19 times with varying arguments over ~51 s of silence summing 90,021 input tokens, because the anti-loop guard only caught the exact call. Now the same tool runs at most four times per turn for status tools (six otherwise, eight for source reading, parallel batches counting whole), three hard errors in a row cut the loop, and both cases demand a final synthesis with the evidence and the gap declared; no cut (budget, deadline, failure, invalid JSON, max steps) delivers the raw tool JSON; Telegram renews "typing…" every 4 s while the turn works. Exact-case regression included. Honest: server WhatsApp still runs `allowlist=0 numeros` (fail-closed, known state), ChaseOS reached 0.49 and this fix enters on its next pass, not yet tested on the real Reno7. Notes: [version-0.50.en.md](version-0.50.en.md).
- **TOON, Rustyard and the performance harvest (0.49)**: Lucas's request (2026-12-22, "both with both, let's improve Chase" plus RTK, Headroom, Caveman and Context Mode). `internal/toon` encodes and decodes TOON (spec v4.4) in Go with only the standard library —inline, tabular, keyed tabular, uniform nested groups, quoting only when needed, lossless JSON round trip— as a prompt layer: web results and sessions go to the model as TOON only when smaller than compact JSON (home-measured: prices 539→288 bytes, ledger 524→289, diagnostics 303→149) and JSON stays in APIs, storage and contracts. `internal/rustyard` searches and compares Rust alternatives read-only and installs only with the owner's exact phrase naming the app, never through the model tool, with the uncertain-effects registry and the governed `mcp-rustyard` MCP template with no duplicated client; when the CLI is missing it explains in plain words without installing it on its own. `internal/compresion` compresses output per family (tests, git, logs, builds) with intact exit code, declared omission, bypass and recoverable original, processes large outputs in isolated context with summary and pointer, applies internal-only concision (complete sentences with Lucas) and sums the "gain" board with home measurements only; large tool-loop observations are compressed before entering the context. Surfaces: `/toon`, `/rustyard` and `/gain` (32 commands), closed phrases, CLI `chase toon|rustyard|gain|comprimir` and model tools. Honest: not yet tested on the real Reno7, Rustyard requires its CLI installed and ChaseOS remains at 0.39 until its front. Notes: [version-0.49.en.md](version-0.49.en.md) · [toon-rustyard-rendimiento.en.md](toon-rustyard-rendimiento.en.md).
- **Scheduled autonomous learning (0.48)**: `internal/aprendizaje` package (Lucas's request, 2026-12-22): daily search at 08:00 and 20:00 and a 22:00 report in the owner's timezone (default America/Bogota), eight Muse topics in Spanish, English, Chinese and Japanese, a real 12-hour window (official X API with `start_time` when a token exists; web with date filtering and undated items unverified, never news), duplicate/ad/already-mastered filtering, reading the original and up to two external links at destination, a categorized knowledge base with link, date, function, method and state, update notices, proposed skills quarantined with nothing installed and installs only with owner confirmation. Surfaces: `/aprendizaje` in the central registry (29 commands, owner only), closed phrases, `chase aprendizaje` CLI and a read-only model tool. Honest: without the X API, X itself may not be visible and some findings are web mirrors, comments only count if the page carries them, not yet tested on the real Reno7 and ChaseOS remains at 0.39. Notes: [version-0.48.en.md](version-0.48.en.md) · [aprendizaje-autonomo.en.md](aprendizaje-autonomo.en.md).
- **Independent verifier (0.46)**: Canary-style `internal/verificador` package (Lucas's design and prototype, 2026-12-22): JSON case contract with the original request, producer different from verifier (same person means `fail`), deterministic zero-token criteria by delivery type (file/text contains and not-contains, JSON, PDF, Excel, recalculated number, URL read at destination, human gate), artifacts with hash, claim without evidence blocks, external effect without receipt blocks, secret blocks without showing the value, `pass`/`fail`/`needs_human` verdicts, at most two automatic correction rounds and the third goes to the person, hashed report saved next to the case and cache by case hash. The adversarial model is an optional interface, off by default: it can block, never approve over a deterministic failure. Surfaces: CLI `chase verificar <caso.json>` (exit 0/1/3) and `chase verificar ejemplo`, `/verificar` command in the central registry (28 commands) and model tool `herramienta_verificador`. Honest limits: PDF page counting is approximate by markers, the adversarial model layer is not wired to a provider by default and ChaseOS remains at 0.39. Notes: [version-0.46.en.md](version-0.46.en.md) · [verificador-independiente.en.md](verificador-independiente.en.md).
- **Phone boost (0.45, Front D)**: heavy work offloads to the owner's own server (`internal/potencia`, compatible API with idempotency, no token leakage) and with no signal/server queues offline instead of choking the phone; storage relief with preview and move-to-trash only on an exact phrase, never permanent deletion; verified ColorOS guide (0.5×, 90 Hz, virtual RAM, unrestricted battery) and a “potencia estado” board with real traffic lights. Surfaces `/potencia`, owner phrases and CLI `chase potencia`. Honest limits: without a special permission other apps are not slept, the real Reno7 test is still owed and ChaseOS remains at 0.39. Notes: [version-0.45.en.md](version-0.45.en.md) · [potencia-celular.en.md](potencia-celular.en.md).
- **Hardening: deadlines that cancel and uncertain effects (0.44)**: the turn context travels end to end and the mission queue really cancels on expiry (slot not recycled until confirmed exit, counted orphans with a hard cap; `context.Background` in `internal/agent` 46→4); swarm with a global deadline, `paralelo` with its own clone and panic recovery, `boundedModelCall` with a parent and a single-owner model client. Durable registry of uncertain effects (`internal/efectos`, WAL with fsync): every SMS, call, Telegram/WhatsApp message, scriptlet, MCP/CLI call or order (Binance with native key and authoritative probe) is recorded before dispatch; ambiguous outcomes are not blindly repeated, they go to visible quarantine the owner resolves with an exact phrase (`chase efectos`); `Store.Resume()` no longer returns external steps to pending without consulting the registry. Channels with backpressure and per-message recovery, context-free subprocesses 15→0, HTTP timeouts/semaphore, downloads with context and lock, scheduler lease and inbox WAL pruning. Honest limits: cancellation is cooperative (whatever ignores its context stays as a counted orphan), without a probe at the destination ambiguous outcomes wait for the owner's exact phrase, nothing validated on real hardware yet (Reno7 with no signal, Xbox, Linux+Telegram) and ChaseOS remains at 0.39. Notes: [version-0.44.en.md](version-0.44.en.md) · [efectos-inciertos.en.md](efectos-inciertos.en.md).
- **APK↔Termux proven on a real phone (0.43)**: Lucas installed the 0.43 APK on his OPPO Reno7 on 2026-12-21 and confirmed it worked: it imported his Gemini configuration from Termux and entered with a model. The APK works with and without Termux; granting RUN_COMMAND imports and restarts; "Importar configuración de Termux" button with a declared result. Notes: [version-0.43.en.md](version-0.43.en.md) · guide [apk-termux.en.md](apk-termux.en.md).
- **Termux update and phone care (0.40)**: `/update` on Termux installs to
  the writable `$PREFIX/bin/chase` path, never next to `linker64` or into
  system paths, and its message invents neither systemd nor sudo; «mejor mi
  celular» and «hazte cargo del celular» enter the deterministic zero-token
  diagnostic with daily-care activation; an «⬇ Buscar y aplicar
  actualizaciones» button in the APK downloads `Chase.apk`, verifies its
  SHA-256 against `SHA256SUMS.txt` and launches the Android installer for
  the owner to confirm.
- **Hybrid field mode and visual door (0.39)**: offline hybrid field mode
  on every surface (local first, fall to the field keeping context,
  idempotent queue syncing on reconnect), Termux at maximum and the APK
  wired to Termux, termuxbridge with atomic single-use approvals, 25
  embedded skills with a `/skills` catalog, the governed Harness2 recursive
  harness in quarantine, a local webui panel with three-step onboarding,
  chat/diff/approvals/maintenance views, one-click launchers and
  `START_HERE.md`; Chase Xbox in Developer Mode and `/api` repaired as the
  connection block. Generic router over the whole live provider catalog,
  never limited to two names. From Gemini only what does not destroy Chase
  entered: everything additive and contrasted.
- **jcode RAM adoption (0.38), reconciled onto 0.37 losing no front**: single
  multi-channel daemon (`chase daemon`, `deploy/chase-daemon.service`; **not
  activated in production** in this version, the classic modes stay), atomic
  cerebro with debounced refresh, soft `GOMEMLIMIT` with `FreeOSMemory` after
  peaks and idle, idle hibernation of derived caches, copy-free immutables in
  the tool loop, declared ceilings at the source, lazy skills/catalog/local
  engine, and a PSS benchmark gated in CI. Measured against the 0.30 baseline:
  post-table PSS for 200k×8 351,092 → 36,516 KiB (−89.6%); daemon −29.5% vs two
  processes; idle with 200 skills −23.9%; the peak does not drop, by design.
  Installers and ISO redeployed in 0.39 by the owner's authorization.
- **A single Go binary, standard library plus one versioned
  dependency of the author's own** (`github.com/iglm/lectura-web-universal`
  in `go.mod`), no Python. On Android the same binary is embedded in the APK as
  `libchase.so` (arm64-v8a); there is no second implementation.
- **Recommended provider OpenRouter** (`https://openrouter.ai/api/v1`, OpenAI-compatible),
  daily model `openrouter/auto`, with an automatic fallback chain
  (`CHASE_FALLBACK_MODELS`, `CHASE_FALLBACKS`). Provider dropdown in
  setup/Android: OpenRouter, local 9Router, OmniRouter.app, Google,
  OpenAI, Groq, Together, DeepSeek, Mistral, xAI, local OmniRoute,
  LiteLLM, Ollama Cloud/local, LM Studio and other compatible APIs
  ([proveedores.en.md](proveedores.en.md)). Google is only a
  compatibility option; OpenRouter stays recommended and grey-area platforms are not recommended.
- **With no model key, Chase still works**: deterministic + memory,
  0 tokens. Hard per-turn and per-day budget, JSONL ledger that
  never stores question text, fail-closed.
- **Channels ready:** CLI, APK with the same desktop interface
  adapted to a phone, Telegram (long polling, owner-approved
  pairing), safe cron
  with no shell. Optional GemBridge/Gemini for large tasks; without
  it, Chase stays complete.

## Tools in the binary today

Tool-first router: a clear natural intent is resolved by a local
tool **before** any prompt exists; the model enters only for
open-ended questions or synthesis, under budget and with the sources
the tool already cited. Everything in this table costs 0 tokens
except where declared otherwise.

| Category | What it does today | Package |
|---|---|---|
| Time and status | Time, date, greeting by hour, identity and real model, `/status`, budget and today's spend | `internal/router`, `internal/budget` |
| Cerebro memory | `MEMORY.md` index <10 KB + topics + dailies + handoff + letter; BM25 search with a relevance gate (only snippets that fit the budget); memory never contaminates greetings or unrelated questions | `internal/memory`, `internal/packer` |
| Thread and long text | Latest thread artifacts ("and that?" at 0 tokens), long text split into chunks under budget, natural intent with no commands to learn | `internal/session`, `internal/agent` |
| Notes, lists and tasks | Notes/facts vault with clean replacement (active/replaced/archived), quick lists, flat tasks; "forget about…" archives | `internal/notes` |
| Reminders and cron | ES/EN temporal parser ("tomorrow at 7", "every Monday", "business days"), snooze ("in half an hour", "done"), morning summary, `.ics` export, validated cron with no shell (a job cannot schedule another) | `internal/remind`, `internal/schedule` |
| Files and documents | Staged PDF card and reading with word search; CSV/TSV/XLSX/ODS/DOCX/ODT/TXT/MD/HTML/JSON read from the binary (ZIP+XML), with sheets, columns, rows and totals/averages | `internal/pdfread`, `internal/office` |
| Cited daily information | Open-Meteo weather with no key (45-minute cache), deduplicated RSS/Atom headlines, official TRM from datos.gov.co | `internal/daily` |
| Web and links | Public link reading (metadata first, lectura-web-universal engine), DuckDuckGo Lite + Wikipedia search with no key, on by default in the APK, optional own SearXNG/Brave/Tavily, official X/Facebook | `internal/web`, `internal/social` |
| Calculation and conversion | Safe calculator (no shell, no eval), percentages, simple/compound interest, unit conversion including arroba = 12.5 kg, coffee carga = 125 kg and fanegada = 6,400 m², planting density, fertilizer dose, dates and deadlines | `internal/tools` |
| Local text and utilities | Text counting and utilities, SHA-256, UUIDs, generated passwords, JSON, Base64, URL encoding — all local, no network, no disk | `internal/tools` |
| Voice | Voice-note validation (max 5 MiB / 3 min) and **one** declared transcription (it uses an STT model, stated up front); the resulting text enters the 0-token router. "I understood: …" echo | `internal/voice`, `android/` |
| Savings measurement | Ledger with turns + provider spend (failed attempts included; marked estimate when the API is silent), real 14-day report in natural language/CLI/APK button, estimated avoidance with declared baseline and partial coverage declared | `internal/budget`, `internal/agent` |
| On-device OCR | Photo via picker/share, Spanish Tesseract loaded only when its AAR is bundled (payload for the next stable release); without the engine it is declared and the photo never leaves the phone. Owner-confirmed text, save-as-note at 0 tokens | `android/` |
| Backup and portability | "Back up my data" → readable zip (memory, notes, reminders; **never secrets**); `.ics`/`.csv`/`.md` exports | daily use, see [uso-diario.en.md](uso-diario.en.md) |
| Security and state | Atomic state with locks and 0600 permissions, anti-injection (external data fenced as untrusted), anti-SSRF, fail-closed allowlist, expiring pairing, circuit-breaker fallback | `internal/statefile`, `internal/agent`, `internal/model` |
| Optional delegation | Large tasks to Gemini via GemBridge with lease and evidence-based verification; optional, never required | `internal/delegate`, `internal/gembridge` |
| Graph and semantic memory | Cerebro interconnection graph ("grafo", "vecinos de…") and local semantic search with turbovec-companion and BM25 fallback, 0 tokens | `internal/graph`, `internal/semsearch` |
| Safe Binance and trading | Read-only Binance Spot + `binance_order_test` (never executes real money, withdrawals never); trading/TA engine with risk and safe MT4/MT5 bridge | `internal/binance`, `internal/trading` |
| Local casework | "expediente/cronología/plazos/evidencias/contradicciones … en /path" over an authorized folder, file:line sources, no link escapes, 0 tokens | `internal/casework`, `internal/agent` |
| Queue, research, continuity, evidence | Invocable S/M/L queue ("cola de misiones", "agrega misión S…"), "verifica doi…" never citing from memory, "estado de continuidad" without dumping content, "hash de /path" SHA-256 | `internal/missionqueue`, `internal/research`, `internal/recovery`, `internal/opsverify` |

## Citations: how Chase answers when the data comes from outside

House rule: **without a citation, the data is not presented as
fact.** Every tool that brings in external data answers saying where
the data came from and as of when, like a good extensionist.

- **Weather:** "Source: Open-Meteo, data as of 10:15,
  America/Bogota", distinguishing observation from forecast; if it
  comes from cache, the cache age is declared.
- **Headlines:** outlet (feed source or domain), time in
  America/Bogota, and a link for every headline used.
- **TRM:** datos.gov.co source (official TRM) with its effective
  date, and the honest clarification that it is the daily reference
  rate, **not** a live market or exchange-house price.
- **Web and links:** title and link for every result used; link
  reading cites the page read. In local documents, file and page —
  or sheet/row where applicable — are cited.
- **Memory and notes:** "what did I tell you about the wifi" answers
  citing the date it was saved; what Chase stores says where it came
  from.
- **Synthesis does not erase the citation:** if the model summarizes
  what the tool brought, the sources travel with the summary. The
  model cannot turn cited data into its own claim or add figures
  without a source.
- **No live source, declared:** "I could not check X right now" is
  worth more than a plausible number. A citation, date or link is
  never invented; a tool failure is a declared failure, not model
  filler.

## Pending and honest limits

- **Write tools with per-piece approval**
  (sending to third parties, spending, publishing): declared pending,
  not announced as done.
- **Full session compaction:** pending; today the short thread and
  its artifacts cover the frequent cases.
- **24/7 bot from the phone alone: not promised.** The `dataSync`
  foreground service caps at 6 h/24 h on Android 15+; permanent
  presence lives on a machine that stays on. Background redesign and
  Play debt (target API 36, 16 KB pages) in
  [sistema-operativo-chase.en.md](sistema-operativo-chase.en.md).
- **No rebuild per change:** new tools accumulate and get tested
  (`go vet`, `go test ./...`, CI verifies the APK), but installers
  and APK are packaged only per stable release, with published
  SHA-256.
- **What does not enter, on purpose:** arbitrary shell, downloadable
  plugins or scripts, scraping with session cookies, mandatory
  vector databases, closed OAuth integrations as a requirement, and
  actions toward third parties without the owner's confirmation.

## How this status is verified

`go vet` and `go test ./...` green, a `-dry` run in CI, and APK
build verified in CI on every change to `android/`, `cmd/` or
`internal/`. Whoever produces does not approve their own work: no
capability is announced before it exists with code and tests, and
this page is updated in the same change as the tool that affects it,
in Spanish and English.
