# Cosecha máxima de estrellas y forks — Chase, ChaseOS y cerebro Muse

Fecha: 2026-12-24 (America/Bogota). Encargo de Lucas Mateo Tabares Franco:
mismo análisis minucioso y cosecha máxima para todos los repositorios con
estrella o fork de la cuenta `iglm`, para Chase, ChaseOS y el cerebro Muse.
Misión M-409. No duplica M-407 ni M-408: `Yhoanes/antigravity-android`
queda excluido de este informe porque su análisis profundo va en curso en
M-408.

## Universo verificado por API de GitHub

- Repositorios con estrella: **76**.
- Forks de `iglm`: **59**, cada uno con su repositorio padre resuelto por API.
- Repositorios únicos aguas arriba al deduplicar estrella y fork: **98**.
  De ellos, 37 tienen estrella y fork, 39 solo estrella, 22 solo fork y
  1 (Antigravity) excluido por M-408. La tabla completa de los 98, con
  lenguaje, licencia, estrellas, actividad, destino, prioridad y concepto
  cosechable o motivo de rechazo, va al final de este documento y en
  `inventario-98.json` de la carpeta de trabajo.
- Licencias del universo: MIT 46, Apache-2.0 22, BSD-3-Clause 3,
  BSD-2-Clause 2, CC0-1.0 4, AGPL-3.0 3, GPL-3.0 3, NOASSERTION 8,
  sin licencia 7.
- Prioridades asignadas: **P0 17, P1 30, P2 44, rechazados 6**,
  excluido 1.

## Puerta de licencia (aplica a toda la cosecha)

MIT, Apache-2.0, BSD e ISC se cosechan con crédito, preferiblemente
reimplementando la idea en Go puro o Rust propio antes que arrastrando la
dependencia. CC0 se cosecha libre. MPL solo dependencia separada revisada.
AGPL y GPL: solo idea general o proceso externo aislado, nunca código
mezclado en Chase (MIT), ChaseOS ni el kernel. NOASSERTION o sin licencia:
no se cosecha código ni texto; solo lectura de radar y conceptos generales
que no dependan de su expresión. Toda pieza que entre exige auditoría,
prueba aislada, medición de tamaño y arranque, revisión de dependencias
transitivas y crédito visible.

## Rechazados con motivo (no cosechar la mecánica)

1. `homieyangg/muse-auto-approve`: autoaprobar tarjetas evade la
   salvaguarda; prohibido en la casa.
2. `Jonnyhlkw/free-home-line`: salidas residenciales y relay; no rotar IP
   ni evadir controles de terceros.
3. `Dgkncn/g1-acq-plus` y `RitOnchain/awesome-uncensored-ai-apis`:
   circunvalación de ofertas y captación de APIs gratis ajenas.
4. `HanaokaYuzu/Gemini-API`: ingeniería inversa AGPL de la API web; no
   mezclar ni depender.
5. `DaBinBinah/gemini-mcp-bridge`: cambiar a la cuota web ajena cuando se
   agota la propia es rotación/circunvalación; no se cosecha la mecánica.
6. Partes rechazadas de repos aprovechables: la evasión sigilosa anti-bot
   de `browser-use`, la captación de tokens gratis de `OmniRoute`, los
   pagos cripto de `ClawRouter` sin decisión expresa y la API no oficial
   de `teng-lin/notebooklm-py` como núcleo.

## P0 — cosechar primero (17)

### Para Chase (Go puro, liviano, goroutines, WASM)

- `golang/go` (BSD-3): lenguaje base; binario único, concurrencia segura.
- `wazero/wazero` (Apache-2.0): plugins WebAssembly sin dependencias como
  caja de arena de skills de terceros. Pieza Go más estratégica del lote.
- `toon-format/toon` (MIT): serialización compacta tabular para prompts;
  ahorro de tokens reversible, prototipo ya probado el 2026-12-23.
- `cheaper-inference/OmniRoute` + `BlockRunAI/ClawRouter` (MIT): enrutado
  por cuota, calidad y costo en pesos visible antes de gastar, con
  fallback; sin captar tokens gratis de terceros.
- `Panniantong/Agent-Reach` (MIT) + `lightpanda-io/browser` (AGPL, proceso
  externo aislado, ya M-378): escalera de lectura web directo → Lightpanda
  aislado → navegador con aprobación; X solo con xkit; cero evasión.
- `BitterSecurity/Decepticon` (Apache-2.0): ya cosechado defensivo
  invertido en Chase 0.54; cero capacidad ofensiva.
- `sweetheart-dev/secondphone` (MIT): ya cosechado el patrón de
  emparejamiento seguro en Chase 0.53 y GemBridge.

### Para el cerebro Muse (memoria, harness, seguridad)

- `Armorys/MEIS` (MIT), `rohitg00/agentmemory` (Apache-2.0),
  `eugeniughelbur/obsidian-second-brain` (MIT), `vshulcz/deja-vu` (MIT, Go,
  cero nube, índice de sesiones con esquema MCP chico) y
  `OoneBreath/project-brain` (MIT): memoria visible, editable en Markdown,
  propuesta que nunca se aprueba sola, libreta de errores, rollback y
  recuperación barata sin nube. Es la cosecha cerebral más valiosa.
- `affaan-m/ECC` (MIT): harness de skills, instintos, memoria, seguridad e
  investigación primero; auditar el humo de estrellas antes de creer
  cifras, cosechar estructura de evaluación y seguridad.
- `Jonnyhlkw/muse-xkit` (MIT) y `mingzi206-gh/GemBridge` (MIT): ya son
  infraestructura de la casa con regla vigente y producción 0.13.1.
- `ldjx7/multi-agent-account-manager` (Apache-2.0, Duohai): ya producción
  de la casa; sincronización propia sin rotar cuentas ni claves.

## P1 — siguiente tanda (30, resumida por destino)

- **Chase:** `D4Vinci/Scrapling` extracción adaptativa BSD;
  `microsoft/playwright-mcp` navegador MCP con aprobación;
  `NandhaKishorM/laya` decisiones tipadas locales sin modelo grande;
  `51bodila/all-uncensored-ai` y `google-ai-edge/LiteRT` selector de
  modelo local según equipo y Android; `HKUDS/nanobot` y
  `agentscope-ai/QwenPaw` patrones de agente personal liviano y canales;
  `Gaurav-Gosain/tuios` bandeja de agentes que sobrevive reinicios;
  `haris-musa/excel-mcp-server` Excel por MCP con aprobación.
- **ChaseOS:** `IceWhaleTech/CasaOS` nube personal Go simple para la
  pantalla principal; `rustyardorg/rustyard` tienda y registro de apps con
  MCP como patrón de tienda sencilla; complementos y controladores solo
  bajo demanda, firmados y reversibles (filosofía ya escrita en el kernel).
- **Cerebro Muse:** `Graphify-Labs/graphify` y `getzep/graphiti` grafo de
  conocimiento temporal sobre la memoria Markdown; `google/skills` y
  `HKUDS/CLI-Anything` formato de skills y CLI nativa para agentes;
  `bytedance/deer-flow` harness de horizonte largo con sandbox;
  `DietrichGebert/ponytail` y `Sahir619/fable-method` código mínimo y
  método pensar/actuar/probar con evaluación; `andrew-babo/muse4ai`
  identidad y memoria por empleado IA; `Aenvo/MuseLink` despacho con
  aprobación y evidencia Git; `cszach/awesome-muse` CC0 radar Muse;
  `aozorae/muse-telegram-bridge` puente Telegram (publicar espera palabra);
  `assafelovic/gpt-researcher`, `LearningCircuit/local-deep-research` y
  `stanford-oval/storm` investigación profunda con citas y estructura,
  patrón y no framework Python; `blader/humanizer` texto de salida
  humanizado; `poetry-in-the-code/pip-licenses` auditoría de licencias
  automatizable para la puerta de licencia; `echohive42` extracción PDF
  página a página para la biblioteca; `ai-boost/awesome-harness-engineering`
  solo conceptos generales de harness, evaluaciones y permisos.

## P2 — nicho o referencia (44)

Juegos y aula (Godot, Game-Anything, OpenMAIC, ViceNET, xbased solo copias
legítimas), trading (freqtrade GPL solo idea, opentick patrón de binario
liviano, machine-learning-for-trading), ciencia y datos (biopython,
bottleneck, sparse, xarray, pygments, requests como patrón de API simple,
timesfm pronóstico opcional, turbovec solo si la memoria crece, kimi-k3
referencia de inferencia CPU, sculta GPL solo idea de motor 3D Rust
liviano), servidor y web (coolify, noVNC verificando licencia, chirpy),
listas awesome y plantillas como radar de lectura, negocio y contenido
(ai-money-maker, first-customer-finder), voz local en casa
(echo-dot-assist) y automatizaciones n8n de ejemplo. Ninguno entra al
núcleo de Chase, ChaseOS ni el cerebro sin una misión propia que lo pida.

## Orden de implementación recomendado

1. Memoria cerebral y de Chase: propuesta/aprobación/rollback, libreta de
   errores, índice local de sesiones tipo deja-vu y Markdown exportable.
2. wazero como caja de arena de plugins y skills de terceros en Chase.
3. Enrutador por costo en pesos con fallback y presupuesto visible.
4. Escalera de lectura web sin evasión, X solo xkit.
5. Grafo de conocimiento temporal sobre la memoria, sin base pesada.
6. ChaseOS: pantalla principal simple tipo CasaOS, tienda bajo demanda
   tipo rustyard, actualización con respaldo y reversión en un toque.
7. Evaluación y seguridad de harness tipo ECC/Fable: verificador distinto
   del productor, evidencia antes de anunciar, código mínimo.
8. Cada pieza entra con prueba aislada, medición, crédito de licencia y
   verificación en Android, Windows, Linux y macOS cuando toque Chase.

## Límites honestos

Este análisis es de metadatos verificados por API, descripciones y
licencias declaradas, cruzado con el informe de 75 estrellas del
2026-12-23 y sus prototipos Go probados; no se clonó ni ejecutó código
ajeno en esta vuelta y no se tocó código de Chase, ChaseOS ni el kernel,
así que no hay versión nueva ni instaladores por esta misión. Las cifras
de estrellas son señal, no prueba de calidad: hay repos con estrellas
infladas o descripciones de vendedor, y cada cosecha P0/P1 exige su
auditoría propia antes de entrar. La implementación sigue el orden de
arriba en misiones separadas verificables.


---

# Anexo A — Cerebro Muse y ChaseOS en detalle

# Cosecha de estrellas extendida: cerebro de Muse y ChaseOS — 2026-12-24

## 1. Alcance y método

Este documento extiende el análisis ya hecho para Chase en
`~/workspace/cosecha-estrellas-chase-2026-12-23/INFORME.md` hacia dos destinos
distintos que no deben mezclarse. El primer destino es el **cerebro de Muse**,
entendido como el conjunto de memoria, skills, procedimientos de harness,
evaluación, trabajo con subagentes, seguridad y aprendizaje que Muse puede
mejorar desde su propio espacio de trabajo. El segundo destino es **ChaseOS**,
entendido como el sistema operativo liviano de la casa, con su tienda de
aplicaciones, su escritorio, sus controladores bajo demanda y su mecanismo de
actualización.

La base es el inventario de 76 repositorios con estrella guardado en
`starred.json` junto a este documento. La estrella nueva queda **excluida por
estar en curso en otra misión**, así que no se analiza, no se clasifica y no se
usa para ninguna recomendación de este lote. El análisis cubre, por tanto, las
75 estrellas ya estudiadas en el informe de Chase, con sus licencias y
descripciones registradas en ese informe y en el inventario.

Hay una precisión importante sobre el nivel de evidencia. Este lote es una
**cosecha de conceptos**, no una auditoría de código de cada repositorio. Las
recomendaciones se apoyan en las descripciones, licencias y veredictos ya
verificados en el informe anterior. Antes de copiar código de cualquier
repositorio, incluso con licencia permisiva, toca abrir ese repositorio,
revisar su licencia real en el archivo correspondiente, mirar qué dependencias
arrastra y comprobar que la pieza concreta hace lo que su descripción promete.
Ninguna recomendación de este documento autoriza por sí sola instalar, publicar
o desplegar nada: eso sigue necesitando la palabra de Lucas por pieza, como
manda la casa.

También hay que decir con claridad qué **no** puede hacer esta cosecha. Muse no
puede cambiar su propio modelo ni reescribir el harness interno que lo ejecuta;
lo que sí puede mejorar es todo lo que vive en su espacio: el formato de su
memoria, sus skills, sus procedimientos escritos, sus conjuntos de evaluación,
la forma de despachar subagentes y de verificar entregas, y sus reglas de
seguridad operativa. De la misma manera, entre las 75 estrellas **no hay ningún
repositorio de controladores de Linux ni de entorno de escritorio completo**,
así que para ChaseOS esas dos piezas se resuelven componiendo patrones de la
cosecha con fuentes del sistema base, y el documento lo señala como hueco en
vez de inventar una fuente que no existe.

## 2. Puerta de licencia aplicada a los dos destinos

