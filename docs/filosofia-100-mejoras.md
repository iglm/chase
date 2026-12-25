# Chase — 100 mejoras filosóficas verificables

Catálogo vivo de **100 mejoras reales** organizadas en **10 pilares** (10 por pilar) que refuerzan la filosofía de Chase:
**0 tokens primero · hardware humilde primero · cero dependencias extra · autonomía con frenos · honestidad con evidencia nombrada.**

Puedes consultarlas en tiempo real sin gastar tokens:

- CLI: `chase filosofia` (resumen) o `chase filosofia json` (catálogo completo)
- Herramienta del agente: `filosofia_chase`
- Fuente única de verdad: [`internal/agent/filosofia.go`](../internal/agent/filosofia.go) (`CatalogoFilosofia100()`)

---

## Pilar 1 — Eficiencia de tokens (`tokens`, 1–10)
1. Normalización BOM/CRLF/espacios antes del modelo — `NormalizarEntrada`
2. Deduplicación de líneas repetidas preservando orden — `DeduplicarLineas`
3. Recorte cabeza+cola preservando errores y cifras — `RecortarCabezaCola`
4. Estimación diferenciada ASCII/Unicode/código — `EstimarTokensDiferenciado`
5. Semáforo de presupuesto verde/amarillo/rojo/freno — `EstadoPresupuesto`
6. Limpieza de parámetros tracking en URLs — `LimpiarURLTracking`
7. Cálculo real medido de bytes/porcentaje ahorrado — `AhorroMedido`
8. Eliminación de cercas Markdown redundantes — `QuitarCercasMarkdown`
9. Compactación determinista a 0 tokens — `internal/compact.Compact`
10. Mapa AST acotado por presupuesto de tokens — `internal/repomap.Render`

## Pilar 2 — Privacidad y secretos fuera del prompt/repo (`privacidad`, 11–20)
11. Detección de claves OpenAI `sk-*` — `DetectarSecretos`
12. Detección de tokens GitHub `ghp_*` — `DetectarSecretos`
13. Detección de claves Google `AIza*` — `DetectarSecretos`
14. Detección de claves AWS `AKIA*` — `DetectarSecretos`
15. Detección de tokens JWT embebidos — `DetectarSecretos`
16. Detección de cabeceras `Bearer` — `DetectarSecretos`
17. Detección de claves privadas PEM — `DetectarSecretos`
18. Redacción de credenciales en URLs `user:pass@` — `RedactarSecretos`
19. Redacción de correos y rutas `/home/<user>` — `RedactarPII`
20. Clasificador de sensibilidad y enmascarado corto — `ClasificarSensibilidad`

## Pilar 3 — Honestidad técnica y evidencia (`honestidad`, 21–30)
21. Detector de afirmaciones fuertes sin evidencia — `DetectarAfirmacionesSinEvidencia`
22. Detector de placeholders `TODO`/`FIXME`/`XXX` — `DetectarPlaceholders`
23. Verificador de SHA-256 hex de 64 caracteres — `ContieneSHA256Valido`
24. Etiquetado de procedencia y frescura (30 días) — `EtiquetarProcedencia`
25. Recibo compacto de ejecución `cmd`/`exit`/`bytes` — `ReciboEjecucion`
26. Normalizador de veredictos formales — `NormalizarVeredicto`
27. Nota explícita de límite honesto — `NotaLimiteHonesto`
28. Puerta de evidencia con canario malo — `internal/guardianes.Gate`
29. Juez independiente contra log real — `internal/guardianes.Judge`
30. Cadena de auditoría sin colisión de delimitador — `internal/seguridad.AuditoriaCadena`

## Pilar 4 — Hardware humilde primero (`hardware`, 31–40)
31. Perfil automático ultra-bajo/bajo/medio/alto — `CalcularPerfilEquipo`
32. Tope dinámico de workers por RAM/CPU — `CalcularPerfilEquipo`
33. Tope dinámico de contexto por RAM — `CalcularPerfilEquipo`
34. Decisor de offload a servidor propio — `CalcularPerfilEquipo`
35. Chequeo de carga segura en RAM (`<= 1/8 RAM`) — `SafeToLoadInRAM`
36. Pool paralelo acotado `min(GOMAXPROCS,4)` en repomap — `internal/repomap.Build`
37. Indexador BM25 incremental con 1 goroutine — `internal/memory.StartBM25Indexer`
38. `HealthWatch` con backoff y `atomic.Pointer` — `internal/localmodel.HealthWatch`
39. Compuerta de RAM en CI (2 réplicas 100k filas) — `.github/workflows/ci.yml`
40. Rotación JSONL de trazas a 1 MiB — `internal/turnlog.Ring`

## Pilar 5 — Autonomía con frenos (`frenos`, 41–50)
41. Bloqueo de verbos destructivos sin confirmación — `EvaluarFrenoAccion`
42. Bloqueo de rutas de sistema protegidas — `EvaluarFrenoAccion`
43. Bloqueo de escape `..` y null byte en rutas — `EvaluarFrenoAccion`
44. Tope de profundidad contra bucles recursivos — `EvaluarFrenoAccion`
45. Generador de frase exacta de confirmación — `FraseConfirmacion`
46. Detector de inyección de prompt ES/EN — `DetectarInyeccionPrompt`
47. Sandbox de adjuntos con cerca anti-escape — `internal/sandbox.Fence`
48. `os.OpenRoot` anti-TOCTOU en `localhands` — `internal/localhands.openInRoot`
49. Previsualización de parches solo lectura desde LLM — `internal/agent.previsualizarParcheTool`
50. Dev-verify apagado por defecto (fail-closed) — `internal/agent.verificarCodigoTool`

