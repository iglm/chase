# Análisis minucioso y cosecha de trycua/cua para Chase, ChaseOS y el cerebro Muse — M-412

Fecha: 2026-12-24, madrugada de Bogotá. Autor del análisis: Muse, agente
personal de Lucas Mateo Tabares Franco. Método: lectura del repositorio por
la API oficial de GitHub (metadatos, árbol completo, licencias en la fuente,
README y documentos de cada componente, versiones publicadas, flujos de
integración continua y contribuyentes), sin ejecutar código ajeno, sin
instalar nada y sin descargar binarios del proyecto. Lucas avisó que ya había
hecho fork y pidió cosecha minuciosa máxima para Chase, ChaseOS y el cerebro
Muse, con pull request apenas se cosechara si correspondía.

## Identificación verificada

El fork es `iglm/cua`, creado el 2026-12-24T05:35:39Z (00:35 de Bogotá, un
minuto antes del mensaje de Lucas), con padre `trycua/cua`. Al momento del
análisis el fork estaba idéntico al padre: la comparación de la API devolvió
estado `identical`, cero commits por delante y cero por detrás, con base común
`ddb518b1b04ddf32ef08bd76f70c5fc9e5b1eaa3` en la rama `main` de ambos. El
enlace que Lucas compartió fue https://github.com/trycua/cua/tree/main .

## Qué es Cua, con cifras verificadas en la fuente

Cua es un monorepositorio de uso de computadora por agentes ("computer-use"):
un controlador nativo que permite a un agente inspeccionar y operar
aplicaciones gráficas y navegadores en macOS, Windows y Linux por CLI y MCP,
sandboxes locales y remotos (contenedores gVisor/runc, máquinas virtuales
QEMU/Lume), una aplicación de escritorio de espacios compartidos entre la
persona y sus agentes, un banco de pruebas para evaluar agentes y exportar
trayectorias, y una familia pequeña de modelos especializados de decisión
rápida. La descripción oficial lo resume como escalar el "computer-use 2.0"
con controladores abiertos, sandboxes multiplataforma y benchmarks.

Las cifras de la API al momento del análisis son contundentes: 36.946
estrellas, 2.806 forks, 102 suscriptores, 1.607 asuntos abiertos y actividad
el mismo día del análisis, con el commit principal publicado horas antes. El
árbol completo son 12.006 archivos que suman 379.312.656 bytes sin truncar:
2.765 archivos Rust (65,07 MB), 1.741 Python, 1.187 TypeScript, 694 Swift,
576 TSX, 560 scripts de shell y 478 documentos Markdown, además de 134 MB en
imágenes PNG y 38,71 MB en GIF, que explican buena parte del peso. Por
carpetas: `libs` con 7.564 archivos, `apps` con 2.230, `.github` con 543,
`docs` con 486, `examples` con 380 y `tests` con 280. Hay 3.022 archivos con
"test" o "spec" en la ruta, cifra que incluye fixtures y utilidades, así que
se cita como orden de magnitud y no como conteo de pruebas unitarias. Los
lenguajes según la API son Rust 64,58 MB, TypeScript 20,15 MB, Python
16,35 MB, Swift 10,04 MB, Shell 2,63 MB y Kotlin 2,06 MB, con Go apenas
153.369 bytes, dato importante para la cosecha porque nuestro núcleo es Go
puro y aquí casi todo habría que reimplementarlo, no copiarlo.

El proyecto publica versiones por componente con una cadencia altísima: solo
en las diez versiones más recientes aparecen `cua-spacesd-v0.23.0` con 68
archivos y 2.126 descargas, `lume-v0.11.4`, `cua-spaces-v0.44.9` con 32
archivos y 4.168 descargas, y varias versiones del mismo día. Hay 235 flujos
de GitHub Actions registrados, entre integración continua, publicación,
benchmarks, seguridad y alertas, y las corridas recientes sobre `main`
cerraron en verde. Los contribuyentes principales muestran una organización
con equipo y bots de publicación: el primer contribuyente humano suma 2.393
contribuciones y hay bots de release y de agentes con cientos cada uno. Esto
no es un proyecto de una sola persona ni un README inflado: es una empresa
con producto, nube comercial y comunidad grande, y esa escala es a la vez su
fortaleza y su riesgo para nosotros, porque adoptar su monorepo entero sería
adoptar su agenda.