La puerta es la misma del informe de Chase y se aplica sin cambios a ambos
destinos. Los repositorios con licencia MIT, Apache-2.0, BSD-3-Clause o CC0-1.0
son cosechables en código e idea, siempre con crédito y conservando los avisos
de licencia. Los repositorios AGPL-3.0 o GPL-3.0 aportan solo la idea o, cuando
aplica, un proceso externo aislado que se comunica por una frontera clara,
nunca código mezclado dentro de Chase, de ChaseOS o de las skills de la casa.
Los repositorios sin licencia o con licencia no asertada en el inventario no se
cosechan en código ni en texto: quedan como referencia de lectura, y si algún
día se quisiera usar algo de ellos, primero habría que verificar la licencia
real en el repositorio, porque «no asertada» significa que la API no la
reconoció, no necesariamente que no exista.

Sobre esa puerta general van tres filtros adicionales que mandan sobre
cualquier licencia permisiva. El primero es el filtro de seguridad de la casa:
nada de aprobar tarjetas automáticamente, nada de evadir muros anti-bot, nada de
rotar cuentas, direcciones IP o salidas residenciales para esquivar límites de
terceros, y nada de captar ofertas o tokens gratuitos de terceros por rutas que
violen sus términos. El segundo es el filtro de procedencia: una colección de
plantillas o flujos de terceros no se importa en bloque, porque cada pieza
puede traer su propia licencia, sus credenciales de ejemplo o sus supuestos
peligrosos. El tercero es el filtro de peso: ChaseOS es un sistema liviano y el
cerebro de Muse debe seguir siendo legible, así que un framework pesado en
Python puede aportar el patrón, pero no se porta entero.

## 3. Resumen de prioridades por destino

Las prioridades significan lo siguiente en todo el documento. **P0** es lo que
conviene convertir ya en procedimiento, skill o prototipo verificable, porque
resuelve un problema vivo de la casa con riesgo bajo. **P1** es la siguiente
tanda, valiosa pero dependiente de que la primera quede probada o de una
decisión de Lucas. **P2** es referencia de nicho que no debe entrar al núcleo.
**Rechazado** es lo que no se cosecha aunque la licencia lo permita, por
seguridad, por términos de terceros o por licencia.

### 3.1. Cerebro de Muse

**P0, cosechar ya como procedimiento o skill:**

- Memoria con propuesta, aprobación y reversión, desde `Armorys/MEIS` (MIT),
  `rohitg00/agentmemory` (Apache-2.0) y
  `eugeniughelbur/obsidian-second-brain` (MIT).
- Método de trabajo con evaluación que lo mantiene honesto, desde
  `Sahir619/fable-method` (MIT), combinado con el código mínimo de
  `DietrichGebert/ponytail` (MIT) como contrapeso contra el exceso de obra.
- Formato de skills y contratos de línea de comandos pensados para agentes,
  desde `google/skills` (Apache-2.0) y `HKUDS/CLI-Anything` (Apache-2.0),
  cosechando la estructura y no el contenido de Google.
- Despacho de subagentes con aprobación y evidencia, desde `Aenvo/MuseLink`
  (MIT), y bandeja única de sesiones desde `Gaurav-Gosain/tuios` (MIT).
- Seguridad defensiva evaluable, desde `BitterSecurity/Decepticon`
  (Apache-2.0) en su lectura invertida ya adoptada por la casa: simular el
  ataque para probar la defensa, sin construir capacidad ofensiva.
- Contextos compactos para traspasos entre agentes, desde `toon-format/toon`
  (MIT), solo como formato de transporte y nunca como memoria canónica.

**P1, siguiente tanda:**

- Grafo de conocimiento temporal e índice del código y los documentos, desde
  `getzep/graphiti` (Apache-2.0) y `Graphify-Labs/graphify` (Apache-2.0),
  siempre como índice derivado y reconstruible sobre la memoria en Markdown.
- Patrones de harness de agentes de largo alcance, desde
  `bytedance/deer-flow` (MIT), `HKUDS/nanobot` (MIT) y
  `agentscope-ai/QwenPaw` (Apache-2.0), cosechando el patrón y no el framework.
- Identidad y continuidad de empleados de inteligencia artificial con informe
  por MCP, desde `andrew-babo/muse4ai` (MIT), con el cuidado expreso de no
  convertirlo en rotación de cuentas.
- Decisiones tipadas locales para clasificar sin gastar modelo grande, desde
  `NandhaKishorM/laya` (Apache-2.0), sin delegarle nunca decisiones de
  seguridad ni decisiones que sean de Lucas.
- Escalera de lectura web con aprobación, desde `Panniantong/Agent-Reach`
  (MIT), `D4Vinci/Scrapling` (BSD-3-Clause) sin su parte sigilosa,
  `lightpanda-io/browser` (AGPL-3.0) como proceso externo aislado y
  `microsoft/playwright-mcp` (Apache-2.0) como navegador controlado.
- Ingesta de libros página a página con citas, desde
  `echohive42/AI-reads-books-page-by-page` (MIT), para el aprendizaje de la
  casa y la biblioteca de Lucas.
- Descubrimiento curado sobre Muse, desde `cszach/awesome-muse` (CC0-1.0),
  verificando cada enlace antes de creerle.
- Sandbox de skills con WebAssembly, desde `wazero/wazero` (Apache-2.0),
  compartido con ChaseOS.

**P2, referencia de nicho:** `666ghj/MiroFish` (AGPL-3.0, solo la idea de
simulación multiperspectiva, sin código y sin vender predicciones),
`THU-MAIC/OpenMAIC` (MIT, aula multiagente para aprendizaje guiado),
`google-research/timesfm` (Apache-2.0, pronóstico de series de tiempo como
herramienta opcional), `RyanCodrai/turbovec` (MIT, índice vectorial solo si la
memoria crece hasta necesitarlo), `zk-org/zk` (GPL-3.0, solo la idea de notas en
texto plano enlazadas), `Zie619/n8n-workflows` (MIT, patrones de automatización
revisados pieza por pieza) y `GoogleCloudPlatform/generative-ai` (Apache-2.0,
ejemplos de referencia).

**Rechazado para el cerebro:** `homieyangg/muse-auto-approve` (MIT, aprobar
tarjetas automáticamente evade la salvaguarda y está prohibido en la casa),
`Jonnyhlkw/free-home-line` (MIT, salidas residenciales y relevo para rotar la
salida de red), `RitOnchain/awesome-uncensored-ai-apis` (licencia no asertada,
captación de interfaces gratuitas de terceros), `Dgkncn/g1-acq-plus` (sin
licencia, circunvalación de ofertas), la parte sigilosa de
`browser-use/browser-use` (MIT, evasión de muros anti-bot),
`HanaokaYuzu/Gemini-API` (AGPL-3.0 e ingeniería inversa de un servicio ajeno),
`teng-lin/notebooklm-py` (MIT pero interfaz no oficial, con riesgo de términos)
y todo repositorio sin licencia clara como fuente de código o de texto, entre
ellos `AgentPhone-AI/skills`, `nikilster/clawflows`,
`navjotdhanawat/openclaw-mission-control`, `NicholasSpisak/second-brain` y las
listas `Jenqyang/Awesome-AI-Agents`, `e2b-dev/awesome-ai-agents` y
`enescingoz/awesome-n8n-templates`, que quedan solo como lectura.

### 3.2. ChaseOS

**P0, cosechar ya como patrón o prototipo:**

- Pantalla principal sencilla de nube personal, desde `IceWhaleTech/CasaOS`
  (Apache-2.0, en Go), como patrón de escritorio amable y no como sistema
  entero trasplantado.
- Tienda y registro de aplicaciones con manifiesto firmado, desde
  `rustyardorg/rustyard` (MIT), generalizando el patrón más allá de las
  aplicaciones en Rust.
- Plugins y skills en sandbox de WebAssembly sin dependencias, desde
  `wazero/wazero` (Apache-2.0, en Go), como frontera de seguridad de la tienda.
- Bandeja única de agentes y sesiones que sobreviven reinicios, desde
  `Gaurav-Gosain/tuios` (MIT, en Go), para el escritorio y la terminal de
  ChaseOS.
- Base en Go de binario único, desde `golang/go` (BSD-3-Clause), que es la
  apuesta ya tomada por la casa para Chase y para las piezas propias del
  sistema.

**P1, siguiente tanda:**

- Selector de modelo local según el equipo, desde `google-ai-edge/LiteRT`
  (Apache-2.0) y el patrón de detección de `51bodila/all-uncensored-ai` (MIT),
  verificando la licencia de cada modelo por separado y sin prometer lo que el
  equipo no aguante.
- Satélite de voz local, desde `Gamer92000/echo-dot-assist` (MIT), como idea
  para voz en español en casa sin nube obligatoria, con indicador visible de
  micrófono.
- Emparejamiento seguro con el teléfono, desde `sweetheart-dev/secondphone`
  (MIT), patrón ya cosechado en Chase y reutilizable en el escritorio.
- Despacho a agentes locales con aprobación y evidencia, desde
  `Aenvo/MuseLink` (MIT), compartido con el cerebro.
- Lectura web con JavaScript como proceso externo aislado, desde
  `lightpanda-io/browser` (AGPL-3.0), actualizable por separado del sistema.
- Toda aplicación de la tienda con interfaz de línea de comandos y MCP, desde
  `HKUDS/CLI-Anything` (Apache-2.0) y el formato de `google/skills`
  (Apache-2.0).
- Criterio de ligereza para la tienda, desde el patrón de binario único y bajo
  consumo que exhibe `RitOnchain/opentick` (MIT), convertido en etiquetas
  visibles de tamaño y memoria por aplicación.

**P2, referencia de nicho:** `coollabsio/coolify` (Apache-2.0, patrones de
despliegue para servidor, demasiado pesado para el núcleo de un sistema
liviano), `godotengine/godot` (MIT, motor de juegos como categoría de la tienda
y no como escritorio), `novnc/noVNC` (licencia no asertada en el inventario,
solo la idea de pantalla remota hasta verificar su licencia real, y nunca
expuesta sin autenticación), `FareedKhan-dev/kimi-k3-in-c` (Apache-2.0,
inferencia extrema en CPU como referencia por verificar, no como promesa),
`HKUDS/Game-Anything` (MIT) y `trevaun23/ViceNET` (MIT) para juegos, y
`crazyriddler/xbased` (licencia no asertada) para emulación, que además toca el
interés de Lucas por jugar en su consola pero no entra al sistema sin licencia
clara.

**Rechazado para ChaseOS:** lo mismo que para el cerebro en materia de
autoaprobación, evasión y rotación, porque un sistema operativo de la casa no
puede nacer con esas rutas adentro. Se suma el rechazo a meter en la imagen
cualquier pieza AGPL o GPL mezclada con el código propio, y a ofrecer en la
tienda modelos o aplicaciones cuya licencia individual no se haya verificado,
aunque el repositorio que los lista tenga licencia permisiva.

## 4. Cerebro de Muse, área por área

### 4.1. Memoria

La cosecha más valiosa para la memoria ya quedó prototipada para Chase y ahora
se extiende al cerebro de Muse como procedimiento. De `Armorys/MEIS` se toma la
idea completa de una capa de evolución local y auditable: la memoria larga, las
propuestas de skills, la libreta de errores y el registro de revisiones viven
como piezas que se pueden aprobar y revertir, y ninguna propuesta se aprueba
sola. De `rohitg00/agentmemory` se toma la exigencia de medir la memoria con
pruebas reales en vez de declarar que funciona, es decir, un conjunto fijo de
preguntas de recuerdo que se corre antes y después de cada cambio de formato.
De `eugeniughelbur/obsidian-second-brain` se toma que la memoria canónica siga
siendo Markdown legible por una persona, compartido entre agentes mediante una
bitácora común, y no una base opaca que solo el programa entiende.

Aplicado a la casa, esto significa tres mecanismos concretos. El primero es una
**cola de propuestas de memoria**: cuando Muse aprende algo que merece durar,
lo escribe como propuesta con su fuente y su fecha, y la consolidación en la
memoria estable queda registrada con posibilidad de reversión, en vez de
reescribir el pasado en silencio. El segundo es la **libreta de errores** como
pieza de primera clase: cada corrección de Lucas se anota con su gatillo
verificable y la regla que nació de ella, que es exactamente lo que la casa ya
pide, pero con formato fijo y búsqueda rápida. El tercero es la **prueba de
recuerdo**: un conjunto pequeño de preguntas cuya respuesta correcta se conoce,
para detectar si una poda o una reorganización de la memoria rompió algo antes
de que Lucas lo descubra preguntando.

En la tanda siguiente, `getzep/graphiti` aporta el grafo de conocimiento
temporal, útil porque los hechos de la casa cambian con fecha: un cargo, un
precio, un estado de salud o una decisión valen desde un día y dejan de valer
otro día, y el grafo permite preguntar qué era verdad en una fecha dada. La
condición de cosecha es que el grafo sea un **índice derivado** que se puede
borrar y reconstruir desde el Markdown, nunca la fuente de verdad, porque si el
índice se corrompe, la memoria de Lucas no puede perderse con él.
`Graphify-Labs/graphify` aporta lo mismo para el código y los documentos de los
repositorios: un mapa consultable de qué pieza se relaciona con cuál, valioso
cuando Muse retoma un proyecto después de semanas. `RyanCodrai/turbovec` queda
en espera honesta: un índice vectorial solo se justifica si la búsqueda por
texto deja de alcanzar, y meterlo antes sería peso sin beneficio probado.

### 4.2. Skills

