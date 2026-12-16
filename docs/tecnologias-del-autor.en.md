# Technologies from the author's other repositories in Chase

[Español](tecnologias-del-autor.md) · [English](tecnologias-del-autor.en.md)

Author: **Lucas Mateo Tabares Franco** · MIT License · Updated: 2026-12-15

Chase was not born in isolation. It is where technologies, methods
and companions created by the same author in other repositories under
the [`iglm`](https://github.com/iglm) account converge, always adapted
to Chase's philosophy: **Go, one binary, local tools first, 0 tokens
for deterministic work, no arbitrary shell, and no server required to
exist**.

This document is the canonical map of that provenance. It keeps three
things separate that must not be confused:

1. **Integrated**: already lives in Chase's code, with an exact
   package or dependency that can be pointed to.
2. **Optional / companion**: lives in another repository by the author
   and Chase uses it only if the owner connects it; without it, Chase
   stays complete.
3. **Method / reference**: contributes a way of working, researching
   or designing, but is not yet code inside the binary. No integration
   is claimed where none exists.

> The author's private brain is **not** part of Chase or this
> repository: it is not copied, not linked as a dependency, and no
> private data enters here. From the public brain, only generic,
> publishable method is harvested.

## Map of the author's technologies

| Author's repository | Technology or method | Status in Chase | Where it lives / evidence |
|---|---|---|---|
| [iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal) | Metadata-first web-reading engine: anti-SSRF, no session cookies, declared login walls, feeds and citable text | **Integrated as a versioned dependency**, Chase's only Go dependency | `go.mod` (`github.com/iglm/lectura-web-universal`), `internal/web`; detail in [internet-social-cron.en.md](internet-social-cron.en.md) |
| [iglm/turbovec-companion](https://github.com/iglm/turbovec-companion) | The author's own improvements over turbovec: 2/4-bit quantized index, stable IdMap, oversample + exact rerank, dimension guards, hybrid BM25 + semantic fusion with RRF, secret/PII rejection and corpora that never mix | **Integrated, reimplemented in pure Go** so the single binary stays intact | `internal/semsearch` (`TurboIndex`), `internal/memory`, `internal/library`; detail in [turbovec-companion.en.md](turbovec-companion.en.md) and [companions-notebooklm-datos.en.md](companions-notebooklm-datos.en.md) |
| [iglm/turbovec](https://github.com/iglm/turbovec) | Clean fork of upstream turbovec to receive updates without dirtying it with house improvements | **Reference / updates**: improvements live in the companion, not in the fork | Update protocol below; upstream credit in [turbovec-companion.en.md](turbovec-companion.en.md) |
| [iglm/muse-xkit-companion](https://github.com/iglm/muse-xkit-companion) | Reading public X links without an account: canonicalized URL, shared link via FxEmbed and content treated as untrusted data | **Integrated as a reimplemented idea** in web/social reading | `internal/web`, `internal/social`; detail in [internet-social-cron.en.md](internet-social-cron.en.md) |
| [iglm/facebook-companion](https://github.com/iglm/facebook-companion) | Reading public Facebook links without an account and using the official API only for one's own Page | **Integrated as a reimplemented idea** in web/social reading | `internal/web`, `internal/social`; detail in [internet-social-cron.en.md](internet-social-cron.en.md) |
| [iglm/gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) | Go companion for GemBridge: optional delegation, assignments with lease/heartbeat, evidence-and-hash delivery, mechanical verification, hard budget with ledger and fail-closed behavior | **Optional**: Chase works complete without GemBridge, without a server and without Gemini | `internal/gembridge`, `internal/delegate`, `internal/budget`; contract in [contrato-chase-gembridge.en.md](contrato-chase-gembridge.en.md) |
| [iglm/cerebro-muse-publico](https://github.com/iglm/cerebro-muse-publico) | Public bilingual continuity method: fragment memory, short index, producer ≠ verifier, evidence before closing, hard rules and context transfer without degradation | **Method integrated** into memory, planning, verification and `/context-transfer`; no private data | `internal/memory`, `internal/packer`, `internal/plan`, `internal/transfer`; detail in [context-transfer.en.md](context-transfer.en.md) |
| [iglm/investigacion-cientifica-eficiente](https://github.com/iglm/investigacion-cientifica-eficiente) | Research method: real sources opened and read, verifiable citations, labeled evidence strength, retraction control and citation style by destination/discipline | **Reference method** for cited answers and research; not a binary dependency | Citation gate and cited internet in `internal/web`; deeper integration follows the author's repository inventory |
| The author's own repositories and systems (created by Lucas, not only forks) | Tools, engines, companions and systems the author keeps creating or improving | **Inventory and integration in batches**: technology, license and fit are classified first; then adapted to Go only if it strengthens Chase's philosophy | This map is updated when an integration is verified in code; anything unverified stays a reference, not a promise |

## How an author's technology is adapted into Chase

A repository being by the same author does not mean copying it whole.
Adaptation always passes the same filter:

1. **Local tools first.** If deterministic Go solves the task at
   0 tokens, no model or service is called.
2. **One binary.** Nothing requiring a native runtime, model download
   or fragile installer enters the binary. If the original technology
   is Rust/Python/Node, its measured design is reimplemented in Go
   stdlib or it stays as an optional companion outside the binary.
3. **Dependency only if own, versioned and light.** Today the only Go
   dependency is `lectura-web-universal`, by the same author and MIT.
   Everything else is standard library.
4. **Privacy by construction.** Separate corpora, secrets never
   embedded or logged, keys only via environment/Keystore, atomic
   0600 state and fail-closed behavior on doubtful paths or
   permissions.
5. **Truly optional.** Server, GemBridge, Gemini, Telegram and
   WhatsApp are optional hands or channels. Removing them does not
   amputate Chase.
6. **Evidence before announcing.** A technology is marked
   “integrated” only with a package, test or dependency that can be
   pointed to in the repository. If it is only an idea or method, it
   is labeled as such.

## When the author updates a companion, Chase finds out

The author's companions evolve in their own repositories. So Chase
neither falls behind nor copies blindly, the protocol is:

1. The companion publishes its improvement with documentation and
   tests in its own repository (for example, `docs/CHASE.md` in
   `turbovec-companion`).
2. In Chase, the change is reviewed against this map: what improves,
   what license applies, what breaks and whether it still fits
   Go/one binary.
3. Only the part that strengthens Chase is adapted, with regression
   tests for the real case and bilingual ES/EN documentation.
4. This map and the matching version note are updated; the user
   receives it through `/update` with an improvements report.
5. If the improvement does not fit (weight, license, native
   dependency or token spend), it is recorded as a reference or
   optional companion, with the reason written down. It is not forced.

That way, updating one of the author's companions feeds Chase without
turning it into a monolith: each repository remains owner of its
technology and Chase takes the adapted, tested and documented version.

## Credits and licenses

- Chase and the author's own repositories cited here are by **Lucas
  Mateo Tabares Franco**, MIT licensed unless a repository declares
  otherwise.
- When an author's companion improves a third-party project, upstream
  credit stays explicit and is never disguised as original work:
  turbovec is by RyanCodrai (MIT), GemBridge is by mingzi206-gh (MIT)
  and muse-xkit is by Jonnyhlkw (MIT). The author's companion adds the
  house improvements on top of that base.
- From projects without an open license, only public ideas are taken,
  never code or text. From strong copyleft licenses (AGPL/GPL), no
  code is embedded in Chase; at most, a separate optional external
  service.
- The harvest of ideas from third-party agents (Hermes, OpenClaw,
  OpenCode, Claude Code, PicoClaw, jcode and others) is documented
  separately in [cosecha.en.md](cosecha.en.md), so it is not mixed
  with the author's own technologies in this map.

## What never enters, even if it is the author's

- The private brain, personal data, district data, keys, tokens or
  any secret.
- Cookie/session scraping, filter evasion or paths that put the
  owner's accounts at risk.
- Native dependencies or downloads that break Windows, Android,
  Termux or the single binary.
- Features that burn tokens by design: full history every turn,
  always-loaded skills or a model for what a local tool already
  solves exactly.

Chase is, in short, the house where the author's technologies meet
already adapted: universal web reading, turbovec-companion semantic
memory, account-free social companions, optional GemBridge delegation
and the public continuity and research method, all stitched together
in light, verifiable Go.
