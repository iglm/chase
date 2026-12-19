# Chase 0.20 — Modelo primero para pensar, local primero para ejecutar

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## Doctrina

**Modelo primero para pensar. Local primero para ejecutar. Reglas
para proteger. Caché para ahorrar. Modelo para verificar.**

Chase no debe ahorrar tokens pensando menos; debe ahorrar tokens
ejecutando localmente todo lo que no requiere inteligencia. La
estrategia de herramientas locales primero falló en uso real: una
grosería incidental secuestró una pregunta técnica y un
interrogativo mandó conversación al buscador. Desde la 0.20 ningún
router semántico local clasifica intención antes que el modelo.

## Runtime

Superadas las reglas que protegen (integridad, peligro,
permisos) y fuera de la lista blanca cerrada exacta —aritmética
pura, DOI solo, fecha ISO, conversión con unidades, comando
explícito e imperativos locales exactos como anotar, agenda,
backup o programar con hora—, el modelo configurado recibe
primero el turno con contexto compacto y catálogo de máximo 12
herramientas candidatas. Según su criterio conversa, invoca
manos locales o web, combina varias lecturas independientes en
paralelo o descubre herramientas especializadas, y sintetiza
siempre la respuesta final. Tool calling nativo OpenAI-compatible
cuando el proveedor lo soporta, con el mismo contrato JSON
validado por Go como respaldo. Observaciones cercadas como dato,
compactadas y redactadas; escrituras en serie; presupuesto y
plazo por turno; si el modelo o el presupuesto fallan, el
respaldo local responde declarado, sin fingir inteligencia.

El paquete `internal/missionruntime` aporta estados explícitos de
misión con transiciones guardadas, traza por etapas
(`USER_MESSAGE` a `TRACE_AND_LEARN`), texto crudo verbatim
protegido con hash, fast-path de cinco condiciones, manifiesto
único con riesgo 0–4, coste, timeout, idempotencia, paralelismo
y caché TTL por tipo, aprobación reanudable atada por hash de un
solo uso, ledger de idempotencia, cuota por tarea con tope duro
y coste por tarea terminada, memoria por capas con procedencia,
contradicciones por autoridad, borrado real con lápida y
presupuesto de contexto, almacén de evidencia con citas
validadas, escalera de coste web, clasificación de bloqueos sin
evasión y suite común de evaluación.

## Roadmap gobernante

El plan consolidado de mejora (26 páginas) manda como roadmap
fases 0–9 condicional al inventario, contrastado contra el repo
real: el propio plan declara que no inspeccionó Chase y que
router/enjambre y API v0.38.0 son no probado declarado. La 0.20
ejecuta fase 0 (inventario y línea base) y fase 1 (runtime
modelo-primero) con piezas de fases 2, 3, 6 y 11 en el paquete
de misión. Enjambre visible solo tras runtime, herramientas y
presupuesto sólidos. Sin paridad garantizada con ningún
referente y sin copiar implementaciones propietarias: solo
capacidades observables.

## Conservado

Correcciones 0.17 y 0.18 del caso FreeBSD, grosería incidental,
consulta limpia, relevancia y síntesis obligatoria; memoria
inmutable y carriles Telegram de la 0.19; lectura web legítima
de la 0.16; cinco capacidades locales de la 0.15.
