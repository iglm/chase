# Chase 0.31 — Oleadas 5 a 9 integradas en secuencia

Cierre conjunto declarado de las oleadas 5, 6, 7, 8 y 9, integradas
en ese orden sobre la 0.30 y verificadas por oleada con `go vet`,
`go test` y `go test -race` en verde antes de pasar a la siguiente.
Son 49 paquetes Go nuevos, solo biblioteca estándar, sin cgo ni
dependencias nuevas, todo convertido a Go nativo propio en el
binario único. Wasm queda solo como plásmido firmado declarado
(manifiesto verificado antes de cargar: hash, revocación,
expiración y permisos); ningún motor pesado se finge.

Chase es para el planeta: las herramientas son generales, de todo
dominio útil —ciencia, datos, documentos, salud general
informativa, educación, negocios, programación, hogar, cultura— y
la agricultura es un dominio más, no el límite. El RAG no se limita
a los libros del autor: cada usuario construye su propia colección
desde sus documentos, carpetas, web y notas, con permisos por
colección (dueño/editor/lector), cita fuente/DOI/página/fragmento
y abstención sin evidencia suficiente.

## Qué entró, por oleada

- **Oleada 5 — núcleo confiable y memoria** (`internal/nucleo`, 17
  paquetes): almacén append-only con índice invertido BM25 en disco
  y carga perezosa, vectores e híbrido RRF, RAG multiusuario,
  memoria con procedencia y vigencia, DAG verificable reversible,
  evaluación y regresión, sincronía offline-first con conflictos
  declarados, respaldo con restauración probada, permisos por
  herramienta con auditoría encadenada, observabilidad/replay,
  firma de plásmidos, BPE byte-level, numérico propio, proyectos y
  compromisos, multiagente con árbitro y cliente MCP gobernado.
- **Oleada 6 — estadística y ciencia general**
  (`internal/cienciageneral`): diseño experimental con croquis,
  comparaciones Tukey/LSD/Duncan con letras, potencia y tamaño de
  muestra, AMMI/GGE, modelo mixto REML, GLM Poisson/binomial
  negativa, GAM, supervivencia Kaplan-Meier/Cox/AFT, área bajo
  curva, kriging y variograma, Moran/LISA, ETS automático,
  PELT/CUSUM, diversidad y ordenación, metaanálisis DL/REML,
  ridge/lasso/Huber/cuantílica, boosting por histogramas,
  explicabilidad, gráficos SVG por capas, ODE/SDE/DDE, MCMC con
  R-hat/ESS, optimización global y multiobjetivo, Louvain. MILP /
  HiGHS fuera declarado: exige plásmido Wasm firmado verificado.
- **Oleada 7 — campo vivo y percepción** (`internal/campovivo`, 12
  paquetes): gemelo de lotes/unidades, SIG offline (GeoJSON,
  teselas, quadkey, PMTiles), visitas y rutas, mercado solo con
  datos dados con fecha y fuente (nunca inventa precios),
  trazabilidad con hash encadenado y QR, visión clásica por regla
  de color declarada, correo/calendario/contactos gobernados,
  Termux:API por allowlist, MQTT 3.1.1 nativo, etiquetas QR
  propio/ESC-POS/IPP y tablero HTML autocontenido. Condicionales
  (Whisper, Piper, Tesseract, ONNX, spaCy, Opus, CDP, WhatsApp,
  Modbus) solo puerta: sin activo firmado verificado, motor fuera.
- **Oleada 8 — datos, GIS y editorial** (`internal/datosgis`, 12
  paquetes): Parquet/Arrow, GeoTIFF/COG acotado con NDVI zonal y
  DEM, SQL espacial propio con WKT/WKB/GeoPackage, tablas PDF a
  CSV, plásmidos firmados Typst/Graphviz/qpdf, pipeline editorial
  con compuertas y revisión en frío de otro actor, bibliografía
  con contradicciones declaradas, finanzas operativas por centro
  libre, plugins Wasm firmados revocables, espacios multiusuario
  y Vega-Lite/Mermaid. Condicionales (DuckDB, GDAL/GEOS, FFmpeg,
  LibreOffice, Pandoc…) solo puerta declarada.
- **Oleada 9 — autonomía con compuertas** (`internal/autonomia`, 7
  paquetes): auto-mejora gobernada de skills, GLMM cero-inflado,
  ARIMA/SARIMA acotado, overlay GIS de áreas exactas, simulación
  de escenarios con Monte Carlo y procedencia obligatoria, puerta
  ONNX de modelo pequeño firmado y contratos dron/sandbox/modelo
  local/riego solo interlocks, simulación y parada manual: la
  actuación real es imposible por construcción.

## Cableado

Íntegro y alcanzable en palabras ordinarias: herramientas del
modelo `herramienta_nucleo`, `herramienta_ciencia`,
`herramienta_campovivo`, `herramienta_datosgis` y
`herramienta_autonomia`, despacho explícito por familia también sin
modelo (`nucleo: rag: <documentos ;;> ?? <pregunta>`,
`ciencia: diversidad: 10 5 3 1`,
`campovivo: mercado neto kg 100 precio 10000 transporte 200 comision 2`,
`datosgis: area POLYGON((0 0, 100 0, 100 50, 0 50, 0 0))`,
`autonomia: arima: <serie de 20+ valores>`) y catálogo actualizado
(132 entradas, 251 nombres invocables). Solo reclama prefijo
explícito con datos completos: la conversación abierta y la opinión
siguen siendo del modelo, sin secuestro.

## Presupuesto RAM de la oleada 5 (compuerta de cierre)

Diseño: nada residente al arrancar; el índice se carga perezoso en
la primera consulta, de disco solo se leen los postings consultados
y el top-k, la caché tiene techo duro en bytes con expulsión LRU,
tras el idle declarado se descarga, y las sesiones comparten el
almacén inmutable. Medido en proceso real sobre corpus de 2.000
documentos (`TestPresupuestoRAMBinarioReal`, con `-race`): arranque
sin crecimiento de heap, primera consulta RAG +0,78 MiB, coste
marginal +926 B por sesión extra (1 vs 10 sesiones), caché 27 KiB.
Techos declarados: arranque ≤1 MiB, primera consulta ≤16 MiB,
≤256 KiB por sesión extra, caché ≤8 MiB. Pasa con holgura.

## Límites honestos e instaladores

Los subconjuntos acotados y lo fuera declarado de cada oleada están
en el catálogo y en los paquetes (MILP, motores condicionales,
overlay general tipo GEOS, inferencia ONNX general y actuación
física esperan plásmido firmado o decisión expresa con hardware).
Instaladores e ISO de la 0.31 quedan en espera de la palabra del
dueño («no lo hagas aun» vigente): no se tocó ningún instalador ni
se publicó release de instaladores. La prueba real del dueño en
Linux y Telegram sigue siendo la compuerta.
