# Análisis minucioso y cosecha de AetherHub para Chase y ChaseOS — M-411

Fecha: 2026-12-24, madrugada de Bogotá. Autor del análisis: Muse, agente
personal de Lucas Mateo Tabares Franco. Método: lectura del repositorio por
la API oficial de GitHub, sin ejecutar código ajeno, sin instalar nada y sin
contactar al autor.

## Cómo se identificó el repositorio, y qué no se pudo leer

Lucas compartió el tuit https://x.com/mingzi206/status/2135735190144377042
diciendo que esto resolvería muchas cosas de Chase y de ChaseOS, pidió
análisis minucioso y avisó que ya había hecho fork. La lectura del tuit se
intentó dos veces con muse-xkit/xmuse de la casa, que es la ruta oficial
para enlaces de X, y las dos veces FxEmbed devolvió el cuerpo truncado
(4.663 de 8.595 bytes en el reintento), así que el tuit queda declarado no
leído y su contenido no se inventa en este informe.

El fork sí quedó identificado con evidencia dura de la API de GitHub: el
repositorio más reciente de la cuenta iglm es iglm/AetherHub, creado el
2026-12-24T05:31:13Z (00:31 de Bogotá, un minuto antes de que Lucas
compartiera el tuit), y su repositorio padre es mingzi206-gh/AetherHub, que
coincide con el autor del tuit. El fork está idéntico al padre, mismo commit
1455a358b4d177ff09e4892c744cef19e82f9185 en la rama main de ambos. La
identificación es por tanto sólida, pero se declara como inferencia
verificada por fork y autor, no como lectura del tuit.

## Qué es AetherHub, con cifras verificadas en la fuente

AetherHub es un orquestador de cómputo de inteligencia artificial y pasarela
de inferencia unificada, publicado como código abierto el 2026-12-23 por
mingzi206-gh, el mismo autor de GemBridge. Al momento del análisis tiene 30
estrellas, 6 forks, 2 asuntos abiertos, un solo commit público
(«feat: initial open-source release v0.1.0 (Apache-2.0)») y una versión
publicada, la v0.1.0, con cuatro archivos y 86 descargas en total: el
paquete Windows standalone de 22.505.555 bytes con 43 descargas, el Lite de
587.953 bytes con 17, el Linux headless de 526.426 bytes con 8 y el archivo
de huellas SHA256SUMS con 18.

El árbol completo son 185 archivos que suman 3.160.095 bytes: 111 archivos
Python (1.748.968 bytes según la API de lenguajes), 15 componentes TSX y 5
archivos TypeScript del frontend React (507.433 bytes), 25 documentos
Markdown, 27 archivos de pruebas y la interfaz ya compilada en web/. La
integración continua existe de verdad, con matriz Ubuntu y Windows, y la
corrida del commit de la versión cerró en verde; también hay flujo de
publicación de versiones. El estado interno del proyecto (PROJECT_STATE.md)
muestra desarrollo desde noviembre de 2026, así que el commit único público
es una publicación aplastada de un trabajo previo, no un proyecto nacido
ayer de la nada.

La licencia verificada en la fuente es Apache-2.0 limpia: el archivo
LICENSE trae el texto Apache completo hasta el fin de los términos, el
NOTICE dice «Copyright 2026 AetherHub Contributors» bajo Apache-2.0 y el
pyproject.toml declara license Apache-2.0. GitHub la clasifica como
NOASSERTION porque al LICENSE le falta el apéndice estándar, fricción real
que quedó preparada como pull request listo sin enviar, por la pausa de
contacto con mingzi206 que Lucas mantiene vigente.

## Qué hace de verdad, según su código y contratos

La idea central es un plano de control local, por defecto solo en
127.0.0.1:18090, que unifica cómputo propio y ajeno y sirve todos los
modelos desplegados por una sola pasarela compatible con tres protocolos a
la vez: OpenAI Chat Completions, OpenAI Responses (el de Codex CLI) y
Anthropic Messages con count_tokens (el de Claude Code), más embeddings,
rerank, imágenes, video y audio. Encima ofrece un servidor MCP local por
stdio con ocho herramientas atómicas para que un agente consulte cómputo,
planifique modelos, despliegue y apague con seguridad.

