# Catálogo de 105 mejoras de próxima generación para Chase

Fecha: 2026-12-26 · Base: **`v0.72`** (`internal/` en Go puro, `CGO_ENABLED=0`)

Todas las propuestas salen de las auditorías reales sobre `internal/` y buscan un solo objetivo: **hacer a Chase más capaz, más confiable y menos dependiente de tokens de IA**, sin sacrificar portabilidad en Termux ni equipos modestos.

---

## 1. Documentos reales y adjuntos (PDF, Word, Excel, PowerPoint) — 12 mejoras
1. Incrustar gráficos de `internal/graficos` dentro de `crear_word` (`.docx` con imágenes `word/media/`).
2. Incrustar gráficos PNG/JPEG dentro de `crear_pptx` (`ppt/media/` en diapositivas).
3. Soporte de `GRAFICO: dispersion | ...` y `GRAFICO: velas | ...` en `crear_pdf`.
4. Unificar `internal/pdfread` y `internal/documentos/pdf` en un solo motor con `Limits`, `ObjStm` y predictores PNG/TIFF.
5. Extraer coordenadas `(x0, y0, x1, y1)` por palabra en el lector PDF para detectar tablas (estilo `pdfplumber` ligero).
6. Detectar y ordenar correctamente texto PDF en doble columna.
7. Añadir soporte de subconjuntos TTF Unicode en `documentos/pdf/generar.go` para emojis/griego/matemática fuera de WinAnsi.
8. Leer encabezados y pies de página DOCX en `internal/office/zipxml.go`.
9. Soportar celdas combinadas (`mergeCells`) y lectura de estilos básicos en `internal/office`.
10. Añadir mini-evaluador puro Go (`SUM`, `AVERAGE`, `MIN`, `MAX`, `COUNT`) al escribir `.xlsx` para poblar valores cacheados `<v>`.
11. Exportar notas de `internal/documents` (`carta`, `informe`, `acta`) directamente a `.pdf` y `.docx`.
12. Añadir lectura real de `.ods`/`.odt` alineada con lo que declara `internal/documentos/flujo.go`.

## 2. Gráficos y visualización (`internal/graficos`) — 10 mejoras
13. Añadir `BarrasApiladasSVG` para desgloses de costos, ventas y portafolios.
14. Añadir `AreaSVG` (series acumuladas y bandas de confianza).
15. Añadir `HistogramaPNG` y `CajaPNG` para paridad completa SVG/PNG.
16. Soportar eje X de fechas ISO (`YYYY-MM-DD`) en `LineasSVG` y `VelasSVG`.
17. Añadir overlays de SMA/EMA y bandas de Bollinger directamente sobre `VelasSVG`.
18. Añadir doble eje Y opcional (ej. precio + volumen o ingresos + margen %).
19. Añadir modo oscuro automático (`prefers-color-scheme`) opcional en SVG exportados.
20. Unificar `internal/agent/chart_answer.go` para reutilizar 100 % de `internal/graficos` sin duplicar renderizadores.
21. Añadir `SparklineSVG` compacto (inline) para reportes PDF y tarjetas del panel desktop.
22. Añadir `MatrizConfusionSVG` para evaluar modelos locales de clasificación.

## 3. Ciencia de datos, estadística y BI (`internal/biz`, `internal/estadistica`) — 12 mejoras
23. Exponer `PruebaTPareada`, `CorrelacionPearson` y `CorrelacionSpearman` en `internal/tools/ciencia_datos.go`.
24. Añadir prueba no paramétrica `Mann-Whitney U` en `internal/estadistica`.
25. Añadir prueba exacta de Fisher para tablas `2×2` con muestras pequeñas.
26. Exponer `GroupBy`, `InnerJoin` y `LeftJoin` de `internal/biz/table.go` como herramienta `tabla-sql-lite` a 0 tokens.
27. Añadir `PivotTable` (filas × columnas × agregación) en `internal/biz/table.go`.
28. Añadir `Winsorize` como submodo de `outliers-iqr` devolviendo la serie limpia.
29. Añadir descomposición estacional aditiva/multiplicativa básica en `internal/series`.
30. Añadir cálculo de MDE (efecto mínimo detectable) inverso en `internal/estadistica/ab.go`.
31. Añadir `TasaRetencion` / `Churn` / `NRR` (Net Revenue Retention) a `analitica-negocio`.
32. Añadir simulación Monte Carlo determinista (con semilla fija) para presupuestos y proyectos.
33. Añadir cálculo de `VAN` (NPV) y `TIR` (IRR) con Bisección/Newton en `internal/biz`.
34. Añadir soporte para múltiples archivos CSV adjuntos en `analizar_tabla` (cruce directo).