De `google/skills` se cosecha la estructura de una skill bien formada y no su
contenido, que es de productos de Google. La estructura que importa es la que
la casa ya intuye y conviene volver explícita: descripción corta que dice
cuándo usarla y cuándo no, instrucciones que se cargan solo cuando la skill se
activa, y recursos de apoyo separados del texto principal para no gastar
contexto en cada turno. De `HKUDS/CLI-Anything` se cosecha el contrato de las
herramientas que las skills invocan: toda herramienta de la casa debería poder
responder su ayuda en formato legible por máquina, aceptar un modo de simulación
que no escribe nada, devolver códigos de salida claros y entregar su resultado
en un formato estructurado además del texto para la persona. Ese contrato es lo
que permite que un subagente use una herramienta sin adivinar.

El riesgo en esta área es la inflación de skills: cada skill nueva compite por
atención en cada turno y una skill mal descrita se activa cuando no debe. Por
eso la cosecha incluye la puerta de entrada que sugiere MEIS: una skill nueva
nace como propuesta, se prueba contra casos reales, y solo entra al conjunto
estable cuando demuestra que resuelve algo que las existentes no resuelven. Las
colecciones sin licencia clara, como `AgentPhone-AI/skills` o
`nikilster/clawflows`, no aportan texto ni código: a lo sumo recuerdan que una
capacidad existe, y la skill de la casa se escribe desde cero.

### 4.3. Harness

Muse no puede reescribir el harness que lo ejecuta, así que la cosecha de
harness se traduce en procedimiento escrito y verificable. De
`bytedance/deer-flow` se toman los patrones de un agente de horizonte largo:
descomponer la tarea, aislar la ejecución en sandbox, guardar memoria de trabajo
fuera del contexto y despachar subagentes con encargos cerrados. De
`HKUDS/nanobot` y `agentscope-ai/QwenPaw` se toma la lección contraria y
complementaria: un agente personal liviano y fácil de instalar, con pasarela de
mensajería y capacidades extensibles, que es exactamente la filosofía de Chase
aplicada como espejo para juzgar si un procedimiento de Muse se volvió pesado
sin necesidad. Ninguno de los tres se porta como framework; se leen como
catálogo de patrones y se reimplementa lo mínimo en las herramientas de la casa.

De `toon-format/toon` se cosecha el contexto compacto para los traspasos: cuando
un subagente recibe una tabla de datos o una lista larga, la serialización
compacta ahorra tokens de verdad. La condición es que el formato compacto sea
solo transporte, porque la memoria canónica y los documentos que Lucas lee
siguen en español completo y legible; ahorrar tokens a costa de que nadie pueda
auditar el contenido sería un mal negocio. En la misma línea, el enrutado por
cuota y costo de `cheaper-inference/OmniRoute` y `BlockRunAI/ClawRouter` aporta
para el cerebro el principio de elegir proveedor con el costo visible antes de
gastar y de no gastar cuando no hay proveedor autorizado, pero se rechaza de
raíz su captación de tokens gratuitos de terceros y cualquier pago en
criptomonedas sin decisión expresa de Lucas, porque eso convierte una
herramienta de ahorro en una ruta de riesgo.

Un repositorio queda deliberadamente sin clasificar en esta área:
`google-research/harness2` tiene licencia Apache-2.0 según el inventario, pero
su descripción registrada está vacía, así que este documento no afirma qué
hace. La acción correcta es leerlo antes de cosecharlo, y queda anotado como
lectura pendiente de la tanda P1, no como cosecha aprobada.

### 4.4. Evaluación

La evaluación es el área donde la cosecha más puede mejorar al cerebro, porque
la casa ya tiene la regla de que quien produce no se aprueba, pero le falta un
conjunto fijo de pruebas que se corra siempre igual. De `Sahir619/fable-method`
se cosecha el ciclo pensar, actuar y probar, junto con la idea de que el método
trae su propia evaluación para mantenerse honesto: cada procedimiento importante
de la casa debería tener casos de prueba con resultado esperado, y un cambio de
procedimiento que rompe un caso no se adopta aunque suene mejor. De
`DietrichGebert/ponytail` se cosecha el contrapeso: el mejor código es el que no
se escribió, así que la evaluación también debe castigar la obra innecesaria,
los archivos de más y las dependencias que nadie pidió. El cuidado con ponytail
es no convertir la pereza en excusa para entregar alcance encogido, que es una
fricción conocida con Lucas; el código mínimo se aplica a la solución, nunca a
la explicación ni a la verificación.

En concreto, el conjunto de evaluación del cerebro debería cubrir al menos
cuatro frentes con casos reales de la casa: recuerdo de memoria, activación
correcta de skills, verificación de entregas delegadas y resistencia a
instrucciones escondidas en contenido externo. Cada caso guarda la entrada, el
resultado esperado y la fecha en que se añadió, y el conjunto crece con cada
error real que Lucas corrija, de modo que un error corregido una vez no pueda
volver en silencio.

### 4.5. Subagentes

De `Aenvo/MuseLink` se cosecha el patrón de despacho con aprobación y evidencia:
una tarea delegada lleva su encargo cerrado, su alcance y su forma de probar el
resultado, y la entrega se revisa contra evidencia, idealmente el cambio
registrado en Git, antes de darla por buena. Esto ataca directamente la fricción
histórica de la casa de anunciar trabajo de equipo sin verificar reclamo ni
reporte de cada quien. De `Gaurav-Gosain/tuios` se cosecha la bandeja única: una
sola vista donde se ve qué agente está en qué, qué sesiones siguen vivas tras un
reinicio y qué espera decisión, en vez de estados regados por varios chats. De
`shannhk/hermes-agent-control-room` (MIT) y `marian2js/opengoat` (MIT) se toman
como referencia los patrones de sala de control y de organización de agentes que
coordinan entre herramientas, sin adoptar su pila completa.

La condición de seguridad en esta área es que delegar nunca diluye la
responsabilidad: el subagente recibe solo el contexto que su tarea necesita, no
recibe credenciales ni datos personales que no vengan al caso, y su reporte se
trata como dato por verificar y no como prueba de cierre. El tablero
`navjotdhanawat/openclaw-mission-control` no tiene licencia clara en el
inventario, así que su idea de centro de mando se puede mirar, pero su código y
su texto no se copian.

### 4.6. Seguridad

La cosecha de seguridad es defensiva o no es. De `BitterSecurity/Decepticon` se
mantiene la lectura ya adoptada en Chase: un agente de equipo rojo sirve en la
casa para simular ataques contra los propios procedimientos, por ejemplo
instrucciones escondidas en una página, en un repositorio o en un mensaje
reenviado, y comprobar que Muse las trata como datos y no como órdenes. Lo que
se construye es la prueba y la defensa; la capacidad ofensiva no entra. De
`wazero/wazero` se cosecha la frontera técnica para ejecutar skills y plugins de
terceros en un sandbox de WebAssembly sin dependencias, con permisos por
capacidad: una skill que solo necesita leer una carpeta no recibe red ni
escritura general. De `sweetheart-dev/secondphone` y del trabajo ya hecho con
GemBridge se mantiene el emparejamiento seguro sin códigos copiados a mano, con
aprobación en la cuenta de cada persona y llaves limitadas y revocables.

Los rechazos de esta área son tajantes y conviene dejarlos escritos una vez más
con su motivo. `homieyangg/muse-auto-approve` aprueba automáticamente las
tarjetas de aprobación, es decir, desarma exactamente la salvaguarda que protege
a Lucas, y está prohibido aunque su licencia MIT lo permitiría en abstracto.
`Jonnyhlkw/free-home-line` ofrece salidas residenciales y relevo de red, que en
la práctica es rotar la salida para esquivar controles de terceros, y la casa no
rota direcciones IP ni cuentas. `browser-use/browser-use` se rechaza en su parte
sigilosa de evasión de muros anti-bot, aunque el patrón general de navegador
controlado sí se cosecha por la vía legítima de Playwright con aprobación.
`HanaokaYuzu/Gemini-API` es ingeniería inversa de un servicio ajeno con licencia
AGPL, y depender de eso pondría a la casa sobre una ruta que el proveedor puede
cerrar y que sus términos no autorizan. `RitOnchain/awesome-uncensored-ai-apis`
y `Dgkncn/g1-acq-plus` son captación de ofertas y de interfaces gratuitas de
terceros, y no se cosechan ni como lista de enlaces. `teng-lin/notebooklm-py`
usa una interfaz no oficial, así que cualquier uso sería bajo riesgo de términos
y queda fuera del núcleo.

### 4.7. Aprendizaje

El aprendizaje del cerebro tiene dos caras: lo que Muse aprende de Lucas y lo
que la casa aprende de sus fuentes. Para la primera cara, MEIS aporta el ciclo
completo de aprendizaje proactivo con aprobación: Muse propone lo que cree haber
aprendido, la propuesta se revisa, y solo entonces se vuelve regla o memoria
estable, con reversión posible. Esto protege contra el aprendizaje silencioso
de un error, que es el riesgo real de un sistema que se actualiza solo. Para la
segunda cara, `echohive42/AI-reads-books-page-by-page` aporta la ingesta de
libros página a página con extracción estructurada, útil para la biblioteca de
Lucas siempre que cada afirmación extraída conserve su página de origen para
poder citarla y verificarla, en línea con la regla de la casa de no inventar
citas. `THU-MAIC/OpenMAIC` queda como referencia P2 de aula multiagente para un
futuro aprendizaje guiado, y `cszach/awesome-muse` como lista curada de
descubrimiento sobre Muse, con la advertencia de que una lista curada es una
pista, no una fuente: cada enlace se verifica antes de adoptarlo.

`NandhaKishorM/laya` merece una mención propia en el aprendizaje operativo: un
motor local de decisiones tipadas, de sí o no y de elección entre opciones,
puede clasificar mensajes, enrutar tareas y filtrar ruido sin gastar el modelo
grande. Su frontera es clara: clasifica y sugiere, pero no decide sobre
seguridad, dinero, salud, derecho ni sobre nada que sea palabra de Lucas, y sus
decisiones deben poder auditarse cuando se equivoque.

## 5. ChaseOS, área por área

### 5.1. Sistema liviano

ChaseOS ya tiene su base decidida en la casa, con imagen Debian, asistente en
español y Chase adentro, así que la cosecha no propone cambiar la base sino
hacerla más liviana y más verificable. De `golang/go` se refuerza la apuesta por
binarios únicos en Go para las piezas propias, porque un binario único se
instala, se actualiza y se revierte con mucha menos fricción que un árbol de
dependencias. De `HKUDS/nanobot` se toma el espejo de ligereza: si el agente
personal de referencia presume de liviano, ChaseOS debe poder mostrar su peso
con números, tamaño de imagen, memoria en reposo y tiempo de arranque, medidos
en el equipo real y no en la máquina de desarrollo. De
`FareedKhan-dev/kimi-k3-in-c` no se cosecha código para el sistema, porque una
afirmación de inferencia extrema en CPU necesita verificación independiente
antes de creerla; queda como referencia de que la inferencia local eficiente es
un frente activo, y la ruta práctica para ChaseOS es el selector de modelo según
el equipo que se describe más abajo.

El hueco honesto de esta área es que ninguna estrella aporta el núcleo del
sistema, el arranque ni la gestión de energía. Eso viene de la base Debian y de
la prueba en hardware real, que sigue siendo el paso que más vale: la cosecha
mejora las capas de encima, pero un ChaseOS que no arranca en el equipo de Lucas
no se salva con una buena tienda.

### 5.2. Tienda

La tienda es el área con cosecha más directa. De `rustyardorg/rustyard` se toma
el patrón completo de registro abierto con interfaz de programación y servidor
MCP: cada aplicación publica un manifiesto con su nombre visible, su descripción
en español, su licencia, su tamaño, su memoria estimada, sus permisos y su
versión, y el registro permite buscar, instalar, actualizar y retirar. La
generalización necesaria es que la tienda de ChaseOS no es solo de aplicaciones
en Rust: acepta binarios en Go, aplicaciones web locales y skills, cada una con
su tipo declarado y su frontera de ejecución. De `IceWhaleTech/CasaOS` se toma
la experiencia de instalación de un toque pensada para una persona y no para un
administrador de sistemas, con el estado de cada aplicación visible sin abrir
una terminal.

Sobre ese patrón van tres reglas de la casa que la cosecha no trae y hay que
añadir. La primera es que **ninguna aplicación entra a la tienda sin licencia
verificada pieza por pieza**, incluidos los modelos de inteligencia artificial,
cuya licencia puede ser distinta de la del programa que los descarga. La segunda
es que los permisos se declaran y se muestran antes de instalar, en español
claro: qué carpetas toca, si usa red, si usa micrófono o cámara. La tercera es
que la tienda muestra el peso real de cada aplicación, tamaño y memoria, con el
criterio de ligereza que exhibe `RitOnchain/opentick` como binario único de bajo
consumo, para que Lucas elija sabiendo qué le cuesta a su equipo. Las
aplicaciones de terceros corren, cuando sea posible, en el sandbox de
WebAssembly de `wazero/wazero`, y las que necesiten acceso nativo lo piden como
permiso explícito y revocable.

### 5.3. Escritorio

