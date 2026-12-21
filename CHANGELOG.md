# Changelog — Chase

## [0.37] — Árbol reconciliado: oleadas 5-9, comandos, gestión, herramientas, /model pelado y Excel en un solo main

Reparación coordinada única: los frentes paralelos subieron desde bases viejas y main perdió las oleadas 5-9 dos veces. Se restaura el árbol completo sobre el HEAD vigente sin perder ningún frente y la versión crece coherente (dos frentes habían publicado «0.36»). Incluye las reparaciones del CI rojo 0.33: race de gestión entre clones, memoria que secuestraba el enjambre, ayuda sin sección swarm y batería contra red viva. Instaladores e ISO en espera de la palabra del dueño. Nota: [docs/version-0.37.md](docs/version-0.37.md)

## [0.36] — Excel de precios de raíz y HTTP 400 del modelo local reparado

Orden cerrada «crea un Excel de precios de X y mándamelo» ejecutada por Go antes que el modelo: reformulaciones por familia, lectura de páginas sin precio en el fragmento, precios reales con fuente y enlace, .xlsx adjunto con huecos declarados, nunca devolver la tarea (regresión exacta repuestos V-Strom 250). HTTP 400 del Qwen2.5 1.5B local: el motor arrancaba con contexto 2048 mientras el cliente paginaba para la ventana declarada por RAM (hasta 8192); ahora motor y declaración coinciden, el overflow de llama.cpp se reconoce para partir el presupuesto, no van tools nativas al motor local, el perfil local manda sobre turno fuerte y la escalación pagina a la ventana real. /status nombra el último fallo del principal. Instaladores e ISO en espera de la palabra del dueño. Nota: [docs/version-0.36.md](docs/version-0.36.md)

## [0.35] — /model acepta el número pelado: «42» cambia el modelo

Reparación del fallo vivo del 2026-12-20: /model listó 44 modelos y Lucas respondió solo «42», pero la elección pendiente solo la guardaba «cambia de modelo», no /model directo, y el número quedó sin reclamar. Ahora toda lista de modelos guarda la elección pendiente de esa sesión y el turno siguiente acepta el número pelado (diario), «fuerte 42» (fuerte) y el ID exacto pelado, aplicando en vivo y guardando en chase.env sin reiniciar; igual en listas auxiliares por clase. Sin lista pendiente un número suelto no se secuestra, otra sesión no reclama la elección y fuera de rango se dice el rango sin cambiar nada. Regresión exacta /model → 42. Nota: [docs/version-0.35.md](docs/version-0.35.md)





## [0.34] — /status y /restart reales y set completo de comandos

Registro central único de comandos (`internal/comandos`, patrón Hermes) que genera ayuda, menú de Telegram (`setMyCommands`), lista de WhatsApp y tarjetas/plantillas slash del desktop: 23 comandos (/help /commands /status /doctor /restart /new /compact /sessions /memory /tools /usage /stop /undo /export /logs /version /whoami /model /provider /api /cli /update /goal), órdenes cerradas también en palabras ordinarias a 0 tokens antes del modelo, sin secuestrar conversación. /restart se reinicia de verdad (exec mismo PID en Unix/Termux/systemd/Docker, spawn en Windows) con marca, persistencia de hilo/filita y aviso «ya volví» al mismo chat; «como reinicio chase» nunca más devuelve un tutorial. /status con salud probada: último fallo real del modelo, motor local sondeado, RAM, uptime, sesiones y canales; /doctor con sondas reales. Comandos de dueño con compuerta en Telegram/WhatsApp y silencio en grupo. Instaladores e ISO en espera de la palabra del dueño. Nota: [docs/version-0.34.md](docs/version-0.34.md)
## [0.33] — Herramientas locales fortalecidas: catálogo documentado, batería adversaria y descubrimiento

Inventario vivo verificado (128 entradas, 120 del maestro, 247 nombres invocables) y documentación herramienta por herramienta generada desde el catálogo real en [docs/herramientas-catalogo.md](docs/herramientas-catalogo.md) con generador reproducible y compuerta `-check`. Batería adversaria de 317 casos que cazó y reparó 3 defectos: mención conversacional con «del» secuestrada y «suma de voluntades» reclamada por la calculadora; signo negativo perdido en silencio en densidad/dosis; amplificación cuadrática al formatear JSON anidado, ahora con salida acotada y truncamiento declarado. Upgrade de descubrimiento a 0 tokens: «herramientas» da panorama por categorías sin volcar las 247, «ayuda <nombre>»/«cómo uso <nombre>» da la ficha, «busca herramienta <tema>» encuentra por tema y el typo cercano sugiere sin ejecutar. Instaladores e ISO en espera de la palabra del dueño. Nota: [docs/version-0.33.md](docs/version-0.33.md)

