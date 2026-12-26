# Plan de independencia del LLM y auditoría de herramientas (`internal/tools`)

Fecha: 2026-12-26

## 1. Auditoría real (evidencia reejecutable)

Verificado con `go vet ./internal/tools/...` y `go test -race -count=1 ./internal/tools/...`:

- **Catálogo vivo**: `ToolCounts()` reporta ahora **136 entradas** en `Catalog()` y **120 subherramientas** en `MasterCatalog120()` → **255 nombres invocables** locales a **0 tokens** (antes 133 / 252).
- **Ejecución determinista real**: `TestAll120ToolsExecuteDeterministically` ejecuta las 120 herramientas maestras con su ejemplo real y verifica el despacho vía `TryMasterCatalog120`.
- **Conteo honesto fijado por test**: `TestReadmeToolCountMatchesCatalog` obliga a que `README.md` y `README.en.md` coincidan exactamente con `ToolCounts()`.

### Debilidades reales encontradas y corregidas en esta iteración

1. **Sin `recover()` en producción en `internal/tools/`** → Corregido:
   - `safeRunMaster` envuelve `runMaster` en `MasterCatalog120()` (`internal/tools/master_120.go`).
   - `TryIn()` incluye `defer recover()` (`internal/tools/tools.go`) para que ningún pánico inesperado en una herramienta tumbe el proceso.
2. **Sin ejecución paralela acotada en `internal/tools/`** → Corregido:
   - Nuevo `internal/tools/parallel_batch.go` con `RunBatch(ctx, jobs, maxWorkers)`:
     - Pool acotado (`DefaultBatchWorkers()` = `min(GOMAXPROCS, 4)`), pensado para no agotar RAM en dispositivos humildes.
     - Cancelación limpia vía `context.Context`.
     - Resultados en el orden original y `recover()` por tarea.
     - Prohibición de anidamiento recursivo en `lote-paralelo`.
3. **3 nuevas herramientas locales 0-tokens** (`internal/tools/zero_ai_extra.go`; `legibilidad-texto` ya existía en `Catalog()` y no se duplicó):
   - `lote-paralelo`: ejecuta múltiples herramientas locales independientes (`||`) en paralelo.
   - `perfil-datos`: perfila CSV o arreglos JSON (tipos, vacíos/nulos, mín/máx/media).
   - `probar-regex`: compila y prueba Go RE2 (tiempo lineal, inmune a ReDoS) con grupos de captura.
4. **32 llamadas inline a `regexp.MustCompile` en `internal/tools/master_120.go`** → Documentado para la siguiente fase de optimización (precompilar a nivel de paquete).

## 2. Por qué NO metemos goroutines ilimitadas

Chase corre también en Termux, mini PCs y equipos con poca RAM. Lanzar goroutines sin límite por cada herramienta solo agrega presión de memoria, contención del GC y riesgo de fugas. La regla de arquitectura es:

- **Sí** usar goroutines cuando hay trabajo independiente (batches de herramientas, lecturas múltiples de archivos/URLs, fan-out de búsqueda web).
- **Siempre** con pool acotado (`<= 4` workers por defecto), `context.Context` con timeout y `recover()`.
- **Nunca** lanzar una goroutine para una suma, un regex corto o un cálculo en memoria de microsegundos.

## 3. Plan por fases para seguir reduciendo dependencia del LLM

| Fase | Objetivo | Estado |
|---|---|---|
| **Fase 1** | Blindaje con `recover()`, ejecutor paralelo acotado (`RunBatch`) y 3 herramientas 0-tokens (`lote-paralelo`, `perfil-datos`, `probar-regex`) | **Hecho** |
| **Fase 2** | Precompilar las 32 regex inline de `master_120.go` a variables de paquete para bajar latencia y asignaciones | Pendiente |
| **Fase 3** | Enrutamiento híbrido por intención natural (sin obligar a recordar nombres de comandos) hacia más herramientas locales seguras | En curso (`internal/agent/natural_intent.go`) |
| **Fase 4** | Herramientas locales adicionales de alto impacto (parser de tablas HTML pegadas, comparador de JSON/CSV fila a fila, validador de YAML/TOML subset, analizador de dependencias `go.mod` local) | Pendiente |
| **Fase 5** | Benchmarks comparativos (`go test -bench`) de `RunBatch` y precompilación regex en equipos de 2–4 cores | Pendiente |
| **Fase 6** | Exponer `lote-paralelo` y `perfil-datos` en flujos conversacionales automáticos y con límite estricto de tokens en `toolCatalogHint()` | Pendiente |
