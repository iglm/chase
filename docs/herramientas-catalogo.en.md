# Complete catalog of Chase local tools

[Español](herramientas-catalogo.md) · [English](herramientas-catalogo.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Document generated from the binary's live catalog (`internal/tools`: `Catalog()`, `MasterCatalog120()`, `Registry()` and `ToolCounts()`); do not edit by hand. To regenerate it after touching the catalog:

```sh
go run scripts/generar-catalogo-herramientas.go
go run scripts/generar-catalogo-herramientas.go -check
```

The local-tools design (embedded Go library, tool-first router, citations and security) lives in [herramientas-locales.en.md](herramientas-locales.en.md); this page is the tool-by-tool inventory.

**Translation scope, honestly declared:** headings, structure, invocation guidance, limits and field labels on this page are translated into English, as are group and family names. Each tool's description, aliases, examples, input slots and preconditions are reproduced verbatim in Spanish from the live catalog, because that is the text the binary itself declares and the invocation examples must match what the router actually claims; they are labeled "(Spanish, verbatim from the catalog)" wherever they appear. Tool names are identifiers and never change.

## Counts, from the live catalog

- **252 callable named tools** in total.
- **133 entries** in `Catalog()` (one of them, `catalogo-maestro-120`, is the master dispatcher).
- **120 tools** in the master catalog `MasterCatalog120()`, dispatched by explicit name.
- **0 overlaps**: master names that already exist as a `Catalog()` entry (counted once in the total: 133 − 1 + 120 − 0 = 252).
- **1 of 133 entries** declare network use in the single registry; the rest run offline.

## How to ask for a tool, in ordinary words

There are no commands to learn for the frequent cases: write the request as you would say it to a person ("how much is (15+5)*3", «convierte 5 km a millas», «días entre 2026-01-01 y 2026-02-01") and the deterministic router resolves it in the binary before calling any model. Explicit-dispatch families are asked for with their name and a colon ("name: data"), exactly as their examples show, so normal conversation is never hijacked by a bare name. Live lists inside the chat: «catalogo-120» (master), «catalogo ampliado» (60-tool expansion) and «suite avanzada».

## Limits that apply to the whole catalog

- **0 tokens**: every entry declares `CostTokens = 0` and every master tool `ZeroCost = true`; when the router resolves it, no model is called.
- **No network unless declared**: only entries the single registry marks as networked use the network (see the counts and each card's limits line); the rest run offline, with no shell and no external scripts.
- **Maximum input of 8,000 runes** per message: a longer message is not claimed by the local router (it is not silently truncated; it follows its normal route to the model or the matching document package).
- **Clear intent or nothing**: if data is missing, the tool does not invent it; the missing datum is asked for or the message goes to the model. A conversational mention ("what do you think about…") never hijacks a tool.
- **Output**: a text reply in the chat with the result or the error declared in plain language; the catalog declares no typed output schema per tool, so this page does not invent one. Almost everything is deterministic; the declared exceptions are the secure random generators (`uuid`, `contrasena` and the tokens in `cripto-codec`, via `crypto/rand`).
- **Files**: tools that read files only do so inside the authorized root (cleaned path, symlinks resolved inside the root); with no authorized root, they deny.
- **Risk and idempotency**: taken from the single registry. Where a tool has no explicit card, the registry applies conservative defaults (medium risk, not idempotent) and this page says so on its card instead of presuming it harmless.

## Index of catalog entries

### Core: calculation, text and field work in natural language (24)

| Tool | Aliases | Network |
|---|---|---|
| [`calculadora`](#herramienta-calculadora) | calculator, calcular, cuanto es, cuánto es, how much is | no |
| [`conversiones`](#herramienta-conversiones) | convertir, convierte, convert, unidades, units | no |
| [`fechas`](#herramienta-fechas) | dates, dias entre, días entre, days between | no |
| [`porcentaje`](#herramienta-porcentaje) | percent, percentage, % | no |
| [`interes-simple`](#herramienta-interes-simple) | interés simple, simple interest | no |
| [`interes-compuesto`](#herramienta-interes-compuesto) | interés compuesto, compound interest | no |
| [`densidad-siembra`](#herramienta-densidad-siembra) | densidad de siembra, planting density, plantas por hectárea | no |
| [`dosis-fertilizante`](#herramienta-dosis-fertilizante) | dosis de fertilizante, fertilizer dose, bultos por hectárea | no |
| [`regla-de-tres`](#herramienta-regla-de-tres) | regla de 3, rule of three | no |
| [`promedio`](#herramienta-promedio) | average, media | no |
| [`texto`](#herramienta-texto) | text, contar palabras, word count, mayúsculas, uppercase | no |
| [`hash-sha256`](#herramienta-hash-sha256) | sha256, hash | no |
| [`uuid`](#herramienta-uuid) | guid, identificador único | no |
| [`contrasena`](#herramienta-contrasena) | contraseña, password, clave segura | no |
| [`json`](#herramienta-json) | json válido, formatear json, validate json | no |
| [`base64`](#herramienta-base64) | b64 | no |
| [`url`](#herramienta-url) | url encode, url decode, codificar url | no |
| [`encadenamiento-multi-paso`](#herramienta-encadenamiento-multi-paso) | multi-step chaining, calculo encadenado, vpn, regresion, credito cuotas | no |
| [`oleada-nucleo`](#herramienta-oleada-nucleo) | nucleo, rag | no |
| [`oleada-ciencia`](#herramienta-oleada-ciencia) | ciencia | no |
| [`oleada-campovivo`](#herramienta-oleada-campovivo) | campovivo | no |
| [`oleada-datosgis`](#herramienta-oleada-datosgis) | datosgis | no |
| [`oleada-autonomia`](#herramienta-oleada-autonomia) | autonomia | no |
| [`gestion`](#herramienta-gestion) | contabilidad, cuentas por cobrar, cuentas por pagar, balance del mes, caficultores, ficha de contacto | no |

### Universal: statistics, finance, formats and diagnostics (15)

| Tool | Aliases | Network |
|---|---|---|
| [`estadistica-serie`](#herramienta-estadistica-serie) | — | no |
| [`finanzas-suite`](#herramienta-finanzas-suite) | — | no |
| [`matematica-avanzada`](#herramienta-matematica-avanzada) | — | no |
| [`unidades-universal`](#herramienta-unidades-universal) | — | no |
| [`zonas-horarias`](#herramienta-zonas-horarias) | — | no |
| [`plazos-calendario`](#herramienta-plazos-calendario) | — | no |
| [`legibilidad-texto`](#herramienta-legibilidad-texto) | — | no |
| [`diff-texto`](#herramienta-diff-texto) | — | no |
| [`extraer-patrones`](#herramienta-extraer-patrones) | — | no |
| [`normalizar-texto`](#herramienta-normalizar-texto) | — | no |
| [`validar-formato`](#herramienta-validar-formato) | — | no |
| [`tabla-query`](#herramienta-tabla-query) | — | no |
| [`cripto-codec`](#herramienta-cripto-codec) | — | no |
| [`inspeccion-archivo`](#herramienta-inspeccion-archivo) | — | no |
| [`red-diagnostico`](#herramienta-red-diagnostico) | — | **yes, declared** |

### Advanced suite: Excel, PDF and repositories (explicit name) (14)

| Tool | Aliases | Network |
|---|---|---|
| [`auditor-hojas-calculo`](#herramienta-auditor-hojas-calculo) | — | no |
| [`diff-planillas`](#herramienta-diff-planillas) | — | no |
| [`consolidador-tablas`](#herramienta-consolidador-tablas) | — | no |
| [`costos-desde-tabla`](#herramienta-costos-desde-tabla) | — | no |
| [`buscar-en-pdf`](#herramienta-buscar-en-pdf) | — | no |
| [`diagnostico-pdf`](#herramienta-diagnostico-pdf) | — | no |
| [`tablas-pdf`](#herramienta-tablas-pdf) | — | no |
| [`mapa-repo`](#herramienta-mapa-repo) | — | no |
| [`extraer-reglas-repo`](#herramienta-extraer-reglas-repo) | — | no |
| [`idea-a-plan-repo`](#herramienta-idea-a-plan-repo) | — | no |
| [`impacto-aplicacion`](#herramienta-impacto-aplicacion) | — | no |
| [`auditor-readme-secretos`](#herramienta-auditor-readme-secretos) | — | no |
| [`auditor-cerebros-sync`](#herramienta-auditor-cerebros-sync) | — | no |
| [`selector-stack-ubuntu`](#herramienta-selector-stack-ubuntu) | — | no |

### Local auxiliaries: prepare and audit before an auxiliary model (6)

| Tool | Aliases | Network |
|---|---|---|
| [`preparador-texto-chunks`](#herramienta-preparador-texto-chunks) | prepara chunks, trocea texto | no |
| [`inspector-media-local`](#herramienta-inspector-media-local) | inspecciona media, ficha media | no |
| [`filtro-candidatos-local`](#herramienta-filtro-candidatos-local) | filtra candidatos, preselecciona candidatos | no |
| [`preparador-guion-voz`](#herramienta-preparador-guion-voz) | prepara guion voz, guion para voz | no |
| [`auditor-transcripcion-local`](#herramienta-auditor-transcripcion-local) | audita transcripcion, revisa transcripción | no |
| [`presupuesto-auxiliares`](#herramienta-presupuesto-auxiliares) | presupuesto auxiliares, costo auxiliares | no |

### 60-tool expansion: real life in 12 families (explicit name) (60)

| Tool | Aliases | Network |
|---|---|---|
| [`escalar-receta`](#herramienta-escalar-receta) | escala receta, ajustar receta | no |
| [`comparador-precio-unitario`](#herramienta-comparador-precio-unitario) | precio por unidad, comparar precios | no |
| [`inventario-vencimientos`](#herramienta-inventario-vencimientos) | vencimientos despensa | no |
| [`costo-porcion`](#herramienta-costo-porcion) | costo por porción | no |
| [`lista-mercado-agrupada`](#herramienta-lista-mercado-agrupada) | lista de mercado | no |
| [`caudal-riego`](#herramienta-caudal-riego) | caudal de riego | no |
| [`lluvia-captacion-techo`](#herramienta-lluvia-captacion-techo) | captación de lluvia | no |
| [`mezcla-aspersora`](#herramienta-mezcla-aspersora) | mezcla en aspersora | no |
| [`area-poligono-coordenadas`](#herramienta-area-poligono-coordenadas) | área de polígono | no |
| [`pendiente-terreno`](#herramienta-pendiente-terreno) | pendiente del terreno | no |
| [`precio-venta-margen`](#herramienta-precio-venta-margen) | precio con margen | no |
| [`punto-reorden`](#herramienta-punto-reorden) | punto de reorden | no |
| [`abc-inventario`](#herramienta-abc-inventario) | clasificación abc | no |
| [`cotizacion-items`](#herramienta-cotizacion-items) | cotización por ítems | no |
| [`conversion-ventas`](#herramienta-conversion-ventas) | conversión de ventas | no |
| [`csv-a-json`](#herramienta-csv-a-json) | convertir csv a json | no |
| [`json-a-csv`](#herramienta-json-a-csv) | convertir json a csv | no |
| [`ordenar-csv-columna`](#herramienta-ordenar-csv-columna) | ordenar csv | no |
| [`filtrar-csv-igual`](#herramienta-filtrar-csv-igual) | filtrar csv | no |
| [`perfil-csv-vacios`](#herramienta-perfil-csv-vacios) | celdas vacías csv | no |
| [`ordenar-lineas-texto`](#herramienta-ordenar-lineas-texto) | ordenar líneas | no |
| [`numerar-lineas`](#herramienta-numerar-lineas) | numerar líneas | no |
| [`reemplazar-texto`](#herramienta-reemplazar-texto) | buscar y reemplazar | no |
| [`iniciales-nombre`](#herramienta-iniciales-nombre) | iniciales del nombre | no |
| [`envolver-texto`](#herramienta-envolver-texto) | ajustar ancho texto | no |
| [`color-hex-rgb-hsl`](#herramienta-color-hex-rgb-hsl) | convertir color | no |
| [`contraste-wcag`](#herramienta-contraste-wcag) | contraste de color | no |
| [`subred-cidr`](#herramienta-subred-cidr) | calculadora cidr | no |
| [`semver-comparar`](#herramienta-semver-comparar) | comparar versiones | no |
| [`query-string-parse`](#herramienta-query-string-parse) | parámetros de url | no |
| [`pomodoro-plan`](#herramienta-pomodoro-plan) | plan pomodoro | no |
| [`priorizar-ice`](#herramienta-priorizar-ice) | priorizar tareas ice | no |
| [`estimacion-pert`](#herramienta-estimacion-pert) | estimación pert | no |
| [`capacidad-semana`](#herramienta-capacidad-semana) | capacidad semanal | no |
| [`vencimientos-ordenados`](#herramienta-vencimientos-ordenados) | ordenar vencimientos | no |
| [`presupuesto-503020`](#herramienta-presupuesto-503020) | presupuesto 50 30 20 | no |
| [`fondo-emergencia`](#herramienta-fondo-emergencia) | fondo de emergencia | no |
| [`suscripciones-anual`](#herramienta-suscripciones-anual) | costo suscripciones | no |
| [`precio-hora-servicio`](#herramienta-precio-hora-servicio) | precio por hora | no |
| [`flujo-caja-simple`](#herramienta-flujo-caja-simple) | flujo de caja | no |
| [`nota-necesaria`](#herramienta-nota-necesaria) | nota que necesito | no |
| [`asistencia-porcentaje`](#herramienta-asistencia-porcentaje) | porcentaje asistencia | no |
| [`plan-repaso-espaciado`](#herramienta-plan-repaso-espaciado) | repaso espaciado | no |
| [`tiempo-lectura-libro`](#herramienta-tiempo-lectura-libro) | tiempo de lectura | no |
| [`escala-notas`](#herramienta-escala-notas) | convertir nota | no |
| [`distancia-coordenadas`](#herramienta-distancia-coordenadas) | distancia gps | no |
| [`reparto-combustible`](#herramienta-reparto-combustible) | repartir gasolina | no |
| [`costo-parqueadero`](#herramienta-costo-parqueadero) | costo parqueadero | no |
| [`velocidad-tramos`](#herramienta-velocidad-tramos) | velocidad media tramos | no |
| [`presupuesto-peajes`](#herramienta-presupuesto-peajes) | presupuesto peajes | no |
| [`entropia-clave`](#herramienta-entropia-clave) | entropía contraseña | no |
| [`enmascarar-pii`](#herramienta-enmascarar-pii) | enmascarar datos | no |
| [`detectar-pii`](#herramienta-detectar-pii) | detectar datos personales | no |
| [`permisos-unix`](#herramienta-permisos-unix) | permisos chmod | no |
| [`riesgo-url`](#herramienta-riesgo-url) | riesgo de enlace | no |
| [`consumo-electrico`](#herramienta-consumo-electrico) | consumo eléctrico | no |
| [`bateria-respaldo`](#herramienta-bateria-respaldo) | batería de respaldo | no |
| [`panel-solar-estimado`](#herramienta-panel-solar-estimado) | estimar panel solar | no |
| [`agua-tanque-dias`](#herramienta-agua-tanque-dias) | días de agua tanque | no |
| [`huella-km-factor`](#herramienta-huella-km-factor) | huella por km | no |

### Waves 2–4: families harvested from Python to Go (explicit prefix) (10)

| Tool | Aliases | Network |
|---|---|---|
| [`oleada-documentos`](#herramienta-oleada-documentos) | — | no |
| [`oleada-texto`](#herramienta-oleada-texto) | — | no |
| [`oleada-citas`](#herramienta-oleada-citas) | — | no |
| [`oleada-red`](#herramienta-oleada-red) | — | no |
| [`oleada-formatos`](#herramienta-oleada-formatos) | — | no |
| [`oleada-campo`](#herramienta-oleada-campo) | — | no |
| [`oleada-media`](#herramienta-oleada-media) | — | no |
| [`oleada-ml`](#herramienta-oleada-ml) | — | no |
| [`oleada-optimizacion`](#herramienta-oleada-optimizacion) | — | no |
| [`oleada-nuevas`](#herramienta-oleada-nuevas) | — | no |

### Business, paper analytical trading and data science (3)

| Tool | Aliases | Network |
|---|---|---|
| [`chase-negocios`](#herramienta-chase-negocios) | valor ganado, ruta crítica, kpi, pareto, rfm, punto de equilibrio, salud del proyecto | no |
| [`chase-trading-analitico-paper`](#herramienta-chase-trading-analitico-paper) | correlación, franja de trading, calendario económico, línea base ar | no |
| [`ciencia-datos`](#herramienta-ciencia-datos) | ciencia de datos, estadistica inferencial, prueba t, anova, chi-cuadrado, serie de tiempo, mapa idw, diagrama de caja | no |

### Dispatcher for the 120-tool master catalog (1)

| Tool | Aliases | Network |
|---|---|---|
| [`catalogo-maestro-120`](#herramienta-catalogo-maestro-120) | catalogo-120, herramientas 120 | no |

## Index of the 120-tool master catalog

Dispatch only by explicit name "name: data". The summary each master card declares is mechanical (the name with spaces), so each tool's real semantics are read from its name and its live example, reproduced verbatim on its card.

### 1. Context, Memory and Token Saving (10)

- [`compresor-extractivo`](#maestro-compresor-extractivo)
- [`deduplicador-contexto`](#maestro-deduplicador-contexto)
- [`chunker-estructurado`](#maestro-chunker-estructurado)
- [`presupuesto-prompt`](#maestro-presupuesto-prompt)
- [`detector-redundancia-hilo`](#maestro-detector-redundancia-hilo)
- [`extractor-hechos-clave`](#maestro-extractor-hechos-clave)
- [`mapeador-referencias`](#maestro-mapeador-referencias)
- [`puntuador-relevancia-bm25`](#maestro-puntuador-relevancia-bm25)
- [`empaquetador-evidencia`](#maestro-empaquetador-evidencia)
- [`auditor-gasto-sesion`](#maestro-auditor-gasto-sesion)

### 2. Logical Reasoning, Rules and Decision (10)

- [`evaluador-reglas`](#maestro-evaluador-reglas)
- [`matriz-decision-ponderada`](#maestro-matriz-decision-ponderada)
- [`arbol-clasificacion-reglas`](#maestro-arbol-clasificacion-reglas)
- [`verificador-consistencia-datos`](#maestro-verificador-consistencia-datos)
- [`calculadora-probabilidad-riesgo`](#maestro-calculadora-probabilidad-riesgo)
- [`simulador-escenarios-parametrico`](#maestro-simulador-escenarios-parametrico)
- [`resolutor-restricciones-lineales`](#maestro-resolutor-restricciones-lineales)
- [`detector-anomalias-reglas`](#maestro-detector-anomalias-reglas)
- [`generador-checklist-reglas`](#maestro-generador-checklist-reglas)
- [`calculadora-bayes-discreta`](#maestro-calculadora-bayes-discreta)

### 3. Local Search, Indexing and Retrieval (10)

- [`buscador-exacto-literal`](#maestro-buscador-exacto-literal)
- [`buscador-fuzzy-edicion`](#maestro-buscador-fuzzy-edicion)
- [`indice-invertido-local`](#maestro-indice-invertido-local)
- [`extractor-secciones-markdown`](#maestro-extractor-secciones-markdown)
- [`extractor-bloques-codigo`](#maestro-extractor-bloques-codigo)
- [`buscador-logs-estructurado`](#maestro-buscador-logs-estructurado)
- [`correlacionador-eventos`](#maestro-correlacionador-eventos)
- [`comparador-indices-documentales`](#maestro-comparador-indices-documentales)
- [`buscador-similitud-coseno-local`](#maestro-buscador-similitud-coseno-local)
- [`extractor-tablas-markdown`](#maestro-extractor-tablas-markdown)

### 4. Code, Configuration, Repositories and DevOps (10)

- [`analizador-go-ast-ligero`](#maestro-analizador-go-ast-ligero)
- [`detector-secretos-locales`](#maestro-detector-secretos-locales)
- [`analizador-env-config`](#maestro-analizador-env-config)
- [`lector-git-estado-local`](#maestro-lector-git-estado-local)
- [`contador-complejidad-archivo`](#maestro-contador-complejidad-archivo)
- [`verificador-enlaces-locales`](#maestro-verificador-enlaces-locales)
- [`formateador-tablas-markdown`](#maestro-formateador-tablas-markdown)
- [`extractor-endpoints-rutas`](#maestro-extractor-endpoints-rutas)
- [`comparador-esquemas-json`](#maestro-comparador-esquemas-json)
- [`generador-changelog-convencional`](#maestro-generador-changelog-convencional)

### 5. Data, Charts, Series and Quantitative Analysis (10)

- [`suavizador-series`](#maestro-suavizador-series)
- [`detector-cambios-tendencia`](#maestro-detector-cambios-tendencia)
- [`calculadora-correlacion-regresion`](#maestro-calculadora-correlacion-regresion)
- [`normalizador-escalas`](#maestro-normalizador-escalas)
- [`pivotador-rapido-csv`](#maestro-pivotador-rapido-csv)
- [`detector-duplicados-aproximados`](#maestro-detector-duplicados-aproximados)
- [`generador-histograma-ascii`](#maestro-generador-histograma-ascii)
- [`calculadora-intervalos-confianza`](#maestro-calculadora-intervalos-confianza)
- [`conversor-coordenadas-geo`](#maestro-conversor-coordenadas-geo)
- [`calculadora-interpolacion-lineal`](#maestro-calculadora-interpolacion-lineal)

### 6. Documents, Technical Writing and Citation (10)

- [`contador-terminos-frecuentes`](#maestro-contador-terminos-frecuentes)
- [`detector-frases-largas-pasivas`](#maestro-detector-frases-largas-pasivas)
- [`generador-indice-automatico`](#maestro-generador-indice-automatico)
- [`verificador-citas-referencias`](#maestro-verificador-citas-referencias)
- [`formateador-bibliografia`](#maestro-formateador-bibliografia)
- [`limpiador-markdown-pegado`](#maestro-limpiador-markdown-pegado)
- [`comparador-borradores-metricas`](#maestro-comparador-borradores-metricas)
- [`extractor-glosario-terminos`](#maestro-extractor-glosario-terminos)
- [`generador-resumen-ejecutivo-estructurado`](#maestro-generador-resumen-ejecutivo-estructurado)
- [`contador-silabas-fonetica`](#maestro-contador-silabas-fonetica)

### 7. Time, Agenda, Tasks and Operating Windows (10)

- [`planificador-bloques-tiempo`](#maestro-planificador-bloques-tiempo)
- [`detector-conflictos-agenda`](#maestro-detector-conflictos-agenda)
- [`calculadora-cuenta-regresiva`](#maestro-calculadora-cuenta-regresiva)
- [`programador-recurrencias`](#maestro-programador-recurrencias)
- [`rastreador-rachas-habitos`](#maestro-rastreador-rachas-habitos)
- [`calculadora-horas-efectivas`](#maestro-calculadora-horas-efectivas)
- [`convertidor-cron-legible`](#maestro-convertidor-cron-legible)
- [`calculadora-ventanas-sla`](#maestro-calculadora-ventanas-sla)
- [`calculadora-edad-exacta`](#maestro-calculadora-edad-exacta)
- [`conversor-unidades-tiempo`](#maestro-conversor-unidades-tiempo)

### 8. Personal Finance, Budgets and Taxes (10)

- [`calculadora-cuota-prestamo`](#maestro-calculadora-cuota-prestamo)
- [`simulador-ahorro-meta`](#maestro-simulador-ahorro-meta)
- [`calculadora-impuestos-iva-retencion`](#maestro-calculadora-impuestos-iva-retencion)
- [`divisor-cuentas-gastos`](#maestro-divisor-cuentas-gastos)
- [`conversor-moneda-tasa-fija`](#maestro-conversor-moneda-tasa-fija)
- [`calculadora-depreciacion-activos`](#maestro-calculadora-depreciacion-activos)
- [`calculadora-punto-equilibrio-negocio`](#maestro-calculadora-punto-equilibrio-negocio)
- [`calculadora-inflacion-poder-adquisitivo`](#maestro-calculadora-inflacion-poder-adquisitivo)
- [`calculadora-descuentos-encadenados`](#maestro-calculadora-descuentos-encadenados)
- [`calculadora-rentabilidad-inversion`](#maestro-calculadora-rentabilidad-inversion)

### 9. Health, Wellbeing and Physical Activity (Not Medical) (10)

- [`calculadora-ritmo-entrenamiento`](#maestro-calculadora-ritmo-entrenamiento)
- [`calculadora-volumen-carga-entrenamiento`](#maestro-calculadora-volumen-carga-entrenamiento)
- [`calculadora-hidratacion-base`](#maestro-calculadora-hidratacion-base)
- [`calculadora-macros-porcion`](#maestro-calculadora-macros-porcion)
- [`calculadora-zonas-frecuencia-base`](#maestro-calculadora-zonas-frecuencia-base)
- [`calculadora-sueno-ciclos`](#maestro-calculadora-sueno-ciclos)
- [`calculadora-indice-masa-referencia`](#maestro-calculadora-indice-masa-referencia)
- [`calculadora-gasto-energetico-formula`](#maestro-calculadora-gasto-energetico-formula)
- [`calculadora-porcentaje-grasa-referencia`](#maestro-calculadora-porcentaje-grasa-referencia)
- [`calculadora-calorias-actividad-met`](#maestro-calculadora-calorias-actividad-met)

### 10. Travel, Logistics, Routes and Mobility (10)

- [`calculadora-tiempo-viaje-eta`](#maestro-calculadora-tiempo-viaje-eta)
- [`calculadora-consumo-combustible`](#maestro-calculadora-consumo-combustible)
- [`planificador-itinerario-dias`](#maestro-planificador-itinerario-dias)
- [`calculadora-peso-equipaje`](#maestro-calculadora-peso-equipaje)
- [`conversor-tallas-medidas-viaje`](#maestro-conversor-tallas-medidas-viaje)
- [`calculadora-presupuesto-viaje`](#maestro-calculadora-presupuesto-viaje)
- [`generador-lista-equipaje`](#maestro-generador-lista-equipaje)
- [`calculadora-capacidad-carga-vehiculo`](#maestro-calculadora-capacidad-carga-vehiculo)
- [`calculadora-rendimiento-flota`](#maestro-calculadora-rendimiento-flota)
- [`calculadora-tarifa-trayecto`](#maestro-calculadora-tarifa-trayecto)

### 11. Learning, Study and Active Memory (10)

- [`generador-tarjetas-repaso-leitner`](#maestro-generador-tarjetas-repaso-leitner)
- [`calculadora-retencion-repaso`](#maestro-calculadora-retencion-repaso)
- [`analizador-vocabulario-texto`](#maestro-analizador-vocabulario-texto)
- [`generador-esquema-estudio`](#maestro-generador-esquema-estudio)
- [`calculadora-progreso-objetivos`](#maestro-calculadora-progreso-objetivos)
- [`extractor-preguntas-definiciones`](#maestro-extractor-preguntas-definiciones)
- [`comparador-listas-dominio`](#maestro-comparador-listas-dominio)
- [`calculadora-ponderacion-calificaciones`](#maestro-calculadora-ponderacion-calificaciones)
- [`organizador-fuentes-estudio`](#maestro-organizador-fuentes-estudio)
- [`generador-flashcards-tsv`](#maestro-generador-flashcards-tsv)

### 12. Local Security, Permissions, Auditing and Resilience (10)

- [`verificador-permisos-ruta`](#maestro-verificador-permisos-ruta)
- [`auditor-integridad-hashes`](#maestro-auditor-integridad-hashes)
- [`sanitizador-entradas-texto`](#maestro-sanitizador-entradas-texto)
- [`verificador-rate-limit-local`](#maestro-verificador-rate-limit-local)
- [`registrador-auditoria-jsonl`](#maestro-registrador-auditoria-jsonl)
- [`verificador-circuit-breaker`](#maestro-verificador-circuit-breaker)
- [`validador-estructura-respuesta`](#maestro-validador-estructura-respuesta)
- [`generador-respaldo-manifiesto`](#maestro-generador-respaldo-manifiesto)
- [`diagnostico-entorno-go`](#maestro-diagnostico-entorno-go)
- [`auditor-politica-seguridad`](#maestro-auditor-politica-seguridad)

## Cards: catalog entries

### Core: calculation, text and field work in natural language

<a id="herramienta-calculadora"></a>

#### `calculadora`

- **Aliases:** calculator, calcular, cuanto es, cuánto es, how much is
- **What it does (Spanish, verbatim from the catalog):** Calculadora segura: + - * / % ^, paréntesis, raíz, sqrt, abs, ln, log10, sen/cos/tan (grados), pi. Sin shell ni eval.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  2+2
  ```

  ```
  cuánto es (15+5)*3
  ```

  ```
  raíz de 144
  ```

  ```
  sqrt(2)^2
  ```

- **Inputs (declared slots, Spanish verbatim):** `expresion` (numero, required): expresión aritmética completa
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** expresión válida sin variables; divisor distinto de cero
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-conversiones"></a>

#### `conversiones`

- **Aliases:** convertir, convierte, convert, unidades, units
- **What it does (Spanish, verbatim from the catalog):** Conversión de unidades: longitud, masa (incluye arroba = 12,5 kg y carga de café = 125 kg), volumen, temperatura y área (incluye hectárea y fanegada = 6.400 m²).
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  convierte 5 km a millas
  ```

  ```
  10 arrobas a kg
  ```

  ```
  convert 100 f to c
  ```

  ```
  2 hectáreas en fanegadas
  ```

- **Inputs (declared slots, Spanish verbatim):** `cantidad` (numero, required): cantidad a convertir; `unidad_origen` (unidad, required): unidad de la cantidad; `unidad_destino` (unidad, required): unidad pedida
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** ambas unidades de la misma magnitud y conocidas
- **Equivalences it applies (Spanish verbatim):** arroba = 12,5 kg; carga de café = 125 kg; fanegada = 6.400 m²; hectárea = 10.000 m²
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-fechas"></a>

#### `fechas`

- **Aliases:** dates, dias entre, días entre, days between
- **What it does (Spanish, verbatim from the catalog):** Días entre dos fechas, día de la semana de una fecha, sumar/restar días a una fecha y días que faltan para una fecha.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  días entre 2026-01-01 y 2026-02-01
  ```

  ```
  qué día es 2026-12-25
  ```

  ```
  suma 30 días a 2026-12-15
  ```

- **Inputs (declared slots, Spanish verbatim):** `fecha` (fecha, required): fecha o par de fechas; `dias` (numero, optional): días a sumar/restar
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** fecha válida en formato reconocible
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-porcentaje"></a>

#### `porcentaje`

- **Aliases:** percent, percentage, %
- **What it does (Spanish, verbatim from the catalog):** Porcentaje de una cantidad, qué porcentaje es una parte del total, aumento y descuento porcentual.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  15% de 200
  ```

  ```
  qué porcentaje es 30 de 200
  ```

  ```
  200 con 15% de descuento
  ```

- **Inputs (declared slots, Spanish verbatim):** `porcentaje` (numero, required): tanto por ciento; `cantidad` (numero, required): base del cálculo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** base distinta de cero al pedir qué porcentaje es una parte
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-interes-simple"></a>

#### `interes-simple`

- **Aliases:** interés simple, simple interest
- **What it does (Spanish, verbatim from the catalog):** Interés simple: capital, tasa anual y plazo en años o meses; devuelve interés y total.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  interés simple de 1000000 al 12% anual por 2 años
  ```

- **Inputs (declared slots, Spanish verbatim):** `capital` (numero, required): capital inicial; `tasa_anual` (numero, required): tasa anual %; `plazo` (numero, required): plazo en años o meses
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** capital, tasa y plazo presentes; sin ellos no se inventa ninguno
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-interes-compuesto"></a>

#### `interes-compuesto`

- **Aliases:** interés compuesto, compound interest
- **What it does (Spanish, verbatim from the catalog):** Interés compuesto anual: capital, tasa anual y plazo en años o meses; devuelve interés y total.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  interés compuesto de 1000000 al 12% anual por 2 años
  ```

- **Inputs (declared slots, Spanish verbatim):** `capital` (numero, required): capital inicial; `tasa_anual` (numero, required): tasa anual %; `plazo` (numero, required): plazo en años o meses
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** capital, tasa y plazo presentes; sin ellos no se inventa ninguno
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-densidad-siembra"></a>

#### `densidad-siembra`

- **Aliases:** densidad de siembra, planting density, plantas por hectárea
- **What it does (Spanish, verbatim from the catalog):** Plantas por hectárea según distancia entre surcos y entre plantas (cuadro o tresbolillo).
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  densidad de siembra 1,5 x 1 m
  ```

  ```
  densidad tresbolillo a 2 m
  ```

- **Inputs (declared slots, Spanish verbatim):** `distancia_surcos` (numero, required): distancia entre surcos en m; `distancia_plantas` (numero, required): distancia entre plantas en m
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** distancias positivas
- **Equivalences it applies (Spanish verbatim):** tresbolillo = 1,1547 × cuadro
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-dosis-fertilizante"></a>

#### `dosis-fertilizante`

- **Aliases:** dosis de fertilizante, fertilizer dose, bultos por hectárea
- **What it does (Spanish, verbatim from the catalog):** Dosis en kg/ha llevada a kilos totales y bultos para un área, o a gramos por planta según densidad.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  dosis 200 kg/ha en 2 hectáreas
  ```

  ```
  dosis 200 kg/ha con 5000 plantas/ha
  ```

- **Inputs (declared slots, Spanish verbatim):** `dosis_kg_ha` (numero, required): dosis en kg/ha; `area_ha` (numero, optional): área en hectáreas; `densidad` (numero, optional): plantas por hectárea
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** dosis presente y área o densidad para llevarla a totales/gramos por planta
- **Equivalences it applies (Spanish verbatim):** bulto = 50 kg salvo que se diga otro peso
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-regla-de-tres"></a>

#### `regla-de-tres`

- **Aliases:** regla de 3, rule of three
- **What it does (Spanish, verbatim from the catalog):** Regla de tres simple directa: si a equivale a b, cuánto equivale c.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  regla de tres: 5 kg cuestan 20000, cuánto cuestan 8
  ```

- **Inputs (declared slots, Spanish verbatim):** `a` (numero, required): primer término; `b` (numero, required): equivalente de a; `c` (numero, required): término a resolver
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** a distinto de cero; proporción directa declarada
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-promedio"></a>

#### `promedio`

- **Aliases:** average, media
- **What it does (Spanish, verbatim from the catalog):** Promedio (media aritmética) de una lista de números.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  promedio de 10, 20 y 30
  ```

- **Inputs (declared slots, Spanish verbatim):** `valores` (lista, required): lista de números
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** al menos un valor numérico
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-texto"></a>

#### `texto`

- **Aliases:** text, contar palabras, word count, mayúsculas, uppercase
- **What it does (Spanish, verbatim from the catalog):** Contar palabras/caracteres, pasar a mayúsculas, minúsculas o título e invertir un texto.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  cuenta palabras: hola mundo cruel
  ```

  ```
  mayúsculas: hola mundo
  ```

- **Inputs (declared slots, Spanish verbatim):** `texto` (texto, required): texto a transformar/contar
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** texto presente tras el comando
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-hash-sha256"></a>

#### `hash-sha256`

- **Aliases:** sha256, hash
- **What it does (Spanish, verbatim from the catalog):** Hash SHA-256 (hexadecimal) de un texto.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  sha256 de hola mundo
  ```

- **Inputs (declared slots, Spanish verbatim):** `texto` (texto, required): texto a resumir
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** texto presente; el punto final es contenido
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-uuid"></a>

#### `uuid`

- **Aliases:** guid, identificador único
- **What it does (Spanish, verbatim from the catalog):** Genera un UUID versión 4 aleatorio (crypto/rand).
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  genera un uuid
  ```

- **Inputs (declared slots, Spanish verbatim):** `cantidad` (numero, optional): cuántos generar
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** ninguna: genera con crypto/rand
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent

<a id="herramienta-contrasena"></a>

#### `contrasena`

- **Aliases:** contraseña, password, clave segura
- **What it does (Spanish, verbatim from the catalog):** Genera una contraseña aleatoria segura (crypto/rand), 16 caracteres por defecto, entre 8 y 128.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  genera una contraseña de 20 caracteres
  ```

- **Inputs (declared slots, Spanish verbatim):** `longitud` (numero, optional): largo entre 8 y 128
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** largo dentro de 8–128; nunca se registra ni se repite en logs
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent

<a id="herramienta-json"></a>

#### `json`

- **Aliases:** json válido, formatear json, validate json
- **What it does (Spanish, verbatim from the catalog):** Valida, formatea (indentado) o minifica un JSON.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  json válido: {"a":1}
  ```

  ```
  formatea json: {"a":1}
  ```

- **Inputs (declared slots, Spanish verbatim):** `json` (texto, required): documento JSON
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** JSON presente tras el comando
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-base64"></a>

#### `base64`

- **Aliases:** b64
- **What it does (Spanish, verbatim from the catalog):** Codifica y decodifica Base64 (estándar, con relleno).
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  base64 codifica hola mundo
  ```

  ```
  decodifica base64 aG9sYQ==
  ```

- **Inputs (declared slots, Spanish verbatim):** `texto` (texto, required): texto a codificar o decodificar; `direccion` (texto, required): codifica o decodifica
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** dirección explícita; al decodificar, alfabeto Base64 válido
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-url"></a>

#### `url`

- **Aliases:** url encode, url decode, codificar url
- **What it does (Spanish, verbatim from the catalog):** Codifica y decodifica texto para URL (percent-encoding, espacio como +).
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  url encode hola mundo
  ```

  ```
  url decode hola+mundo
  ```

- **Inputs (declared slots, Spanish verbatim):** `texto` (texto, required): texto a codificar o decodificar; `direccion` (texto, required): encode o decode
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** dirección explícita
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-encadenamiento-multi-paso"></a>

#### `encadenamiento-multi-paso`

- **Aliases:** multi-step chaining, calculo encadenado, vpn, regresion, credito cuotas
- **What it does (Spanish, verbatim from the catalog):** Problemas serios multi-paso resueltos encadenando herramientas locales sin modelo, con cada paso y su verificación: finanzas (crédito en cuotas, VPN, tasa real de Fisher, equilibrio, flujo de caja, matriz de utilidad, depreciación, recolectores, precio por carga), regresión y estadística (mínimos cuadrados, binomial, AUDPC, programación lineal) y dosis/café (nutrientes→fuentes→bultos→costo, densidad→mortalidad→resiembra, cereza→cargas→ingreso, broca, dilución, riego, secado, intercalado, lote trapezoidal, tanque de aplicación, conversión múltiple). Solo reclama el mensaje si todos los datos están presentes.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  crédito de 18000000 en 36 cuotas mensuales al 1.4% mensual, calcula cuota, total e intereses
  ```

  ```
  x=[1200, 1400, 1600], y=[18, 22, 27], ajusta por mínimos cuadrados y predice a 1700
  ```

- **Inputs (declared slots, Spanish verbatim):** `datos` (lista, required): todos los datos del problema compuesto
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** solo reclama si TODOS los datos están presentes; incompleto no se encadena a medias
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent

<a id="herramienta-oleada-nucleo"></a>

#### `oleada-nucleo`

- **Aliases:** nucleo, rag
- **What it does (Spanish, verbatim from the catalog):** Núcleo confiable y memoria (oleada 5): RAG general multiusuario con colecciones aisladas por usuario, cita fuente/DOI/página/fragmento y abstención sin evidencia; almacén BM25 en disco con índice perezoso y presupuesto RAM (arranque ≤1 MiB, primera consulta ≤16 MiB, ≤256 KiB por sesión extra, caché ≤8 MiB); vectores/coseno, BPE, numérico (resolver Ax=b, eigen, SVD), DAG reversible, permisos con auditoría encadenada, firma de plásmidos Wasm, sincronía offline, respaldo con restauración probada, memoria con procedencia, proyectos, multiagente con árbitro, evaluación y MCP gobernado. Despacho explícito «nucleo: …» o herramienta del modelo, 0 tokens.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  nucleo: rag: El café se siembra en almácigo ;; La roya ataca la hoja ?? ¿dónde se siembra el café?
  ```

  ```
  nucleo: coseno: 1 2 3 | 4 5 6
  ```

  ```
  nucleo: presupuesto
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-oleada-ciencia"></a>

#### `oleada-ciencia`

- **Aliases:** ciencia
- **What it does (Spanish, verbatim from the catalog):** Estadística y ciencia general todo dominio (oleada 6): diseño experimental con croquis, comparaciones Tukey/LSD/Duncan con letras, potencia y tamaño de muestra, AMMI/GGE, modelo mixto REML, GLM Poisson/binomial negativa, GAM, Kaplan-Meier/Cox/AFT, área bajo curva de progreso, kriging y variograma, Moran/LISA, ETS automático, PELT/CUSUM, diversidad y ordenación (PCA/PCoA/NMDS), metaanálisis DL/REML con I², ridge/lasso/Huber/cuantílica, boosting por histogramas, explicabilidad, gráficos SVG por capas, ODE/SDE/DDE, MCMC con R-hat/ESS, evolución diferencial/NSGA-II y Louvain. MILP fuera declarado (plásmido firmado). Despacho «ciencia: …» o herramienta del modelo, 0 tokens.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  ciencia: diversidad: 10 5 3 1
  ```

  ```
  ciencia: diseno bloques: A B C bloques 4
  ```

  ```
  ciencia: tamano muestra delta 0.5 sigma 1
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-oleada-campovivo"></a>

#### `oleada-campovivo`

- **Aliases:** campovivo
- **What it does (Spanish, verbatim from the catalog):** Campo vivo y percepción general (oleada 7): gemelo digital de lotes/unidades con margen y costo/kg, SIG offline (GeoJSON, área, punto-en-polígono, teselas XYZ/quadkey, PMTiles), visitas con acuerdos vencidos y ruta vecino-más-cercano, mercado solo con datos dados con fecha y fuente (ingreso neto, bolsa+ diferencial+TRM a COP/kg, equilibrio; no inventa precios), trazabilidad lote→venta con hash encadenado y QR, visión clásica (severidad %, cobertura, Otsu), gobernados correo/calendario/contactos con aprobación, Termux:API allowlist, MQTT 3.1.1 nativo, etiquetas QR propio/ESC-POS/IPP y tablero HTML sin recursos externos. Condicionales Whisper/Piper/Tesseract/ONNX/spaCy/Opus/CDP/WhatsApp/Modbus solo puerta firmada. Despacho «campovivo: …» o herramienta del modelo, 0 tokens.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  campovivo: mercado neto kg 100 precio 10000 transporte 200 comision 2
  ```

  ```
  campovivo: qr: CHASE1|lote-1
  ```

  ```
  campovivo: quadkey lon -75.5 lat 4.8 zoom 12
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-oleada-datosgis"></a>

#### `oleada-datosgis`

- **Aliases:** datosgis
- **What it does (Spanish, verbatim from the catalog):** Datos, GIS y editorial general todo dominio (oleada 8): Parquet lectura/escritura y Arrow IPC, GeoTIFF/COG acotado con NDVI zonal, pendiente/aspecto, flujo D8 y TWI, SQL espacial propio (ST_Intersects/Within/DWithin, WKT/WKB/GeoPackage), tablas PDF a CSV por geometría, plásmidos firmados Typst/Graphviz/qpdf, pipeline editorial verificable con revisión en frío de otro actor y depósito con DOI, bibliografía que se abstiene sin fuente y declara contradicciones, finanzas operativas por centro libre con flujo y saldo proyectado en centavos, plugins Wasm firmados revocables, espacios multiusuario con auditoría y especificaciones Vega-Lite/Mermaid. Condicionales DuckDB/GDAL/FFmpeg/LibreOffice/Pandoc solo puerta. Despacho «datosgis: …» o herramienta del modelo, 0 tokens.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  datosgis: area POLYGON((0 0, 100 0, 100 50, 0 50, 0 0))
  ```

  ```
  datosgis: finanzas: tienda:ventas 1000000; tienda:arriendo -400000
  ```

  ```
  datosgis: condicionales
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-oleada-autonomia"></a>

#### `oleada-autonomia`

- **Aliases:** autonomia
- **What it does (Spanish, verbatim from the catalog):** Autonomía con compuertas todo dominio (oleada 9): auto-mejora gobernada de skills con cuarentena, compuerta de regresión y aprobación humana (nadie se aprueba solo), GLMM Poisson/binomial cero-inflado con intercepto aleatorio, ARIMA/SARIMA acotado con selección AICc y pronóstico con intervalos, overlay GIS de áreas exactas intersección/unión/diferencia, simulación de escenarios con Monte Carlo P10/P50/P90 y procedencia de parámetros obligatoria, puerta ONNX (hash firmado, lista blanca de ops, sin datos externos) y contratos dron/sandbox/modelo local/riego solo interlocks, simulación y parada manual: la actuación real es imposible por construcción. Despacho «autonomia: …» o herramienta del modelo, 0 tokens.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  autonomia: arima: 10 11 12 11 13 14 13 15 16 15 17 18
  ```

  ```
  autonomia: overlay interseccion: 0,0 10,0 10,10 0,10 | 5,5 15,5 15,15 5,15
  ```

  ```
  autonomia: contratos
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-gestion"></a>

#### `gestion`

- **Aliases:** contabilidad, cuentas por cobrar, cuentas por pagar, balance del mes, caficultores, ficha de contacto
- **What it does (Spanish, verbatim from the catalog):** Gestión general local, 0 tokens: contabilidad de finca o cualquier negocio (ingresos, gastos, categorías, lote/centro de costo, cuentas por cobrar/pagar con abonos, balance devengado y de caja, flujo por periodo, exportable CSV/JSON), notas de gestión con etiquetas y recordatorios, y contactos de cualquier tipo (caficultor, cliente, proveedor) con fincas/lotes, visitas, historial y compromisos. Datos locales por usuario con respaldo zip sha256 y restauración validada. Se usa en el chat en palabras ordinarias o vía herramienta_gestion del modelo; no se prueba desde el desktop porque necesita identidad de usuario.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  gestion: vendí café por 2 millones en el lote 3
  ```

  ```
  gestion: me deben 500 mil de la cosecha
  ```

  ```
  gestion: balance de este mes
  ```

  ```
  gestion: mis caficultores
  ```

- **Inputs (declared slots, Spanish verbatim):** `orden` (texto, required): verbo explícito con monto o referencia completa: vendí/compré/me deben/debo/cobré/pagué/balance/ficha
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** solo reclama verbos explícitos; charla sobre plata es conversación; datos locales por usuario; respaldo con ruta fijada por el adaptador, nunca por el argumento; sin borrado ni edición de movimientos: un error se corrige con movimiento contrario declarado
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent

### Universal: statistics, finance, formats and diagnostics

<a id="herramienta-estadistica-serie"></a>

#### `estadistica-serie`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Media, mediana, moda, cuartiles, IQR, desviación estándar, CV, percentiles, ponderado y outliers
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  estadística de: 12, 15, 18, 22, 14
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent

<a id="herramienta-finanzas-suite"></a>

#### `finanzas-suite`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Conversión de tasas EA/MV/TV, amortización francesa/alemana, VPN, TIR, Payback, margen vs markup y CAGR
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  convierte 18% efectivo anual a mes vencido
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-matematica-avanzada"></a>

#### `matematica-avanzada`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Ecuaciones cuadráticas (reales/complejas), sistemas lineales 2x2/3x3, factorial/combinaciones/MCD/MCM/primos big.Int
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  resuelve 2x^2 - 5x - 3 = 0
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-unidades-universal"></a>

#### `unidades-universal`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Unidades SI vs IEC (KB/KiB), tiempos de descarga, presión, energía, potencia, velocidad, área y temperatura
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  cuánto tarda descargar 45 GiB a 120 Mbps
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-zonas-horarias"></a>

#### `zonas-horarias`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Zonas IANA/español con DST, comparador multi-ciudad y conversión de timestamps Unix (s/ms/µs/ns)
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  timestamp 1735689600 a fecha en Bogotá
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-plazos-calendario"></a>

#### `plazos-calendario`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Suma/resta de días hábiles, aritmética de tiempos HH:MM:SS, semana ISO del año y años bisiestos
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  suma 15 días hábiles al 2026-12-15
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-legibilidad-texto"></a>

#### `legibilidad-texto`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Conteo estructural, TTR, tiempos de lectura/locución e índice Fernández Huerta en español
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  analiza legibilidad: Tu texto aquí
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent

<a id="herramienta-diff-texto"></a>

#### `diff-texto`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Comparación línea por línea LCS con porcentaje de similitud sin gastar modelo
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  diff:
  linea 1
  ---
  linea 2
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-extraer-patrones"></a>

#### `extraer-patrones`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Extracción determinista de correos, URLs limpias (sin utm_*), IPv4, fechas y montos
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  extrae correos y enlaces limpios: ...
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent

<a id="herramienta-normalizar-texto"></a>

#### `normalizar-texto`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Slugs SEO, camelCase/PascalCase/snake_case/kebab-case y deduplicación/ordenamiento de líneas
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  convierte a slug: Informe Técnico 2026
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-validar-formato"></a>

#### `validar-formato`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Linter JSON (línea/columna exacta y claves duplicadas), CSV, XML, Luhn, ISBN-10/13, email y URL
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  verifica si el ISBN 978-0-306-40615-7 es válido
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-tabla-query"></a>

#### `tabla-query`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Perfilado estadístico, agrupación con suma y análisis estadístico por columna sobre CSV/TSV
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  perfilar tabla:
  col1,col2
  A,10
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-cripto-codec"></a>

#### `cripto-codec`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** SHA-512, HMAC-SHA256, inspector local de JWT (exp/iat) y generador criptográfico ULID/tokens
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  genera un ulid
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-inspeccion-archivo"></a>

#### `inspeccion-archivo`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Ficha técnica, SHA-256, conteo de líneas y resumen por extensión dentro de raíz autorizada
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  inspecciona archivo datos.csv
  ```

- **Inputs (declared slots, Spanish verbatim):** `ruta` (archivo, required): archivo dentro de la carpeta autorizada; `carpeta_autorizada` (archivo, required): raíz permitida
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** ruta dentro de la carpeta autorizada; fuera se deniega; solo lectura
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent

<a id="herramienta-red-diagnostico"></a>

#### `red-diagnostico`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Verificación HTTP/HTTPS y expiración de certificado SSL con bloqueo anti-SSRF
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  verifica ssl de https://example.com
  ```

- **Inputs (declared slots, Spanish verbatim):** `url` (texto, required): URL http/https a verificar
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** URL pública; bloqueo anti-SSRF a redes privadas; con red: no corre offline
- **Limits:** 0 tokens · **network declared** in the single registry · input ≤8,000 runes · risk medium · not declared idempotent

### Advanced suite: Excel, PDF and repositories (explicit name)

<a id="herramienta-auditor-hojas-calculo"></a>

#### `auditor-hojas-calculo`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Audita una tabla CSV/TSV pegada o un archivo XLSX/ODS/CSV en la raíz autorizada: encabezados duplicados/vacíos, filas irregulares, errores de fórmula (#DIV/0!…), fórmulas, vacíos y sumas por columna numérica (1.234,56 y 1,234.56)
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  auditor-hojas-calculo:
  producto;cantidad;precio
  café;2;1.234,56
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-diff-planillas"></a>

#### `diff-planillas`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Compara dos tablas por clave (clave=columna, o primera columna): filas agregadas, retiradas y celdas cambiadas con variación numérica exacta
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  diff-planillas: clave=id
  id;precio
  1;100
  ---
  id;precio
  1;120
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-consolidador-tablas"></a>

#### `consolidador-tablas`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Une varias tablas separadas por --- con unión de encabezados y deduplicación exacta; devuelve CSV consolidado
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  consolidador-tablas:
  id;precio
  1;100
  ---
  id;cantidad
  2;5
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-costos-desde-tabla"></a>

#### `costos-desde-tabla`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Total de costos desde una tabla (cantidad × precio, columnas autodetectadas), subtotal por grupo e IVA opcional (iva=19%)
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  costos-desde-tabla: iva=19%
  producto;cantidad;precio
  café;2;1.234,56
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-buscar-en-pdf"></a>

#### `buscar-en-pdf`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Busca un término en un PDF de la raíz autorizada y cita página y fragmento; si no está, lo declara sin inventar
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  buscar-en-pdf: fertilización | libros/cafe.pdf
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-diagnostico-pdf"></a>

#### `diagnostico-pdf`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Ficha y diagnóstico de un PDF: páginas, título, texto extraíble o escaneado/cifrado declarado, sin OCR inventado
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  diagnostico-pdf: libros/cafe.pdf
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-tablas-pdf"></a>

#### `tablas-pdf`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Extrae filas tabulares heurísticas de un PDF (líneas con varias columnas numéricas) declarando que es heurística, no maquetación garantizada
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  tablas-pdf: libros/cafe.pdf
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-mapa-repo"></a>

#### `mapa-repo`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Mapa acotado de un repositorio en la raíz autorizada: archivos, extensiones, carpetas principales y archivos clave, sin seguir enlaces que escapen
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  mapa-repo: .
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-extraer-reglas-repo"></a>

#### `extraer-reglas-repo`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Extrae reglas declaradas (debe/nunca/siempre/prohibido/must/never) de AGENTS/README/CONTRIBUTING/docs con cita archivo:línea
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  extraer-reglas-repo: .
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-idea-a-plan-repo"></a>

#### `idea-a-plan-repo`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Convierte una idea en plan determinista S/M/L con pasos, archivos probables, pruebas, riesgos y criterio de cierre, a 0 tokens
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  idea-a-plan-repo: agregar exportar CSV a la tabla de costos
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-impacto-aplicacion"></a>

#### `impacto-aplicacion`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Clasifica archivos cambiados por área, riesgo y pruebas sugeridas antes de aplicar un cambio
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  impacto-aplicacion:
  internal/tools/tools.go
  docs/herramientas-locales.md
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-auditor-readme-secretos"></a>

#### `auditor-readme-secretos`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Audita README (par bilingüe, secciones, licencia) y busca patrones de secretos sin mostrar jamás el valor, solo archivo:línea y tipo
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  auditor-readme-secretos: .
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-auditor-cerebros-sync"></a>

#### `auditor-cerebros-sync`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Audita sincronía documental por metadatos: pares .md/.en.md huérfanos, tamaños y fecha más reciente, sin leer contenido sensible
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  auditor-cerebros-sync: docs
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-selector-stack-ubuntu"></a>

#### `selector-stack-ubuntu`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Recomienda lenguaje/stack en Ubuntu según requisitos (binario, offline, datos, web, Android…) con puntaje y razones deterministas
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  selector-stack-ubuntu: binario único offline, Android y CLI rápida
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

### Local auxiliaries: prepare and audit before an auxiliary model

<a id="herramienta-preparador-texto-chunks"></a>

#### `preparador-texto-chunks`

- **Aliases:** prepara chunks, trocea texto
- **What it does (Spanish, verbatim from the catalog):** Trocea texto local con tamaño/solape, conteos y SHA-256 por trozo antes de texto/embeddings/rerank, 0 tokens.
- **How to invoke it:** By explicit name at the start of the message, followed by ":" and the data, as in the example.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  preparador-texto-chunks: tamano=500 solape=50 | texto…
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-inspector-media-local"></a>

#### `inspector-media-local`

- **Aliases:** inspecciona media, ficha media
- **What it does (Spanish, verbatim from the catalog):** Inspecciona imagen/audio/video local por magic bytes, tamaño, dimensiones y hash dentro de raíz autorizada, 0 tokens.
- **How to invoke it:** By explicit name at the start of the message, followed by ":" and the data, as in the example.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  inspector-media-local: foto.jpg
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-filtro-candidatos-local"></a>

#### `filtro-candidatos-local`

- **Aliases:** filtra candidatos, preselecciona candidatos
- **What it does (Spanish, verbatim from the catalog):** Preselecciona candidatos por relevancia lexical local antes de rerank/embeddings, 0 tokens.
- **How to invoke it:** By explicit name at the start of the message, followed by ":" and the data, as in the example.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  filtro-candidatos-local: café pergamino | té
  café pergamino seco
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-preparador-guion-voz"></a>

#### `preparador-guion-voz`

- **Aliases:** prepara guion voz, guion para voz
- **What it does (Spanish, verbatim from the catalog):** Limpia y segmenta guion para TTS local/auxiliar con duración estimada, 0 tokens.
- **How to invoke it:** By explicit name at the start of the message, followed by ":" and the data, as in the example.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  preparador-guion-voz: Hola. Hoy hablamos de café.
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-auditor-transcripcion-local"></a>

#### `auditor-transcripcion-local`

- **Aliases:** audita transcripcion, revisa transcripción
- **What it does (Spanish, verbatim from the catalog):** Audita transcripción: palabras, ritmo, muletillas, repeticiones, marcas e inaudibles, 0 tokens.
- **How to invoke it:** By explicit name at the start of the message, followed by ":" and the data, as in the example.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  auditor-transcripcion-local: [00:01] hola hola eh café
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-presupuesto-auxiliares"></a>

#### `presupuesto-auxiliares`

- **Aliases:** presupuesto auxiliares, costo auxiliares
- **What it does (Spanish, verbatim from the catalog):** Estima tokens/costo por categoría auxiliar y ahorro por resolver local primero, 0 tokens.
- **How to invoke it:** By explicit name at the start of the message, followed by ":" and the data, as in the example.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  presupuesto-auxiliares: text=4000,2 embeddings=8000,0.1 local=3
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

### 60-tool expansion: real life in 12 families (explicit name)

#### Home, kitchen and shopping

<a id="herramienta-escalar-receta"></a>

#### `escalar-receta`

- **Aliases:** escala receta, ajustar receta
- **Family:** Home, kitchen and shopping
- **What it does (Spanish, verbatim from the catalog):** Escala ingredientes de una receta entre porciones (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  escalar-receta: de=4, a=6 | arroz:400 | pollo:600
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-comparador-precio-unitario"></a>

#### `comparador-precio-unitario`

- **Aliases:** precio por unidad, comparar precios
- **Family:** Home, kitchen and shopping
- **What it does (Spanish, verbatim from the catalog):** Compara ofertas por precio por unidad y declara la más barata (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  comparador-precio-unitario: A:10000/500 | B:18000/1000
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-inventario-vencimientos"></a>

#### `inventario-vencimientos`

- **Aliases:** vencimientos despensa
- **Family:** Home, kitchen and shopping
- **What it does (Spanish, verbatim from the catalog):** Ordena productos por vencimiento y marca vencidos o próximos (umbral_dias, 7 por defecto) (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  inventario-vencimientos: hoy=2026-12-16, umbral_dias=7 | leche:2026-12-18 | arroz:2027-06-01
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-costo-porcion"></a>

#### `costo-porcion`

- **Aliases:** costo por porción
- **Family:** Home, kitchen and shopping
- **What it does (Spanish, verbatim from the catalog):** Costo total y por porción desde ingredientes con costo (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  costo-porcion: porciones=4 | arroz:4000 | pollo:12000 | verduras:4000
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-lista-mercado-agrupada"></a>

#### `lista-mercado-agrupada`

- **Aliases:** lista de mercado
- **Family:** Home, kitchen and shopping
- **What it does (Spanish, verbatim from the catalog):** Agrupa y suma una lista de mercado por producto (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  lista-mercado-agrupada: arroz:2 | leche:1 | arroz:1 | huevos:12
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

#### Field, water and land

<a id="herramienta-caudal-riego"></a>

#### `caudal-riego`

- **Aliases:** caudal de riego
- **Family:** Field, water and land
- **What it does (Spanish, verbatim from the catalog):** Volumen y lámina de riego desde caudal, tiempo y área (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  caudal-riego: caudal_lps=2, horas=3, area_ha=0.5
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-lluvia-captacion-techo"></a>

#### `lluvia-captacion-techo`

- **Aliases:** captación de lluvia
- **Family:** Field, water and land
- **What it does (Spanish, verbatim from the catalog):** Litros captables de un techo según lluvia, área y eficiencia (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  lluvia-captacion-techo: lluvia_mm=20, techo_m2=80, eficiencia=0.85
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-mezcla-aspersora"></a>

#### `mezcla-aspersora`

- **Aliases:** mezcla en aspersora
- **Family:** Field, water and land
- **What it does (Spanish, verbatim from the catalog):** Producto por tanque y número de tanques según dosis y volumen (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  mezcla-aspersora: dosis_ml_l=2, tanque_l=20, volumen_total_l=200
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-area-poligono-coordenadas"></a>

#### `area-poligono-coordenadas`

- **Aliases:** área de polígono
- **Family:** Field, water and land
- **What it does (Spanish, verbatim from the catalog):** Área aproximada en hectáreas de un polígono lat/lon (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  area-poligono-coordenadas: 4.27,-75.90 | 4.27,-75.89 | 4.28,-75.89 | 4.28,-75.90
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-pendiente-terreno"></a>

#### `pendiente-terreno`

- **Aliases:** pendiente del terreno
- **Family:** Field, water and land
- **What it does (Spanish, verbatim from the catalog):** Pendiente % y grados desde desnivel y distancia horizontal (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  pendiente-terreno: desnivel_m=12, distancia_m=80
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

#### Business and sales

<a id="herramienta-precio-venta-margen"></a>

#### `precio-venta-margen`

- **Aliases:** precio con margen
- **Family:** Business and sales
- **What it does (Spanish, verbatim from the catalog):** Precio de venta para un margen bruto objetivo, con impuesto opcional (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  precio-venta-margen: costo=7000, margen=30%, impuesto=19%
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-punto-reorden"></a>

#### `punto-reorden`

- **Aliases:** punto de reorden
- **Family:** Business and sales
- **What it does (Spanish, verbatim from the catalog):** Punto de reorden con demanda diaria, plazo y colchón (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  punto-reorden: demanda_dia=12, plazo_dias=5, colchon=20
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-abc-inventario"></a>

#### `abc-inventario`

- **Aliases:** clasificación abc
- **Family:** Business and sales
- **What it does (Spanish, verbatim from the catalog):** Clasifica productos A/B/C por valor acumulado (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  abc-inventario: A:500 | B:300 | C:120 | D:50 | E:30
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-cotizacion-items"></a>

#### `cotizacion-items`

- **Aliases:** cotización por ítems
- **Family:** Business and sales
- **What it does (Spanish, verbatim from the catalog):** Total de cotización por cantidad, precio, descuento e impuesto (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  cotizacion-items: descuento=10%, impuesto=19% | café:2x50000 | envío:1x15000
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-conversion-ventas"></a>

#### `conversion-ventas`

- **Aliases:** conversión de ventas
- **Family:** Business and sales
- **What it does (Spanish, verbatim from the catalog):** Tasa de conversión, ticket y ventas necesarias para una meta (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  conversion-ventas: visitas=1000, ventas=35, ingresos=1750000, meta_ventas=50
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

#### Data and office

<a id="herramienta-csv-a-json"></a>

#### `csv-a-json`

- **Aliases:** convertir csv a json
- **Family:** Data and office
- **What it does (Spanish, verbatim from the catalog):** Convierte CSV/TSV con encabezados a JSON (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  csv-a-json: nombre,valor
  café,10
  roya,3
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-json-a-csv"></a>

#### `json-a-csv`

- **Aliases:** convertir json a csv
- **Family:** Data and office
- **What it does (Spanish, verbatim from the catalog):** Convierte arreglo JSON de objetos a CSV (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  json-a-csv: [{"nombre":"café","valor":10},{"nombre":"roya","valor":3}]
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-ordenar-csv-columna"></a>

#### `ordenar-csv-columna`

- **Aliases:** ordenar csv
- **Family:** Data and office
- **What it does (Spanish, verbatim from the catalog):** Ordena filas CSV por una columna numérica o de texto (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  ordenar-csv-columna: columna=valor, orden=desc | nombre,valor
  café,10
  roya,30
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-filtrar-csv-igual"></a>

#### `filtrar-csv-igual`

- **Aliases:** filtrar csv
- **Family:** Data and office
- **What it does (Spanish, verbatim from the catalog):** Filtra filas CSV donde una columna iguala un valor (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  filtrar-csv-igual: columna=zona, valor=norte | finca,zona
  A,norte
  B,sur
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-perfil-csv-vacios"></a>

#### `perfil-csv-vacios`

- **Aliases:** celdas vacías csv
- **Family:** Data and office
- **What it does (Spanish, verbatim from the catalog):** Cuenta filas, columnas, vacíos y únicos por columna CSV (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  perfil-csv-vacios: nombre,valor
  café,10
  roya,
  ,3
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

#### Text and documents

<a id="herramienta-ordenar-lineas-texto"></a>

#### `ordenar-lineas-texto`

- **Aliases:** ordenar líneas
- **Family:** Text and documents
- **What it does (Spanish, verbatim from the catalog):** Ordena líneas alfabéticamente, con opción de quitar duplicadas (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  ordenar-lineas-texto: unicas=si | roya
  café
  roya
  suelo
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-numerar-lineas"></a>

#### `numerar-lineas`

- **Aliases:** numerar líneas
- **Family:** Text and documents
- **What it does (Spanish, verbatim from the catalog):** Numera líneas de un texto (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  numerar-lineas: primera
  segunda
  tercera
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-reemplazar-texto"></a>

#### `reemplazar-texto`

- **Aliases:** buscar y reemplazar
- **Family:** Text and documents
- **What it does (Spanish, verbatim from the catalog):** Reemplazo literal contando ocurrencias (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  reemplazar-texto: buscar=café, reemplazar=Café | el café y otro café
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-iniciales-nombre"></a>

#### `iniciales-nombre`

- **Aliases:** iniciales del nombre
- **Family:** Text and documents
- **What it does (Spanish, verbatim from the catalog):** Iniciales y forma corta de un nombre (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  iniciales-nombre: Lucas Mateo Tabares Franco
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-envolver-texto"></a>

#### `envolver-texto`

- **Aliases:** ajustar ancho texto
- **Family:** Text and documents
- **What it does (Spanish, verbatim from the catalog):** Envuelve texto a un ancho máximo sin partir palabras (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  envolver-texto: ancho=24 | Chase trabaja sin internet y sin gastar tokens en lo frecuente
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

#### Code and web

<a id="herramienta-color-hex-rgb-hsl"></a>

#### `color-hex-rgb-hsl`

- **Aliases:** convertir color
- **Family:** Code and web
- **What it does (Spanish, verbatim from the catalog):** Convierte color HEX a RGB y HSL (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  color-hex-rgb-hsl: #7ac74f
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-contraste-wcag"></a>

#### `contraste-wcag`

- **Aliases:** contraste de color
- **Family:** Code and web
- **What it does (Spanish, verbatim from the catalog):** Razón de contraste WCAG entre dos colores HEX (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  contraste-wcag: texto=#111111, fondo=#ffffff
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-subred-cidr"></a>

#### `subred-cidr`

- **Aliases:** calculadora cidr
- **Family:** Code and web
- **What it does (Spanish, verbatim from the catalog):** Red, broadcast, máscara y hosts útiles de un CIDR IPv4 (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  subred-cidr: 192.168.1.10/24
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-semver-comparar"></a>

#### `semver-comparar`

- **Aliases:** comparar versiones
- **Family:** Code and web
- **What it does (Spanish, verbatim from the catalog):** Compara versiones semánticas y declara la mayor (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  semver-comparar: 0.21.16 | 0.22.0
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-query-string-parse"></a>

#### `query-string-parse`

- **Aliases:** parámetros de url
- **Family:** Code and web
- **What it does (Spanish, verbatim from the catalog):** Desarma parámetros de una URL o query string (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  query-string-parse: https://example.com/buscar?q=café&pagina=2
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

#### Time and productivity

<a id="herramienta-pomodoro-plan"></a>

#### `pomodoro-plan`

- **Aliases:** plan pomodoro
- **Family:** Time and productivity
- **What it does (Spanish, verbatim from the catalog):** Bloques de foco y descanso para una jornada (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  pomodoro-plan: minutos=180, foco=25, descanso=5
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-priorizar-ice"></a>

#### `priorizar-ice`

- **Aliases:** priorizar tareas ice
- **Family:** Time and productivity
- **What it does (Spanish, verbatim from the catalog):** Prioriza tareas por impacto, confianza y facilidad (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  priorizar-ice: A:9,8,6 | B:7,9,9 | C:10,5,4
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-estimacion-pert"></a>

#### `estimacion-pert`

- **Aliases:** estimación pert
- **Family:** Time and productivity
- **What it does (Spanish, verbatim from the catalog):** Estimación PERT optimista/probable/pesimista con desviación (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  estimacion-pert: optimista=2, probable=5, pesimista=11
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent

<a id="herramienta-capacidad-semana"></a>

#### `capacidad-semana`

- **Aliases:** capacidad semanal
- **Family:** Time and productivity
- **What it does (Spanish, verbatim from the catalog):** Capacidad real semanal descontando reuniones y colchón (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  capacidad-semana: horas_dia=8, dias=5, reuniones=6, colchon=20%
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-vencimientos-ordenados"></a>

#### `vencimientos-ordenados`

- **Aliases:** ordenar vencimientos
- **Family:** Time and productivity
- **What it does (Spanish, verbatim from the catalog):** Ordena compromisos por fecha y días restantes (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  vencimientos-ordenados: hoy=2026-12-16 | pago:2026-12-20 | informe:2026-12-18
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

#### Personal finance

<a id="herramienta-presupuesto-503020"></a>

#### `presupuesto-503020`

- **Aliases:** presupuesto 50 30 20
- **Family:** Personal finance
- **What it does (Spanish, verbatim from the catalog):** Reparte ingreso en necesidades, gustos y ahorro 50/30/20 (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  presupuesto-503020: ingreso=3000000
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-fondo-emergencia"></a>

#### `fondo-emergencia`

- **Aliases:** fondo de emergencia
- **Family:** Personal finance
- **What it does (Spanish, verbatim from the catalog):** Meta y meses para un fondo de emergencia (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  fondo-emergencia: gasto_mes=1500000, meses=6, actual=2000000, aporte=500000
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-suscripciones-anual"></a>

#### `suscripciones-anual`

- **Aliases:** costo suscripciones
- **Family:** Personal finance
- **What it does (Spanish, verbatim from the catalog):** Costo mensual y anual de suscripciones (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  suscripciones-anual: música:15000 | nube:30000 | video:25000
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-precio-hora-servicio"></a>

#### `precio-hora-servicio`

- **Aliases:** precio por hora
- **Family:** Personal finance
- **What it does (Spanish, verbatim from the catalog):** Precio hora desde ingreso meta, horas facturables y costos (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  precio-hora-servicio: meta_mes=4000000, horas_facturables=80, costos_mes=600000, impuesto=10%
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-flujo-caja-simple"></a>

#### `flujo-caja-simple`

- **Aliases:** flujo de caja
- **Family:** Personal finance
- **What it does (Spanish, verbatim from the catalog):** Flujo neto y acumulado desde ingresos y egresos por periodo (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  flujo-caja-simple: ene:3000000-2200000 | feb:3200000-2400000 | mar:2800000-2600000
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

#### Education and study

<a id="herramienta-nota-necesaria"></a>

#### `nota-necesaria`

- **Aliases:** nota que necesito
- **Family:** Education and study
- **What it does (Spanish, verbatim from the catalog):** Nota necesaria en lo que falta para alcanzar una meta (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  nota-necesaria: meta=4.0, acumulado=3.6, peso_falta=40%, escala=5
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-asistencia-porcentaje"></a>

#### `asistencia-porcentaje`

- **Aliases:** porcentaje asistencia
- **Family:** Education and study
- **What it does (Spanish, verbatim from the catalog):** Asistencia actual y faltas permitidas para un mínimo (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  asistencia-porcentaje: clases=40, asistidas=34, minimo=80%
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-plan-repaso-espaciado"></a>

#### `plan-repaso-espaciado`

- **Aliases:** repaso espaciado
- **Family:** Education and study
- **What it does (Spanish, verbatim from the catalog):** Fechas de repaso espaciado 1/3/7/14/30 días (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  plan-repaso-espaciado: inicio=2026-12-16
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-tiempo-lectura-libro"></a>

#### `tiempo-lectura-libro`

- **Aliases:** tiempo de lectura
- **Family:** Education and study
- **What it does (Spanish, verbatim from the catalog):** Horas y días para leer un libro según ritmo diario (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  tiempo-lectura-libro: paginas=320, paginas_hora=25, horas_dia=1
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-escala-notas"></a>

#### `escala-notas`

- **Aliases:** convertir nota
- **Family:** Education and study
- **What it does (Spanish, verbatim from the catalog):** Convierte una nota entre escalas y a porcentaje (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  escala-notas: nota=4.2, de=5, a=100
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

#### Travel and mobility

<a id="herramienta-distancia-coordenadas"></a>

#### `distancia-coordenadas`

- **Aliases:** distancia gps
- **Family:** Travel and mobility
- **What it does (Spanish, verbatim from the catalog):** Distancia haversine entre dos coordenadas (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  distancia-coordenadas: 4.2699,-75.9000 | 4.6097,-74.0817
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-reparto-combustible"></a>

#### `reparto-combustible`

- **Aliases:** repartir gasolina
- **Family:** Travel and mobility
- **What it does (Spanish, verbatim from the catalog):** Costo de combustible repartido entre pasajeros (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  reparto-combustible: distancia_km=300, consumo_km_l=12, precio_l=16000, personas=4
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-costo-parqueadero"></a>

#### `costo-parqueadero`

- **Aliases:** costo parqueadero
- **Family:** Travel and mobility
- **What it does (Spanish, verbatim from the catalog):** Costo de parqueadero por fracción y tope diario opcional (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  costo-parqueadero: minutos=190, fraccion_min=30, precio_fraccion=2500, tope_dia=20000
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-velocidad-tramos"></a>

#### `velocidad-tramos`

- **Aliases:** velocidad media tramos
- **Family:** Travel and mobility
- **What it does (Spanish, verbatim from the catalog):** Velocidad media real por tramos distancia/velocidad (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  velocidad-tramos: 60@60 | 40@40
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-presupuesto-peajes"></a>

#### `presupuesto-peajes`

- **Aliases:** presupuesto peajes
- **Family:** Travel and mobility
- **What it does (Spanish, verbatim from the catalog):** Total de peajes ida y vuelta por vehículo (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  presupuesto-peajes: ida_vuelta=si | peaje1:12000 | peaje2:15000
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

#### Security and privacy

<a id="herramienta-entropia-clave"></a>

#### `entropia-clave`

- **Aliases:** entropía contraseña
- **Family:** Security and privacy
- **What it does (Spanish, verbatim from the catalog):** Entropía aproximada de una clave sin guardarla ni repetirla (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  entropia-clave: longitud=16, minusculas=si, mayusculas=si, numeros=si, simbolos=si
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-enmascarar-pii"></a>

#### `enmascarar-pii`

- **Aliases:** enmascarar datos
- **Family:** Security and privacy
- **What it does (Spanish, verbatim from the catalog):** Enmascara correos, teléfonos largos y tarjetas en un texto (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  enmascarar-pii: Escribe a ana@example.com o al 3001234567
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-detectar-pii"></a>

#### `detectar-pii`

- **Aliases:** detectar datos personales
- **Family:** Security and privacy
- **What it does (Spanish, verbatim from the catalog):** Cuenta posibles correos, teléfonos, tarjetas y URLs con credenciales (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  detectar-pii: ana@example.com 3001234567 https://user:pass@example.com
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-permisos-unix"></a>

#### `permisos-unix`

- **Aliases:** permisos chmod
- **Family:** Security and privacy
- **What it does (Spanish, verbatim from the catalog):** Traduce permisos Unix entre octal y simbólico (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  permisos-unix: 754
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-riesgo-url"></a>

#### `riesgo-url`

- **Aliases:** riesgo de enlace
- **Family:** Security and privacy
- **What it does (Spanish, verbatim from the catalog):** Señales locales de riesgo en una URL, sin abrirla (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  riesgo-url: http://192.168.0.1/login?password=x
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

#### Energy and environment

<a id="herramienta-consumo-electrico"></a>

#### `consumo-electrico`

- **Aliases:** consumo eléctrico
- **Family:** Energy and environment
- **What it does (Spanish, verbatim from the catalog):** kWh y costo de un aparato según potencia y uso (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  consumo-electrico: vatios=1200, horas_dia=3, dias=30, precio_kwh=800
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-bateria-respaldo"></a>

#### `bateria-respaldo`

- **Aliases:** batería de respaldo
- **Family:** Energy and environment
- **What it does (Spanish, verbatim from the catalog):** Horas de respaldo de una batería con eficiencia e inversor (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  bateria-respaldo: wh=2000, carga_w=250, eficiencia=0.85
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-panel-solar-estimado"></a>

#### `panel-solar-estimado`

- **Aliases:** estimar panel solar
- **Family:** Energy and environment
- **What it does (Spanish, verbatim from the catalog):** Energía diaria estimada con horas sol y pérdidas declaradas (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  panel-solar-estimado: kwp=2, horas_sol=4.5, perdidas=20%
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-agua-tanque-dias"></a>

#### `agua-tanque-dias`

- **Aliases:** días de agua tanque
- **Family:** Energy and environment
- **What it does (Spanish, verbatim from the catalog):** Días de autonomía de un tanque según consumo diario (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  agua-tanque-dias: tanque_l=1000, personas=4, litros_persona_dia=80
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-huella-km-factor"></a>

#### `huella-km-factor`

- **Aliases:** huella por km
- **Family:** Energy and environment
- **What it does (Spanish, verbatim from the catalog):** Emisiones estimadas usando un factor que el usuario declara (0 tokens, sin red)
- **How to invoke it:** By explicit name or alias "name: data", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  huella-km-factor: km=300, factor_kg_km=0.18
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

### Waves 2–4: families harvested from Python to Go (explicit prefix)

<a id="herramienta-oleada-documentos"></a>

#### `oleada-documentos`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** PDF extraer/unir/dividir/generar, Excel xlsx, Word docx, PowerPoint pptx y parseo OCR en Go nativo. Despacho explícito o herramienta del modelo, 0 tokens.
- **How to invoke it:** By explicit family prefix at the start of the message (see example); the bare word in conversation never hijacks. The sub-capabilities in the description can also be asked for in ordinary words and may run as a model tool with attachments or pasted data. Honest note: this family's direct prefix currently replies with guidance to ask in ordinary words; it does not by itself execute every sub-capability.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  documentos: …
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-oleada-texto"></a>

#### `oleada-texto`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Markdown→HTML, frontmatter, artículo limpio, RSS/Atom, idioma, normalización, TF-IDF, TextRank, entidades, Fernández-Huerta. Despacho explícito o herramienta del modelo, 0 tokens.
- **How to invoke it:** By explicit family prefix at the start of the message (see example); the bare word in conversation never hijacks. The sub-capabilities in the description can also be asked for in ordinary words and may run as a model tool with attachments or pasted data. The direct prefix executes the sub-cases already implemented behind it; the rest is asked for in ordinary words.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  texto: legibilidad: <texto>
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-oleada-citas"></a>

#### `oleada-citas`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** DOI, ISBN, ORCID y BibTeX validados y normalizados. Despacho explícito o herramienta del modelo, 0 tokens.
- **How to invoke it:** By explicit family prefix at the start of the message (see example); the bare word in conversation never hijacks. The sub-capabilities in the description can also be asked for in ordinary words and may run as a model tool with attachments or pasted data. The direct prefix executes the sub-cases already implemented behind it; the rest is asked for in ordinary words.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  citas: doi 10.5281/zenodo.1234567
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-oleada-red"></a>

#### `oleada-red`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** HTTP con reintentos, sitemaps, robots, DNS, ping TCP, velocidad, IP/subredes, RDAP, REST, GraphQL, WebSockets, MQTT. Despacho explícito o herramienta del modelo, 0 tokens.
- **How to invoke it:** By explicit family prefix at the start of the message (see example); the bare word in conversation never hijacks. The sub-capabilities in the description can also be asked for in ordinary words and may run as a model tool with attachments or pasted data. The direct prefix executes the sub-cases already implemented behind it; the rest is asked for in ordinary words.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  red: subred 192.168.1.0/24
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-oleada-formatos"></a>

#### `oleada-formatos`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** JSON Schema, YAML seguro, TOML, INI, XML/XPath, CSV colombiano, protobuf, MessagePack, plantillas, i18n PO, monitoreo. Despacho explícito o herramienta del modelo, 0 tokens.
- **How to invoke it:** By explicit family prefix at the start of the message (see example); the bare word in conversation never hijacks. The sub-capabilities in the description can also be asked for in ordinary words and may run as a model tool with attachments or pasted data. The direct prefix executes the sub-cases already implemented behind it; the rest is asked for in ordinary words.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  formatos: numero 1.234.567,89
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-oleada-campo"></a>

#### `oleada-campo`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Unidades, finanzas VPN/TIR, festivos Colombia, recurrencias, grados-día, ET0 Penman-Monteith, balance hídrico, NPK, enmiendas, riego, suelo, agua, fenología BBCH. Despacho explícito o herramienta del modelo, 0 tokens.
- **How to invoke it:** By explicit family prefix at the start of the message (see example); the bare word in conversation never hijacks. The sub-capabilities in the description can also be asked for in ordinary words and may run as a model tool with attachments or pasted data. The direct prefix executes the sub-cases already implemented behind it; the rest is asked for in ordinary words.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  campo: festivos 2026
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-oleada-media"></a>

#### `oleada-media`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Imágenes, EXIF, WAV, QR, códigos de barras, cripto/TOTP, compresión anti zip-slip, MIME, ICS, vCard, formato es-CO. Despacho explícito o herramienta del modelo, 0 tokens.
- **How to invoke it:** By explicit family prefix at the start of the message (see example); the bare word in conversation never hijacks. The sub-capabilities in the description can also be asked for in ordinary words and may run as a model tool with attachments or pasted data. Honest note: this family's direct prefix currently replies with guidance to ask in ordinary words; it does not by itself execute every sub-capability.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  media: …
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-oleada-ml"></a>

#### `oleada-ml`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** k-medias, kNN, CART, bosque, logística, Naive Bayes, PCA/SVD, escalado, validación cruzada, métricas, imputación, DBSCAN. Despacho explícito o herramienta del modelo, 0 tokens.
- **How to invoke it:** By explicit family prefix at the start of the message (see example); the bare word in conversation never hijacks. The sub-capabilities in the description can also be asked for in ordinary words and may run as a model tool with attachments or pasted data. Honest note: this family's direct prefix currently replies with guidance to ask in ordinary words; it does not by itself execute every sub-capability.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  ml: …
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-oleada-optimizacion"></a>

#### `oleada-optimizacion`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Holt-Winters, anomalías, simplex, húngaro, TSP 2-opt, Monte Carlo, Dijkstra/A*, PageRank, Kruskal, mochila. Despacho explícito o herramienta del modelo, 0 tokens.
- **How to invoke it:** By explicit family prefix at the start of the message (see example); the bare word in conversation never hijacks. The sub-capabilities in the description can also be asked for in ordinary words and may run as a model tool with attachments or pasted data. Honest note: this family's direct prefix currently replies with guidance to ask in ordinary words; it does not by itself execute every sub-capability.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  optimizacion: …
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

<a id="herramienta-oleada-nuevas"></a>

#### `oleada-nuevas`

- **Aliases:** none declared; ask for it by name
- **What it does (Spanish, verbatim from the catalog):** Cosecha cereza→excelso, ventana de labores, diario de campo, roya/broca con Wilson, muestreo, linderos, lluvias, costos cafeteros, poscosecha, almácigo, FEFO, manuscrito, ficha Zenodo. Despacho explícito o herramienta del modelo, 0 tokens.
- **How to invoke it:** By explicit family prefix at the start of the message (see example); the bare word in conversation never hijacks. The sub-capabilities in the description can also be asked for in ordinary words and may run as a model tool with attachments or pasted data. Honest note: this family's direct prefix currently replies with guidance to ask in ordinary words; it does not by itself execute every sub-capability.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  nuevas: …
  ```

- **Inputs (declared slots, Spanish verbatim):** `entrada` (texto, required): entrada completa de la herramienta según su ejemplo
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent (conservative defaults: no explicit slot/risk card)

### Business, paper analytical trading and data science

<a id="herramienta-chase-negocios"></a>

#### `chase-negocios`

- **Aliases:** valor ganado, ruta crítica, kpi, pareto, rfm, punto de equilibrio, salud del proyecto
- **What it does (Spanish, verbatim from the catalog):** Chase Negocios local y libre, 0 tokens: ruta crítica CPM con holguras, PERT, valor ganado (CPI/SPI/EAC/VAC), salud de proyecto con reglas visibles, KPIs con fórmula segura y semáforo, Pareto/ABC, RFM desde CSV pegado, punto de equilibrio y margen. Sin inventar datos: división por cero o variable ausente = sin_dato declarado.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  valor ganado: bac=100 pv=50 ev=40 ac=50
  ```

  ```
  ruta crítica: permiso:3; obra:5>permiso; apertura:1>obra
  ```

  ```
  kpi margen_bruto_pct ingreso=1000 costo=700
  ```

  ```
  pareto: cafe=80 panela=15 cacao=5
  ```

- **Inputs (declared slots, Spanish verbatim):** `datos` (lista, required): cifras del cálculo de negocio
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** dato ausente o división por cero = sin_dato declarado, nunca inventado
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

<a id="herramienta-chase-trading-analitico-paper"></a>

#### `chase-trading-analitico-paper`

- **Aliases:** correlación, franja de trading, calendario económico, línea base ar
- **What it does (Spanish, verbatim from the catalog):** Trading analítico paper, 0 tokens: correlación Pearson/Spearman, franjas operar/precaución/no operar desde el calendario que el usuario carga (sin scraping ni eventos inventados) y línea base AR(p) honesta con intervalo y error walk-forward (no es ARIMA completo). Solo análisis/paper/registro: cero dinero real, cero promesas de ganancia.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  correlación: 1 2 3 4 5 | 2 4 6 8 10
  ```

  ```
  franja de trading XAUUSD
  ```

  ```
  línea base ar: 100 101 102 … (21+ precios)
  ```

- **Inputs (declared slots, Spanish verbatim):** `serie` (lista, required): precios o datos que carga el usuario
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** solo análisis/paper: cero dinero real, cero promesas; sin scraping ni eventos inventados
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent

<a id="herramienta-ciencia-datos"></a>

#### `ciencia-datos`

- **Aliases:** ciencia de datos, estadistica inferencial, prueba t, anova, chi-cuadrado, serie de tiempo, mapa idw, diagrama de caja
- **What it does (Spanish, verbatim from the catalog):** Ciencia de datos local, 0 tokens: prueba t (Welch/Student/pareada), ANOVA, chi-cuadrado, intervalos de confianza y regresión múltiple con p; series de tiempo con remuestreo, estacionalidad y pronóstico con intervalo; lote geo (área/perímetro/centroide) y mapa IDW de suelos; caja de Tukey y barras agrupadas/PNG. Despacho explícito «ciencia-datos: …» o herramientas del modelo analizar_tabla/prueba_estadistica/serie_tiempo/geo_finca/graficar_datos con adjuntos.
- **How to invoke it:** In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention ("what do you think about…") does not hijack it and goes to the model.
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  ciencia-datos: prueba t: A: 10 12 11 13; B: 14 15 13 16
  ```

  ```
  ciencia-datos: anova: A: 10 12 11; B: 14 15 13; C: 9 10 11
  ```

  ```
  ciencia-datos: chi-cuadrado: 10 20; 30 40
  ```

  ```
  ciencia-datos: serie: 2026-01-01=10 2026-02-01=12 2026-03-01=11 pronostica 2 mensual
  ```

- **Inputs (declared slots, Spanish verbatim):** `datos` (lista, required): grupos o pares fecha=valor completos tras «ciencia-datos:»; `prueba` (texto, optional): t, anova, chi-cuadrado, regresión, serie, caja o lote
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** solo reclama el prefijo explícito con datos completos; charla sobre estadística es conversación; listas y archivos acotados en el cableado; resumen nunca volcado
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk low · idempotent

### Dispatcher for the 120-tool master catalog

<a id="herramienta-catalogo-maestro-120"></a>

#### `catalogo-maestro-120`

- **Aliases:** catalogo-120, herramientas 120
- **What it does (Spanish, verbatim from the catalog):** 120 herramientas deterministas en Go en 12 familias (contexto, decisión, búsqueda local, código, datos, documentos, tiempo, finanzas, salud referencia, viajes, aprendizaje, seguridad), despacho por nombre explícito «nombre: datos», 0 tokens. Escribe «catalogo-120» para la lista completa.
- **How to invoke it:** Type «catalogo-120» for the complete live list; each master tool is invoked by its explicit name "name: data" (see the master catalog section below).
- **Ask for it like this (live examples from the catalog, in Spanish as the router claims them):**

  ```
  catalogo-120
  ```

  ```
  matriz-decision-ponderada: pesos=0.6,0.4 | A:9,6 | B:7,10
  ```

- **Inputs (declared slots, Spanish verbatim):** `nombre` (texto, required): nombre explícito de la herramienta; `datos` (texto, required): datos tras «nombre:»
- **Output:** a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog.
- **Declared preconditions (Spanish verbatim):** despacho solo por nombre explícito; sin nombre no secuestra
- **Limits:** 0 tokens · no network (offline) · input ≤8,000 runes · risk medium · not declared idempotent

## Cards: 120-tool master catalog

### 1. Context, Memory and Token Saving

<a id="maestro-compresor-extractivo"></a>

#### `compresor-extractivo`

- **Family:** 1. Context, Memory and Token Saving · #1
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** compresor extractivo (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  compresor-extractivo: max=80 | El café subió 12 por ciento en Sevilla. La roya bajó. Se decidió fertilizar 200 kilos por hectárea en enero.
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-deduplicador-contexto"></a>

#### `deduplicador-contexto`

- **Family:** 1. Context, Memory and Token Saving · #2
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** deduplicador contexto (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  deduplicador-contexto: uno
  dos
  uno
  tres
  dos
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-chunker-estructurado"></a>

#### `chunker-estructurado`

- **Family:** 1. Context, Memory and Token Saving · #3
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** chunker estructurado (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  chunker-estructurado: max=40 | # Título
  Primera oración larga de prueba. Segunda oración también larga. Tercera oración final.
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-presupuesto-prompt"></a>

#### `presupuesto-prompt`

- **Family:** 1. Context, Memory and Token Saving · #4
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** presupuesto prompt (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  presupuesto-prompt: max=60 | sistema=Reglas cortas | pregunta=¿Cuánto cuesta? | evidencia=Precio 100 y precio 200 con detalle largo
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-detector-redundancia-hilo"></a>

#### `detector-redundancia-hilo`

- **Family:** 1. Context, Memory and Token Saving · #5
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** detector redundancia hilo (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  detector-redundancia-hilo: precio del café hoy || precio del café hoy | clima en Sevilla
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-extractor-hechos-clave"></a>

#### `extractor-hechos-clave`

- **Family:** 1. Context, Memory and Token Saving · #6
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** extractor hechos clave (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  extractor-hechos-clave: Se aprobó el presupuesto de 5000000 el 2026-12-15. Texto sin datos. No se enviará sin firma.
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-mapeador-referencias"></a>

#### `mapeador-referencias`

- **Family:** 1. Context, Memory and Token Saving · #7
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** mapeador referencias (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  mapeador-referencias: punto 2 || alfa | beta | gamma
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-puntuador-relevancia-bm25"></a>

#### `puntuador-relevancia-bm25`

- **Family:** 1. Context, Memory and Token Saving · #8
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** puntuador relevancia bm25 (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  puntuador-relevancia-bm25: fertilización café || la fertilización del café con humato | el clima y la lluvia | café café café
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-empaquetador-evidencia"></a>

#### `empaquetador-evidencia`

- **Family:** 1. Context, Memory and Token Saving · #9
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** empaquetador evidencia (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  empaquetador-evidencia: Fuente uno verificada | Fuente dos verificada
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-auditor-gasto-sesion"></a>

#### `auditor-gasto-sesion`

- **Family:** 1. Context, Memory and Token Saving · #10
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** auditor gasto sesion (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  auditor-gasto-sesion: locales=18, llm=2, tokens=750
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

### 2. Logical Reasoning, Rules and Decision

<a id="maestro-evaluador-reglas"></a>

#### `evaluador-reglas`

- **Family:** 2. Logical Reasoning, Rules and Decision · #11
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** evaluador reglas (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  evaluador-reglas: edad>=18 && saldo>100 | edad=25, saldo=300
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-matriz-decision-ponderada"></a>

#### `matriz-decision-ponderada`

- **Family:** 2. Logical Reasoning, Rules and Decision · #12
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** matriz decision ponderada (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  matriz-decision-ponderada: pesos=0.6,0.4 | A:9,6 | B:7,10
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-arbol-clasificacion-reglas"></a>

#### `arbol-clasificacion-reglas`

- **Family:** 2. Logical Reasoning, Rules and Decision · #13
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** arbol clasificacion reglas (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  arbol-clasificacion-reglas: score>=80->Alto; score>=50->Medio; default->Bajo | score=65
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-verificador-consistencia-datos"></a>

#### `verificador-consistencia-datos`

- **Family:** 2. Logical Reasoning, Rules and Decision · #14
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** verificador consistencia datos (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  verificador-consistencia-datos: subtotal=100, impuesto=19, total=119
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-probabilidad-riesgo"></a>

#### `calculadora-probabilidad-riesgo`

- **Family:** 2. Logical Reasoning, Rules and Decision · #15
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora probabilidad riesgo (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-probabilidad-riesgo: p=0.2, impacto=50000, n=5
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-simulador-escenarios-parametrico"></a>

#### `simulador-escenarios-parametrico`

- **Family:** 2. Logical Reasoning, Rules and Decision · #16
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** simulador escenarios parametrico (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  simulador-escenarios-parametrico: base=1000, pesimista=-15%, optimista=25%
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-resolutor-restricciones-lineales"></a>

#### `resolutor-restricciones-lineales`

- **Family:** 2. Logical Reasoning, Rules and Decision · #17
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** resolutor restricciones lineales (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  resolutor-restricciones-lineales: total=1000 | A:300..500 | B:400..700
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-detector-anomalias-reglas"></a>

#### `detector-anomalias-reglas`

- **Family:** 2. Logical Reasoning, Rules and Decision · #18
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** detector anomalias reglas (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  detector-anomalias-reglas: 10, 11, 10, 95, 11
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-generador-checklist-reglas"></a>

#### `generador-checklist-reglas`

- **Family:** 2. Logical Reasoning, Rules and Decision · #19
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** generador checklist reglas (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  generador-checklist-reglas: revisar datos; firmar; enviar
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-bayes-discreta"></a>

#### `calculadora-bayes-discreta`

- **Family:** 2. Logical Reasoning, Rules and Decision · #20
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora bayes discreta (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-bayes-discreta: prior=0.1, sensibilidad=0.9, especificidad=0.95
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

### 3. Local Search, Indexing and Retrieval

<a id="maestro-buscador-exacto-literal"></a>

#### `buscador-exacto-literal`

- **Family:** 3. Local Search, Indexing and Retrieval · #21
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** buscador exacto literal (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  buscador-exacto-literal: café || línea sin nada
  el café de Sevilla
  otra línea
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-buscador-fuzzy-edicion"></a>

#### `buscador-fuzzy-edicion`

- **Family:** 3. Local Search, Indexing and Retrieval · #22
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** buscador fuzzy edicion (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  buscador-fuzzy-edicion: cafe || café | casa | cafeto | perro
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-indice-invertido-local"></a>

#### `indice-invertido-local`

- **Family:** 3. Local Search, Indexing and Retrieval · #23
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** indice invertido local (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  indice-invertido-local: el café crece | la roya ataca el café
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-extractor-secciones-markdown"></a>

#### `extractor-secciones-markdown`

- **Family:** 3. Local Search, Indexing and Retrieval · #24
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** extractor secciones markdown (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  extractor-secciones-markdown: # Intro
  Texto
  ## Método
  Más texto
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-extractor-bloques-codigo"></a>

#### `extractor-bloques-codigo`

- **Family:** 3. Local Search, Indexing and Retrieval · #25
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** extractor bloques codigo (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ````
  extractor-bloques-codigo: ```go
  func main(){}
  ```
  texto
  ```python
  print(1)
  ```
  ````

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-buscador-logs-estructurado"></a>

#### `buscador-logs-estructurado`

- **Family:** 3. Local Search, Indexing and Retrieval · #26
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** buscador logs estructurado (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  buscador-logs-estructurado: nivel=ERROR | 2026-12-15 INFO ok
  2026-12-15 ERROR fallo
  2026-12-15 WARN aviso
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-correlacionador-eventos"></a>

#### `correlacionador-eventos`

- **Family:** 3. Local Search, Indexing and Retrieval · #27
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** correlacionador eventos (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  correlacionador-eventos: 09:01 login
  09:01 pago
  09:02 login
  10:00 pago
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-comparador-indices-documentales"></a>

#### `comparador-indices-documentales`

- **Family:** 3. Local Search, Indexing and Retrieval · #28
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** comparador indices documentales (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  comparador-indices-documentales: café, roya, suelo || café, clima, suelo
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-buscador-similitud-coseno-local"></a>

#### `buscador-similitud-coseno-local`

- **Family:** 3. Local Search, Indexing and Retrieval · #29
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** buscador similitud coseno local (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  buscador-similitud-coseno-local: fertilización café || fertilización del café | lluvia y clima
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-extractor-tablas-markdown"></a>

#### `extractor-tablas-markdown`

- **Family:** 3. Local Search, Indexing and Retrieval · #30
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** extractor tablas markdown (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  extractor-tablas-markdown: | Nombre | Valor |
  |---|---|
  | café | 10 |
  | roya | 3 |
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

### 4. Code, Configuration, Repositories and DevOps

<a id="maestro-analizador-go-ast-ligero"></a>

#### `analizador-go-ast-ligero`

- **Family:** 4. Code, Configuration, Repositories and DevOps · #31
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** analizador go ast ligero (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  analizador-go-ast-ligero: package main
  import "fmt"
  type T struct{}
  func main(){ fmt.Println(1) }
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-detector-secretos-locales"></a>

#### `detector-secretos-locales`

- **Family:** 4. Code, Configuration, Repositories and DevOps · #32
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** detector secretos locales (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  detector-secretos-locales: clave = "sk-1234567890abcdef1234567890" 
  normal = 1
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-analizador-env-config"></a>

#### `analizador-env-config`

- **Family:** 4. Code, Configuration, Repositories and DevOps · #33
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** analizador env config (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  analizador-env-config: API_KEY=secreto
  VACIA=
  API_KEY=otro
  MODO=prod
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-lector-git-estado-local"></a>

#### `lector-git-estado-local`

- **Family:** 4. Code, Configuration, Repositories and DevOps · #34
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** lector git estado local (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  lector-git-estado-local:  M archivo.go
  ?? nuevo.txt
  A  listo.go
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-contador-complejidad-archivo"></a>

#### `contador-complejidad-archivo`

- **Family:** 4. Code, Configuration, Repositories and DevOps · #35
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** contador complejidad archivo (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  contador-complejidad-archivo: func a(){
   if x { return }
   for i:=0;i<3;i++ {}
  }
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-verificador-enlaces-locales"></a>

#### `verificador-enlaces-locales`

- **Family:** 4. Code, Configuration, Repositories and DevOps · #36
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** verificador enlaces locales (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  verificador-enlaces-locales: [local](docs/guia.md) y [web](https://example.com) y [mal](../fuera.md)
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-formateador-tablas-markdown"></a>

#### `formateador-tablas-markdown`

- **Family:** 4. Code, Configuration, Repositories and DevOps · #37
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** formateador tablas markdown (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  formateador-tablas-markdown: | Nombre | Valor |
  | café | 10 |
  | roya | 300 |
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-extractor-endpoints-rutas"></a>

#### `extractor-endpoints-rutas`

- **Family:** 4. Code, Configuration, Repositories and DevOps · #38
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** extractor endpoints rutas (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  extractor-endpoints-rutas: GET /api/cafe
  router.POST("/api/pago", handler)
  app.get('/salud')
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-comparador-esquemas-json"></a>

#### `comparador-esquemas-json`

- **Family:** 4. Code, Configuration, Repositories and DevOps · #39
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** comparador esquemas json (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  comparador-esquemas-json: {"a":1,"b":"x"} || {"a":2,"c":true}
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-generador-changelog-convencional"></a>

#### `generador-changelog-convencional`

- **Family:** 4. Code, Configuration, Repositories and DevOps · #40
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** generador changelog convencional (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  generador-changelog-convencional: feat: nueva herramienta
  fix: corrige cálculo
  docs: actualiza guía
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

### 5. Data, Charts, Series and Quantitative Analysis

<a id="maestro-suavizador-series"></a>

#### `suavizador-series`

- **Family:** 5. Data, Charts, Series and Quantitative Analysis · #41
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** suavizador series (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  suavizador-series: ventana=3 | 10, 12, 14, 16, 18
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-detector-cambios-tendencia"></a>

#### `detector-cambios-tendencia`

- **Family:** 5. Data, Charts, Series and Quantitative Analysis · #42
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** detector cambios tendencia (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  detector-cambios-tendencia: 10, 12, 14, 20, 26, 32
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-correlacion-regresion"></a>

#### `calculadora-correlacion-regresion`

- **Family:** 5. Data, Charts, Series and Quantitative Analysis · #43
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora correlacion regresion (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-correlacion-regresion: x=1200,1400,1600 | y=18,22,27 | predecir=1700
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-normalizador-escalas"></a>

#### `normalizador-escalas`

- **Family:** 5. Data, Charts, Series and Quantitative Analysis · #44
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** normalizador escalas (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  normalizador-escalas: 10, 20, 30, 40
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-pivotador-rapido-csv"></a>

#### `pivotador-rapido-csv`

- **Family:** 5. Data, Charts, Series and Quantitative Analysis · #45
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** pivotador rapido csv (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  pivotador-rapido-csv: finca,valor
  A,10
  B,5
  A,7
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-detector-duplicados-aproximados"></a>

#### `detector-duplicados-aproximados`

- **Family:** 5. Data, Charts, Series and Quantitative Analysis · #46
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** detector duplicados aproximados (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  detector-duplicados-aproximados: Informe café 2026
  informe cafe 2026
  otro tema
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-generador-histograma-ascii"></a>

#### `generador-histograma-ascii`

- **Family:** 5. Data, Charts, Series and Quantitative Analysis · #47
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** generador histograma ascii (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  generador-histograma-ascii: bins=4 | 1,2,2,3,4,5,6,9
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-intervalos-confianza"></a>

#### `calculadora-intervalos-confianza`

- **Family:** 5. Data, Charts, Series and Quantitative Analysis · #48
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora intervalos confianza (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-intervalos-confianza: 10, 12, 14, 16, 18
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-conversor-coordenadas-geo"></a>

#### `conversor-coordenadas-geo`

- **Family:** 5. Data, Charts, Series and Quantitative Analysis · #49
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** conversor coordenadas geo (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  conversor-coordenadas-geo: 4.2699, -75.9
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-interpolacion-lineal"></a>

#### `calculadora-interpolacion-lineal`

- **Family:** 5. Data, Charts, Series and Quantitative Analysis · #50
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora interpolacion lineal (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-interpolacion-lineal: x0=0, y0=10, x1=10, y1=30, x=4
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

### 6. Documents, Technical Writing and Citation

<a id="maestro-contador-terminos-frecuentes"></a>

#### `contador-terminos-frecuentes`

- **Family:** 6. Documents, Technical Writing and Citation · #51
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** contador terminos frecuentes (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  contador-terminos-frecuentes: café café roya café suelo roya
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-detector-frases-largas-pasivas"></a>

#### `detector-frases-largas-pasivas`

- **Family:** 6. Documents, Technical Writing and Citation · #52
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** detector frases largas pasivas (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  detector-frases-largas-pasivas: Esta es una frase muy larga que sigue y sigue con muchas palabras para superar el límite recomendado de lectura clara en documentos técnicos de la finca. El informe fue revisado.
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-generador-indice-automatico"></a>

#### `generador-indice-automatico`

- **Family:** 6. Documents, Technical Writing and Citation · #53
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** generador indice automatico (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  generador-indice-automatico: # Introducción
  Texto
  ## Método
  ## Resultados
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-verificador-citas-referencias"></a>

#### `verificador-citas-referencias`

- **Family:** 6. Documents, Technical Writing and Citation · #54
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** verificador citas referencias (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  verificador-citas-referencias: Según Pérez (2020) y [2] el café responde.
  Referencias:
  Pérez (2020) Café.
  [1] Otro estudio.
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-formateador-bibliografia"></a>

#### `formateador-bibliografia`

- **Family:** 6. Documents, Technical Writing and Citation · #55
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** formateador bibliografia (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  formateador-bibliografia: Tabares Franco|2026|Ácidos húmicos en Colombia|Zenodo
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-limpiador-markdown-pegado"></a>

#### `limpiador-markdown-pegado`

- **Family:** 6. Documents, Technical Writing and Citation · #56
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** limpiador markdown pegado (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  limpiador-markdown-pegado: <p>Hola</p> [enlace](https://example.com/?utm_source=x&id=1)
  
  
  
  Texto
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-comparador-borradores-metricas"></a>

#### `comparador-borradores-metricas`

- **Family:** 6. Documents, Technical Writing and Citation · #57
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** comparador borradores metricas (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  comparador-borradores-metricas: El café crece bien en Sevilla con buen suelo. || El café crece en Sevilla. La roya preocupa.
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-extractor-glosario-terminos"></a>

#### `extractor-glosario-terminos`

- **Family:** 6. Documents, Technical Writing and Citation · #58
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** extractor glosario terminos (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  extractor-glosario-terminos: humato: sustancia orgánica
  roya: enfermedad foliar
  café: cultivo
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-generador-resumen-ejecutivo-estructurado"></a>

#### `generador-resumen-ejecutivo-estructurado`

- **Family:** 6. Documents, Technical Writing and Citation · #59
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** generador resumen ejecutivo estructurado (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  generador-resumen-ejecutivo-estructurado: Se decidió fertilizar en enero con 200 kilos. El presupuesto es 5000000. La roya bajó 12 por ciento.
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-contador-silabas-fonetica"></a>

#### `contador-silabas-fonetica`

- **Family:** 6. Documents, Technical Writing and Citation · #60
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** contador silabas fonetica (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  contador-silabas-fonetica: café fertilización Sevilla
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

### 7. Time, Agenda, Tasks and Operating Windows

<a id="maestro-planificador-bloques-tiempo"></a>

#### `planificador-bloques-tiempo`

- **Family:** 7. Time, Agenda, Tasks and Operating Windows · #61
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** planificador bloques tiempo (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  planificador-bloques-tiempo: inicio=08:00 | revisar:60 | llamada:30 | informe:90
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-detector-conflictos-agenda"></a>

#### `detector-conflictos-agenda`

- **Family:** 7. Time, Agenda, Tasks and Operating Windows · #62
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** detector conflictos agenda (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  detector-conflictos-agenda: reunión 09:00-10:00 | visita 09:30-11:00 | almuerzo 12:00-13:00
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-cuenta-regresiva"></a>

#### `calculadora-cuenta-regresiva`

- **Family:** 7. Time, Agenda, Tasks and Operating Windows · #63
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora cuenta regresiva (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-cuenta-regresiva: desde=2026-12-15, hasta=2026-12-25
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-programador-recurrencias"></a>

#### `programador-recurrencias`

- **Family:** 7. Time, Agenda, Tasks and Operating Windows · #64
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** programador recurrencias (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  programador-recurrencias: inicio=2026-12-15, cada=7, veces=4
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-rastreador-rachas-habitos"></a>

#### `rastreador-rachas-habitos`

- **Family:** 7. Time, Agenda, Tasks and Operating Windows · #65
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** rastreador rachas habitos (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  rastreador-rachas-habitos: 1,1,0,1,1,1,0,1
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-horas-efectivas"></a>

#### `calculadora-horas-efectivas`

- **Family:** 7. Time, Agenda, Tasks and Operating Windows · #66
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora horas efectivas (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-horas-efectivas: inicio=08:00, fin=17:00, pausa=60
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-convertidor-cron-legible"></a>

#### `convertidor-cron-legible`

- **Family:** 7. Time, Agenda, Tasks and Operating Windows · #67
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** convertidor cron legible (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  convertidor-cron-legible: 0 7 * * 1-5
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-ventanas-sla"></a>

#### `calculadora-ventanas-sla`

- **Family:** 7. Time, Agenda, Tasks and Operating Windows · #68
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora ventanas sla (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-ventanas-sla: inicio=2026-12-15 08:00, horas=24, ahora=2026-12-15 20:00
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-edad-exacta"></a>

#### `calculadora-edad-exacta`

- **Family:** 7. Time, Agenda, Tasks and Operating Windows · #69
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora edad exacta (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-edad-exacta: nacimiento=1990-05-10, hasta=2026-12-15
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-conversor-unidades-tiempo"></a>

#### `conversor-unidades-tiempo`

- **Family:** 7. Time, Agenda, Tasks and Operating Windows · #70
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** conversor unidades tiempo (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  conversor-unidades-tiempo: valor=2, desde=horas, hasta=minutos
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

### 8. Personal Finance, Budgets and Taxes

<a id="maestro-calculadora-cuota-prestamo"></a>

#### `calculadora-cuota-prestamo`

- **Family:** 8. Personal Finance, Budgets and Taxes · #71
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora cuota prestamo (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-cuota-prestamo: monto=18000000, tasa=1.4%, meses=36
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-simulador-ahorro-meta"></a>

#### `simulador-ahorro-meta`

- **Family:** 8. Personal Finance, Budgets and Taxes · #72
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** simulador ahorro meta (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  simulador-ahorro-meta: meta=10000000, inicial=1000000, aporte=500000, tasa=0.5%
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-impuestos-iva-retencion"></a>

#### `calculadora-impuestos-iva-retencion`

- **Family:** 8. Personal Finance, Budgets and Taxes · #73
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora impuestos iva retencion (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-impuestos-iva-retencion: base=100000, iva=19%, retencion=2.5%
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-divisor-cuentas-gastos"></a>

#### `divisor-cuentas-gastos`

- **Family:** 8. Personal Finance, Budgets and Taxes · #74
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** divisor cuentas gastos (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  divisor-cuentas-gastos: total=90000, personas=3
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-conversor-moneda-tasa-fija"></a>

#### `conversor-moneda-tasa-fija`

- **Family:** 8. Personal Finance, Budgets and Taxes · #75
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** conversor moneda tasa fija (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  conversor-moneda-tasa-fija: monto=100, tasa=4000
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-depreciacion-activos"></a>

#### `calculadora-depreciacion-activos`

- **Family:** 8. Personal Finance, Budgets and Taxes · #76
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora depreciacion activos (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-depreciacion-activos: costo=10000000, residual=1000000, vida=5, anos=2
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-punto-equilibrio-negocio"></a>

#### `calculadora-punto-equilibrio-negocio`

- **Family:** 8. Personal Finance, Budgets and Taxes · #77
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora punto equilibrio negocio (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-punto-equilibrio-negocio: fijos=5000000, precio=20000, variable=12000
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-inflacion-poder-adquisitivo"></a>

#### `calculadora-inflacion-poder-adquisitivo`

- **Family:** 8. Personal Finance, Budgets and Taxes · #78
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora inflacion poder adquisitivo (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-inflacion-poder-adquisitivo: monto=1000000, anos=5, inflacion=6%
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-descuentos-encadenados"></a>

#### `calculadora-descuentos-encadenados`

- **Family:** 8. Personal Finance, Budgets and Taxes · #79
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora descuentos encadenados (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-descuentos-encadenados: precio=100000, descuentos=10%,20%
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-rentabilidad-inversion"></a>

#### `calculadora-rentabilidad-inversion`

- **Family:** 8. Personal Finance, Budgets and Taxes · #80
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora rentabilidad inversion (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-rentabilidad-inversion: inicial=1000000, final=1500000, anos=3
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

### 9. Health, Wellbeing and Physical Activity (Not Medical)

<a id="maestro-calculadora-ritmo-entrenamiento"></a>

#### `calculadora-ritmo-entrenamiento`

- **Family:** 9. Health, Wellbeing and Physical Activity (Not Medical) · #81
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora ritmo entrenamiento (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-ritmo-entrenamiento: distancia=10, tiempo=50
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-volumen-carga-entrenamiento"></a>

#### `calculadora-volumen-carga-entrenamiento`

- **Family:** 9. Health, Wellbeing and Physical Activity (Not Medical) · #82
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora volumen carga entrenamiento (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-volumen-carga-entrenamiento: series=4, repeticiones=10, peso=60
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-hidratacion-base"></a>

#### `calculadora-hidratacion-base`

- **Family:** 9. Health, Wellbeing and Physical Activity (Not Medical) · #83
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora hidratacion base (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-hidratacion-base: peso=70, actividad=60
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-macros-porcion"></a>

#### `calculadora-macros-porcion`

- **Family:** 9. Health, Wellbeing and Physical Activity (Not Medical) · #84
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora macros porcion (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-macros-porcion: calorias=2000, proteina=30%, carbohidratos=40%, grasa=30%
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-zonas-frecuencia-base"></a>

#### `calculadora-zonas-frecuencia-base`

- **Family:** 9. Health, Wellbeing and Physical Activity (Not Medical) · #85
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora zonas frecuencia base (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-zonas-frecuencia-base: edad=40
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-sueno-ciclos"></a>

#### `calculadora-sueno-ciclos`

- **Family:** 9. Health, Wellbeing and Physical Activity (Not Medical) · #86
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora sueno ciclos (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-sueno-ciclos: despertar=06:00
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-indice-masa-referencia"></a>

#### `calculadora-indice-masa-referencia`

- **Family:** 9. Health, Wellbeing and Physical Activity (Not Medical) · #87
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora indice masa referencia (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-indice-masa-referencia: peso=70, altura=1.75
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-gasto-energetico-formula"></a>

#### `calculadora-gasto-energetico-formula`

- **Family:** 9. Health, Wellbeing and Physical Activity (Not Medical) · #88
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora gasto energetico formula (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-gasto-energetico-formula: peso=70, altura=175, edad=40, sexo=hombre, actividad=1.55
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-porcentaje-grasa-referencia"></a>

#### `calculadora-porcentaje-grasa-referencia`

- **Family:** 9. Health, Wellbeing and Physical Activity (Not Medical) · #89
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora porcentaje grasa referencia (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-porcentaje-grasa-referencia: cintura=85, cuello=38, altura=175, sexo=hombre
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-calorias-actividad-met"></a>

#### `calculadora-calorias-actividad-met`

- **Family:** 9. Health, Wellbeing and Physical Activity (Not Medical) · #90
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora calorias actividad met (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-calorias-actividad-met: met=8, peso=70, minutos=30
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

### 10. Travel, Logistics, Routes and Mobility

<a id="maestro-calculadora-tiempo-viaje-eta"></a>

#### `calculadora-tiempo-viaje-eta`

- **Family:** 10. Travel, Logistics, Routes and Mobility · #91
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora tiempo viaje eta (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-tiempo-viaje-eta: distancia=120, velocidad=60, salida=08:00
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-consumo-combustible"></a>

#### `calculadora-consumo-combustible`

- **Family:** 10. Travel, Logistics, Routes and Mobility · #92
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora consumo combustible (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-consumo-combustible: distancia=300, consumo=8, precio=16000
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-planificador-itinerario-dias"></a>

#### `planificador-itinerario-dias`

- **Family:** 10. Travel, Logistics, Routes and Mobility · #93
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** planificador itinerario dias (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  planificador-itinerario-dias: dias=3 | museo | finca | río | mercado
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-peso-equipaje"></a>

#### `calculadora-peso-equipaje`

- **Family:** 10. Travel, Logistics, Routes and Mobility · #94
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora peso equipaje (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-peso-equipaje: limite=23 | ropa:10 | libros:5 | equipo:9
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-conversor-tallas-medidas-viaje"></a>

#### `conversor-tallas-medidas-viaje`

- **Family:** 10. Travel, Logistics, Routes and Mobility · #95
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** conversor tallas medidas viaje (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  conversor-tallas-medidas-viaje: valor=180, desde=cm, hasta=pulgadas
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-presupuesto-viaje"></a>

#### `calculadora-presupuesto-viaje`

- **Family:** 10. Travel, Logistics, Routes and Mobility · #96
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora presupuesto viaje (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-presupuesto-viaje: dias=3, personas=2, transporte=300000, hospedaje=200000, comida=100000, actividades=50000
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-generador-lista-equipaje"></a>

#### `generador-lista-equipaje`

- **Family:** 10. Travel, Logistics, Routes and Mobility · #97
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** generador lista equipaje (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  generador-lista-equipaje: destino=Sevilla, dias=3, clima=lluvia
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-capacidad-carga-vehiculo"></a>

#### `calculadora-capacidad-carga-vehiculo`

- **Family:** 10. Travel, Logistics, Routes and Mobility · #98
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora capacidad carga vehiculo (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-capacidad-carga-vehiculo: capacidad=1000, pasajeros=4, peso_pasajero=75, carga=400
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-rendimiento-flota"></a>

#### `calculadora-rendimiento-flota`

- **Family:** 10. Travel, Logistics, Routes and Mobility · #99
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora rendimiento flota (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-rendimiento-flota: A:300,24 | B:200,20
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-tarifa-trayecto"></a>

#### `calculadora-tarifa-trayecto`

- **Family:** 10. Travel, Logistics, Routes and Mobility · #100
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora tarifa trayecto (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-tarifa-trayecto: base=5000, km=12, tarifa_km=1500, minutos=20, tarifa_minuto=300
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

### 11. Learning, Study and Active Memory

<a id="maestro-generador-tarjetas-repaso-leitner"></a>

#### `generador-tarjetas-repaso-leitner`

- **Family:** 11. Learning, Study and Active Memory · #101
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** generador tarjetas repaso leitner (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  generador-tarjetas-repaso-leitner: humato=sustancia orgánica | roya=enfermedad foliar
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-retencion-repaso"></a>

#### `calculadora-retencion-repaso`

- **Family:** 11. Learning, Study and Active Memory · #102
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora retencion repaso (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-retencion-repaso: dias=7, estabilidad=10
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-analizador-vocabulario-texto"></a>

#### `analizador-vocabulario-texto`

- **Family:** 11. Learning, Study and Active Memory · #103
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** analizador vocabulario texto (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  analizador-vocabulario-texto: café café roya suelo café clima
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-generador-esquema-estudio"></a>

#### `generador-esquema-estudio`

- **Family:** 11. Learning, Study and Active Memory · #104
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** generador esquema estudio (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  generador-esquema-estudio: tema=fertilización | humato | dosis | medición
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-progreso-objetivos"></a>

#### `calculadora-progreso-objetivos`

- **Family:** 11. Learning, Study and Active Memory · #105
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora progreso objetivos (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-progreso-objetivos: actual=75, meta=100
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-extractor-preguntas-definiciones"></a>

#### `extractor-preguntas-definiciones`

- **Family:** 11. Learning, Study and Active Memory · #106
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** extractor preguntas definiciones (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  extractor-preguntas-definiciones: El humato es una sustancia orgánica. La roya es una enfermedad foliar.
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-comparador-listas-dominio"></a>

#### `comparador-listas-dominio`

- **Family:** 11. Learning, Study and Active Memory · #107
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** comparador listas dominio (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  comparador-listas-dominio: sé: café, roya, suelo || quiero: café, dosis, medición
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-calculadora-ponderacion-calificaciones"></a>

#### `calculadora-ponderacion-calificaciones`

- **Family:** 11. Learning, Study and Active Memory · #108
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** calculadora ponderacion calificaciones (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  calculadora-ponderacion-calificaciones: notas=4,5,3 | pesos=30%,40%,30%
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-organizador-fuentes-estudio"></a>

#### `organizador-fuentes-estudio`

- **Family:** 11. Learning, Study and Active Memory · #109
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** organizador fuentes estudio (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  organizador-fuentes-estudio: https://zenodo.org/records/1
  https://example.com/articulo
  https://zenodo.org/records/1
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-generador-flashcards-tsv"></a>

#### `generador-flashcards-tsv`

- **Family:** 11. Learning, Study and Active Memory · #110
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** generador flashcards tsv (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  generador-flashcards-tsv: humato=sustancia orgánica | roya=enfermedad foliar
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

### 12. Local Security, Permissions, Auditing and Resilience

<a id="maestro-verificador-permisos-ruta"></a>

#### `verificador-permisos-ruta`

- **Family:** 12. Local Security, Permissions, Auditing and Resilience · #111
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** verificador permisos ruta (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  verificador-permisos-ruta: README.md
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-auditor-integridad-hashes"></a>

#### `auditor-integridad-hashes`

- **Family:** 12. Local Security, Permissions, Auditing and Resilience · #112
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** auditor integridad hashes (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  auditor-integridad-hashes: texto=hola | esperado=2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-sanitizador-entradas-texto"></a>

#### `sanitizador-entradas-texto`

- **Family:** 12. Local Security, Permissions, Auditing and Resilience · #113
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** sanitizador entradas texto (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  sanitizador-entradas-texto: <script>alert(1)</script> Hola   mundo
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-verificador-rate-limit-local"></a>

#### `verificador-rate-limit-local`

- **Family:** 12. Local Security, Permissions, Auditing and Resilience · #114
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** verificador rate limit local (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  verificador-rate-limit-local: limite=3, ventana=60, eventos=0,10,20,30
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-registrador-auditoria-jsonl"></a>

#### `registrador-auditoria-jsonl`

- **Family:** 12. Local Security, Permissions, Auditing and Resilience · #115
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** registrador auditoria jsonl (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  registrador-auditoria-jsonl: evento=prueba, fecha=2026-12-15T08:00:00Z, prev=abc
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-verificador-circuit-breaker"></a>

#### `verificador-circuit-breaker`

- **Family:** 12. Local Security, Permissions, Auditing and Resilience · #116
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** verificador circuit breaker (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  verificador-circuit-breaker: fallos=6, umbral=5, exitos=0
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-validador-estructura-respuesta"></a>

#### `validador-estructura-respuesta`

- **Family:** 12. Local Security, Permissions, Auditing and Resilience · #117
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** validador estructura respuesta (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  validador-estructura-respuesta: requeridos=nombre,total | {"nombre":"café","total":10}
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-generador-respaldo-manifiesto"></a>

#### `generador-respaldo-manifiesto`

- **Family:** 12. Local Security, Permissions, Auditing and Resilience · #118
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** generador respaldo manifiesto (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  generador-respaldo-manifiesto: a.txt|100|abc123
  b.txt|200|def456
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-diagnostico-entorno-go"></a>

#### `diagnostico-entorno-go`

- **Family:** 12. Local Security, Permissions, Auditing and Resilience · #119
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** diagnostico entorno go (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  diagnostico-entorno-go: entorno
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

<a id="maestro-auditor-politica-seguridad"></a>

#### `auditor-politica-seguridad`

- **Family:** 12. Local Security, Permissions, Auditing and Resilience · #120
- **Aliases:** none declared; dispatch only by this explicit name
- **What it does:** auditor politica seguridad (determinista, 0 tokens) (mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example).
- **How to invoke it:** Only by explicit name "name: data", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog.
- **Ask for it like this (live example from the catalog, in Spanish as the router claims it):**

  ```
  auditor-politica-seguridad: shell=false, cookies=false, secretos=false, https=true, permisos=allowlist
  ```

- **Inputs:** the data after "name:", in the format the example shows; the master card declares no typed slots, so none are invented here.
- **Output:** a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog.
- **Limits:** 0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message.