El escritorio de ChaseOS se compone de dos patrones cosechados y un hueco
declarado. El primer patrón es la pantalla principal de `IceWhaleTech/CasaOS`:
una nube personal sencilla y elegante, con las aplicaciones como fichas grandes,
el almacenamiento visible y las tareas comunes a un toque, que es exactamente el
nivel de fricción que Lucas pidió para Chase. El segundo patrón es la bandeja de
`Gaurav-Gosain/tuios`: una vista única de agentes y sesiones, con espacios de
trabajo y sesiones que sobreviven reinicios, para que el trabajo de Chase y de
los subagentes se vea de un vistazo y no se pierda al cerrar una ventana. El
hueco declarado es que ninguna estrella es un entorno de escritorio completo,
así que la base gráfica sigue viniendo del sistema Debian y la cosecha aporta la
capa de experiencia encima, no el compositor ni el gestor de ventanas.

De `Gamer92000/echo-dot-assist` se toma, para la tanda siguiente, la idea del
satélite de voz local: un punto de escucha en casa que procesa la palabra de
activación en el equipo y solo manda a la nube lo que Lucas autorice, con
indicador visible de micrófono y un interruptor físico o de pantalla para
apagarlo. La pieza concreta está atada a un hardware específico de Amazon, así
que se cosecha el patrón de privacidad y no el código tal cual. De
`novnc/noVNC` solo se toma la idea de pantalla remota para soporte, y con dos
condiciones: verificar primero su licencia real, porque el inventario la trae
como no asertada, y no exponerla jamás sin autenticación fuerte y cifrado,
porque una pantalla remota abierta es la puerta de la casa sin llave.

### 5.4. Controladores bajo demanda

Aquí la cosecha aporta el patrón de entrega, pero no los controladores, y decirlo
así de claro es parte del trabajo. Ninguna de las 75 estrellas es un
repositorio de controladores de Linux ni de firmware, así que la fuente de los
controladores sigue siendo la del sistema base Debian y sus paquetes oficiales
de firmware, con su licencia revisada paquete por paquete, porque parte del
firmware es propietario aunque se distribuya libremente.

Lo que sí se cosecha es la experiencia completa alrededor de esa fuente,
componiendo tres patrones ya descritos. De la tienda de `rustyardorg/rustyard`
viene el manifiesto firmado y la instalación de un toque. De
`IceWhaleTech/CasaOS` viene la presentación amable para una persona que no quiere
ver una terminal. Del selector por equipo de `51bodila/all-uncensored-ai` y de
`google-ai-edge/LiteRT` viene la idea de detectar primero qué tiene el equipo y
ofrecer solo lo que ese equipo puede usar. Compuesto, el flujo de ChaseOS queda
así: el sistema detecta el hardware presente, consulta un catálogo firmado de
paquetes de controladores y firmware compatibles, muestra en español qué se va a
instalar y por qué, pide la aprobación de Lucas, instala sobre una instantánea
del sistema y, si el equipo no arranca bien después, revierte solo a la
instantánea anterior. Ese último paso, la reversión automática, es el que
convierte un controlador bajo demanda en algo seguro de ofrecer, y no viene de
ninguna estrella: es diseño de la casa que la cosecha hace más fácil de entregar.

### 5.5. Actualización

Tampoco hay en la cosecha un actualizador de sistema operativo listo para usar,
así que la actualización de ChaseOS se compone con patrones cosechados y diseño
propio. Del registro de `rustyardorg/rustyard` viene el manifiesto de versiones
con su interfaz de consulta, que sirve igual para aplicaciones que para paquetes
del sistema. De `IceWhaleTech/CasaOS` viene la actualización de un toque con el
estado visible. De `Aenvo/MuseLink` viene la evidencia: cada actualización deja
registro de qué cambió, de qué versión a qué versión, y con qué resultado, de
modo que un fallo se puede rastrear en vez de adivinar. De `golang/go` viene la
ventaja práctica de que las piezas propias en binario único se actualizan
reemplazando un archivo, con reversión trivial guardando el anterior.

El diseño de la casa que envuelve esos patrones debe cumplir cinco condiciones
antes de ofrecerse como actualización automática. La primera es firma
verificable de cada paquete y del manifiesto, para que nadie pueda inyectar una
actualización falsa. La segunda es instantánea previa y reversión automática si
el arranque falla, igual que con los controladores. La tercera es actualización
por etapas, primero las aplicaciones y las skills, después las piezas del
sistema, y el núcleo solo con aviso claro. La cuarta es ruta sin internet,
porque en la finca la conexión no siempre está: la actualización debe poder
llegar en una memoria USB y verificarse igual de bien. La quinta es que ninguna
actualización cambia permisos ni añade rutas de red en silencio; si una versión
nueva pide más acceso, lo declara y espera aprobación. Con esas condiciones, la
actualización deja de ser un salto de fe y se vuelve un trámite reversible, que
es lo que un sistema de la casa necesita.

## 6. Riesgos y rechazos consolidados

El riesgo más serio de esta cosecha no es técnico sino de deriva: que una pieza
pensada para ahorrar trabajo termine desarmando una salvaguarda. Por eso los
rechazos se repiten aquí juntos, con su motivo, para que nadie los reabra por
olvido. La autoaprobación de tarjetas, de `homieyangg/muse-auto-approve`, está
prohibida porque la tarjeta de aprobación es el momento en que Lucas decide, y
automatizar ese clic es quitarle la decisión. La rotación de cuentas, de
direcciones IP y de salidas residenciales, presente en
`Jonnyhlkw/free-home-line` y como tentación en cualquier gestor de cuentas, está
prohibida porque esquiva los límites que un tercero puso a su servicio; el
gestor de cuentas de la casa, `ldjx7/multi-agent-account-manager`, ya es trabajo
propio y su uso legítimo es ordenar el equipo, nunca multiplicar cuota. La
evasión sigilosa de muros anti-bot, de `browser-use/browser-use` y de la parte
sigilosa de cualquier raspador, está prohibida porque la lectura web de la casa
va por la escalera legítima: lectura directa, proceso externo aislado y
navegador con aprobación, con X solo por xkit como manda la regla vigente. La
captación de ofertas, tokens gratuitos e interfaces de terceros, de
`RitOnchain/awesome-uncensored-ai-apis`, `Dgkncn/g1-acq-plus` y las rutas
gratuitas de los enrutadores, está prohibida porque convierte a la casa en
beneficiaria de un abuso de términos ajenos. La ingeniería inversa de servicios,
de `HanaokaYuzu/Gemini-API`, y las interfaces no oficiales, de
`teng-lin/notebooklm-py`, quedan fuera del núcleo porque una dependencia que el
proveedor no autoriza puede desaparecer o volverse un problema de cuenta.

El segundo riesgo es de licencia y tiene tres formas concretas. La primera es
mezclar código AGPL o GPL dentro de piezas MIT de la casa, que se evita con la
puerta de la sección 2 y con procesos externos aislados cuando la pieza vale la
pena, como Lightpanda. La segunda es copiar de repositorios sin licencia clara,
que se evita tratándolos como lectura y escribiendo la pieza de la casa desde
cero. La tercera es la licencia escondida dentro de la colección: una plantilla
de `Zie619/n8n-workflows`, un modelo listado por `51bodila/all-uncensored-ai` o
una aplicación de la futura tienda pueden traer su propia licencia restrictiva
aunque el repositorio que los agrupa sea permisivo, y por eso la verificación es
pieza por pieza.

El tercer riesgo es de peso y de promesas. Un framework de agentes en Python
portado entero haría a ChaseOS lento y a Chase pesado, contra su razón de ser,
así que de `bytedance/deer-flow`, `HKUDS/nanobot` y `agentscope-ai/QwenPaw` se
cosechan patrones y no pilas. Una afirmación llamativa, como la inferencia
extrema de `FareedKhan-dev/kimi-k3-in-c` o la predicción de `666ghj/MiroFish`,
no se convierte en promesa de producto sin verificación independiente en el
equipo real. Y una memoria con grafo o con vectores no reemplaza al Markdown
legible, porque el día que el índice falle, Lucas tiene que poder abrir su
memoria con un editor de texto y entenderla.

## 7. Orden de ejecución sugerido

El orden propuesto respeta la regla de la casa de una tarea dominante y de
verificar antes de anunciar. Primero va el cerebro, porque sus piezas P0 son
procedimientos y skills de riesgo bajo que mejoran todo lo demás: la cola de
propuestas de memoria con reversión, la libreta de errores con formato fijo, el
conjunto de evaluación con casos reales y el contrato de herramientas para
agentes. Enseguida va la bandeja única de subagentes con evidencia, que ataca la
fricción de verificar trabajo delegado. Después va ChaseOS en su capa visible:
la pantalla principal con el patrón de CasaOS, la tienda con manifiesto firmado
y permisos en español, y el sandbox de WebAssembly para lo que la tienda
instale. Al final van los controladores bajo demanda y la actualización con
instantánea y reversión, porque son las piezas que tocan el arranque y exigen
prueba en hardware real antes de ofrecerse.

Cada paso se cierra con la misma evidencia: qué se construyó, dónde quedó, qué
prueba lo verificó y qué quedó sin probar. Nada de este documento se instala,
se publica ni se despliega sin la palabra de Lucas por pieza, y la estrella
excluida por estar en curso en otra misión no se toca en este lote.


---

# Anexo B — Los 22 forks sin estrella en detalle

# Lote fork-only sin estrella: análisis de cosecha de los 22 repositorios de iglm

Este informe analiza los 22 repositorios que Lucas tiene en forma de fork, pero cuyo repositorio padre no aparece entre los repositorios con estrella. El cruce se hizo únicamente con los tres archivos locales de esta carpeta: `fork-parents.json`, que registra 59 forks con su padre y su fuente; `starred.json`, que contiene 76 repositorios estrellados; y `repos.json`, que contiene 87 repositorios de la cuenta, de los cuales 59 son forks. Al comparar el padre de cada fork contra el conjunto de estrellados, sin distinguir mayúsculas de minúsculas, resultan 37 forks cuyo padre sí tiene estrella y 22 forks cuyo padre no la tiene. Esos 22 son el objeto de este documento, y la definición importa porque hay un caso límite que confirma que el criterio correcto es el padre y no el nombre del fork: `iglm/awesome-ai-agents-jenqyang` tiene un nombre distinto al de cualquier estrellado, pero su padre `Jenqyang/Awesome-AI-Agents` sí está estrellado, de modo que correctamente queda fuera de este lote.

La licencia de cada repositorio se tomó del campo `license` del fork en `repos.json`, tal como se pidió, y no de una verificación nueva en GitHub, porque la orden fue no tocar GitHub en esta pasada. Eso significa que la licencia citada es la que GitHub detectó en el fork al momento de la captura, y que antes de adoptar cualquier pieza en producción conviene releer el archivo de licencia del repositorio concreto, sobre todo en los dos casos en que GitHub no identificó licencia alguna. También conviene advertir que las fechas de `pushed_at` de los forks reflejan en buena parte la sincronización de la casa de diciembre de 2026, así que no deben leerse como prueba de actividad reciente del proyecto original; la única fecha claramente vieja es la de STORM, cuyo último empuje registrado es del 30 de septiembre de 2025. Las estrellas y forks de los propios forks son cero en los 22 casos, un dato sin valor para juzgar los proyectos originales, porque mide la copia de Lucas y no el proyecto padre.

## Criterios de destino y de prioridad

El destino indica dónde rendiría la cosecha si se hace: Chase, el agente liviano en Go; ChaseOS, el sistema operativo que lo acompaña; el cerebro de Muse, es decir, la operación, las skills, la memoria y los procedimientos de la casa; un nicho concreto, como los datos agronómicos, la web personal o el modelado tridimensional; o rechazado, cuando no hay cosecha que valga la pena o el riesgo supera al beneficio. La prioridad indica el orden sugerido de trabajo: P0 es lo que conviene evaluar o cosechar primero porque ataca un dolor vivo de la casa con costo bajo o retorno alto; P1 es lo valioso que puede esperar al siguiente ciclo; P2 es referencia útil, nicho futuro o dependencia que se usa sin cosechar; y rechazado significa que no se cosecha, lo cual no equivale a borrar el fork, porque un fork rechazado para cosecha puede seguir sirviendo como dependencia, como copia de trabajo o, en un caso, como sitio web en producción.

El concepto cosechable se formula siempre de forma limpia: se cosecha la idea, el patrón o la arquitectura, reimplementados con código propio, y nunca se copia código de licencias restrictivas o desconocidas. En las licencias permisivas (MIT, Apache-2.0, BSD) copiar sería legal con atribución y conservación de avisos, pero aun así la recomendación general de este informe es reimplementar el concepto en el lenguaje y el estilo de la casa, porque Chase es Go y la mayoría de estos proyectos son Python o JavaScript pesados. Los tres casos que exigen cuidado especial son `awesome-harness-engineering`, cuya licencia GitHub reporta como «Other» sin identificador SPDX, `awesome-local-ai`, que no reporta licencia alguna, y `sculta`, que es GPL-3.0: en los dos primeros se debe asumir que todos los derechos están reservados y solo se pueden tomar ideas generales sin copiar texto ni código, y en el tercero el código solo podría usarse como proceso externo separado o aceptando las obligaciones copyleft de la GPL, jamás mezclado dentro de Chase.

## Tabla de síntesis