## [0.32] — Gestión general: contabilidad, notas y caficultores

Contabilidad de finca o cualquier negocio, notas de gestión y contactos/caficultores en Go nativo solo biblioteca estándar (`internal/gestion`), en palabras ordinarias a 0 tokens: «vendí café por 2 millones en el lote 3», «me deben 500 mil», «balance de este mes», «mis caficultores». Ingresos/gastos por categoría y lote, cuentas por cobrar/pagar con abonos, balance devengado y de caja, flujo por periodo, exportación CSV/JSON, contactos con fincas/lotes, visitas y compromisos, respaldo zip con sha256 y restauración validada. Datos locales por usuario (canales locales del dueño comparten; Telegram/WhatsApp aíslan por principal), herramienta del modelo `herramienta_gestion`, respaldo determinista de verbos explícitos sin secuestrar charla ni la bóveda de notas, entrada `gestion` en el catálogo (128 entradas, 247 nombres). Sin borrado/edición de movimientos, declarado. Instaladores e ISO en espera de la palabra del dueño. Nota: [docs/version-0.32.md](docs/version-0.32.md)

## [0.31] — Oleadas 5 a 9: núcleo, ciencia, campo vivo, datos/GIS y autonomía con compuertas

Cierre conjunto declarado, integrado en secuencia 5→9 y verificado por oleada (vet, pruebas y race en verde por oleada): 49 paquetes Go nuevos solo biblioteca estándar en el binario único, herramientas generales de todo dominio (Chase es para el planeta; la agricultura es un dominio más) y Wasm solo plásmido firmado declarado. Oleada 5: RAG multiusuario con colecciones del usuario, cita y abstención, almacén BM25 perezoso con presupuesto RAM medido en binario real (arranque sin crecimiento, primera consulta +0,78 MiB, +926 B por sesión extra 1 vs 10, caché 27 KiB). Oleada 6: estadística y ciencia general, MILP fuera declarado. Oleada 7: campo vivo y percepción, condicionales solo puerta. Oleada 8: datos/GIS/editorial general, condicionales puerta. Oleada 9: autonomía con compuertas, actuación real imposible por construcción. Cableado íntegro: herramientas del modelo en palabras ordinarias, despacho explícito por familia también sin modelo y catálogo (132 entradas, 251 nombres). Instaladores e ISO en espera de la palabra del dueño, sin tocar. Nota: [docs/version-0.31.md](docs/version-0.31.md)

## [0.31] — /status y /restart reales y set completo de comandos

Registro central único de comandos (`internal/comandos`, patrón Hermes) que genera ayuda, menú de Telegram (`setMyCommands`), lista de WhatsApp y tarjetas/plantillas slash del desktop: 23 comandos (/help /commands /status /doctor /restart /new /compact /sessions /memory /tools /usage /stop /undo /export /logs /version /whoami /model /provider /api /cli /update /goal), todos también en palabras ordinarias exactas a 0 tokens antes del modelo, sin secuestrar conversación. /restart se reinicia de verdad (exec mismo PID en Unix/Termux/systemd/Docker, spawn en Windows) con marca, persistencia de hilo/filita y aviso «ya volví» al mismo chat; «como reinicio chase» nunca más devuelve un tutorial. /status con salud probada: último fallo real del modelo, motor local sondeado, RAM, uptime, sesiones y canales; /doctor con sondas reales. Comandos de dueño con compuerta en Telegram/WhatsApp y silencio en grupo. Instaladores e ISO en espera de la palabra del dueño. Nota: [docs/version-0.31.md](docs/version-0.31.md)
## [0.30] — Oleadas 2, 3 y 4: 117 capacidades de Python a Go nativo

Documentos, texto/web, NLP/citas, red, formatos, campo, media/utilidades, aprendizaje ligero, optimización y 15 capacidades nuevas de campo/editorial, en Go solo biblioteca estándar con paridad contra Python, cableadas como herramientas del modelo y despacho por familia (127 entradas, 246 nombres). README rehecho en 10 idiomas. Instaladores e ISO en espera de la palabra del dueño. Nota: [docs/version-0.30.md](docs/version-0.30.md)

## [0.29] — Ciencia de datos también sin modelo: el respaldo reclama antes del degradado

