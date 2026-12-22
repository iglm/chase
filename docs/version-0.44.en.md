# Chase 0.44 — Hardening: deadlines really cancel and no uncertain effect is blindly repeated

[Español](version-0.44.md) · [English](version-0.44.en.md)

Hardening plan validated and authorized by Lucas Mateo Tabares
Franco on 2026-12-21, executed in three fronts and integrated into
a single tree. It tackles the two diagnoses still open after 0.43:
goroutines (deadlines stopped waiting but did not cancel) and
uncertain external effects (an SMS, a message or an order
dispatched without confirmation could be blindly repeated on retry
or restart).

## Front A — Goroutines P0: the turn context rules

- The turn context travels end to end
  (`AnswerContext`/`AnswerInSessionContext`; the existing signatures
  remain as wrappers) and model, tools, swarm and the mission queue
  (filita) all derive from it. `context.Background` in
  `internal/agent` dropped from 46 to 4 declared legitimate roots.
- The filita really cancels when the deadline expires: declared
  closure delivered exactly once, late results discarded with no
  double delivery, and **the slot is not recycled until the
  goroutine actually exits**. Anything ignoring cancellation stays
  as a counted orphan with a hard cap and declared rejection,
  instead of unbounded orphans burning tokens after the declared
  closure. `/stop` cancels what is running. The previously dead
  `Plazo` in `internal/filita` now rules per attempt.
- The swarm runs with the turn context and a global deadline with
  declared closure: a job ignoring its context no longer hangs the
  reply. The `paralelo` tool uses its own clone per sub-tool
  (previously the same agent racing itself), with context, panic
  recovery per sub-tool and a nesting guard. With the turn closed,
  no tool executes.
- `boundedModelCall` takes the parent context, recovers panics and
  has a default deadline; the model client has a single owner
  verified access by access (key-free snapshots).

## Front B — Durable registry of uncertain effects

- New `internal/efectos` package: append-only WAL with fsync per
  transition, cross-process lock, 0700/0600 permissions, secrets
  redacted before touching disk and fail-closed on intermediate
  corruption. States:
  `prepared → dispatched → confirmed | absent | unknown →
  quarantine` (plus `compensated`). The idempotency key is persisted
  **before** dispatching; an unconfirmed `dispatched` never returns
  to `prepared`: that was the blind retry.
- `absent` only on an authoritative negative from the probe after
  the consistency window, or a definitive rejection from the
  destination. Timeout, dropped network or 5xx is uncertain, not
  absence. Irreversible effects without a probe do not run
  automatically: they require the owner's exact confirmation
  already obtained, and an uncertain outcome goes to visible
  quarantine. Quarantine blocks its dependents while independent
  branches advance. Pruning only touches old terminal records;
  `unknown`/`quarantine` are never pruned.
- Wired into the live routes: Termux:API SMS and calls (with the
  anti-replay approval identity), gated NFC/USB, termuxbridge
  scriptlets with a stable key, Telegram and WhatsApp sends and
  documents (an ambiguous error is no longer resent, neither in the
  call nor in the replay after restart), MCP HTTP/stdio, catalogued
  CLI, Binance (native `newClientOrderId` key persisted before
  dispatch and an authoritative probe), generic broker and
  mtbridge. The `ExecuteTool` choke point and the tool registry
  declare the external-effect record.
- `Store.Resume()` fixed: an external `en_curso` step no longer
  returns to `pendiente` blindly; the registry is consulted and
  anything uncertain stays blocked in quarantine.
- Owner surface: `chase efectos list|cuarentena|resolver <id>
  confirmado|ausente --confirmo "RESOLVER <id>
  CONFIRMADO|AUSENTE"|poda`, with exact literal confirmation, and a
  startup warning in Telegram/WhatsApp when quarantine is non-empty.
  Detail: [efectos-inciertos.en.md](efectos-inciertos.en.md).

## Front C — Goroutines P1: channels, subprocesses, HTTP

- Telegram and WhatsApp: backpressure before enqueueing (when
  saturated, polling slows down or the webhook answers 503 so the
  transport retries), lane pruning, panic recovery per message,
  `Run` waits for in-flight work, and the real channel context in
  API calls, downloads, documents and voice.
- Remaining subprocesses moved to `CommandContext` with process
  groups: context-free `exec.Command` dropped from 15 to 0 (three
  deliberately detached —the `api` child, Windows re-execution and
  the updater helper— stay declared: they must survive the parent).
  The local engine has a concurrency-safe `Stop` and a bounded,
  race-free log.
- HTTP with header/idle timeouts and a concurrency semaphore on
  desktop/API, webui, the WhatsApp webhook and mtbridge; downloads
  with cancellable context, stall timeout and a destination lock
  across goroutines and processes.
- Scheduler with atomic lease claiming (another process does not
  duplicate the job while the lease lives), inbox WAL with
  automatic pruning and no quadratic growth, and loose leaks closed
  (`Telemetria.Close`, `memory.LoadContext`, fastfind backpressure,
  bounded web gates).

## Integrator cross-wiring

- Telegram voice and document jobs and WhatsApp voice now run via
  `SubmitJobContext`, composing the mission context with the
  channel context: the filita deadline or channel shutdown cuts the
  download, transcription and reply. Desktop and the compatible API
  pass the HTTP request context into the turn.
- A panic in a web search engine transport (`searchHedged`) is
  contained as a declared failed attempt and no longer takes the
  process down.

## Evidence

`go vet ./...` clean; full `go test ./...` suite green and `-race`
on the packages touched by the three fronts, all on the integrated
tree (exact counts in the mission closure record). Exact case
proven: a filita mission that expires calls neither model nor tool
after closure, with a fake model server counting calls. Fake
destination counting effects: exactly one effect per step across
timeout, retry and simulated death at every boundary.

## Honest limits

- Cancellation in Go is cooperative: code ignoring its context does
  not die instantly; it stays as a counted orphan with its slot
  retained and a hard cap, and its result is discarded. There is no
  honest way to kill someone else's goroutine.
- Telegram, WhatsApp, MCP, CLI and the generic broker offer neither
  probe nor native key: ambiguous outcomes are not duplicated, but
  they stay in quarantine until the owner resolves them with the
  exact phrase. The SMS/call probe confirms positives; its negative
  does not prove absence. Binance does have an authoritative probe.
- None of this is validated on real hardware: Lucas's test on the
  Reno7 with no signal, on the Xbox console and on Linux with
  Telegram is still pending. ChaseOS remains at 0.39, declared,
  untouched in this release.
