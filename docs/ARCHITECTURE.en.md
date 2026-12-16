# Chase architecture

[Español](ARCHITECTURE.md) · [English](ARCHITECTURE.en.md)

Author: Lucas Mateo Tabares Franco · MIT license

Modular architecture guide. Living detail remains in
[arquitectura.en.md](arquitectura.en.md),
the repository integration map (in progress) and
[tecnologias-del-autor.en.md](tecnologias-del-autor.en.md);
this page is the map that orders them and states what is proven.

## Principle: local hands, scarce mouth

Chase is a single Go binary (Go 1.23, standard library) with one
dependency of its own,
[`lectura-web-universal`](https://github.com/iglm/lectura-web-universal).
Deterministic logic costs **0 tokens**; the model only steps in
when local tools are not enough, with trimmed context and a hard
per-turn and per-day budget.

## Layers

| Layer | What it does | Tokens |
|---|---|---|
| Deterministic router (`internal/router`) | Classifies intent: time, calculation, memory, status, tools | 0 |
| Local tools (`internal/tools`, `internal/localhands`) | Calculation, conversions, documents, data, files with permissions and confirmation | 0 |
| Memory (`internal/memory`, `internal/semsearch`, `internal/graph`) | Markdown brain, BM25 + local semantic search (turbovec-companion reimplemented in Go), interconnection graph | 0 |
| Planning (`internal/plan`, `internal/goal`, `internal/missionqueue`) | Plan before executing, steps with evidence, S/M/L queue | 0 |
| Research (`internal/research`) | Labeled evidence, citation and retraction checks, citation gate | 0 locally |
| Managed model (`internal/model`) | `tiny`/`frontier` profiles, per-category auxiliaries, fallback chain, ledger | Minimal, measured |
| Channels (`internal/desktop`, `internal/telegram`, `internal/whatsapp`, Android) | Same core on terminal, desktop, Android, Termux and optional bots | Per task |
| Optional delegation (`internal/delegate`, `internal/gembridge`) | Assignments to Gemini via GemBridge with lease and verification; Chase does not depend on it | Delegate's quota |
| Safe finance (`internal/binance`) | Native Binance Spot, testnet and read-only by default, withdrawals blocked in code; ships in the next stable | 0 |

## Author's own technologies integrated

Chase reuses technologies from other repositories by
**Lucas Mateo Tabares Franco**, adapted to Go and a single
binary, with explicit credits:

- `lectura-web-universal`: the only integrated Go dependency.
- `turbovec-companion`: measured design reimplemented in pure Go
  in semantic memory (quantized index, exact rerank).
- Account-free X/Facebook reading companions: idea integrated
  into web/social reading, without cookies.
- `gembridge-companion-go`: optional delegation, never required.
- Public brain and scientific research: continuity and research
  method, without private data. The private brain does **not**
  enter Chase or its documentation.
- Wave 1 of the integration map already in code:
  `internal/research`, `internal/opsverify`,
  `internal/missionqueue` and `internal/recovery`.

Canonical map with states (integrated / optional / method /
in progress) and licenses:
[tecnologias-del-autor.en.md](tecnologias-del-autor.en.md). The wave integration map will be linked once it ships in the stable release.

## Safety by construction

- No arbitrary shell, no session cookies, no downloadable
  plugins; anti-SSRF and fail-closed allowlists.
- Atomic state with `0600` permissions; secrets only via
  environment or Android Keystore, never in the repo or chat.
- Human confirmation for destructive or consequential actions;
  recoverable trash instead of deletion.
- No built-in topic filters: Chase's own limits are operational
  (secrets, confirmation, anti-SSRF, covert shell); whatever the
  provider rejects is declared as its decision. See
  [sin-filtros-propios.en.md](sin-filtros-propios.en.md).

## How to extend Chase

1. New local tool: package under `internal/` with tests,
   registration in the `internal/tools` catalog and a
   deterministic router path before any model.
2. New provider: preset in `internal/model/providers.go` with
   base URL and key variable; a key is never sent to another
   host.
3. Connector/MCP/CLI: single registry in `internal/connectors`,
   visible on desktop, Android, Termux and Linux.
4. Every change lands with green `go vet ./...` and
   `go test ./...`, bilingual ES/EN documentation and a version
   note.

## Status and truthfulness

Version in code: **0.19.6**. Work in progress is labeled as
such and never announced as available: the universal trading
engine (see [TRADING.en.md](TRADING.en.md)) and donation
channels pending activation (see README, "Support Chase").
Full verifiable snapshot: [ESTADO.en.md](ESTADO.en.md).