Reparación de raíz del fallo vivo del 2026-12-20: con cerebro sin modelo, «haz una prueba t: A: 10 12 11 13; B: 14 15 13 16» degradaba a 0 tokens porque la rama sin modelo de `answerInner` cortaba hacia el degradado declarado antes de llegar a `cienciaDatosAnswer` en la cascada, pese a que el respaldo determinista ya reclamaba en prueba unitaria. Ahora, sin modelo o en degradado (reserva agotada o fallo local), el respaldo cerrado de ciencia de datos —verbo explícito con datos completos— reclama antes del degradado; con modelo sano, modelo-primero y `templateAllowed` mandan intactos, y la charla, la opinión y el verbo sin datos siguen sin secuestrarse. Regresión por la puerta completa (`Answer` sin cliente) con la frase exacta y negativos. Nota: [docs/version-0.29.md](docs/version-0.29.md)

## [0.28] — Ciencia de datos local: inferencia, series, geo y gráficos

Oleada 1 de ciencia de datos integrada en Go a 0 tokens, con el modelo decidiendo y sintetizando y Go ejecutando: estadística inferencial nueva (`internal/estadistica`: prueba t de Student/Welch/pareada, ANOVA, chi-cuadrado, intervalos de confianza, regresión múltiple con p y distribuciones t/F/chi-cuadrado), series de tiempo (`internal/series`: remuestreo diario/semanal/mensual, estacionalidad y pronóstico con intervalo), geo de finca endurecido (`internal/geo`: puerta anti-XXE con tope de 32 MiB, huecos KML, segmentos GPX sin salto, histéresis de desnivel y CheckPath migrados de fieldgeo, que se retira; IDW de suelos con mapa SVG y CSV), gráficos (`internal/graficos`: caja de Tukey, barras agrupadas y PNG con topes de dimensiones; la torta de chartsvg migró y chartsvg se retira) y faltantes de tabla portados a `internal/datatable` (tabla no entra como segundo motor: el resto ya vivía en datatable). Cinco herramientas descubribles del modelo (`analizar_tabla`, `prueba_estadistica`, `serie_tiempo`, `geo_finca`, `graficar_datos`) con resumen acotado y adjuntos PNG/SVG/CSV, respaldo determinista estrecho detrás de la compuerta de intención y entrada `ciencia-datos` en el catálogo (117 entradas, 236 nombres invocables). Nota: [docs/version-0.28.md](docs/version-0.28.md)

## [0.27] — «Descárgalo» determinista antes del modelo

Orden formal del dueño para instalar el modelo local («descárgalo» tras la oferta de `/api`, descarga directa y consulta de progreso) ejecuta en el runtime antes que el modelo, para que un modelo que no invoca la herramienta no niegue una capacidad real de Chase. Prueba de regresión del fallo en vivo del 2026-12-20 y corrección de una prueba de agenda dependiente del día de la semana (el domingo, «mañana» ya es la semana siguiente). Nota: [docs/version-0.27.md](docs/version-0.27.md)

## [0.26] — Excel real, /api selector y conversación que no se traba

De la conversación real en Telegram: herramienta `crear_excel` con `.xlsx` verdadero (hojas, fórmulas vivas, adjunto en Telegram, sin CSV disfrazado), sin censura propia también en formato (el rechazo «No voy a generar ese Excel» activa respaldo sin censura), fallback ante error 400 acotado a tres endpoints y presupuesto por intento dentro del plazo, latidos solo en misión larga, «no» seco que cierra sin repreguntar, nota de voz con reintento automático, `/api` como selector numerado de proveedor con opción local recomendada según RAM y auxiliares locales (la conexión de plataformas se movió a `/conectar`), y auxiliares locales persistidos al instalar el modelo local desde el chat. Nota: [docs/version-0.26.md](docs/version-0.26.md)

## [0.25] — Cosecha jcode + OpenCode y pensamientos apagados por defecto

Lo que la auditoría de la 0.24 demostró que no había entrado, ahora sí en código Go con pruebas: de jcode (MIT, comportamiento reimplementado) recorte adaptativo de búsqueda por líneas ya vistas en el turno, prefijo estable del prompt primero con aviso de pérdida de caché en la traza interna y techo de contexto por sesión con medidor y compactación contra el techo; de OpenCode (MIT) modos Plan/Build impuestos en código (Plan deniega escritura), matriz de permisos allow/ask/deny por herramienta y recurso (secretos denegados siempre, ask solo ante lo destructivo sin confirmación del dueño), guarda anti-bucle de tres repeticiones y AGENTS.md del proyecto cargado por referencia (ruta, huella y encabezados, nunca el cuerpo entero). Además, por captura de Lucas en Telegram, el bloque de pensamientos con traza, ruta y tokens queda apagado por defecto: la traza interna solo se muestra si el dueño la pide («muestra tu razonamiento» o CHASE_SHOW_REASONING=1), y el Informe de Mejoras sigue la misma regla. Nota: [docs/version-0.25.md](docs/version-0.25.md)

