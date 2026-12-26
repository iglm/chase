# Handoff para agente IA: 80 mejoras pendientes de Chase (`v0.73` → `v0.74+`)

> **Instrucción para el agente ejecutor:** Implementa estas **80 mejoras reales** en **Go puro (`CGO_ENABLED=0`, solo stdlib salvo paquetes ya en `go.mod`)**, en **olas pequeñas de 8–10 ítems** con archivos disjuntos, pruebas `-race` por paquete y commits limpios. No inventes conteos ni resultados; ejecuta siempre los gates antes de hacer push.

## Contexto actual del repo (`main`)
- **Repositorio:** `https://github.com/iglm/chase` (rama `main`)
- **Versión vigente:** **`v0.73`** (`internal/buildinfo/buildinfo.go`)
- **Commit base:** `6bb87de`
- **Conteo real verificable:** **`163` entradas / `282` nombres invocables** locales a 0 tokens (`tools.ToolCounts()`).
- **Ya implementado en `v0.72`–`v0.73` (no repetir):** `crear_pdf` (con `GRAFICO:` barras/línea/dispersión), `crear_word` (`.docx`), `crear_pptx` (`.pptx`), `internal/documents/export_pdf.go`, `internal/office/docx_hf.go`, `internal/graficos/{apiladas,spark_confusion,png_extra}.go`, `internal/estadistica/{noparam,ab_mde}.go`, `internal/biz/{pivot_saas,fin_mc}.go`, `internal/trading/{risk_metrics,mc_dd}.go`, `internal/tools/{pine_templates,resilience_go,text_polish_go,wave20_suite}.go`, `internal/semsearch/{cite,manifest}.go`, `internal/automejora/informe_eficiencia.go`, `internal/agent/{attach_guard,salidas_gc,rag_store}.go`.

## Reglas obligatorias
1. **Go puro, cero CGO y cero dependencias externas nuevas** en `go.mod`.
2. **Privacidad y seguridad:** nunca guardar ni adjuntar secretos; escrituras persistentes atómicas con modo `0600`; validar rutas contra *path traversal* y symlinks (`EvalSymlinks`).
3. **Trading estrictamente *paper*** en herramientas de chat/análisis (cero órdenes reales ni claves de exchange).
4. **Sin generación de imágenes/video explícito ni sin censura** (mantener solo flujo estándar).
5. **No inflar `toolCatalogHint()`:** exponer herramientas nuevas vía `internal/tools/` (`Catalog()` + `TryIn()`) o como descubribles. Si cambia `len(Catalog())`, actualizar el conteo real en `README.md` y `README.en.md` (`TestReadmeToolCountMatchesCatalog`).
6. **No dejar paquetes huérfanos:** todo paquete nuevo en `internal/` debe ser importado desde `cmd/chase` o justificado en `scripts/paquetes-experimentales.txt`.

## Gates de verificación (correr al final de cada ola)
```bash
gofmt -l internal/ cmd/
go vet ./internal/... ./cmd/chase/...
go test -race -count=1 ./internal/tools/... ./internal/agent/... ./internal/biz/... ./internal/estadistica/... ./internal/graficos/... ./internal/semsearch/... ./internal/trading/... ./internal/automejora/...
go run ./tools/checkversion
go run ./tools/checkreach
```

---

## Ola 1 — Documentos y Office reales (1–10)
- [x] **1.** Incrustar gráficos PNG/JPEG de `internal/graficos` dentro de `crear_word` (`word/media/` en `internal/documentos/office/docx.go` + directiva `GRAFICO:` en `internal/agent/crear_office.go`).
- [x] **2.** Incrustar gráficos PNG/JPEG dentro de `crear_pptx` (`ppt/media/` en `internal/documentos/office/pptx.go` + directiva `GRAFICO:` en `internal/agent/crear_office.go`).
- [x] **3.** Soportar `GRAFICO: velas | ...` en `internal/agent/crear_pdf_chart.go` (renderizar OHLC en PNG → JPEG).
- [x] **4.** Unificar `internal/pdfread` y `internal/documentos/pdf` en un solo motor con `Limits`, expansión `ObjStm` y predictores PNG/TIFF.
- [x] **5.** Extraer coordenadas `(x0, y0, x1, y1)` por palabra en el lector PDF para detectar tablas (estilo `pdfplumber` ligero).
- [x] **6.** Detectar y ordenar texto PDF en doble columna usando las coordenadas `(x, y)`.
- [x] **7.** Añadir soporte de subconjuntos TTF Unicode en `internal/documentos/pdf/generar.go` para caracteres fuera de WinAnsi.
- [x] **8.** Soportar lectura de `mergeCells` y estilos básicos en `internal/office/zipxml.go`.
- [x] **9.** Añadir mini-evaluador puro Go (`SUM`, `AVERAGE`, `MIN`, `MAX`, `COUNT`) al escribir `.xlsx` en `internal/xlsxwrite` para poblar valores cacheados `<v>`.
- [x] **10.** Exportar notas de `internal/documents` (`carta`, `informe`, `acta`) también a `.docx`, e implementar lectura real de `.ods`/`.odt` alineada con `internal/documentos/flujo.go`.

