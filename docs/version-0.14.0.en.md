# Chase 0.14.0 — Deterministic planning and execution engine

[Español](version-0.14.0.md)

Implements the full `internal/plan` architecture: plan/step state
machines, cycle-free DAG, deterministic templates, artifact
placeholders, rule-based verification, hash cache, local streaks of
up to 12 steps at 0 tokens, budget gate, missing-input resume,
pause/cancel/skip and `plan doctor`. No new dependencies: pure Go
stdlib.