## 4. Trading analítico *paper* y finanzas (`internal/trading`) — 10 mejoras
35. Cablear `internal/trading/ta/extra.go` (`OBV`, `CCI`, `MFI`, `Supertrend`, `Donchian`, `Keltner`, `WilliamsR`, `ROC`) en `trading.go` y `ta.Analyze`.
36. Exponer `EquityCurveSVG` directamente desde `backtest-paper` y `walkforward-paper`.
37. Añadir bootstrap Monte Carlo de trades para estimar distribución de drawdown *paper*.
38. Añadir `Sharpe` anualizado configurable (crypto 365 días vs acciones 252 días).
39. Añadir `VaR` histórico y `CVaR` (Expected Shortfall) a 95 %/99 %.
40. Añadir correlación rolling entre dos activos pegados desde chat (`correlacion-movil-paper`).
41. Añadir plantillas Pine Script v5 adicionales (`Bollinger`, `MACD`, `Donchian`, `Supertrend`).
42. Añadir validador sintáctico básico de scripts Pine Script v5 antes de devolverlos.
43. Separar visualmente `internal/trading/broker` (opt-in live) del modo *paper* con banner de estado en `/status`.
44. Añadir exportador de diario *paper* a Excel `.xlsx` con fórmulas de `Win Rate` y `Profit Factor`.

## 5. RAG local, memoria y búsqueda (`internal/semsearch`) — 12 mejoras
45. Exponer `semsearch.LocalStore` mediante comando de chat/CLI (`rag agregar`, `rag buscar`, `rag borrar`, `rag estado`).
46. Añadir índice invertido BM25 persistente dentro del sidecar de `LocalStore` (evitar escaneo lineal en colecciones grandes).
47. Unificar `runRAGLocalBM25` y `semsearch/decision_rerank.go` en una sola implementación BM25 con parámetros configurables.
48. Añadir filtros por `tags`, `lang`, `mtime` y rango de fechas en `LocalStore.SearchHybrid`.
49. Integrar `SimHash64` (`internal/tools/sketch_go.go`) para deduplicación de casi-duplicados en `LocalStore.Upsert`.
50. Indexación incremental de carpetas locales (solo archivos con SHA-256 cambiado desde la última pasada).
51. Ingesta directa de `.pdf`, `.docx`, `.xlsx` y `.md` hacia `LocalStore` con `ChunkStructured`.
52. Añadir citas con número de página y ruta clickable en las respuestas RAG del agente.
53. Conectar `TurboIndex` (4-bit/2-bit) al sidecar de `LocalStore` para colecciones > 50k chunks en baja RAM.
54. Añadir umbral mínimo de relevancia (`abstención calibrada`) cuando ningún chunk alcanza puntaje suficiente.
55. Añadir compresión de memoria de conversación larga usando `ChunkStructured` + `RerankHybridMMR`.
56. Añadir comando `rag benchmark` que reporte latencia p50/p95 y `Recall@K` local.

## 6. Automejora y ahorro de tokens (`internal/automejora`, `internal/compresion`) — 10 mejoras
57. Exponer `UsageTracker.Suggestions()` en `/status` y en un comando `/mejoras`.
58. Generar borradores automáticos de *skill* o *trigger natural* a partir de consultas LLM repetidas (con aprobación del dueño).
59. Registrar ahorro real de tokens por turno (`sinia` vs `tool` vs `llm`) en un gráfico semanal dentro del panel desktop.
60. Añadir detección de regresión de precisión cuando una herramienta local empieza a devolver errores frecuentes.
61. Persistir feedback explícito del usuario (`👍`/`👎`) vinculado a la ruta usada.
62. Ajustar dinámicamente la cuota de `toolCatalogHint()` según el tamaño de ventana de contexto del modelo activo.
63. Compactar resultados de `buscar_web` con extracción extractiva antes de enviarlos al LLM.
64. Añadir caché TTL local de respuestas deterministas costosas (ej. mapas IDW, búsquedas RAG idénticas).
65. Añadir modo «solo local / 0 costo» automático cuando se agota el presupuesto diario de tokens.
66. Añadir informe semanal automático de eficiencia (turnos a 0 tokens vs con LLM).