Las piezas con código y pruebas que las sostienen, leídas en su árbol, sus
contratos y su mapa de módulos, son estas: planificador de despliegue que
desde un enlace de Hugging Face o ModelScope reconoce arquitectura, GGUF
multiparte, codificador visual mmproj, presupuesto exacto de memoria KV y
MoE, y propone la mejor tarjeta, cuantización y contexto; matriz de motores
enchufables llama.cpp, Strata, vLLM, Diffusers/ComfyUI y Whisper/TTS; capa
de cómputo con GPU local CUDA/ROCm/Ollama, máquinas SSH propias y nubes
AMD Radeon Cloud, ModelScope, Google Colab y Kaggle; guardián de contexto
que al 85 por ciento de la ventana retira pensamientos históricos y salidas
largas viejas de herramientas, con cortacircuitos de salida repetida,
pinza dinámica de max_tokens y autochequeo de tool calling en dos segundos;
claves maestras y claves acotadas por despliegue que no se cruzan; alias de
enrutamiento con cadena de respaldo por salud, contexto, visión y
rendimiento, con relevo en caliente antes de que expire una tarjeta y
drenaje de peticiones en vuelo; telemetría de pasarela con TTFT y tokens
por segundo; guardián de ciclo de vida que limpia servicios perdidos sin
matar sesiones ajenas; y seguridad local seria, con validación de Host,
Origin y token CSRF, autenticación administradora obligatoria fuera de
loopback con token 0600, credenciales aisladas en private/ y redacción
recursiva de secretos en las respuestas MCP, con bloqueo por defecto de
tarjetas pagas.

## Qué hay que mirar con lupa, real contra humo

Lo real es mucho para una v0.1.0: hay código, pruebas, integración continua
verde, versiones con huellas y contratos escritos. Lo que todavía no se
puede dar por probado desde el repositorio es el comportamiento en vivo
contra cada nube, porque eso depende de cuentas, colas y sesiones que no
ejecutamos, y este análisis fue por API y lectura, sin correr su código ni
instalar sus paquetes. También es un proyecto de un solo autor con un solo
commit público, así que su historia y revisión externa son todavía cortas,
y su frontend compilado pesa más de medio mega en un solo JavaScript, lejos
de lo liviano que Lucas exige para ChaseOS.

Y hay una parte que en esta casa se rechaza aunque funcione: el fondo de
cuentas múltiples de Colab para agarrar tarjetas gratis, la sincronización
automática de cookies de plataformas y el reingreso automático a colas
cloud rozan la rotación de cuentas y la evasión de límites de terceros, que
Lucas tiene prohibidas. El propio proyecto declara que no evade CAPTCHA y
devuelve el control al usuario, lo cual se reconoce, pero aun así esa capa
de nubes gratis con cookies no entra en Chase ni en ChaseOS: lo nuestro es
cómputo propio, SSH propio y API propia pagada o modelo local, sin depender
de cuentas ajenas ni de trucos de sesión.

## Por qué Lucas tiene razón: esto resuelve cosas concretas nuestras

Chase ya descarga modelos GGUF de Hugging Face con huella y licencia,
detecta Ollama y llama.cpp, sugiere modelo según RAM y núcleos, y tiene
pasarela de presupuesto con respaldo y panel local protegido. Lo que
AetherHub resuelve mejor y nos falta es, primero, hablar los tres
protocolos de agente a la vez, para que Chase sirva como pasarela local a
clientes tipo Claude Code o Codex sin traductores externos; segundo, el
guardián de contexto, que ataca directo el dolor de tokens de Lucas
limpiando pensamiento y salidas viejas antes de reventar la ventana;
tercero, el planificador exacto de memoria KV/MoE, que mejora nuestra
sugerencia por RAM con presupuesto real por modelo y contexto; cuarto, las
claves acotadas por despliegue y la redacción recursiva, que endurecen el
MCP de Chase; y quinto, el relevo en caliente con drenaje, que sirve para
cuando un modelo local o una API se cae a mitad de tarea. Para ChaseOS
resuelve el panel de cómputo unificado, la pasarela local con autenticación
obligatoria fuera de loopback y el apagado por inactividad con
cortacircuitos de gasto en recursos propios pagados.

