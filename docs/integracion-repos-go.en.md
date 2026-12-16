# Integrating Go repositories into Chase — wave-1 map

[Español](integracion-repos-go.md) · [English](integracion-repos-go.en.md)

Author: Lucas Mateo Tabares Franco · MIT License ·
Verified against the local tree: 2026-12-15 (America/Bogota) ·
Code version at verification time: **0.19.6**
(`internal/buildinfo`, `Version = "0.19.6"`)

This is the map of **wave 1** of integrating the author's
repositories and companions into Chase. Its job is to prevent two
errors: announcing as integrated something that does not yet live
in the code, and hiding what already lives by failing to point at
the exact package.

It complements, and does not replace, the canonical provenance map
in [tecnologias-del-autor.en.md](tecnologias-del-autor.en.md) and
the capability snapshot in [ESTADO.en.md](ESTADO.en.md).

## How to read it: four states, no makeup

| State | What it means here | Minimum evidence |
|---|---|---|
| **Integrated Go dependency** | The external module is declared and Chase code imports it | A line in `go.mod` + an `import` in an `internal/` package |
| **Reimplemented in Go** | Another repo's technology or idea lives as Chase's own code; the origin repo is **not** a binary dependency | A pointable `internal/` package, with tests |
| **Optional / companion** | Chase can use it if the owner connects it; without it, Chase stays complete | A protocol/client package in Chase + a declaration that it is optional |
| **Method / reference** | It contributes a way of working or a design; **no** integrated code is claimed | A linked document; no `import` is invented |

If a row cannot point at `go.mod`, an `import`, or an existing
`internal/` package, it does not enter as "integrated". It stays a
candidate for a later wave, with the reason written down.

## Wave 1: verified map

| Repo / origin | State in Chase (wave 1) | Where it lives / verifiable evidence |
|---|---|---|
| [iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal) | **Integrated Go dependency**, Chase's only external dependency | `go.mod`: `require github.com/iglm/lectura-web-universal v0.1.1`; imported in `internal/web` and `internal/social` |
| [iglm/turbovec-companion](https://github.com/iglm/turbovec-companion) | **Reimplemented in pure Go**; not a binary dependency | `internal/semsearch` (`TurboIndex` in `turbovec.go`), used by semantic memory; details in [turbovec-companion.en.md](turbovec-companion.en.md) |
| [iglm/turbovec](https://github.com/iglm/turbovec) | **Reference / clean update fork**; not a dependency | The house improvements live in the companion and in the Go reimplementation; upstream credit in [turbovec-companion.en.md](turbovec-companion.en.md) |
| [iglm/muse-xkit-companion](https://github.com/iglm/muse-xkit-companion) | **Idea reimplemented** in social/web reading; not a dependency | `internal/web`, `internal/social`; details in [internet-social-cron.en.md](internet-social-cron.en.md) |
| [iglm/facebook-companion](https://github.com/iglm/facebook-companion) | **Idea reimplemented** in social/web reading; not a dependency | `internal/web`, `internal/social`; details in [internet-social-cron.en.md](internet-social-cron.en.md) |
| [iglm/gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) | **Optional**: delegation protocol; Chase works complete without GemBridge, without a server and without Gemini | `internal/gembridge`, `internal/delegate`, `internal/budget`; contract in [contrato-chase-gembridge.en.md](contrato-chase-gembridge.en.md) |
| [iglm/cerebro-muse-publico](https://github.com/iglm/cerebro-muse-publico) | **Integrated method** (continuity, fragmented memory, producer ≠ verifier); no private data | `internal/memory`, `internal/packer`, `internal/plan`, `internal/transfer`; details in [context-transfer.en.md](context-transfer.en.md) |
| [iglm/investigacion-cientifica-eficiente](https://github.com/iglm/investigacion-cientifica-eficiente) | **Reference method** for cited answers; not a dependency. `internal/research` was landing in this snapshot, with no verified tests or `import`, so it is **not** announced as integrated | Citation gate and cited internet in `internal/web`; when `internal/research` has verifiable tests and wiring, this row is updated in the same change |

## New local code not disguised as an external repo

- **`internal/graph`** exists in the verified tree, with
  `graph.go` and `graph_test.go`: it builds the knowledge graph of
  the Markdown cerebro (notes, `[[wikilinks]]`, Markdown links and
  `#tags`) with the standard library only, locally and at 0 tokens.
  It is imported by `internal/desktop`, which serves it on the
  local `/api/graph` endpoint.
- No external graph-repo integration and no Android graph section
  are claimed here: in this verification the pointable evidence is
  the Go package and its desktop use. If the Android interface
  arrives, it gets documented when it exists and is tested, not
  before.

## Package count: existence is not the same as wiring

When this page was verified, `internal/` had **57 packages**: 53
directories, each with Go code and at least one `*_test.go` file.
That is the number the README declares.

With the same honesty: existing does not prove being wired into
the binary. In that verification, 50 packages were imported by
other Go code in the repo and 3 existed with tests but with no
`import` found outside their own package:

- `internal/chartsvg` — deterministic SVG charts.
- `internal/storage` — bounded state cleanup.
- `internal/telemetry` — false-positive recording.

Those 3 are not announced as a visible binary capability until an
`import` and a verifiable usage path connect them.

In the same snapshot there was also an `internal/research`
directory with Go code but still no verified test file or
`import`: that is why it does **not** enter the count of 53 and is
not announced as a capability. The count is redone in every wave;
if the tree changes — for example, when `research` lands with
tests — this map and the README are updated in the same change.

## What wave 1 does NOT claim

- No other Go repo of the author's is integrated as a dependency:
  `go.mod` declares exactly one, `lectura-web-universal`. If
  another one enters tomorrow, it enters with a `go.mod` line,
  tests and a new row here.
- Optional companions are not embedded in the binary and are not a
  requirement for installation, setup or daily use.
- The author's private cerebro is not part of Chase: it is not
  copied, not linked, and no private data enters this repo.
- No capability is announced on intention, on a design document or
  on code in another repo: only on a pointable package, `import`
  or dependency in this tree.

## Gate for the next wave

A candidate repo enters a later wave only if it passes, in order:

1. **Inventory and license**: repo, exact technology and license
   verified; with no open license, only public ideas, never code.
2. **Chase fit**: local tools first, 0 tokens for the
   deterministic, one binary, no arbitrary shell, no server
   dependency in order to exist.
3. **Declared entry form**: own versioned dependency, Go
   reimplementation, optional companion or method — exactly one,
   the one the evidence supports.
4. **Code and tests in this repo** before announcing: a pointable
   package or `import`, `go vet` and `go test ./...` green.
5. **Bilingual documentation in the same change**: this page,
   [ESTADO.en.md](ESTADO.en.md) if a capability changes, and the
   corresponding version note, in Spanish and English.

That closes wave 1 as a verified map — one Go dependency,
pointable reimplementations, one optional companion and methods
declared as method — and the next wave is born from evidence, not
from enthusiasm.