## 7. Rendimiento, concurrencia y adaptación al hardware — 10 mejoras
67. Conectar `AdaptiveBatchWorkers` directamente con la RAM real detectada por `internal/localmodel.Detect()`.
68. Añadir benchmarks (`go test -bench`) de `RunBatch`, `master_120.go`, `semsearch.LocalStore` y `graficos`.
69. Precompilar las regex inline restantes de `internal/tools/` (fuera de `master_120.go`).
70. Usar `sync.Pool` de `bytes.Buffer` en renderizadores SVG y ZIP (PDF/DOCX/XLSX/PPTX) para bajar presión de GC.
71. Fan-out concurrente acotado con cancelación anticipada en búsquedas multi-fuente web (`searxng`, `duckduckgo`, `bing`, `wikipedia`).
72. Añadir *circuit breaker* temporal por proveedor web cuando responde `429`/`5xx`.
73. Añadir límite de RAM/tiempo por subproceso en `internal/pybridge/` usando `rlimit` en Linux.
74. Exponer métricas de heap, goroutines vivas y `p95` de herramientas en `/api/status` del panel desktop.
75. Añadir detección de batería baja en Android/Termux para bajar workers a 1 automáticamente.
76. Reducir tamaño del binario compilando perfiles opcionales (ej. *build tag* `slim` para dispositivos de muy poca RAM).

## 8. Seguridad, confiabilidad y pruebas — 10 mejoras
77. Añadir tests de fuzzing (`go test -fuzz`) para `crear_pdf`, `crear_word`, `crear_pptx` y `ParseColombianCSV`.
78. Añadir tests de fuzzing para `jsonpatch_go.go` y `htmlclean_go.go`.
79. Añadir verificación de integridad SHA-256 para plantillas y skills cargadas desde disco.
80. Añadir allowlist de dominios opcional para `leer_url` en entornos corporativos.
81. Corregir los hallazgos menores restantes de `master_120.go` (`#30/#37` alineación por runas y `:---`, `#54` exclusión de sección `Referencias`, `#56` limpieza de `?`/`&` colgantes).
82. Añadir escaneo automático de secretos antes de adjuntar `.pdf`/`.docx`/`.xlsx`/`.pptx` en `a.pendingFiles`.
83. Añadir política de retención configurable por env (`CHASE_OUTPUT_TTL_DAYS`) en `salidas_gc.go`.
84. Añadir modo estricto `--offline` garantizado por `http.Transport` bloqueando cualquier dial externo.
85. Añadir test E2E de conversación completa con `fakemodel` simulando `crear_pdf` + entrega por Telegram mock.
86. Auditar periódicamente `scripts/paquetes-experimentales.txt` para mantener 0 paquetes huérfanos no justificados.

## 9. Experiencia de usuario (Desktop, Web, Telegram, Termux) — 10 mejoras
87. Botones rápidos en Desktop/APK para exportar la última conversación a PDF, Word o PowerPoint con un clic.
88. Vista previa integrada de SVGs generados (`velas-svg`, `heatmap-svg`, `grafico-svg`) dentro del panel desktop.
89. Notificación clara con botón de descarga cuando Chase adjunta varios archivos en un mismo turno.
90. Autocompletado ligero de herramientas y comandos en la terminal interactiva.
91. Soporte de selección de idioma automático (ES/EN/PT/FR/DE) también en mensajes de error de `internal/tools`.
92. Resumen de salud del dispositivo (`/equipo`) recomendando qué activar/desactivar según RAM real.
93. Mostrar en `/status` el conteo vivo de archivos en `<Cerebro>/salidas` y chunks en `rag-store.jsonl`.
94. Permitir invocar `crear_excel`/`crear_pdf` desde un botón «Convertir respuesta a archivo» en Telegram (inline keyboard).
95. Mejorar la vista móvil/Termux de tablas anchas convirtiéndolas a tarjetas cuando la terminal tiene < 80 columnas.
96. Recordatorio no intrusivo cuando hay una nueva versión estable en GitHub Releases.

## 10. Ecosistema opcional (`pybridge`, `wazero` WASM, conectores MCP) — 9 mejoras
97. Cablear subcomando CLI `chase pybridge status|tasks|init|install` con frase exacta `CONFIRMO INSTALAR <pkg>`.
98. Añadir tarea allowlist `pdf-ocr` en `internal/pybridge/` que devuelva TSV compatible con `internal/documentos/ocrparse`.
99. Añadir primer módulo WASM opcional (`jaq`/`jq`) vía `wazero` con `sync.Pool` y límite de páginas de memoria.
100. Evaluar módulo WASM `tree-sitter` opcional para mapas AST fuera de Go (Python, JS/TS, Rust).
101. Añadir presets MCP desactivados por defecto para SQLite solo lectura, calendario CalDAV y GitHub read-only.
102. Añadir verificación automática de permisos y *rate limit* en conectores MCP antes de exponerlos al bucle del modelo.
103. Permitir desactivar un conector MCP problemático automáticamente tras N fallos consecutivos (*quarantine*).
104. Añadir guía de benchmarks reales (Termux 4 GB vs Mini PC 8 GB vs Desktop 16 GB) en `docs/`.
105. Automatizar la comprobación de paridad entre los 10 `README*.md` y los tamaños reales en CI tras cada release.
