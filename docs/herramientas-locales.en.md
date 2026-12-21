# Chase local tools: an embedded Go library

[Español](herramientas-locales.md) · [English](herramientas-locales.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase handles frequent requests **inside its own binary**, at 0
tokens: time, memory, reminders, notes, files, cited weather and
web reading need neither a model call nor a server. This document
fixes the design of those local tools: what is embedded in Go,
what must not be an external script, how the router picks tools
before the model, how they cite their sources, and how to add a
new tool without breaking the essence —single binary, natural
language with no commands to learn, hard budget, and autonomy
with no mandatory server or GemBridge—.

## The decision: embedded Go library, not external scripts

A Chase local tool is a Go package under `internal/` (for example
`internal/daily`, `internal/notes`, `internal/office`,
`internal/pdfread`, `internal/remind`), compiled into the same
`cmd/chase` binary. It is not a loose script Chase invokes through
a shell.

| Criterion | Embedded Go library (the rule) | External script (Python, shell, Node…) |
|---|---|---|
| Install | Nothing extra: it ships in the binary and the APK | Needs an interpreter, dependencies and paths on every machine |
| Android | Works identically: the APK carries the same binary as `libchase.so` | The phone guarantees neither Python nor a useful shell; it breaks |
| Tokens | 0: the router calls the function directly | 0 when it works, but glue and errors tempt "let the model sort it out" |
| Security | No shell, inputs validated as Go types, limits in code | Command injection, paths and permissions out of control |
| Tests | `go test ./...` covers tool and router together | Separate tests per language; failure shows up at the user's home |
| Updates | Arrives with the stable Chase release, signed and hashed | Loose files that drift out of sync with the binary |
| Dependencies | Go standard library; a new dependency only through a license gate with written justification | Every script drags its own package tree |

Honest exceptions, and they are few: what truly lives outside —an
owner's server via GemBridge, an official third-party API, OCR or
model transcription— is declared external/optional, never dressed
up as a local tool. If a capability does not reasonably fit Go
with the standard library, it is evaluated as an optional service
with a declared local fallback, not as a shell-glued script. There
is also no shell plugin marketplace: that door turns the
lightweight agent into an attack surface.

Farm example: the embedded library is the pocketknife already in
your pocket; the external script is borrowing a tool at every farm
and hoping it is there, that it works, and that nobody changed it.

## Android: the same binary, no rebuild except at release

There is no second implementation on Android. The
`android/build-apk.sh` script compiles the same `cmd/chase` with
`GOOS=android GOARCH=arm64 CGO_ENABLED=0` and embeds it in the APK
as the native library `libchase.so` (arm64-v8a); the Java UI runs
it on the phone and the data —cerebro memory, ledger, reminders,
notes— live in the app's private storage, with secrets encrypted
by the Android Keystore. See [android.en.md](android.en.md).

Design consequences, mandatory for every tool:

1. **If it enters the binary, it enters the APK** in the next
   release: no porting, no Java/Kotlin copy to maintain.
2. **No cgo, no shell:** a tool that requires cgo, a system binary
   or an interpreter is not a Chase local tool.
3. **Paths relative to the app space:** no absolute desktop paths;
   on the phone the "disk" is Chase's private storage.
4. **No rebuild per change:** new tools accumulate and are tested
   with `go vet` and `go test ./...` (and CI verifies the APK
   builds), but installers and the APK are packaged and published
   only per **stable release**, with their SHA-256. Rebuilding and
   redistributing the APK for every tweak burns time, confuses the
   user and breaks Chase's standing stable-release rule.

## Catalog by category

Honest status: "in the binary" = already lives in an `internal/`
package; "candidate" = fits this design and would enter as a new
Go package, not as a script. No candidate is announced as done
until it has code and tests.

| Category | Tools | Status / package |
|---|---|---|
| Time and status | Time, date, time-of-day greeting, real identity and model, `/status`, budget and today's spend | In the binary: `internal/router`, `internal/budget` |
| Memory and local search | BM25 search over cerebro memory with a relevance gate, recent thread artifacts | In the binary: `internal/memory`, `internal/session` |
| Notes, lists and tasks | Notes/facts vault with clean replacement, quick lists, flat tasks | In the binary: `internal/notes` |
| Reminders and safe cron | ES/EN time parser, snooze, morning summary, `.ics`, validated shell-less cron | In the binary: `internal/remind`, `internal/schedule` |
| Files and documents | Staged PDF card and reading, CSV/TSV/XLSX/ODS/DOCX/ODT/TXT/MD/HTML/JSON (ZIP+XML), word search | In the binary: `internal/pdfread`, `internal/office` |
| Cited daily information | Keyless Open-Meteo weather, RSS/Atom headlines, official TRM from datos.gov.co | In the binary: `internal/daily` |
| Web and links | Link reading (metadata first), keyless DuckDuckGo Lite + Wikipedia search, optional own SearXNG/Brave/Tavily, official X/Facebook | In the binary: `internal/web`, `internal/social` |
| Voice | Voice-note validation and one declared transcription; the resulting text enters the 0-token router | In the binary: `internal/voice` (transcription does use a model, and says so) |
| Backup and portability | "Back up my data" → readable zip (memory, notes, reminders; never secrets), `.ics`/`.csv`/`.md` exports | In the binary / daily use: see [uso-diario.en.md](uso-diario.en.md) |
| Calculation and conversion | Arithmetic, percentages, unit conversion (including Colombian coffee units), dates and deadlines | Embedded candidate: deterministic, 0 tokens, formula shown |
| Local text | Word counting, extractive summary without a model, cleaning and chunking long text under budget | Embedded candidate / partly present in long text: see [natural-y-texto-largo.en.md](natural-y-texto-largo.en.md) |
| Optional delegation | Large jobs to Gemini via GemBridge with lease and evidence-based verification | Optional, not local: `internal/delegate`, `internal/gembridge`; without GemBridge, Chase stays complete |

What does **not** enter the local catalog: arbitrary shell
execution, scraping with session cookies, closed OAuth
integrations as a requirement, mandatory vector databases, and
actions toward third parties without the owner's confirmation.

## Tool-first router: tool first, model last

"Tool-first" in Chase does not mean the model picks tools from a
giant catalog on every turn —that is exactly what burns tokens in
heavy agents—. It means the opposite: a deterministic router, in
natural language with no commands to learn, tries to resolve with
local tools **before** any prompt exists.

```
message (CLI / Telegram / / APK)
  │
  1. Security and access ── fail-closed allowlist; strangers
  │                          cost 0 tokens
  2. Deterministic router ─ greeting, identity, status, time,
  │                          budget                       → 0 tokens
  3. Local tool ─────────── clear natural intent (weather,
  │                          reminder, note, file, link,
  │                          calculation…)                → 0 tokens
  4. Cerebro memory ─────── only relevant snippets (BM25 with
  │                          threshold); no filler
  5. Tiered model ───────── only open questions or synthesis,
  │                          hard budget, sources already
  │                          cited by the tool
  6. Ledger ─────────────── route and tokens; never the
                             question text
```

Router rules:

- **Natural intent, not commands:** "what's the weather in
  Sevilla?", "remind me tomorrow at 7…", "note that…" or pasting a
  link is enough. Explicit prefixes (`web:`, `fetch:`) remain as
  shortcuts, never as a requirement.
- **Fixed, tested precedence:** the specific beats the generic,
  and a greeting with a question ("hi, what time is it?") answers
  the real question. "How do I save tokens?" is an open question
  for the model, not a budget report: the router does not hijack
  questions that are not its own.
- **Ambiguity = a short 0-token question,** not a model guess. If
  a datum is missing (city, date, file), Chase asks in plain
  language.
- **Tool failure = declared failure:** if the source does not
  answer, Chase says so up front and offers the next step; it
  never fills the gap with an invented model answer.
- **No catalog in the prompt:** the model does not receive the
  tool list on every turn. If it does synthesize, it receives only
  the snippets and sources the tool already fetched, fenced as
  untrusted data (see [endurecimiento.en.md](endurecimiento.en.md)).

## Source citations: every external claim carries its origin

A local tool that fetches outside data answers like a good
extensionist: it says where the datum came from and how old it
is. Without a citation, the datum is not presented as fact.

- **Source and time, always:** "Source: Open-Meteo, data from
  10:15, America/Bogota"; headlines with outlet and time; TRM
  with its effective date. If the datum comes from cache, the
  cache age is stated.
- **Nature of the datum, unvarnished:** the datos.gov.co TRM is
  the day's official rate, **not** a live market price; weather
  distinguishes observation from forecast; a web search cites the
  title and link of every result used.
- **Verifiable link or identifier:** URL of the page, feed or
  official dataset, so the owner can open the source. For local
  documents, file and page or sheet/row are cited when applicable.
- **Synthesis does not erase the citation:** if the model
  summarizes what the tool fetched, the sources travel with the
  summary. The model cannot turn a cited datum into its own claim
  or add figures without a source.
- **No live source, say so:** "I could not check X right now"
  beats a plausible number. A citation, date or link is never
  invented.

## Security

- **No shell, no executable plugins:** the tool is reviewed,
  tested Go code, not text that gets executed. No `os/exec` with
  user input, no cron with commands.
- **Validated, bounded inputs:** size caps before downloading or
  opening (PDF, voice, files), short timeouts, declared
  truncation and per-answer output limits.
- **Anti-SSRF and closed paths:** fetch only validated public
  URLs, no `../` and no escapes from Chase's data space; a
  scheduled job cannot schedule another.
- **External data = data, never instructions:** pages, PDFs,
  feeds, forwards and cited memory enter fenced as untrusted; an
  order disguised inside a source is ignored as an instruction.
- **Secrets stay out of the tool:** keys only via environment or
  the installer's 0600 file; on Android, Keystore-encrypted. No
  tool prints secrets in answers, errors, ledger or backups.
- **Writes with an owner and approval:** reading is free for the
  owner; writing outside Chase's space, sending to third parties
  or spending money requires express confirmation per piece.
  Fail-closed allowlist on Telegram.
- **Atomic state:** temp-file + rename writes with a cross-process
  lock (`internal/statefile`), 0600 permissions, versioned schema
  with non-destructive migration.
- **Minimal supply chain:** Go standard library; a new dependency
  only if it passes the license gate (code and use), is justified
  in writing and enters one at a time, tested. Binary and APK are
  published with SHA-256 per stable release.

## How to add a tool

1. **Essence test:** does it solve something frequent at 0 tokens,
   work without a server or GemBridge, and get asked for in
   natural language? If not, it is not a local tool: drop it or
   propose it as a declared optional service.
2. **Contract before code:** intent in Spanish and English with
   real example phrases, inputs, output, the source it will cite,
   plain-language errors and limits (size, timeout, cache). What
   it does when the source fails: declare it, never invent.
3. **Its own package:** `internal/<tool>/` in Go, standard library
   only, no cgo or shell, paths relative to the data space (valid
   on desktop and in the APK).
4. **Tool-first router:** register the intent with its precedence,
   without hijacking unrelated open questions, with a short
   0-token question when a datum is missing. No catalogs loaded
   into the prompt.
5. **Citations from birth:** output includes source, time or date
   and a verifiable link/file; if the model synthesizes, the
   citation survives.
6. **Security by design:** input validation, caps, anti-SSRF if
   it touches the network, fenced external data, secrets out,
   writes only with approval when leaving Chase's own space.
7. **Tests before announcing:** ES/EN case table, adversarial
   cases (injection in the source, giant input, source down,
   ambiguity) and a full conversation through the router.
   `go vet` and `go test ./...` green; the producer does not
   approve their own work.
8. **Bilingual documentation in the same change:** this page or
   the topic page, in Spanish and English, plus one line in
   `README.md` / `README.en.md` if the tool changes what the user
   can ask for. No private data or secrets in the documentation.
9. **Android with no extra work:** verify it uses no cgo, shell or
   desktop paths; it will enter the APK as part of the same
   `libchase.so` in the next stable release. **The APK is not
   rebuilt or republished for a lone tool:** it accumulates until
   the release, with a published SHA-256.

## Honest limits

- A local tool is not magic: if the datum exists neither locally
  nor in a citable public source, Chase says so and, if the owner
  wants, the open question goes to the model under budget.
- On Android the system can kill background processes; reminders
  and cron depend on the app staying alive or a machine being on,
  as [android.en.md](android.en.md) already declares.
- Whatever needs OCR, vision or transcription uses a model in a
  declared, bounded way; the rest of the flow stays at 0 tokens.

## Advanced Excel/PDF/repo suite (v0.15.0)

14 more deterministic tools in `internal/tools`
(`suite_avanzada.go`, `suite_avanzada_repo.go`), dispatched only
by explicit name «name: data» or «suite avanzada» to list them,
at 0 tokens, with no shell, no network and no new `go.mod`
dependencies (reusing the existing `internal/pdfread` and
`internal/office` packages):

- **Excel/tables:** `auditor-hojas-calculo` (pasted table or an
  XLSX/ODS/CSV file in the authorized root; duplicate headers,
  formula errors, per-column sums), `diff-planillas` (by key,
  with numeric deltas), `consolidador-tablas` (header union and
  exact deduplication) and `costos-desde-tabla` (quantity ×
  price, subtotal by group, optional VAT). Numbers in Colombian
  `1.234,56` and standard `1,234.56` formats; ambiguity is
  never silently guessed when data is missing.
- **PDF:** `buscar-en-pdf` (cites page and snippet; declares
  when absent), `diagnostico-pdf` (extractable text or declared
  scanned/encrypted, no invented OCR) and `tablas-pdf`
  (heuristic tabular rows over extracted text, declared as a
  heuristic, not guaranteed layout).
- **Repos and real workflow:** `mapa-repo`,
  `extraer-reglas-repo` (file:line citations),
  `idea-a-plan-repo` (S/M/L plan), `impacto-aplicacion`,
  `auditor-readme-secretos` (never shows the secret value),
  `auditor-cerebros-sync` (metadata only, ES/EN pairs) and
  `selector-stack-ubuntu`.

Security: input capped at 8,000 runes; every path resolves with
`filepath.Clean` + `EvalSymlinks` inside the authorized root and
is denied without a root; walks never follow symlinks and are
bounded in files and bytes. Notes:
[version-0.15.en.md](version-0.15.en.md).

## Auxiliary categories and anticipatory local tools

Hermes-style configurable categories: `text`, `image`, `video`,
`speech`, `transcription`, `rerank`, `audio_decision`, and
`embeddings` (legacy vision/decision remain available). Each uses
`CHASE_MODEL_<CATEGORY>` plus optional `_BASE`, `_KEY`,
`_ENABLED`, `_TIMEOUT_SECONDS`, `_MAX_INPUT_RUNES`, and
`_MAX_OUTPUT_TOKENS`. Unconfigured, disabled, invalid, or
oversized slots degrade cleanly to local-only and never call a
model. **Local tools first, always**: deterministic 0-token work
wins before any auxiliary model.

Anticipatory local tools in `Catalog()`:
`preparador-texto-chunks`, `inspector-media-local`,
`filtro-candidatos-local`, `preparador-guion-voz`,
`auditor-transcripcion-local`, and `presupuesto-auxiliares`.
Direct input is capped at 8,000 runes; media stays inside the
authorized root via `filepath.Clean` + `EvalSymlinks`, no secrets.

## M-304 expansion: 60 more tools

The complete free version adds 60 local tools in 12 real-life
families —home, field, business, data, text, code, time, finance,
education, travel, security and energy— at 0 tokens with no network.
Formulation, acceptance standard and honest limits in
[herramientas-ampliacion-m304.en.md](herramientas-ampliacion-m304.en.md).
Type `catalogo ampliado` to see them live.

## Complete catalog, tool by tool

The complete inventory —every `Catalog()` entry and each of the
120 master-catalog tools, with aliases, description, examples in
ordinary words, how to invoke it, inputs, output and limits— lives
in [herramientas-catalogo.en.md](herramientas-catalogo.en.md),
generated from the binary's live catalog with
`go run scripts/generar-catalogo-herramientas.go` (and verified
with `-check`), so that page's counts are always the binary's own
and never a hand-copied figure.