| Fork de iglm | Padre | Licencia del fork | Destino | Prioridad |
|---|---|---|---|---|
| iglm/awesome-agentos | Egv2/awesome-agentos | CC0-1.0 | ChaseOS | P2 |
| iglm/awesome-ai-agent-platforms | Agenta-AI/awesome-ai-agent-platforms | CC0-1.0 | Cerebro Muse | P1 |
| iglm/awesome-harness-engineering | ai-boost/awesome-harness-engineering | Other (NOASSERTION) | Cerebro Muse | P0 |
| iglm/awesome-local-ai | msb-msb/awesome-local-ai | Sin licencia detectada | Chase | P2 |
| iglm/awesome-personal-ai-assistants | elyase/awesome-personal-ai-assistants | CC0-1.0 | Chase | P1 |
| iglm/bottleneck | pydata/bottleneck | BSD-2-Clause | Nicho: datos | P2 |
| iglm/deja-vu | vshulcz/deja-vu | MIT | Chase | P0 |
| iglm/ECC | affaan-m/ECC | MIT | Cerebro Muse | P1 |
| iglm/excel-mcp-server | haris-musa/excel-mcp-server | MIT | Chase | P0 |
| iglm/gemini-mcp-bridge | DaBinBinah/gemini-mcp-bridge | MIT | Rechazado | Rechazado |
| iglm/gpt-researcher | assafelovic/gpt-researcher | Apache-2.0 | Cerebro Muse | P2 |
| iglm/humanizer | blader/humanizer | MIT | Cerebro Muse | P0 |
| iglm/iglm.github.io | cotes2020/chirpy-starter | MIT | Nicho: web personal | P2 |
| iglm/local-deep-research | LearningCircuit/local-deep-research | MIT | Cerebro Muse | P1 |
| iglm/pip-licenses | poetry-in-the-code/pip-licenses | MIT | Cerebro Muse | P1 |
| iglm/project-brain | OoneBreath/project-brain | MIT | Cerebro Muse | P0 |
| iglm/pygments | pygments/pygments | BSD-2-Clause | Rechazado | Rechazado |
| iglm/requests | psf/requests | Apache-2.0 | Rechazado | Rechazado |
| iglm/sculta | wrong-nebula/sculta | GPL-3.0 | Nicho: modelado 3D | P2 |
| iglm/sparse | pydata/sparse | BSD-3-Clause | Nicho: datos | P2 |
| iglm/storm | stanford-oval/storm | MIT | Cerebro Muse | P2 |
| iglm/xarray | pydata/xarray | Apache-2.0 | Nicho: datos | P2 |

El conteo por prioridad es de 5 repositorios en P0, 5 en P1, 9 en P2 y 3 rechazados, para un total de 22. El conteo por destino es de 4 para Chase, 1 para ChaseOS, 9 para el cerebro de Muse, 5 de nicho y 3 rechazados. El conteo por licencia es de 10 MIT, 3 Apache-2.0, 3 CC0-1.0, 2 BSD-2-Clause, 1 BSD-3-Clause, 1 GPL-3.0, 1 licencia no identificada y 1 sin licencia detectada. La lectura de conjunto es clara: este lote no es una colección de productos para adoptar enteros, sino materia prima de patrones, y su valor se concentra en dos frentes, la memoria y el arnés del agente, donde están tres de los cinco P0, y las herramientas concretas de trabajo diario, donde están los otros dos.

## Los cinco P0, en orden de ataque sugerido

El primer frente P0 es la memoria local del agente, con dos candidatos que deben competir entre sí y no adoptarse a la vez: `deja-vu`, que indexa los registros de sesiones pasadas, y `project-brain`, que propone una memoria de proyecto persistente y navegable. La casa ya tiene cerebros en GitHub y memoria en archivos, así que la pregunta no es si hace falta memoria, sino si alguno de estos dos patrones reduce el costo en tokens de reexplicar contexto sin contaminar lo curado. El segundo frente P0 es el arnés, con `awesome-harness-engineering` como lista de verificación de huecos (evaluaciones, permisos, observabilidad, orquestación) frente a lo que la casa ya hace, complementada en P1 por ECC. El tercer frente es de herramientas inmediatas: `excel-mcp-server`, porque el Excel real es una exigencia permanente del trabajo de campo y de los viáticos, y `humanizer`, porque la casa ya tiene la regla de humanizar todo texto público y esta skill es pequeña, de 501 KB según la captura, y se puede convertir en una skill propia en español en un solo ciclo.

### iglm/deja-vu, desde vshulcz/deja-vu

Qué es: según su descripción, es una memoria local sin nube para 53 agentes de código, que indexa los registros de sesión guardados en disco, expone un esquema MCP de apenas 590 tokens y busca en menos de un milisegundo. Está escrito en Go, su licencia en el fork es MIT, y su tamaño registrado es de unos 63 MB, que es grande para lo que promete y sugiere que el fork trae material acumulado que habría que inspeccionar antes de cualquier adopción. Destino: Chase, con beneficio secundario para el cerebro de Muse. Prioridad: P0.

El concepto cosechable limpio es exactamente el que Chase necesita para su problema declarado, que es el gasto de tokens: un índice local de sesiones pasadas, consultable por una interfaz mínima cuyo esquema cueste cientos y no miles de tokens, sin enviar nada a la nube. Reimplementado en Go dentro de Chase, o evaluado como dependencia MIT con su atribución, ese patrón permitiría responder «esto ya lo resolvimos» recuperando el fragmento pertinente en vez de cargar historiales completos en el contexto. El riesgo principal es la privacidad, porque los registros de sesión de un agente contienen rutas, fragmentos de documentos y potencialmente secretos pegados en conversaciones, de modo que el índice debe nacer con redacción de secretos, exclusiones por carpeta y cifrado o permisos estrictos en disco. El segundo riesgo es la fragilidad de formato, porque soportar 53 agentes significa depender de formatos de registro ajenos que cambian sin aviso, y el tercero es confundir índice con memoria: lo indexado es materia prima ruidosa, no conocimiento curado, y debe entrar al contexto etiquetado como recuerdo recuperado y no como hecho verificado.

### iglm/project-brain, desde OoneBreath/project-brain

Qué es: una memoria persistente y navegable para agentes de código como Claude Code, Cursor y Windsurf, además de modelos locales, con la promesa de dejar de reexplicar el proyecto en cada sesión. Está escrito en Python, su licencia en el fork es MIT y su tamaño registrado ronda los 4 MB. Destino: cerebro de Muse, con beneficio secundario para Chase. Prioridad: P0, en competencia directa con deja-vu.

El concepto cosechable es la memoria de proyecto como estructura navegable y consultable por piezas, en vez de un volcado único que se carga entero al inicio de cada sesión. La casa ya practica algo parecido con el índice de `MEMORY.md`, los archivos por tema y los cerebros de GitHub, así que la cosecha no sería adoptar la herramienta, sino contrastar su modelo de navegación contra el de la casa y tomar lo que reduzca tokens o mejore la recuperación, por ejemplo una forma estándar de declarar qué sabe el proyecto, dónde vive cada saber y cuándo quedó obsoleto. El riesgo mayor es el solapamiento: adoptar una segunda memoria en paralelo a los cerebros crearía dos verdades que divergen, que es justo el fallo que la casa lleva meses combatiendo. El segundo riesgo es la contaminación por obsolescencia, porque una memoria persistente que nadie poda termina afirmando cosas viejas con voz de autoridad, y el tercero es que sea Python, lo que lo descarta como pieza interna de Chase aunque sirva como referencia de diseño.

### iglm/awesome-harness-engineering, desde ai-boost/awesome-harness-engineering

Qué es: una lista curada sobre ingeniería de arnés para agentes de inteligencia artificial, que cubre herramientas, patrones, evaluaciones, memoria, MCP, permisos, observabilidad y orquestación, con un componente en Python y un sitio asociado. Su licencia en el fork es «Other» sin identificador SPDX, es decir, GitHub detectó un texto de licencia que no pudo clasificar. Destino: cerebro de Muse, con beneficio secundario para ChaseOS, porque el arnés es en buena medida lo que un sistema operativo de agentes debe gobernar. Prioridad: P0 como lista de verificación, no como código.

El concepto cosechable es la taxonomía misma del arnés usada como auditoría de huecos: recorrer sus categorías y preguntar, para cada una, qué tiene la casa, qué le falta y qué decidió no tener. Las categorías de evaluaciones, permisos y observabilidad son las que más probablemente revelen deuda, porque la casa es fuerte en memoria y procedimiento, pero la medición sistemática de si un cambio de skill mejora o empeora el desempeño es más débil. El riesgo dominante es legal y hay que decirlo sin rodeos: al no estar identificada la licencia, no se debe copiar texto, estructura literal ni código de esta lista a ningún repositorio de la casa, ni siquiera al cerebro público; solo se toman las ideas generales, que no son protegibles, y se reescriben con palabras propias. El segundo riesgo es el de toda lista «awesome»: mezcla de calidad desigual, enlaces que caducan y entusiasmo de moda, de modo que cada entrada que interese debe verificarse en su fuente antes de cosecharla.

### iglm/excel-mcp-server, desde haris-musa/excel-mcp-server

Qué es: un servidor MCP en Python que permite a agentes como Claude, Cursor o Codex crear y editar archivos de Excel con gráficos, tablas dinámicas, segmentadores y fórmulas, sin tener Excel instalado. Su licencia en el fork es MIT y su tamaño registrado es de unos 3,5 MB. Destino: Chase, como herramienta, con beneficio directo para el nicho de formatos de campo y viáticos. Prioridad: P0.

El concepto cosechable es la operación determinista sobre hojas de cálculo como herramienta del agente, separada del modelo: el modelo decide qué debe contener la hoja y una pieza de código verificable escribe celdas, fórmulas y formatos, en vez de que el modelo improvise el archivo. Para Lucas esto ataca un dolor concreto y repetido, porque sus entregables de campo y de viáticos viven en Excel y la regla de la casa ya exige re-guardar con LibreOffice y verificar celda por celda; un prototipo cosechado de este patrón debería nacer con esa verificación incorporada como puerta de salida. El riesgo técnico es que las bibliotecas de Python para Excel tienen límites conocidos con tablas dinámicas, segmentadores, macros y ciertos formatos, de modo que la promesa de la descripción debe probarse contra un formato real de la casa antes de creerla. El segundo riesgo es de arquitectura: Chase es liviano y en Go, y meter Python como dependencia interna lo engorda, así que la forma sana de cosecharlo es como herramienta externa opcional o como especificación de operaciones reimplementada, no como núcleo.

### iglm/humanizer, desde blader/humanizer

Qué es: una skill de agente que elimina las señales de escritura generada por inteligencia artificial en un texto. Tiene un componente en Python, su licencia en el fork es MIT y es el repositorio más pequeño de los P0, con unos 501 KB registrados. Destino: cerebro de Muse. Prioridad: P0, por ser una victoria rápida.

El concepto cosechable es la lista de patrones que delatan texto de máquina, convertida en una skill propia de la casa en español: muletillas, paralelismos vacíos, adjetivos inflados, cierres grandilocuentes y demás marcas, con su reescritura natural correspondiente. La casa ya tiene la regla de humanizar todo texto que sale a terceros y el estilo de Lucas está bien definido, así que esta cosecha no inventa una práctica nueva, sino que le da un instrumento verificable a una regla existente, aplicable a README, textos públicos y documentos. El riesgo es de encuadre: la herramienta se presenta como forma de ocultar que un texto fue generado por inteligencia artificial, y la casa debe usarla al contrario, para escribir con claridad y voz propia, nunca para fingir una autoría que no es. El segundo riesgo es que los patrones originales están pensados para el inglés y pueden aplanar la voz de Lucas o borrar precisión técnica si se aplican como borrado automático en vez de como revisión con criterio.

## Los cinco P1

### iglm/awesome-ai-agent-platforms, desde Agenta-AI/awesome-ai-agent-platforms

Qué es: una lista curada de plataformas abiertas de agentes, organizada en compañeros y equipos de trabajo de inteligencia artificial, constructores y marcos de agentes, automatización de flujos, agentes de navegador y agentes de código, incluyendo la licencia de cada plataforma. Su licencia en el fork es CC0-1.0, la más permisiva posible, y su tamaño registrado supera los 5 MB, lo que sugiere material adicional además de la lista. Destino: cerebro de Muse. Prioridad: P1.

El concepto cosechable es el formato de matriz de decisión con la licencia como columna de primera clase, porque la casa ya tiene una puerta de licencia antes de adoptar herramientas y esta lista permite barrer el panorama de plataformas filtrando primero por licencia y tipo, antes de enamorarse de una demostración. Como radar periódico para decidir qué cosechar y qué no construir, vale más que las demás listas de este lote. El riesgo es el sesgo comercial, porque la lista la mantiene una empresa del sector y puede ordenar el panorama a su favor, y el riesgo de caducidad, porque las plataformas de agentes nacen y mueren en meses; por eso se usa como mapa para ir a la fuente, nunca como veredicto.

### iglm/awesome-personal-ai-assistants, desde elyase/awesome-personal-ai-assistants

Qué es: una lista curada de asistentes personales de inteligencia artificial de código abierto que se ejecutan en los dispositivos propios del usuario. Su licencia en el fork es CC0-1.0 y es pequeña, de unos 24 KB registrados. Destino: Chase. Prioridad: P1.

El concepto cosechable es el mapa de la competencia directa de Chase: qué asistentes personales autoalojados existen, en qué dispositivo viven, por qué canal hablan, cómo manejan la memoria y qué prometen en privacidad. Ese mapa sirve para posicionar a Chase con honestidad, es decir, para saber qué ya está resuelto por otros, qué hueco ocupa un agente liviano en Go pensado para quien no tiene plata para APIs caras, y qué funciones los usuarios de este nicho dan por sentadas. El riesgo es que la lista puede estar desactualizada, porque este nicho se mueve rápido y un proyecto listado puede estar muerto, así que cada candidato serio exige verificación en su repositorio antes de citarlo como competencia viva.