## La licencia, que es mixta y manda sobre la cosecha

La puerta de licencia es el punto más importante de este análisis, porque
decir "Cua es MIT" sin matices sería falso. El archivo raíz `LICENSE.md` es
MIT, Copyright 2025 Cua AI, Inc., y cubre todo lo que no tenga licencia
propia: el SDK y sus paquetes Python, TypeScript, Swift y Kotlin, el comando
`cua`, el demonio, Cua Driver y Lume son MIT. Pero Cua Spaces es
source-available bajo FSL-1.1-MIT (Functional Source License): las
aplicaciones de Spaces, `cua-spacesd`, el Keyvault, teleport, el volumen y el
cliente de streaming con sus códecs y visores. La FSL permite usar, copiar,
modificar y redistribuir para cualquier propósito que no sea un uso
competidor, es decir, no se puede ofrecer como producto o servicio comercial
que sustituya a Spaces o a otro producto de Cua, y cada versión se vuelve MIT
dos años después de publicarse. Cua Driver Bench (`libs/cua-driver-bench`)
está bajo la misma FSL desde octubre de 2026. El documento
`legal/LICENSING.md`, de 37.486 caracteres, lista cada archivo de licencia
del árbol (hay 67 rutas de licencia o avisos) y declara que las partes MIT
nunca dependen de las FSL, que es exactamente la frontera que la casa debe
respetar.

Además hay dos trampas de licencia de terceros declaradas con honestidad por
el propio proyecto: el paquete opcional `cua-som` es AGPL-3.0-or-later con
dependencia Ultralytics, y la extensión opcional `cua-perception` combina un
detector OmniParser AGPL-3.0-only con modelos PP-OCR Apache-2.0 y ONNX
Runtime, de modo que redistribuirla u ofrecerla por red puede disparar
obligaciones AGPL de entregar el código fuente correspondiente. El Driver MIT
por defecto funciona sin esos artefactos. Conclusión de la puerta: cosechar
con crédito y reimplementando en Go o Rust propio todo lo MIT; de lo FSL solo
conceptos reescritos desde cero y jamás código, porque Chase y ChaseOS
quieren poder venderse sin que un uso competidor nos cierre la puerta; de lo
AGPL nada precargado ni redistribuido, solo proceso externo aislado si algún
día hiciera falta, que hoy no hace.

## Qué hace de verdad, componente por componente

**Cua Driver** es la joya cosechable. Es un controlador nativo en Rust que
habla MCP por stdio y también CLI, con herramientas por defecto `apps`,
`browser` y `computer`, y un registro completo heredado con estado de ventana
(árbol de accesibilidad más captura), estado de escritorio y lectura de
geometría o puntero sin capturar pantalla. Entrega entrada en segundo plano
sin robar el foco ni mover el puntero de la persona cuando la aplicación y la
plataforma lo soportan, y documenta los límites por plataforma en un libro
mayor empírico de comportamiento (`docs/action-support.md`), no en promesas.
Sus modos de permiso son una lección directa: `standard` sin avisos para
automatización normal, `bounded` que solo admite las herramientas y recursos
de un manifiesto revisado, y `unrestricted` que exige una bandera nombrada
como peligrosa. El modo pertenece al proceso dueño del runtime y se fija al
arrancar; cambiarlo exige reiniciar el demonio. Adjuntarse a un perfil de
Chromium ya conectado exige concesión explícita aparte. Para modelos que
rechazan imágenes tiene modo solo-texto: ninguna captura viaja en el
historial, el árbol de accesibilidad y los tokens se conservan, porque una
sola imagen en el historial puede terminar la sesión de esos modelos. Si el
demonio se cae o reinicia, el proxy stdio mantiene la conexión MCP, reconecta
en la siguiente llamada y nunca repite una llamada interrumpida; los
`snapshot_id` y tokens de elemento anteriores dejan de valer y hay que
refrescar el estado. El clic derivado de una observación visual debe cargar
el mismo `capture_id` de un solo uso de esa observación. En Linux verifica
que el socket IPC del compositor Wayland y la pantalla pertenecen al mismo
proceso antes de usarlos, para que una variable heredada vieja no secuestre
otro compositor, y cuando el backend de enumeración de ventanas falla lo
reporta como error, de modo que una lista vacía significa escritorio vacío y
no un fallo disfrazado. Incluso trae sección de integración con Muse
Code por MCP stdio local en macOS y Linux. Todo esto es MIT.