## [0.24] — Bucle Hermes sin destruir Chase

Cosecha de comportamiento, no fork ni conversión a Go: memoria de sesiones buscable como herramienta del modelo (`buscar_sesiones`, evidencia con procedencia, nunca respuesta por sí misma), skills reutilizables que se crean y refinan desde la conversación (`guardar_skill` en `skills/<slug>/SKILL.md`, conservando el cuerpo anterior), salida de herramientas compacta (observación máxima de 16.000 a 6.000 runas, sin volcados crudos) y batería permanente con las frases reales de Lucas. El bucle modelo primero, el cron en lenguaje natural y los subagentes aislados sin anidar ya vivían y quedan probados en la misma batería. Nota: [docs/version-0.24.md](docs/version-0.24.md)

## [0.23] — Estructura general de flujo de documentos con evidencia

Nueva herramienta descubrible `flujo_evidencia`: bandeja local o texto pegado, extracción con fuente, clasificación, diferencias, faltantes sin inventar, vencimientos, totales con evidencia, Excel con fórmulas vivas, explicación sencilla, aprobación humana y privacidad local. Genérica para cualquier dominio; no es un módulo contable ni presenta nada ante terceros. Prueba sintética de 50 documentos con errores sembrados en verde. Nota: [docs/version-0.23.md](docs/version-0.23.md)

## [0.22] — Race del cliente compartido reparado y compuerta en la release

La v0.21 se publicó con el CI en rojo: `go vet` y `go test` en verde, pero `go test -race` en failure en dos corridas (TestSwarmMixedMemoryCalcDeterministic y TestDedupReinforced). Causa raíz desde los logs de Actions: un solo `model.Client` compartido por enjambre, filita y canales escribía sus campos `Last*` sin sincronizar en cada llamada mientras otros turnos los leían para el libro de gasto y el estado. Corrección sin debilitar aserciones: los `Last*` quedan bajo `lastMu`, toda escritura pasa por helpers del paquete y toda lectura externa por `LastSnapshot()`; prueba concurrente nueva en `internal/model`. Compuerta mecánica: el job test de `release.yml` y de `release-linux.yml` ahora corre también el subconjunto `-race` (con `internal/model` incluido, igual que CI), y como build/publish dependen de test, una release ya no sale con race en rojo. Nota: [docs/version-0.22.md](docs/version-0.22.md)

## [0.21] — Más trabajo al modelo: el hilo ya no secuestra la pregunta nueva

Fallo real evidenciado por Lucas el 2026-12-19: tras una conversación adulta respondida por el modelo, «cuantos ejercicios tiene el álgebra de valdor» fue respondido por reglas locales recitando el hilo anterior, y al repetir la pregunta la recitación se volvió recursiva sin responder nunca. Causa raíz: el recuerdo del hilo corría antes del modelo, capturaba cualquier pregunta que empezara por «cuantos» y bastaba compartir una palabra común como «tiene» con el turno anterior. Corrección y auditoría completa por orden de Lucas de darle más trabajo al modelo: el recuerdo del hilo, el comandante por lista numerada, la identidad local, lo imposible, el cerebro fluido clasificador, la reescritura local de la petición, la clasificación de charla que escondía herramientas y la lista rápida de imperativos locales quedan degradados a respaldo sin modelo o a herramienta invocable por el modelo; la vía rápida queda solo lista blanca exacta cerrada (comandos explícitos, aritmética pura, DOI solo, fecha ISO, conversión exacta, sintaxis formal exacta como `/hora`, `calc:` y `sha256:`) y reglas de seguridad (secretos, fabricación de evidencia, peligro y permisos). El modelo recibe literal la conversación, las referencias, los cambios de tema, lo factual, la ambigüedad y la ironía, con el catálogo compacto siempre visible, y decide según su criterio si conversa o invoca manos; notas y encargos entran al catálogo invocable. Medido con batería permanente de 30 turnos: antes llegaban al modelo 14 de 30 (47 %, 16 llamadas, unos 1.920 tokens de entrada aproximados y prompt máximo de 5.841 caracteres); después llegan 24 de 30 (80 %, 24 llamadas, unos 2.880 tokens aproximados y prompt máximo de 8.781 runas, sin inflar el contexto). Los 6 turnos locales restantes son exactamente lista blanca y seguridad. Nota: [docs/version-0.21.md](docs/version-0.21.md)

