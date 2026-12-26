# Chase v0.69 — 115 módulos cableados, allowlist segura, flujo imagen/video y CI en Go puro

Fecha: 2026-12-26 · Autor: Lucas Mateo Tabares Franco · Licencia MIT

## Novedades principales

- **115 módulos Go puros cableados (`internal/modulos`, `chase modulos`):** 10 lotes paralelos con llamadas reales exportadas y pruebas `-race`, bajando `scripts/paquetes-experimentales.txt` de **117 → 2** paquetes exclusivos de pruebas (`internal/datosgis` e `internal/fakemodel`).
- **Allowlist segura en `ejecutar_modulo` (`modulos.RunSafe`):** la herramienta del modelo solo ejecuta módulos puros de cálculo en memoria (sin lectura arbitraria de disco, sin red/SSRF, sin `storage-gc` y sin `wasm-ejecutar`). Los comandos con E/S o red quedan solo bajo CLI (`chase modulos`).
- **Flujo estándar (no explícito) de imágenes y videos (`internal/model/media_flow.go`, `internal/agent/media_gen.go`):** `generar imagen:`, `generar video:` y `estado video:` con *polling* acotado, descarga HTTP/HTTPS limitada (`25 MiB` imagen / `80 MiB` vídeo), escritura atómica `0600` y recibo SHA-256.
- **Gates de CI migrados a Go puro:** `go run ./tools/checkreach` y `go run ./tools/checkversion` (multiplataforma, sin depender de Python).
- **Estabilidad de CI y Android/Termux:** bomba de fecha corregida en `TestPruebas1000NaturalForms`, 7 avisos de `golangci-lint` resueltos en `internal/modulos` (`errcheck`, `nilerr`, `ST1005`, `SA1006`), y los 6 subcomandos nuevos (`config`, `repomap`, `patch`, `filosofia`, `modulos`, `compact`) añadidos a `normalizeArgs`, `reorderModeAfterFlags` y la lista de modos en `cmd/chase/main.go`.

## Tamaño medido y límites honestos

- Binario Linux amd64 en `v0.69` (con los 115 módulos + `wazero`): ~`25 MiB` stripped (`-ldflags="-s -w"`), ~`35 MiB` sin strip.
- Firma Ed25519 de releases sigue opcional hasta que el dueño cargue `CHASE_RELEASE_SIGNING_KEY` en GitHub Secrets.
- Vitrina (`chase.lucasmateo.cloud`) e ISO Debian / kernel Rust (`iglm/chase-os`) viven en repositorios separados y se actualizan de forma coordinada.
- Pruebas físicas en OPPO Reno7, HP, Windows, macOS y USB siguen pendientes de ejecución por el dueño.
