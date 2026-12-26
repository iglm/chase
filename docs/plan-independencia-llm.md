# Plan de independencia del LLM y auditoría de herramientas (`internal/tools`)

Fecha: 2026-12-26

## 1. Auditoría real (evidencia reejecutable)

Verificado con `go vet ./internal/tools/...` y `go test -race -count=1 ./internal/tools/...`:

- **Catálogo vivo**: `ToolCounts()` reporta ahora **156 entradas** en `Catalog()` y **120 subherramientas** en `MasterCatalog120()` → **275 nombres invocables** locales a **0 tokens** (incluye los 7 ports políglotas en Go puro: `fuzzy-match`, `simhash-dup`, `extraer-claves`, `json-patch`, `html-a-md`, `cola-mmc`, `walkforward-paper`, más automejora reforzada y `semsearch.LocalStore` persistente).
- **Ejecución determinista real**: `TestAll120ToolsExecuteDeterministically` ejecuta las 120 herramientas maestras con su ejemplo real y verifica el despacho vía `TryMasterCatalog120`.
- **Conteo honesto fijado por test**: `TestReadmeToolCountMatchesCatalog` obliga a que `README.md` y `README.en.md` coincidan exactamente con `ToolCounts()`.

### Debilidades reales encontradas y corregidas

1. **Sin `recover()` en producción en `internal/tools/`** → Corregido:
   - `safeRunMaster` envuelve `runMaster` en `MasterCatalog120()` (`internal/tools/master_120.go`).
   - `TryIn()` incluye `defer recover()` (`internal/tools/tools.go`) para que ningún pánico inesperado tumbe el proceso.
2. **Sin ejecución paralela acotada en `internal/tools/`** → Corregido:
   - `internal/tools/parallel_batch.go` con `RunBatch(ctx, jobs, maxWorkers)` (`<= 4` workers por defecto, cancelación con `context.Context`, orden preservado y `recover()` por tarea).
3. **27 patrones regex inline en `internal/tools/master_120.go`** → Corregido (Fase 2):
   - Precompilados una sola vez a nivel de paquete para reducir CPU y asignaciones.
4. **8 nuevas herramientas locales 0-tokens en total**:
   - `internal/tools/zero_ai_extra.go`: `lote-paralelo`, `perfil-datos`, `probar-regex`.
   - `internal/tools/local_power_suite.go`: `indicadores-paper`, `backtest-paper`, `grafico-svg`, `analitica-negocio`, `rag-local-bm25`.

## 2. Por qué NO metemos goroutines ilimitadas

Chase corre también en Termux, mini PCs y equipos con poca RAM. Lanzar goroutines sin límite por cada herramienta solo agrega presión de memoria, contención del GC y riesgo de fugas. La regla de arquitectura es:

- **Sí** usar goroutines cuando hay trabajo independiente (batches de herramientas, lecturas múltiples de archivos/URLs, fan-out de búsqueda web).
- **Siempre** con pool acotado (`<= 4` workers por defecto), `context.Context` con timeout y `recover()`.
- **Nunca** lanzar una goroutine para una suma, un regex corto o un cálculo en memoria de microsegundos.

## 3. Plan por fases y matriz Go puro vs Python

| Fase | Objetivo | Estado |
|---|---|---|
| **Fase 1** | Blindaje con `recover()`, ejecutor paralelo acotado (`RunBatch`) y 3 herramientas 0-tokens (`lote-paralelo`, `perfil-datos`, `probar-regex`) | **Hecho** |
| **Fase 2** | Precompilar los 27 patrones regex inline de `master_120.go` a variables de paquete | **Hecho** |
| **Fase 2b** | Suite local 0-tokens: `indicadores-paper`, `backtest-paper`, `grafico-svg`, `analitica-negocio`, `rag-local-bm25` | **Hecho** |
| **Fase 3** | Enrutamiento híbrido por intención natural hacia más herramientas locales seguras | En curso (`internal/agent/natural_intent.go`) |
| **Fase 4** | Ampliar manipulación documental (PDF/DOCX/XLSX) apoyándose en paquetes existentes (`internal/pdfread`, `internal/xlsxwrite`, `internal/office`, `internal/docdata`, `internal/documentos`) | Pendiente |
| **Fase 5** | Benchmarks comparativos (`go test -bench`) en equipos de 2–4 cores | Pendiente |

### Matriz honesta: qué va en Go puro (sin Python) vs qué sí requiere Python/motor externo

| Capacidad | En Go puro dentro de Chase | ¿Requiere Python? |
|---|---|---|
| Estadística, series de tiempo, BI, KPIs, unit economics, embudos | Sí (`ciencia-datos`, `perfil-datos`, `analitica-negocio`) | No |
| Indicadores técnicos y backtesting *paper* (acciones/cripto) | Sí (`indicadores-paper`, `backtest-paper`, `chase-trading-analitico-paper`) | No (solo análisis educativo, sin órdenes reales) |
| Gráficos SVG/PNG/ASCII | Sí (`grafico-svg`, `graficos`, histograma ASCII, caja Tukey, mapa IDW) | No |
| RAG local (chunking + BM25 + citas + índice híbrido) | Sí (`rag-local-bm25`, `semsearch`, turbovec-companion) | No |
| Documentos locales (leer PDF, escribir XLSX, Office/DOCX básico) | Sí (`pdfread`, `xlsxwrite`, `office`, `docdata`, `documentos`) | Solo OCR pesado, PDFs escaneados o renderizado fiel de Word/LibreOffice |
| Regex segura, hashes, JSON/CSV, batch paralelo acotado | Sí (`probar-regex`, `lote-paralelo`, `master_120.go`) | No |
| Deep learning / entrenamiento GPU / difusión de imagen/video local | No viable en stdlib Go puro | Sí (o API remota estándar) |
