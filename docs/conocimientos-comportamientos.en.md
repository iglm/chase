# Chase — knowledge and behaviors (0.01–0.04)

Public design and operations document for Chase, a lightweight personal
agent in Go. It collects what was learned repairing its root cause,
renumbering the version line (0.01 → 0.04), and integrating web search,
model fallback, documents, Wasm plasmids, a platform expert, shadow
rules, and the desktop. No personal or infrastructure data.

## Knowledge (20)

- P1. **The root rules.** 52 exact-phrase deterministic routes, won to
  pass a 1,000-case battery, hijacked conversation, search, and
  documents in human use. The fix: deterministic handling only for
  structured, computed, file, command, or safety work; open-ended
  requests go to the model with tools; templates remain an offline
  fallback.
- P2. **A template battery does not prove an agent.** 1,000/1,000 with
  a perfect holdout coexisted with 46/100 on human conversations.
  Valid validation is human conversation and heavy real tasks, re-run
  from scratch on the corrected base (111/111).
- P3. **Capability first.** Intelligence, steps, and models are not
  capped to save tokens; deterministic work runs in Go at 0 tokens
  where it wins. Permanent brakes: secrets, anti-SSRF, paths,
  destructive-action confirmation, and an anti-loop circuit breaker.
- P4. **One visible model** that scales up internally on its own,
  connected through an OpenAI-compatible API or a local CLI, with the
  connection block generated complete and copy-ready.
- P5. **If it depends on today, search before answering**: price,
  weather, exchange rate, latest version, availability, news,
  schedules, or stock trigger the current-intent detector ahead of
  the model, with guards for "don't search", pure calculation,
  personal memory, and quoted citations.
- P6. **Keyless search chain** (DuckDuckGo → Bing → Wikipedia), one
  reformulation if results come back empty, and a visible sanitized
  route and attempt log.
- P7. **es-CO prices with exact decimals**: `9.500` = 9500, ambiguous
  `9.5` rejected, strikethrough and installment prices excluded,
  shipping free or "not stated", min/max only over visible available
  prices, official > store > marketplace > forum hierarchy, and date,
  URL, and availability required. Evidence cache with per-type TTL,
  backoff, and circuit breaker.
- P8. **Fallback from the live catalog**, not a fixed list: when the
  configured chain is exhausted, the API catalog is queried, text
  models are ranked by price and flash/mini/lite suffixes, non-chat
  models are excluded, and cooldowns are respected.
- P9. **Testing models means executing**, not listing: one real
  minimal call per model, with deadlines, bounded concurrency, no
  fallback disguising the verdict, and a final
  tested/compatible/incompatible/untested summary always.
- P10. **Documents without loops**: preflight before queueing,
  unsupported formats declared without touching the queue, idempotency
  by hash, a final state always, and never "I already read it"
  without extracted text. Real OCR is declared engineless until it
  truly has an engine.
- P11. **Wasm plasmids**: modules with a signed manifest
  (name/version/SHA-256/capabilities), a sandbox with no filesystem,
  network, environment, or secrets, limits only downward from the
  host ceiling, a byte ABI, caches, local audit, a registry with
  lockfile, revocation, and natural-language discovery. Only the
  calculation capability is granted today.
- P12. **Platform expert** (Windows, macOS, Linux, Android, Termux,
  ChaseOS): install, startup, survival, update, uninstall, and honest
  friction, with read-only diagnostics at 0 tokens and before/after
  measurement with reversal.
- P13. **Shadow rules arbiter**: proposals with confidence/cost/risk,
  safety and anti-injection always winning, secrets redacted,
  knowledge with source/freshness/hash that fails closed, memory with
  provenance, a hash-chained log, and a reversal switch. It observes
  before deciding; activation is per family and evidence-based.
- P14. **Desktop as a center**: live provider/model/budget status,
  quick actions, visible tokens and route, drag/paste files,
  shortcuts, theme, accessibility, and wired buttons with anti-symlink
  and anti-secret guards.
