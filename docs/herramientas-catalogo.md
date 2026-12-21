# Catálogo completo de herramientas locales de Chase

[Español](herramientas-catalogo.md) · [English](herramientas-catalogo.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Documento generado desde el catálogo vivo del binario (`internal/tools`: `Catalog()`, `MasterCatalog120()`, `Registry()` y `ToolCounts()`); no se edita a mano. Para regenerarlo tras tocar el catálogo:

```sh
go run scripts/generar-catalogo-herramientas.go
go run scripts/generar-catalogo-herramientas.go -check
```

El diseño de las herramientas locales (librería embebida en Go, router tool-first, citas y seguridad) vive en [herramientas-locales.md](herramientas-locales.md); esta página es el inventario herramienta por herramienta.

## Conteos, desde el catálogo vivo

- **252 herramientas nombradas invocables** en total.
- **133 entradas** en `Catalog()` (una de ellas, `catalogo-maestro-120`, es el despachador del maestro).
- **120 herramientas** en el catálogo maestro `MasterCatalog120()`, despachadas por nombre explícito.
- **0 solapes**: nombres del maestro que ya existen como entrada de `Catalog()` (se cuentan una sola vez en el total: 133 − 1 + 120 − 0 = 252).
- **1 de 133 entradas** declaran red en el registro único; el resto corre offline.

## Cómo se pide una herramienta, en palabras ordinarias

No hay comandos que aprender para lo frecuente: se escribe la petición como se la dirías a una persona («cuánto es (15+5)*3», «convierte 5 km a millas», «días entre 2026-01-01 y 2026-02-01») y el router determinista la resuelve en el binario antes de llamar a cualquier modelo. Las familias de despacho explícito se piden con su nombre y dos puntos («nombre: datos»), tal como muestran sus ejemplos, para que una conversación normal nunca quede secuestrada por un nombre suelto. Listas vivas dentro del chat: «catalogo-120» (maestro), «catalogo ampliado» (ampliación de 60) y «suite avanzada».

## Límites que aplican a todo el catálogo

- **0 tokens**: cada entrada declara `CostTokens = 0` y cada herramienta del maestro `ZeroCost = true`; si el router la resuelve, no se llama a ningún modelo.
- **Sin red salvo declaración**: solo las entradas que el registro único marca con red la usan (ver conteos y la línea de límites de cada ficha); el resto corre offline, sin shell y sin scripts externos.
- **Entrada máxima de 8.000 runas** por mensaje: un mensaje más largo no lo reclama el router local (no se trunca en silencio; sigue su ruta normal hacia el modelo o el paquete de documentos que corresponda).
- **Intención clara o nada**: si faltan datos, la herramienta no inventa; se pide el dato que falta o el mensaje pasa al modelo. Una mención conversacional («qué opinas de…») nunca secuestra una herramienta.
- **Salida**: respuesta de texto en el chat con el resultado o el error declarado en lenguaje llano; el catálogo no declara un esquema de salida tipado por herramienta, así que esta página no inventa uno. Casi todo es determinista; las excepciones declaradas son los generadores aleatorios seguros (`uuid`, `contrasena` y los tokens de `cripto-codec`, con `crypto/rand`).
- **Archivos**: las herramientas que leen archivos solo lo hacen dentro de la raíz autorizada (ruta limpia y enlaces resueltos dentro de la raíz); sin raíz autorizada, deniegan.
- **Riesgo e idempotencia**: salen del registro único. Donde una herramienta no tiene ficha explícita, el registro aplica defaults conservadores (riesgo medio, no idempotente) y esta página lo dice en su ficha en vez de presumirla inocua.

## Índice de entradas del catálogo

### Núcleo: cálculo, texto y campo en lenguaje natural (24)

| Herramienta | Alias | Red |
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

### Universales: estadística, finanzas, formato y diagnóstico (15)

| Herramienta | Alias | Red |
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
| [`red-diagnostico`](#herramienta-red-diagnostico) | — | **sí, declarada** |

### Suite avanzada: Excel, PDF y repositorios (nombre explícito) (14)

| Herramienta | Alias | Red |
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

### Auxiliares locales: preparar y auditar antes de un modelo auxiliar (6)

| Herramienta | Alias | Red |
|---|---|---|
| [`preparador-texto-chunks`](#herramienta-preparador-texto-chunks) | prepara chunks, trocea texto | no |
| [`inspector-media-local`](#herramienta-inspector-media-local) | inspecciona media, ficha media | no |
| [`filtro-candidatos-local`](#herramienta-filtro-candidatos-local) | filtra candidatos, preselecciona candidatos | no |
| [`preparador-guion-voz`](#herramienta-preparador-guion-voz) | prepara guion voz, guion para voz | no |
| [`auditor-transcripcion-local`](#herramienta-auditor-transcripcion-local) | audita transcripcion, revisa transcripción | no |
| [`presupuesto-auxiliares`](#herramienta-presupuesto-auxiliares) | presupuesto auxiliares, costo auxiliares | no |

### Ampliación de 60: vida real en 12 familias (nombre explícito) (60)

| Herramienta | Alias | Red |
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

### Oleadas 2–4: familias cosechadas de Python a Go (prefijo explícito) (10)

| Herramienta | Alias | Red |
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

### Negocios, trading analítico paper y ciencia de datos (3)

| Herramienta | Alias | Red |
|---|---|---|
| [`chase-negocios`](#herramienta-chase-negocios) | valor ganado, ruta crítica, kpi, pareto, rfm, punto de equilibrio, salud del proyecto | no |
| [`chase-trading-analitico-paper`](#herramienta-chase-trading-analitico-paper) | correlación, franja de trading, calendario económico, línea base ar | no |
| [`ciencia-datos`](#herramienta-ciencia-datos) | ciencia de datos, estadistica inferencial, prueba t, anova, chi-cuadrado, serie de tiempo, mapa idw, diagrama de caja | no |

### Despachador del catálogo maestro de 120 (1)

| Herramienta | Alias | Red |
|---|---|---|
| [`catalogo-maestro-120`](#herramienta-catalogo-maestro-120) | catalogo-120, herramientas 120 | no |

## Índice del catálogo maestro de 120

Despacho solo por nombre explícito «nombre: datos». El resumen que declara cada ficha del maestro es mecánico (el nombre con espacios), así que la semántica real de cada herramienta se lee de su nombre y su ejemplo vivo, reproducidos tal cual en su ficha.

### 1. Contexto, Memoria y Ahorro de Tokens (10)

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

### 2. Razonamiento Lógico, Reglas y Decisión (10)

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

### 3. Búsqueda Local, Indexación y Recuperación (10)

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

### 4. Código, Configuración, Repositorios y DevOps (10)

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

### 5. Datos, Gráficos, Series y Análisis Cuantitativo (10)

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

### 6. Documentos, Redacción Técnica y Citación (10)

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

### 7. Tiempo, Agenda, Tareas y Ventanas Operativas (10)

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

### 8. Finanzas Personales, Presupuestos e Impuestos (10)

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

### 9. Salud, Bienestar y Actividad Física (No Médico) (10)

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

### 10. Viajes, Logística, Rutas y Movilidad (10)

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

### 11. Aprendizaje, Estudio y Memoria Activa (10)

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

### 12. Seguridad Local, Permisos, Auditoría y Resiliencia (10)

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

## Fichas: entradas del catálogo

### Núcleo: cálculo, texto y campo en lenguaje natural

<a id="herramienta-calculadora"></a>

#### `calculadora`

- **Alias:** calculator, calcular, cuanto es, cuánto es, how much is
- **Qué hace:** Calculadora segura: + - * / % ^, paréntesis, raíz, sqrt, abs, ln, log10, sen/cos/tan (grados), pi. Sin shell ni eval.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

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

- **Entradas (slots declarados):** `expresion` (numero, requerido): expresión aritmética completa
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** expresión válida sin variables; divisor distinto de cero
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-conversiones"></a>

#### `conversiones`

- **Alias:** convertir, convierte, convert, unidades, units
- **Qué hace:** Conversión de unidades: longitud, masa (incluye arroba = 12,5 kg y carga de café = 125 kg), volumen, temperatura y área (incluye hectárea y fanegada = 6.400 m²).
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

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

- **Entradas (slots declarados):** `cantidad` (numero, requerido): cantidad a convertir; `unidad_origen` (unidad, requerido): unidad de la cantidad; `unidad_destino` (unidad, requerido): unidad pedida
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** ambas unidades de la misma magnitud y conocidas
- **Equivalencias que aplica:** arroba = 12,5 kg; carga de café = 125 kg; fanegada = 6.400 m²; hectárea = 10.000 m²
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-fechas"></a>

#### `fechas`

- **Alias:** dates, dias entre, días entre, days between
- **Qué hace:** Días entre dos fechas, día de la semana de una fecha, sumar/restar días a una fecha y días que faltan para una fecha.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  días entre 2026-01-01 y 2026-02-01
  ```

  ```
  qué día es 2026-12-25
  ```

  ```
  suma 30 días a 2026-12-15
  ```

- **Entradas (slots declarados):** `fecha` (fecha, requerido): fecha o par de fechas; `dias` (numero, opcional): días a sumar/restar
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** fecha válida en formato reconocible
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-porcentaje"></a>

#### `porcentaje`

- **Alias:** percent, percentage, %
- **Qué hace:** Porcentaje de una cantidad, qué porcentaje es una parte del total, aumento y descuento porcentual.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  15% de 200
  ```

  ```
  qué porcentaje es 30 de 200
  ```

  ```
  200 con 15% de descuento
  ```

- **Entradas (slots declarados):** `porcentaje` (numero, requerido): tanto por ciento; `cantidad` (numero, requerido): base del cálculo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** base distinta de cero al pedir qué porcentaje es una parte
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-interes-simple"></a>

#### `interes-simple`

- **Alias:** interés simple, simple interest
- **Qué hace:** Interés simple: capital, tasa anual y plazo en años o meses; devuelve interés y total.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  interés simple de 1000000 al 12% anual por 2 años
  ```

- **Entradas (slots declarados):** `capital` (numero, requerido): capital inicial; `tasa_anual` (numero, requerido): tasa anual %; `plazo` (numero, requerido): plazo en años o meses
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** capital, tasa y plazo presentes; sin ellos no se inventa ninguno
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-interes-compuesto"></a>

#### `interes-compuesto`

- **Alias:** interés compuesto, compound interest
- **Qué hace:** Interés compuesto anual: capital, tasa anual y plazo en años o meses; devuelve interés y total.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  interés compuesto de 1000000 al 12% anual por 2 años
  ```

- **Entradas (slots declarados):** `capital` (numero, requerido): capital inicial; `tasa_anual` (numero, requerido): tasa anual %; `plazo` (numero, requerido): plazo en años o meses
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** capital, tasa y plazo presentes; sin ellos no se inventa ninguno
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-densidad-siembra"></a>

#### `densidad-siembra`

- **Alias:** densidad de siembra, planting density, plantas por hectárea
- **Qué hace:** Plantas por hectárea según distancia entre surcos y entre plantas (cuadro o tresbolillo).
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  densidad de siembra 1,5 x 1 m
  ```

  ```
  densidad tresbolillo a 2 m
  ```

- **Entradas (slots declarados):** `distancia_surcos` (numero, requerido): distancia entre surcos en m; `distancia_plantas` (numero, requerido): distancia entre plantas en m
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** distancias positivas
- **Equivalencias que aplica:** tresbolillo = 1,1547 × cuadro
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-dosis-fertilizante"></a>

#### `dosis-fertilizante`

- **Alias:** dosis de fertilizante, fertilizer dose, bultos por hectárea
- **Qué hace:** Dosis en kg/ha llevada a kilos totales y bultos para un área, o a gramos por planta según densidad.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  dosis 200 kg/ha en 2 hectáreas
  ```

  ```
  dosis 200 kg/ha con 5000 plantas/ha
  ```

- **Entradas (slots declarados):** `dosis_kg_ha` (numero, requerido): dosis en kg/ha; `area_ha` (numero, opcional): área en hectáreas; `densidad` (numero, opcional): plantas por hectárea
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** dosis presente y área o densidad para llevarla a totales/gramos por planta
- **Equivalencias que aplica:** bulto = 50 kg salvo que se diga otro peso
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-regla-de-tres"></a>

#### `regla-de-tres`

- **Alias:** regla de 3, rule of three
- **Qué hace:** Regla de tres simple directa: si a equivale a b, cuánto equivale c.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  regla de tres: 5 kg cuestan 20000, cuánto cuestan 8
  ```

- **Entradas (slots declarados):** `a` (numero, requerido): primer término; `b` (numero, requerido): equivalente de a; `c` (numero, requerido): término a resolver
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** a distinto de cero; proporción directa declarada
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-promedio"></a>

#### `promedio`

- **Alias:** average, media
- **Qué hace:** Promedio (media aritmética) de una lista de números.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  promedio de 10, 20 y 30
  ```

- **Entradas (slots declarados):** `valores` (lista, requerido): lista de números
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** al menos un valor numérico
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-texto"></a>

#### `texto`

- **Alias:** text, contar palabras, word count, mayúsculas, uppercase
- **Qué hace:** Contar palabras/caracteres, pasar a mayúsculas, minúsculas o título e invertir un texto.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  cuenta palabras: hola mundo cruel
  ```

  ```
  mayúsculas: hola mundo
  ```

- **Entradas (slots declarados):** `texto` (texto, requerido): texto a transformar/contar
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** texto presente tras el comando
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-hash-sha256"></a>

#### `hash-sha256`

- **Alias:** sha256, hash
- **Qué hace:** Hash SHA-256 (hexadecimal) de un texto.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  sha256 de hola mundo
  ```

- **Entradas (slots declarados):** `texto` (texto, requerido): texto a resumir
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** texto presente; el punto final es contenido
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-uuid"></a>

#### `uuid`

- **Alias:** guid, identificador único
- **Qué hace:** Genera un UUID versión 4 aleatorio (crypto/rand).
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  genera un uuid
  ```

- **Entradas (slots declarados):** `cantidad` (numero, opcional): cuántos generar
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** ninguna: genera con crypto/rand
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada

<a id="herramienta-contrasena"></a>

#### `contrasena`

- **Alias:** contraseña, password, clave segura
- **Qué hace:** Genera una contraseña aleatoria segura (crypto/rand), 16 caracteres por defecto, entre 8 y 128.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  genera una contraseña de 20 caracteres
  ```

- **Entradas (slots declarados):** `longitud` (numero, opcional): largo entre 8 y 128
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** largo dentro de 8–128; nunca se registra ni se repite en logs
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada

<a id="herramienta-json"></a>

#### `json`

- **Alias:** json válido, formatear json, validate json
- **Qué hace:** Valida, formatea (indentado) o minifica un JSON.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  json válido: {"a":1}
  ```

  ```
  formatea json: {"a":1}
  ```

- **Entradas (slots declarados):** `json` (texto, requerido): documento JSON
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** JSON presente tras el comando
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-base64"></a>

#### `base64`

- **Alias:** b64
- **Qué hace:** Codifica y decodifica Base64 (estándar, con relleno).
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  base64 codifica hola mundo
  ```

  ```
  decodifica base64 aG9sYQ==
  ```

- **Entradas (slots declarados):** `texto` (texto, requerido): texto a codificar o decodificar; `direccion` (texto, requerido): codifica o decodifica
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** dirección explícita; al decodificar, alfabeto Base64 válido
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-url"></a>

#### `url`

- **Alias:** url encode, url decode, codificar url
- **Qué hace:** Codifica y decodifica texto para URL (percent-encoding, espacio como +).
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  url encode hola mundo
  ```

  ```
  url decode hola+mundo
  ```

- **Entradas (slots declarados):** `texto` (texto, requerido): texto a codificar o decodificar; `direccion` (texto, requerido): encode o decode
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** dirección explícita
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-encadenamiento-multi-paso"></a>

#### `encadenamiento-multi-paso`

- **Alias:** multi-step chaining, calculo encadenado, vpn, regresion, credito cuotas
- **Qué hace:** Problemas serios multi-paso resueltos encadenando herramientas locales sin modelo, con cada paso y su verificación: finanzas (crédito en cuotas, VPN, tasa real de Fisher, equilibrio, flujo de caja, matriz de utilidad, depreciación, recolectores, precio por carga), regresión y estadística (mínimos cuadrados, binomial, AUDPC, programación lineal) y dosis/café (nutrientes→fuentes→bultos→costo, densidad→mortalidad→resiembra, cereza→cargas→ingreso, broca, dilución, riego, secado, intercalado, lote trapezoidal, tanque de aplicación, conversión múltiple). Solo reclama el mensaje si todos los datos están presentes.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  crédito de 18000000 en 36 cuotas mensuales al 1.4% mensual, calcula cuota, total e intereses
  ```

  ```
  x=[1200, 1400, 1600], y=[18, 22, 27], ajusta por mínimos cuadrados y predice a 1700
  ```

- **Entradas (slots declarados):** `datos` (lista, requerido): todos los datos del problema compuesto
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** solo reclama si TODOS los datos están presentes; incompleto no se encadena a medias
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada

<a id="herramienta-oleada-nucleo"></a>

#### `oleada-nucleo`

- **Alias:** nucleo, rag
- **Qué hace:** Núcleo confiable y memoria (oleada 5): RAG general multiusuario con colecciones aisladas por usuario, cita fuente/DOI/página/fragmento y abstención sin evidencia; almacén BM25 en disco con índice perezoso y presupuesto RAM (arranque ≤1 MiB, primera consulta ≤16 MiB, ≤256 KiB por sesión extra, caché ≤8 MiB); vectores/coseno, BPE, numérico (resolver Ax=b, eigen, SVD), DAG reversible, permisos con auditoría encadenada, firma de plásmidos Wasm, sincronía offline, respaldo con restauración probada, memoria con procedencia, proyectos, multiagente con árbitro, evaluación y MCP gobernado. Despacho explícito «nucleo: …» o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  nucleo: rag: El café se siembra en almácigo ;; La roya ataca la hoja ?? ¿dónde se siembra el café?
  ```

  ```
  nucleo: coseno: 1 2 3 | 4 5 6
  ```

  ```
  nucleo: presupuesto
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-oleada-ciencia"></a>

#### `oleada-ciencia`

- **Alias:** ciencia
- **Qué hace:** Estadística y ciencia general todo dominio (oleada 6): diseño experimental con croquis, comparaciones Tukey/LSD/Duncan con letras, potencia y tamaño de muestra, AMMI/GGE, modelo mixto REML, GLM Poisson/binomial negativa, GAM, Kaplan-Meier/Cox/AFT, área bajo curva de progreso, kriging y variograma, Moran/LISA, ETS automático, PELT/CUSUM, diversidad y ordenación (PCA/PCoA/NMDS), metaanálisis DL/REML con I², ridge/lasso/Huber/cuantílica, boosting por histogramas, explicabilidad, gráficos SVG por capas, ODE/SDE/DDE, MCMC con R-hat/ESS, evolución diferencial/NSGA-II y Louvain. MILP fuera declarado (plásmido firmado). Despacho «ciencia: …» o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  ciencia: diversidad: 10 5 3 1
  ```

  ```
  ciencia: diseno bloques: A B C bloques 4
  ```

  ```
  ciencia: tamano muestra delta 0.5 sigma 1
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-oleada-campovivo"></a>

#### `oleada-campovivo`

- **Alias:** campovivo
- **Qué hace:** Campo vivo y percepción general (oleada 7): gemelo digital de lotes/unidades con margen y costo/kg, SIG offline (GeoJSON, área, punto-en-polígono, teselas XYZ/quadkey, PMTiles), visitas con acuerdos vencidos y ruta vecino-más-cercano, mercado solo con datos dados con fecha y fuente (ingreso neto, bolsa+ diferencial+TRM a COP/kg, equilibrio; no inventa precios), trazabilidad lote→venta con hash encadenado y QR, visión clásica (severidad %, cobertura, Otsu), gobernados correo/calendario/contactos con aprobación, Termux:API allowlist, MQTT 3.1.1 nativo, etiquetas QR propio/ESC-POS/IPP y tablero HTML sin recursos externos. Condicionales Whisper/Piper/Tesseract/ONNX/spaCy/Opus/CDP/WhatsApp/Modbus solo puerta firmada. Despacho «campovivo: …» o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  campovivo: mercado neto kg 100 precio 10000 transporte 200 comision 2
  ```

  ```
  campovivo: qr: CHASE1|lote-1
  ```

  ```
  campovivo: quadkey lon -75.5 lat 4.8 zoom 12
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-oleada-datosgis"></a>

#### `oleada-datosgis`

- **Alias:** datosgis
- **Qué hace:** Datos, GIS y editorial general todo dominio (oleada 8): Parquet lectura/escritura y Arrow IPC, GeoTIFF/COG acotado con NDVI zonal, pendiente/aspecto, flujo D8 y TWI, SQL espacial propio (ST_Intersects/Within/DWithin, WKT/WKB/GeoPackage), tablas PDF a CSV por geometría, plásmidos firmados Typst/Graphviz/qpdf, pipeline editorial verificable con revisión en frío de otro actor y depósito con DOI, bibliografía que se abstiene sin fuente y declara contradicciones, finanzas operativas por centro libre con flujo y saldo proyectado en centavos, plugins Wasm firmados revocables, espacios multiusuario con auditoría y especificaciones Vega-Lite/Mermaid. Condicionales DuckDB/GDAL/FFmpeg/LibreOffice/Pandoc solo puerta. Despacho «datosgis: …» o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  datosgis: area POLYGON((0 0, 100 0, 100 50, 0 50, 0 0))
  ```

  ```
  datosgis: finanzas: tienda:ventas 1000000; tienda:arriendo -400000
  ```

  ```
  datosgis: condicionales
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-oleada-autonomia"></a>

#### `oleada-autonomia`

- **Alias:** autonomia
- **Qué hace:** Autonomía con compuertas todo dominio (oleada 9): auto-mejora gobernada de skills con cuarentena, compuerta de regresión y aprobación humana (nadie se aprueba solo), GLMM Poisson/binomial cero-inflado con intercepto aleatorio, ARIMA/SARIMA acotado con selección AICc y pronóstico con intervalos, overlay GIS de áreas exactas intersección/unión/diferencia, simulación de escenarios con Monte Carlo P10/P50/P90 y procedencia de parámetros obligatoria, puerta ONNX (hash firmado, lista blanca de ops, sin datos externos) y contratos dron/sandbox/modelo local/riego solo interlocks, simulación y parada manual: la actuación real es imposible por construcción. Despacho «autonomia: …» o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  autonomia: arima: 10 11 12 11 13 14 13 15 16 15 17 18
  ```

  ```
  autonomia: overlay interseccion: 0,0 10,0 10,10 0,10 | 5,5 15,5 15,15 5,15
  ```

  ```
  autonomia: contratos
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-gestion"></a>

#### `gestion`

- **Alias:** contabilidad, cuentas por cobrar, cuentas por pagar, balance del mes, caficultores, ficha de contacto
- **Qué hace:** Gestión general local, 0 tokens: contabilidad de finca o cualquier negocio (ingresos, gastos, categorías, lote/centro de costo, cuentas por cobrar/pagar con abonos, balance devengado y de caja, flujo por periodo, exportable CSV/JSON), notas de gestión con etiquetas y recordatorios, y contactos de cualquier tipo (caficultor, cliente, proveedor) con fincas/lotes, visitas, historial y compromisos. Datos locales por usuario con respaldo zip sha256 y restauración validada. Se usa en el chat en palabras ordinarias o vía herramienta_gestion del modelo; no se prueba desde el desktop porque necesita identidad de usuario.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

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

- **Entradas (slots declarados):** `orden` (texto, requerido): verbo explícito con monto o referencia completa: vendí/compré/me deben/debo/cobré/pagué/balance/ficha
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** solo reclama verbos explícitos; charla sobre plata es conversación; datos locales por usuario; respaldo con ruta fijada por el adaptador, nunca por el argumento; sin borrado ni edición de movimientos: un error se corrige con movimiento contrario declarado
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada

### Universales: estadística, finanzas, formato y diagnóstico

<a id="herramienta-estadistica-serie"></a>

#### `estadistica-serie`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Media, mediana, moda, cuartiles, IQR, desviación estándar, CV, percentiles, ponderado y outliers
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  estadística de: 12, 15, 18, 22, 14
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada

<a id="herramienta-finanzas-suite"></a>

#### `finanzas-suite`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Conversión de tasas EA/MV/TV, amortización francesa/alemana, VPN, TIR, Payback, margen vs markup y CAGR
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  convierte 18% efectivo anual a mes vencido
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-matematica-avanzada"></a>

#### `matematica-avanzada`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Ecuaciones cuadráticas (reales/complejas), sistemas lineales 2x2/3x3, factorial/combinaciones/MCD/MCM/primos big.Int
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  resuelve 2x^2 - 5x - 3 = 0
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-unidades-universal"></a>

#### `unidades-universal`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Unidades SI vs IEC (KB/KiB), tiempos de descarga, presión, energía, potencia, velocidad, área y temperatura
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  cuánto tarda descargar 45 GiB a 120 Mbps
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-zonas-horarias"></a>

#### `zonas-horarias`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Zonas IANA/español con DST, comparador multi-ciudad y conversión de timestamps Unix (s/ms/µs/ns)
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  timestamp 1735689600 a fecha en Bogotá
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-plazos-calendario"></a>

#### `plazos-calendario`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Suma/resta de días hábiles, aritmética de tiempos HH:MM:SS, semana ISO del año y años bisiestos
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  suma 15 días hábiles al 2026-12-15
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-legibilidad-texto"></a>

#### `legibilidad-texto`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Conteo estructural, TTR, tiempos de lectura/locución e índice Fernández Huerta en español
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  analiza legibilidad: Tu texto aquí
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada

<a id="herramienta-diff-texto"></a>

#### `diff-texto`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Comparación línea por línea LCS con porcentaje de similitud sin gastar modelo
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  diff:
  linea 1
  ---
  linea 2
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-extraer-patrones"></a>

#### `extraer-patrones`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Extracción determinista de correos, URLs limpias (sin utm_*), IPv4, fechas y montos
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  extrae correos y enlaces limpios: ...
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada

<a id="herramienta-normalizar-texto"></a>

#### `normalizar-texto`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Slugs SEO, camelCase/PascalCase/snake_case/kebab-case y deduplicación/ordenamiento de líneas
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  convierte a slug: Informe Técnico 2026
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-validar-formato"></a>

#### `validar-formato`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Linter JSON (línea/columna exacta y claves duplicadas), CSV, XML, Luhn, ISBN-10/13, email y URL
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  verifica si el ISBN 978-0-306-40615-7 es válido
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-tabla-query"></a>

#### `tabla-query`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Perfilado estadístico, agrupación con suma y análisis estadístico por columna sobre CSV/TSV
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  perfilar tabla:
  col1,col2
  A,10
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-cripto-codec"></a>

#### `cripto-codec`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** SHA-512, HMAC-SHA256, inspector local de JWT (exp/iat) y generador criptográfico ULID/tokens
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  genera un ulid
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-inspeccion-archivo"></a>

#### `inspeccion-archivo`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Ficha técnica, SHA-256, conteo de líneas y resumen por extensión dentro de raíz autorizada
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  inspecciona archivo datos.csv
  ```

- **Entradas (slots declarados):** `ruta` (archivo, requerido): archivo dentro de la carpeta autorizada; `carpeta_autorizada` (archivo, requerido): raíz permitida
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** ruta dentro de la carpeta autorizada; fuera se deniega; solo lectura
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada

<a id="herramienta-red-diagnostico"></a>

#### `red-diagnostico`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Verificación HTTP/HTTPS y expiración de certificado SSL con bloqueo anti-SSRF
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  verifica ssl de https://example.com
  ```

- **Entradas (slots declarados):** `url` (texto, requerido): URL http/https a verificar
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** URL pública; bloqueo anti-SSRF a redes privadas; con red: no corre offline
- **Límites:** 0 tokens · **con red declarada** en el registro único · entrada ≤8.000 runas · riesgo medio · no idempotente declarada

### Suite avanzada: Excel, PDF y repositorios (nombre explícito)

<a id="herramienta-auditor-hojas-calculo"></a>

#### `auditor-hojas-calculo`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Audita una tabla CSV/TSV pegada o un archivo XLSX/ODS/CSV en la raíz autorizada: encabezados duplicados/vacíos, filas irregulares, errores de fórmula (#DIV/0!…), fórmulas, vacíos y sumas por columna numérica (1.234,56 y 1,234.56)
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  auditor-hojas-calculo:
  producto;cantidad;precio
  café;2;1.234,56
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-diff-planillas"></a>

#### `diff-planillas`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Compara dos tablas por clave (clave=columna, o primera columna): filas agregadas, retiradas y celdas cambiadas con variación numérica exacta
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  diff-planillas: clave=id
  id;precio
  1;100
  ---
  id;precio
  1;120
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-consolidador-tablas"></a>

#### `consolidador-tablas`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Une varias tablas separadas por --- con unión de encabezados y deduplicación exacta; devuelve CSV consolidado
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  consolidador-tablas:
  id;precio
  1;100
  ---
  id;cantidad
  2;5
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-costos-desde-tabla"></a>

#### `costos-desde-tabla`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Total de costos desde una tabla (cantidad × precio, columnas autodetectadas), subtotal por grupo e IVA opcional (iva=19%)
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  costos-desde-tabla: iva=19%
  producto;cantidad;precio
  café;2;1.234,56
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-buscar-en-pdf"></a>

#### `buscar-en-pdf`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Busca un término en un PDF de la raíz autorizada y cita página y fragmento; si no está, lo declara sin inventar
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  buscar-en-pdf: fertilización | libros/cafe.pdf
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-diagnostico-pdf"></a>

#### `diagnostico-pdf`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Ficha y diagnóstico de un PDF: páginas, título, texto extraíble o escaneado/cifrado declarado, sin OCR inventado
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  diagnostico-pdf: libros/cafe.pdf
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-tablas-pdf"></a>

#### `tablas-pdf`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Extrae filas tabulares heurísticas de un PDF (líneas con varias columnas numéricas) declarando que es heurística, no maquetación garantizada
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  tablas-pdf: libros/cafe.pdf
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-mapa-repo"></a>

#### `mapa-repo`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Mapa acotado de un repositorio en la raíz autorizada: archivos, extensiones, carpetas principales y archivos clave, sin seguir enlaces que escapen
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  mapa-repo: .
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-extraer-reglas-repo"></a>

#### `extraer-reglas-repo`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Extrae reglas declaradas (debe/nunca/siempre/prohibido/must/never) de AGENTS/README/CONTRIBUTING/docs con cita archivo:línea
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  extraer-reglas-repo: .
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-idea-a-plan-repo"></a>

#### `idea-a-plan-repo`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Convierte una idea en plan determinista S/M/L con pasos, archivos probables, pruebas, riesgos y criterio de cierre, a 0 tokens
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  idea-a-plan-repo: agregar exportar CSV a la tabla de costos
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-impacto-aplicacion"></a>

#### `impacto-aplicacion`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Clasifica archivos cambiados por área, riesgo y pruebas sugeridas antes de aplicar un cambio
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  impacto-aplicacion:
  internal/tools/tools.go
  docs/herramientas-locales.md
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-auditor-readme-secretos"></a>

#### `auditor-readme-secretos`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Audita README (par bilingüe, secciones, licencia) y busca patrones de secretos sin mostrar jamás el valor, solo archivo:línea y tipo
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  auditor-readme-secretos: .
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-auditor-cerebros-sync"></a>

#### `auditor-cerebros-sync`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Audita sincronía documental por metadatos: pares .md/.en.md huérfanos, tamaños y fecha más reciente, sin leer contenido sensible
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  auditor-cerebros-sync: docs
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-selector-stack-ubuntu"></a>

#### `selector-stack-ubuntu`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Recomienda lenguaje/stack en Ubuntu según requisitos (binario, offline, datos, web, Android…) con puntaje y razones deterministas
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  selector-stack-ubuntu: binario único offline, Android y CLI rápida
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

### Auxiliares locales: preparar y auditar antes de un modelo auxiliar

<a id="herramienta-preparador-texto-chunks"></a>

#### `preparador-texto-chunks`

- **Alias:** prepara chunks, trocea texto
- **Qué hace:** Trocea texto local con tamaño/solape, conteos y SHA-256 por trozo antes de texto/embeddings/rerank, 0 tokens.
- **Cómo se invoca:** Por nombre explícito al inicio del mensaje, seguido de «:» y los datos, como en el ejemplo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  preparador-texto-chunks: tamano=500 solape=50 | texto…
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-inspector-media-local"></a>

#### `inspector-media-local`

- **Alias:** inspecciona media, ficha media
- **Qué hace:** Inspecciona imagen/audio/video local por magic bytes, tamaño, dimensiones y hash dentro de raíz autorizada, 0 tokens.
- **Cómo se invoca:** Por nombre explícito al inicio del mensaje, seguido de «:» y los datos, como en el ejemplo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  inspector-media-local: foto.jpg
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-filtro-candidatos-local"></a>

#### `filtro-candidatos-local`

- **Alias:** filtra candidatos, preselecciona candidatos
- **Qué hace:** Preselecciona candidatos por relevancia lexical local antes de rerank/embeddings, 0 tokens.
- **Cómo se invoca:** Por nombre explícito al inicio del mensaje, seguido de «:» y los datos, como en el ejemplo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  filtro-candidatos-local: café pergamino | té
  café pergamino seco
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-preparador-guion-voz"></a>

#### `preparador-guion-voz`

- **Alias:** prepara guion voz, guion para voz
- **Qué hace:** Limpia y segmenta guion para TTS local/auxiliar con duración estimada, 0 tokens.
- **Cómo se invoca:** Por nombre explícito al inicio del mensaje, seguido de «:» y los datos, como en el ejemplo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  preparador-guion-voz: Hola. Hoy hablamos de café.
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-auditor-transcripcion-local"></a>

#### `auditor-transcripcion-local`

- **Alias:** audita transcripcion, revisa transcripción
- **Qué hace:** Audita transcripción: palabras, ritmo, muletillas, repeticiones, marcas e inaudibles, 0 tokens.
- **Cómo se invoca:** Por nombre explícito al inicio del mensaje, seguido de «:» y los datos, como en el ejemplo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  auditor-transcripcion-local: [00:01] hola hola eh café
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-presupuesto-auxiliares"></a>

#### `presupuesto-auxiliares`

- **Alias:** presupuesto auxiliares, costo auxiliares
- **Qué hace:** Estima tokens/costo por categoría auxiliar y ahorro por resolver local primero, 0 tokens.
- **Cómo se invoca:** Por nombre explícito al inicio del mensaje, seguido de «:» y los datos, como en el ejemplo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  presupuesto-auxiliares: text=4000,2 embeddings=8000,0.1 local=3
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

### Ampliación de 60: vida real en 12 familias (nombre explícito)

#### Hogar, cocina y compras

<a id="herramienta-escalar-receta"></a>

#### `escalar-receta`

- **Alias:** escala receta, ajustar receta
- **Familia:** Hogar, cocina y compras
- **Qué hace:** Escala ingredientes de una receta entre porciones (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  escalar-receta: de=4, a=6 | arroz:400 | pollo:600
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-comparador-precio-unitario"></a>

#### `comparador-precio-unitario`

- **Alias:** precio por unidad, comparar precios
- **Familia:** Hogar, cocina y compras
- **Qué hace:** Compara ofertas por precio por unidad y declara la más barata (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  comparador-precio-unitario: A:10000/500 | B:18000/1000
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-inventario-vencimientos"></a>

#### `inventario-vencimientos`

- **Alias:** vencimientos despensa
- **Familia:** Hogar, cocina y compras
- **Qué hace:** Ordena productos por vencimiento y marca vencidos o próximos (umbral_dias, 7 por defecto) (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  inventario-vencimientos: hoy=2026-12-16, umbral_dias=7 | leche:2026-12-18 | arroz:2027-06-01
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-costo-porcion"></a>

#### `costo-porcion`

- **Alias:** costo por porción
- **Familia:** Hogar, cocina y compras
- **Qué hace:** Costo total y por porción desde ingredientes con costo (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  costo-porcion: porciones=4 | arroz:4000 | pollo:12000 | verduras:4000
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-lista-mercado-agrupada"></a>

#### `lista-mercado-agrupada`

- **Alias:** lista de mercado
- **Familia:** Hogar, cocina y compras
- **Qué hace:** Agrupa y suma una lista de mercado por producto (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  lista-mercado-agrupada: arroz:2 | leche:1 | arroz:1 | huevos:12
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

#### Campo, agua y terreno

<a id="herramienta-caudal-riego"></a>

#### `caudal-riego`

- **Alias:** caudal de riego
- **Familia:** Campo, agua y terreno
- **Qué hace:** Volumen y lámina de riego desde caudal, tiempo y área (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  caudal-riego: caudal_lps=2, horas=3, area_ha=0.5
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-lluvia-captacion-techo"></a>

#### `lluvia-captacion-techo`

- **Alias:** captación de lluvia
- **Familia:** Campo, agua y terreno
- **Qué hace:** Litros captables de un techo según lluvia, área y eficiencia (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  lluvia-captacion-techo: lluvia_mm=20, techo_m2=80, eficiencia=0.85
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-mezcla-aspersora"></a>

#### `mezcla-aspersora`

- **Alias:** mezcla en aspersora
- **Familia:** Campo, agua y terreno
- **Qué hace:** Producto por tanque y número de tanques según dosis y volumen (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  mezcla-aspersora: dosis_ml_l=2, tanque_l=20, volumen_total_l=200
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-area-poligono-coordenadas"></a>

#### `area-poligono-coordenadas`

- **Alias:** área de polígono
- **Familia:** Campo, agua y terreno
- **Qué hace:** Área aproximada en hectáreas de un polígono lat/lon (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  area-poligono-coordenadas: 4.27,-75.90 | 4.27,-75.89 | 4.28,-75.89 | 4.28,-75.90
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-pendiente-terreno"></a>

#### `pendiente-terreno`

- **Alias:** pendiente del terreno
- **Familia:** Campo, agua y terreno
- **Qué hace:** Pendiente % y grados desde desnivel y distancia horizontal (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  pendiente-terreno: desnivel_m=12, distancia_m=80
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

#### Negocio y ventas

<a id="herramienta-precio-venta-margen"></a>

#### `precio-venta-margen`

- **Alias:** precio con margen
- **Familia:** Negocio y ventas
- **Qué hace:** Precio de venta para un margen bruto objetivo, con impuesto opcional (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  precio-venta-margen: costo=7000, margen=30%, impuesto=19%
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-punto-reorden"></a>

#### `punto-reorden`

- **Alias:** punto de reorden
- **Familia:** Negocio y ventas
- **Qué hace:** Punto de reorden con demanda diaria, plazo y colchón (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  punto-reorden: demanda_dia=12, plazo_dias=5, colchon=20
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-abc-inventario"></a>

#### `abc-inventario`

- **Alias:** clasificación abc
- **Familia:** Negocio y ventas
- **Qué hace:** Clasifica productos A/B/C por valor acumulado (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  abc-inventario: A:500 | B:300 | C:120 | D:50 | E:30
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-cotizacion-items"></a>

#### `cotizacion-items`

- **Alias:** cotización por ítems
- **Familia:** Negocio y ventas
- **Qué hace:** Total de cotización por cantidad, precio, descuento e impuesto (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  cotizacion-items: descuento=10%, impuesto=19% | café:2x50000 | envío:1x15000
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-conversion-ventas"></a>

#### `conversion-ventas`

- **Alias:** conversión de ventas
- **Familia:** Negocio y ventas
- **Qué hace:** Tasa de conversión, ticket y ventas necesarias para una meta (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  conversion-ventas: visitas=1000, ventas=35, ingresos=1750000, meta_ventas=50
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

#### Datos y oficina

<a id="herramienta-csv-a-json"></a>

#### `csv-a-json`

- **Alias:** convertir csv a json
- **Familia:** Datos y oficina
- **Qué hace:** Convierte CSV/TSV con encabezados a JSON (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  csv-a-json: nombre,valor
  café,10
  roya,3
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-json-a-csv"></a>

#### `json-a-csv`

- **Alias:** convertir json a csv
- **Familia:** Datos y oficina
- **Qué hace:** Convierte arreglo JSON de objetos a CSV (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  json-a-csv: [{"nombre":"café","valor":10},{"nombre":"roya","valor":3}]
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-ordenar-csv-columna"></a>

#### `ordenar-csv-columna`

- **Alias:** ordenar csv
- **Familia:** Datos y oficina
- **Qué hace:** Ordena filas CSV por una columna numérica o de texto (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  ordenar-csv-columna: columna=valor, orden=desc | nombre,valor
  café,10
  roya,30
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-filtrar-csv-igual"></a>

#### `filtrar-csv-igual`

- **Alias:** filtrar csv
- **Familia:** Datos y oficina
- **Qué hace:** Filtra filas CSV donde una columna iguala un valor (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  filtrar-csv-igual: columna=zona, valor=norte | finca,zona
  A,norte
  B,sur
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-perfil-csv-vacios"></a>

#### `perfil-csv-vacios`

- **Alias:** celdas vacías csv
- **Familia:** Datos y oficina
- **Qué hace:** Cuenta filas, columnas, vacíos y únicos por columna CSV (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  perfil-csv-vacios: nombre,valor
  café,10
  roya,
  ,3
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

#### Texto y documentos

<a id="herramienta-ordenar-lineas-texto"></a>

#### `ordenar-lineas-texto`

- **Alias:** ordenar líneas
- **Familia:** Texto y documentos
- **Qué hace:** Ordena líneas alfabéticamente, con opción de quitar duplicadas (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  ordenar-lineas-texto: unicas=si | roya
  café
  roya
  suelo
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-numerar-lineas"></a>

#### `numerar-lineas`

- **Alias:** numerar líneas
- **Familia:** Texto y documentos
- **Qué hace:** Numera líneas de un texto (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  numerar-lineas: primera
  segunda
  tercera
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-reemplazar-texto"></a>

#### `reemplazar-texto`

- **Alias:** buscar y reemplazar
- **Familia:** Texto y documentos
- **Qué hace:** Reemplazo literal contando ocurrencias (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  reemplazar-texto: buscar=café, reemplazar=Café | el café y otro café
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-iniciales-nombre"></a>

#### `iniciales-nombre`

- **Alias:** iniciales del nombre
- **Familia:** Texto y documentos
- **Qué hace:** Iniciales y forma corta de un nombre (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  iniciales-nombre: Lucas Mateo Tabares Franco
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-envolver-texto"></a>

#### `envolver-texto`

- **Alias:** ajustar ancho texto
- **Familia:** Texto y documentos
- **Qué hace:** Envuelve texto a un ancho máximo sin partir palabras (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  envolver-texto: ancho=24 | Chase trabaja sin internet y sin gastar tokens en lo frecuente
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

#### Código y web

<a id="herramienta-color-hex-rgb-hsl"></a>

#### `color-hex-rgb-hsl`

- **Alias:** convertir color
- **Familia:** Código y web
- **Qué hace:** Convierte color HEX a RGB y HSL (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  color-hex-rgb-hsl: #7ac74f
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-contraste-wcag"></a>

#### `contraste-wcag`

- **Alias:** contraste de color
- **Familia:** Código y web
- **Qué hace:** Razón de contraste WCAG entre dos colores HEX (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  contraste-wcag: texto=#111111, fondo=#ffffff
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-subred-cidr"></a>

#### `subred-cidr`

- **Alias:** calculadora cidr
- **Familia:** Código y web
- **Qué hace:** Red, broadcast, máscara y hosts útiles de un CIDR IPv4 (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  subred-cidr: 192.168.1.10/24
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-semver-comparar"></a>

#### `semver-comparar`

- **Alias:** comparar versiones
- **Familia:** Código y web
- **Qué hace:** Compara versiones semánticas y declara la mayor (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  semver-comparar: 0.21.16 | 0.22.0
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-query-string-parse"></a>

#### `query-string-parse`

- **Alias:** parámetros de url
- **Familia:** Código y web
- **Qué hace:** Desarma parámetros de una URL o query string (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  query-string-parse: https://example.com/buscar?q=café&pagina=2
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

#### Tiempo y productividad

<a id="herramienta-pomodoro-plan"></a>

#### `pomodoro-plan`

- **Alias:** plan pomodoro
- **Familia:** Tiempo y productividad
- **Qué hace:** Bloques de foco y descanso para una jornada (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  pomodoro-plan: minutos=180, foco=25, descanso=5
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-priorizar-ice"></a>

#### `priorizar-ice`

- **Alias:** priorizar tareas ice
- **Familia:** Tiempo y productividad
- **Qué hace:** Prioriza tareas por impacto, confianza y facilidad (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  priorizar-ice: A:9,8,6 | B:7,9,9 | C:10,5,4
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-estimacion-pert"></a>

#### `estimacion-pert`

- **Alias:** estimación pert
- **Familia:** Tiempo y productividad
- **Qué hace:** Estimación PERT optimista/probable/pesimista con desviación (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  estimacion-pert: optimista=2, probable=5, pesimista=11
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada

<a id="herramienta-capacidad-semana"></a>

#### `capacidad-semana`

- **Alias:** capacidad semanal
- **Familia:** Tiempo y productividad
- **Qué hace:** Capacidad real semanal descontando reuniones y colchón (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  capacidad-semana: horas_dia=8, dias=5, reuniones=6, colchon=20%
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-vencimientos-ordenados"></a>

#### `vencimientos-ordenados`

- **Alias:** ordenar vencimientos
- **Familia:** Tiempo y productividad
- **Qué hace:** Ordena compromisos por fecha y días restantes (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  vencimientos-ordenados: hoy=2026-12-16 | pago:2026-12-20 | informe:2026-12-18
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

#### Finanzas personales

<a id="herramienta-presupuesto-503020"></a>

#### `presupuesto-503020`

- **Alias:** presupuesto 50 30 20
- **Familia:** Finanzas personales
- **Qué hace:** Reparte ingreso en necesidades, gustos y ahorro 50/30/20 (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  presupuesto-503020: ingreso=3000000
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-fondo-emergencia"></a>

#### `fondo-emergencia`

- **Alias:** fondo de emergencia
- **Familia:** Finanzas personales
- **Qué hace:** Meta y meses para un fondo de emergencia (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  fondo-emergencia: gasto_mes=1500000, meses=6, actual=2000000, aporte=500000
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-suscripciones-anual"></a>

#### `suscripciones-anual`

- **Alias:** costo suscripciones
- **Familia:** Finanzas personales
- **Qué hace:** Costo mensual y anual de suscripciones (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  suscripciones-anual: música:15000 | nube:30000 | video:25000
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-precio-hora-servicio"></a>

#### `precio-hora-servicio`

- **Alias:** precio por hora
- **Familia:** Finanzas personales
- **Qué hace:** Precio hora desde ingreso meta, horas facturables y costos (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  precio-hora-servicio: meta_mes=4000000, horas_facturables=80, costos_mes=600000, impuesto=10%
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-flujo-caja-simple"></a>

#### `flujo-caja-simple`

- **Alias:** flujo de caja
- **Familia:** Finanzas personales
- **Qué hace:** Flujo neto y acumulado desde ingresos y egresos por periodo (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  flujo-caja-simple: ene:3000000-2200000 | feb:3200000-2400000 | mar:2800000-2600000
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

#### Educación y estudio

<a id="herramienta-nota-necesaria"></a>

#### `nota-necesaria`

- **Alias:** nota que necesito
- **Familia:** Educación y estudio
- **Qué hace:** Nota necesaria en lo que falta para alcanzar una meta (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  nota-necesaria: meta=4.0, acumulado=3.6, peso_falta=40%, escala=5
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-asistencia-porcentaje"></a>

#### `asistencia-porcentaje`

- **Alias:** porcentaje asistencia
- **Familia:** Educación y estudio
- **Qué hace:** Asistencia actual y faltas permitidas para un mínimo (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  asistencia-porcentaje: clases=40, asistidas=34, minimo=80%
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-plan-repaso-espaciado"></a>

#### `plan-repaso-espaciado`

- **Alias:** repaso espaciado
- **Familia:** Educación y estudio
- **Qué hace:** Fechas de repaso espaciado 1/3/7/14/30 días (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  plan-repaso-espaciado: inicio=2026-12-16
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-tiempo-lectura-libro"></a>

#### `tiempo-lectura-libro`

- **Alias:** tiempo de lectura
- **Familia:** Educación y estudio
- **Qué hace:** Horas y días para leer un libro según ritmo diario (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  tiempo-lectura-libro: paginas=320, paginas_hora=25, horas_dia=1
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-escala-notas"></a>

#### `escala-notas`

- **Alias:** convertir nota
- **Familia:** Educación y estudio
- **Qué hace:** Convierte una nota entre escalas y a porcentaje (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  escala-notas: nota=4.2, de=5, a=100
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

#### Viajes y movilidad

<a id="herramienta-distancia-coordenadas"></a>

#### `distancia-coordenadas`

- **Alias:** distancia gps
- **Familia:** Viajes y movilidad
- **Qué hace:** Distancia haversine entre dos coordenadas (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  distancia-coordenadas: 4.2699,-75.9000 | 4.6097,-74.0817
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-reparto-combustible"></a>

#### `reparto-combustible`

- **Alias:** repartir gasolina
- **Familia:** Viajes y movilidad
- **Qué hace:** Costo de combustible repartido entre pasajeros (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  reparto-combustible: distancia_km=300, consumo_km_l=12, precio_l=16000, personas=4
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-costo-parqueadero"></a>

#### `costo-parqueadero`

- **Alias:** costo parqueadero
- **Familia:** Viajes y movilidad
- **Qué hace:** Costo de parqueadero por fracción y tope diario opcional (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  costo-parqueadero: minutos=190, fraccion_min=30, precio_fraccion=2500, tope_dia=20000
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-velocidad-tramos"></a>

#### `velocidad-tramos`

- **Alias:** velocidad media tramos
- **Familia:** Viajes y movilidad
- **Qué hace:** Velocidad media real por tramos distancia/velocidad (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  velocidad-tramos: 60@60 | 40@40
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-presupuesto-peajes"></a>

#### `presupuesto-peajes`

- **Alias:** presupuesto peajes
- **Familia:** Viajes y movilidad
- **Qué hace:** Total de peajes ida y vuelta por vehículo (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  presupuesto-peajes: ida_vuelta=si | peaje1:12000 | peaje2:15000
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

#### Seguridad y privacidad

<a id="herramienta-entropia-clave"></a>

#### `entropia-clave`

- **Alias:** entropía contraseña
- **Familia:** Seguridad y privacidad
- **Qué hace:** Entropía aproximada de una clave sin guardarla ni repetirla (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  entropia-clave: longitud=16, minusculas=si, mayusculas=si, numeros=si, simbolos=si
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-enmascarar-pii"></a>

#### `enmascarar-pii`

- **Alias:** enmascarar datos
- **Familia:** Seguridad y privacidad
- **Qué hace:** Enmascara correos, teléfonos largos y tarjetas en un texto (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  enmascarar-pii: Escribe a ana@example.com o al 3001234567
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-detectar-pii"></a>

#### `detectar-pii`

- **Alias:** detectar datos personales
- **Familia:** Seguridad y privacidad
- **Qué hace:** Cuenta posibles correos, teléfonos, tarjetas y URLs con credenciales (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  detectar-pii: ana@example.com 3001234567 https://user:pass@example.com
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-permisos-unix"></a>

#### `permisos-unix`

- **Alias:** permisos chmod
- **Familia:** Seguridad y privacidad
- **Qué hace:** Traduce permisos Unix entre octal y simbólico (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  permisos-unix: 754
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-riesgo-url"></a>

#### `riesgo-url`

- **Alias:** riesgo de enlace
- **Familia:** Seguridad y privacidad
- **Qué hace:** Señales locales de riesgo en una URL, sin abrirla (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  riesgo-url: http://192.168.0.1/login?password=x
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

#### Energía y ambiente

<a id="herramienta-consumo-electrico"></a>

#### `consumo-electrico`

- **Alias:** consumo eléctrico
- **Familia:** Energía y ambiente
- **Qué hace:** kWh y costo de un aparato según potencia y uso (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  consumo-electrico: vatios=1200, horas_dia=3, dias=30, precio_kwh=800
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-bateria-respaldo"></a>

#### `bateria-respaldo`

- **Alias:** batería de respaldo
- **Familia:** Energía y ambiente
- **Qué hace:** Horas de respaldo de una batería con eficiencia e inversor (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  bateria-respaldo: wh=2000, carga_w=250, eficiencia=0.85
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-panel-solar-estimado"></a>

#### `panel-solar-estimado`

- **Alias:** estimar panel solar
- **Familia:** Energía y ambiente
- **Qué hace:** Energía diaria estimada con horas sol y pérdidas declaradas (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  panel-solar-estimado: kwp=2, horas_sol=4.5, perdidas=20%
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-agua-tanque-dias"></a>

#### `agua-tanque-dias`

- **Alias:** días de agua tanque
- **Familia:** Energía y ambiente
- **Qué hace:** Días de autonomía de un tanque según consumo diario (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  agua-tanque-dias: tanque_l=1000, personas=4, litros_persona_dia=80
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-huella-km-factor"></a>

#### `huella-km-factor`

- **Alias:** huella por km
- **Familia:** Energía y ambiente
- **Qué hace:** Emisiones estimadas usando un factor que el usuario declara (0 tokens, sin red)
- **Cómo se invoca:** Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  huella-km-factor: km=300, factor_kg_km=0.18
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

### Oleadas 2–4: familias cosechadas de Python a Go (prefijo explícito)

<a id="herramienta-oleada-documentos"></a>

#### `oleada-documentos`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** PDF extraer/unir/dividir/generar, Excel xlsx, Word docx, PowerPoint pptx y parseo OCR en Go nativo. Despacho explícito o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** Por prefijo explícito de familia al inicio del mensaje (ver ejemplo); la palabra suelta en conversación nunca secuestra. Las subcapacidades de la descripción también se piden en palabras ordinarias y pueden ejecutarse como herramienta del modelo con adjuntos o datos pegados. Honesto: el prefijo directo de esta familia hoy responde con la guía para pedirla en palabras ordinarias, no ejecuta por sí solo cada subcapacidad.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  documentos: …
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-oleada-texto"></a>

#### `oleada-texto`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Markdown→HTML, frontmatter, artículo limpio, RSS/Atom, idioma, normalización, TF-IDF, TextRank, entidades, Fernández-Huerta. Despacho explícito o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** Por prefijo explícito de familia al inicio del mensaje (ver ejemplo); la palabra suelta en conversación nunca secuestra. Las subcapacidades de la descripción también se piden en palabras ordinarias y pueden ejecutarse como herramienta del modelo con adjuntos o datos pegados. El prefijo directo ejecuta los subcasos ya implementados tras él; lo demás se pide en palabras ordinarias.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  texto: legibilidad: <texto>
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-oleada-citas"></a>

#### `oleada-citas`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** DOI, ISBN, ORCID y BibTeX validados y normalizados. Despacho explícito o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** Por prefijo explícito de familia al inicio del mensaje (ver ejemplo); la palabra suelta en conversación nunca secuestra. Las subcapacidades de la descripción también se piden en palabras ordinarias y pueden ejecutarse como herramienta del modelo con adjuntos o datos pegados. El prefijo directo ejecuta los subcasos ya implementados tras él; lo demás se pide en palabras ordinarias.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  citas: doi 10.5281/zenodo.1234567
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-oleada-red"></a>

#### `oleada-red`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** HTTP con reintentos, sitemaps, robots, DNS, ping TCP, velocidad, IP/subredes, RDAP, REST, GraphQL, WebSockets, MQTT. Despacho explícito o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** Por prefijo explícito de familia al inicio del mensaje (ver ejemplo); la palabra suelta en conversación nunca secuestra. Las subcapacidades de la descripción también se piden en palabras ordinarias y pueden ejecutarse como herramienta del modelo con adjuntos o datos pegados. El prefijo directo ejecuta los subcasos ya implementados tras él; lo demás se pide en palabras ordinarias.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  red: subred 192.168.1.0/24
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-oleada-formatos"></a>

#### `oleada-formatos`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** JSON Schema, YAML seguro, TOML, INI, XML/XPath, CSV colombiano, protobuf, MessagePack, plantillas, i18n PO, monitoreo. Despacho explícito o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** Por prefijo explícito de familia al inicio del mensaje (ver ejemplo); la palabra suelta en conversación nunca secuestra. Las subcapacidades de la descripción también se piden en palabras ordinarias y pueden ejecutarse como herramienta del modelo con adjuntos o datos pegados. El prefijo directo ejecuta los subcasos ya implementados tras él; lo demás se pide en palabras ordinarias.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  formatos: numero 1.234.567,89
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-oleada-campo"></a>

#### `oleada-campo`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Unidades, finanzas VPN/TIR, festivos Colombia, recurrencias, grados-día, ET0 Penman-Monteith, balance hídrico, NPK, enmiendas, riego, suelo, agua, fenología BBCH. Despacho explícito o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** Por prefijo explícito de familia al inicio del mensaje (ver ejemplo); la palabra suelta en conversación nunca secuestra. Las subcapacidades de la descripción también se piden en palabras ordinarias y pueden ejecutarse como herramienta del modelo con adjuntos o datos pegados. El prefijo directo ejecuta los subcasos ya implementados tras él; lo demás se pide en palabras ordinarias.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  campo: festivos 2026
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-oleada-media"></a>

#### `oleada-media`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Imágenes, EXIF, WAV, QR, códigos de barras, cripto/TOTP, compresión anti zip-slip, MIME, ICS, vCard, formato es-CO. Despacho explícito o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** Por prefijo explícito de familia al inicio del mensaje (ver ejemplo); la palabra suelta en conversación nunca secuestra. Las subcapacidades de la descripción también se piden en palabras ordinarias y pueden ejecutarse como herramienta del modelo con adjuntos o datos pegados. Honesto: el prefijo directo de esta familia hoy responde con la guía para pedirla en palabras ordinarias, no ejecuta por sí solo cada subcapacidad.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  media: …
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-oleada-ml"></a>

#### `oleada-ml`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** k-medias, kNN, CART, bosque, logística, Naive Bayes, PCA/SVD, escalado, validación cruzada, métricas, imputación, DBSCAN. Despacho explícito o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** Por prefijo explícito de familia al inicio del mensaje (ver ejemplo); la palabra suelta en conversación nunca secuestra. Las subcapacidades de la descripción también se piden en palabras ordinarias y pueden ejecutarse como herramienta del modelo con adjuntos o datos pegados. Honesto: el prefijo directo de esta familia hoy responde con la guía para pedirla en palabras ordinarias, no ejecuta por sí solo cada subcapacidad.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  ml: …
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-oleada-optimizacion"></a>

#### `oleada-optimizacion`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Holt-Winters, anomalías, simplex, húngaro, TSP 2-opt, Monte Carlo, Dijkstra/A*, PageRank, Kruskal, mochila. Despacho explícito o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** Por prefijo explícito de familia al inicio del mensaje (ver ejemplo); la palabra suelta en conversación nunca secuestra. Las subcapacidades de la descripción también se piden en palabras ordinarias y pueden ejecutarse como herramienta del modelo con adjuntos o datos pegados. Honesto: el prefijo directo de esta familia hoy responde con la guía para pedirla en palabras ordinarias, no ejecuta por sí solo cada subcapacidad.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  optimizacion: …
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

<a id="herramienta-oleada-nuevas"></a>

#### `oleada-nuevas`

- **Alias:** ninguno declarado; se pide por su nombre
- **Qué hace:** Cosecha cereza→excelso, ventana de labores, diario de campo, roya/broca con Wilson, muestreo, linderos, lluvias, costos cafeteros, poscosecha, almácigo, FEFO, manuscrito, ficha Zenodo. Despacho explícito o herramienta del modelo, 0 tokens.
- **Cómo se invoca:** Por prefijo explícito de familia al inicio del mensaje (ver ejemplo); la palabra suelta en conversación nunca secuestra. Las subcapacidades de la descripción también se piden en palabras ordinarias y pueden ejecutarse como herramienta del modelo con adjuntos o datos pegados. Honesto: el prefijo directo de esta familia hoy responde con la guía para pedirla en palabras ordinarias, no ejecuta por sí solo cada subcapacidad.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  nuevas: …
  ```

- **Entradas (slots declarados):** `entrada` (texto, requerido): entrada completa de la herramienta según su ejemplo
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada (defaults conservadores: sin ficha explícita de slots/riesgo)

### Negocios, trading analítico paper y ciencia de datos

<a id="herramienta-chase-negocios"></a>

#### `chase-negocios`

- **Alias:** valor ganado, ruta crítica, kpi, pareto, rfm, punto de equilibrio, salud del proyecto
- **Qué hace:** Chase Negocios local y libre, 0 tokens: ruta crítica CPM con holguras, PERT, valor ganado (CPI/SPI/EAC/VAC), salud de proyecto con reglas visibles, KPIs con fórmula segura y semáforo, Pareto/ABC, RFM desde CSV pegado, punto de equilibrio y margen. Sin inventar datos: división por cero o variable ausente = sin_dato declarado.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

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

- **Entradas (slots declarados):** `datos` (lista, requerido): cifras del cálculo de negocio
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** dato ausente o división por cero = sin_dato declarado, nunca inventado
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

<a id="herramienta-chase-trading-analitico-paper"></a>

#### `chase-trading-analitico-paper`

- **Alias:** correlación, franja de trading, calendario económico, línea base ar
- **Qué hace:** Trading analítico paper, 0 tokens: correlación Pearson/Spearman, franjas operar/precaución/no operar desde el calendario que el usuario carga (sin scraping ni eventos inventados) y línea base AR(p) honesta con intervalo y error walk-forward (no es ARIMA completo). Solo análisis/paper/registro: cero dinero real, cero promesas de ganancia.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  correlación: 1 2 3 4 5 | 2 4 6 8 10
  ```

  ```
  franja de trading XAUUSD
  ```

  ```
  línea base ar: 100 101 102 … (21+ precios)
  ```

- **Entradas (slots declarados):** `serie` (lista, requerido): precios o datos que carga el usuario
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** solo análisis/paper: cero dinero real, cero promesas; sin scraping ni eventos inventados
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada

<a id="herramienta-ciencia-datos"></a>

#### `ciencia-datos`

- **Alias:** ciencia de datos, estadistica inferencial, prueba t, anova, chi-cuadrado, serie de tiempo, mapa idw, diagrama de caja
- **Qué hace:** Ciencia de datos local, 0 tokens: prueba t (Welch/Student/pareada), ANOVA, chi-cuadrado, intervalos de confianza y regresión múltiple con p; series de tiempo con remuestreo, estacionalidad y pronóstico con intervalo; lote geo (área/perímetro/centroide) y mapa IDW de suelos; caja de Tukey y barras agrupadas/PNG. Despacho explícito «ciencia-datos: …» o herramientas del modelo analizar_tabla/prueba_estadistica/serie_tiempo/geo_finca/graficar_datos con adjuntos.
- **Cómo se invoca:** En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.
- **Pídela así (ejemplos vivos del catálogo):**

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

- **Entradas (slots declarados):** `datos` (lista, requerido): grupos o pares fecha=valor completos tras «ciencia-datos:»; `prueba` (texto, opcional): t, anova, chi-cuadrado, regresión, serie, caja o lote
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** solo reclama el prefijo explícito con datos completos; charla sobre estadística es conversación; listas y archivos acotados en el cableado; resumen nunca volcado
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo bajo · idempotente

### Despachador del catálogo maestro de 120

<a id="herramienta-catalogo-maestro-120"></a>

#### `catalogo-maestro-120`

- **Alias:** catalogo-120, herramientas 120
- **Qué hace:** 120 herramientas deterministas en Go en 12 familias (contexto, decisión, búsqueda local, código, datos, documentos, tiempo, finanzas, salud referencia, viajes, aprendizaje, seguridad), despacho por nombre explícito «nombre: datos», 0 tokens. Escribe «catalogo-120» para la lista completa.
- **Cómo se invoca:** Escribe «catalogo-120» para la lista viva completa; cada herramienta del maestro se invoca por su nombre explícito «nombre: datos» (ver la sección del catálogo maestro más abajo).
- **Pídela así (ejemplos vivos del catálogo):**

  ```
  catalogo-120
  ```

  ```
  matriz-decision-ponderada: pesos=0.6,0.4 | A:9,6 | B:7,10
  ```

- **Entradas (slots declarados):** `nombre` (texto, requerido): nombre explícito de la herramienta; `datos` (texto, requerido): datos tras «nombre:»
- **Salida:** respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Precondiciones declaradas:** despacho solo por nombre explícito; sin nombre no secuestra
- **Límites:** 0 tokens · sin red (offline) · entrada ≤8.000 runas · riesgo medio · no idempotente declarada

## Fichas: catálogo maestro de 120

### 1. Contexto, Memoria y Ahorro de Tokens

<a id="maestro-compresor-extractivo"></a>

#### `compresor-extractivo`

- **Familia:** 1. Contexto, Memoria y Ahorro de Tokens · #1
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** compresor extractivo (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  compresor-extractivo: max=80 | El café subió 12 por ciento en Sevilla. La roya bajó. Se decidió fertilizar 200 kilos por hectárea en enero.
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-deduplicador-contexto"></a>

#### `deduplicador-contexto`

- **Familia:** 1. Contexto, Memoria y Ahorro de Tokens · #2
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** deduplicador contexto (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  deduplicador-contexto: uno
  dos
  uno
  tres
  dos
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-chunker-estructurado"></a>

#### `chunker-estructurado`

- **Familia:** 1. Contexto, Memoria y Ahorro de Tokens · #3
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** chunker estructurado (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  chunker-estructurado: max=40 | # Título
  Primera oración larga de prueba. Segunda oración también larga. Tercera oración final.
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-presupuesto-prompt"></a>

#### `presupuesto-prompt`

- **Familia:** 1. Contexto, Memoria y Ahorro de Tokens · #4
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** presupuesto prompt (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  presupuesto-prompt: max=60 | sistema=Reglas cortas | pregunta=¿Cuánto cuesta? | evidencia=Precio 100 y precio 200 con detalle largo
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-detector-redundancia-hilo"></a>

#### `detector-redundancia-hilo`

- **Familia:** 1. Contexto, Memoria y Ahorro de Tokens · #5
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** detector redundancia hilo (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  detector-redundancia-hilo: precio del café hoy || precio del café hoy | clima en Sevilla
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-extractor-hechos-clave"></a>

#### `extractor-hechos-clave`

- **Familia:** 1. Contexto, Memoria y Ahorro de Tokens · #6
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** extractor hechos clave (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  extractor-hechos-clave: Se aprobó el presupuesto de 5000000 el 2026-12-15. Texto sin datos. No se enviará sin firma.
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-mapeador-referencias"></a>

#### `mapeador-referencias`

- **Familia:** 1. Contexto, Memoria y Ahorro de Tokens · #7
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** mapeador referencias (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  mapeador-referencias: punto 2 || alfa | beta | gamma
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-puntuador-relevancia-bm25"></a>

#### `puntuador-relevancia-bm25`

- **Familia:** 1. Contexto, Memoria y Ahorro de Tokens · #8
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** puntuador relevancia bm25 (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  puntuador-relevancia-bm25: fertilización café || la fertilización del café con humato | el clima y la lluvia | café café café
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-empaquetador-evidencia"></a>

#### `empaquetador-evidencia`

- **Familia:** 1. Contexto, Memoria y Ahorro de Tokens · #9
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** empaquetador evidencia (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  empaquetador-evidencia: Fuente uno verificada | Fuente dos verificada
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-auditor-gasto-sesion"></a>

#### `auditor-gasto-sesion`

- **Familia:** 1. Contexto, Memoria y Ahorro de Tokens · #10
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** auditor gasto sesion (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  auditor-gasto-sesion: locales=18, llm=2, tokens=750
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

### 2. Razonamiento Lógico, Reglas y Decisión

<a id="maestro-evaluador-reglas"></a>

#### `evaluador-reglas`

- **Familia:** 2. Razonamiento Lógico, Reglas y Decisión · #11
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** evaluador reglas (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  evaluador-reglas: edad>=18 && saldo>100 | edad=25, saldo=300
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-matriz-decision-ponderada"></a>

#### `matriz-decision-ponderada`

- **Familia:** 2. Razonamiento Lógico, Reglas y Decisión · #12
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** matriz decision ponderada (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  matriz-decision-ponderada: pesos=0.6,0.4 | A:9,6 | B:7,10
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-arbol-clasificacion-reglas"></a>

#### `arbol-clasificacion-reglas`

- **Familia:** 2. Razonamiento Lógico, Reglas y Decisión · #13
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** arbol clasificacion reglas (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  arbol-clasificacion-reglas: score>=80->Alto; score>=50->Medio; default->Bajo | score=65
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-verificador-consistencia-datos"></a>

#### `verificador-consistencia-datos`

- **Familia:** 2. Razonamiento Lógico, Reglas y Decisión · #14
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** verificador consistencia datos (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  verificador-consistencia-datos: subtotal=100, impuesto=19, total=119
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-probabilidad-riesgo"></a>

#### `calculadora-probabilidad-riesgo`

- **Familia:** 2. Razonamiento Lógico, Reglas y Decisión · #15
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora probabilidad riesgo (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-probabilidad-riesgo: p=0.2, impacto=50000, n=5
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-simulador-escenarios-parametrico"></a>

#### `simulador-escenarios-parametrico`

- **Familia:** 2. Razonamiento Lógico, Reglas y Decisión · #16
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** simulador escenarios parametrico (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  simulador-escenarios-parametrico: base=1000, pesimista=-15%, optimista=25%
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-resolutor-restricciones-lineales"></a>

#### `resolutor-restricciones-lineales`

- **Familia:** 2. Razonamiento Lógico, Reglas y Decisión · #17
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** resolutor restricciones lineales (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  resolutor-restricciones-lineales: total=1000 | A:300..500 | B:400..700
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-detector-anomalias-reglas"></a>

#### `detector-anomalias-reglas`

- **Familia:** 2. Razonamiento Lógico, Reglas y Decisión · #18
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** detector anomalias reglas (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  detector-anomalias-reglas: 10, 11, 10, 95, 11
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-generador-checklist-reglas"></a>

#### `generador-checklist-reglas`

- **Familia:** 2. Razonamiento Lógico, Reglas y Decisión · #19
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** generador checklist reglas (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  generador-checklist-reglas: revisar datos; firmar; enviar
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-bayes-discreta"></a>

#### `calculadora-bayes-discreta`

- **Familia:** 2. Razonamiento Lógico, Reglas y Decisión · #20
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora bayes discreta (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-bayes-discreta: prior=0.1, sensibilidad=0.9, especificidad=0.95
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

### 3. Búsqueda Local, Indexación y Recuperación

<a id="maestro-buscador-exacto-literal"></a>

#### `buscador-exacto-literal`

- **Familia:** 3. Búsqueda Local, Indexación y Recuperación · #21
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** buscador exacto literal (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  buscador-exacto-literal: café || línea sin nada
  el café de Sevilla
  otra línea
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-buscador-fuzzy-edicion"></a>

#### `buscador-fuzzy-edicion`

- **Familia:** 3. Búsqueda Local, Indexación y Recuperación · #22
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** buscador fuzzy edicion (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  buscador-fuzzy-edicion: cafe || café | casa | cafeto | perro
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-indice-invertido-local"></a>

#### `indice-invertido-local`

- **Familia:** 3. Búsqueda Local, Indexación y Recuperación · #23
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** indice invertido local (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  indice-invertido-local: el café crece | la roya ataca el café
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-extractor-secciones-markdown"></a>

#### `extractor-secciones-markdown`

- **Familia:** 3. Búsqueda Local, Indexación y Recuperación · #24
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** extractor secciones markdown (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  extractor-secciones-markdown: # Intro
  Texto
  ## Método
  Más texto
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-extractor-bloques-codigo"></a>

#### `extractor-bloques-codigo`

- **Familia:** 3. Búsqueda Local, Indexación y Recuperación · #25
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** extractor bloques codigo (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ````
  extractor-bloques-codigo: ```go
  func main(){}
  ```
  texto
  ```python
  print(1)
  ```
  ````

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-buscador-logs-estructurado"></a>

#### `buscador-logs-estructurado`

- **Familia:** 3. Búsqueda Local, Indexación y Recuperación · #26
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** buscador logs estructurado (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  buscador-logs-estructurado: nivel=ERROR | 2026-12-15 INFO ok
  2026-12-15 ERROR fallo
  2026-12-15 WARN aviso
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-correlacionador-eventos"></a>

#### `correlacionador-eventos`

- **Familia:** 3. Búsqueda Local, Indexación y Recuperación · #27
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** correlacionador eventos (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  correlacionador-eventos: 09:01 login
  09:01 pago
  09:02 login
  10:00 pago
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-comparador-indices-documentales"></a>

#### `comparador-indices-documentales`

- **Familia:** 3. Búsqueda Local, Indexación y Recuperación · #28
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** comparador indices documentales (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  comparador-indices-documentales: café, roya, suelo || café, clima, suelo
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-buscador-similitud-coseno-local"></a>

#### `buscador-similitud-coseno-local`

- **Familia:** 3. Búsqueda Local, Indexación y Recuperación · #29
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** buscador similitud coseno local (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  buscador-similitud-coseno-local: fertilización café || fertilización del café | lluvia y clima
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-extractor-tablas-markdown"></a>

#### `extractor-tablas-markdown`

- **Familia:** 3. Búsqueda Local, Indexación y Recuperación · #30
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** extractor tablas markdown (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  extractor-tablas-markdown: | Nombre | Valor |
  |---|---|
  | café | 10 |
  | roya | 3 |
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

### 4. Código, Configuración, Repositorios y DevOps

<a id="maestro-analizador-go-ast-ligero"></a>

#### `analizador-go-ast-ligero`

- **Familia:** 4. Código, Configuración, Repositorios y DevOps · #31
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** analizador go ast ligero (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  analizador-go-ast-ligero: package main
  import "fmt"
  type T struct{}
  func main(){ fmt.Println(1) }
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-detector-secretos-locales"></a>

#### `detector-secretos-locales`

- **Familia:** 4. Código, Configuración, Repositorios y DevOps · #32
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** detector secretos locales (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  detector-secretos-locales: clave = "sk-1234567890abcdef1234567890" 
  normal = 1
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-analizador-env-config"></a>

#### `analizador-env-config`

- **Familia:** 4. Código, Configuración, Repositorios y DevOps · #33
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** analizador env config (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  analizador-env-config: API_KEY=secreto
  VACIA=
  API_KEY=otro
  MODO=prod
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-lector-git-estado-local"></a>

#### `lector-git-estado-local`

- **Familia:** 4. Código, Configuración, Repositorios y DevOps · #34
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** lector git estado local (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  lector-git-estado-local:  M archivo.go
  ?? nuevo.txt
  A  listo.go
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-contador-complejidad-archivo"></a>

#### `contador-complejidad-archivo`

- **Familia:** 4. Código, Configuración, Repositorios y DevOps · #35
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** contador complejidad archivo (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  contador-complejidad-archivo: func a(){
   if x { return }
   for i:=0;i<3;i++ {}
  }
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-verificador-enlaces-locales"></a>

#### `verificador-enlaces-locales`

- **Familia:** 4. Código, Configuración, Repositorios y DevOps · #36
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** verificador enlaces locales (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  verificador-enlaces-locales: [local](docs/guia.md) y [web](https://example.com) y [mal](../fuera.md)
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-formateador-tablas-markdown"></a>

#### `formateador-tablas-markdown`

- **Familia:** 4. Código, Configuración, Repositorios y DevOps · #37
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** formateador tablas markdown (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  formateador-tablas-markdown: | Nombre | Valor |
  | café | 10 |
  | roya | 300 |
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-extractor-endpoints-rutas"></a>

#### `extractor-endpoints-rutas`

- **Familia:** 4. Código, Configuración, Repositorios y DevOps · #38
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** extractor endpoints rutas (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  extractor-endpoints-rutas: GET /api/cafe
  router.POST("/api/pago", handler)
  app.get('/salud')
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-comparador-esquemas-json"></a>

#### `comparador-esquemas-json`

- **Familia:** 4. Código, Configuración, Repositorios y DevOps · #39
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** comparador esquemas json (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  comparador-esquemas-json: {"a":1,"b":"x"} || {"a":2,"c":true}
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-generador-changelog-convencional"></a>

#### `generador-changelog-convencional`

- **Familia:** 4. Código, Configuración, Repositorios y DevOps · #40
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** generador changelog convencional (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  generador-changelog-convencional: feat: nueva herramienta
  fix: corrige cálculo
  docs: actualiza guía
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

### 5. Datos, Gráficos, Series y Análisis Cuantitativo

<a id="maestro-suavizador-series"></a>

#### `suavizador-series`

- **Familia:** 5. Datos, Gráficos, Series y Análisis Cuantitativo · #41
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** suavizador series (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  suavizador-series: ventana=3 | 10, 12, 14, 16, 18
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-detector-cambios-tendencia"></a>

#### `detector-cambios-tendencia`

- **Familia:** 5. Datos, Gráficos, Series y Análisis Cuantitativo · #42
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** detector cambios tendencia (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  detector-cambios-tendencia: 10, 12, 14, 20, 26, 32
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-correlacion-regresion"></a>

#### `calculadora-correlacion-regresion`

- **Familia:** 5. Datos, Gráficos, Series y Análisis Cuantitativo · #43
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora correlacion regresion (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-correlacion-regresion: x=1200,1400,1600 | y=18,22,27 | predecir=1700
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-normalizador-escalas"></a>

#### `normalizador-escalas`

- **Familia:** 5. Datos, Gráficos, Series y Análisis Cuantitativo · #44
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** normalizador escalas (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  normalizador-escalas: 10, 20, 30, 40
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-pivotador-rapido-csv"></a>

#### `pivotador-rapido-csv`

- **Familia:** 5. Datos, Gráficos, Series y Análisis Cuantitativo · #45
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** pivotador rapido csv (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  pivotador-rapido-csv: finca,valor
  A,10
  B,5
  A,7
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-detector-duplicados-aproximados"></a>

#### `detector-duplicados-aproximados`

- **Familia:** 5. Datos, Gráficos, Series y Análisis Cuantitativo · #46
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** detector duplicados aproximados (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  detector-duplicados-aproximados: Informe café 2026
  informe cafe 2026
  otro tema
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-generador-histograma-ascii"></a>

#### `generador-histograma-ascii`

- **Familia:** 5. Datos, Gráficos, Series y Análisis Cuantitativo · #47
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** generador histograma ascii (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  generador-histograma-ascii: bins=4 | 1,2,2,3,4,5,6,9
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-intervalos-confianza"></a>

#### `calculadora-intervalos-confianza`

- **Familia:** 5. Datos, Gráficos, Series y Análisis Cuantitativo · #48
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora intervalos confianza (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-intervalos-confianza: 10, 12, 14, 16, 18
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-conversor-coordenadas-geo"></a>

#### `conversor-coordenadas-geo`

- **Familia:** 5. Datos, Gráficos, Series y Análisis Cuantitativo · #49
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** conversor coordenadas geo (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  conversor-coordenadas-geo: 4.2699, -75.9
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-interpolacion-lineal"></a>

#### `calculadora-interpolacion-lineal`

- **Familia:** 5. Datos, Gráficos, Series y Análisis Cuantitativo · #50
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora interpolacion lineal (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-interpolacion-lineal: x0=0, y0=10, x1=10, y1=30, x=4
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

### 6. Documentos, Redacción Técnica y Citación

<a id="maestro-contador-terminos-frecuentes"></a>

#### `contador-terminos-frecuentes`

- **Familia:** 6. Documentos, Redacción Técnica y Citación · #51
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** contador terminos frecuentes (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  contador-terminos-frecuentes: café café roya café suelo roya
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-detector-frases-largas-pasivas"></a>

#### `detector-frases-largas-pasivas`

- **Familia:** 6. Documentos, Redacción Técnica y Citación · #52
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** detector frases largas pasivas (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  detector-frases-largas-pasivas: Esta es una frase muy larga que sigue y sigue con muchas palabras para superar el límite recomendado de lectura clara en documentos técnicos de la finca. El informe fue revisado.
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-generador-indice-automatico"></a>

#### `generador-indice-automatico`

- **Familia:** 6. Documentos, Redacción Técnica y Citación · #53
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** generador indice automatico (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  generador-indice-automatico: # Introducción
  Texto
  ## Método
  ## Resultados
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-verificador-citas-referencias"></a>

#### `verificador-citas-referencias`

- **Familia:** 6. Documentos, Redacción Técnica y Citación · #54
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** verificador citas referencias (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  verificador-citas-referencias: Según Pérez (2020) y [2] el café responde.
  Referencias:
  Pérez (2020) Café.
  [1] Otro estudio.
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-formateador-bibliografia"></a>

#### `formateador-bibliografia`

- **Familia:** 6. Documentos, Redacción Técnica y Citación · #55
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** formateador bibliografia (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  formateador-bibliografia: Tabares Franco|2026|Ácidos húmicos en Colombia|Zenodo
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-limpiador-markdown-pegado"></a>

#### `limpiador-markdown-pegado`

- **Familia:** 6. Documentos, Redacción Técnica y Citación · #56
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** limpiador markdown pegado (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  limpiador-markdown-pegado: <p>Hola</p> [enlace](https://example.com/?utm_source=x&id=1)
  
  
  
  Texto
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-comparador-borradores-metricas"></a>

#### `comparador-borradores-metricas`

- **Familia:** 6. Documentos, Redacción Técnica y Citación · #57
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** comparador borradores metricas (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  comparador-borradores-metricas: El café crece bien en Sevilla con buen suelo. || El café crece en Sevilla. La roya preocupa.
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-extractor-glosario-terminos"></a>

#### `extractor-glosario-terminos`

- **Familia:** 6. Documentos, Redacción Técnica y Citación · #58
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** extractor glosario terminos (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  extractor-glosario-terminos: humato: sustancia orgánica
  roya: enfermedad foliar
  café: cultivo
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-generador-resumen-ejecutivo-estructurado"></a>

#### `generador-resumen-ejecutivo-estructurado`

- **Familia:** 6. Documentos, Redacción Técnica y Citación · #59
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** generador resumen ejecutivo estructurado (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  generador-resumen-ejecutivo-estructurado: Se decidió fertilizar en enero con 200 kilos. El presupuesto es 5000000. La roya bajó 12 por ciento.
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-contador-silabas-fonetica"></a>

#### `contador-silabas-fonetica`

- **Familia:** 6. Documentos, Redacción Técnica y Citación · #60
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** contador silabas fonetica (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  contador-silabas-fonetica: café fertilización Sevilla
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

### 7. Tiempo, Agenda, Tareas y Ventanas Operativas

<a id="maestro-planificador-bloques-tiempo"></a>

#### `planificador-bloques-tiempo`

- **Familia:** 7. Tiempo, Agenda, Tareas y Ventanas Operativas · #61
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** planificador bloques tiempo (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  planificador-bloques-tiempo: inicio=08:00 | revisar:60 | llamada:30 | informe:90
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-detector-conflictos-agenda"></a>

#### `detector-conflictos-agenda`

- **Familia:** 7. Tiempo, Agenda, Tareas y Ventanas Operativas · #62
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** detector conflictos agenda (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  detector-conflictos-agenda: reunión 09:00-10:00 | visita 09:30-11:00 | almuerzo 12:00-13:00
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-cuenta-regresiva"></a>

#### `calculadora-cuenta-regresiva`

- **Familia:** 7. Tiempo, Agenda, Tareas y Ventanas Operativas · #63
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora cuenta regresiva (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-cuenta-regresiva: desde=2026-12-15, hasta=2026-12-25
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-programador-recurrencias"></a>

#### `programador-recurrencias`

- **Familia:** 7. Tiempo, Agenda, Tareas y Ventanas Operativas · #64
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** programador recurrencias (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  programador-recurrencias: inicio=2026-12-15, cada=7, veces=4
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-rastreador-rachas-habitos"></a>

#### `rastreador-rachas-habitos`

- **Familia:** 7. Tiempo, Agenda, Tareas y Ventanas Operativas · #65
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** rastreador rachas habitos (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  rastreador-rachas-habitos: 1,1,0,1,1,1,0,1
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-horas-efectivas"></a>

#### `calculadora-horas-efectivas`

- **Familia:** 7. Tiempo, Agenda, Tareas y Ventanas Operativas · #66
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora horas efectivas (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-horas-efectivas: inicio=08:00, fin=17:00, pausa=60
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-convertidor-cron-legible"></a>

#### `convertidor-cron-legible`

- **Familia:** 7. Tiempo, Agenda, Tareas y Ventanas Operativas · #67
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** convertidor cron legible (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  convertidor-cron-legible: 0 7 * * 1-5
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-ventanas-sla"></a>

#### `calculadora-ventanas-sla`

- **Familia:** 7. Tiempo, Agenda, Tareas y Ventanas Operativas · #68
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora ventanas sla (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-ventanas-sla: inicio=2026-12-15 08:00, horas=24, ahora=2026-12-15 20:00
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-edad-exacta"></a>

#### `calculadora-edad-exacta`

- **Familia:** 7. Tiempo, Agenda, Tareas y Ventanas Operativas · #69
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora edad exacta (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-edad-exacta: nacimiento=1990-05-10, hasta=2026-12-15
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-conversor-unidades-tiempo"></a>

#### `conversor-unidades-tiempo`

- **Familia:** 7. Tiempo, Agenda, Tareas y Ventanas Operativas · #70
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** conversor unidades tiempo (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  conversor-unidades-tiempo: valor=2, desde=horas, hasta=minutos
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

### 8. Finanzas Personales, Presupuestos e Impuestos

<a id="maestro-calculadora-cuota-prestamo"></a>

#### `calculadora-cuota-prestamo`

- **Familia:** 8. Finanzas Personales, Presupuestos e Impuestos · #71
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora cuota prestamo (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-cuota-prestamo: monto=18000000, tasa=1.4%, meses=36
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-simulador-ahorro-meta"></a>

#### `simulador-ahorro-meta`

- **Familia:** 8. Finanzas Personales, Presupuestos e Impuestos · #72
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** simulador ahorro meta (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  simulador-ahorro-meta: meta=10000000, inicial=1000000, aporte=500000, tasa=0.5%
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-impuestos-iva-retencion"></a>

#### `calculadora-impuestos-iva-retencion`

- **Familia:** 8. Finanzas Personales, Presupuestos e Impuestos · #73
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora impuestos iva retencion (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-impuestos-iva-retencion: base=100000, iva=19%, retencion=2.5%
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-divisor-cuentas-gastos"></a>

#### `divisor-cuentas-gastos`

- **Familia:** 8. Finanzas Personales, Presupuestos e Impuestos · #74
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** divisor cuentas gastos (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  divisor-cuentas-gastos: total=90000, personas=3
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-conversor-moneda-tasa-fija"></a>

#### `conversor-moneda-tasa-fija`

- **Familia:** 8. Finanzas Personales, Presupuestos e Impuestos · #75
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** conversor moneda tasa fija (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  conversor-moneda-tasa-fija: monto=100, tasa=4000
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-depreciacion-activos"></a>

#### `calculadora-depreciacion-activos`

- **Familia:** 8. Finanzas Personales, Presupuestos e Impuestos · #76
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora depreciacion activos (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-depreciacion-activos: costo=10000000, residual=1000000, vida=5, anos=2
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-punto-equilibrio-negocio"></a>

#### `calculadora-punto-equilibrio-negocio`

- **Familia:** 8. Finanzas Personales, Presupuestos e Impuestos · #77
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora punto equilibrio negocio (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-punto-equilibrio-negocio: fijos=5000000, precio=20000, variable=12000
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-inflacion-poder-adquisitivo"></a>

#### `calculadora-inflacion-poder-adquisitivo`

- **Familia:** 8. Finanzas Personales, Presupuestos e Impuestos · #78
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora inflacion poder adquisitivo (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-inflacion-poder-adquisitivo: monto=1000000, anos=5, inflacion=6%
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-descuentos-encadenados"></a>

#### `calculadora-descuentos-encadenados`

- **Familia:** 8. Finanzas Personales, Presupuestos e Impuestos · #79
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora descuentos encadenados (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-descuentos-encadenados: precio=100000, descuentos=10%,20%
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-rentabilidad-inversion"></a>

#### `calculadora-rentabilidad-inversion`

- **Familia:** 8. Finanzas Personales, Presupuestos e Impuestos · #80
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora rentabilidad inversion (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-rentabilidad-inversion: inicial=1000000, final=1500000, anos=3
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

### 9. Salud, Bienestar y Actividad Física (No Médico)

<a id="maestro-calculadora-ritmo-entrenamiento"></a>

#### `calculadora-ritmo-entrenamiento`

- **Familia:** 9. Salud, Bienestar y Actividad Física (No Médico) · #81
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora ritmo entrenamiento (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-ritmo-entrenamiento: distancia=10, tiempo=50
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-volumen-carga-entrenamiento"></a>

#### `calculadora-volumen-carga-entrenamiento`

- **Familia:** 9. Salud, Bienestar y Actividad Física (No Médico) · #82
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora volumen carga entrenamiento (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-volumen-carga-entrenamiento: series=4, repeticiones=10, peso=60
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-hidratacion-base"></a>

#### `calculadora-hidratacion-base`

- **Familia:** 9. Salud, Bienestar y Actividad Física (No Médico) · #83
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora hidratacion base (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-hidratacion-base: peso=70, actividad=60
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-macros-porcion"></a>

#### `calculadora-macros-porcion`

- **Familia:** 9. Salud, Bienestar y Actividad Física (No Médico) · #84
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora macros porcion (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-macros-porcion: calorias=2000, proteina=30%, carbohidratos=40%, grasa=30%
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-zonas-frecuencia-base"></a>

#### `calculadora-zonas-frecuencia-base`

- **Familia:** 9. Salud, Bienestar y Actividad Física (No Médico) · #85
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora zonas frecuencia base (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-zonas-frecuencia-base: edad=40
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-sueno-ciclos"></a>

#### `calculadora-sueno-ciclos`

- **Familia:** 9. Salud, Bienestar y Actividad Física (No Médico) · #86
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora sueno ciclos (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-sueno-ciclos: despertar=06:00
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-indice-masa-referencia"></a>

#### `calculadora-indice-masa-referencia`

- **Familia:** 9. Salud, Bienestar y Actividad Física (No Médico) · #87
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora indice masa referencia (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-indice-masa-referencia: peso=70, altura=1.75
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-gasto-energetico-formula"></a>

#### `calculadora-gasto-energetico-formula`

- **Familia:** 9. Salud, Bienestar y Actividad Física (No Médico) · #88
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora gasto energetico formula (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-gasto-energetico-formula: peso=70, altura=175, edad=40, sexo=hombre, actividad=1.55
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-porcentaje-grasa-referencia"></a>

#### `calculadora-porcentaje-grasa-referencia`

- **Familia:** 9. Salud, Bienestar y Actividad Física (No Médico) · #89
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora porcentaje grasa referencia (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-porcentaje-grasa-referencia: cintura=85, cuello=38, altura=175, sexo=hombre
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-calorias-actividad-met"></a>

#### `calculadora-calorias-actividad-met`

- **Familia:** 9. Salud, Bienestar y Actividad Física (No Médico) · #90
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora calorias actividad met (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-calorias-actividad-met: met=8, peso=70, minutos=30
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

### 10. Viajes, Logística, Rutas y Movilidad

<a id="maestro-calculadora-tiempo-viaje-eta"></a>

#### `calculadora-tiempo-viaje-eta`

- **Familia:** 10. Viajes, Logística, Rutas y Movilidad · #91
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora tiempo viaje eta (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-tiempo-viaje-eta: distancia=120, velocidad=60, salida=08:00
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-consumo-combustible"></a>

#### `calculadora-consumo-combustible`

- **Familia:** 10. Viajes, Logística, Rutas y Movilidad · #92
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora consumo combustible (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-consumo-combustible: distancia=300, consumo=8, precio=16000
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-planificador-itinerario-dias"></a>

#### `planificador-itinerario-dias`

- **Familia:** 10. Viajes, Logística, Rutas y Movilidad · #93
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** planificador itinerario dias (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  planificador-itinerario-dias: dias=3 | museo | finca | río | mercado
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-peso-equipaje"></a>

#### `calculadora-peso-equipaje`

- **Familia:** 10. Viajes, Logística, Rutas y Movilidad · #94
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora peso equipaje (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-peso-equipaje: limite=23 | ropa:10 | libros:5 | equipo:9
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-conversor-tallas-medidas-viaje"></a>

#### `conversor-tallas-medidas-viaje`

- **Familia:** 10. Viajes, Logística, Rutas y Movilidad · #95
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** conversor tallas medidas viaje (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  conversor-tallas-medidas-viaje: valor=180, desde=cm, hasta=pulgadas
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-presupuesto-viaje"></a>

#### `calculadora-presupuesto-viaje`

- **Familia:** 10. Viajes, Logística, Rutas y Movilidad · #96
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora presupuesto viaje (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-presupuesto-viaje: dias=3, personas=2, transporte=300000, hospedaje=200000, comida=100000, actividades=50000
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-generador-lista-equipaje"></a>

#### `generador-lista-equipaje`

- **Familia:** 10. Viajes, Logística, Rutas y Movilidad · #97
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** generador lista equipaje (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  generador-lista-equipaje: destino=Sevilla, dias=3, clima=lluvia
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-capacidad-carga-vehiculo"></a>

#### `calculadora-capacidad-carga-vehiculo`

- **Familia:** 10. Viajes, Logística, Rutas y Movilidad · #98
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora capacidad carga vehiculo (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-capacidad-carga-vehiculo: capacidad=1000, pasajeros=4, peso_pasajero=75, carga=400
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-rendimiento-flota"></a>

#### `calculadora-rendimiento-flota`

- **Familia:** 10. Viajes, Logística, Rutas y Movilidad · #99
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora rendimiento flota (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-rendimiento-flota: A:300,24 | B:200,20
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-tarifa-trayecto"></a>

#### `calculadora-tarifa-trayecto`

- **Familia:** 10. Viajes, Logística, Rutas y Movilidad · #100
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora tarifa trayecto (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-tarifa-trayecto: base=5000, km=12, tarifa_km=1500, minutos=20, tarifa_minuto=300
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

### 11. Aprendizaje, Estudio y Memoria Activa

<a id="maestro-generador-tarjetas-repaso-leitner"></a>

#### `generador-tarjetas-repaso-leitner`

- **Familia:** 11. Aprendizaje, Estudio y Memoria Activa · #101
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** generador tarjetas repaso leitner (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  generador-tarjetas-repaso-leitner: humato=sustancia orgánica | roya=enfermedad foliar
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-retencion-repaso"></a>

#### `calculadora-retencion-repaso`

- **Familia:** 11. Aprendizaje, Estudio y Memoria Activa · #102
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora retencion repaso (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-retencion-repaso: dias=7, estabilidad=10
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-analizador-vocabulario-texto"></a>

#### `analizador-vocabulario-texto`

- **Familia:** 11. Aprendizaje, Estudio y Memoria Activa · #103
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** analizador vocabulario texto (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  analizador-vocabulario-texto: café café roya suelo café clima
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-generador-esquema-estudio"></a>

#### `generador-esquema-estudio`

- **Familia:** 11. Aprendizaje, Estudio y Memoria Activa · #104
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** generador esquema estudio (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  generador-esquema-estudio: tema=fertilización | humato | dosis | medición
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-progreso-objetivos"></a>

#### `calculadora-progreso-objetivos`

- **Familia:** 11. Aprendizaje, Estudio y Memoria Activa · #105
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora progreso objetivos (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-progreso-objetivos: actual=75, meta=100
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-extractor-preguntas-definiciones"></a>

#### `extractor-preguntas-definiciones`

- **Familia:** 11. Aprendizaje, Estudio y Memoria Activa · #106
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** extractor preguntas definiciones (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  extractor-preguntas-definiciones: El humato es una sustancia orgánica. La roya es una enfermedad foliar.
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-comparador-listas-dominio"></a>

#### `comparador-listas-dominio`

- **Familia:** 11. Aprendizaje, Estudio y Memoria Activa · #107
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** comparador listas dominio (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  comparador-listas-dominio: sé: café, roya, suelo || quiero: café, dosis, medición
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-calculadora-ponderacion-calificaciones"></a>

#### `calculadora-ponderacion-calificaciones`

- **Familia:** 11. Aprendizaje, Estudio y Memoria Activa · #108
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** calculadora ponderacion calificaciones (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  calculadora-ponderacion-calificaciones: notas=4,5,3 | pesos=30%,40%,30%
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-organizador-fuentes-estudio"></a>

#### `organizador-fuentes-estudio`

- **Familia:** 11. Aprendizaje, Estudio y Memoria Activa · #109
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** organizador fuentes estudio (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  organizador-fuentes-estudio: https://zenodo.org/records/1
  https://example.com/articulo
  https://zenodo.org/records/1
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-generador-flashcards-tsv"></a>

#### `generador-flashcards-tsv`

- **Familia:** 11. Aprendizaje, Estudio y Memoria Activa · #110
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** generador flashcards tsv (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  generador-flashcards-tsv: humato=sustancia orgánica | roya=enfermedad foliar
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

### 12. Seguridad Local, Permisos, Auditoría y Resiliencia

<a id="maestro-verificador-permisos-ruta"></a>

#### `verificador-permisos-ruta`

- **Familia:** 12. Seguridad Local, Permisos, Auditoría y Resiliencia · #111
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** verificador permisos ruta (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  verificador-permisos-ruta: README.md
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-auditor-integridad-hashes"></a>

#### `auditor-integridad-hashes`

- **Familia:** 12. Seguridad Local, Permisos, Auditoría y Resiliencia · #112
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** auditor integridad hashes (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  auditor-integridad-hashes: texto=hola | esperado=2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-sanitizador-entradas-texto"></a>

#### `sanitizador-entradas-texto`

- **Familia:** 12. Seguridad Local, Permisos, Auditoría y Resiliencia · #113
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** sanitizador entradas texto (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  sanitizador-entradas-texto: <script>alert(1)</script> Hola   mundo
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-verificador-rate-limit-local"></a>

#### `verificador-rate-limit-local`

- **Familia:** 12. Seguridad Local, Permisos, Auditoría y Resiliencia · #114
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** verificador rate limit local (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  verificador-rate-limit-local: limite=3, ventana=60, eventos=0,10,20,30
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-registrador-auditoria-jsonl"></a>

#### `registrador-auditoria-jsonl`

- **Familia:** 12. Seguridad Local, Permisos, Auditoría y Resiliencia · #115
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** registrador auditoria jsonl (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  registrador-auditoria-jsonl: evento=prueba, fecha=2026-12-15T08:00:00Z, prev=abc
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-verificador-circuit-breaker"></a>

#### `verificador-circuit-breaker`

- **Familia:** 12. Seguridad Local, Permisos, Auditoría y Resiliencia · #116
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** verificador circuit breaker (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  verificador-circuit-breaker: fallos=6, umbral=5, exitos=0
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-validador-estructura-respuesta"></a>

#### `validador-estructura-respuesta`

- **Familia:** 12. Seguridad Local, Permisos, Auditoría y Resiliencia · #117
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** validador estructura respuesta (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  validador-estructura-respuesta: requeridos=nombre,total | {"nombre":"café","total":10}
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-generador-respaldo-manifiesto"></a>

#### `generador-respaldo-manifiesto`

- **Familia:** 12. Seguridad Local, Permisos, Auditoría y Resiliencia · #118
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** generador respaldo manifiesto (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  generador-respaldo-manifiesto: a.txt|100|abc123
  b.txt|200|def456
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-diagnostico-entorno-go"></a>

#### `diagnostico-entorno-go`

- **Familia:** 12. Seguridad Local, Permisos, Auditoría y Resiliencia · #119
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** diagnostico entorno go (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  diagnostico-entorno-go: entorno
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

<a id="maestro-auditor-politica-seguridad"></a>

#### `auditor-politica-seguridad`

- **Familia:** 12. Seguridad Local, Permisos, Auditoría y Resiliencia · #120
- **Alias:** ninguno declarado; despacho solo por este nombre explícito
- **Qué hace:** auditor politica seguridad (determinista, 0 tokens) (resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).
- **Cómo se invoca:** Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.
- **Pídela así (ejemplo vivo del catálogo):**

  ```
  auditor-politica-seguridad: shell=false, cookies=false, secretos=false, https=true, permisos=allowlist
  ```

- **Entradas:** los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.
- **Salida:** respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.
- **Límites:** 0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.