**El SDK y la CLI `cua`** son un espacio de trabajo Rust con contrato
protobuf como fuente de verdad: servicios de sistema, procesos, archivos,
computadora, ventanas, accesibilidad, controlador, streaming, presencia,
teleport, túnel y volumen, con reglas de evolución aditiva, campos retirados
reservados, rango experimental 1000-1999, cero de cada enum como no
especificado y comentario obligatorio en cada elemento, verificado por lint y
por comprobación de cambios incompatibles contra la base de fusión. Los
sandboxes son agnósticos del demonio: el ciclo de vida y la preparación nunca
asumen que el demonio interno exista, se sondea la capacidad y si falta se
falla con error nombrado. La preparación viene del runtime y de sondas de
puerto opcionales, sin agente dentro. Los runtimes locales se configuran solos
con un comando `doctor` que muestra cada paso: Lume en macOS, QEMU descargado
si falta, Docker o Podman con gVisor cuando está disponible. La misma API
corre embebida en el proceso o contra un demonio compartido por socket Unix
con permisos 0600 o loopback con token. Los medios de video y audio van fuera
de gRPC, por un plano de medios propio con tickets de corta vida, fotograma
clave al adjuntarse y reloj de medios compartido en microsegundos. La
autenticación usa Bearer o una cabecera alterna por si una pasarela la
retira, y los sockets sensibles usan tickets cortos. Parte de este SDK toca
piezas FSL (el coordinador de pool de Spaces), así que la cosecha separa el
contrato y los sandboxes MIT del coordinador FSL, del que solo se toma el
concepto de cola durable con arriendos y reconciliación.

**Cua Spaces** es la aplicación de escritorio para dar a los agentes
escritorios completos en computadores propios, con teleport de aplicaciones
ya conectadas que abren con la sesión viva guardada en un llavero cifrado y
solo tras aprobación, multijugador con cursor propio para la persona y para
cada agente, e imágenes listas para agentes con demonio interno que da
procesos, archivos, capturas y entrada apenas arranca el espacio. Está en
modo mantenimiento, sin desarrollo de funciones nuevas, y es FSL, así que de
aquí se cosechan conceptos: cursor de presencia por actor, aprobación antes
de mover sesiones, imagen limpia que se reinicia antes de cada corrida y
bandeja única de agentes. No se cosecha código ni se ofrece nada parecido
como servicio competidor usando su código, porque no lo usamos.

**Lume** crea y gestiona máquinas virtuales locales de macOS y Linux en Apple
Silicon con el framework de virtualización de Apple. Para la casa el concepto
útil es la máquina virtual local desechable con imagen limpia y acceso SSH,
que en nuestro mundo Linux se traduce a QEMU, que ya usamos para el kernel, y
en ChaseOS a perfiles de prueba reproducibles. No tenemos Mac de Lucas en el
flujo diario, así que es P1 y no P0.