## Ola 2 — Gráficos y visualización (11–20)
- [ ] **11.** Soportar eje X de fechas ISO (`YYYY-MM-DD`) en `internal/graficos/svg.go` (`LineasSVG`) y `internal/graficos/velas.go` (`VelasSVG`).
- [ ] **12.** Añadir overlays opcionales de SMA/EMA y bandas de Bollinger directamente sobre `VelasSVG`.
- [ ] **13.** Añadir doble eje Y opcional en `internal/graficos` (ej. precio + volumen o ingresos + margen %).
- [ ] **14.** Añadir modo oscuro automático (`prefers-color-scheme`) opcional en `Opciones` de `internal/graficos`.
- [ ] **15.** Unificar `internal/agent/chart_answer.go` para reutilizar 100 % de `internal/graficos` sin renderizadores duplicados.
- [ ] **16.** Cablear `MatrizConfusionSVG` (`internal/graficos/spark_confusion.go`) como herramienta `matriz-confusion-svg` en `internal/tools/`.
- [ ] **17.** Cablear `BarrasApiladasSVG` (`internal/graficos/apiladas.go`) como herramienta `barras-apiladas-svg` en `internal/tools/`.
- [ ] **18.** Cablear `HistogramaPNG` y `CajaPNG` (`internal/graficos/png_extra.go`) en `internal/agent/ciencia_datos.go` (`graficar_datos`).
- [ ] **19.** Añadir `Tooltip` `<title>` en los puntos de `AreaSVG` y `BarrasApiladasSVG` si falta en algún caso borde.
- [ ] **20.** Añadir tests de salida determinista SVG/PNG para caracteres especiales (`<`, `>`, `&`, tildes, `ñ`) en los nuevos gráficos.

## Ola 3 — Ciencia de datos, estadística y BI (21–30)
- [ ] **21.** Exponer `PruebaTPareada`, `CorrelacionPearson` y `CorrelacionSpearman` (ya existen en `internal/estadistica`) dentro de `internal/tools/ciencia_datos.go`.
- [ ] **22.** Cablear `FisherExact` (`internal/estadistica/noparam.go`) como herramienta `fisher-exact` en `internal/tools/`.
- [ ] **23.** Cablear `MDEAbsolutoAB` (`internal/estadistica/ab_mde.go`) dentro de `prueba-ab` (`internal/tools/wired_suite.go`).
- [ ] **24.** Cablear `GroupBy`, `InnerJoin` y `LeftJoin` (`internal/biz/table.go`) como herramienta `tabla-sql-lite` a 0 tokens.
- [ ] **25.** Cablear `PivotTable` (`internal/biz/pivot_saas.go`) como herramienta `pivot-tabla` a 0 tokens.
- [ ] **26.** Cablear `Winsorize` (`internal/biz/outliers.go`) como submodo de `outliers-iqr` devolviendo la serie limpia.
- [ ] **27.** Cablear `MonteCarloBudget` (`internal/biz/fin_mc.go`) dentro de `van-tir` o como herramienta `montecarlo-presupuesto`.
- [ ] **28.** Añadir descomposición estacional aditiva/multiplicativa básica en `internal/series`.
- [ ] **29.** Añadir soporte para múltiples archivos CSV adjuntos en `analizar_tabla` (cruce directo vía `InnerJoin`/`LeftJoin`).
- [ ] **30.** Exponer `ReadDOCXHeadersFooters` (`internal/office/docx_hf.go`) al inspeccionar documentos `.docx` desde el agente.

