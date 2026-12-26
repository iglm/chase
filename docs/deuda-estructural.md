# Deuda estructural y hoja de ruta de limpieza

Inventario honesto generado sobre el grafo real de `go list` en **`v0.68`** (2026-12-25):

- Paquetes `internal/` alcanzables transitivamente desde `cmd/chase`: **170**
- Paquetes `internal/` declarados en `scripts/paquetes-experimentales.txt`: **117** (0 entradas obsoletas, 0 huérfanos nuevos; `go list` detectó `internal/datosgis`, antes omitido por el regex de Python)
- Gates de CI en **Go puro** (sin Python obligatorio):
  - `go run ./tools/checkreach` — verifica alcanzabilidad real con `go list`
  - `go run ./tools/checkversion` — verifica coherencia de versión entre `internal/buildinfo`, `docs/ESTADO*.md` y `CHANGELOG*.md`

## Agrupación de los 117 paquetes no enlazados desde `cmd/chase`

| Familia | Cantidad | Plan seguro |
|---|---|---|
| `internal/nuevas/*` | 15 | Evaluar uno a uno: conectar al catálogo maestro o mover a biblioteca externa |
| `internal/campo/*` | 14 | Consolidar bajo fachada `internal/campo` o mantener como librería con tests |
| `internal/formatos/*` | 11 | Consolidar utilidades de parsing/serialización y exponer solo lo usado |
| `internal/red/*` | 11 | Unificar clientes HTTP/red en `internal/web` o `internal/connectors` |
| `internal/nucleo/*` | 7 | Revisar solape con `internal/memory`, `internal/semsearch` y `internal/turnlog` |
| `internal/utilidades/*` | 7 | Promover lo útil a comandos 0 tokens o archivar si está duplicado |
| `internal/datosgis` y `internal/datosgis/*` | 7 | Mantener como módulo opcional hasta requerirse desde CLI/desktop |
| `internal/campovivo/*` | 6 | Mantener aislados en modo simulación/opt-in |
| `internal/media/*` | 5 | Mantener detrás de adaptadores sin CGO |
| `internal/autonomia/*` | 3 | Permanecen aislados (solo simulación con interlocks) |
| `internal/documentos/*` | 3 | Unificar progresivamente con `internal/documents` |
| Otros sueltos (`agenteng`, `androidaudit`, `androidplan`, `cerebro`, `chainlog`, `concurrencia`, `contextpack`, `cosechap1`, `costbasket`, `costrouter`, `datos`, `debloat`, `deploy`, `docdata`, `fakemodel`, `fuentes`, `guardrail`, `memoryledger`, `missionruntime`, `ml`, `ocr`, `optimizacion`, `parsers`, `regresion`, `storage`, `telemetry`, `trading/mtbridge`, `wasmplugin`, `webladder`) | 28 | Reducir por lotes pequeños de 2–3 paquetes por PR con `ci` en verde |

## Regla de trabajo

1. **Nunca** mover masivamente los paquetes de `internal/` en un solo commit.
2. Cada cambio debe pasar `go run ./tools/checkreach`, `go run ./tools/checkversion`, `go vet ./...` y `go test -race`.
3. `internal/agent/` tiene 253 archivos: extraer nuevas capacidades en paquetes enfocados en vez de seguir engordando `agent/`.
