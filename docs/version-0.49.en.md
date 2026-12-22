# Chase 0.49 — TOON, Rustyard and the performance harvest

[Español](version-0.49.md) · [English](version-0.49.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Lucas's request (2026-12-22): "both with both, let's improve
Chase" (TOON and Rustyard inside Chase) plus the harvest of five
performance and token tools (RTK, Headroom, Caveman, Context
Mode and TOON). Full detail, with home measurements, in
[toon-rustyard-rendimiento.en.md](toon-rustyard-rendimiento.en.md).

## What landed

- `internal/toon`: TOON encoder and decoder (spec v4.4) in Go,
  standard library only, with inline, tabular, keyed tabular
  and uniform nested-group forms, quoting only when needed, and
  a lossless JSON round trip. Prompt layer: web results and
  previous sessions go to the model as TOON only when smaller
  than compact JSON; JSON stays in APIs, storage and contracts.
- `internal/rustyard`: searching and comparing Rust alternatives
  is read-only and free; installing requires the owner's exact
  phrase with the app named ("confirmo instalar <app> con
  rustyard"), never through the model tool and never silently,
  with the 0.44 uncertain-effects registry and the governed
  `mcp-rustyard` MCP template in the existing catalog, no
  duplicated client.
- `internal/compresion`: deterministic per-family compression
  (tests, git, logs, builds) with intact exit code, declared
  omission, bypass and recoverable original; JSON and logs with
  declared loss; isolated context with summary, evidence and
  pointer; internal-only concision (complete sentences with
  Lucas); "gain" savings board with home measurements only. In
  the tool loop, large observations are compressed before
  entering the context.
- Surfaces: `/toon`, `/rustyard` and `/gain` in the central
  registry (32 commands), owner closed phrases, CLI
  `chase toon`, `chase rustyard`, `chase gain` and
  `chase comprimir`, and model tools `herramienta_toon`,
  `herramienta_rustyard` and `herramienta_compresion`.

## Activation

- "busca alternativa rust para grep" searches, installing
  nothing.
- "confirmo instalar ripgrep con rustyard" installs that app,
  checksum verified by Rustyard.
- `/toon {"precios":[{"producto":"cafe","precio":185000}]}`
  converts and compares with measured figures.
- "ahorro de tokens" shows the home-measured "gain" board.
- "recuperar <pointer>" returns the full original of a
  compressed output.

## Honest limits

Not yet tested on the real Reno7. Rustyard only acts when its
CLI is installed; Chase does not install it on its own. No
borrowed percentage is claimed as our own: figures are home
measurements. ChaseOS is updated in its own front to this
version; until then it remains at 0.39.
