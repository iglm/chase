# Chase 0.19 — Goroutine closure checked: lock-free memory and per-chat lanes

Author: Lucas Mateo Tabares Franco · MIT License

On 2026-12-19 Lucas brought a consolidated goroutine closure
note from another team. It was read as external data to
verify, not as an order, and checked against the current
code. Most of it was already superseded: double brain
reading, the ordered library window, parallel engine
probing, model cancellation, and the three hardenings landed
in 0.13, and the filita already ran up to 8 parallel
subagents per chat with different chats at once.

## New work built

Brain memory now publishes an immutable snapshot with
`atomic.Pointer`. Before, every search took the full lock,
refreshed inside it, and retokenized the whole brain, so
several chats got in each other's way. Now readers search
lock-free on the current snapshot, a single refresher builds
the new snapshot and swaps it at once, and if refresh fails
the previous snapshot keeps serving with the error declared.
Term counts and lengths are computed once at load.

Measured with 400 notes and concurrent search, same case:
about 128 ms per operation before and about 2.8 ms after,
with simultaneous-reader, on-disk-change, and failed-refresh
tests green under the race detector.

Telegram serves different chats in parallel lanes with a
global cap of 8, keeping order inside each chat and durable
enqueueing before processing. A slow send to one chat no
longer stalls polling for the others.

## Discarded with reason

Parallel graph reading gained nothing measurable, about
325 ms before and 318 ms after with 400 notes, because the
cost sits in the serial analysis that defines names and
edges; it was discarded and the measurement stays as a
benchmark. Per-page OCR has no real engine or pipeline to
parallelize today, only the contract, so no capability was
invented. Downloads and model fallback stay serial for hash
integrity and the hard spend limit: never parallel models
out of impatience.

The release ships on every platform and the server, per the
permanent rule since 0.11.
