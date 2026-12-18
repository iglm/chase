# Changelog — Chase

[Español](CHANGELOG.md) · [English](CHANGELOG.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Formato [Keep a Changelog](https://keepachangelog.com/es/1.1.0/). Cada versión enlaza su nota completa bilingüe en `docs/`.

## [0.53.1] — Agente normal: sin ruido de filita

Nota: [docs/version-0.53.1.md](docs/version-0.53.1.md)

## [0.53.0] — Filita paralela: ordena y despliega subagentes, nunca secuestra

Nota: [docs/version-0.53.0.md](docs/version-0.53.0.md)

## [0.52.0] — Termina tareas: prueba modelos de verdad y filita con plazo

Nota: [docs/version-0.52.0.md](docs/version-0.52.0.md)

## [0.51.0] — Experto en plataformas

Nota: [docs/version-0.51.0.md](docs/version-0.51.0.md)

## [0.50.0] — Auto-mejora Hermes

Nota: [docs/version-0.50.0.md](docs/version-0.50.0.md)

## [0.49.0] — Cosecha y desktop

Nota: [docs/version-0.49.0.md](docs/version-0.49.0.md)

## [0.48.0] — Búsqueda web primero

Nota: [docs/version-0.48.0.md](docs/version-0.48.0.md)

## [0.47.0] — Reno7 revive

Nota: [docs/version-0.47.0.md](docs/version-0.47.0.md)

## [0.46.0] — Documentos sin bucle

Nota: [docs/version-0.46.0.md](docs/version-0.46.0.md)

## [0.45.0] — Plataforma de plásmidos Wasm Fase 0

Nota: [docs/version-0.45.0.md](docs/version-0.45.0.md)

## [0.44.0] — Plásmidos Wasm en el núcleo (wazero)

Nota: [docs/version-0.44.0.md](docs/version-0.44.0.md)

## [0.43.0] — Backend P2

Nota: [docs/version-0.43.0.md](docs/version-0.43.0.md)

## [0.42.0] — Frontend e instaladores

Nota: [docs/version-0.42.0.md](docs/version-0.42.0.md)

## [0.40.0] — Entregable actualizado

Nota: [docs/version-0.40.0.md](docs/version-0.40.0.md)

## [0.38.0] — Entregables integrados

Nota: [docs/version-0.38.0.md](docs/version-0.38.0.md)

## [0.35.0] — 12 prioridades

Nota: [docs/version-0.35.0.md](docs/version-0.35.0.md)

## [0.34.0] — Reparación informe API

Nota: [docs/version-0.34.0.md](docs/version-0.34.0.md)

## [0.32.0] — /api y /cli

Nota: [docs/version-0.32.0.md](docs/version-0.32.0.md)

## [0.31.0] — Doble vía API + CLI

Nota: [docs/version-0.31.0.md](docs/version-0.31.0.md)

## [0.30.0] — Raíz: modelo primero

Nota: [docs/version-0.30.0.md](docs/version-0.30.0.md)

## [0.29.0] — Conversación natural

Nota: [docs/version-0.29.0.md](docs/version-0.29.0.md)

## [0.28.0] — Etapa 1 sellada

Nota: [docs/version-0.28.0.md](docs/version-0.28.0.md)

## [0.27.0] — Batería adversarial 1000

Nota: [docs/version-0.27.0.md](docs/version-0.27.0.md)

## [0.26.0] — Fase 3: campo, criterio y calidad

Nota completa: [docs/version-0.26.0.md](docs/version-0.26.0.md)

### Added
- Campo offline sin Ollama, autocrítica 6 roles, cadena de auditoría SHA-256 y Golden Evals 32/32.

## [0.25.0] — Fase 2: confiabilidad y control

Nota completa: [docs/version-0.25.0.md](docs/version-0.25.0.md)

### Added
- Inbox/outbox durable, filita con prioridades y poda cada 50, plan tipado DAG y escalación por dificultad.

## [0.24.0] — Fase 1: salto de agente

Nota completa: [docs/version-0.24.0.md](docs/version-0.24.0.md)

### Added
- Bucle de herramientas JSON cerrado, índice semántico de skills y verificador determinista antes de entregar.

## [0.23.0] — Bucle de evidencia, notas fusionadas y degradación elegante

Nota completa: [docs/version-0.23.0.md](docs/version-0.23.0.md)

### Added
- Bucle acotado de evidencia tras «me falta X», verificación de citas, bóveda de notas en la pregunta abierta, degradación llana sin modelo, batería de resistencia en español y matriz de licencias bilingüe.

## [0.22.9] — Auditoría completa y reparación en seis frentes

Nota completa: [docs/version-0.22.9.md](docs/version-0.22.9.md)

### Fixed
- Contexto reciente que se perdía, prompt que prometía herramientas inexistentes, desktop sin token, confirmación auto-otorgada, `chase.env` que apagaba frenos, texto largo sin costo declarado ni salida acotada, secretos que podían salir al modelo, cerebro sin refrescar, respaldo filtrante, WhatsApp/Telegram/Android que perdían mensajes o se colgaban, y releases que compilaban la rama equivocada. Detalle y pendientes declarados en la nota de versión.

## [0.22.8] — Solo Chase, solo Linux: el archivo ya no se parte en enjambre

Nota completa: [docs/version-0.22.8.md](docs/version-0.22.8.md)

### Fixed
- M-329 «lee el archivo X.xlsx y dime qué dice» ya no se parte en subagentes que no leen nada: un mensaje sobre un archivo/documento es una sola tarea y se lee de verdad. «Suma kilos en datos.csv» (sin «por») da el total directo a 0 tokens, sin sugerir otra frase. Etapa solo-Linux por orden de Lucas: APK/.exe/macOS/Termux/ISO se actualizan cuando él pruebe y diga perfecto.

## [0.22.7] — 500.000 filas sin cargar la tabla en RAM

Nota completa: [docs/version-0.22.7.md](docs/version-0.22.7.md)

### Fixed
- M-328 la ruta de datos ya no carga el CSV/TSV/JSON completo en una tabla en memoria antes de mirar la intención: leer/auditar va por el parser office en streaming (500.000 filas: ~35 MB RSS, ~0,4 s medidos); la tabla en memoria solo se carga si pides suma/promedio/agrupar. Conteo de palabras de la ficha sin asignaciones grandes.

## [0.22.6] — Sin límites artificiales: Excel de 777 entradas y 500.000 filas

Nota completa: [docs/version-0.22.6.md](docs/version-0.22.6.md)

### Fixed
- M-328 el Excel de seguimiento con 777 entradas ZIP ya se lee (el tope artificial era 512; ahora 8192) descomprimiendo solo las hojas relevantes. CSV/XLSX de 500.000 filas en streaming: conteos, totales/promedios y búsqueda sobre todas las filas a 0 tokens, muestra acotada en RAM, progreso y tiempo con resultado parcial declarado. Quedan solo seguridades reales: zip-bomb (2 GiB descomprimido + ratio 500:1), presupuesto API diario duro y visible (subido y configurable por entorno), confirmación en lo consecuente y secretos. Tabla completa de límites en la nota de versión.

## [0.22.5] — «descárgalo» descarga de verdad el modelo local

Nota completa: [docs/version-0.22.5.md](docs/version-0.22.5.md)

### Fixed
- M-328 oferta de modelo local persistida en archivo (sobrevive reinicio/clones); «descárgalo» sin recomendación previa recomienda por RAM y descarga modelo+motor, prueba, cambia en vivo y guarda; acuse inmediato, progreso con «cómo va la descarga» y reintento claro si falla.

## [0.22.4] — Cambiar de API/modelo en un toque + algoritmos locales

Nota completa: [docs/version-0.22.4.md](docs/version-0.22.4.md)

### Added
- M-328 cambio fácil de proveedor/modelo en lenguaje natural («cambia de proveedor», «la API falló, cambia», «qué modelo estás usando», respuesta con el número) y selector visible en desktop con probar conexión; aplica en vivo y persiste, claves solo por nombre de variable.
- M-328 fallback automático con aviso claro: si la API principal falla, responde el respaldo configurado/local y la respuesta dice qué falló y quién respondió.
- M-328 `internal/algoritmos` desde cero (Aho-Corasick, Levenshtein, Dijkstra, LRU) en lenguaje natural a 0 tokens. Guías: [docs/cambiar-proveedor-modelo.md](docs/cambiar-proveedor-modelo.md), [docs/algoritmos-locales.md](docs/algoritmos-locales.md).

### Changed
- Arranque, desktop e iconos sobrios sin spam de foto repetida; la foto oficial vive solo en repo/página.

## [0.22.3] — Nunca devolver la tarea: oro, documento e IA con más libertad

Nota completa: [docs/version-0.22.3.md](docs/version-0.22.3.md)

### Fixed
- M-317 oro y mercados: la pregunta natural va sola a investigación web citada con precio actual y tendencia, sin pedirle al usuario que reformule el pedido.
- M-318/M-319 documento en el hilo: un documento de Telegram se lee desde sus bytes, nunca como ruta temporal tratada como comando; la pregunta siguiente responde desde el contenido guardado acotado en el hilo.
- M-320 más libertad de IA: lo local sigue primero, pero sin auxiliar de imagen/voz Chase entrega resultado local ahora en vez de devolver la tarea; presupuesto abierto 4000/1500 con el mismo tope diario duro.

## [0.22.2] — Nunca devolver la tarea (primera publicación)

Nota completa: [docs/version-0.22.2.md](docs/version-0.22.2.md)

### Fixed
- Primera publicación de M-317/M-318/M-319/M-320; v0.22.3 es el respaldo estable de la misma corrección.

## [0.22.1] — Diseño bacteriano + Negocios y trading analítico paper

Nota completa: [docs/version-0.22.1.md](docs/version-0.22.1.md)

### Added
- M-258 diseño bacteriano cableado: espora con checksum, memoria CRISPR de firmas (solo hashes), plásmidos de habilidades con restricción, quimiotaxis en la cadena de respaldo, «estado bacteriano» a 0 tokens.
- M-316 Negocios (CPM/PERT/valor ganado/salud/KPI/Pareto/RFM/equilibrio) y trading analítico paper (indicadores, correlación rodante, franjas de calendario, línea base AR(p) honesta, registro paper con costos), chat a 0 tokens, docs ES/EN. Sin premium ni precios.

## [0.22.0] — Integración grande: swarm, filita, cola inteligente, offline de campo

Nota completa: [docs/version-0.22.0.md](docs/version-0.22.0.md)

### Added
- M-289 a M-315 integradas: arreglo modelo local Telegram, pensamientos visibles, auxiliares locales, Swarm automático, filita, chainlog, 60 herramientas, cola inteligente y reserva offline de campo sin tocar tu API.

## [0.21.16] — Frontend completo: incluir conectores y MCP desde la interfaz

Nota completa: [docs/version-0.21.16.md](docs/version-0.21.16.md)

### Added
- Desktop Conectores deja de ser una lista de texto: tarjetas con estado real y botones Probar / Usar en el chat / Incluir / Activar / Apagar / Borrar. Formulario «＋ Incluir conector / MCP» (MCP HTTP, MCP local, CLI, API) que guarda en `connectors.json` 0600 sin pegar secretos (solo el nombre de la variable del token), con validación anti-shell. Buscador de conectores con texto libre real (`correo`, `nube`, `git`). Test permanente contra botones muertos.

## [0.21.15] — Modelo local desde el chat, igual que en terminal

Nota completa: [docs/version-0.21.15.md](docs/version-0.21.15.md)

### Fixed
- Desde Telegram (y cualquier canal) «¿cuál modelo local me sirve?» recomienda según la RAM real y «descárgalo» / «usa un modelo local» descarga modelo + motor propio, prueba, cambia en vivo y persiste. Nunca manda a instalar Ollama ni runtimes externos. En Telegram, descargar/cambiar es solo del dueño.

## [0.21.14] — Motor local propio: sin Ollama, sin instalar nada

Nota completa: [docs/version-0.21.14.md](docs/version-0.21.14.md)

### Added
- `chase modelo-local` descarga el modelo según tu RAM **y el motor propio de Chase** (llama.cpp fijado b13361, MIT, SHA-256 verificado), lo prueba y lo deja listo. Al abrir `chase`, el motor arranca solo e invisible en 127.0.0.1 y se apaga al salir. No dependes de Ollama ni de ningún programa que debas instalar o arrancar a mano; esos motores quedan como opción en `--motores`.

## [0.21.13] — Paneo OpenRouter: auxiliares de verdad

Nota completa: [docs/version-0.21.13.md](docs/version-0.21.13.md)

### Added
- Catálogo OpenRouter completo por modalidades, decisiones por `/decisions`, ranking pago estable y paquete auxiliar sugerido en `chase setup`. Paneo: [docs/openrouter-modelos-auxiliares.md](docs/openrouter-modelos-auxiliares.md).

## [0.21.12] — Licencias monetizables: fuera Qwen2.5 3B

Nota completa: [docs/version-0.21.12.md](docs/version-0.21.12.md)

### Fixed
- Qwen2.5 3B salió del catálogo local: sus pesos son Qwen Research (no comercial), no Apache-2.0. En 8 GB+ se recomienda 1.5B Apache-2.0. Puerta de licencia y avisos de terceros: [docs/licencias-monetizacion.md](docs/licencias-monetizacion.md).

## [0.21.11] — Hugging Face y motores locales sin sesgo llama

Nota completa: [docs/version-0.21.11.md](docs/version-0.21.11.md)

### Added
- `chase modelo-local --motores` y detección de motor local ya corriendo (Ollama, LM Studio, Jan, GPT4All, LocalAI, vLLM, llama.cpp; pasarelas FreeLLM/freelm marcadas no offline). Hugging Face como biblioteca de modelos y proveedor Inference Providers en el selector.

## [0.21.10] — Modelo local según tu hardware

Nota completa: [docs/version-0.21.10.md](docs/version-0.21.10.md)

### Added
- `chase modelo-local`: detecta RAM, recomienda el modelo local probado según hardware, lo descarga verificado o deriva a pegar una clave API. Guía: [docs/modelo-local-segun-hardware.md](docs/modelo-local-segun-hardware.md).

## [0.21.9] — USB mini sistema operativo agente

Nota completa: [docs/version-0.21.9.md](docs/version-0.21.9.md)

### Added
- `chaseusb.apkovl.tar.gz` en cada release: capa Alpine diskless para arrancar un PC x86_64 desde USB con Chase en consola, red cableada DHCP y persistencia `CHASEDATA`/`ChaseUSB`; modo chat en Telegram `standby` por defecto. Guía: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md).

## [0.21.8] — Informe de mejoras limpio

Nota completa: [docs/version-0.21.8.md](docs/version-0.21.8.md)

### Fixed
- El informe de mejoras ya no arrastra el enlace de idioma ni la línea de autoría del documento de versión.

## [0.21.7] — /update sin contar de más, informe intacto

Nota completa: [docs/version-0.21.7.md](docs/version-0.21.7.md)

### Fixed
- `/update` sin narración innecesaria (tokens, checksum, respaldo, tag duplicado); el informe de mejoras se queda y también sale a demanda («informe de mejoras», «qué cambió»).

## [0.21.6] — Saludo sin narración de tokens

Nota completa: [docs/version-0.21.6.md](docs/version-0.21.6.md)

### Fixed
- Saludo, gracias, despedida y comando desconocido ya no mencionan tokens ni presupuesto en origen.

## [0.21.5] — Ruta interna silenciosa

Nota completa: [docs/version-0.21.5.md](docs/version-0.21.5.md)

### Changed
- Menos fricción herramienta local/modelo: el enrutamiento es interno y no se narra («0 tokens», «herramienta local») salvo pregunta explícita de estado/modelo/presupuesto/ayuda; frenos, bloqueos, fuentes y medición intactos. Guía: [docs/ruta-interna-silenciosa.md](docs/ruta-interna-silenciosa.md).

## [0.21.4] — Comportamientos de trabajo sin romper el esquema

Nota completa: [docs/version-0.21.4.md](docs/version-0.21.4.md)

### Added
- `internal/workstyle`: autonomía al objetivo, criterio independiente, puntuación 4 dimensiones + 2 rondas, hechos/supuestos/desconocidos, 6 roles, validación de ingresos en 7 días y flujo manual/automatizar/eliminar, a 0 tokens y sin cambiar rutas, presupuesto ni canales. Guía: [docs/comportamientos-trabajo.md](docs/comportamientos-trabajo.md).

## [0.21.3] — Swap en USB explicado con honestidad

Nota completa: [docs/version-0.21.3.md](docs/version-0.21.3.md)

### Added
- `chase swap` y plan Linux seguro impreso, guía bilingüe swap-usb.

## [0.21.2] — USB portable y Telegram remoto

Nota completa: [docs/version-0.21.2.md](docs/version-0.21.2.md)

## [0.21.1] — «sí» ejecuta tu meta

Nota completa / Full note: [docs/version-0.21.1.md](docs/version-0.21.1.md)

### Fixed
- Tras `/goal`, decir «sí» (o «dale», «hazlo», «ejecuta la meta») ahora ejecuta la meta planificada de verdad: si es una búsqueda, busca en la web y entrega el listado citado a 0 tokens de modelo, corrigiendo typos como «githun» → GitHub, y solo marca pasos/completa si salió. Antes «sí» caía en el saludo genérico.
- Sin meta activa, «sí» pregunta a qué en vez de saludar como robot.

## [0.21.0] — Chase 0.21.0 — desktop de verdad, precios a la vista y foto de Chase

Nota completa / Full note: [docs/version-0.21.0.md](docs/version-0.21.0.md)

### Added
- `/model` con precios de tu API y `/model baratos` ordenado por precio.
- Chase Desktop funcional: resumen vivo, notas del cerebro, paleta `Ctrl+K`, adjuntos, plantillas, exportar, fijar chats y ajustes; foto grande y colorida e icono Windows igual al de la APK.
- Gráficos estadísticos locales a 0 tokens (barras, líneas, histograma, torta, dispersión) desde chat o CSV.
- Fase A/B: índice incremental, bóveda/respaldo cifrados, doctor, cortafuegos de privacidad y herramientas locales nuevas.
- Órdenes OCO Binance Spot con guardarraíles; tabla de 6 modelos pequeños reales probados.

### Fixed
- `/update` valida SHA-256 con línea exacta y no muere con carpeta de instalación de solo lectura.

## [0.20.1] — Chase 0.20.1 — trabajo de campo genérico e instaladores visibles

Nota completa / Full note: [docs/version-0.20.1.md](docs/version-0.20.1.md)

### Added
- Trabajo de campo genérico y local a 0 tokens (`internal/fieldwork`): registro de fincas/Excel/CSV por código, programación de visitas S/N, viáticos, seguimientos y pendientes en lenguaje natural («estado de campo», «viáticos», «finca <código>»).
- Tabla de descarga directa de instaladores por plataforma en el README, junto a los comandos de un solo paso.

### Changed
- Nomenclatura de trabajo de campo 100 % genérica en código, pruebas y documentación; los datos de trabajo viven solo en la carpeta local autorizada.
- Estados del mapa de capacidades actualizados a disponible en estable.

## [0.20.0] — Chase 0.20.0 — grafo, memoria semántica, offline, Binance, trading, expediente y cola de misiones

Nota completa / Full note: [docs/version-0.20.0.md](docs/version-0.20.0.md)

### Added
- Documentación integral bilingüe: mapa de capacidades en README, guías `docs/ARCHITECTURE.md`, `docs/OFFLINE_AND_MODELS.md`, `docs/GRAPH_ENGINEERING.md` y `docs/TRADING.md` (ES/EN) y este changelog.
- Grafo de interconexiones local (desktop/Android/terminal, 0 tokens) y memoria semántica con turbovec-companion del autor, ahora en estable por `/update`.
- Binance Spot seguro solo lectura + `binance_order_test`, motor de trading/TA con puente MT4/MT5 seguro, modelos pequeños offline y créditos/donaciones activados (Binance y cripto).
- Expediente local, cola de misiones S/M/L, verifica DOI, estado de continuidad y hash de evidencia invocables desde el chat a 0 tokens (`internal/casework`, `internal/missionqueue`, `internal/research`, `internal/recovery`, `internal/opsverify` cableados en `internal/agent`).

### Fixed
- Fixture de Tailscale con IP de ejemplo (nunca la real) y estado de pruebas fuera del repo: notas/agenda/copia sin ruta de estado van a carpeta temporal.

## [0.19.6] — Chase 0.19.6 — maratón de pruebas, 20 idiomas y sin filtros propios

Nota completa / Full note: [docs/version-0.19.6.md](docs/version-0.19.6.md)

- **Maratón de pruebas reales:** 353 tareas en cuatro frentes (router, manos locales y seguridad, CLI/setup/desktop y batería final), a 0 tokens y sin claves. Los fallos encontrados se corrigieron con pruebas de regresión: cálculo con errores de tecleo y operaciones en palabras, unidades, mercado/notas/agenda sin…
- **Setup en 20 idiomas:** español, inglés, portugués, francés, alemán, italiano, neerlandés, ruso, chino, japonés, jemer, coreano, hindi, árabe, vietnamita, tailandés, indonesio, turco, polaco y ucraniano, más otro idioma declarado por su código ISO. La elección se guarda (`CHASE_LANG`) y se aplica al chat, a los…
- **Sin filtros propios de contenido:** Chase no bloquea temas ni sermonea; quedan solo los guardarraíles de seguridad operativa y legalidad real (secretos, confirmación de acciones destructivas, anti-SSRF, sin shell encubierto). Si el proveedor o el modelo elegido rechaza algo, Chase lo declara como decisión de ese…
- **OpenRouter recomendado primero** en setup y Android, con APIs oficiales y modelos locales como alternativas sugeridas; la compatibilidad con configuraciones ya existentes sigue funcionando en silencio, sin recomendarlas.
- Consolidación del árbol completo (herramientas locales, modelos auxiliares por categoría, desktop, texto largo, actualización en Windows y documentos bilingües) con `go vet ./...` y `go test ./...` completos en verde antes de publicar. Instaladores Linux, Windows, macOS, Termux, paquetes .deb y APK Android con…

## [0.19.5] — Chase 0.19.5 — OpenRouter recomendado, sin plataformas grises

Nota completa / Full note: [docs/version-0.19.5.md](docs/version-0.19.5.md)

- **OpenRouter es el proveedor recomendado** y el primero en `chase setup` y en Android Configurar: Enter lo escoge, la URL viene automática y solo pegas tu clave.
- Chase sugiere **OpenRouter**, las **APIs oficiales** de cada plataforma (Google, OpenAI, Groq, Together, DeepSeek, Mistral, xAI) o un **modelo local** en tu equipo (Ollama, LM Studio, llama.cpp, LocalAI, vLLM, Jan, GPT4All).
- **No se nombran ni se recomiendan plataformas grises** en setup, Android, README ni documentación vigente.
- Una configuración compatible ya existente **sigue funcionando en silencio** para no romper nada, con nombre genérico en status e identidad; al reconfigurar, la sugerencia es migrar a OpenRouter, una API oficial o un modelo local.
- Incluye los modelos auxiliares por categoría y las herramientas locales anticipatorias de la tanda anterior, siempre con herramientas locales primero.
- **Termux arreglado:** `chase setup` ya no responde «Ese comando no lo conozco todavía: /data/data/com.termux/...». El binario de Termux ahora es linux/arm64 estático (el de Android recibía su propia ruta como primer argumento) y Chase además descarta esa ruta duplicada si un lanzador la inserta.

## [0.19.4] — Chase 0.19.4 — informe de mejoras con notas reales

Nota completa / Full note: [docs/version-0.19.4.md](docs/version-0.19.4.md)

- **Informe de mejoras real**: `/update` arma el informe primero desde el documento de versión del tag (`docs/version-X.Y.Z.md`), no desde el texto genérico que traía el cuerpo de la release; las notas de la release quedan de respaldo.
- **Releases con notas de verdad**: el workflow de publicación usa `docs/version-X.Y.Z.md` como cuerpo de la release, para que el informe que Lucas ve al actualizar sea el de esa versión.
- Incluye todo lo de la 0.19.3: `/update` a secas se actualiza solo, informe pequeño de mejoras y carita Shih Tzu en código al iniciar, con Windows sin Access denied.

## [0.19.3] — Chase 0.19.3 — /update solo, informe de mejoras y carita Shih Tzu

Nota completa / Full note: [docs/version-0.19.3.md](docs/version-0.19.3.md)

- **`/update` a secas se actualiza solo**: sin «/update aplicar» (el alias viejo sigue valiendo). «busca actualizaciones» solo consulta y avisa.
- **Informe pequeño de mejoras al actualizar**: título y viñetas de las notas de la release; si la API de GitHub dio 403, salen del documento `docs/version-X.Y.Z.md` del tag. También se muestra si ya estás al día. Nunca bloquea la actualización.
- **Carita Shih Tzu en código** al iniciar el chat en terminal y el desktop, con moño, orejas largas y barba, sin imágenes.
- **Windows sin Access denied** (consolidación M-197): el ejecutable en uso se aparta a nombre único con reintentos, y si Windows no lo deja mover, la versión nueva queda preparada y se aplica sola al salir de Chase.

## [0.19.2] — Chase 0.19.2 — auditoría profunda de errores

Nota completa / Full note: [docs/version-0.19.2.md](docs/version-0.19.2.md)

- **Lista del mercado**: nombre canónico único; lo agregado «al mercado» se lee con «lista del mercado», «¿qué hay en la lista del mercado?» y «anota leche en la lista del mercado» va a la lista, no a una nota suelta.
- **Secuestros de ruta**: un PDF con verbo de acción (borra, copia, mueve, abre) va a manos locales, no a la ficha PDF; «quiero empezar a cultivar café» ya no cae en onboarding; el gasto en fertilizante ya no cae en presupuesto de tokens; «una tarea grande en gestión» sin verbo ya no crea encargo para Gemini; «borra…
- **Manos locales**: variantes «muéstrame / dime qué hay / qué archivos hay / abre descargas / en mi carpeta» listan la carpeta correcta a 0 tokens.
- **Seguridad manos locales**: `Run` niega intérpretes (python/node/pwsh…), `printenv`/`env`, argumentos sensibles o fuera de raíces, y el hijo corre sin claves en el entorno. Symlinks: ancestro enlazado con cola inexistente ya no escribe fuera; `Search` no sigue enlaces. Papelera con nombres únicos y copia entre…
- **Configuración**: el `chase.env` del usuario gana sobre un `chase.env` viejo en la carpeta actual; `CHASE_UPDATE_*` nunca se toma de archivo; setup y cerebro viven en datos del usuario en Linux/macOS/Windows, no relativos a la carpeta actual.
- **Instaladores**: verifican SHA-256 contra `SHA256SUMS.txt` antes de expandir (Windows y Linux/macOS/Termux), PATH de la sesión actual siempre, segmentos exactos, temporal único, TLS 1.2 y chequeo de 64 bits en Windows.

## [0.19.1] — Chase 0.19.1: correo, nubes y Tailscale

Nota completa / Full note: [docs/version-0.19.1.md](docs/version-0.19.1.md)

- **Correo IMAP solo lectura** (`EXAMINE` + `BODY.PEEK`, nunca envía ni marca leído): Gmail, Outlook, Yahoo, iCloud y Zoho se detectan por el dominio; solo pegas correo y clave de aplicación en `chase.env`. «revisa mi correo», «correos sin leer».
- **Nube WebDAV** (Nextcloud/ownCloud): «lista mi nube».
- **Drive/OneDrive/Dropbox/S3 vía rclone** ya configurado por el dueño: «lista mis nubes», «nube drive». Solo lectura.
- **Tailscale** por CLI local sin configurar nada, o API oficial donde no hay CLI: «estado de tailscale» con tus dispositivos.
- Entradas en el catálogo «conectores», variables en `.env.example` y documentación bilingüe. Credenciales solo en `chase.env` (600), nunca impresas.

## [0.19.0] — Chase 0.19.0 — Conectores, MCP y CLI diversos

Nota completa / Full note: [docs/version-0.19.0.md](docs/version-0.19.0.md)

- Registro único `internal/connectors` compartido por terminal, desktop, Android, Termux y Linux: conectores, MCP HTTP/stdio con plantillas apagadas y CLI local detectado.
- Chat: `conectores`, `lista mcp`, `lista cli` a 0 tokens; `mcp <id> [herramienta {json}]` solo lectura por defecto y confirmación para actuar; `cli git status` con confirmación, sin shell.
- Terminal `chase connectors/mcp/cli`, desktop con botón y `/api/connectors`, Android con botón y configuración cifrada. En APK MCP HTTP sí, stdio/CLI del sistema no (sandbox); en Termux sí.
- Config propia `CHASE_CONNECTORS_JSON`/`CHASE_CONNECTORS_FILE`; secretos solo por variables nombradas.

## [0.18.3] — Chase 0.18.3 — /model: modelos de tu API, cambio en vivo

Nota completa / Full note: [docs/version-0.18.3.md](docs/version-0.18.3.md)

- `/model` lee el catálogo vivo de la API configurada (`GET {base}/models` con tu clave, 0 tokens de modelo) y lo muestra numerado, con precio por 1M de tokens cuando la API lo publica (OpenRouter lo hace) y marca `← actual`. Nada de listas quemadas que se pudren: lo que ves es lo que tu clave puede usar.
- `/model <palabra>` filtra (ej.: `/model flash`, `/model deepseek`, `/model free`); si hay más de 50, muestra 50 y pide filtro.
- `/model <número>` o `/model <id-exacto>` cambia el modelo diario; `/model fuerte <número|id>` cambia el fuerte. También en lenguaje natural: «qué modelos hay», «cambia el modelo a X», «modelo actual».
- El cambio se aplica **en vivo, sin reiniciar**, y se guarda en `chase.env` (`CHASE_MODEL_CHEAP` / `CHASE_MODEL_STRONG`) preservando el resto del archivo y sus claves (0600). La última lista numerada se cachea junto al ledger (`model-list.json`), así el número vale también en el siguiente mensaje o en Telegram.
- Sin API configurada, responde guiando a `chase setup` en vez de fallar. Si la API no responde, declara el error y no cambia nada.
- Pruebas nuevas `TestModelCommandListFilterSwitchPersist` y `TestModelCommandNoAPI` (catálogo falso con auth y precios: listar, filtrar, cambiar por número e ID, fuerte, persistir sin tocar la clave, lenguaje natural) en verde en servidor, con `go vet` limpio en model/envfile/agent.

## [0.18.2] — Chase 0.18.2 — listar Descargas sin secuestro de notas ni onboarding

Nota completa / Full note: [docs/version-0.18.2.md](docs/version-0.18.2.md)


## [0.18.1] — Chase 0.18.1 — /update sin depender de la cuota de la API de GitHub

Nota completa / Full note: [docs/version-0.18.1.md](docs/version-0.18.1.md)


## [0.18.0] — Chase 0.18.0 — manos locales seguras

Nota completa / Full note: [docs/version-0.18.0.md](docs/version-0.18.0.md)


## [0.17.2] — Chase 0.17.2 — selector de modelos de OpenRouter en `chase setup`

Nota completa / Full note: [docs/version-0.17.2.md](docs/version-0.17.2.md)

- Al escoger **OpenRouter** en el instalador guiado, Chase ahora pregunta qué modelos quieres, como pidió Lucas tras probarlo en Windows: primero el **modelo diario** (Enter = `openrouter/auto`, o DeepSeek V4.1 Flash, Gemini 3.5 Flash, GPT-4o mini, Claude Haiku 5.5, u otro ID exacto del catálogo) y luego el **modelo…
- Sin fricción nueva: la URL sigue automática, solo pegas tu clave, y con dos Enter queda igual que antes (`openrouter/auto`, sin modelo fuerte).
- Lo escogido se guarda en `CHASE_MODEL_CHEAP` / `CHASE_MODEL_STRONG` de tu `chase.env`.
- Actualiza con `/update` o repite el instalador de tu sistema.

## [0.17.1] — Chase 0.17.1 — corrección del panic en Windows al abrir `chase`

Nota completa / Full note: [docs/version-0.17.1.md](docs/version-0.17.1.md)

- Corregido el `panic: slice bounds out of range [:-1]` en `sessionPath` al escribir `chase` en Windows: la ruta del ledger usa barras invertidas (`examples\cerebro\.ledger.jsonl`) y el código buscaba `/` a mano. Ahora usa `filepath`, el separador nativo de cada sistema, con prueba de regresión.
- Sin cambios de comportamiento en Linux/macOS/Android: las sesiones siguen guardándose junto al ledger, a 0 tokens.
- Actualiza con `/update` o repite el instalador de tu sistema.

## [0.17.0] — Chase 0.17.0 — chat local primero

Nota completa / Full note: [docs/version-0.17.0.md](docs/version-0.17.0.md)

- `chase` abre el **chat en terminal**, como Hermes. Sin Telegram, sin WhatsApp, sin bot.
- `chase desktop` abre el **chat de escritorio** local (127.0.0.1, navegador, acceso directo en Windows).
- OpenRouter y demás proveedores conocidos vienen **listos** en `chase setup`: URL y modelos automáticos, solo pegas la clave.
- La configuración `chase.env` se carga sola; en Windows vive en `%LOCALAPPDATA%\Chase\` y el instalador agrega Chase al PATH y crea acceso directo.
- La clave ya no se ve al escribirla en Windows (eco apagado).
- Telegram, WhatsApp y GemBridge quedan opcionales, por defecto no.

## [0.16.0] — Chase v0.16.0 — Proveedores en lista desplegable y README vivo

Nota completa / Full note: [docs/version-0.16.0.md](docs/version-0.16.0.md)

- **Lista desplegable de proveedores** en `chase setup` y en Android **Configurar**, desde un registro canónico único (`internal/model/providers.go`): un proveedor compatible (preset de entonces), OpenRouter, 9Router local, OmniRouter.app, Google Gemini, OpenAI, Groq, Together AI, DeepSeek, Mistral AI, xAI, OmniRoute…
- `CHASE_PROVIDER` elige preset; cada clave se lee solo para su proveedor (`OPENROUTER_API_KEY`, `NINE_ROUTER_API_KEY`, `OMNI_API_KEY`, `OMNIROUTE_API_KEY`, …) y nunca se manda en silencio a otro host. URL base y modelos quedan editables y mandan sobre el preset.
- OpenRouter recibe atribución opcional `HTTP-Referer` / `X-OpenRouter-Title`; los gateways locales sin clave en loopback ya cuentan como modelo disponible.
- **README creativo ES/EN** con ilustraciones nuevas de Chase en la finca cafetera y eligiendo proveedor, además de los diagramas SVG de arquitectura, tokens, herramientas, GemBridge opcional y plataformas.

## [0.15.0] — Chase v0.15.0 — Suite avanzada Excel/PDF/repos

Nota completa / Full note: [docs/version-0.15.0.md](docs/version-0.15.0.md)

- **Excel/tablas:** `auditor-hojas-calculo`, `diff-planillas`, `consolidador-tablas`, `costos-desde-tabla`. Formatos numéricos colombiano `1.234,56` y estándar `1,234.56`.
- **PDF:** `buscar-en-pdf` con cita de página, `diagnostico-pdf` con escaneado/cifrado declarado y `tablas-pdf` heurístico declarado.
- **Repos:** `mapa-repo`, `extraer-reglas-repo`, `idea-a-plan-repo`, `impacto-aplicacion`, `auditor-readme-secretos` (sin mostrar valores), `auditor-cerebros-sync` (solo metadatos) y `selector-stack-ubuntu`.

## [0.14.2] — Chase 0.14.2 — contrato Chase ↔ GemBridge v1

Nota completa / Full note: [docs/version-0.14.2.md](docs/version-0.14.2.md)

- Contrato compartido [contrato-chase-gembridge.md](docs/contrato-chase-gembridge.md) en ambos repos.
- Encargos con rutas permitidas y formato exacto; verificador mecánico endurecido: encabezado de evidencia, hashes SHA-256 contra disco o `archivos_tocados: ninguno`, secretos rechazados sin eco, temporales rechazados.
- Companion Go 0.11.1 rechaza la misma entrega mala al entregar y da dossier compacto al reclamar.
- Sin GemBridge, Chase sigue 100 % local.

## [0.14.1] — Chase 0.14.1 — cableado en vivo con Gemini por GemBridge

Nota completa / Full note: [docs/version-0.14.1.md](docs/version-0.14.1.md)

- Gemini reclama y entrega encargos por GemBridge con `workflow_chase_encargos` (companion Go 0.11.0, 50 herramientas): list → claim con lease atómico → heartbeat → deliver con evidencia.
- Chase verifica solo al listar encargos, 0 tokens, sin mensajero.
- Sin GemBridge, Chase sigue 100 % local.

## [0.14.0] — Chase 0.14.0 — Motor determinista de planificación y ejecución

Nota completa / Full note: [docs/version-0.14.0.md](docs/version-0.14.0.md)


## [0.13.0] — Chase 0.13.0 — Catálogo maestro de 120 herramientas

Nota completa / Full note: [docs/version-0.13.0.md](docs/version-0.13.0.md)


## [0.12.0] — Chase 0.12.0 — Herramientas universales

Nota completa / Full note: [docs/version-0.12.0.md](docs/version-0.12.0.md)


## [0.10.4] — Chase 0.10.4

Nota completa / Full note: [docs/version-0.10.4.md](docs/version-0.10.4.md)


## [0.10.3] — Chase 0.10.3

Nota completa / Full note: [docs/version-0.10.3.md](docs/version-0.10.3.md)


## [0.10.2] — Chase 0.10.2

Nota completa / Full note: [docs/version-0.10.2.md](docs/version-0.10.2.md)


## [0.10.0] — Chase v0.10.0

Nota completa / Full note: [docs/version-0.10.0.md](docs/version-0.10.0.md)


## [0.9.1] — Chase v0.9.1 — parche estable

Nota completa / Full note: [docs/version-0.9.1.md](docs/version-0.9.1.md)

- **Totales en español sin ruido flotante**: un total como 23.038.519,10 ya no se imprime «23.038.519,1000000015». El formato español usa la forma corta exacta y agrupa miles con punto y decimales con coma, también en el informe de ahorro (1.234.567 tokens; en inglés 1,234,567).
- **Seguro de crédito nunca ignorado**: «seguro de vida de 15000 COP mensual» (fijo) o «seguro de 0,05% mensual sobre el saldo» (decreciente) entran en la cadena con seguro total, cuota con seguro y total pagado con seguro.
- **Delegados en la medición**: los turnos pasados a otro agente (delegate/GemBridge) se cuentan aparte en el informe de 14 días; nunca como turnos a 0 tokens ni como ahorro evitado.
- **`.gitignore` de secretos**: `.env`, `.env.*` y `*.env` quedan ignorados; solo entra la plantilla `.env.example`.

## [0.9.0] — Chase v0.9.0 — versión estable

Nota completa / Full note: [docs/version-0.9.0.md](docs/version-0.9.0.md)

- **Encadenamiento multi-paso a 0 tokens** ([encadenamiento-multi-paso.md](docs/encadenamiento-multi-paso.md)): los problemas serios que antes salían 0/25 sin modelo —finanzas, regresión/estadística y dosis/café— se resuelven ahora en el binario, sin modelo y sin red, con pasos numerados, fórmula con números sustituidos y…
- **Memoria semántica local y primera carpeta en 2 minutos** ([memoria-semantica-primera-carpeta.md](docs/memoria-semantica-primera-carpeta.md)): «mi primera carpeta es ~/Libros» indexa recursivo con dedup SHA-256 y «busca abonado en mi carpeta» responde con citas por archivo y página/capítulo/hoja. La búsqueda híbrida…
- **Medición real de ahorro de 14 días** ([medicion-ahorro.md](docs/medicion-ahorro.md)): el ledger local separa gasto medido del proveedor, turnos respondidos y ahorro evitado estimado con su línea base declarada. Se pide en lenguaje natural («informe de ahorro de 14 días»), con botón en el APK o `chase -usage-days 14`.…
- **Voz y OCR nativos en Android** ([voz-ocr-android.md](docs/voz-ocr-android.md)): dictado con el reconocedor del sistema, lectura en voz alta local y OCR Tesseract 5 en español en el teléfono, con confirmación del dueño antes de cualquier acción. En esta versión estable el payload OCR va empaquetado en el APK: el…

## [0.8.0] — Chase v0.8.0 — versión estable

Nota completa / Full note: [docs/version-0.8.0.md](docs/version-0.8.0.md)

- 17 herramientas locales embebidas en Go a 0 tokens: calculadora, conversiones con arroba y carga de café, fechas, porcentaje, interés, densidad de siembra, dosis de fertilizante, regla de tres, promedio, texto, hash, UUID, contraseña, JSON, base64 y URL. Di «herramientas» y Chase lista el catálogo.
- Router tool-first: herramienta local primero, luego web citada, luego modelo. Lo frecuente no quema tokens.
- Citas tipo Perplexity por defecto, con puerta determinista que bloquea citas inventadas o ausentes, y modo «solo fuentes: <tema>» a 0 tokens.
- Endurecimiento: cercado system/user anti-inyección, truncamiento como fallo reintentable y fallback automático en cadena al siguiente modelo más barato.
- Plataformas sin desgastar Android: sus límites del APK se documentan honestos sin imponerlos a Linux, Mac, Windows ni Termux. Reto móvil universal con iPhone futuro y sin depender de Google Play; el tamaño del archivo no importa, el presupuesto de tokens sí.

## [0.7.0] — Chase v0.7.0 — versión estable

Nota completa / Full note: [docs/version-0.7.0.md](docs/version-0.7.0.md)

- Recordatorios completos con snooze, recurrencias y resumen de la mañana, sobre el cron seguro sin shell.
- Bóveda de notas, listas y tareas separada de la memoria episódica, con reemplazo por entidad y borrado explícito.
- Notas de voz económicas en Telegram y WhatsApp, con límites antes de descargar y una sola transcripción configurable.
- Clima sin clave, titulares RSS deduplicados y TRM oficial del dólar, citados con fuente y hora.
- Lectura de archivos CSV, XLSX, ODS, DOCX, ODT y JSON en el binario, con ficha y totales a 0 tokens.
- Estado atómico con locks y `schema_version`, ledger por chat, anti-inyección indirecta, PDF por etapas con BM25, fallback con backoff y circuit breaker.