## Ola 4 — Trading analítico *paper* (31–40)
- [ ] **31.** Cablear `internal/trading/ta/extra.go` (`OBV`, `CCI`, `MFI`, `Supertrend`, `Donchian`, `Keltner`, `WilliamsR`, `ROC`) en `internal/trading/trading.go` y `ta.Analyze`.
- [ ] **32.** Exponer `EquityCurveSVG` directamente desde `backtest-paper` y `walkforward-paper` en `internal/tools/`.
- [ ] **33.** Añadir herramienta `correlacion-movil-paper` (correlación rolling entre dos series de precios pegadas).
- [ ] **34.** Unificar `pine-script` y `pine-plantilla` en `internal/tools/` para que `pine-script` también ejecute `ValidatePineV5`.
- [ ] **35.** Separar claramente en `/status` el estado *paper* vs cualquier ruta opt-in de `internal/trading/broker` (banner explícito).
- [ ] **36.** Añadir exportador de diario *paper* a Excel `.xlsx` con fórmulas vivas de `Win Rate` y `Profit Factor`.
- [ ] **37.** Añadir modo configurable `periodos=365` (cripto) vs `252` (acciones) en `indicadores-paper` (`internal/tools/local_power_suite.go`).
- [ ] **38.** Añadir cálculo de `SortinoRatio` y `CalmarRatio` desde serie de precios directa en `var-paper`.
- [ ] **39.** Añadir test de regresión garantizando que `internal/tools/` nunca importa `internal/trading/broker` ni `internal/trading/mtbridge`.
- [ ] **40.** Añadir triggers naturales seguros en `internal/agent/natural_intent.go` para `var-paper`, `van-tir`, `saas-nrr`, `mann-whitney` y `pine-plantilla` (con tests negativos de no secuestro).

## Ola 5 — RAG local, memoria y búsqueda (41–50)
- [ ] **41.** Exponer `a.ragStore()` mediante comandos de chat/CLI (`rag agregar`, `rag buscar`, `rag borrar`, `rag estado`) en `internal/agent/sin_ia_tools.go`.
- [ ] **42.** Añadir índice invertido BM25 persistente dentro del sidecar de `internal/semsearch/store.go` (evitar escaneo lineal en colecciones grandes).
- [ ] **43.** Unificar `runRAGLocalBM25` (`internal/tools/local_power_suite.go`) y `internal/semsearch/decision_rerank.go` en una sola implementación BM25.
- [ ] **44.** Añadir filtros por `tags`, `lang`, `mtime` y rango de fechas en `LocalStore.SearchHybrid`.
- [ ] **45.** Integrar `SimHash64` (`internal/tools/sketch_go.go` o helper compartido en `semsearch`) para deduplicación de casi-duplicados en `LocalStore.Upsert`.
- [ ] **46.** Implementar indexador incremental de carpetas locales usando `FileManifest` y `DiffManifest` (`internal/semsearch/manifest.go`).
- [ ] **47.** Ingesta directa de `.pdf`, `.docx`, `.xlsx` y `.md` hacia `LocalStore` usando `ChunkStructured`.
- [ ] **48.** Conectar `FormatCitations` (`internal/semsearch/cite.go`) con abstención calibrada en las respuestas RAG del agente.
- [ ] **49.** Conectar `TurboIndex` (4-bit/2-bit) al sidecar de `LocalStore` para colecciones grandes en baja RAM.
- [ ] **50.** Añadir comando `rag benchmark` que reporte latencia `p50`/`p95` y `Recall@K` local, y compresión de memoria de chat larga con `ChunkStructured` + `RerankHybridMMR`.

## Ola 6 — Automejora y ahorro de tokens (51–60)
- [ ] **51.** Exponer `FormatEfficiencyReport` (`internal/automejora/informe_eficiencia.go`) y `UsageTracker.Suggestions()` en un comando `/mejoras` y un resumen corto en `/status`.
- [ ] **52.** Generar borradores de *skill* o *trigger natural* a partir de consultas LLM repetidas (siempre con aprobación explícita del dueño).
- [ ] **53.** Registrar ahorro real de tokens por turno (`sinia` vs `tool` vs `llm`) en un gráfico semanal dentro del panel desktop (`internal/desktop`).
- [ ] **54.** Añadir detección de regresión cuando una herramienta local empieza a superar un umbral de tasa de fallo en `UsageTracker`.
- [ ] **55.** Persistir feedback explícito del usuario (`👍`/`👎`) vinculado a la ruta usada en `uso.json`.
- [ ] **56.** Ajustar dinámicamente el largo de `toolCatalogHint()` según la ventana de contexto del modelo activo.
- [ ] **57.** Compactar resultados de `buscar_web` con extracción extractiva antes de enviarlos al LLM.
- [ ] **58.** Añadir caché TTL local de respuestas deterministas costosas (ej. mapas IDW, búsquedas RAG idénticas).
- [ ] **59.** Activar modo «solo local / 0 costo» automático cuando se agota el presupuesto diario de tokens.
- [ ] **60.** Mostrar en `/status` el conteo vivo de archivos en `<Cerebro>/salidas` y chunks en `rag-store.jsonl`.