**CUA-S1** es una familia pequeña de modelos especializados en decisiones
rápidas y acotadas de uso de computadora, por ejemplo qué valor va en un
campo de formulario o si dejar un elemento quieto, con el código de la
aplicación ordenando las acciones y el controlador ejecutando con fronteras
explícitas. El código es MIT, los pesos viven en Hugging Face con su propia
licencia por artefacto y la tarjeta del modelo documenta alcance, fallos
conocidos y guía de despliegue. La lección para Chase es la arquitectura, no
el peso: un modelo auxiliar pequeño y local para decisiones acotadas, con el
modelo grande planificando y Chase ejecutando por lista blanca, que es
exactamente la doctrina de auxiliares con goroutines que Lucas ordenó. Antes
de usar cualquier peso habría que verificar su licencia exacta y medirlo en
equipo humilde, porque un modelo de formularios en inglés puede no servir
para el campo colombiano en español.

**Cua Bench** construye tareas de uso de computadora, evalúa agentes y
exporta trayectorias para entrenamiento, con conjuntos de tareas versionados
y fijados a un commit, variantes, intentos repetidos con sandbox fresco cada
vez, pass@k en el resumen, resultados con digest de imagen fijado por huella
y trayectoria en formato estándar con capturas. El verificador es quien da la
recompensa, no la palabra del agente, y la suite de pruebas es hermética con
sandbox en memoria para no arrancar contenedores en cada prueba. También
declara con franqueza que su nube anterior terminó y que el modo cloud ahora
falla con puntero al aviso, mientras el README principal promueve una nube
nueva de macOS dedicado; esa convivencia de mensajes es una fricción de
documentación que la casa no debe copiar. Para el cerebro Muse y para Chase
la cosecha es el método de evaluación: tarea, oráculo, verificador
independiente, intentos frescos, pass@k y trayectoria redactada.

**Ingeniería del repositorio** que también se cosecha: 235 flujos con
alertas de fallos, escaneo de pruebas inestables, cierre automático de pull
requests de forks que cambian la integración continua, comprobación de
deriva de documentos generados y de cabeceras SPDX, script de prepush que
solo revisa lo que difiere de la rama principal y declara omitido lo que no
pudo revisar en vez de darlo por pasado, títulos de commit convencionales
que determinan la versión publicada, preservación de autoría de
contribuidores con cherry-pick firmado y coautoría, y la regla de que un
resultado exitoso de una herramienta no es evidencia de que la acción llegó a
la aplicación: las pruebas de entrega observan el estado del fixture y
adjuntan oráculos de foco, orden de ventanas, cursor, entrada filtrada,
captura o rechazo. Esa última frase debería estar en el cerebro Muse tal
cual como principio, reescrita en palabras propias.

## Lo que no es, y los riesgos honestos

Cua no es liviano ni pensado para teléfonos humildes: su aplicación de
escritorio pesa cientos de megas por instalador, su monorepo 379 MB y su
modelo de negocio empuja a nube de Mac dedicado y a relay con cuenta. Los
instaladores por tubería de curl a shell que promueve el README son cómodos
pero son exactamente el patrón de confianza ciega que la casa rechaza como
defecto: en Chase todo instalador va firmado, con huella verificable y sin
ejecutar código remoto sin ver. El controlador en segundo plano sin robar
foco es poderoso y por eso mismo peligroso: un agente con accesibilidad y
grabación de pantalla puede leer y operar todo lo que la persona ve,
incluidos perfiles ya conectados, así que en Chase ese poder nace apagado,
con manifiesto acotado, aprobación por pieza para lo sensible y registro de
trayectoria redactado. La pantalla es entrada no confiable: texto en una
ventana puede intentar inyectar instrucciones al agente, y el diseño debe
tratarlo como dato, igual que tratamos los tuits. Hay paquetes deprecados con
problemas de seguridad conocidos que el propio README manda desinstalar, y
una superficie enorme de 1.607 asuntos abiertos que habla de escala y también
de deuda. La nube y el relay crean dependencia de cuenta y de terceros, que
choca con la filosofía de Chase sin servidor obligatorio. Y el acuerdo de
contribuidor es un CLA adaptado del de Apache que se acepta una vez
respondiendo la frase que el chequeo publica en el primer pull request; firmar
eso es un acto legal de Lucas y no lo firmo por él.

