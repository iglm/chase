# Chase 0.37 — Reconciled tree: no front lost

[Español](version-0.37.md) · [English](version-0.37.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Single coordinated repair (2026-12-20 night): parallel fronts uploaded from stale bases and overwrote each other; main lost waves 5-9 twice (`internal/nucleo` at 0 files on the 0.36 HEAD). This version restores the full tree on the current HEAD without losing any front: waves 5-9 (core/memory multiuser RAG, general science, live field, data/GIS, gated autonomy), 0.34 commands (real /status and /restart plus the full set), general management (accounting, notes, coffee growers), strengthened local tools with model-free discovery, bare-number /model, and the price Excel with the local HTTP 400 fixed. Both fronts that published as "0.36" are merged and the version grows coherently to 0.37.

0.33 red-CI fixes: race in lazy management-store initialization across parallel clones (init mutex), compound memory+calculation requests no longer hijacked by the memory command (they cross in the swarm with deterministic calculation), general help with the swarm section and declared limits, and the tools battery no longer demanding determinism from live-network examples (real latency) nor running them twice against the internet.

Live catalog: 133 entries, 252 callable names. Installers and ISO await Lucas's word; server deployed on 0.37.