## Ola 7 — Rendimiento, concurrencia y seguridad (61–70)
- [ ] **61.** Conectar `AdaptiveBatchWorkers` (`internal/tools/parallel_batch.go`) con la RAM real detectada por `internal/localmodel.Detect()`.
- [ ] **62.** Integrar `CircuitBreaker` (`internal/tools/resilience_go.go`) en los proveedores web (`searxng`, `duckduckgo`, `bing`, `wikipedia`) ante `429`/`5xx`.
- [ ] **63.** Usar `AcquireBuf`/`ReleaseBuf` (`internal/tools/resilience_go.go`) en los renderizadores SVG y empaquetadores ZIP (PDF/DOCX/XLSX/PPTX).
- [ ] **64.** Fan-out concurrente acotado con cancelación anticipada en búsquedas multi-fuente web.
- [ ] **65.** Añadir `CheckAttachableText` (`internal/agent/attach_guard.go`) también en `crear_word`, `crear_pptx` y `crear_excel`.
- [ ] **66.** Añadir benchmarks (`go test -bench`) de `RunBatch`, `master_120.go`, `semsearch.LocalStore` y `graficos`.
- [ ] **67.** Precompilar las regex inline restantes de `internal/tools/` (fuera de `master_120.go`).
- [ ] **68.** Integrar `FormatMarkdownTableRuneSafe`, `ExtractBodyCitations` y `CleanURLTrailingJunk` (`internal/tools/text_polish_go.go`) dentro de `master_120.go` (`#30/#37`, `#54`, `#56`).
- [ ] **69.** Añadir tests de fuzzing (`go test -fuzz`) para `crear_pdf`, `crear_word`, `crear_pptx`, `ParseColombianCSV`, `jsonpatch_go.go` y `htmlclean_go.go`.
- [ ] **70.** Añadir modo estricto `--offline` garantizado por `http.Transport`, verificación SHA-256 de skills cargadas desde disco y allowlist de dominios opcional para `leer_url`.

## Ola 8 — UX, plataformas y ecosistema opcional (71–80)
- [ ] **71.** Botones rápidos en Desktop/APK para exportar la última conversación a PDF, Word o PowerPoint con un clic.
- [ ] **72.** Vista previa integrada de SVGs generados (`velas-svg`, `heatmap-svg`, `grafico-svg`, `area-svg`, `sparkline-svg`) dentro del panel desktop.
- [ ] **73.** Botón «Convertir respuesta a PDF/Excel» en Telegram (inline keyboard) y notificación clara cuando van múltiples adjuntos.
- [ ] **74.** Autocompletado ligero de herramientas y comandos en la terminal interactiva y vista de tablas como tarjetas cuando la terminal tiene `< 80` columnas (Termux).
- [ ] **75.** Exponer métricas de heap, goroutines vivas y `p95` de herramientas en `/api/status` del panel desktop.
- [ ] **76.** Añadir detección de batería baja en Android/Termux para bajar workers a `1` automáticamente.
- [ ] **77.** Añadir soporte de idioma automático (ES/EN/PT/FR/DE) en mensajes de error de `internal/tools`, y test E2E con `fakemodel` simulando `crear_pdf` + entrega Telegram mock.
- [ ] **78.** Cablear subcomando CLI `chase pybridge status|tasks|init|install` con frase exacta `CONFIRMO INSTALAR <pkg>` y añadir tarea allowlist `pdf-ocr` compatible con `internal/documentos/ocrparse`.
- [ ] **79.** Añadir primer módulo WASM opcional (`jaq`/`jq`) vía `wazero` con `sync.Pool` y límite de memoria; evaluar `tree-sitter` WASM opcional y 3 presets MCP desactivados por defecto (SQLite RO, CalDAV, GitHub RO) con cuarentena tras N fallos.
- [ ] **80.** Añadir guía de benchmarks reales (Termux 4 GB vs Mini PC 8 GB vs Desktop 16 GB) en `docs/`, automatizar paridad de los 10 `README*.md` en CI tras cada release, y preparar **`v0.74`** con `checkversion` y `checkreach` en verde.
