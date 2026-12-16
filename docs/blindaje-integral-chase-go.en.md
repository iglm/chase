# Chase integral hardening — 7 fronts

[Español](blindaje-integral-chase-go.md)

Applied evaluation of Lucas Mateo Tabares Franco and Gemini's v3
document, implemented in Go standard library, 0 tokens in local
operation, no new dependencies. Code was written against real
Chase; the document's code was not pasted.

1. **Collision-free router** (`internal/router/guard.go`):
   0–100 confidence arbitration; <40 never fires, near ties or
   mid confidence ask one clarifying line, ≥70 executes. Open
   conversation without structured data is never hijacked.
2. **Human UX** (`internal/session/human_ux.go`): burst-message
   coalescing and a bounded (10), atomically persisted 0600 undo
   stack with natural-language "undo".
3. **Hybrid bridge** (`internal/agent/hybrid_bridge.go`): the
   cheap model only normalizes parameters (max 80 output tokens,
   user text fenced as untrusted data); output is allowlist-
   validated and Go does the exact computation. Fail closed.
4. **Mobile** (`internal/ui/mobile_format.go`): result-first
   compact mode with declared truncation and a portable TTL file
   lock that recovers after Android kills the process.
5. **Garbage collector** (`internal/storage/gc.go`): orphan temp
   files, stale locks and >5 MiB JSONL ledger rotation, strictly
   inside the state directory; symlinks are never followed.
6. **False-positive telemetry**
   (`internal/telemetry/false_positive.go`): detects "that's not
   what I meant", stores only tool/count/date (never private
   text) and raises the firing threshold +5 per repeat (cap 92).
7. **Batch governance** (`docs/protocolo-tandas.en.md`): hard
   test gate between batches A→B→C→D.

Evidence: `go vet` and `go test` green for router, telemetry,
session, ui, storage and agent on the server, covering
no-hijack conversation, disambiguation, burst+undo persistence,
stale lock recovery, GC symlink perimeter, allowlisted bridge
and self-adjusting threshold.

Honest limits: packages are proven as a library; full wiring into
the message flow (Telegram/WhatsApp bursts, undo over plans/notes,
scheduled GC, live hybrid bridge) lands in the next batch so it
does not collide with the parallel plan-engine mission on
`internal/agent`. Real-phone testing pending.