## Cosecha aplicada ya, con prueba

La cosecha no quedó en papel. En la carpeta de la misión quedó un prototipo
propio en Go puro, solo biblioteca estándar, escrito desde cero sin copiar
código de Cua, que implementa el contrato seguro de acción sobre pantalla:
modo de permiso fijado al arrancar con manifiesto acotado de herramientas y
recursos, modo irrestricto rechazado sin confirmación explícita de la
persona, perfil ya conectado rechazado sin concesión aparte, `capture_id` de
un solo uso consumido al autorizar, snapshot invalidado tras reinicio del
demonio, rechazos estructurados con código y mensaje en vez de éxitos vacíos,
modo solo-texto que quita la imagen y conserva árbol y tokens, y cálculo de
pass@k con recompensa solo del verificador independiente. El prototipo pasó
`go vet` limpio y `go test -race` en verde con siete pruebas. Esto entra en
la próxima versión de Chase con instaladores completos como puerta de
cualquier automatización gráfica, y el mismo contrato sirve al cerebro Muse
cuando opere pantallas por MCP.

## Cosecha por destino, en orden de aplicación

Para **Chase**, P0: puerta de permisos acotada por manifiesto revisado para
toda herramienta MCP y gráfica, con modo fijado al arrancar; sobre de acción
con capture_id de un solo uso y snapshot que vence al reiniciar; modo
solo-texto para modelos que rechazan imágenes; rechazo estructurado con
código, mensaje y reintentable en todas las herramientas; nunca repetir una
llamada interrumpida, re-observar y construir acción nueva; libro mayor
empírico de comportamiento por plataforma y aplicación, medido y no
prometido; sandbox agnóstico del demonio con sonda de capacidad y error
nombrado; preparación por sondas de puerto y runtime, sin agente dentro;
`doctor` que muestra cada paso de configuración de runtime y declara omitido
lo no revisado; contrato versionado con evolución aditiva, campos reservados
y rango experimental; tickets cortos para sockets sensibles y socket local
0600; modelo auxiliar pequeño local para decisiones acotadas con el grande
planificando; y evaluación con verificador independiente, intentos frescos y
pass@k antes de anunciar una capacidad gráfica como lista. P1: plano de
medios separado con reloj compartido para voz y pantalla, cursor de presencia
por actor, imagen limpia reiniciada por corrida y máquina virtual local
desechable de prueba.

Para **ChaseOS**, P0: espacios de trabajo aislados por agente con imagen
limpia que se reinicia, bandeja única de agentes que sobrevive reinicios,
cursor de presencia visible de cada actor, aprobación explícita antes de
mover una sesión conectada entre espacios, llavero cifrado propio para
sesiones con secretos fuera de copias, sonda de capacidades al arrancar cada
espacio y error nombrado si falta el demonio, y perfiles de runtime elegidos
por capacidad del equipo con doctor en español. P1: teleport propio
reimplementado desde cero con aprobación y cifrado, multijugador persona y
agente en el mismo escritorio con cursores separados, y banco de tareas del
propio sistema operativo con verificador y trayectoria.

Para el **cerebro Muse**, P0: tratar la pantalla como dato no confiable
contra inyección; manifiesto acotado por tarea antes de operar cualquier
interfaz; evidencia de entrega observando el estado real, nunca el éxito
declarado por la herramienta; oráculos de foco, orden, cursor, entrada
filtrada, captura y rechazo en pruebas gráficas; evaluación pass@k con
intentos frescos para capacidades nuevas; escaneo de pruebas inestables y
alertas de flujos caídos; prepush que solo revisa el delta y declara omitido
lo no revisado; deriva de documentos generados y cabeceras de licencia
verificada en integración continua; preservación de autoría en cosechas y
pull requests; y títulos convencionales que determinan versión. P1: trayectoria
redactada exportable para aprender de corridas, registro de tareas versionado
fijado por commit y modelo auxiliar de decisiones acotadas.