- P15. **Self-improvement with quarantine**: redacted ledger,
  thresholds, a skill with case and test, a curator, bounded memory,
  explicit prohibitions, and rollback; never silently rewriting
  itself.
- P16. **Catalog with a single source of counts** for help and status,
  and money in exact decimals (0.1 × 0.1 = 0.01).
- P17. **Follow-up without re-asking**: data already given in the
  conversation is reused in the next turn.
- P18. **Model-first conversation** with layered memory and typed
  state tracking (condensed 0.03/0.04 line).
- P19. **Clean errors**: a 503 is reported without raw bodies or
  internal codes, and without losing the message.
- P20. **Declared estimates**: "tokens avoided" by local computation
  is an estimate, not a billing measurement.

## Behaviors (18)

- C1. Converse naturally and answer what was asked; do not act like a
  results search engine or dump statistics in reply to another
  question.
- C2. Really search the web when asked in ordinary words; an explicit
  search sets aside the in-thread document.
- C3. Obey "don't search": cited local memory, or a declaration that
  no search was done.
- C4. Truthful thought footer: with no citable sources, say so; never
  claim citations that do not exist.
- C5. Distinguish dangerous, impossible, and no-model, with helpful
  degradation and a plan in each case.
- C6. Single-use confirmations bound to principal/channel/session/hash
  with expiry; a corrupt record executes nothing.
- C7. Local Git and tests with an allowlist, no shell, bound to the
  workspace, with timeouts and cited output.
- C8. Swarm with concrete failure causes and explicit dependencies;
  without a model, a helpful plan instead of silent death.
- C9. A queue to give order and deploy subagents in parallel, never to
  hijack: hard deadline, anti-duplicate, and a final state always.
- C10. Every task ends with a declared final state.
- C11. Everything new, fully wired and proven end to end, or declared
  not integrated.
- C12. A complete version at every closure: atomic bump, installers
  and ISO of the same version, deployment, and verification at
  destination.
- C13. Only the latest version stays published; earlier ones are
  retired after the new one is verified complete.
- C14. Bilingual Spanish/English documentation, the pair in the same
  commit that links it, with no secrets.
- C15. "Uploaded" means verified at destination; a draft is declared
  a draft.
- C16. Whoever produces does not approve: producer, cold reviewer, and
  verifier are separate.
- C17. A gate that always fails is fixed or removed; red CI is
  declared with its cause, not lived with.
- C18. Irreversible actions, spending, publishing, and keys wait for
  express per-piece confirmation.

## Errors that taught, and their gates (10)

- F1. Exact templates hijacking conversation → human conversations
  re-run after every routing change.
- F2. "Test every model" listing instead of executing → real-execution
  test per model.
- F3. Serial queue without a deadline and an eternal mission → hard
  deadline, final state always, no-hijack test.
- F4. Fixed-list fallback facing a 503 → live-catalog discovery with
  failure and empty-catalog tests.
- F5. Negative cache masking a disabled searcher → negative caching
  only with search enabled.
- F6. Document loop and reads claimed without text → preflight,
  idempotency by hash, final state.
- F7. A module that existed but was not connected to the agent →
  natural-language discovery proven end to end.
- F8. Download CI red with an incomplete interim release → no closure
  until complete links are verified; declare the transient red without
  deleting links.
- F9. Manifest and docs desynchronized by intermediate commits →
  atomic bump and final synchronization with real sha and bytes.
- F10. Acknowledgment and empty-queue alert noise → channel tests and
  a watcher that distinguishes an empty queue from a stall.

## Honest state

The renumbered line stands at 0.04 per the closure record: a release
with 19 installers, desktop and terminal ISOs, active services, and
only the latest version published. Open and declared: no APK for lack
of a stable keystore (never signed with a debug key), ISO untested on
real hardware, Termux untested on a physical device, real OCR without
an engine, plasmids with calculation capability only, shadow rules not
activated per family, comparative prices from search snippets, and
unsigned desktop binaries. The final test is real use; no battery
substitutes for it.
