# TOON, Rustyard and the performance harvest

[Español](toon-rustyard-rendimiento.md) · [English](toon-rustyard-rendimiento.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Lucas's request (2026-12-22): "both with both, let's improve
Chase" — TOON and Rustyard inside Chase — plus the harvest of
five performance and token tools (RTK, Headroom, Caveman,
Context Mode and TOON), checked against what Chase already had
(tool output ceiling, observation pruning, compaction) so
nothing is duplicated. Every figure from those projects is
their own claim: here only home measurements are stated, in
bytes, with the bytes/4 token estimate declared as an estimate.
Less output is not proportionally less cost.

## TOON in Go (`internal/toon`)

TOON encoder and decoder (Token-Oriented Object Notation, spec
v4.4, MIT) in Go with only the standard library: indented
objects, inline primitive arrays (`tags[3]: a,b,c`), uniform
tabular arrays (`items[2]{id,qty}:` with one row per element),
uniform nested groups
(`orders[2]{id,customer{name,country},total}:`), keyed tabular
objects (`users[2:]{age,city}:` with `alice: 30,Berlin` rows),
hyphen lists for non-uniform data, root arrays and primitives.
Quoting only when needed: strings that look like numbers,
booleans or null, empty strings, edge whitespace, commas,
colons, brackets, braces, quotes, backslashes or controls, or
strings starting with `-` or `#`. The JSON → TOON → JSON round
trip loses neither data nor key order, and strict decoding
requires array lengths and row widths to match the header.

TOON is a prompt layer, not a replacement: JSON stays in APIs,
storage and contracts. Uniform results passed to the model (web
results, previous sessions) go as TOON only when they measure
smaller than the equivalent compact JSON.

Home measurements (Chase cases, in the package tests):

| Case | Compact JSON | TOON | Measured saving |
| --- | ---: | ---: | ---: |
| Price table (5 rows) | 539 bytes | 288 bytes | 46.6 % |
| Ledger movements (6 rows) | 524 bytes | 289 bytes | 44.8 % |
| Service diagnostics (4 rows) | 303 bytes | 149 bytes | 50.8 % |
| TOON README weather example | 451 bytes | 286 bytes | 36.6 % |

Surfaces: `/toon {json}` and "toon estado" in chat,
`chase toon [file.json]` and `chase toon --desde-toon` in the
terminal, and the model tool `herramienta_toon`
(`json: {...}`, `medir: {...}`, `toon: <text>`).

## Rustyard as a capability (`internal/rustyard`)

Rustyard is the Rust app store and manager (MIT; static CLI
that runs on Alpine, local MCP `rustyard mcp`, installs verified
by checksum by Rustyard itself). Chase detects the CLI on PATH
(or `CHASE_RUSTYARD_BIN`) and, when it is missing, explains in
plain words how to get it, installing nothing on its own.

- Search and compare are read-only and free: "busca alternativa
  rust para grep", "compara rust zed helix",
  `/rustyard buscar grep`, `chase rustyard buscar grep`, and the
  model tool `herramienta_rustyard` with `estado`,
  `buscar <program>` and `comparar <app> <app>`.
- Installing requires the owner's exact phrase with the app
  named, like the SMS/call brake: "confirmo instalar ripgrep
  con rustyard". Without that phrase, or with another app's
  phrase, nothing runs. The model tool can never install, so
  the model never installs silently. CLI:
  `chase rustyard instalar <app> --confirmo "confirmo instalar <app> con rustyard"`.
- The install is recorded before dispatch in the 0.44
  uncertain-effects registry when a WAL exists; anything
  uncertain goes to quarantine and is not retried blindly.
- Governed MCP route: Chase already ships stdio MCP connectors,
  so Rustyard is declared as the `mcp-rustyard` template
  (command `rustyard`, args `[mcp]`, disabled by default) in
  the connector catalog. There is no duplicated second MCP
  client.

## Performance harvest (`internal/compresion`)

Home-grown ideas in Go, no copied code: RTK's compressor is
Apache-2.0 but its proxy is BUSL-1.1 and that part is not
adopted; from Headroom, Caveman and Context Mode the ideas are
taken with licenses checked before adopting code, and the
implementation here is the house's own.

- **Per-family compression (RTK idea):** test, git, log and
  build output is reduced to failures, summary and evidence
  before entering the model context. Guarantees: never larger
  than the original, exit code intact in the header, omission
  declared with counts, bypass available, and the full original
  recoverable by pointer ("recuperar <pointer>").
- **Tools, JSON and logs (Headroom idea):** uniform JSON goes
  through TOON losslessly; logs are deduplicated with counts and
  errors stay whole. Loss, when there is any, is declared and
  the original is kept.
- **Isolated context (Context Mode idea):** a large output is
  processed outside the context and only the summary with
  evidence enters (counts, error lines, query matches, head and
  tail) plus the pointer to the original.
- **Internal concision (Caveman idea, adapted):** internal
  reasoning and agent-to-agent messages only. Lucas's rule:
  zero telegraphic communication with the user; the answer to
  Lucas is always in complete, natural sentences.
- **"gain" savings board:** sums only real home measurements,
  per family. Query it with "ahorro de tokens", `/gain`,
  `chase gain` or `herramienta_compresion` with `gain`. Compress
  by hand: `chase comprimir [family]` reads output from stdin.
  In the tool loop, every large observation is compressed per
  family before entering the context, on top of the existing
  ceiling and pruning: this keeps the failures that head/tail
  pruning used to lose.

Home measurements from the package test cases (realistic
outputs built for the tests, declared as such):

| Family | Before | After | Measured saving |
| --- | ---: | ---: | ---: |
| tests (120 passing, 1 failure) | 6,178 bytes | 263 bytes | 95.7 % |
| git diff (80 lines) | 4,005 bytes | 486 bytes | 87.9 % |
| logs (100 repeats, 1 error) | 5,253 bytes | 233 bytes | 95.6 % |
| build (60 steps, 1 error) | 1,898 bytes | 1,655 bytes | 12.8 % |
| tabular JSON via TOON | 155 bytes | 72 bytes | 53.5 % |
| isolated context (200 lines) | 10,731 bytes | 871 bytes | 91.9 % |

Measurement with real home output: the `go test -v` run of the
three new packages (3,299 bytes, 65 lines) compressed with
`chase comprimir tests` came to 309 bytes (90.6 % measured),
keeping the three `ok` lines and the original recoverable by
pointer.

The production "gain" board accumulates the real measurements
of every compression Chase performs in use; those are the
figures that count, not this table's and not any other
project's.

## Honest limits

Not yet tested on the real Reno7. Rustyard only acts when its
CLI is installed on the machine; Chase does not install it on
its own. Lossy compression declares what was omitted and keeps
the original, but the summary does not replace reading the
original when the evidence matters. ChaseOS is updated in its
own front to the version published here; until then it remains
at its previous version, declared in every report.
