# Chase 0.13.0 — Master catalog of 120 tools

[Español](version-0.13.0.md)

Master catalog by Lucas Mateo Tabares Franco & Gemini, evaluated and applied as an expansion (the complete second copy, not a duplicate): 120 deterministic Go tools, standard library only, 0 tokens, in 12 families of 10: context/memory, reasoning and decision, local search, code/DevOps, data, documents/citation, time/scheduling, finance, reference health (non-medical), travel/logistics, learning, and local security.

Contract: dispatch only by explicit name "name: data" via `TryMasterCatalog120`, output "Resultado `name`: …", errors "Error en `name`: …", and a numbered listing with "catalogo 120". It never hijacks ordinary conversation or "herramientas". No shell, no network, no new dependencies; path inspection only inside an authorized root with resolved symlinks and fail-closed behavior; the secret detector never shows values; input capped at 8,000 runes; ES/EN numbers with comma lists.

Verification: `TestAll120ToolsExecuteDeterministically` runs all 120 with their examples, IDs 1–120 with no duplicates, `ZeroCost`, and dispatch; `go vet ./...` and `go test ./...` green across 42 packages on the server.

Installers refreshed in this stable release at Lucas Mateo Tabares Franco's request (2026-12-15): Linux amd64/arm64/armv7/armv6/386/riscv64/ppc64le/s390x, `.deb` packages for amd64/arm64/armhf/i386, Windows amd64, macOS Intel/Apple Silicon, Termux/Android ARM64, and the native Android APK with voice/OCR, all with `SHA256SUMS.txt`. The APK uses `versionCode` 1300 so it updates over earlier versions.
