# Estado actual de Chase: herramientas y citas

[Español](ESTADO.md) · [English](ESTADO.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Foto honesta de Chase hoy: qué herramientas ya viven en el binario,
cuáles citan fuentes externas y cómo, y qué sigue pendiente. Este
documento no anuncia nada que no exista: «en el binario» significa
que el código vive en un paquete `internal/` con pruebas; lo demás
se marca como pendiente o candidato. Diseño de fondo:
[herramientas-locales.md](herramientas-locales.md) ·
plataformas: [plataformas.md](plataformas.md) ·
mini sistema operativo: [sistema-operativo-chase.md](sistema-operativo-chase.md).

## Versión y base

- **Versión del código 0.73** (instaladores por versión estable), probada con `go vet`, `go test ./...`
  y corrida `-dry` en CI. Notas: [version-0.73.md](version-0.73.md). La versión
  vive en `internal/buildinfo` (`Version = "0.73"`); esta página debe
  coincidir con ese valor, y `go run ./tools/checkversion` lo exige en CI.
- **Ola de 20 módulos Go puro cableada y guardia de secretos en adjuntos (0.73)**: `sparkline-svg`, `area-svg`, `mann-whitney`, `saas-nrr`, `van-tir`, `var-paper` (solo análisis/paper) y `pine-plantilla` (`bollinger`/`macd`/`donchian`/`supertrend` + validador v5); `CheckAttachableText` en `crear_pdf`; `salidasTTLFromEnv()` (`CHASE_OUTPUT_TTL_DAYS`) en `carpetaSalidas()`. Conteo real: 163 entradas / 282 nombres invocables locales a 0 tokens. Notas: [version-0.73.md](version-0.73.md).
- **Suite ofimática real, gráficos embebidos en PDF, RAG persistente y catálogo de 105 mejoras (0.72)**: nuevas herramientas `crear_pdf` (con directiva `GRAFICO:` vía `internal/graficos` → JPEG), `crear_word` (`.docx`) y `crear_pptx` (`.pptx`) adjuntas en `a.pendingFiles`; test de regresión anti falsa negativa; limpieza automática TTL de `<Cerebro>/salidas` (`salidas_gc.go`); `semsearch.LocalStore` cableado al agente (`rag-store.jsonl`); `AdaptiveBatchWorkers(ramMiB, cpus)` en `internal/tools/parallel_batch.go`; constantes de seguridad PDF alineadas (`internal/documentos/pdf/limits_unify.go`); y hoja de ruta en [100-mejoras-proxima-generacion.md](100-mejoras-proxima-generacion.md). Notas: [version-0.72.md](version-0.72.md).
- **Híbrido local+API y auxiliares propios (0.71)**: lo diario corre con el modelo local descargado a 0 costo y la API paga queda como modelo fuerte y primer respaldo (`CHASE_HYBRID=local-api`); al instalar el modelo local también baja el paquete auxiliar propio (~360 MB: embeddings Nomic, transcripción Whisper small, voz Piper es y rerank MS MARCO en `auxiliares/`), embeddings arranca en su propio motor y `/status` declara modo híbrido y paquete medido en disco. Descarga con progreso real: variantes «como vam», estado atómico con frescura/velocidad/estimación, anti-duplicado, latido cada minuto y plazo propio de 6 horas. Notas: [version-0.71.md](version-0.71.md).
- **Diez frentes Go puro a 0 tokens (0.70)**: automejora reforzada, RAG persistente concurrente, `fuzzy-match`, `simhash-dup`, `extraer-claves`, `json-patch`, `grafico-svg` con dispersión, `walkforward-paper` (solo análisis), `cola-mmc` y `html-a-md`; conteo real 156 entradas / 275 nombres invocables locales. Notas: [version-0.70.md](version-0.70.md).
- **115 módulos Go puros cableados, allowlist segura en `ejecutar_modulo`, flujo imagen/video estándar, gates en Go puro y Android/Termux alineado (0.69)**: `internal/modulos` expone 115 comandos reales (`chase modulos`), reduciendo `scripts/paquetes-experimentales.txt` de 117 a 2 paquetes solo de pruebas (`internal/datosgis`, `internal/fakemodel`). El modelo accede únicamente mediante `ejecutar_modulo` respaldado por `modulos.RunSafe` (allowlist pura sin disco/red/WASM/`storage-gc`). `internal/model/media_flow.go` e `internal/agent/media_gen.go` completan el flujo estándar (no explícito) de imagen/video con *polling*, descarga acotada y recibo SHA-256. Gates de CI migrados a Go puro (`tools/checkreach` y `tools/checkversion`). Bomba de fecha corregida en `TestPruebas1000NaturalForms`, 7 avisos `golangci-lint` resueltos en `internal/modulos`, y los 6 subcomandos nuevos añadidos a `normalizeArgs`/`reorderModeAfterFlags` para Termux/APK. Notas: [version-0.69.md](version-0.69.md).
- **Rerank híbrido RRF+MMR, tomador de decisiones calibrado, citas Perplexity, 100 mejoras filosóficas, herramientas sin IA, automejora por uso, 8 presets MCP y 30 skills (0.68)**: `internal/semsearch` (`RerankHybridMMR`, `Decide`), síntesis web con hasta 5 fuentes numeradas `[1]..[5]`, dominio real y validación de citas; `internal/agent/sin_ia_tools.go` (`/sinia`, `rerank:`, `decidir:`, `/idioma`, `revisar secretos:`, `redactar pii:`, `limpiar url:`, `compactar texto:`, `chequear honestidad:`, `evaluar freno:`, `mapa repo`, `buscar codigo:`, `buscar simbolo:`, `inspeccionar git`); `internal/automejora/aprendizaje_uso.go` (`uso.json` redactado con umbrales y propuestas siempre con aprobación del dueño); `internal/connectors/presets.go` (8 plantillas MCP desactivadas por defecto sin secretos); 30 skills embebidas; `chase filosofia`, `chase config`, `chase repomap`, `chase patch preview|apply|rollback`, `chase compact`; `internal/desktop` con CSP nonce, cookie HttpOnly SameSite=Strict, SSE `/api/chat/stream` y trazas `p50`/`p95`. Notas: [version-0.68.md](version-0.68.md).
- **Guardianes de evidencia (0.67, M-556/M-560)**: `internal/guardianes` Go propio, comando `/guardianes` (35 comandos), latido con lease y estado desconocido, puerta de evidencia con canario, juez contra log real, QA con regresion, permisos sin autoaprobacion, cuota con frescura y aprendizaje con confirmacion; diez repos con licencia verificada, ninguno instalado. Notas: [version-0.67.md](version-0.67.md).
- **Red segura y puerta de auditoria (0.66, M-545)**: `internal/redsegura` Go propio, comando `/redsegura`, reputacion declarada, fallar cerrado, patrulla, cuota con caducidad y puerta de siete candidatos; sin proxy de terceros ni multicuenta. Notas: [version-0.66.md](version-0.66.md).
- **Auxiliares OpenRouter en un paso y modelos locales por clase (0.62, M-437)**: poner la API de OpenRouter basta para que Chase descubra el catálogo completo, proponga por clase la opción barata, la equilibrada y la de calidad, y con `/model auxiliares activar` deje el paquete equilibrado (embeddings, rerank, decisión, transcripción, voz, imagen, generación de video, visión, video y decisión de audio) según el catálogo real, con tope mensual declarado de US$5, registro auditable sin texto ni claves y puerta de privacidad que nunca deja salir credenciales ni datos sensibles a un auxiliar; sin API, Chase sigue en modo local. Las mismas clases pueden correr en el equipo con modelos descargables por clase desde Hugging Face, solo con confirmación, licencia verificada, tamaño exacto y SHA-256 comprobado, con motores externos opcionales y nunca CGO en el binario. Notas: [version-0.63.md](version-0.63.md).
- **Cierre del delta de la auditoría (0.60, M-398)**: guard anti-CSRF `Origin`/`Sec-Fetch` con cuerpo acotado en el panel web local, entorno de lista blanca sin claves para llama.cpp, Bearer estricto sin fugas de listener/stream en la API desktop, GGUF de Hugging Face sin huella SHA-256 falla cerrado, scripts Go con `GOTOOLCHAIN=local` y verificador Ed25519 del actualizador en diseño sin clave privada. Notas: [version-0.60.md](version-0.60.md).
- **Endurecimiento auditoría Gemini (0.59, M-393)**: shell de lista blanca sin escape por enlaces simbólicos ni banderas con ruta, salida de subprocesos acotada durante la ejecución, plugins WASM que mueren con el timeout, Hugging Face sin perder mayúsculas del repo/archivo GGUF, CI con la versión de Go de `go.mod` y compuerta `-race` ampliada a `agentico`, `desktop`, `fuentemodelo`, `localmodel`, `wasmplugin`, `budget` y `cmd/chase`. Notas: [version-0.59.md](version-0.59.md).
- **Fuentes de modelo y capa agéntica sin tool-calling (0.58, M-386)**: el usuario escoge automático según su equipo, Hugging Face con licencia a la vista antes de descargar el GGUF y sin token obligatorio, Ollama o llama.cpp detectados sin embeber motor ni precargar, API pegando su clave o determinista; y un modelo sin capacidades agénticas trabaja porque propone texto y Chase ejecuta en Go con planificador determinista, lista blanca, aprobación, goroutines acotadas, scripts autorizados en alcance, verificación y reintento. Superficies: `chase modelo ayuda`, frases en el chat, selector en Chase Desktop (`/api/modelo/fuentes`, `/api/modelo/fuente`) y bloque `modelo` en `chase doctor --json` para ChaseOS y el asistente. Notas: [version-0.58.md](version-0.58.md).
- **Cosecha GitHub adicional P0/P1 segura (0.57, M-386)**: paquete `internal/cosechagithub` en Go puro con solo biblioteca estándar, sin copiar código ajeno ni dependencias nuevas: MCP con lista blanca y aprobación por herramienta de un solo uso, catálogo MCP aislado por licencia y permisos, memoria BM25 local exportable a Markdown con escaneo de secretos, propuestas revisables y grafo de relaciones, pasarela con presupuesto en pesos, caché y failover por costo, plan de navegador aprobado sin evadir muros complementando Lightpanda, almacén JSONL sin CGO como patrón equivalente declarado a SQLite, vigilancia de carpetas autorizadas con debounce, snapshot con manifiesto y deshacer, referencias a llavero sin texto plano, backoff con tope, automatizaciones declarativas reanudables, límites de herramientas, detección opcional de Ollama/LocalAI, panel local ligero, verificador independiente, compresión reversible de contexto y formularios de terminal. Superficies: `chase cosecha ayuda`, `chase doctor --json` como autoprueba verificable por ChaseOS y la vitrina, y `/api/cosecha/doctor` en Chase Desktop con configuración compartida `CHASE_COSECHA_DIR`. Honesto: SQLite sin CGO, chromedp, go-git, keyring y TUI Charm no entran como dependencias; entran sus patrones seguros medidos en casa, y lo rechazado del informe no entra.
- **Explorador seguro de archivos (0.53)**: patrones de la auditoría RustyFiles reimplementados en Go (`internal/archivos`, solo biblioteca estándar) y subcomando `chase archivos`: enumeración paginada cancelable, vista previa con límites sin seguir enlaces, ZIP/tar de solo lectura con defensas contra rutas que escapan, enlaces y bombas, copia/movimiento con plan, conflictos, recibo y hash, cuarentena/restauración con manifiesto, renombrado masivo con vista previa y deshacer, búsqueda por nombre con cobertura declarada y registro de efectos. No copia Rust/GPUI ni activa Ferry. Notas: [version-0.52.md](version-0.52.md).
- **Reparación del cambio de modelo (0.51)**: del reporte en vivo de Lucas (2026-12-22 12:59, escribió «gpt-6.3-astra» en Telegram, Chase anunció «guardado en chase.env y activo desde ya» y /model lo marcaba diario y fuerte, pero la respuesta siguiente llamó glm-5.3-flash y el aviso de respaldo nombró ese como principal). Raíz probada en el servidor: cada canal es un proceso con su cliente en memoria y la elección se guardaba en ./chase.env relativo al directorio de cada servicio, mientras el arranque carga el entorno de systemd y ese archivo nunca manda sobre una variable ya puesta; al reiniciar o cambiar de canal, el motor volvía al modelo del entorno. Ahora la elección del dueño (diario, fuerte y auxiliares) vive en un estado compartido `modelo-actual.json` (`CHASE_MODEL_STATE` o junto al ledger) que todos los canales leen antes de cada turno y al arrancar: cambiar de modelo en un canal manda en la llamada siguiente de todos, sin reiniciar, y sobrevive al reinicio. /model y /status muestran el modelo efectivo y su fuente; una elección guardada para otra base se ignora declarada; el aviso de respaldo nombra el principal real escogido, también si estaba en enfriamiento. Regresión con el caso exacto entre canales y tras reinicio. Honesto: WhatsApp del servidor sigue `allowlist=0 numeros` (falla cerrado, estado conocido), ChaseOS quedó en 0.49 y esta corrección entra en su siguiente pasada, sin probar aún en el Reno7 real. Notas: [version-0.51.md](version-0.51.md).
- **Reparación del bucle que giraba en silencio (0.50)**: del reporte en vivo de Lucas (2026-12-22, «chase no está respondiendo»): un turno de Telegram pidió `estado_chase` 19 veces variando argumentos en ~51 s de silencio sumando 90.021 tokens de entrada, porque la guarda anti-bucle solo cazaba la llamada exacta. Ahora la misma herramienta se ejecuta máximo cuatro veces por turno en las de estado (seis en el resto, ocho en lectura de fuentes, lote paralelo contando entero), tres errores duros seguidos cortan el bucle y ambos casos exigen síntesis final con la evidencia y el hueco declarado; ningún corte (presupuesto, plazo, fallo, JSON inválido, máximo de pasos) entrega el JSON crudo de la herramienta; Telegram renueva «escribiendo…» cada 4 s mientras el turno trabaja. Regresión con el caso exacto. Honesto: WhatsApp del servidor sigue `allowlist=0 numeros` (falla cerrado, estado conocido), ChaseOS quedó en 0.49 y esta corrección entra en su siguiente pasada, sin probar aún en el Reno7 real. Notas: [version-0.50.md](version-0.50.md).
- **TOON, Rustyard y cosecha de rendimiento (0.49)**: pedido de Lucas (2026-12-22, «ambos con ambos mejoremos chase» más RTK, Headroom, Caveman y Context Mode). `internal/toon` codifica y decodifica TOON (spec v4.4) en Go con solo biblioteca estándar —inline, tabular, tabular con clave, grupos anidados uniformes, citado solo cuando hace falta, ida y vuelta JSON sin pérdida— como capa de prompt: resultados web y sesiones van al modelo en TOON solo si miden menos que el JSON compacto (medido en casa: precios 539→288 bytes, gestión 524→289, diagnóstico 303→149) y JSON sigue en APIs, almacenamiento y contratos. `internal/rustyard` busca y compara alternativas Rust en lectura libre e instala solo con la frase exacta del dueño con la app nombrada, nunca por herramienta del modelo, con registro de efectos inciertos y plantilla MCP gobernada `mcp-rustyard` sin cliente duplicado; si la CLI falta, lo explica en humano sin instalarla por su cuenta. `internal/compresion` comprime salidas por familia (tests, git, logs, builds) con código de salida intacto, omisión declarada, bypass y original recuperable, procesa salidas grandes en contexto aislado con resumen y puntero, aplica concisión solo interna (con Lucas, oraciones completas) y suma el tablero «gain» con solo mediciones propias; las observaciones grandes del bucle de herramientas se comprimen antes de entrar al contexto. Superficies: `/toon`, `/rustyard` y `/gain` (32 comandos), frases cerradas, CLI `chase toon|rustyard|gain|comprimir` y herramientas del modelo. Honesto: sin probar aún en el Reno7 real, Rustyard exige su CLI instalada y ChaseOS sigue en 0.39 hasta su frente. Notas: [version-0.49.md](version-0.49.md) · [toon-rustyard-rendimiento.md](toon-rustyard-rendimiento.md).
- **Aprendizaje autónomo programado (0.48)**: paquete `internal/aprendizaje` (pedido de Lucas, 2026-12-22): búsqueda diaria 08:00 y 20:00 e informe 22:00 en la zona del dueño (defecto America/Bogota), ocho temas de Muse en español, inglés, chino y japonés, ventana de 12 horas aplicada (API oficial de X con `start_time` si hay token; web con descarte por fecha y sin fecha no-verificado, nunca novedad), filtrado de duplicados, publicidad y lo ya dominado, lectura en destino del original y de hasta dos enlaces externos, base de conocimientos por categorías con enlace, fecha, función, método y estado, aviso de actualización, skills propuestas en cuarentena sin instalar nada e instalaciones solo con confirmación del dueño. Superficies: `/aprendizaje` en el registro central (29 comandos, solo dueño), frases cerradas («activa el aprendizaje autonomo», «pausa aprendizaje», «ejecuta ciclo de aprendizaje», «informe de aprendizaje», «aprendizaje temas: …»), CLI `chase aprendizaje` y herramienta del modelo de solo lectura. Honesto: sin API de X el X directo puede no verse y parte de los hallazgos son espejos web, los comentarios solo constan si la página los trae, sin probar aún en el Reno7 real y ChaseOS sigue en 0.39. Notas: [version-0.48.md](version-0.48.md) · [aprendizaje-autonomo.md](aprendizaje-autonomo.md).
- **Poda de botones de la app (0.47)**: de la captura del dueño (bienvenida repetida y «Failed to fetch»): pantalla principal con seis controles (☰, Nuevo chat, Panel, Dictar, Foto/Adjuntar, Enviar) y todo lo demás en una sola lista dentro de ☰; botones estáticos 139→84 (76 servidos con proveedor configurado). Fuera duplicados y engañosos (📊 Estado que abría Presupuesto, parrilla CARDS con Reiniciar sin confirmación, Accesos rápidos, Secciones móvil, Captura de campo y Bandeja de frenos nativos); Notas fusionada en Memoria; Grafo/Conectores en Ajustes y Herramientas/Archivos/Presupuesto en el Centro; desktop conserva paleta Ctrl+K. La bienvenida «Empieza ya, sin clave» ya no se inyecta si hay proveedor configurado y el «ya visto» se persiste en el servidor (`<cerebro>/.chase/primer-exito.json`), no en localStorage. Un fallo de red ya no imprime el error crudo en inglés: mensaje humano «Chase se está reiniciando…», reintento automático solo en lecturas idempotentes y botón Reintentar. Honesto: sin probar aún en el Reno7 real y ChaseOS sigue en 0.39. Notas: [version-0.47.md](version-0.47.md).
- **Verificador independiente (0.46)**: paquete `internal/verificador` tipo Canary (diseño y prototipo de Lucas, 2026-12-22): contrato de caso JSON con pedido original, productor distinto del verificador (si coinciden, `fail`), criterios deterministas por tipo de entrega a 0 tokens (archivo/texto contiene y no contiene, JSON, PDF, Excel, cifra recalculada, URL leída en destino, puerta humana), artefactos con hash, afirmación sin evidencia bloquea, efecto externo sin recibo bloquea, secreto bloquea sin mostrar el valor, veredictos `pass`/`fail`/`needs_human`, máximo dos rondas automáticas y a la tercera decide la persona, reporte con hash guardado junto al caso y caché por hash del caso. El modelo adversarial es interfaz opcional apagada por defecto: puede bloquear, nunca aprobar sobre un fallo determinista. Superficies: CLI `chase verificar <caso.json>` (salida 0/1/3) y `chase verificar ejemplo`, comando `/verificar` en el registro central (28 comandos) y herramienta del modelo `herramienta_verificador`. Límites honestos: el conteo de páginas PDF es aproximado por marcadores, la capa adversarial con modelo no viene cableada a un proveedor por defecto y ChaseOS sigue en 0.39. Notas: [version-0.46.md](version-0.46.md) · [verificador-independiente.md](verificador-independiente.md).
- **Potenciación del celular (0.45, Frente D)**: lo pesado se descarga al servidor propio del dueño (`internal/potencia`, API compatible con idempotencia, sin filtrar el token) y sin señal/servidor va a la cola offline en vez de ahogar el teléfono; desahogo de almacenamiento con vista previa y movimiento a papelera solo con frase exacta, nunca borrado definitivo; guía ColorOS verificada (0,5×, 90 Hz, RAM virtual, batería sin restricción) y tablero «potencia estado» con semáforos reales. Superficies `/potencia`, frases del dueño y CLI `chase potencia`. Límites honestos: sin permiso especial no se duermen aplicaciones de otros, falta la prueba en el Reno7 real y ChaseOS sigue en 0.39. Notas: [version-0.45.md](version-0.45.md) · [potencia-celular.md](potencia-celular.md).
- **Fortalecimiento: plazos que cancelan y efectos inciertos (0.44)**: el contexto del turno viaja punta a punta y la filita cancela de verdad al vencer (cupo no reciclado hasta la salida confirmada, huérfanos contados con cota dura; `context.Background` en `internal/agent` 46→4); enjambre con plazo global, `paralelo` con clon propio y recuperación de pánico, `boundedModelCall` con padre y cliente de modelo de dueño único. Registro durable de efectos inciertos (`internal/efectos`, WAL con fsync): cada SMS, llamada, mensaje de Telegram/WhatsApp, scriptlet, llamada MCP/CLI u orden (Binance con clave nativa y sonda autoritativa) se asienta antes de despacharse; lo ambiguo no se repite a ciegas, va a cuarentena visible que el dueño resuelve con frase exacta (`chase efectos`); `Store.Resume()` ya no devuelve pasos externos a pendiente sin consultar el registro. Canales con backpressure y recuperación por mensaje, subprocesos sin contexto 15→0, HTTP con timeouts/semáforo, descargas con contexto y llave, scheduler con lease e inbox WAL con poda. Límites honestos: la cancelación es cooperativa (lo que ignora su contexto queda huérfano contado), sin sonda en el destino lo ambiguo espera la frase exacta del dueño, nada validado aún en equipo real (Reno7 sin señal, Xbox, Linux+Telegram) y ChaseOS sigue en 0.39. Notas: [version-0.44.md](version-0.44.md) · [efectos-inciertos.md](efectos-inciertos.md).
- **APK↔Termux probado en teléfono real (0.43)**: Lucas instaló el APK 0.43 en su OPPO Reno7 el 2026-12-21 y confirmó que sirvió: importó su configuración Gemini de Termux y entró con modelo. La APK sirve con y sin Termux; conceder RUN_COMMAND importa y reinicia; botón «Importar configuración de Termux» con resultado declarado. Notas: [version-0.43.md](version-0.43.md) · guía [apk-termux.md](apk-termux.md).
- **Actualización en Termux y cuidado del celular (0.40)**: `/update` en
  Termux instala en la ruta escribible `$PREFIX/bin/chase`, jamás junto a
  `linker64` ni en rutas del sistema, y el mensaje no inventa systemd ni
  sudo; «mejor mi celular» y «hazte cargo del celular» entran al
  diagnóstico determinista a cero tokens con activación del cuidado diario;
  botón «⬇ Buscar y aplicar actualizaciones» en la APK, que descarga
  `Chase.apk`, verifica SHA-256 contra `SHA256SUMS.txt` y lanza el
  instalador de Android para que el dueño confirme.
- **Campo híbrido y puerta visual (0.39)**: modo campo híbrido offline en
  todas las superficies (local primero, caída al campo con contexto, cola
  idempotente con sincronización al reconectar), Termux al máximo y APK
  cableada a Termux, termuxbridge con aprobaciones atómicas de un solo uso,
  25 skills embebidas con catálogo `/skills`, arnés recursivo gobernado de
  Harness2 en cuarentena, panel webui local con onboarding de tres pasos,
  vistas de chat/diff/aprobaciones/mantenimiento, lanzadores de un clic y
  `START_HERE.md`; Chase Xbox en Modo Desarrollador y `/api` reparado como
  bloque de conexión. Router genérico sobre el catálogo vivo completo de
  proveedores, sin limitarse a dos nombres. De Gemini solo entró lo que no
  destruye Chase: todo aditivo y contrastado.
- **Adopción RAM de jcode (0.38), reconciliada sobre la 0.37 sin perder frentes**:
  daemon único multi-canal (`chase daemon`, `deploy/chase-daemon.service`; **no
  activado en producción** en esta versión, los modos de siempre siguen), cerebro
  atómico con refresco debounce, límite blando `GOMEMLIMIT` con `FreeOSMemory`
  tras picos e idle, hibernación idle de cachés derivadas, inmutables sin copiar
  en el bucle de herramientas, límites declarados en origen, skills/catálogo/motor
  local perezosos y benchmark PSS con compuerta en CI. Medido contra la base 0.30:
  PSS post tabla 200k×8 351.092 → 36.516 KiB (−89,6 %); daemon −29,5 % frente a
  dos procesos; reposo con 200 skills −23,9 %; el pico no baja, por diseño.
  Instaladores e ISO redesplegados en la 0.39 por autorización del dueño.
- **Un solo binario en Go, biblioteca estándar más una única
  dependencia propia versionada** (`github.com/iglm/lectura-web-universal`
  en `go.mod`), sin Python. En Android el mismo binario va embebido en el APK
  como `libchase.so` (arm64-v8a); no hay segunda implementación.
- **Proveedor recomendado OpenRouter** (`https://openrouter.ai/api/v1`, compatible
  con OpenAI), modelo diario `openrouter/auto`, con cadena de
  respaldo automática (`CHASE_FALLBACK_MODELS`, `CHASE_FALLBACKS`).
  Lista desplegable de proveedores en setup/Android: OpenRouter,
  9Router local, OmniRouter.app, Google, OpenAI, Groq, Together,
  DeepSeek, Mistral, xAI, OmniRoute local, LiteLLM, Ollama
  Cloud/local, LM Studio y otro compatible ([proveedores.md](proveedores.md)).
  La API de Google es solo opción de compatibilidad; OpenRouter sigue recomendado y no se recomiendan plataformas grises.
- **Sin clave de modelo, Chase igual trabaja**: determinista +
  memoria, 0 tokens. Presupuesto duro por turno y por día, ledger
  JSONL que nunca guarda el texto de las preguntas, falla cerrado.
- **Canales listos:** CLI, APK con la misma interfaz desktop
  adaptada a celular, Telegram (long polling, pairing aprobado por
  el dueño),
  cron seguro sin shell. GemBridge/Gemini opcional para encargos
  grandes; sin él, Chase sigue completo.

## Herramientas en el binario hoy

Router *tool-first*: la intención natural clara se resuelve con
herramienta local **antes** de que exista prompt; el modelo solo
entra en pregunta abierta o síntesis, con presupuesto y con las
fuentes ya citadas por la herramienta. Todo lo de esta tabla cuesta
0 tokens salvo donde se declara lo contrario.

| Categoría | Qué hace hoy | Paquete |
|---|---|---|
| Tiempo y estado | Hora, fecha, saludo según la hora, identidad y modelo real, `/status`, presupuesto y gasto del día | `internal/router`, `internal/budget` |
| Memoria cerebro | Índice `MEMORY.md` <10 KB + temas + diarios + handoff + carta; búsqueda BM25 con puerta de relevancia (solo fragmentos que caben en presupuesto); la memoria no contamina saludos ni preguntas ajenas | `internal/memory`, `internal/packer` |
| Hilo y texto largo | Últimos artefactos del hilo («¿y eso?» a 0 tokens), texto largo partido en trozos bajo presupuesto, intención natural sin comandos que aprender | `internal/session`, `internal/agent` |
| Notas, listas y tareas | Bóveda de notas/hechos con reemplazo limpio (activa/reemplazada/archivada), listas rápidas, tareas planas; «olvida lo de…» archiva | `internal/notes` |
| Recordatorios y cron | Parser temporal ES/EN («mañana a las 7», «todos los lunes», «días hábiles»), snooze («en media hora», «listo»), resumen de la mañana, exportación `.ics`, cron validado sin shell (un trabajo no programa otro) | `internal/remind`, `internal/schedule` |
| Archivos y documentos | Ficha y lectura de PDF por etapas con búsqueda por palabra; CSV/TSV/XLSX/ODS/DOCX/ODT/TXT/MD/HTML/JSON leídos desde el binario (ZIP+XML), con hojas, columnas, filas y totales/promedios | `internal/pdfread`, `internal/office` |
| Información diaria citada | Clima Open-Meteo sin clave (caché 45 min), titulares RSS/Atom deduplicados, TRM oficial desde datos.gov.co | `internal/daily` |
| Web y enlaces | Lectura de enlaces públicos (metadatos primero, motor lectura-web-universal), búsqueda DuckDuckGo Lite + Wikipedia sin clave encendida por defecto en el APK, SearXNG/Brave/Tavily propios opcionales, X/Facebook oficiales | `internal/web`, `internal/social` |
| Cálculo y conversión | Calculadora segura (sin shell ni eval), porcentajes, interés simple/compuesto, conversión de unidades incluidas arroba = 12,5 kg, carga de café = 125 kg y fanegada = 6.400 m², densidad de siembra, dosis de fertilizante, fechas y plazos | `internal/tools` |
| Texto y utilidades locales | Conteo y utilidades de texto, SHA-256, UUID, contraseñas generadas, JSON, Base64, codificación URL — todo local, sin red ni disco | `internal/tools` |
| Voz | Validación de nota de voz (máx. 5 MiB / 3 min) y **una** transcripción declarada (usa modelo STT, se dice de frente); el texto resultante entra al router de 0 tokens. Eco «Entendí: …». En el APK: dictado y lectura nativos del sistema, 0 tokens (ver [voz-ocr-android.md](voz-ocr-android.md)) | `internal/voice`, `android/` |
| Medición de ahorro | Ledger con turnos + gasto del proveedor (incluidos intentos fallidos; estimación marcada si la API calla), informe real de 14 días en lenguaje natural/CLI/botón APK, ahorro estimado con línea base declarada y cobertura parcial declarada | `internal/budget`, `internal/agent` |
| OCR en el teléfono | Foto por selector/compartir, Tesseract en español cargado solo si su AAR viene empaquetado (payload de la próxima versión estable); sin motor, se declara y la foto no sale del teléfono. Texto confirmado por el dueño, guardar nota a 0 tokens | `android/` |
| Copia y portabilidad | «Haz copia de mis datos» → zip legible (memoria, notas, recordatorios; **nunca secretos**); exportaciones `.ics`/`.csv`/`.md` | uso diario, ver [uso-diario.md](uso-diario.md) |
| Seguridad y estado | Estado atómico con locks y permisos 600, anti-inyección (datos externos cercados como no confiables), anti-SSRF, allowlist que falla cerrado, pairing con expiración, fallback con circuit breaker | `internal/statefile`, `internal/agent`, `internal/model` |
| Delegación opcional | Encargos grandes a Gemini vía GemBridge con lease y verificación por evidencia; opcional, nunca requisito | `internal/delegate`, `internal/gembridge` |
| Grafo y memoria semántica | Grafo de interconexiones del cerebro («grafo», «vecinos de…») y búsqueda semántica local con turbovec-companion y respaldo BM25, 0 tokens | `internal/graph`, `internal/semsearch` |
| Binance y trading seguros | Binance Spot solo lectura + `binance_order_test` (nunca ejecuta dinero real, retiros nunca); motor de trading/TA con riesgo y puente MT4/MT5 seguro | `internal/binance`, `internal/trading` |
| Expediente local | «expediente/cronología/plazos/evidencias/contradicciones … en /ruta» sobre carpeta autorizada, fuente archivo:línea, sin escapar por enlaces, 0 tokens | `internal/casework`, `internal/agent` |
| Ciencia de datos local | Prueba t/ANOVA/chi-cuadrado/IC/regresión múltiple con p, series con remuestreo/estacionalidad/pronóstico con intervalo, lote geo e IDW de suelos, caja/barras agrupadas/PNG adjuntos; herramientas del modelo `analizar_tabla`, `prueba_estadistica`, `serie_tiempo`, `geo_finca`, `graficar_datos`, 0 tokens | `internal/estadistica`, `internal/series`, `internal/geo`, `internal/graficos`, `internal/datatable` |
| Cola, investigación, continuidad, evidencia | Cola S/M/L invocable («cola de misiones», «agrega misión S…»), «verifica doi…» sin citar de memoria, «estado de continuidad» sin volcar contenido, «hash de /ruta» SHA-256 | `internal/missionqueue`, `internal/research`, `internal/recovery`, `internal/opsverify` |

## Citas: cómo responde Chase cuando el dato viene de fuera

Regla de la casa: **sin cita, el dato no se presenta como hecho.**
Toda herramienta que trae datos externos responde diciendo de dónde
salió el dato y de cuándo es, como un buen extensionista.

- **Clima:** «Fuente: Open-Meteo, datos de las 10:15,
  America/Bogota», distinguiendo observación de pronóstico; si viene
  de caché, se declara la edad de la caché.
- **Titulares:** medio (fuente del feed o dominio), hora en
  America/Bogota y enlace de cada titular usado.
- **TRM:** fuente datos.gov.co (TRM oficial) con su fecha de
  vigencia, y la aclaración honesta de que es la tasa diaria de
  referencia, **no** un precio de mercado en vivo ni de casa de
  cambio.
- **Web y enlaces:** título y enlace de cada resultado usado; la
  lectura de enlaces cita la página leída. En documentos locales se
  cita archivo y página, u hoja/fila cuando aplica.
- **Memoria y notas:** «qué te dije del wifi» responde citando la
  fecha en que se guardó; lo que Chase guarda dice de dónde salió.
- **La síntesis no borra la cita:** si el modelo resume lo que trajo
  la herramienta, las fuentes viajan con el resumen. El modelo no
  puede convertir un dato citado en afirmación propia ni agregar
  cifras sin fuente.
- **Sin fuente viva, se declara:** «no pude consultar X ahora» vale
  más que un número plausible. Nunca se inventa una cita, una fecha
  ni un enlace; el fallo de herramienta es fallo declarado, no
  relleno del modelo.

## Pendiente y límites honestos

- **Herramientas de escritura con
  aprobación** por pieza (enviar a terceros, gastar, publicar):
  pendientes declarados, no anunciados como hechos.
- **Compactación de sesión** completa: pendiente; hoy el hilo corto
  y los artefactos resuelven lo frecuente.
- **Bot 24/7 solo desde el teléfono: no se promete.** El servicio en
  primer plano `dataSync` topa a 6 h/24 h en Android 15+; presencia
  permanente vive en un equipo encendido. Rediseño de fondo y deuda
  de Play (target API 36, páginas de 16 KB) en
  [sistema-operativo-chase.md](sistema-operativo-chase.md).
- **Sin recompilar por cada cambio:** herramientas nuevas se
  acumulan y prueban (`go vet`, `go test ./...`, CI verifica el
  APK), pero instaladores y APK solo se empaquetan por versión
  estable, con SHA-256 publicado.
- **Lo que no entra, a propósito:** shell arbitrario, plugins o
  scripts descargables, scraping con cookies de sesión, bases
  vectoriales obligatorias, integraciones OAuth cerradas como
  requisito y acciones a terceros sin confirmación del dueño.

## Cómo se verifica este estado

`go vet` y `go test ./...` en verde, corrida `-dry` en CI y
construcción del APK verificada en CI en cada cambio de `android/`,
`cmd/` o `internal/`. Quien produce no se aprueba solo: ninguna
capacidad se anuncia antes de existir con código y pruebas, y esta
página se actualiza en el mismo cambio que la herramienta que la
afecte, en español e inglés.
