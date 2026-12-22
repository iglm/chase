# Chase 0.52 — safe file explorer

Author: Lucas Mateo Tabares Franco · MIT License

RustyFiles audit patterns from 2026-12-22 reimplemented in Go, standard library only, in `internal/archivos`, with the `chase archivos` subcommand: cancellable paged listing, bounded preview, read-only ZIP/tar with escape/link/bomb defenses, copy/move with plan/conflict/receipt/hash, quarantine/restore with manifest, bulk rename with preview/undo, name search with declared coverage, and effect records.

No Rust/GPUI code is copied, Ferry is not enabled, and no file is executed. ChaseOS receives this capability in its next pin and ISO pass.
