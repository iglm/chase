# Chase 0.25.0 — Phase 2: reliability and control

[Español](version-0.25.0.md) · [English](version-0.25.0.en.md)

Durable inbox/outbox with WAL and fsync and no new dependency (Telegram enqueues before confirming offset; restart without loss or duplicates), priority queue in natural language with pruning every 50 missions, typed DAG plan steps with exact resume and difficulty-based model escalation under a hard budget. Gate: clean go vet and go test -race ./... green across 75 packages.