## [0.20] — Modelo primero para pensar, local primero para ejecutar

Doctrina de Lucas tras el fallo en vivo: la estrategia de herramientas locales primero falló y ningún router semántico local clasifica intención antes que el modelo. Superadas las reglas que protegen y fuera de la lista blanca cerrada exacta, el modelo recibe primero el turno con contexto compacto y máximo 12 herramientas candidatas, decide según su criterio si conversa o invoca manos locales/web en paralelo o con descubrimiento, y sintetiza siempre la respuesta; tool calling nativo cuando el proveedor lo soporta y contrato JSON validado como respaldo. Nuevo paquete `internal/missionruntime`: estados explícitos, traza por etapas, texto verbatim protegido, manifiesto único riesgo 0–4 con caché TTL, aprobación por hash de un solo uso, ledger de idempotencia, cuota por tarea con tope duro, memoria por capas con procedencia y borrado real, evidencia con citas validadas, escalera web sin evasión y suite común. Roadmap gobernante: plan consolidado de 26 páginas contrastado contra el repo, sin paridad garantizada ni copias propietarias. Nota: [docs/version-0.20.md](docs/version-0.20.md)
## [0.19] — Cierre de goroutines contrastado: memoria sin candado y carriles por chat

Lucas trajo un cierre consolidado de goroutines y se contrastó contra el código vigente sin obedecerlo como orden: la doble lectura de memoria, la biblioteca en ventana, el sondeo de motores, el contexto del modelo y los endurecimientos ya vivían desde la 0.13, y la filita ya corría subagentes en paralelo por chat. Lo nuevo verificado: la memoria publica una foto inmutable con `atomic.Pointer`, los lectores buscan sin candado mientras un solo refrescador trabaja y un refresco fallido conserva la foto anterior declarando el error; los conteos de términos se calculan una vez al cargar. Medido con 400 notas y búsqueda concurrente: antes unos 128 ms por operación, después unos 2,8 ms. Telegram atiende chats distintos en carriles paralelos con tope global de 8 y orden intacto dentro de cada chat. Descartes medidos o razonados: grafo en paralelo sin ganancia (unos 325 ms antes y 318 ms después), OCR por páginas sin motor ni tubería real que paralelizar, descargas y fallback en serie por integridad y límite duro de gasto. Nota: [docs/version-0.19.md](docs/version-0.19.md)
## [0.18] — Lo reenviado cercado no se busca ni ordena

Segunda evidencia de Lucas (2026-12-19 02:24), misma pregunta reenviada por Telegram: Chase buscó primero el envoltorio de contenido reenviado en varios motores y después «escorts directorio Colombia», y volvió el volcado de directorios. La 0.17 ya cortaba la grosería-muleta y el volcado; la 0.18 cierra la capa del envoltorio: el contenido reenviado cercado es dato para leer o resumir, nunca instrucción del dueño, así que las rutas deterministas de búsqueda y adulto solo miran lo que el dueño escribió fuera del cerco y ninguna consulta lleva el envoltorio. Prueba permanente con el cerco exacto de Telegram y la frase de Lucas. Nota: [docs/version-0.18.md](docs/version-0.18.md)
## [0.17] — La búsqueda se analiza, no se le manda cruda al dueño

Fallo real evidenciado por Lucas (2026-12-19 02:07): «para que putas sirve entonces freebsd» volvió como lista cruda de cinco enlaces irrelevantes que contenían la grosería, sin responder para qué sirve FreeBSD y cerrando con «¿filtre por ciudad?». Causa raíz triple: la grosería como muletilla intensificadora estaba en el detector de escorts y secuestraba la ruta adulta antes que la conversación; la consulta web conservaba la grosería y envenenaba los resultados; y la ruta web entregaba el volcado crudo sin síntesis. Corrección: la muletilla jamás es pedido adulto (el pedido real «quiero putas» y «escorts en Pereira» sigue entrando sin censura propia), la consulta se limpia conservando la intención («para que sirve freebsd»), el filtro de relevancia exige tocar el tema y descarta lo que solo contiene la grosería (evidencia de Lucas: 5 de 5 irrelevantes antes, 0 después), y toda ruta web sintetiza una respuesta directa con fuentes citadas usando el modelo configurado o análisis local extractivo si no hay modelo, declarando que falta y ofreciendo `chase setup`. El volcado crudo solo queda para el pedido explícito «solo fuentes» y la tabla de precios conserva su análisis determinista a 0 tokens. Nota: [docs/version-0.17.md](docs/version-0.17.md)
## [0.16] — Lectura web legítima auditada