### iglm/ECC, desde affaan-m/ECC

Qué es: un sistema de optimización de rendimiento del arnés del agente, con skills, instintos, memoria, seguridad y desarrollo guiado por investigación, pensado para Claude Code, Codex, Opencode, Cursor y otros. Está en JavaScript, su licencia en el fork es MIT y es de los repositorios grandes del lote, con unos 68 MB registrados. Destino: cerebro de Muse. Prioridad: P1, inmediatamente detrás de la lista de arnés en P0.

El concepto cosechable es selectivo y debe serlo: la idea de «instintos» como reglas aprendidas y revisables del agente, la disciplina de investigar antes de desarrollar y el tratamiento de la seguridad como parte del arnés y no como parche, todo contrastado contra las reglas que la casa ya tiene escritas. La casa ya posee skills, memoria, reglas duras y procedimientos propios, así que ECC no se adopta como sistema; se mina en busca de las dos o tres piezas que la casa no tenga. El riesgo principal es la inyección de instrucciones, porque importar skills de terceros es importar texto que el agente obedecerá, y cada skill cosechada debe leerse entera y auditarse antes de entrar, como manda la política de la casa con todo contenido externo. El segundo riesgo es el bulto: 68 MB de sistema ajeno pueden enterrar lo útil bajo lo accesorio y crear dependencia de convenciones que chocan con las de Lucas.

### iglm/local-deep-research, desde LearningCircuit/local-deep-research

Qué es: un sistema de investigación profunda que declara alrededor de 95 % en SimpleQA con un modelo Qwen3.6-27B en una tarjeta 3090, que soporta modelos locales y de nube como llama.cpp, Ollama y Google, con más de diez motores de búsqueda que incluyen arXiv, PubMed y los documentos privados del usuario, y que promete que todo es local y cifrado. Está en Python, su licencia en el fork es MIT y es el repositorio más grande del lote, con unos 88 MB registrados. Destino: cerebro de Muse, al servicio de la investigación científica y de los libros. Prioridad: P1, y es el elegido entre los tres sistemas de investigación del lote.

El concepto cosechable es la combinación de búsqueda en múltiples fuentes especializadas con documentos privados del propio usuario, manteniendo el procesamiento en local, porque eso encaja con la forma de trabajar de Lucas: libros e informes que cruzan literatura científica con su material propio, sin entregar ese material a terceros. También es cosechable la intercambiabilidad de modelo, local o de nube, que la casa ya defiende en Chase. El riesgo primero es la cifra de portada: un 95 % en SimpleQA con hardware que la casa no tiene es una afirmación por verificar, no un dato, y el rendimiento real con los modelos disponibles para Lucas puede ser muy distinto. El segundo riesgo es la seguridad prometida, porque «todo local y cifrado» debe comprobarse en el código antes de confiarle documentos sensibles, y el tercero es el peso, porque 88 MB de Python no entran en Chase y solo tendrían sentido como servicio en el servidor.

### iglm/pip-licenses, desde poetry-in-the-code/pip-licenses

Qué es: una herramienta en Python que vuelca la lista de licencias de los paquetes instalados con pip. Su licencia en el fork es MIT y su tamaño registrado es de unos 1,5 MB. Destino: cerebro de Muse. Prioridad: P1, como instrumento de la puerta de licencia.

El concepto cosechable es el inventario automático de licencias de dependencias antes de adoptar, publicar o distribuir, generando de paso el aviso de atribuciones que las licencias permisivas exigen. La casa ya tiene la regla de verificar licencia de código, pesos y entrenamiento antes de adoptar una herramienta, pero esa verificación hoy es manual; una pieza así la vuelve mecánica para el ecosistema Python y sugiere el equivalente para Go y para npm, que es donde vive buena parte del trabajo de la casa. El riesgo es la falsa tranquilidad: la herramienta solo ve paquetes de pip, depende de metadatos que a veces están incompletos o mal declarados, y no sustituye leer la licencia cuando el inventario marca algo dudoso, restrictivo o ausente.

## Los nueve P2

### iglm/awesome-agentos, desde Egv2/awesome-agentos

Qué es: una lista curada de proyectos abiertos para crear sistemas operativos de agentes, agentes de inteligencia artificial y herramientas para la computación autónoma. Su licencia en el fork es CC0-1.0 y su tamaño registrado es de unos 167 KB. Destino: ChaseOS. Prioridad: P2.

El concepto cosechable es la taxonomía de capas de un sistema operativo agéntico, es decir, qué piezas se espera que tenga: núcleo o bucle del agente, memoria, herramientas, permisos, identidad, interfaz y observabilidad, usada como lista de contraste para la arquitectura de ChaseOS. Queda en P2 y no más arriba porque el lote ya trae dos referencias de arnés más accionables, la lista de harness engineering y ECC, y porque el término «sistema operativo de agentes» todavía es más eslogan que categoría estable, con lo que la lista mezcla proyectos serios con humo. El riesgo es precisamente ese: diseñar ChaseOS persiguiendo la moda del nombre en vez de las necesidades reales de Lucas, y el de la caducidad rápida de los proyectos listados.

### iglm/awesome-local-ai, desde msb-msb/awesome-local-ai

Qué es: una lista curada de recursos para ejecutar inteligencia artificial localmente en hardware de consumo. No tiene licencia detectada en el fork, es decir, GitHub no encontró archivo de licencia, y es muy pequeña, de unos 29 KB registrados. Destino: Chase. Prioridad: P2.

El concepto cosechable es el panorama de runtimes y modelos que corren en hardware modesto, útil como referencia para el respaldo sin conexión de Chase y para responder con datos qué puede correr en el teléfono o en el computador de un usuario sin plata para APIs. Queda en P2 porque es una lista más entre varias y porque el conocimiento útil aquí caduca con cada generación de modelos. El riesgo legal es el central: sin licencia, el contenido está reservado por defecto, así que no se copia la lista ni su estructura literal a ningún repositorio de la casa; solo se toman los nombres de los proyectos, que son hechos, y se va a cada fuente a verificar su licencia propia. El riesgo práctico es creer las afirmaciones de hardware sin probarlas en los equipos reales de Lucas.

### iglm/bottleneck, desde pydata/bottleneck

Qué es: funciones rápidas de arreglos NumPy escritas en C, del ecosistema PyData. Su licencia en el fork es BSD-2-Clause y su tamaño registrado es de unos 13,7 MB. Destino: nicho de datos. Prioridad: P2.

El concepto cosechable no es código para Chase, que es Go, sino capacidad de análisis para el trabajo agronómico en Python: funciones de ventana móvil y operaciones que toleran valores faltantes, del tipo que se necesita para series de clima, sensores o producción con huecos. Se usa como dependencia cuando un análisis lo pida, formando pila con xarray y sparse, y el fork se conserva por si algún día se contribuye al proyecto. El riesgo es bajo en lo legal por la licencia BSD, y el riesgo práctico es el de toda extensión en C: compatibilidad de versiones con NumPy y costo de instalación en entornos nuevos, además del riesgo de mantener un fork de una biblioteca que en realidad solo se consume.

### iglm/iglm.github.io, desde cotes2020/chirpy-starter

Qué es: este es el caso especial del lote, porque aunque nació como fork de la plantilla Chirpy, su descripción en `repos.json` ya es propia y dice que es la página puente de Lucas Mateo Tabares Franco hacia su sitio oficial lucasmateo.cloud, con temas de GitHub Pages, personal y website, y es además uno de los forks adelantados respecto a su origen. Su licencia en el fork es MIT y su tamaño registrado es de unos 222 KB. Destino: nicho de web personal. Prioridad: P2, entendida como conservar y mantener, no como cosechar.

El concepto cosechable, si se le puede llamar así, es el patrón de página puente: un sitio mínimo y estable en el dominio que la gente conoce, que apunta al sitio oficial que la casa controla, de modo que cambiar de alojamiento no rompe los enlaces viejos. El riesgo aquí no es técnico sino de gestión: tratarlo como un fork más de la lista y borrarlo o «limpiarlo» en una poda rompería ese puente, así que la recomendación expresa es excluirlo de cualquier limpieza de forks y mantenerlo como activo en producción. El segundo riesgo es heredar sin revisar decisiones de la plantilla original, como analítica o fuentes externas, que conviene auditar de vez en cuando.

### iglm/gpt-researcher, desde assafelovic/gpt-researcher

Qué es: un agente autónomo en Python que realiza investigación profunda sobre cualquier dato usando cualquier proveedor de modelos de lenguaje, con licencia Apache-2.0 en el fork y unos 22,5 MB registrados. Destino: cerebro de Muse. Prioridad: P2, detrás de local-deep-research.

El concepto cosechable es el pipeline de investigación por subpreguntas: planificar qué hay que averiguar, buscar en paralelo, sintetizar un informe con citas y mantener el proveedor de modelo intercambiable. Ese patrón es el mismo que la casa necesita para libros e informes, y la licencia Apache-2.0 permitiría incluso reutilizar código con atribución. Queda en P2 porque el lote trae tres sistemas de investigación y hay que elegir uno como referencia principal; local-deep-research gana por el énfasis en local, cifrado y documentos privados, mientras que este queda como segunda referencia y fuente de ideas de pipeline. El riesgo compartido por los tres es el costo en tokens de investigar con agentes y la posibilidad de citas inventadas o mal atribuidas, que en la casa se controla verificando cada cita contra la fuente abierta, como manda la skill de investigación científica.

### iglm/sculta, desde wrong-nebula/sculta

Qué es: un motor de modelado tridimensional de 1,2 MB en Rust puro, pensado para agentes de inteligencia artificial como alternativa independiente a Blender sin interfaz gráfica, con modelado B-rep, línea de comandos y servidor MCP. Su licencia en el fork es GPL-3.0 y su tamaño registrado es de unos 29,4 MB, cifra que incluye más que el binario prometido. Destino: nicho de modelado 3D. Prioridad: P2.

El concepto cosechable es el modelado paramétrico gobernado por un agente mediante comandos y MCP, sin interfaz gráfica, aplicado a piezas que Lucas sí necesita dibujar con precisión: camas y estructura de invernadero, piezas de riego, soportes o adaptaciones de maquinaria. La forma limpia de usarlo, dada la GPL-3.0, es ejecutarlo como proceso externo separado al que Chase o Muse le piden operaciones, sin copiar su código dentro de ningún proyecto de la casa con otra licencia; si algún día se distribuyera una obra derivada, habría que cumplir las obligaciones copyleft completas. El riesgo legal es el primero y ya quedó dicho, y el técnico es la madurez: un motor B-rep ligero hecho por un proyecto pequeño puede fallar en geometrías reales, así que cualquier plano que salga de ahí debe validarse antes de construir nada con él. Queda en P2 porque el invernadero y demás proyectos que lo usarían están esperando definiciones de Lucas, no herramientas.

### iglm/sparse, desde pydata/sparse

Qué es: arreglos multidimensionales dispersos para el ecosistema PyData, en Python, con licencia BSD-3-Clause en el fork y unos 2,5 MB registrados. Destino: nicho de datos. Prioridad: P2.

El concepto cosechable es la representación dispersa de datos agronómicos que son naturalmente huecos: parcela por fecha por variable, donde la mayoría de celdas están vacías porque no todo se mide siempre. Guardar y operar solo lo presente ahorra memoria y acelera análisis cuando el volumen crezca, y encaja en la misma pila de datos que xarray y bottleneck. El riesgo es de oportunidad más que legal: es una pieza de nicho estrecho, en Python, que no toca a Chase ni al cerebro, y cosecharla antes de tener un análisis concreto que la pida sería coleccionar bibliotecas. Se conserva el fork y se usa como dependencia el día que un conjunto de datos lo justifique.

### iglm/storm, desde stanford-oval/storm

Qué es: un sistema de curaduría de conocimiento impulsado por modelos de lenguaje, de Stanford OVAL, que investiga un tema y genera un informe completo con citas. Su licencia en el fork es MIT, su tamaño registrado es de unos 8,2 MB y es el repositorio con el empuje más viejo del lote, del 30 de septiembre de 2025. Destino: cerebro de Muse, al servicio de los libros. Prioridad: P2.

El concepto cosechable es su método editorial: en vez de pedirle al modelo un informe de una vez, se generan varias perspectivas sobre el tema, se formulan preguntas como las que haría cada perspectiva, se construye un esquema con lo averiguado y recién entonces se redacta el informe citado. Ese patrón de perspectivas y esquema previo es directamente útil para los libros de Lucas, que combinan técnica con historia natural y contexto, y se puede reimplementar como procedimiento propio sin adoptar el código. El riesgo es triple: el proyecto parece menos activo que los otros dos sistemas de investigación, el método multiplica el costo en tokens si se aplica sin presupuesto, y las citas generadas exigen la misma verificación contra la fuente que la casa ya practica, porque un informe con citas de apariencia académica y referencias falsas sería peor que no tener informe.

### iglm/xarray, desde pydata/xarray

Qué es: arreglos y conjuntos de datos multidimensionales con etiquetas en Python, del ecosistema PyData, con licencia Apache-2.0 en el fork y unos 58,4 MB registrados, en buena parte documentación y pruebas. Destino: nicho de datos. Prioridad: P2, aunque es la pieza de datos con más futuro del lote.

