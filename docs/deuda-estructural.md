# Deuda estructural y estado real de alcanzabilidad

Inventario honesto verificado sobre el grafo real de `go list` (2026-12-26):

- **Paquetes de producción cableados vía `internal/modulos` (`chase modulos`):** **115/115** (lotes `batch1`, `batch2` y `lote_01`–`lote_10`, todos con llamadas reales exportadas y pruebas `-race`, cero imports en blanco `_`).
- **Paquetes `internal/` restantes en `scripts/paquetes-experimentales.txt`:** **2** (ambos exclusivamente de pruebas):
  1. `internal/datosgis` — solo contiene `resto_test.go` (sin código Go importable).
  2. `internal/fakemodel` — mock de pruebas; intencionalmente excluido del binario de producción.
- **Gates de CI en Go puro (sin Python obligatorio):**
  - `go run ./tools/checkreach` — verifica alcanzabilidad real con `go list`.
  - `go run ./tools/checkversion` — verifica coherencia de versión entre `internal/buildinfo`, `docs/ESTADO*.md` y `CHANGELOG*.md`.

## Siguiente mejora estructural recomendada

- `internal/agent/` sigue concentrando >250 archivos: mantener las nuevas capacidades en paquetes enfocados (como `internal/modulos`, `internal/repomap`, `internal/patchedit`, `internal/compact`, `internal/turnlog`).
- Revisar periódicamente los 6 PRs de Dependabot y mantener `go vet`, `go test -race` y `checkreach` en verde.
