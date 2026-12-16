# Verifiable batch protocol

[Español](protocolo-tandas.md)

Every large Chase expansion advances in bounded batches with a
hard gate: the next batch does not open until the previous one
passes `go vet`, its package `go test` and `CGO_ENABLED=0 go
build ./...`, with bilingual docs in the same change.

| Batch | Scope | Gate |
|---|---|---|
| A | Router guard + false-positive telemetry | no-fire trap phrases green |
| B | Human UX (bursts + undo) + mobile/TTL locks | rollback and stale lock green |
| C | Hybrid bridge + garbage collector | allowlist and GC perimeter green |
| D | Flow wiring, cross-compile, docs | full suite green |

Rules: standard library, 0 local tokens, no arbitrary shell, no
secrets in state/logs, producer ≠ verifier.
