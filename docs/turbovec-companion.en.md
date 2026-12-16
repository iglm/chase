# TurboVec and Lucas's companion in Chase

Chase does use [turbovec](https://github.com/RyanCodrai/turbovec)
technology (MIT) and, above all, the improvements in
**Lucas Mateo Tabares Franco**'s own companion,
[iglm/turbovec-companion](https://github.com/iglm/turbovec-companion) (MIT).
The clean fork [iglm/turbovec](https://github.com/iglm/turbovec) takes
upstream updates; the companion is where the house improvements live.

## What was there and what was missing

The first-folder library already harvested it: deterministic ES/EN
concept hashing, RRF fusion with BM25, secret-looking chunk
rejection, and corpora that never mix.

The **cerebro memory** was still BM25-only: asking about "abonado"
missed the paragraph that only says "fertilizacion". And the
turbovec-style quantized index was not a reusable piece.

## What is integrated now (M-212)

- `internal/semsearch/turbovec.go` — `TurboIndex` in pure Go:
  IdMap with stable ids (duplicates fail closed), scalar
  quantization at **4-bit** (default) or **2-bit** only (companion
  guard for upstream #561/#543/#568), weak-block dims rejected
  (#309: use 256, 384 or 512), **oversample x4** preselection with
  **exact rerank** by dequantized cosine, allowlist, serialized
  search per index (#569/#336), bounded chunk adds (#571), binary
  persistence with SHA-256 failing closed on corruption, and a
  `RecallAtK` audit against exact search. At 384 dims and 4-bit:
  192 bytes/vector vs 1536 as float32 (8x smaller).
- `internal/memory` — cerebro memory is now **hybrid**: BM25 plus
  the TurboIndex semantic ranking fused by weighted RRF (1 / 1.2),
  kind/freshness weight on top, a 0.25 cosine floor for
  semantic-only hits, and secret-looking paragraphs never embedded
  (BM25 only). All local, deterministic, 0 tokens; `status` shows
  indexed paragraphs and packed vs float32 bytes.
- The heavy library keeps its int8 sidecar and the same fusion;
  the new index is the shared piece for memory and future corpora.

## Why turbovec Rust/Python is not linked into the binary

Chase is one static binary for Windows, macOS, Linux, Android and
Termux. A native Rust/Python dependency would break that (and the
APK). What is integrated is the companion's measured design
reimplemented in stdlib Go, without claiming upstream's SIMD
kernels: at personal scale the measured win is size and 0-token
local recall. A corpus of millions would use upstream turbovec via
the companion, outside the binary. A real local or auxiliary
embedder can replace hashing behind the same privacy guard: a
private corpus never accepts an external embedder.

Companion reference measurements: hybrid RRF P@10 0.5043 vs
0.3814/0.3643 for either side alone; quantized recall@10 0.9667
and 1.0 after rerank in its audit sample.