Lucas aprobó la auditoría de lectura web legítima tras descartar un tuit que promovía un navegador de evasión antibot: Chase no se disfraza, no rota identidad ni huella y no evade verificaciones. Auditoría medida con diez páginas públicas reales en dos rondas: antes 4 de 10 leídas por ronda y unos 57 segundos; después 7 de 10 y 8 de 10, segunda ronda en 25 segundos con páginas servidas de caché en 0 ms. Cambios: presentación coherente con un solo User-Agent con la versión real y Accept-Language es-CO (antes convivían 0.5 y 0.6), caché acotada de 10 minutos y 64 páginas, cortesía por dominio también en lecturas sueltas, retroceso honrando Retry-After ante 429/503 y un reintento ante corte transitorio, rutas oficiales de API pública de Wikipedia, GitHub, Zenodo y Crossref cuando la página bloquea, y error honesto que ofrece abrir el enlace cuando no hay ruta legítima. Agronet no respondió desde la red de medición y OpenAlex bloqueó con 403, declarado sin forzar. Nota: [docs/version-0.16.md](docs/version-0.16.md)

## [0.15] — Cinco capacidades locales cosechadas a fondo

Lucas aprobó cosechar las cinco capacidades de una publicación de X revisando a fondo cada repo en su fuente: ripgrep (Unlicense o MIT), fd (MIT o Apache-2.0), ast-grep (MIT), tokei (MIT o Apache-2.0) e hyperfine (MIT o Apache-2.0), licencias verificadas y crédito dado, sin copiar código ni meter binarios externos. En Go nativo y en lenguaje natural a 0 tokens: búsqueda rápida de texto con contexto corto y reglas de exclusión, buscador de archivos por nombre, extensión, tamaño y fecha, estadísticas de carpeta en paralelo con binarios, generados, minificados y desconocidos declarados, medidor antes/después con calentamiento, repeticiones y variación, y búsqueda estructural de Go con renombre masivo en dos pasos y confirmación expresa. Medido con 6.000 archivos: tiempo de búsqueda en paridad con la lectura secuencial en máquina limitada, declarado con honestidad, y tokens estimados de unos 38.300 leyendo los archivos que coinciden a unos 2.027 con solo las líneas y su contexto. Buscar en tus archivos jamás sale a la web. Nota: [docs/version-0.15.md](docs/version-0.15.md)
## [0.14] — El agente deja de ser un buscador por defecto

Fallo real reportado por Lucas (2026-12-19): todo lo que ponía en el chat salía por SearXNG. Causa raíz: una regla vieja «tool-first estilo Perplexity» mandaba a investigación web toda pregunta factual (qué/quién/cuándo/dónde/cuál/cuánto/por qué) antes del modelo, saltando el clasificador de intención; SearXNG, primer motor del servidor, recibía casi todo. Medido antes con 26 frases reales: caían en web 16 cuando solo 6 debían. Corrección: web solo con pedido explícito de buscar o dato externo actual; la pregunta factual común es conversación para memoria/modelo; capacidad propia, tarea programada, diagnóstico, archivos, hilo y herramienta local jamás van al buscador. El ahorro de tokens es local determinista a 0 tokens y modelo para conversar y razonar, nunca un buscador por defecto; sin modelo, Chase lo dice y ofrece `chase setup`. Batería permanente de 33 frases en verde: caen en web 9, exactamente las que deben. Nota: [docs/version-0.14.md](docs/version-0.14.md)

## [0.13] — Auditoría de goroutines aplicada: sin filas escondidas

Otra IA auditó la concurrencia de la 0.12 por pedido de Lucas (2026-12-19) y cada hallazgo se contrastó contra el código real antes de construir, con crédito a la auditoría. El cerebro ya no se lee dos veces: la huella del manifiesto se calcula en memoria en la misma pasada, manifiesto idéntico probado, 400 notas antes 392 ms y después 303 ms. La biblioteca lee y extrae con ventana ordenada acotada (máx. 4 trabajadores, tope de bytes en vuelo) consolidando en orden, duplicados y topes idénticos; en la máquina de medición con procesador limitado salió empatada sin regresión. Los motores locales se sondean en paralelo deduplicando direcciones: antes 703 ms, después 350 ms. El plazo del turno cancela de verdad la petición HTTP al modelo, sin socket ni cobro huérfanos y sin penalizar al proveedor; jamás modelos en paralelo por impaciencia. Endurecimientos: pool fijo con despacho por dominio en FetchMany, guarda de proveedores vacíos y diagnóstico cancelable. Descartes razonados: grafo, Crossref por lotes, modelos en paralelo y subir concurrencia de prueba de modelos. Nota: [docs/version-0.13.md](docs/version-0.13.md)