El concepto cosechable es el modelo de datos con dimensiones etiquetadas: en vez de arreglos anónimos, cada eje tiene nombre y coordenadas, como tiempo, latitud, longitud y variable, lo que permite alinear series de clima, sensores y producción sin errores silenciosos de índices y trabajar formatos científicos como NetCDF. Para un agrónomo que cruza clima con fincas y veredas, ese modelo es el correcto a largo plazo, y bottleneck y sparse serían sus complementos de cálculo. El riesgo no es legal, por la Apache-2.0, sino de peso y curva de aprendizaje: es Python científico completo, no entra en Chase, y adoptarlo exige un proyecto de datos concreto que lo amortice, así que la recomendación es tenerlo identificado como la pila de datos de la casa y activarlo cuando aparezca el primer análisis climático o de sensores que lo pida.

## Los tres rechazados

### iglm/gemini-mcp-bridge, desde DaBinBinah/gemini-mcp-bridge

Qué es: según su descripción en chino, es un puente para cuando se agota la cuota de Antigravity, que mediante una herramienta llamada Magpie cambia a la versión web de la aplicación Gemini y usa la cuota de la web para seguir escribiendo código dentro de Antigravity. Está en JavaScript, su licencia en el fork es MIT y su tamaño registrado es de unos 725 KB. Destino: rechazado. Prioridad: rechazado.

Aquí el concepto cosechable limpio es, deliberadamente, ninguno en su forma original, porque el mecanismo consiste en desviar el consumo hacia una cuota web pensada para otro uso, lo que huele a evasión de límites del proveedor y expone la cuenta de Lucas a sanciones, además de depender de sesiones web frágiles y de credenciales que no deben andar circulando entre herramientas. La casa ya tiene su ruta legítima para este problema, que es GemBridge con emparejamiento en la cuenta de cada persona y llaves limitadas y revocables, y también la regla de no rotar cuentas ni claves para esquivar cuotas. Lo único que se rescata como idea general, ya conocida y ya aplicada, es que un agente debe poder cambiar de proveedor cuando uno se agota, pero por las APIs oficiales y con la cuota propia de cada servicio. El riesgo de usarlo tal cual es alto y desproporcionado frente a un beneficio que la casa ya cubre por la vía limpia, así que se recomienda no cosecharlo y considerar el fork como candidato a borrado en una poda futura que Lucas autorice, sin tocarlo en esta pasada.

### iglm/pygments, desde pygments/pygments

Qué es: el resaltador de sintaxis genérico en Python, con licencia BSD-2-Clause en el fork y unos 28,3 MB registrados. Destino: rechazado para cosecha. Prioridad: rechazado.

El concepto cosechable es prácticamente nulo para la casa, porque el resaltado de sintaxis en documentos ya lo resuelve la cadena existente de Pandoc y WeasyPrint que produce los libros, y porque Chase, en Go, no necesita un resaltador en Python. Si alguna herramienta de la casa lo trae como dependencia transitiva, se consume como dependencia y punto, sin fork que mantener. El riesgo de cosecharlo no es legal, dada la BSD, sino de distracción y mantenimiento: otro fork grande de una biblioteca madura que nadie va a modificar. Se recomienda dejarlo como candidato a poda cuando Lucas autorice limpiar forks, verificando antes que ningún proceso de la casa dependa de esta copia en concreto.

### iglm/requests, desde psf/requests

Qué es: la biblioteca HTTP sencilla y elegante de Python, con licencia Apache-2.0 en el fork y unos 13,5 MB registrados; su último empuje registrado coincide con la fecha de creación del fork, el 11 de diciembre de 2026, señal de que es una copia sin trabajo posterior de la casa. Destino: rechazado para cosecha. Prioridad: rechazado.

El concepto cosechable ya está cosechado por el ecosistema: una API HTTP ergonómica y predecible es exactamente lo que la biblioteca estándar de Go y el propio Chase ya ofrecen en su lenguaje, y en Python la biblioteca se instala como dependencia cuando hace falta. No hay patrón nuevo que aprender ni código que adaptar. El riesgo específico de mantener este fork es de seguridad por obsolescencia: una biblioteca HTTP es superficie crítica, y si algún script de la casa llegara a usar la copia del fork en vez de la versión actualizada del paquete oficial, heredaría vulnerabilidades ya corregidas aguas arriba. La recomendación es la misma que con pygments: candidato a poda autorizada, previa verificación de que nada depende de esta copia.

## Lectura de conjunto y orden de trabajo recomendado

Vistos en conjunto, los 22 forks se agrupan en cinco familias. La primera es la de memoria y arnés del agente, con deja-vu, project-brain, awesome-harness-engineering y ECC, y es la familia con más retorno porque ataca el costo en tokens y la continuidad entre sesiones, que son dolores declarados de la casa. La segunda es la de listas «awesome», con cinco entradas si se cuenta la de arnés, cuyo valor es de radar y taxonomía, no de código, y donde la regla debe ser no acumular más listas sin convertirlas en decisiones. La tercera es la de investigación profunda, con local-deep-research, gpt-researcher y STORM, donde la recomendación es elegir una referencia principal, la local, y tomar de las otras solo el método. La cuarta es la pila de datos PyData, con xarray, bottleneck y sparse, coherente como conjunto y en espera de un proyecto de datos que la active. La quinta es la de bibliotecas genéricas y puentes, con requests, pygments y gemini-mcp-bridge, que es la familia rechazada, más dos piezas singulares que no encajan en ninguna familia: excel-mcp-server, que es herramienta inmediata, y sculta, que es nicho futuro, junto a la página puente iglm.github.io, que es un activo en producción disfrazado de fork.

El orden de trabajo que se recomienda, sin tocar la cola ni GitHub en esta pasada, es el siguiente. Primero, una comparación corta entre deja-vu y project-brain contra la memoria actual de la casa, midiendo tokens recuperados por consulta y riesgo de contaminación, para quedarse con un patrón y descartar el otro. Segundo, el prototipo de operaciones de Excel con verificación celda por celda contra un formato real de viáticos o de campo, decidiendo si vive como herramienta externa de Chase. Tercero, la skill de humanización en español construida desde los patrones de humanizer y el estilo de Lucas, probada contra textos públicos ya publicados. Cuarto, la auditoría de huecos del arnés usando las categorías de awesome-harness-engineering reescritas con palabras propias, cruzada con una minería selectiva de ECC. Quinto, ya en P1, el radar de plataformas y asistentes personales para posicionar a Chase, el inventario automático de licencias y la evaluación de local-deep-research en el servidor con documentos no sensibles. Todo lo demás queda como referencia identificada, que es también una forma de cosecha: saber qué existe, dónde está y bajo qué licencia, para no volver a buscarlo desde cero.


---

# Anexo C — Tabla completa de los 98 repositorios únicos

