# Harvesting our own companions for the local NotebookLM and data

[Español](companions-notebooklm-datos.md) · [English](companions-notebooklm-datos.en.md)

Author: Lucas Mateo Tabares Franco · MIT License · 2026-12-15

Review of Lucas's own repos `iglm/turbovec-companion`,
`iglm/muse-xkit-companion`, `iglm/facebook-companion`,
`iglm/gembridge-companion-go`, `iglm/lectura-web-universal` and the
Muse cerebro (public, MIT; the private one contributes method only,
never data), to merge ideas into Chase's local NotebookLM
(`internal/library`, BM25 with citations) and its data handling.

## Already merged (verified in code)

| Source | Already in Chase | Where |
|---|---|---|
| lectura-web-universal (own, MIT) | Metadata-first link reader, anti-SSRF, no cookies, login wall declared | `internal/web` imports `github.com/iglm/lectura-web-universal/lector` |
| muse-xkit-companion (own, MIT; upstream muse-xkit by Jonnyhlkw, MIT) | Shared X link via FxEmbed, canonical URL, untrusted text | `internal/web`, `internal/social` |
| facebook-companion (own, MIT) | Public Facebook link without an account; official API only for the owner's Page | `internal/web`, `internal/social` |
| gembridge-companion-go (own, MIT; GemBridge by mingzi206-gh, MIT) | Optional delegation, hard budget with ledger, fail closed | `internal/gembridge`, `internal/budget`, `internal/delegate` |
| Muse cerebro (method) | Fragment memory, <10 KB index, producer != verifier | `internal/memory`, `internal/packer` |

## Merged in this batch: `internal/semsearch`

From **turbovec-companion** (own, MIT; upstream turbovec by
RyanCodrai, MIT), reimplemented in pure Go, standard library only,
zero new dependencies:

1. **Deterministic ES/EN hashing embeddings** (unigrams + bigrams,
   accent folding, stopwords): 0 tokens, no model, no service.
   Lexical, strong on entities/proper names; no synonym promises.
2. **One corpus per index, never mixed** (books / cerebro /
   district / data), privacy as a corpus property: a `privado`
   corpus **refuses non-local embedders** (fail closed) and is
   never packaged for publication.
3. **Honest ingest**: secret-looking chunks are rejected and
   counted; tabular PII columns (name, ID, phone, email, address)
   are never embedded — key for district data and spreadsheets in
   the library.
4. **Hybrid RRF fusion** (reciprocal-rank fusion, k=60): fuse the
   `internal/library` BM25 ranking with the hashing ranking (and
   tomorrow a local semantic embedder) instead of trusting either
   alone. Measured in turbovec-companion: hybrid P@10 0.5043 vs
   0.3814 (semantic) and 0.3643 (hashing) alone.
5. **Citation sidecar**: every `Doc` carries a stable `ID`,
   `Source` and `Title`, to cite source + page/chapter/sheet as
   the library already does.

Integration point (next step, without touching the library under
construction): `Library.Search` returns its BM25 ranking,
`semsearch.Corpus.Search` its own over the same chunks, and
`semsearch.RRFFuse` yields the final order with citations intact.
A link read via lectura-web-universal can enter as a `Doc` with
the canonical URL as `Source`, marked untrusted.

## Deliberately NOT copied, and why

- **turbovec (Rust/Python) and fastembed/ONNX**: MIT, but a native
  dependency plus a model download break the single lightweight
  binary and widen the supply chain. The `Embedder` interface
  leaves the door open to a future local model under the same
  privacy guard, with nothing embedded today.
- **Cookie/session scraping** (the "risky legs" xkit-companion
  switches off: Tor, Nitter, syndication...): unsafe and against
  platform rules. Shared link only, public metadata, official APIs.
- **Private cerebro / district data**: only the method is
  harvested; no personal data enters Chase or this repo.
- **gembridge-companion-go's 48 MCP tools**: Chase already has
  delegation and budget; copying the whole queue would make it the
  heavy agent it was born not to be.

Verification: `go vet ./internal/semsearch/` and
`go test ./internal/semsearch/` green (accents/entity, private
corpus vs external embedder, secret/PII rejection, RRF).