## [0.12] — Goroutines fortalecidas: la cuadrilla completa

Orden de Lucas (2026-12-19): fortalecer esa y todas las goroutines posibles sacándole la mayor ventaja a Chase. Búsqueda web escalonada: si el primer motor tarda 400 ms, el siguiente motor GRATIS sale en paralelo y gana el primero con resultados buenos, cancelando el resto; un motor pago jamás se lanza por impaciencia (cero gasto extra). Medido con el mismo caso: buscador lento y vacío de 900 ms, antes 902 ms, después 402 ms. Las 3 fuentes de una investigación se leen en paralelo con cortesía de una petición por dominio. El resumen del día (clima, dólar, titulares) sale en paralelo: antes 1.205 ms, después 603 ms con fuentes de 300 ms. La carga del cerebro lee y tokeniza las notas con cuadrilla limitada por núcleos y compuertas baratas antes de los regex de secretos y cuarentena: 400 notas, antes 2.342 ms, después 334 ms, índice idéntico y en el mismo orden. El diagnóstico pesa las carpetas grandes en paralelo (máx. 4) con el mismo plazo global. Todo con límites de concurrencia, cancelación limpia y pruebas de carrera en verde; nada se paraleliza donde el orden importa o donde se quema cuota. Nota: [docs/version-0.12.md](docs/version-0.12.md)

## [0.11] — Regla permanente: todas las plataformas, siempre

Cada versión actualiza y verifica Windows, Linux, macOS, Termux Android, APK Android y el servidor, con instaladores regenerados y verificados; ninguna plataforma queda atrás ni se declara lista sin su prueba, y si una no se puede verificar se declara cuál falta y por qué. Compuerta mecánica en el workflow de release. Nota: [docs/version-0.11.md](docs/version-0.11.md)

## [0.10] — Cosecha Coolify: despliegue propio con vuelta atrás

Método Coolify en Go nativo sin panel en el celular: despliegue en un comando en el servidor propio con prueba de salud y vuelta atrás automática, catálogo pequeño y curado de los servicios reales, HTTPS automático con dominio propio y servicio en localhost, secretos 0600 sin mostrar valores, copias con manifiesto SHA-256 y prueba de restauración, alertas al celular sin spam, auditoría JSONL y vista previa antes de publicar. Medido con sitio de prueba roto a propósito: vuelta atrás sana, 1 alerta, auditoría completa. Nota: [docs/cosecha-coolify.md](docs/cosecha-coolify.md)

## [0.09] — Cosecha Scrapling y método Anthropic

Extracción web cortés en Go nativo tras estudiar Scrapling (D4Vinci, BSD-3-Clause, con crédito): selector adaptativo con huella y confianza, similares, escalera por costo desde datos estructurados, saneado contra inyección web, ritmo por dominio con retroceso, rastreo pausable y reanudable con límites, sesiones del dueño cifradas y revocables, respuestas guardadas, selectores robustos, SSRF en redirecciones y estadísticas honestas; sin evasión antibot. Ingeniería de agentes tras el método de Anthropic: contexto como presupuesto finito, índice progresivo de herramientas, filtrado en código, memoria estructurada, checkpoints, evaluaciones con frases reales (antes 5/12 y web 5 veces; después 12/12 y web 3), contención y multiagente solo donde se parte. Nota: [docs/cosecha-scrapling-anthropic.md](docs/cosecha-scrapling-anthropic.md)

## [0.08] — Truncado universal móvil corregido

La interfaz desktop que también usa la APK ya no corta textos ni parte botones en celular: el ancho real manda, los botones envuelven su texto, los títulos de chat se leen completos en móvil en vez de terminar en puntos suspensivos, las rejillas y pestañas se adaptan sin salirse, las tablas y el código desplazan dentro de su caja y ningún contenido empuja la pantalla hacia los lados. Verificado renderizando en anchos de 320, 360 y 412 píxeles sin desborde horizontal ni textos recortados. Nota: [docs/version-0.08.md](docs/version-0.08.md)