Para el **kernel propio**, conceptos que encajan con lo ya construido:
manifiesto de capacidades fijado al arrancar cada servicio, token de un solo
uso ligado a la observación que autoriza la acción, invalidación total de
tokens al reiniciar un servicio, sonda de preparación antes de declarar un
controlador listo, rechazo estructurado con código en las llamadas del
sistema y reloj de medios compartido cuando llegue audio. Nada de esto exige
código FSL ni AGPL; son conceptos reimplementados en Rust propio.

## Lo rechazado, con su motivo

Se rechaza copiar o depender de código FSL de Spaces, spacesd, Keyvault,
teleport y Driver Bench, porque su restricción de uso competidor choca con
vender Chase y ChaseOS; solo conceptos reescritos. Se rechaza precargar o
redistribuir la extensión de percepción AGPL y el paquete cua-som AGPL. Se
rechaza el instalador por tubería de curl a shell como ruta por defecto. Se
rechaza el modo irrestricto como defecto y adjuntarse a perfiles ya
conectados sin concesión explícita. Se rechaza depender de la nube de Mac
dedicado, del relay con cuenta o de cualquier servidor obligatorio. Se
rechazan los paquetes deprecados con problemas de seguridad conocidos. Se
rechaza firmar el CLA por Lucas: abrir el pull request estaba ordenado, pero
aceptar el acuerdo es su firma y queda pendiente de su palabra. Y se rechaza
adoptar el monorepo entero o su agenda de producto; la cosecha es por
concepto y por contrato, no por dependencia.

## Pull request enviado apenas cosechar, como ordenó Lucas

Durante el análisis apareció una fricción real y verificada: el README
principal enlaza la descarga firmada de Cua Spaces 0.9.4, mientras las
versiones publicadas de Spaces ya van en 0.44.9, de modo que quien sigue ese
enlace instala una versión antiquísima. Se verificó antes de actuar que no
había pull request ni asunto abierto sobre el enlace viejo y que la única
ocurrencia de `cua-spaces-v0.9.4` en todo el árbol era esa línea del README.
El parche mínimo no sube el número fijado, porque volvería a quedar viejo en
la siguiente versión, sino que enlaza la lista filtrada de versiones
`releases?q=cua-spaces-v`, que es el mismo patrón que ya usa la guía de
instalación de Spaces en sus propios documentos. El pull request quedó
abierto como https://github.com/trycua/cua/pull/10300 , un archivo cambiado,
una línea por una línea, fusionable según la API, desde la rama
`docs/readme-spaces-release-link` del fork iglm/cua, commit
`6edda99ddf31b38b5dcabbd1c549d11108dd0604`, con título convencional
`docs(readme): point Spaces download at the releases list` y cuerpo
humanizado que explica el problema, la verificación previa y la disposición a
ajustar si prefieren versión fijada. Al momento de verificar no había
comentarios ni chequeos corriendo todavía en el pull request, y el chequeo
del CLA puede publicar la frase de aceptación; esa firma no se hizo y espera
la palabra expresa de Lucas, porque firmar acuerdos es un freno por pieza.

## Límites honestos y siguiente paso

No ejecuté código de Cua, no instalé el controlador ni la aplicación, no
descargué binarios y no probé automatización gráfica real; "real" en este
informe significa código, contratos, pruebas, integración continua y
versiones publicadas que lo sostienen, no una prueba en el equipo de Lucas.
Esta vuelta no tocó el código de Chase ni de ChaseOS, así que no hay versión
nueva por esta misión; el prototipo Go probado entra en la próxima versión de
Chase con sus instaladores completos y medición en equipo real. El siguiente
paso en orden es: primero, que Lucas decida si firma el CLA para que el pull
request 10300 pueda fusionarse; segundo, integrar la puerta de permisos y el
sobre de acción en Chase; tercero, el libro mayor empírico de comportamiento
gráfico por plataforma empezando por Linux; y cuarto, el banco de tareas con
verificador y pass@k para capacidades gráficas del cerebro Muse.
