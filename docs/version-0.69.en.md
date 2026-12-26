# Chase v0.69 — 115 wired modules, safe allowlist, standard media flow & pure-Go CI gates

Date: 2026-12-26 · Author: Lucas Mateo Tabares Franco · MIT License

## Highlights

- **115 pure-Go modules wired (`internal/modulos`, `chase modulos`):** 10 parallel batches using real exported calls and `-race` tests, reducing `scripts/paquetes-experimentales.txt` from **117 → 2** test-only packages (`internal/datosgis`, `internal/fakemodel`).
- **Safe allowlist for `ejecutar_modulo` (`modulos.RunSafe`):** the LLM tool only executes pure in-memory compute modules (no arbitrary disk reads, network/SSRF, `storage-gc`, or `wasm-ejecutar`). I/O and network commands stay CLI-only (`chase modulos`).
- **Standard (non-explicit) image & video flow (`internal/model/media_flow.go`, `internal/agent/media_gen.go`):** `generar imagen:`, `generar video:`, and `estado video:` with bounded polling, capped HTTP/HTTPS downloads (`25 MiB` image / `80 MiB` video), atomic `0600` writes, and SHA-256 receipts.
- **Pure-Go CI gates:** `go run ./tools/checkreach` and `go run ./tools/checkversion` (cross-platform, no Python required).
- **CI & Android/Termux fixes:** date-bomb fixed in `TestPruebas1000NaturalForms`, 7 `golangci-lint` issues resolved in `internal/modulos` (`errcheck`, `nilerr`, `ST1005`, `SA1006`), and the 6 new subcommands (`config`, `repomap`, `patch`, `filosofia`, `modulos`, `compact`) added to `normalizeArgs`, `reorderModeAfterFlags`, and the mode switch in `cmd/chase/main.go`.

## Measured size & honest limits

- Linux amd64 binary (with 115 modules + `wazero`): ~`25 MiB` stripped (`-ldflags="-s -w"`), ~`35 MiB` unstripped.
- Release Ed25519 signing stays optional until `CHASE_RELEASE_SIGNING_KEY` is configured in GitHub Secrets.
- Showcase (`chase.lucasmateo.cloud`) and Debian ISO / Rust kernel (`iglm/chase-os`) live in separate repositories.
- Physical hardware tests on OPPO Reno7, HP, Windows, macOS, and USB remain pending by the owner.