## [0.07] — Modelo local que sí baja, auxiliares visibles, APK con la interfaz desktop

La descarga del modelo local y del motor propio ya usa el resolvedor robusto de Android: si Termux apunta a un DNS local inexistente como `[::1]:53`, Chase usa DNS públicos de respaldo, reintenta, reanuda descargas parciales con `Range` y verifica tamaño y SHA-256 antes de activar el modelo. La configuración guiada ofrece los modelos auxiliares antes de la descarga local grande y también en rutas API: texto auxiliar, decisiones y memoria por significado con el mismo motor local sin descarga extra cuando el equipo alcanza, y reordenamiento solo cuando la RAM lo permite. La APK Android deja de tener una interfaz crema separada y muestra la misma interfaz desktop de Windows adaptada a pantalla de celular, con sus secciones y capacidades, más las acciones propias del teléfono dentro de la misma pantalla. WhatsApp se retira de la configuración guiada, README y superficies públicas porque todavía no está listo para un usuario real nuevo: exige webhook público, número dedicado y prueba real de punta a punta que hoy no existen como ruta guiada completa. Incluye enrutamiento de intenciones rehecho para que capacidad propia y cronjobs nunca vayan a la web, y cosecha aprobada de presupuesto de modelo local y modo reunión local con consentimiento y acta local. Nota: [docs/version-0.07.md](docs/version-0.07.md)

## [0.06] — Adulto legal sin censura + diagnóstico real del celular

Ruta determinista antes del modelo para porno/pornstar/escorts/salud sexual adulta legal (tolerante a typos): búsqueda web real con consulta limpia sin muletillas ni «Colombia» pegado, resultados filtrados por relevancia, reformulación única y cierre acorde; masturbación/sexo con información directa útil sin rechazo; si un modelo rechaza adulto legal, reintento automático con uncensored/abliterated del catálogo vivo por precio y, si aun así, ruta determinista. Límites duros intactos: menores, no consensuado e ilegal se siguen rechazando.

«Diagnostica mi celular» / «repara mi celular» lee el equipo donde Chase corre (Termux Android primero) a 0 tokens y sin modelo: modelo, Android, RAM, almacenamiento, batería si se deja leer y carpetas grandes, con veredicto de si todavía sirve sin comprar uno nuevo y plan de mejora seguro. Nada se borra sin confirmación. Nota: [docs/version-0.06.md](docs/version-0.06.md)

## [0.05] — Instalador Termux y Paso 1 completo

Binario Termux Android real (PIE, adiós e_type 2), opción MODELO LOCAL RECOMENDADO POR CHASE con auxiliares locales según RAM y 7API preconfigurado en el Paso 1. Nota: [docs/version-0.05.md](docs/version-0.05.md)

## [0.04] — Desktop centro de control

Botones cableados filita/herramientas/memoria/archivos/presupuesto, sesiones, tema sistema, accesibilidad. Nota: [docs/version-0.04.md](docs/version-0.04.md)


## [0.03] — Conversación fluida modelo-primero

Cerebro, memoria 4 capas, 12 manos, seguimiento con estado tipado. Nota: [docs/version-0.03.md](docs/version-0.03.md)


## [0.02] — Reglas PyBot árbitro en sombra

Árbitro 0 tokens, conocimiento con fuente/vigencia/hash, compositor honesto, curador y seguridad gana. Nota: [docs/version-0.02.md](docs/version-0.02.md)


[Español](CHANGELOG.md) · [English](CHANGELOG.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Formato [Keep a Changelog](https://keepachangelog.com/es/1.1.0/). Cada versión enlaza su nota completa bilingüe en `docs/`.

## [0.01] — Renumeración: primera versión de la serie nueva

Nota: [docs/version-0.01.md](docs/version-0.01.md)

Por orden de Lucas Mateo Tabares Franco (2026-12-18) se borraron las
releases anteriores de Chase y ChaseOS y la numeración arranca de nuevo:
esta es la 0.01 y la siguiente será la 0.02. Incluye todo lo acumulado:
búsqueda web con segundo motor y reformulación, pie de pensamientos
veraz, enjambre sin `<nil>` con dependencias en serie, git local solo
lectura y contrato de código con plan primero, clasificador
consecuente, corredor de pruebas con allowlist, confirmaciones
persistidas, datos con decimal exacto y líder verificable, catálogo
de 235 herramientas nombradas, dosis del caficultor determinista con
seguimiento, experto Termux y plataformas, filita paralela que nunca
bloquea y fallback de modelos por catálogo vivo.