## Pilar 6 — Español y unificación NLP (`espanol`, 51–60)
51. Stopwords base unificadas en `stopwords.go` — `baseStopwordsES`
52. Helper `mergeStopwords` reutilizable — `mergeStopwords`
53. Normalización de tildes y `ñ` para búsqueda — `NormalizeES`
54. Tokenizador español sin stopwords — `TokenizeES`
55. Detección simple de idioma ES/EN — `DetectarIdiomaESEN`
56. `docStop` unificado en `document.go` — `internal/agent/document.go`
57. `stopConsulta` unificado en `sintesis_web.go` — `internal/agent/sintesis_web.go`
58. `rellenoConsulta` unificado en `busqueda_viva.go` — `internal/agent/busqueda_viva.go`
59. `hiloStopwords` unificado en `hilo_recall.go` — `internal/agent/hilo_recall.go`
60. `heavyStop` unificado en `heavydata.go` — `internal/agent/heavydata.go`

## Pilar 7 — Configuración e higiene (`config`, 61–70)
61. Esquema tipado único de variables `CHASE_*` — `internal/config.Load`
62. Detección de typos con distancia Levenshtein — `internal/config.SuggestVar`
63. `CHASE_DEV_VERIFY_ROOT` en `KnownSpecs` — `internal/config.KnownSpecs`
64. `CHASE_RELEASE_SIGNING_KEY` en `KnownSpecs` — `internal/config.KnownSpecs`
65. `CHASE_EFECTOS_DIR` en `KnownSpecs` — `internal/config.KnownSpecs`
66. Subcomando solo lectura `chase config` — `cmd/chase/main.go`
67. Aviso de permisos `>0600` en `chase.env` Unix — `internal/envfile.PermissionsWarning`
68. Exclusión de `__pycache__/` y `*.pyc` en `.gitignore` — `.gitignore`
69. Exclusión de artefactos SBOM locales en `.gitignore` — `.gitignore`
70. Gate de alcanzabilidad de paquetes internos en CI — `scripts/verificar-alcanzabilidad.py`

## Pilar 8 — Código y edición segura (`codigo`, 71–80)
71. Soporte C/C++ en RepoMap (`.c`/`.h`/`.cpp`/`.hpp`) — `internal/repomap/repomap.go`
72. Preservación de errores/rutas/hashes en `compact` — `internal/compact/compact.go`
73. Subcomando `chase patch rollback <snapshot.json>` — `cmd/chase/main.go`
74. `RollbackFromFile` en `patchedit` — `internal/patchedit/patchedit.go`
75. Búsqueda paralela ripgrep `fastfind` en `toolloop` — `buscarCodigoTool`
76. Búsqueda AST Go `fastfind` en `toolloop` — `buscarSimboloGoTool`
77. Plan de renombre Go solo lectura en `toolloop` — `planearRenombreGoTool`
78. Inspección git segura sin shell en `toolloop` — `inspeccionarGitTool`
79. Fusión híbrida RRF memoria+BM25 en paralelo — `buscarMemoriaHibridaTool`
80. Caché TTL acotado para lecturas web — `urlTTLCache`

## Pilar 9 — Observabilidad y plataforma (`observabilidad`, 81–90)
81. Trazas locales con `p50`/`p95` en `/api/traces` — `internal/turnlog.Ring.Stats`
82. Recarga de `traces.jsonl` al reiniciar Desktop — `internal/turnlog.LoadFile`
83. Sección «Trazas recientes» en inspector Desktop — `internal/desktop/page.go`
84. Streaming SSE `POST /api/chat/stream` — `internal/desktop.chatStream`
85. Cookie `HttpOnly` `SameSite=Strict` en Desktop — `internal/desktop/desktop.go`
86. CSP con nonce por petición sin `unsafe-inline` script — `internal/desktop/desktop.go`
87. Cliente MCP Streamable HTTP JSON-RPC 2.0 — `internal/connectors/http_mcp.go`
88. Handshake MCP stdio con `buildinfo.Version` real — `internal/connectors/stdio.go`
89. `HealthWatch` periódico de motores locales — `internal/localmodel/healthwatch.go`
90. Fan-out paralelo de evidencia por turno — `GatherEvidenceParallel`

## Pilar 10 — Cadena de suministro y pruebas (`verificacion`, 91–100)
91. SHA pinning en los 7 workflows de GitHub Actions — `.github/workflows/`
92. Firma Ed25519 fail-closed en `updater.Apply()` — `internal/updater/updater.go`
93. Atestación SLSA provenance en `release.yml` — `.github/workflows/release.yml`
94. SBOM CycloneDX 1.5 y gate copyleft fail-closed — `scripts/sbom.sh`
95. Job `lint` con `actionlint` y `golangci-lint` — `.github/workflows/ci.yml`
96. 6 fuzz targets nativos + `fuzz.yml` semanal — `.github/workflows/fuzz.yml`
97. Eval suite determinista y benchmark del router — `internal/agent/eval_router_test.go`
98. Contrato universal del catálogo de herramientas — `internal/tools/contract_test.go`
99. Sync automático y check de los 10 `README*.md` — `scripts/sync-releases-readmes.py`
100. Comando vivo `chase filosofia` y tool `filosofia_chase` — `cmd/chase/main.go`
