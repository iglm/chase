# Changelog — Chase

## [0.43] — Granting the Termux permission imports and restarts (Reno7 case)

Lucas's third real test (2026-12-21): on 0.42 the doctor panel went all green after granting RUN_COMMAND, but the chat stayed degraded with no model and the Gemini API configured in Termux was not imported. Root cause proven in code: `onRequestPermissionsResult` ignored request code 7 (RUN_COMMAND) — granting the permission, on open or from the panel button, triggered neither import nor restart, and the startup import had run before the grant, failing silently with the degraded binary already alive. Also, the import button only lived on the startup screen that disappears once the interface loads, a stored but undecryptable key blocked import forever, and Gemini imported without a declared provider was discarded behind the keyless openrouter default. Now granting the permission imports and restarts the binary, every open with no own configuration and the permission already granted imports by itself declaring the result, returning from system Settings retries, there is a visible "Importar configuración de Termux" button in the Termux panel, in Configurar Chase and on the startup screen with a declared result (what it imported or which link was missing, no secrets), and Gemini alone rules as the google provider. Note: [docs/version-0.43.en.md](docs/version-0.43.en.md)

## [0.42] — The APK grabs Termux by itself and works with and without Termux

Lucas's second real test (2026-12-21): the APK did not grab Termux even with Termux installed, and without Termux it stayed trapped. Three broken links: the installer never enabled `allow-external-apps=true` (Termux ignored the RUN_COMMAND intent), the APK never requested the command permission by itself, and the import only accepted OpenRouter/CHASE/7API keys — Lucas had configured Gemini and it was discarded. Now the installer and Chase on Termux enable the bridge by themselves (idempotent and reversible), the APK requests the permission on open when Termux is installed and it has no configuration of its own, the import carries every provider-catalog key with its fallback and stores them encrypted without overwriting its own configuration, the imported provider is not overwritten with OpenRouter defaults, the error screen scrolls with always-visible buttons, and "/uodate" and bare "update" are recognized as /update. Note: [docs/version-0.42.en.md](docs/version-0.42.en.md)

## [0.41] — The APK opens and shares the Termux configuration

From Lucas's real test (2026-12-21): he configured Chase in Termux and the APK stayed in "Degraded mode: no model configured" without opening. Double root cause: the APK launches the embedded binary as `-cerebro <dir> -ledger <file> desktop` and the mode sat behind the flags, so "desktop" fell through as a chat message; and the APK and Termux live in different sandboxes, so the APK cannot read Termux's `chase.env`. Now a known subcommand after known flags is reordered to the front (exact APK regression), the APK imports the Termux configuration by itself through a fixed bridge command (`chase exportar-config-apk`, Java UI only, never via loopback) and stores it encrypted in the Keystore, and the error screen carries "Import Termux configuration" and "Configure Chase" buttons so it never traps the user. Note: [docs/version-0.41.en.md](docs/version-0.41.en.md)

## [0.40] — Termux update fixed, phone care and update button in the APK

From Lucas's real test on the Reno7 (2026-12-21): `/update` on Termux resolved the executable as `/apex/com.android.runtime/bin/linker64` and tried to back up into a read-only path; the destination is now `$PREFIX/bin/chase`, never a system path, and the Termux message invents neither systemd nor sudo. «Mejor mi celular» and «hazte cargo del celular» enter the deterministic zero-token diagnostic with daily-care activation. «⬇ Buscar y aplicar actualizaciones» button in the panel: in the APK it downloads `Chase.apk`, verifies its SHA-256 against `SHA256SUMS.txt` and launches the Android installer for the owner to confirm; on a computer it leaves `/update` ready. Note: [docs/version-0.40.en.md](docs/version-0.40.en.md)

## [0.39] — Offline hybrid field mode, Termux at maximum, skills, harness and visual door