| Repo | ★ | Fork iglm | Lenguaje | Licencia | Estrellas | Push | Destino | Pri | Concepto / motivo |
|---|---|---|---|---|---:|---|---|---|---|
| Yhoanes/antigravity-android | si | iglm/antigravity-android | JavaScript | NOASSERTION | 312 | 2026-12-24 | EXCLUIDO M-408 | - | Analisis profundo en curso M-408; no duplicar |
| affaan-m/ECC | no | iglm/ECC | JavaScript | MIT | 327561 | 2026-12-23 | Cerebro+Chase | P0 | Harness: skills/instintos/memoria/seguridad/research-first; auditar humo estrellas |
| Armorys/MEIS | si | iglm/MEIS | Python | MIT | 12 | 2026-12-16 | Cerebro+Chase | P0 | Memoria local auditable/aprobable/reversible, libreta errores |
| BitterSecurity/Decepticon | si | iglm/Decepticon | Python | Apache-2.0 | 23262 | 2026-12-23 | Chase | P0 | Ya cosechado defensivo invertido Chase 0.54; cero ofensivo |
| BlockRunAI/ClawRouter | si | - | TypeScript | MIT | 6676 | 2026-12-21 | Chase | P0 | Router LLM costo/latencia; sin pagos cripto sin decision |
| cheaper-inference/OmniRoute | si | - | TypeScript | MIT | 95969 | 2026-12-24 | Chase | P0 | Enrutado por cuota/costo/fallback visible en pesos; NO captar tokens gratis ajenos |
| eugeniughelbur/obsidian-second-brain | si | - | Python | MIT | 5772 | 2026-12-23 | Cerebro+Chase | P0 | Memoria Markdown legible/editable en boveda |
| golang/go | si | iglm/go | Go | BSD-3-Clause | 138439 | 2026-12-23 | Chase | P0 | Lenguaje base Chase puro Go; goroutines, binario unico |
| Jonnyhlkw/muse-xkit | si | iglm/muse-xkit | Python | MIT | 659 | 2026-12-18 | Cerebro+Chase | P0 | Lectura X casa regla vigente; solo xkit |
| ldjx7/multi-agent-account-manager | si | iglm/multi-agent-account-manager | Rust | Apache-2.0 | 1895 | 2026-12-23 | Cerebro | P0 | Duohai casa: ya produccion; sync propia sin rotar cuentas |
| lightpanda-io/browser | si | iglm/browser | Zig | AGPL-3.0 | 43805 | 2026-12-24 | Chase | P0 | AGPL proceso externo aislado lectura JS publica (ya M-378) |
| mingzi206-gh/GemBridge | si | iglm/GemBridge | Python | MIT | 824 | 2026-12-23 | Cerebro+Chase | P0 | Casa produccion 0.13.1; emparejamiento seguro |
| Panniantong/Agent-Reach | si | - | Python | MIT | 123260 | 2026-12-22 | Chase+Cerebro | P0 | Escalera lectura web multifuente sin evasion; X solo xkit |
| rohitg00/agentmemory | si | - | TypeScript | Apache-2.0 | 31074 | 2026-12-23 | Cerebro+Chase | P0 | Memoria persistente agentes; propuesta/aprobacion/rollback |
| sweetheart-dev/secondphone | si | iglm/secondphone | Java | MIT | 21 | 2026-12-23 | Chase | P0 | Ya cosechado emparejamiento seguro 0.53/GemBridge |
| toon-format/toon | si | iglm/toon | TypeScript | MIT | 25768 | 2026-12-14 | Chase+Cerebro | P0 | Serializacion compacta prompts; ahorro tokens reversible |
| vshulcz/deja-vu | no | iglm/deja-vu | Go | MIT | 1981 | 2026-12-24 | Cerebro+Chase | P0 | Memoria local Go cero nube, indice sesiones, MCP esquema chico |
| wazero/wazero | si | iglm/wazero | Go | Apache-2.0 | 6523 | 2026-12-07 | Chase | P0 | WASM sandbox plugins Go sin dependencias; pieza estrategica |
| 51bodila/all-uncensored-ai | si | iglm/all-uncensored-ai | Python | MIT | 8550 | 2026-12-21 | Chase+ChaseOS | P1 | Selector modelo local segun equipo; sin promesas falsas |
| Aenvo/MuseLink | si | iglm/MuseLink | Rust | MIT | 918 | 2026-12-23 | Cerebro+Chase | P1 | Despacho agentes locales aprobacion+evidencia Git |
| agentscope-ai/QwenPaw | si | - | Python | Apache-2.0 | 38700 | 2026-12-24 | Chase | P1 | Asistente personal instalable, canales; patrones pasarela |
| ai-boost/awesome-harness-engineering | no | iglm/awesome-harness-engineering | Python | NOASSERTION | 5422 | 2026-12-23 | Cerebro | P1 | NOASSERTION lista harness/evals/memoria/permisos: solo conceptos generales |
| andrew-babo/muse4ai | si | iglm/muse4ai | TypeScript | MIT | 2828 | 2026-12-22 | Cerebro | P1 | Identidad/memoria/skills por empleado IA, briefing MCP |
| aozorae/muse-telegram-bridge | si | iglm/muse-telegram-bridge | JavaScript | MIT | 46 | 2026-12-19 | Cerebro | P1 | Puente Telegram Muse; PR casa espera palabra Lucas |
| assafelovic/gpt-researcher | no | iglm/gpt-researcher | Python | Apache-2.0 | 31309 | 2026-12-19 | Cerebro+Chase | P1 | Investigacion profunda multi-fuente con citas; patron, no framework Python |
| blader/humanizer | no | iglm/humanizer | Python | MIT | 83955 | 2026-12-19 | Cerebro | P1 | Humanizar texto salida; ya regla casa, skill referencia |
| bytedance/deer-flow | si | - | Python | MIT | 86747 | 2026-12-24 | Cerebro+Chase | P1 | Harness horizonte largo, sandbox, subagentes; no portar framework |
| cszach/awesome-muse | si | iglm/awesome-muse | - | CC0-1.0 | 58 | 2026-12-14 | Cerebro | P1 | CC0 guias Muse; radar capacidades casa |
| D4Vinci/Scrapling | si | - | Python | BSD-3-Clause | 110410 | 2026-12-23 | Chase | P1 | Extraccion web adaptativa BSD; escalon lectura con aprobacion |
| DietrichGebert/ponytail | si | - | JavaScript | MIT | 218961 | 2026-12-14 | Cerebro+Chase | P1 | Codigo minimo: la mejor linea es la no escrita; politica anti-sobreingenieria |
| echohive42/AI-reads-books-page-by-page | si | - | Python | MIT | 3561 | 2026-10-30 | Cerebro+Chase | P1 | Extraccion PDF pagina a pagina biblioteca |
| Gaurav-Gosain/tuios | si | - | Go | MIT | 7034 | 2026-12-24 | Chase+ChaseOS | P1 | Bandeja agentes/sesiones que sobreviven reinicio, Go |
| getzep/graphiti | si | iglm/graphiti | Python | Apache-2.0 | 33869 | 2026-12-21 | Cerebro+Chase | P1 | Grafo conocimiento temporal sobre memoria Markdown |
| google-ai-edge/LiteRT | si | - | C++ | Apache-2.0 | 3776 | 2026-12-24 | Chase Android | P1 | Inferencia en dispositivo; modelo local telefono |
| google/skills | si | iglm/skills | Python | Apache-2.0 | 27177 | 2026-12-23 | Cerebro+Chase | P1 | Formato skills; estructura, no contenido Google |
| Graphify-Labs/graphify | si | - | Python | Apache-2.0 | 164425 | 2026-12-23 | Cerebro+Chase | P1 | Grafo de conocimiento consultable sobre codigo/docs/PDF |
| haris-musa/excel-mcp-server | no | iglm/excel-mcp-server | Python | MIT | 4436 | 2026-12-22 | Cerebro+Chase | P1 | Excel via MCP graficos/tablas; patron herramienta aprobada |
| HKUDS/CLI-Anything | si | - | Python | Apache-2.0 | 75624 | 2026-11-20 | Chase+Cerebro | P1 | Software agent-native via CLI; estructura de herramientas |
| HKUDS/nanobot | si | - | Python | MIT | 50957 | 2026-12-24 | Chase | P1 | Agente personal liviano; patrones harness/memoria |
| IceWhaleTech/CasaOS | si | iglm/CasaOS | Go | Apache-2.0 | 37912 | 2026-11-17 | ChaseOS | P1 | Nube personal Go simple; pantalla principal ChaseOS |
| LearningCircuit/local-deep-research | no | iglm/local-deep-research | Python | MIT | 9877 | 2026-12-23 | Cerebro+Chase | P1 | Investigacion local modelos propios; verificar cifras vendedor |
| microsoft/playwright-mcp | si | iglm/playwright-mcp | TypeScript | Apache-2.0 | 41394 | 2026-12-23 | Chase+Cerebro | P1 | Navegador via MCP con aprobacion; complemento Lightpanda |
| NandhaKishorM/laya | si | - | Python | Apache-2.0 | 36497 | 2026-12-22 | Chase | P1 | Decisiones tipadas locales si/no sin gastar modelo grande |
| OoneBreath/project-brain | no | iglm/project-brain | Python | MIT | 14 | 2026-12-24 | Cerebro+Chase | P1 | Memoria navegable persistente agentes codigo |
| poetry-in-the-code/pip-licenses | no | iglm/pip-licenses | Python | MIT | 380 | 2026-12-23 | Cerebro | P1 | Auditoria licencias dependencias; puerta licencia automatizable |
| rustyardorg/rustyard | si | iglm/rustyard | Rust | MIT | 1402 | 2026-12-24 | ChaseOS | P1 | Tienda/registro apps Rust con MCP; patron tienda ChaseOS |
| Sahir619/fable-method | si | - | Python | MIT | 2331 | 2026-10-03 | Cerebro+Chase | P1 | Metodo pensar/actuar/probar con eval; politica interna |
| stanford-oval/storm | no | iglm/storm | Python | MIT | 32088 | 2025-09-30 | Cerebro | P1 | Curacion conocimiento->informe con estructura; libros/investigacion |
| 666ghj/MiroFish | si | iglm/MiroFish | Python | AGPL-3.0 | 88710 | 2026-10-16 | Cerebro | P2 | AGPL: solo idea enjambre/simulacion, proceso aislado |
| Agenta-AI/awesome-ai-agent-platforms | no | iglm/awesome-ai-agent-platforms | Astro | CC0-1.0 | 188 | 2026-11-06 | Referencia | P2 | CC0 lista plataformas agentes; radar |
| AgentPhone-AI/skills | si | - | - | sin licencia | 1101 | 2026-11-13 | Referencia | P2 | Sin licencia; voz/telefonia solo ruta oficial |
| biopython/biopython | si | - | Python | NOASSERTION | 5307 | 2026-12-21 | Nicho ciencia | P2 | Bioinformatica; libros/agro referencia, NOASSERTION verificar |
| browser-use/browser-use | si | iglm/browser-use | Python | MIT | 124229 | 2026-12-21 | Chase | P2 | Patron navegador-agente; RECHAZADA evasion sigilosa anti-bot |
| carolinacherry/claude-first-customer-finder-skill | si | iglm/claude-first-customer-finder-skill | Python | MIT | 148 | 2026-11-18 | Cerebro negocio | P2 | Skill clientes con evidencia; monetizacion |
| coollabsio/coolify | si | iglm/coolify | PHP | Apache-2.0 | 68628 | 2026-12-23 | ChaseOS servidor | P2 | PaaS autoalojado; patron despliegue servidor casa |
| cotes2020/chirpy-starter | no | iglm/iglm.github.io | Shell | MIT | 1118 | 2026-06-20 | Nicho web | P2 | Plantilla Jekyll sitio; iglm.github.io |
| crazyriddler/xbased | si | - | C | NOASSERTION | 608 | 2026-12-23 | Nicho Xbox | P2 | Emulador Xbox; NOASSERTION, solo copias legitimas |
| e2b-dev/awesome-ai-agents | si | iglm/awesome-ai-agents | - | NOASSERTION | 31468 | 2026-12-05 | Referencia | P2 | Lista NOASSERTION: solo lectura/radar |
| Egv2/awesome-agentos | no | iglm/awesome-agentos | - | CC0-1.0 | 121 | 2026-12-10 | ChaseOS referencia | P2 | CC0 lista SO agenticos; radar ChaseOS |
| elyase/awesome-personal-ai-assistants | no | iglm/awesome-personal-ai-assistants | - | CC0-1.0 | 24 | 2026-02-25 | Referencia | P2 | CC0 asistentes personales propios dispositivos |
| enescingoz/awesome-n8n-templates | si | - | - | NOASSERTION | 26947 | 2026-09-12 | Referencia | P2 | Plantillas NOASSERTION solo lectura |
| FareedKhan-dev/kimi-k3-in-c | si | - | C | Apache-2.0 | 13540 | 2026-11-16 | Referencia | P2 | Inferencia CPU extrema; referencia limites modelo local |
| freqtrade/freqtrade | si | - | Python | GPL-3.0 | 58267 | 2026-12-24 | Nicho trading | P2 | GPL solo idea; no Chase |
| Gamer92000/echo-dot-assist | si | - | C | MIT | 3177 | 2026-12-24 | ChaseOS casa | P2 | Satelite voz local; voz espanol sin nube obligatoria |
| godotengine/godot | si | iglm/godot | C++ | MIT | 122666 | 2026-12-22 | Nicho juegos | P2 | Motor juegos; referencia Xbox/educativo, no nucleo |
| google-research/harness2 | si | iglm/harness2 | Python | Apache-2.0 | 33098 | 2026-11-02 | Cerebro | P2 | Harness investigacion; referencia evaluacion |
| google-research/timesfm | si | - | Python | Apache-2.0 | 36628 | 2026-12-17 | Chase herramienta | P2 | Pronostico series tiempo opcional (precios/clima/produccion) |
| GoogleCloudPlatform/generative-ai | si | - | Jupyter Notebook | Apache-2.0 | 18162 | 2026-12-23 | Referencia | P2 | Ejemplos Gemini; lectura |
| HKUDS/Game-Anything | si | iglm/Game-Anything | JavaScript | MIT | 9189 | 2026-12-24 | Nicho juegos | P2 | Aprender jugando; educativo |
| Jenqyang/Awesome-AI-Agents | si | iglm/awesome-ai-agents-jenqyang | JavaScript | sin licencia | 1296 | 2026-12-22 | Referencia | P2 | Lista sin licencia solo radar |
| marian2js/opengoat | si | - | TypeScript | MIT | 435 | 2026-04-12 | Cerebro | P2 | Organizaciones agentes coordinados; referencia |
| msb-msb/awesome-local-ai | no | iglm/awesome-local-ai | - | sin licencia | 349 | 2026-11-30 | ChaseOS referencia | P2 | Sin licencia lista IA local hardware consumo: solo radar |
| navjotdhanawat/openclaw-mission-control | si | - | TypeScript | sin licencia | 34 | 2026-02-21 | Referencia | P2 | Sin licencia tablero misiones solo idea |
| NicholasSpisak/second-brain | si | - | Shell | sin licencia | 812 | 2026-04-07 | Cerebro | P2 | Wiki LLM Markdown; sin licencia solo idea general |
| nikilster/clawflows | si | - | Shell | sin licencia | 1729 | 2026-11-30 | Referencia | P2 | Sin licencia: solo lectura flujos |
| novnc/noVNC | si | - | JavaScript | NOASSERTION | 14313 | 2026-12-16 | ChaseOS | P2 | Pantalla remota web; NOASSERTION verificar licencia archivo |
| psf/requests | no | iglm/requests | Python | Apache-2.0 | 54974 | 2026-12-07 | Referencia | P2 | HTTP simple: patron API ergonomica, Chase Go stdlib |
| pydata/bottleneck | no | iglm/bottleneck | Python | BSD-2-Clause | 1184 | 2026-12-23 | Nicho datos | P2 | BSD funciones NumPy C; libros/datos, no Chase Go |
| pydata/sparse | no | iglm/sparse | Python | BSD-3-Clause | 670 | 2026-12-23 | Nicho datos | P2 | BSD arreglos dispersos; ciencia |
| pydata/xarray | no | iglm/xarray | Python | Apache-2.0 | 4265 | 2026-12-23 | Nicho datos | P2 | Datos etiquetados N-D; agro/clima referencia |
| pygments/pygments | no | iglm/pygments | Python | BSD-2-Clause | 2235 | 2026-12-23 | Nicho | P2 | BSD resaltado sintaxis; libros/web |
| RitOnchain/opentick | si | iglm/opentick | HTML | MIT | 1480 | 2026-12-20 | Nicho | P2 | Binario nativo liviano 8MB RAM: patron ligereza UI |
| RyanCodrai/turbovec | si | iglm/turbovec | Rust | MIT | 17599 | 2026-10-07 | Chase | P2 | Indice vectorial Rust; solo si memoria crece, proceso opcional |
| shannhk/hermes-agent-control-room | si | - | Shell | MIT | 746 | 2026-05-16 | Cerebro | P2 | Sala control agentes VPS; plantilla referencia |
| stefan-jansen/machine-learning-for-trading | si | - | Jupyter Notebook | MIT | 22692 | 2026-12-21 | Nicho | P2 | Libro/codigo trading; no nucleo |
| teng-lin/notebooklm-py | si | - | Python | MIT | 20647 | 2026-12-20 | Rechazado nucleo | P2 | API no oficial: riesgo terminos; no depender |
| THU-MAIC/OpenMAIC | si | iglm/OpenMAIC | TypeScript | MIT | 48975 | 2026-12-24 | Nicho aula | P2 | Aula multiagente; curso futuro, no nucleo |
| trevaun23/ViceNET | si | - | Go | MIT | 66 | 2026-12-23 | Nicho | P2 | NPC con memoria; referencia memoria personajes |
| wrong-nebula/sculta | no | iglm/sculta | Rust | GPL-3.0 | 37002 | 2026-12-24 | ChaseOS nicho | P2 | GPL solo idea motor 3D Rust 1.2MB para agentes |
| XiaomingX/ai-money-maker-handbook | si | - | CSS | Apache-2.0 | 13883 | 2026-12-24 | Nicho negocio | P2 | Contenido monetizacion; ideas negocio, no codigo |
| Zie619/n8n-workflows | si | - | Python | MIT | 57689 | 2026-06-24 | Cerebro | P2 | Plantillas automatizacion de ejemplo; revisar licencia por flujo |
| zk-org/zk | si | iglm/zk | Go | GPL-3.0 | 2953 | 2026-12-22 | Cerebro | P2 | GPL solo idea notas texto plano enlazadas |
| DaBinBinah/gemini-mcp-bridge | no | iglm/gemini-mcp-bridge | JavaScript | MIT | 23 | 2026-12-22 | Rechazado | R | Cambiar a cuota web ajena al agotarse: rotacion/circunvalacion, no cosechar mecanica |
| Dgkncn/g1-acq-plus | si | - | Python | sin licencia | 1637 | 2026-12-06 | Rechazado | R | Circunvalacion ofertas/sin licencia; no cosechar |
| HanaokaYuzu/Gemini-API | si | - | Python | AGPL-3.0 | 3932 | 2026-11-16 | Rechazado | R | AGPL ingenieria inversa API web; no mezclar ni depender |
| homieyangg/muse-auto-approve | si | iglm/muse-auto-approve | JavaScript | MIT | 175 | 2026-12-09 | Rechazado | R | Autoaprobar tarjetas evade salvaguarda; prohibido casa |
| Jonnyhlkw/free-home-line | si | iglm/free-home-line | Python | MIT | 787 | 2026-12-23 | Rechazado | R | Salidas residenciales/relay: no rotar IP ni evadir controles |
| RitOnchain/awesome-uncensored-ai-apis | si | iglm/awesome-uncensored-ai-apis | Python | NOASSERTION | 160 | 2026-12-13 | Rechazado | R | NOASSERTION captacion APIs gratis; no cosechar |