## Cosecha aplicada en este ciclo, con prueba

Sin copiar código ajeno, porque Chase es Go puro y AetherHub es Python, se
reimplementaron desde cero tres conceptos en un prototipo Go de solo
biblioteca estándar, en prototipo-go/ junto a este informe: el guardián de
contexto con nivel alto del 85 por ciento que retira pensamientos
históricos y recorta salidas viejas de herramientas sin tocar sistema,
último turno ni herramientas activas; el cortacircuitos de bucle que
detecta salida repetida de cualquier periodo corto; y la redacción
recursiva de secretos por nombre de clave y patrón de token, más la
verificación en tiempo constante de claves acotadas por despliegue. El
prototipo pasó go vet limpio y go test -race en verde con cinco pruebas, y
queda como semilla lista para entrar en Chase en su próxima versión con
instaladores completos, no como parche suelto sin versión.

## Cosecha que entra en cola, en orden

Para Chase, en la próxima versión: pasarela local multiprotocolo OpenAI,
Responses y Anthropic con claves maestras y acotadas; guardián de contexto
y cortacircuitos de bucle desde el prototipo probado; planificador de
memoria KV/MoE sobre la sugerencia actual por equipo; herramientas MCP
atómicas de cómputo con bloqueo de gasto y redacción recursiva; telemetría
TTFT y tokens por segundo en chase doctor; y relevo con drenaje entre
modelo local y API. Para ChaseOS: panel de cómputo propio y SSH propio,
pasarela local con autenticación obligatoria fuera de loopback, apagado
por inactividad y cortacircuitos de gasto solo sobre recursos propios. Para
el kernel propio solo el concepto de presupuesto de recursos y dormir en
reposo, que ya estaba en su ruta. Para el cerebro Muse: contratos y estado
de proyecto como documentos vivos separados del README, y guardián de
contexto como disciplina de compactación.

## Rechazado con motivo

Fondo de cuentas múltiples y agarre de tarjetas gratis de Colab, Kaggle o
Radeon Cloud, por rotación de cuentas y evasión de límites de terceros;
sincronización e importación de cookies de plataformas, por superficie de
credenciales que no necesitamos; depender de nubes gratis como base del
producto, porque mueren o cobran y Lucas exige casa propia; el frontend
pesado compilado, contra lo liviano; y copiar su Python, porque Chase es Go
puro y la licencia Apache permite cosechar conceptos con crédito
reimplementando, que es lo que se hizo.

## Pull request: preparado, no enviado

La orden general de Lucas es mandar pull request apenas se coseche a todos
los autores que correspondan, y así se hará con los demás. Con AetherHub no
se envió nada porque su autor es mingzi206 y la pausa de contacto sigue
vigente hasta que Lucas la levante con palabra expresa. El pull request
quedó listo en pr-listo/, con la fricción real de la licencia no detectada
por GitHub, el parche mínimo del apéndice Apache-2.0 y el título y cuerpo
propuestos, para salir en el momento en que Lucas lo autorice.

## Límites honestos

El tuit no se pudo leer con xkit en dos intentos y su contenido no se
afirma; la identificación del repositorio es por el fork creado un minuto
antes y el padre coincidente con el autor. No se ejecutó código de
AetherHub ni se instalaron sus paquetes, así que «real» significa código,
pruebas, integración continua y versiones que lo sostienen, no prueba en
vivo contra sus nubes. Esta vuelta no tocó el código de Chase, así que no
hay versión nueva ni instaladores por esta misión; el prototipo probado y
las puertas de cosecha entran en la próxima versión de Chase y en la
siguiente ISO de ChaseOS, cada punto medido en equipo real antes de
anunciarlo hecho.