Everything built on 2026-12-21 after 0.38, in one version with installers and ISO redeployed by Lucas's authorization: hybrid field mode on every surface (local first at zero tokens, local model with no signal, cloud when coverage returns, fall to the field keeping session context, idempotent offline queue that syncs by itself without duplicating), Termux at maximum with 40 capabilities and the APK wired to Termux through the official intent without destroying the app, termuxbridge with atomic single-use anti-replay approvals and NDJSON audit, shareinbox with a secret filter, docdiff with a contradiction detector, cost and latency telemetry that never blocks, localorch so a small local model can use every tool, and a generic router over the whole live provider catalog (never limited to OpenRouter and 7api). Skills: house pack 16 plus google/skills harvest 9 = 25 embedded with a selectable `/skills` catalog and real self-improvement with a chained registry. Governed recursive harness harvested from Harness2 (Propose–Probe–Compose, candidate in quarantine, activation requires the owner's word). Local webui panel on loopback with three-step onboarding, chat, diff, approvals and maintenance views with no raw JSON for the normal user, one-click launchers for Linux, Windows and Termux:Widget, `START_HERE.md` and an honest product guide. Chase Xbox for Developer Mode and `/api` repaired as the copy-ready connection block (the selector moved to `/provider`). From Gemini only what does not destroy Chase entered: 113 files added, 51 modified and zero deleted against the previous night's base. Honest: the real test on the Reno7 with no signal, on the Xbox console and the ISO on real hardware are still pending. Note: [docs/version-0.39.en.md](docs/version-0.39.en.md)

## [0.38] — jcode RAM adoption reconciled onto 0.37: single daemon and heap that returns

Reconciliation of the RAM adoption (born on 0.30 as another "0.31") onto the complete 0.37 tree, losing no front: waves 5-9, commands, management, tools, bare /model and the Excel live alongside the eight memory techniques. Single multi-channel daemon (`chase daemon`, `deploy/chase-daemon.service` unit) over one shared agent and cerebro, atomic cerebro with debounced refresh, soft `GOMEMLIMIT` on server/desktop too (512 MiB floor, 1/8 of RAM, 1 GiB ceiling; the owner's wins) with `FreeOSMemory` after peaks and idle, idle hibernation of derived caches, copy-free immutables in the tool loop, declared input/output ceilings at the source, lazy skills/catalog/local engine, and a reproducible PSS benchmark gated in CI. Measured (0.30 baseline vs the adoption): post-table PSS for 200k×8 from 351,092 to 36,516 KiB (−89.6%); daemon 24,632 KiB vs 34,960 KiB for two processes (−29.5%); idle with 200 skills from 39,724 to 30,224 KiB (−23.9%); the table peak does not drop, by design, so work is not punished. The daemon is not activated in production in this version. Installers and ISO await the owner's word, untouched. Note: [docs/version-0.38.en.md](docs/version-0.38.en.md)

## [0.37] — Reconciled tree: waves 5-9, commands, management, tools, bare /model and Excel in one main

Single coordinated repair: parallel fronts uploaded from stale bases and main lost waves 5-9 twice. The full tree is restored on the current HEAD without losing any front and the version grows coherently (two fronts had published as "0.36"). Includes the 0.33 red-CI fixes: management race across clones, memory hijacking the swarm, help missing the swarm section, and the battery against live network. Installers and ISO await the owner's word. Note: [docs/version-0.37.en.md](docs/version-0.37.en.md)

## [0.36] — Price Excel at the root and local-model HTTP 400 fixed

Closed order “create a price Excel for X and send it to me” executed by Go before the model: family reformulations, reading pages with no price in the snippet, real prices with source and link, attached .xlsx with declared gaps, never returning the task (exact V-Strom 250 parts regression). Qwen2.5 1.5B local HTTP 400: the engine started with 2048 context while the client paged for the RAM-declared window (up to 8192); engine and declaration now match, llama.cpp overflow is recognized to halve the budget, no native tools go to the local engine, the local profile wins over strong turns and escalation pages to the real window. /status names the last primary failure. Installers and ISO await the owner's word. Note: [docs/version-0.36.en.md](docs/version-0.36.en.md)

## [0.35] — /model accepts the bare number: "42" switches the model

Fix for the live failure on 2026-12-20: /model listed 44 models and Lucas replied just "42", but only "cambia de modelo" saved the pending choice, not /model itself, so the number went unclaimed. Now every model list saves that session's pending choice and the next turn accepts the bare number (daily), "fuerte 42" (strong) and the bare exact ID, applying live and persisting to chase.env without restarting; same for per-class auxiliary lists. With no pending list a loose number is never hijacked, another session cannot claim the choice, and out-of-range replies state the range and change nothing. Exact regression /model → 42. Note: [docs/version-0.35.en.md](docs/version-0.35.en.md)





## [0.34] — Real /status and /restart, full command set

One central command registry (`internal/comandos`, Hermes pattern) generating help, the Telegram menu (`setMyCommands`), the WhatsApp list and desktop slash templates/cards: 23 commands, closed orders also in plain words at 0 tokens before the model, without hijacking conversation. /restart truly restarts itself (exec, same PID on Unix/Termux/systemd/Docker; spawn on Windows) with a marker, thread/queue persistence and an "I'm back" notice in the same chat. /status with probed health; /doctor with real probes. Owner-only commands gated on Telegram/WhatsApp, silent in groups. Installers and ISO await the owner's word. Note: [docs/version-0.34.en.md](docs/version-0.34.en.md)
## [0.33] — Local tools strengthened: documented catalog, adversarial battery and discovery

Verified live inventory (128 entries, 120 master tools, 247 callable names) and per-tool documentation generated from the real catalog in [docs/herramientas-catalogo.en.md](docs/herramientas-catalogo.en.md) with a reproducible generator and `-check` gate. A 317-case adversarial battery caught and fixed 3 defects: conversational mentions with «del» hijacked and «suma de voluntades» claimed by the calculator; negative signs silently dropped in density/dose; quadratic amplification when formatting nested JSON, now bounded with declared truncation. Zero-token discovery upgrade: «herramientas» gives a category overview without dumping all 247, «ayuda <name>»/«cómo uso <name>» returns the card, «busca herramienta <topic>» finds by topic and near typos suggest without executing. Installers and ISO await the owner's word. Note: [docs/version-0.33.en.md](docs/version-0.33.en.md)

## [0.32] — General management: accounting, notes and coffee growers

Farm or any-business accounting, management notes and contacts/coffee growers in native standard-library Go (`internal/gestion`), in ordinary words at 0 tokens: «vendí café por 2 millones en el lote 3», «me deben 500 mil», «balance de este mes», «mis caficultores». Income/expenses by category and lot, receivables/payables with partial payments, accrual and cash balance, period flow, CSV/JSON export, contacts with farms/lots, visits and commitments, sha256 zip backup with validated restore. Local per-user data (owner local channels share; Telegram/WhatsApp isolate by principal), model tool `herramienta_gestion`, deterministic explicit-verb fallback that hijacks neither chat nor the notes vault, `gestion` catalog entry (128 entries, 247 names). No transaction delete/edit, declared. Installers and ISO await the owner's word. Note: [docs/version-0.32.en.md](docs/version-0.32.en.md)

## [0.31] — Waves 5 to 9: core, science, live field, data/GIS and gated autonomy

Joint declared closure, integrated in sequence 5→9 and verified per wave (vet, tests and race green per wave): 49 new standard-library-only Go packages in the single binary, general tools for every domain (Chase is for the planet; agriculture is one domain among many), Wasm only as a declared signed plasmid. Wave 5: multiuser RAG with user collections, citations and abstention, lazy BM25 store with RAM budget measured on the real binary. Wave 6: general statistics and science, MILP declared out. Wave 7: live field and perception, conditionals gate-only. Wave 8: general data/GIS/editorial, conditional gates. Wave 9: gated autonomy, real actuation impossible by construction. Fully wired: model tools in ordinary words, explicit family dispatch also without a model, catalog updated (132 entries, 251 names). Installers and ISO wait for the owner's word, untouched. Note: [docs/version-0.31.md](docs/version-0.31.md)

## [0.31] — Real /status and /restart, full command set

One central command registry (`internal/comandos`, Hermes pattern) generating help, the Telegram menu (`setMyCommands`), the WhatsApp list and desktop slash templates/cards: 23 commands, all also in exact plain words at 0 tokens before the model, without hijacking conversation. /restart truly restarts itself (exec, same PID on Unix/Termux/systemd/Docker; spawn on Windows) with a marker, thread/queue persistence and an "I'm back" notice in the same chat. /status with probed health: last real model failure, local engine probed, RAM, uptime, sessions, channels; /doctor with real probes. Owner-only commands gated on Telegram/WhatsApp, silent in groups. Installers and ISO await the owner's word. Note: [docs/version-0.31.en.md](docs/version-0.31.en.md)
## [0.30] — Waves 2, 3 and 4: 117 capabilities from Python to native Go

Documents, text/web, NLP/citations, network, formats, field, media/utilities, light ML, optimization and 15 new field/editorial capabilities, standard-library Go with parity against Python, wired as model tools and family dispatch (127 entries, 246 names). README rewritten in 10 languages. Installers and ISO await the owner's word. Note: [docs/version-0.30.en.md](docs/version-0.30.en.md)

## [0.29] — Data science without a model too: the fallback claims before degraded mode

Root fix for the live failure of 2026-12-20: with a model-less brain, "haz una prueba t: A: 10 12 11 13; B: 14 15 13 16" degraded at 0 tokens because the no-model branch in `answerInner` cut to declared degraded mode before reaching `cienciaDatosAnswer` in the cascade, even though the deterministic fallback already claimed in unit tests. Now, with no model or in degraded mode (reserve exhausted or local failure), the closed data-science fallback —explicit verb with complete data— claims before degraded mode; with a healthy model, model-first and `templateAllowed` rule untouched, and chat, opinion and verb-without-data are still not hijacked. Regression through the full door (`Answer` with no client) with the exact phrase and negatives. Note: [docs/version-0.29.md](docs/version-0.29.md)

## [0.28] — Local data science: inference, series, geo and charts

Wave 1 of data science integrated in Go at 0 tokens, with the model deciding and synthesizing and Go executing: new inferential statistics (`internal/estadistica`: Student/Welch/paired t-tests, ANOVA, chi-square, confidence intervals, multiple regression with p-values and t/F/chi-square distributions), time series (`internal/series`: daily/weekly/monthly resampling, seasonality and forecast intervals), hardened farm geo (`internal/geo`: anti-XXE gate with a 32 MiB cap, KML holes, GPX segments without jumps, elevation hysteresis and CheckPath migrated from fieldgeo, which is retired; soil IDW with SVG map and CSV), charts (`internal/graficos`: Tukey box plots, grouped bars and PNG with dimension caps; chartsvg's pie migrated and chartsvg is retired) and table missing-value handling ported into `internal/datatable` (tabla does not enter as a second engine: the rest already lived in datatable). Five discoverable model tools (`analizar_tabla`, `prueba_estadistica`, `serie_tiempo`, `geo_finca`, `graficar_datos`) with bounded summaries and PNG/SVG/CSV attachments, a narrow deterministic fallback behind the intent gate, and a `ciencia-datos` catalog entry (117 entries, 236 callable names). Note: [docs/version-0.28.md](docs/version-0.28.md)

## [0.27] — Deterministic «download it» before the model

The owner's formal local-model install order («descárgalo» after the `/api` offer, direct download and progress query) runs in the runtime before the model, so a model that does not invoke the tool cannot deny a real Chase capability. Regression test for the 2026-12-20 live failure and a fix for a weekday-dependent agenda test. Note: [docs/version-0.27.md](docs/version-0.27.md)

## [0.26] — Real Excel, /api selector, conversation that does not stall

From the real Telegram conversation: `crear_excel` tool with a true `.xlsx` (sheets, live formulas, attached in Telegram, no disguised CSV), no own censorship in file format, bounded provider-400 fallback and per-attempt deadline budget, heartbeats only on long missions, plain «no» closes without re-asking, voice-note retry, `/api` as a numbered provider selector with a RAM-based recommended local option and local auxiliaries (platform connection moved to `/conectar`), and local auxiliaries persisted when installing the local model from chat. Note: [docs/version-0.26.md](docs/version-0.26.md)

## [0.25] — jcode + OpenCode harvest and thoughts off by default

What the 0.24 audit proved had not landed is now in Go code with tests: from jcode (MIT, behaviour reimplemented) adaptive search trimming of lines already seen in the turn, stable prompt prefix first with cache-loss notice in the internal trace, and a per-session context ceiling with meter and compaction against it; from OpenCode (MIT) Plan/Build modes enforced in code (Plan denies writes), an allow/ask/deny permission matrix per tool and resource (secrets always denied, ask only for destructive actions without owner confirmation), a three-repeat anti-loop guard, and project AGENTS.md loaded by reference (path, hash and headings, never the whole body). Also, per Lucas Telegram capture, the thoughts block with trace, route and tokens is off by default: the internal trace only shows when the owner asks ("muestra tu razonamiento" or CHASE_SHOW_REASONING=1), and the improvement report follows the same rule. Note: [docs/version-0.25.md](docs/version-0.25.md)


## [0.24] — Hermes loop without destroying Chase

Behaviour harvest, no fork and no Go conversion: searchable session memory as a model tool (`buscar_sesiones`, evidence with provenance, never an answer by itself), reusable skills created and refined from conversation (`guardar_skill`), compact tool output (16,000 to 6,000 runes) and a permanent battery with Lucas real phrases. Note: [docs/version-0.24.md](docs/version-0.24.md)

## [0.23] — General document-flow structure with evidence

New discoverable `flujo_evidencia` tool: local inbox or pasted text, extraction with source, classification, differences, missing data without inventing, expirations, totals with evidence, Excel with live formulas, plain explanation, human approval and local privacy. Generic for any domain; not an accounting module and submits nothing to third parties. Synthetic 50-document seeded-error test green. Note: [docs/version-0.23.md](docs/version-0.23.md)

## [0.22] — Shared-client race fixed and release gate added

v0.21 shipped with CI red: `go vet` and `go test` green, but `go test -race` failing in two runs (TestSwarmMixedMemoryCalcDeterministic and TestDedupReinforced). Root cause from the Actions logs: one `model.Client` shared by swarm, filita and channels wrote its `Last*` fields unsynchronized on every call while other turns read them for the spend ledger and status. Fix without weakening assertions: `Last*` fields now sit under `lastMu`, every write goes through package helpers and every external read through `LastSnapshot()`; new concurrent test in `internal/model`. Mechanical gate: the test job in `release.yml` and `release-linux.yml` now also runs the `-race` subset (including `internal/model`, same as CI), and since build/publish depend on test, a release no longer ships with race red. Note: [docs/version-0.22.en.md](docs/version-0.22.en.md)

## [0.21] — More work for the model: the thread no longer hijacks a new question

Real failure evidenced by Lucas on 2026-12-19: after an adult conversation answered by the model, "how many exercises does Baldor's algebra have" was answered by local rules reciting the previous thread, and repeating the question made the recitation recursive without ever answering. Root cause: thread recall ran before the model, captured any question starting with "how many", and a single common word shared with the previous turn was enough. Fix plus full audit under Lucas's order to give the model more work: thread recall, the numbered-list commander, local identity, impossibility replies, the classifying fluid brain, local request rewriting, chat classification that hid tools, and the broad local-imperative fast path are demoted to no-model fallback or model-invokable tools; the fast path is now only a closed exact whitelist (explicit commands, pure arithmetic, bare DOI, ISO date, exact conversion, exact greetings/status/time) plus safety rules (secrets, fabricated evidence, danger, permissions). The model receives conversation, references, topic changes, factual questions, ambiguity, and irony verbatim, always sees the compact tool catalog, and decides by its own criterion whether to converse or invoke hands; notes and delegations join the invokable catalog. Measured with a permanent 30-turn battery: before, 14 of 30 turns reached the model (47%, 16 calls, about 1,920 approximate input tokens, max prompt 5,841 chars); after, 24 of 30 reach it (80%, 24 calls, about 2,880 approximate tokens, max prompt 5,708 chars, no context inflation). The remaining 6 local turns are exactly whitelist and safety. Note: [docs/version-0.21.en.md](docs/version-0.21.en.md)

## [0.20] — Model first to think, local first to execute

Lucas doctrine after the live failure: local-tools-first failed and no local semantic router classifies intent before the model. Past the protective rules and outside the closed exact whitelist, the model receives the turn first with compact context and at most 12 tool candidates, decides by its own criterion whether to converse or invoke local/web hands in parallel or via discovery, and always synthesizes the final answer; native tool calling when supported, validated JSON contract as fallback. New `internal/missionruntime` package: explicit states, stage trace, protected verbatim text, single manifest with risk 0-4 and TTL cache, single-use hash-bound approval, idempotency ledger, hard per-task quota, layered memory with provenance and real deletion, validated evidence citations, no-evasion web ladder, and a common evaluation suite. Governing roadmap: the 26-page consolidated plan checked against the real repo, no guaranteed parity and no proprietary copies. Note: [docs/version-0.20.en.md](docs/version-0.20.en.md)
## [0.19] — Goroutine closure checked: lock-free memory and per-chat lanes

Lucas brought a consolidated goroutine closure note and it was checked against the current code instead of obeyed as an order: double brain reading, the library window, engine probing, model context, and the hardening already lived since 0.13, and the filita already ran parallel subagents per chat. Verified new work: memory publishes an immutable snapshot with `atomic.Pointer`, readers search lock-free while a single refresher works, and a failed refresh keeps serving the previous snapshot while declaring the error; term counts are computed once at load. Measured with 400 notes and concurrent search: about 128 ms per operation before, about 2.8 ms after. Telegram serves different chats in parallel lanes with a global cap of 8 and intact order inside each chat. Measured or reasoned discards: parallel graph with no gain (about 325 ms before and 318 ms after), per-page OCR with no real engine or pipeline to parallelize, and serial downloads and fallback for integrity and the hard spend limit. Note: [docs/version-0.19.en.md](docs/version-0.19.en.md)
## [0.18] — Forwarded framed content is never searched or obeyed

Second evidence from Lucas (2026-12-19 02:24), same question forwarded via Telegram: Chase first searched the forwarded-content wrapper across engines and then "escorts directorio Colombia", returning the directory dump. Version 0.17 already cut filler profanity and the raw dump; 0.18 closes the wrapper layer: framed forwarded content is data to read or summarize, never the owner's instruction, so deterministic search and adult routes only look at what the owner wrote outside the frame and no query ever carries the wrapper. Permanent test with Telegram's exact frame and Lucas's phrase. Note: [docs/version-0.18.en.md](docs/version-0.18.en.md)
## [0.17] — Search is analyzed, never dumped raw on the owner

Real failure evidenced by Lucas (2026-12-19 02:07): "para que putas sirve entonces freebsd" came back as a raw list of five irrelevant links containing the profanity, without answering what FreeBSD is for and closing with "filter by city?". Triple root cause: profanity as an intensifier filler sat in the escorts detector and hijacked the adult route before conversation; the web query kept the profanity and poisoned results; and the web route delivered the raw dump with no synthesis. Fix: filler profanity is never an adult request (real requests still enter with no own censorship), the query is cleaned keeping intent, relevance filtering requires touching the topic and discards profanity-only matches (Lucas's evidence: 5 of 5 irrelevant before, 0 after), and every web route synthesizes a direct answer with cited sources using the configured model or local extractive analysis when there is no model, declaring it and offering `chase setup`. The raw dump remains only for the explicit "sources only" request, and the price table keeps its deterministic 0-token analysis. Note: [docs/version-0.17.en.md](docs/version-0.17.en.md)
## [0.16] — Legitimate web reading, audited

Lucas approved a legitimate-web-reading audit after rejecting a post promoting an anti-bot evasion browser: Chase does not disguise itself, rotate identity or fingerprint, or evade verifications. Measured audit on ten real public pages over two rounds: before, 4 of 10 read per round in about 57 seconds; after, 7 of 10 and 8 of 10, second round in 25 seconds with pages served from cache in 0 ms. Changes: coherent presentation with one User-Agent carrying the real version and es-CO Accept-Language (0.5 and 0.6 used to coexist), bounded 10-minute/64-page cache, per-domain politeness on single reads too, backoff honoring Retry-After on 429/503 and one retry on transient cuts, official public-API routes for Wikipedia, GitHub, Zenodo and Crossref when the page blocks, and an honest error offering to open the link when no legitimate route exists. Agronet did not answer from the measuring network and OpenAlex blocked with 403, declared without forcing it. Note: [docs/version-0.16.en.md](docs/version-0.16.en.md)

## [0.15] — Five local capabilities harvested in depth

Lucas approved harvesting the five capabilities from an X post after reviewing each repository in depth in its source: ripgrep (Unlicense or MIT), fd (MIT or Apache-2.0), ast-grep (MIT), tokei (MIT or Apache-2.0) and hyperfine (MIT or Apache-2.0), licenses verified and credited, no code copied and no external binaries bundled. In native Go and natural language at 0 tokens: fast text search with short context and ignore rules, file finder by name, extension, size and date, parallel folder statistics with binary, generated, minified and unknown files declared, before/after measurer with warmup, repetitions and variation, and structural Go search with two-step mass rename under express confirmation. Measured on 6,000 files: search time at parity with sequential reading on a limited machine, honestly declared, and estimated tokens from about 38,300 reading matching files whole down to about 2,027 for matching lines with context. Searching your files never goes to the web. Note: [docs/version-0.15.en.md](docs/version-0.15.en.md)
## [0.14] — The agent stops being a searcher by default

Real failure reported by Lucas (2026-12-19): everything typed in chat went out through SearXNG. Root cause: an old "tool-first Perplexity-style" rule sent every factual question (what/who/when/where/which/how much/why) to web research before the model, bypassing the intent classifier; SearXNG, the server's first engine, received almost everything. Measured before with 26 real phrases: 16 fell into web when only 6 should. Fix: web only on an explicit search request or external current data; ordinary factual questions are conversation for memory/model; own capabilities, scheduled tasks, diagnosis, files, thread and local tools never go to the searcher. Token saving means local deterministic answers at 0 tokens and the model to converse and reason, never a searcher by default; without a model, Chase says so and offers `chase setup`. Permanent 33-phrase routing battery green: 9 fall into web, exactly those that should. Note: [docs/version-0.14.md](docs/version-0.14.md) (Spanish)

## [0.13] — Goroutine audit applied: no hidden queues

Another AI audited 0.12 concurrency at Lucas's request (2026-12-19) and every finding was checked against the real code before building, with credit to the audit. The brain is no longer read twice: the manifest hash is computed in memory in the same pass, identical manifest proven, 400 notes before 392 ms and after 303 ms. The library reads and extracts through a bounded ordered window (max 4 workers, in-flight byte cap) consolidating in order, duplicates and caps identical; on the CPU-limited measuring machine it tied with no regression. Local engines are probed in parallel with deduplicated addresses: before 703 ms, after 350 ms. The turn deadline truly cancels the model HTTP request, with no orphan socket or billing and no provider penalty; never parallel models out of impatience. Hardening: fixed pool with per-host dispatch in FetchMany, empty-provider guard and cancellable diagnostics. Reasoned discards: graph, batched Crossref, parallel models and raising model-probe concurrency. Note: [docs/version-0.13.md](docs/version-0.13.md)

## [0.12] — Goroutines strengthened: the full crew

Lucas's order (2026-12-19): strengthen that and every possible goroutine, getting the most advantage for Chase. Hedged web search: if the first engine takes 400 ms, the next FREE engine launches in parallel and the first good result wins, cancelling the rest; a paid engine is never launched out of impatience (zero extra spend). Measured on the same case: slow empty first engine at 900 ms, before 902 ms, after 402 ms. Research sources read in parallel with per-host courtesy. Daily brief (weather, dollar, headlines) in parallel: before 1,205 ms, after 603 ms with 300 ms sources. Brain loading with a core-limited crew plus cheap gates before secret/quarantine regexes: 400 notes, before 2,342 ms, after 334 ms, identical index in the same order. Diagnostics weigh big folders in parallel (max 4) under the same global deadline. All with concurrency limits, clean cancellation and race tests green; nothing parallelized where order matters or quota burns. Note: [docs/version-0.12.md](docs/version-0.12.md)

## [0.11] — Permanent rule: every platform, always

Every release updates and verifies Windows, Linux, macOS, Termux Android, the Android APK, and the server, with regenerated, verified installers; no platform is left behind or declared ready without its proof, and if one cannot be verified that is declared with the reason. Mechanical gate in the release workflow. Note: [docs/version-0.11.en.md](docs/version-0.11.en.md)

## [0.10] — Coolify harvest: own-server deployment with rollback

Coolify method in native Go without a phone panel: one-command deployment on the owner's server with health proof and automatic rollback, small curated catalog of real services, automatic HTTPS with the owner's domain and the service on localhost, 0600 secrets without showing values, backups with SHA-256 manifest and restore test, spam-free phone alerts, JSONL audit, and preview before publishing. Measured with a deliberately broken test site: healthy rollback, 1 alert, complete audit. Note: [docs/cosecha-coolify.en.md](docs/cosecha-coolify.en.md)

## [0.09] — Scrapling and Anthropic-method harvest

Polite web extraction in native Go after studying Scrapling (D4Vinci, BSD-3-Clause, credited): adaptive selector with fingerprint and confidence, similars, cost ladder from structured data, web-injection sanitization, per-domain pacing with backoff, pausable resumable crawling with limits, encrypted revocable owner sessions, saved responses, robust selectors, redirect SSRF, honest statistics; no anti-bot evasion. Agent engineering after Anthropic's method: context as a finite budget, progressive tool index, filtering in code, structured memory, checkpoints, evaluations with real phrases (before 5/12 and web 5 times; after 12/12 and web 3), containment, and multi-agent only where work partitions. Note: [docs/cosecha-scrapling-anthropic.en.md](docs/cosecha-scrapling-anthropic.en.md)

## [0.08] — Universal mobile truncation fixed

The desktop interface also used by the APK no longer cuts text or splits buttons on phones: real width rules, buttons wrap their text, chat titles read in full on mobile instead of ending in ellipsis, grids and tabs adapt without overflowing, tables and code scroll inside their box, and no content pushes the screen sideways. Verified by rendering at 320, 360, and 412 pixel widths with no horizontal overflow and no clipped text. Note: [docs/version-0.08.en.md](docs/version-0.08.en.md)

## [0.07] — Local model that downloads, visible auxiliaries, APK with the desktop interface

Local model and engine downloads now use the robust Android resolver: if Termux points to a nonexistent local DNS such as `[::1]:53`, Chase falls back to public DNS, retries, resumes partial downloads with `Range`, and verifies size and SHA-256 before activating the model. Guided setup offers auxiliary models before the large local download and also on API routes: auxiliary text, decisions, and meaning-based memory with the same local engine and no extra download when the device can handle it, plus reranking only when RAM allows. The Android APK no longer has a separate cream interface; it shows the same Windows desktop interface adapted to a phone screen, with its sections and capabilities, plus phone-only actions inside the same screen. WhatsApp is removed from guided setup, README, and public surfaces because it is not ready for a new real user yet: it needs a public webhook, a dedicated number, and a real end-to-end test that do not exist today as a complete guided route. Includes rebuilt intent routing so own capabilities and cronjobs never go to web, and the approved local-model budget and local meeting mode harvest with consent and local acta. Note: [docs/version-0.07.en.md](docs/version-0.07.en.md)

## [0.06] — Legal adult content without censorship + real phone diagnosis

Deterministic route before the model for legal adult porn/pornstar/escorts/sexual-health requests (typo-tolerant): real web search with a clean query (no filler, no glued-on country), relevance-filtered results, one reformulation and a fitting closing; masturbation/sex answered with direct useful information, never a refusal; if a model refuses legal adult content, automatic retry with uncensored/abliterated models from the live catalog by price, then the deterministic route. Hard limits unchanged: minors, non-consensual and illegal content are still refused.

"Diagnose my phone" / "fix my phone" reads the device Chase runs on (Termux Android first) at 0 tokens with no model: model, Android, RAM, storage, battery when readable and large folders, with a verdict on whether it still serves without buying a new one and a safe improvement plan. Nothing is deleted without confirmation. Note: [docs/version-0.06.en.md](docs/version-0.06.en.md)

## [0.05] — Termux installer and complete Step 1

Real Android Termux binary (PIE, goodbye e_type 2), MODELO LOCAL RECOMENDADO POR CHASE option with local auxiliaries by RAM and preconfigured 7API in Step 1. Note: [docs/version-0.05.en.md](docs/version-0.05.en.md)

## [0.04] — Desktop control center

Wired buttons queue/tools/memory/files/budget, sessions, system theme, accessibility. Note: [docs/version-0.04.en.md](docs/version-0.04.en.md)


## [0.03] — Fluid model-first conversation

Brain, 4-layer memory, 12 hands, follow-up with typed state. Note: [docs/version-0.03.en.md](docs/version-0.03.en.md)


## [0.02] — PyBot rules arbiter in shadow mode

Zero-token arbiter, sourced expiring hashed knowledge, honest composer, curator, security wins. Note: [docs/version-0.02.en.md](docs/version-0.02.en.md)


[Español](CHANGELOG.md) · [English](CHANGELOG.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) format. Each version links its full bilingual note in `docs/`.

## [0.01] — Renumbering: first release of the new series

Note: [docs/version-0.01.en.md](docs/version-0.01.en.md)

By order of Lucas Mateo Tabares Franco (2026-12-18) previous Chase and
ChaseOS releases were deleted and numbering starts over: this is 0.01
and the next will be 0.02. It includes everything accumulated: web
search with a second engine and reformulation, truthful thoughts
footer, swarm without `<nil>` and serial dependencies, read-only local
git and code contract plan-first, consequential classifier, allowlist
test runner, persisted confirmations, exact-decimal data with
verifiable leader, 235 named tools catalog, deterministic coffee dose
with follow-up, Termux and platform expert, parallel queue that never
blocks, and live-catalog model fallback.
