# Cosechas P0/P1/P2 y pull requests externos — M-414

Fecha: 2026-12-24 (America/Bogota). Encargo de Lucas Mateo Tabares Franco:
cosechar muchísimos repositorios más y mandar muchísimos pull requests más,
ejecutando las cosechas P0 y P1 de la M-409 por tandas, con pull requests
externos solo donde hubiera fricción real verificada, documentando en GitHub
y sin contacto con mingzi206 por su pausa vigente.

## Resultado consolidado

Se ejecutaron seis tandas en paralelo sobre decenas de repositorios con
estrella o fork, verificando licencia en la fuente por API de GitHub antes de
cosechar nada: P0 de Chase, P0 del cerebro Muse, P1 de Chase y ChaseOS, P1
del cerebro, P2 útil de quince repositorios y cacería extra de pull requests
sobre forks recientes. Cada tanda reimplementó los conceptos en prototipos Go
propios sin copiar código ajeno, con `go vet` limpio y `go test -race` en
verde, y dejó su informe con evidencia en la carpeta de trabajo
`~/workspace/m414-cosechas-p0p1/`.

## Pull requests externos abiertos y verificados en esta misión

1. https://github.com/cheaper-inference/OmniRoute/pull/23986 — palabra
   duplicada en el README principal, rama indicada por el proyecto.
2. https://github.com/Armorys/MEIS/pull/2 — memoria reemplazada restaurada
   que volvía activa junto a su reemplazo, con prueba de regresión.
3. https://github.com/rustyardorg/rustyard/pull/531 — manifiesto de kwant
   pedido por su propio autor en el issue 524, sin entrada previa.
4. https://github.com/Aenvo/MuseLink/pull/72 — README completo en español,
   idioma que faltaba entre chino, inglés, japonés y coreano.
5. https://github.com/marian2js/opengoat/pull/21 — errata «herarchical» en
   la primera línea de su README.
6. https://github.com/LearningCircuit/local-deep-research/pull/11621 —
   enlace de LangChain apuntando a la casa antigua del proyecto.

Ningún CLA ni línea DCO se firmó en esta misión. Donde un proyecto exige CLA
de Microsoft, Google o Zep, o firma DCO como wazero, no se abrió pull request
y quedó anotado para decisión de Lucas por pieza. Donde no apareció fricción
real, o ya existía pull request propio o ajeno sobre el mismo cambio, no se
inventó relleno para cumplir cuota, y cada motivo quedó escrito en el informe
de su tanda.

## Límites honestos

Los prototipos son cosecha aplicada y probada en aislamiento, todavía no
integrados en el núcleo de Chase, en ChaseOS ni en la memoria viva de Muse.
Cada pieza entra después con su misión de integración, medición en el equipo
real de Lucas y, cuando toque Chase, versión nueva con instaladores completos
en todas las plataformas. La minería del arnés de ECC y la conexión del
prototipo de memoria a la memoria de la casa quedan como siguientes pasos
conscientes, no como trabajo escondido.

# Tanda P0 Chase — M-414

Fecha: 2026-12-24 (America/Bogota). Alcance: los repositorios P0 de
Chase del informe M-409 (`wazero/wazero`, `toon-format/toon`,
`cheaper-inference/OmniRoute`, `BlockRunAI/ClawRouter` y
`Panniantong/Agent-Reach`), con `golang/go` como base y verificación de
delta de `BitterSecurity/Decepticon` y `sweetheart-dev/secondphone`, ya
cosechados antes. Sin tocar la cola de misiones ni publicar documentos
de la casa: eso lo hace el coordinador.

Método: cada repositorio se verificó por la API de GitHub con el helper
de la casa, leyendo el archivo de licencia real, la actividad reciente,
la última versión publicada, el manifiesto del paquete cuando existe y
los enlaces relativos y anclas del README contra el árbol completo del
repositorio. La fricción buscada fue concreta y segura de corregir:
enlace roto, versión o licencia mal clasificada entre README y
manifiesto, o error técnico visible, buscando duplicados en pull
requests abiertos antes de proponer nada. Donde no hubo fricción real,
no se inventó un pull request de relleno.

## Resultado por repositorio

### wazero/wazero — sin pull request, con motivo doble

Licencia Apache-2.0 verificada en el archivo `LICENSE`; actividad
reciente con último empuje el 2026-12-07 y última versión v1.12.0 del
2026-05-29. La bifurcación `iglm/wazero` existe y está idéntica al
original. Los dos enlaces relativos del README resuelven bien. La
sospecha inicial de fricción, que el README apunta al módulo
`github.com/tetratelabs/wazero` pese a que el repositorio vive en la
organización `wazero`, resultó no ser un error: el `go.mod` declara ese
mismo módulo, es decir, es la ruta vigente y deliberada, y además ya
existe un pull request abierto de otra persona proponiendo cambiarla
(https://github.com/wazero/wazero/pull/2597), así que duplicarlo sería
ruido. A eso se suma que su `CONTRIBUTING.md` exige línea de firma DCO
en cada commit, y en esta tanda no se firma CLA ni DCO en nombre de
Lucas. La cosecha aplicada es el contrato de caja de arena en
`sandbox/`, sin importar wazero todavía, a la espera de la auditoría de
tamaño, arranque y dependencias transitivas que exige M-409.

### toon-format/toon — sin pull request, sin fricción

Licencia MIT verificada en `LICENSE`, con derechos de Johann
Schopplich; último empuje el 2026-12-14 y última versión v4.4.0. La
versión del paquete raíz y de los paquetes `@toon-format/toon` y
`@toon-format/cli` es 4.4.0 con licencia MIT declarada, y la insignia de
especificación del README dice v4.4: todo coincide. Los cuatro enlaces
relativos y las diez anclas internas resuelven bien contra el árbol del
repositorio. La bifurcación `iglm/toon` está idéntica al original. No
había nada real que corregir, así que no se abrió pull request. La
cosecha aplicada es el formato tabular compacto y reversible en
`toon/`, medido en la prueba con 135 bytes frente a 190 del JSON con
claves del mismo ejemplo.

### cheaper-inference/OmniRoute — pull request abierto y verificado

Licencia MIT verificada en `LICENSE`; repositorio muy activo, con
empujes el mismo 2026-12-24 y rama por defecto `release/v3.8.57`, que
coincide con la versión 3.8.57 y la licencia MIT de su `package.json`.
Sus 442 enlaces relativos del README resuelven todos contra el árbol
completo, y las anclas que no salen de encabezados están definidas como
identificadores HTML en el propio documento. La fricción real apareció
en el párrafo principal del README, donde una palabra estaba duplicada
en la frase que describe los extremos compatibles. Se buscó duplicado
antes de actuar: el único pull request abierto con README en el título
trata de una imagen y no de este texto. Como no existía bifurcación de
la casa, se creó `iglm/OmniRoute`, se abrió la rama
`fix/readme-duplicate-endpoint` desde la punta de `release/v3.8.57`
(que es la rama destino que el propio proyecto indica para los pull
requests), se aplicó la corrección de una sola palabra por la API en el
commit `0b6f39ebf97a76fe84110d5da7ca0821c4de503e` y se abrió el pull
request humanizado
https://github.com/cheaper-inference/OmniRoute/pull/23986, verificado
después por API: abierto, fusionable, un archivo cambiado, una línea
añadida y una retirada. De OmniRoute se cosecha solo el concepto de
enrutado por cuota y costo con fallback, aplicado en `router/`; la
captación de tokens gratuitos de terceros queda rechazada, como mandó
M-409.

### BlockRunAI/ClawRouter — sin pull request, sin fricción

Licencia MIT verificada en `LICENSE`; último empuje el 2026-12-21 y
última versión v0.12.356, que coincide con la versión y la licencia MIT
de su `package.json`. El requisito de Node que declara el manifiesto
coincide con lo que el README anuncia para ejecutar y para desarrollar.
Sus 17 enlaces relativos y sus 5 anclas resuelven bien. No apareció
fricción real que corregir, así que no se creó bifurcación ni pull
request de relleno. Se cosecha el mismo concepto de enrutado local por
costo y capacidad que en `router/`, y quedan fuera, sin decisión
expresa de Lucas, los pagos con criptomonedas que son el centro de ese
proyecto.

### Panniantong/Agent-Reach — sin pull request, sin fricción

Licencia MIT verificada en `LICENSE`; último empuje el 2026-12-22 y
última versión v1.6.3, que coincide con la versión, la licencia MIT y
el Python mínimo declarado en su `pyproject.toml` y con la insignia del
README. Sus 10 enlaces relativos y su ancla interna resuelven bien, y
la versión en inglés de su README declara la misma licencia y el mismo
Python mínimo. La única versión vieja que aparece en su documentación
de instalación es un ejemplo deliberado de ruta de actualización desde
una versión anterior, no un dato desactualizado. Sin fricción real, no
hubo bifurcación ni pull request. Se cosecha la idea de dar ojos de
lectura al agente, convertida en la escalera legítima de `lectura/`:
sin evasión de bloqueos, sin rotación de salidas y con X solo por xkit,
como mandan las reglas de la casa.

### golang/go — base, solo delta

Licencia BSD-3-Clause verificada en `LICENSE`. Es la base ya decidida
de Chase, así que no hay cosecha nueva ni pull request: la contribución
aguas arriba de Go va por su propio proceso de revisión y firma, que no
se firma en esta tanda. La bifurcación `iglm/go` quedó tres commits por
detrás de la rama principal del original al momento de la verificación,
un delta normal de un proyecto que se mueve a diario y que no bloquea
nada de la casa.

### BitterSecurity/Decepticon — delta verificado, ya cosechado

Licencia Apache-2.0 verificada; última versión v2.2.2 y actividad hasta
el 2026-12-23, incluidos arreglos de seguridad de ese mismo día. La
comparación por API entre `iglm/Decepticon` y el original dio idéntica,
es decir, la bifurcación de la casa ya trae esos arreglos. Su cosecha
defensiva invertida ya entró en Chase según M-409 y no apareció nada
nuevo que cosechar en esta tanda, así que no hubo pull request ni
capacidad ofensiva de ninguna clase.

### sweetheart-dev/secondphone — delta verificado, ya cosechado

Licencia MIT verificada; última versión v0.4.13 del 2026-12-23. La
comparación por API mostró el original un commit por delante de
`iglm/secondphone`, y ese commit es solo de documentación sobre su
servicio de relevo, sin cambio de código que afecte el patrón de
emparejamiento seguro ya cosechado en Chase y GemBridge. Queda anotado
para que el coordinador sincronice la bifurcación cuando le convenga;
en esta tanda no se tocó ni se abrió pull request.

## Cosecha aplicada y evidencia de pruebas

Los prototipos viven en esta misma carpeta, en Go puro con solo la
biblioteca estándar: `router/` con el enrutado por costo en pesos y
fallback entre proveedores autorizados, `lectura/` con la escalera de
lectura sin evasión y X solo por xkit, `toon/` con el formato tabular
compacto reversible y `sandbox/` con el contrato de caja de arena sin
dependencia nueva. Como el entorno no traía Go en la ruta, se descargó
Go 1.25.5 oficial a una carpeta local de caché y se verificó con
formato, `go vet ./...` y `go test -race -count=1 ./...`: los cuatro
paquetes pasaron en verde con detector de carreras, 13 pruebas en
total, el 2026-12-24.

## Límites honestos

Nada de esto está integrado todavía en el núcleo de Chase: son
prototipos verificados de los conceptos, y cada uno necesita su misión
de integración con medición en el equipo real. El contrato de caja de
arena no ejecuta WebAssembly hasta que wazero pase su auditoría; el
router no llama proveedores reales; la escalera de lectura no toca la
red en las pruebas; y el formato tabular cubre tablas de texto, no toda
la especificación TOON. El único cambio externo de la tanda es el pull
request de OmniRoute citado arriba, que espera revisión de sus
mantenedores y puede ser aceptado, pedido con cambios o cerrado sin que
eso afecte la cosecha de la casa.
# Tanda P0 cerebro Muse — M-414 (2026-12-24)

Esta tanda ejecuta la parte del cerebro de la cosecha P0 que el informe
M-409 (`~/workspace/m409-cosecha-estrellas-forks/INFORME-M409.md`) recomendó
hacer primero: «Memoria cerebral y de Chase: propuesta/aprobación/rollback,
libreta de errores, índice local de sesiones tipo deja-vu y Markdown
exportable». Se trabajaron los ocho repositorios asignados, se verificó la
licencia de cada uno en la fuente mediante la API de GitHub con el ayudante
de la casa (`~/workspace/custom-connectors/custom.github/bin/github-api.py`),
se buscó fricción real y reproducible antes de proponer cualquier PR, y la
cosecha quedó aplicada como prototipo en Go con solo biblioteca estándar en
este mismo directorio. `mingzi206/GemBridge` quedó excluido de contacto y de
PR por orden expresa, y no se tocó ni la cola de misiones ni la
documentación de la casa.

## Verificación en la fuente (2026-12-24, API de GitHub)

| Repositorio | Licencia verificada | Lenguaje | Estrellas | Último push | CLA |
|---|---|---|---|---|---|
| `Armorys/MEIS` | MIT | Python | 12 | 2026-12-16 | No |
| `rohitg00/agentmemory` | Apache-2.0 | TypeScript | 31075 | 2026-12-23 | No; exige firma DCO (`Signed-off-by`) en cada commit |
| `eugeniughelbur/obsidian-second-brain` | MIT | Python | 5772 | 2026-12-23 | No |
| `vshulcz/deja-vu` | MIT | Go | 1981 | 2026-12-24 | No; su `CONTRIBUTING.md` dice literalmente «No CLA» |
| `OoneBreath/project-brain` | MIT | Python | 14 | 2026-12-24 | No |
| `affaan-m/ECC` | MIT | JavaScript | 327571 | 2026-12-23 | No |
| `Jonnyhlkw/muse-xkit` | MIT | Python | 659 | 2026-12-18 | No (sin `CONTRIBUTING.md`) |
| `ldjx7/multi-agent-account-manager` | Apache-2.0 | Rust | 1902 | 2026-12-23 | No (sin `CONTRIBUTING.md`) |

La licencia se leyó del archivo `LICENSE` de cada repositorio y del campo
de licencia de la API, no solo del informe M-409, y coincidió con lo que el
informe declaraba en los ocho casos. Ningún repositorio exige CLA, así que
ningún PR de esta tanda quedó frenado por esa puerta. El único requisito
formal encontrado es la firma DCO de `rohitg00/agentmemory`, que es una
línea `Signed-off-by` en el commit y no un acuerdo de cesión.

## Qué se cosechó de cada uno y dónde quedó aplicado

El prototipo vive en `memoria.go` (paquete `cerebro`), con línea de comandos
en `cmd/cerebro/main.go` y pruebas en `memoria_test.go`. Todo el código es
nuevo, escrito para esta tanda; de los repositorios se tomaron las ideas,
con el crédito que sigue.

De **`Armorys/MEIS`** se tomó el modelo completo de memoria auditable: una
propuesta nunca se aprueba sola, la decisión registra quién decidió y por
qué, lo aprobado se puede revertir sin borrar su historia y la libreta de
errores es una pieza de primera clase con gatillo verificable. En el
prototipo eso son `Proponer`, `Decidir`, `Revertir` y `RegistrarError`, con
rechazo de duplicados por hash y de textos que parecen credenciales.

De **`rohitg00/agentmemory`** se tomó la exigencia de medir la memoria en
vez de declararla: `ProbarRecuerdo` corre un conjunto fijo de preguntas cuya
respuesta debe estar en lo aprobado, para que una poda o una reorganización
que rompa algo se detecte en una prueba y no cuando Lucas pregunte. Lo
pendiente no cuenta como recuerdo, porque todavía no es memoria.

De **`eugeniughelbur/obsidian-second-brain`** se tomó que la memoria
canónica sea Markdown legible y editable por una persona. El prototipo
genera `memoria.md` solo con lo aprobado (con fuente, quién aprobó y fecha)
y `errores.md` con la libreta, mientras el registro completo vive en
`estado.json`. Si el JSON se perdiera, el Markdown seguiría contando la
verdad aprobada.

De **`vshulcz/deja-vu`** se tomó el índice local de sesiones pasadas como
pieza derivada y reconstruible: `IndexarSesion` y `BuscarSesiones` recuperan
contexto por solape de palabras sin nube, y `BorrarIndiceSesiones` demuestra
en una prueba que borrar el índice entero no toca ni las propuestas ni la
libreta. La búsqueda es deliberadamente sencilla (palabras, no vectores),
porque el informe M-409 dejó el índice vectorial en espera hasta que la
búsqueda por texto deje de alcanzar.

De **`OoneBreath/project-brain`** se tomó la memoria de proyecto navegable y
exportable en Markdown, junto a su cuidado de redactar secretos antes de
compartir: aquí ese cuidado entró como rechazo en la puerta, para que una
credencial pegada por accidente ni siquiera llegue a propuesta.

De **`affaan-m/ECC`** no se cosechó código ni estructura en esta tanda: es
un arnés enorme (327571 estrellas, 47780 forks, 242 asuntos abiertos) y el
informe M-409 pidió auditar el humo de estrellas antes de creer sus cifras
y minar solo su estructura de evaluación y seguridad. Esa minería es
trabajo de la tanda de arnés, no de la de memoria, y meterla aquí habría
dispersado la tarea dominante. Queda anotado como siguiente paso consciente,
no como olvido.

De **`Jonnyhlkw/muse-xkit`** no hizo falta cosechar nada nuevo: ya es
infraestructura de la casa con regla vigente (todo enlace de X se lee solo
con xkit) y fork propio `iglm/muse-xkit`. Se clonó y su suite completa pasó
(141 pruebas, `unittest`), así que tampoco apareció fricción que justificara
un PR. Su único asunto abierto (#9) es una retroalimentación de aceptación
sobre velocidad de búsqueda apoyada en un solo Nitter, que no es un arreglo
mínimo ni está en nuestras manos sin cambiar la arquitectura del buscador.

De **`ldjx7/multi-agent-account-manager`** tampoco se cosechó nada nuevo:
es Duohai, ya producción de la casa con sincronización propia, y su uso
legítimo es ordenar el equipo, nunca rotar cuentas para multiplicar cuota,
como el informe M-409 dejó escrito en los rechazos consolidados. Ya existe
un PR nuestro abierto y sin fusionar, el #98 («fix(muse): avoid false
approval-card fallback from broad activity codes»), verificado hoy en estado
abierto; abrir otro encima sería duplicar y hacer ruido.

## Fricción real encontrada y PR abierto

Antes de proponer nada se clonaron los cuatro repositorios pequeños
(MEIS, project-brain, muse-xkit y obsidian-second-brain) y se corrieron sus
pruebas o se leyó su código de memoria buscando un fallo reproducible, no
una mejora de gusto.

En **MEIS** apareció un fallo real de cadena de reemplazo, reproducido con
un guion mínimo contra el código de `main` (`a15d137`): se agrega la memoria
A, se agrega B con `supersedes=A` (A queda `superseded` y B `active`), se
manda A a la papelera y se restaura, y A vuelve como `active` mientras B
sigue `active`, de modo que la búsqueda devuelve la versión vieja y la nueva
del mismo dato a la vez. La causa es que `restore()` siempre ponía
`status='active'` sin mirar `superseded_by`. La búsqueda de duplicados en
los asuntos y PR del repositorio no encontró nada sobre restaurar memorias
reemplazadas, y el único PR previo era el nuestro #1, ya fusionado el
2026-12-16, sobre no instalar encima de una skill fijada.

El arreglo mínimo quedó en el **PR #2 de Armorys/MEIS**:
<https://github.com/Armorys/MEIS/pull/2>, «fix(memory): restoring a
superseded memory keeps it superseded», desde la rama
`fix/restore-superseded-memory` del fork `iglm/MEIS`, que estaba en el mismo
commit que el original. El diff verificado por API toca solo dos archivos:
`src/meis/memory.py` (+11/−5) y `tests/test_memory.py` (+11), con una prueba
de regresión junto a `test_trash_restore_purge`. El texto del PR está
humanizado, explica la reproducción en tres pasos, ofrece la alternativa más
grande (prohibir mandar a la papelera una memoria reemplazada) por si el
autor la prefiere, y declara con honestidad el límite de la verificación
local: el entorno de esta máquina no tiene pytest, así que las pruebas de
memoria se corrieron con un arnés mínimo propio (16 de 17 pasaron; la que no
corrió usa la fixture `tmp_path` de pytest, que el arnés no provee, y no es
un fallo del código) y la reproducción antes/después quedó confirmada por
guion directo. La suite completa queda en manos del CI del proyecto.

## Por qué no hubo PR en los demás

En **`OoneBreath/project-brain`** la suite completa pasó (`tests/run-all.sh`,
todas las comprobaciones en verde), no tiene asuntos abiertos y nuestro PR
#24 de redacción de secretos en `brain-export` ya fue fusionado el
2026-12-21. Sin fricción reproducible, un PR nuevo sería ruido sobre un
proyecto pequeño y sano.

En **`eugeniughelbur/obsidian-second-brain`** los asuntos abiertos son
peticiones de funciones (fuentes de búsqueda opcionales, disparadores en
otros idiomas, dueños de plataforma) y el flujo de PR es activo y atendido
por su autor. No apareció un fallo mínimo verificable en el tiempo de esta
tanda, y las peticiones abiertas no son arreglos que podamos cerrar sin
decisiones de producto del autor.

En **`vshulcz/deja-vu`** el ritmo es altísimo (PR en el rango #6890, con
varias correcciones de terceros fusionadas el mismo día) y su
`CONTRIBUTING.md` exige cobertura por paquete y `golangci-lint`. Sin un
fallo concreto reproducido por nosotros, entrar ahí con un cambio de gusto
sería exactamente el ruido que la casa evita. La cosecha de su idea ya quedó
aplicada en el índice de sesiones del prototipo.

En **`rohitg00/agentmemory`** y **`affaan-m/ECC`** la escala manda: cientos
de asuntos abiertos y decenas de PR en vuelo en cada uno. Cualquier PR
nuestro sin una fricción vivida en uso real sería indistinguible del ruido
que ya reciben, y la cosecha valiosa de ambos (medir la memoria y auditar
el arnés) ya quedó aplicada o anotada sin necesitar tocar su código.

En **`Jonnyhlkw/muse-xkit`** y **`ldjx7/multi-agent-account-manager`** el
motivo ya quedó explicado arriba: el primero pasó su suite completa y ya es
infraestructura de la casa, y el segundo ya tiene nuestro PR #98 abierto
esperando revisión.

## Evidencia de la cosecha aplicada

El prototipo se verificó en esta máquina con el Go de la casa
(`~/.gotc/go/bin/go`, go1.23.4), dirigiendo la caché y el temporal de
compilación a carpetas propias porque el `/tmp` de la máquina es un tmpfs de
512 MB que se llenó durante la primera compilación:

```bash
cd ~/workspace/m414-cosechas-p0p1/p0-cerebro
GOTMPDIR=$PWD/.gotmp GOCACHE=$PWD/.gocache ~/.gotc/go/bin/go vet ./...
GOTMPDIR=$PWD/.gotmp GOCACHE=$PWD/.gocache ~/.gotc/go/bin/go test -race -count=1 -v .
```

Resultado: `go vet` limpio y las 7 pruebas en verde con detector de
carreras (`TestPropuestaNuncaSeApruebaSola`,
`TestRevertirSacaDeMemoriaSinBorrarHistoria`,
`TestDuplicadosYSecretosRechazados`, `TestLibretaDeErroresExigeGatillo`,
`TestIndiceSesionesDerivadoYBuscable`,
`TestPruebaDeRecuerdoSoloCuentaLoAprobado` y
`TestConcurrenciaPropuestas` con 20 propuestas simultáneas). La demostración
por línea de comandos también se corrió de punta a punta: proponer dejó la
propuesta pendiente, aprobarla la escribió en `memoria.md` con fuente, autor
de la aprobación y fecha, y las carpetas de caché y de demostración se
borraron después, dejando solo el código, las pruebas, este informe y el
README.

## Límites honestos y siguiente paso

Esto es un prototipo de cosecha, no la memoria de la casa: no se conectó a
`~/memory`, a los cerebros de GitHub ni a Chase, y no debe hacerlo sin una
misión propia que decida dónde vive, quién aprueba en la práctica y cómo se
migra lo ya curado. La búsqueda de sesiones es por palabras y la red de
secretos es sencilla a propósito. El siguiente paso natural, cuando Lucas lo
ordene, es la minería de evaluación y seguridad de ECC para el arnés y
decidir si este prototipo se convierte en procedimiento de la casa o en
módulo de Chase, donde la misma memoria con aprobación ya fue prototipada
según el informe M-409.
# Tanda P1 Chase/ChaseOS — M-414

Esta tanda revisó diez repositorios externos con la API oficial de GitHub a
través del conector `custom.github` de la casa, verificó la licencia y la
fricción real de contribución de cada uno, cosechó las ideas que sirven para
Chase y ChaseOS en cuatro prototipos originales en Go usando solo la
biblioteca estándar, y abrió un único pull request mínimo donde era seguro
hacerlo sin CLA y sin duplicar trabajo de nadie. Todo el código de los
prototipos es original de esta tanda: se cosecharon ideas y reglas, no se
copió código de ninguno de los diez repositorios. No se tocó la cola de
misiones ni la documentación de la casa, tal como ordenó el encargo.

## Licencias verificadas por la API

La licencia de cada repositorio se leyó del campo `license.spdx_id` que
devuelve la API de GitHub, no de memoria ni de la descripción del proyecto.
Las estrellas y los asuntos abiertos son la foto del momento de la consulta,
el 24 de diciembre de 2026 en la madrugada hora de Bogotá.

| Repositorio | Licencia (SPDX) | Lenguaje | Estrellas | Asuntos abiertos | CLA |
|---|---|---|---:|---:|---|
| D4Vinci/Scrapling | BSD-3-Clause | Python | 110412 | 18 | No |
| microsoft/playwright-mcp | Apache-2.0 | TypeScript | 41395 | 1 | **Sí, Microsoft** |
| NandhaKishorM/laya | Apache-2.0 | Python | 36497 | 116 | No |
| google-ai-edge/LiteRT | Apache-2.0 | C++ | 3777 | 3041 | **Sí, Google** |
| HKUDS/nanobot | MIT | Python | 50958 | 654 | No |
| agentscope-ai/QwenPaw | Apache-2.0 | Python | 38700 | 1326 | No |
| Gaurav-Gosain/tuios | MIT | Go | 7034 | 31 | No |
| haris-musa/excel-mcp-server | MIT | Python | 4436 | 17 | No |
| IceWhaleTech/CasaOS | Apache-2.0 | Go | 37912 | 856 | No |
| rustyardorg/rustyard | MIT | Rust | 1405 | 28 | No |

El CLA se verificó leyendo el `CONTRIBUTING.md` de cada repositorio por la
API. Solo dos exigen acuerdo de licencia de contribuidor de verdad:
microsoft/playwright-mcp pide el CLA de Microsoft con bot automático, y
google-ai-edge/LiteRT pide el CLA individual o corporativo de Google antes
de aceptar cambios en el repositorio principal. En los demás, las apariciones
de las letras «cla» eran falsos positivos de palabras como *clarity*,
*declared* o *claims*, y nanobot, tuios y CasaOS ni siquiera tienen
`CONTRIBUTING.md` en la raíz ni en `.github`. La conclusión práctica es que
en esos dos repositorios con CLA no se abre pull request sin la firma de
Lucas, porque firmar un CLA es un acto jurídico suyo y no una decisión que
pueda tomar el agente.

## Fricción real y pull requests duplicados

Antes de proponer cualquier pull request se buscaron los duplicados reales
con la búsqueda de la API, y la fricción encontrada fue alta y concreta, no
teórica. En haris-musa/excel-mcp-server, los cuatro issues abiertos recientes
(375, 378, 380 y 381) ya tienen pull request abierto que los atiende (376,
379 y 383 respectivamente), de modo que cualquier arreglo nuevo sobre esos
temas habría duplicado trabajo en curso; además, la casa ya tiene historia
buena allí, porque los pull requests 318 y 319 de la cuenta `iglm` fueron
fusionados el 12 de diciembre de 2026. En D4Vinci/Scrapling, el issue 622
sobre dos funciones sin uso ya tiene el pull request 625 abierto con
exactamente ese cambio, y el propio autor del issue cuenta que el
repositorio solo aceptaba pull requests de colaboradores, así que abrir otro
habría sido duplicado y además bloqueado. En IceWhaleTech/CasaOS ya hay un
pull request abierto de corrección de erratas (2603), y en los repositorios
grandes con cientos de asuntos abiertos, como nanobot, QwenPaw y LiteRT, un
pull request mínimo sin issue que lo respalde se perdería entre la cola o
duplicaría algo no visible a primera vista.

El único hueco limpio y seguro fue rustyardorg/rustyard: el issue 524 es una
sugerencia de aplicación hecha por el propio autor de kwant, con manifiesto
sugerido incluido, sin ningún pull request asociado y sin entrada previa en
el registro, lo cual se comprobó con búsqueda de código (cero resultados) y
con la lectura directa de `registry/apps/kwant.toml` (404, no existe). El
repositorio no exige CLA, su `CONTRIBUTING.md` invita expresamente a añadir
aplicaciones con un manifiesto mínimo de cuatro líneas, y kwant cumple los
criterios que su CI rechaza o acepta: Rust es su lenguaje principal con cerca
del 51 % del código según la API de lenguajes, tiene licencia AGPL-3.0
reconocida por GitHub y publica archivos de release para Linux, macOS y
Windows. Por eso el pull request mínimo de esta tanda es ese y solo ese.

## Pull request abierto

El pull request abierto es el número 531 de rustyardorg/rustyard,
https://github.com/rustyardorg/rustyard/pull/531, titulado «Add kwant», con
un solo archivo nuevo, `registry/apps/kwant.toml`, de cuatro líneas: nombre,
repositorio, alternativas y categoría `server`, tal como lo sugirió el autor
en el issue 524, al que el pull request cierra. Quedó fusionable y en estado
`blocked`, que en ese proyecto significa esperando las comprobaciones
automáticas de aplicación nueva, incluida la revisión de malware que su
`CONTRIBUTING.md` describe como puerta obligatoria antes de fusionar. Esas
comprobaciones pueden pedir estrechar los archivos de release con un patrón
de activo, porque kwant publica varios archivos para Linux; si el CI lo
pide, el ajuste es de una línea en el mismo manifiesto y queda anotado aquí
como seguimiento posible, no como trabajo escondido.

Hay una torpeza que debe quedar registrada con honestidad: el primer intento
fue el pull request 530, creado desde la rama principal del fork de la casa,
pero ese fork está divergido del repositorio principal (un commit propio por
delante y diecinueve por detrás, y la sincronización automática respondió
409 Conflict), así que la diferencia metía archivos ajenos y el pull request
quedó sucio. Al recrear la rama desde el commit actual de arriba, GitHub
cerró el 530 automáticamente y no permitió reabrirlo, por lo que se abrió el
531 ya limpio y se explicó el reemplazo en el propio texto del pull request.
El 530 cerrado no es un duplicado vivo: antes de abrir el 531 se verificó que
no quedaba ningún pull request abierto sobre kwant.

## Cosecha por repositorio

De D4Vinci/Scrapling (BSD-3-Clause) se cosecha la idea del selector que se
reubica solo cuando la página cambia: para Chase eso se traduce en que
ninguna selección, ni de elementos ni de modelo, debe depender de una sola
señal frágil, y en que la decisión debe poder explicarse. De
microsoft/playwright-mcp (Apache-2.0, con CLA) se cosecha el contrato de
herramientas MCP con foto del estado accesible en vez de capturas: para
ChaseOS significa que cada pantalla debe poder describirse como datos
versionados, que es justo lo que hace el prototipo de pantalla. De
NandhaKishorM/laya (Apache-2.0) se cosechan las decisiones tipadas de
elección, puntaje y sí o no con enrutador que escoge el punto de control por
solicitud, que es el corazón del prototipo selector de modelo. De
google-ai-edge/LiteRT (Apache-2.0, con CLA) se cosecha la inferencia local
en el borde como restricción de primera clase: el selector trata «solo
local» como filtro duro y prefiere levemente el modelo del equipo por
privacidad y costo cero de red.

De HKUDS/nanobot (MIT) y de agentscope-ai/QwenPaw (Apache-2.0) se cosecha el
agente personal ligero con proveedor intercambiable y canales extensibles:
Chase no debe casarse con un solo proveedor de modelo ni con un solo canal,
y el selector devuelve también la cadena de respaldo por si el proveedor
principal falla. De Gaurav-Gosain/tuios (MIT, en Go como Chase) se cosecha la
bandeja única para todos los agentes y el saber qué está haciendo cada uno,
que es el prototipo de bandeja con equipo, estados y lease para que un
agente que muere no se quede con el trabajo. De haris-musa/excel-mcp-server
(MIT) se cosecha la disciplina de contribución que ya le funcionó a la casa:
cambios pequeños y enfocados, prueba por cada arreglo y registro en el
changelog; es la misma disciplina con la que están escritos estos
prototipos. De IceWhaleTech/CasaOS (Apache-2.0, en Go) se cosecha la
pantalla principal sencilla de nube personal con aplicaciones como baldosas,
que es el contrato de pantalla con rejilla validada. De rustyardorg/rustyard
(MIT) se cosecha el registro abierto donde cada aplicación es un manifiesto
mínimo de datos, nunca código, y donde el CI rechaza campos desconocidos,
repositorios sin licencia, duplicados y más de un archivo instalable por
plataforma; esas tres reglas son literalmente la validación del prototipo de
tienda.

## Prototipos construidos

Los cuatro prototipos viven en esta misma carpeta, en un solo módulo de Go
sin dependencias externas, con 981 líneas entre código y pruebas.

El paquete `selectormodelo` implementa el selector de modelo: recibe el
catálogo de modelos locales y remotos y la solicitud del turno, filtra por
modalidad, contexto, idioma, presupuesto, latencia y restricción de solo
local, puntúa con calidad medida por la casa menos penalizaciones de costo y
latencia, desempata de forma determinista por identificador y devuelve la
decisión con motivos en español y la cadena de alternativas de respaldo. Si
ningún modelo cumple, el error explica modelo por modelo por qué quedó
fuera, para que Lucas nunca reciba un «no se pudo» sin causa.

El paquete `bandeja` implementa el equipo y la bandeja de agentes: registro
de agentes con capacidades y estado, publicación con clave de idempotencia
para que publicar dos veces lo mismo nunca cree dos trabajos —la lección
directa de la fricción de duplicados verificada en esta tanda—, reclamo por
prioridad y capacidad con lease que devuelve el mensaje si el agente muere, y
fotos ordenadas del equipo y de los pendientes para pintarlas en la pantalla
principal. Todo es seguro para uso concurrente.

El paquete `tienda` implementa el manifiesto de tienda: lectura estricta de
JSON que rechaza campos desconocidos, de modo que un campo de script de
instalación no puede colarse; validación con puerta de licencia SPDX,
categorías conocidas, suma SHA-256 hexadecimal de 64 caracteres y detección
de duplicados por nombre o repositorio sin importar capitalización; y
selección de activo único por plataforma, donde dos candidatos son error
explícito y no una adivinanza. La prueba del paquete usa el manifiesto real
de kwant como caso válido, conectando el prototipo con el pull request.

El paquete `pantalla` implementa el contrato de pantalla principal: datos
versionados con rejilla y baldosas tipadas (agentes, bandeja, modelo, tienda
y sistema), validación completa que reporta de una vez versión incorrecta,
tipos desconocidos, baldosas fuera de la rejilla, identificadores repetidos
y solapamientos, lectura estricta que nunca dibuja una pantalla corrupta, y
un render en texto determinista que sirve para terminal, para pruebas de
foto y para que Lucas lea el estado sin abrir la interfaz. La pantalla por
defecto pone equipo y bandeja arriba y modelo y tienda abajo, uniendo los
otros tres prototipos en una sola vista.

## Verificación

La verificación se hizo con el toolchain de Go 1.23.4 de la casa y quedó así,
con salida real y no prometida: `gofmt -l .` sin archivos señalados después
de formatear, `go vet ./...` sin observaciones, y `go test -race -count=1
./...` con los cuatro paquetes en verde, 16 pruebas ejecutadas en total,
incluidas pruebas de concurrencia con 32 y 64 goroutines en el selector y en
la bandeja para que el detector de carreras tuviera trabajo real que vigilar.
Las licencias, el CLA, los duplicados y el estado del pull request se
verificaron releyendo la API después de cada escritura: el pull request 531
quedó abierto, fusionable, con un commit, un archivo y cuatro líneas
añadidas, y cero líneas borradas.

Lo que esta tanda no hizo, dicho en claro: no firmó ningún CLA ni abrió pull
request en Microsoft ni en Google, no tocó la cola de misiones ni los
documentos de la casa, no integró los prototipos en Chase ni en ChaseOS
porque eso es trabajo de producto que merece su propia misión con pruebas en
el equipo de Lucas, y no esperó el resultado del CI de Rustyard, que puede
pedir el ajuste de patrón de activo ya anotado arriba.
# Tanda P1 cerebro — misión M-414 (2026-12-24)

Esta tanda revisó dieciséis repositorios externos con la API de GitHub de la
casa (`custom.github`, ayudante `github-api.py`), sin tocar la cola de
misiones ni los documentos normativos de la casa, y sin incluir el
repositorio excluido por la orden. Para cada repositorio se verificaron la
licencia SPDX que declara la API, la actividad reciente, los archivos de
contribución, la mención de CLA o DCO en su guía de contribución y una
muestra de hasta cien pull requests abiertos para medir la fricción y el
riesgo de duplicar trabajo ajeno. La evidencia cruda quedó guardada en
`evidencia-api.json`, en esta misma carpeta, para que cualquier cifra de
este documento se pueda re-verificar contra la fuente.

## Tabla de la tanda

| Repositorio | Licencia API | Estrellas | PR abiertos (muestra) | Fricción de contribución | Veredicto de cosecha |
|---|---|---|---|---|---|
| Graphify-Labs/graphify | Apache-2.0 (con porciones MIT previas, según su NOTICE) | 164431 | 100 o más | Alta: cola saturada y guía exigente de invariantes y procedencia | Cosechar el patrón, no el código: grafo determinista con cada arista explicada y procedencia obligatoria |
| getzep/graphiti | Apache-2.0 | 33870 | 100 o más | Alta y con CLA firmado (`Zep-CLA.md` en la raíz) | Cosechar el patrón temporal: hechos con ventana de validez que se cierran sin borrarse; no aportar sin decidir el CLA |
| google/skills | Apache-2.0 | 27179 | 1 | Cerrada: su CONTRIBUTING dice expresamente que no aceptan pull requests externos | Cosechar el contrato de skill: descripción y disparadores claros; no intentar PR |
| HKUDS/CLI-Anything | Apache-2.0 | 75627 | 100 o más | Alta: monorepo enorme con registro de CLIs y cola saturada | Cosechar la idea de harness CLI por herramienta; un aporte ahí exige harness completo, no es mínimo |
| bytedance/deer-flow | MIT | 86747 | 100 o más | Alta: extensiones solo tras propuesta en issue aprobada | Cosechar patrones de harness de agentes largos; no aportar sin propuesta previa |
| DietrichGebert/ponytail | MIT | 218969 | 100 o más | Alta: cola saturada de correcciones de plugins | Cosechar la filosofía del código que no se escribe como regla de revisión; ya vive en la casa como criterio |
| Sahir619/fable-method | MIT | 2331 | 2 | Media: una sola regla dura, ninguna afirmación sin evidencia y toda regla nueva exige primero una prueba que falle | Cosechar esa disciplina tal cual para el contrato de skills de la casa |
| andrew-babo/muse4ai | MIT | 2829 | 1 | Baja: guía amable, traducciones bienvenidas, sin CLA mencionado | Candidato a PR de localización al español, pero es una locale completa de aplicación de escritorio, no un aporte mínimo |
| Aenvo/MuseLink | MIT | 920 | 0 | Muy baja: cero PR abiertos, sin CONTRIBUTING y sin CLA; documentación en chino, inglés, japonés y coreano, sin español | Mejor candidato a PR mínimo seguro: `README.es.md` traducido del inglés, un solo archivo, sin duplicados |
| cszach/awesome-muse | CC0-1.0 | 58 | 15 | Media: lista curada, no recolectada; quince PR de altas compitiendo | Cosechar como radar de herramientas Muse; proponer Chase sería autopromoción en lista curada, no es el PR mínimo |
| assafelovic/gpt-researcher | Apache-2.0 | 31310 | 100 o más | Alta: cola saturada de correcciones de retrievers | Cosechar patrones de investigación con fuentes; la casa ya tiene su skill de investigación científica |
| LearningCircuit/local-deep-research | MIT | 9877 | 100 o más | Alta: cola saturada y mucha maquinaria de seguridad en CI | Cosechar la idea de investigación local cifrada con motores académicos; no aportar por ahora |
| stanford-oval/storm | MIT | 32088 | 59 | Media-alta: último push 2025-09-30, contribuciones acotadas a modelos y retrievers según su guía de 2024 | Cosechar el patrón de perspectivas múltiples antes de redactar; repo dormido, PR con baja probabilidad de fusión |
| blader/humanizer | MIT | 83959 | 12 | Media: doce PR abiertos y varios son escáneres que compiten entre sí | Cosechar las reglas de detección de muletillas y adaptarlas al español en la casa, como hace el prototipo |
| poetry-in-the-code/pip-licenses | MIT | 380 | 10 | Media: refactorización grande en curso (ronda 1 de su núcleo 6.0) | Cosechar el patrón de auditoría de licencias por paquete; aportar ahora chocaría con la refactorización |
| ai-boost/awesome-harness-engineering | NOASSERTION en la API; el archivo LICENSE leído a mano es CC0 1.0 | 5423 | 100 o más | Alta: cola saturada de altas a la lista | Cosechar como radar de harness; lección de método: NOASSERTION no es rechazo, es orden de leer el LICENSE en la fuente |

## Lectura de conjunto

En licencias, la tanda salió limpia: quince de dieciséis repositorios son
adoptables sin condición según la API, con cinco Apache-2.0, nueve MIT y un
CC0-1.0, y el único bloqueo fue un NOASSERTION que al leer el archivo
LICENSE directamente resultó ser también CC0 1.0, de modo que en realidad
los dieciséis son permisivos o de dominio público. La única fricción legal
real no está en usar el código sino en contribuir de vuelta: Graphiti exige
CLA firmado, Google declara que no acepta contribuciones externas y varios
proyectos grandes tienen la cola de pull requests tan saturada que un
aporte pequeño se perdería entre cien o más propuestas abiertas. Por eso la
cosecha correcta de esta tanda es de patrones y no de dependencias: el
grafo temporal con procedencia de Graphiti y Graphify, la disciplina de
evidencia de fable-method, el contrato de skill de google/skills, las
reglas del humanizador adaptadas al español y la auditoría de licencias de
pip-licenses, todo eso reimplementado en pequeño y en Go dentro de esta
carpeta, sin arrastrar ninguna dependencia externa.

## Prototipo construido

El prototipo vive en esta carpeta como módulo Go sin dependencias externas
y con cuatro piezas que corresponden a las cosechas anteriores. La primera
pieza, en `grafo.go`, es un grafo temporal seguro para uso concurrente
donde cada hecho lleva sujeto, predicado, objeto, ventana de validez,
procedencia obligatoria y confianza, y donde un hecho nuevo cierra la
vigencia del anterior sin borrar la historia, de modo que se puede
preguntar qué regía en una fecha pasada. La segunda pieza, en
`licencias.go`, clasifica identificadores SPDX en permisiva, copyleft,
copyleft débil, dominio público o desconocida, con las obligaciones de cada
clase y una auditoría de tanda que lista bloqueos; su prueba usa los SPDX
reales de estos dieciséis repositorios y confirma quince adoptables y un
solo bloqueo por NOASSERTION. La tercera pieza, en `humanizador.go`, es un
escáner determinista de muletillas de texto generado en español e inglés
que señala sin reescribir, acompañado de una comprobación de que ninguna
cifra cambia en una reescritura. La cuarta pieza, en `skill.go`, valida el
contrato mínimo de una skill de la casa exigiendo nombre, descripción útil,
disparadores, entradas, salidas, evidencia declarada y licencia adoptable.
Las pruebas de `cerebro_test.go` cubren las cuatro piezas, incluido el uso
concurrente del grafo, y se corren con `go vet ./...` y
`go test -race -count=1 ./...` usando el Go de la casa en
`~/workspace/tools/go/bin/go`.

## Pull request mínimo seguro, sin CLA

El candidato recomendado es Aenvo/MuseLink, porque reúne todas las
condiciones de seguridad a la vez: licencia MIT, cero pull requests
abiertos en el momento de la revisión, ningún archivo de contribución que
exija CLA o DCO, y documentación ya traducida a cuatro idiomas donde el
español es el hueco evidente. La búsqueda de duplicados en su cola
(`repo:Aenvo/MuseLink is:pr is:open spanish`) devolvió cero resultados, y
lo mismo ocurrió con las búsquedas equivalentes en muse4ai, humanizer y
fable-method, así que tampoco habría duplicado en los candidatos de
respaldo. El aporte mínimo propuesto es un solo archivo nuevo,
`README.es.md`, traducido desde `README.en.md` conservando comandos,
enlaces y nombres propios carácter por carácter, más, si el mantenedor lo
acepta en la misma revisión, una línea de enlace al español en la cabecera
de idiomas de los otros README. No se abrió ningún pull request en esta
tanda: queda propuesto y listo para ejecutarse cuando Lucas dé la palabra,
porque publicar hacia terceros es uno de los frenos que se deciden por
pieza. Los respaldos, en orden, serían la locale en español de
andrew-babo/muse4ai si se quiere un aporte mayor, y las reglas de
muletillas en español para blader/humanizer solo cuando su cola de
escáneres competidores se despeje.
# Tanda extra P2 útiles — M-414

Esta tanda salió del inventario de 98 repositorios de
`~/workspace/m409-cosecha-estrellas-forks/inventario-98.json`, del que se
tomaron únicamente los marcados como P2. Quedaron fuera, como se pidió, los
rechazados, los de mingzi206, antigravity, cua, AetherHub y todos los P0/P1
que ya entraron en tandas anteriores. También quedaron fuera de la selección
final los P2 con licencia copyleft o sin licencia clara (MiroFish AGPL,
zk y freqtrade GPL, las listas sin licencia o NOASSERTION), porque la orden
fue cosechar solo licencias permisivas. Un caso merece mención aparte:
`novnc/noVNC` parecía útil para la pantalla remota de ChaseOS, pero al leer
su `LICENSE.txt` por la API resultó que el núcleo es MPL-2.0, no una
licencia permisiva pura, así que se cambió por Godot (MIT) y noVNC queda
solo como componente externo sin modificar si algún día se necesita, con
esa condición escrita.

Las licencias de los quince elegidos se verificaron una por una contra la
API de GitHub con el helper de la casa
(`~/workspace/custom-connectors/custom.github/bin/github-api.py`), junto con
la rama por defecto, la fecha del último push, el número de issues abiertos,
los archivos de contribución en la raíz y si ya existían PR propios de
`iglm`. Todo eso quedó guardado en `evidencia-api.json`, en esta misma
carpeta, para que cualquier afirmación de esta tabla se pueda re-verificar
sin volver a gastar llamadas.

## Los quince, en orden de utilidad para la casa

| # | Repo | Licencia verificada | Destino | Qué se cosecha en concreto | Fricción real para PR |
|---|------|--------------------|---------|----------------------------|-----------------------|
| 1 | shannhk/hermes-agent-control-room | MIT | Cerebro + Chase | La sala de control como plano lateral: registro de agentes, mapa del sistema, runbooks y bus de tareas inbox/working/outbox. Es la idea que se prototipó en Go en esta carpeta. | Sin CONTRIBUTING; 1 PR abierto ajeno («Add platform registry pattern»). No se abrió PR: no se encontró fricción real que corregir sin inventarla. |
| 2 | marian2js/opengoat | MIT | Cerebro + Chase | Organizaciones de agentes coordinados con roles, managers y tareas con dueño. Alimenta el mismo prototipo: reclamo con dueño único y cierre con evidencia. | CONTRIBUTING solo pide changesets/CalVer, sin CLA. Se encontró una errata real en el README y se abrió el PR mínimo descrito abajo, tras buscar duplicados (0 resultados). |
| 3 | coollabsio/coolify | Apache-2.0 | ChaseOS servidor | El patrón de PaaS autoalojado: catálogo de servicios de un clic, despliegue con health-check y respaldo, pensado para el servidor de la casa. Se cosecha el patrón, no el código PHP. | CONTRIBUTING presente, 33 issues abiertos, proyecto grande: un PR sin issue previo tiene alta probabilidad de duplicar trabajo en curso. No se intentó. |
| 4 | Gamer92000/echo-dot-assist | MIT | ChaseOS casa | Satélite de voz local: palabra de activación en el dispositivo y daemon pequeño hablando Wyoming/ESPHome, sin nube obligatoria. Patrón para voz en español en la casa. | Sin CONTRIBUTING, 131 issues abiertos y hardware muy específico (Echo Dot): sin el aparato en la mano no hay fricción verificable que corregir. |
| 5 | browser-use/browser-use | MIT | Chase | Solo el patrón navegador-agente: percepción de la página y acciones tipadas con aprobación. Queda expresamente rechazada su parte de evasión sigilosa anti-bot; en la casa eso no se cosecha ni se usa. | 620 issues abiertos, ritmo altísimo: duplicado casi seguro sin coordinación previa. No se intentó. |
| 6 | google-research/timesfm | Apache-2.0 | Chase herramienta | Pronóstico de series de tiempo como herramienta opcional y separada (precios, clima, producción), nunca como núcleo de Chase. Antes de usarlo toca verificar licencia y tamaño de los pesos del modelo, que es otra cosa que la licencia del código. | Proyecto de Google con 248 issues abiertos; no se intentó PR por fricción alta y posible CLA no verificado. |
| 7 | RyanCodrai/turbovec | MIT | Chase | Índice vectorial rápido para la memoria si algún día crece lo bastante para necesitarlo. Hoy sería sobreingeniería: se anota como proceso opcional en Rust y solo tras medir que la búsqueda actual se quedó corta. | CONTRIBUTING presente, 26 issues abiertos, último push 2026-10-07. Sin fricción real encontrada. |
| 8 | carolinacherry/claude-first-customer-finder-skill | MIT | Cerebro negocio | Skill de primeros clientes con evidencia: cada prospecto atado a una señal pública verificable, puntaje 0–100 y borradores que nunca se envían solos. Es el patrón de monetización con evidencia que la casa ya exige. | Sin CONTRIBUTING, 0 issues abiertos, 3 PR cerrados del propio proyecto. README revisado sin fricción real que corregir. |
| 9 | google-research/harness2 | Apache-2.0 | Cerebro | Referencia de harness y evaluación de investigación: cómo medir si un agente investigador mejora o solo suena mejor. Se cosecha el criterio de evaluación, no el framework. | 248 issues abiertos, proyecto de Google; no se intentó PR. |
| 10 | RitOnchain/opentick | MIT | Chase + ChaseOS | La disciplina de ligereza: un binario nativo único, interfaz de 130 KB y unos 8 MB de RAM. Es el listón de «liviano de verdad» contra el que medir a Chase y a la pantalla de ChaseOS. | 8 issues abiertos, sin CONTRIBUTING. Sin fricción verificable sin compilar su toolchain propio (Rattle). |
| 11 | THU-MAIC/OpenMAIC | MIT | Nicho aula | Aula multiagente interactiva para cursos futuros: roles de profesor y estudiantes agentes en una sola experiencia. Útil cuando haya curso; no es núcleo. | CONTRIBUTING presente, 66 issues abiertos, push del mismo día: proyecto en movimiento rápido, duplicado probable. |
| 12 | Zie619/n8n-workflows | MIT | Cerebro | Plantillas de automatización como ejemplos de flujos (correo, Telegram, hojas de cálculo). Se leen como recetas; cada flujo se revisa antes de adaptarlo y jamás se importan credenciales ni se ejecutan a ciegas. | 57 issues abiertos, último push 2026-06-24. Es una colección, no un producto: un PR de plantilla nueva sería ruido, no una corrección. |
| 13 | pydata/xarray | Apache-2.0 | Nicho datos agro/clima | Arreglos etiquetados N-D para datos de clima y producción con dimensiones nombradas (tiempo, vereda, variable), que es como piensa un agrónomo y no como piensa una matriz pelada. | Ya existen 3 PR abiertos propios de `iglm` (#12068, #12069, #12070) y uno cerrado (#12037): abrir otro ahora sería duplicar la tanda que ya trabaja ahí. No se abrió ninguno nuevo. |
| 14 | psf/requests | Apache-2.0 | Chase (patrón) | La ergonomía HTTP: una llamada simple y legible por defecto, con lo complejo disponible sin estorbar. En Chase eso se traduce a un envoltorio fino sobre la stdlib de Go con timeouts y reintentos con presupuesto, sin dependencias nuevas. | 267 issues abiertos y proyecto maduro y conservador: sin una fricción concreta y reproducida, un PR sería ruido. |
| 15 | godotengine/godot | MIT | ChaseOS nicho juegos/educativo | Motor de juegos multiplataforma como referencia para lo educativo y para la Xbox, con exportación a varias plataformas desde un mismo proyecto. Referencia de largo plazo, no pieza del núcleo. | 19.300 issues abiertos: cualquier PR sin issue asignado se pierde o duplica. No se intentó. |

## El prototipo Go: la sala de control con reclamos y evidencia

De los quince conceptos, el más valioso para la casa hoy no es el más
grande sino el que ataca un dolor diario: varios agentes trabajando a la
vez sin pisarse, y cierres que se anuncian sin prueba. Por eso el prototipo
de esta carpeta (`controlroom.go`, sin dependencias, solo stdlib) destila
la sala de control de hermes-agent-control-room y la organización con
dueños de opengoat en una pieza pequeña y comprobable. No copia código de
ninguno de los dos proyectos; implementa la idea con diseño propio.

La pieza funciona así, en palabras simples: los agentes se registran en la
sala, las misiones se ponen en el tablero, y un agente reclama una misión
bajo un arrendamiento con fecha de vencimiento. Mientras ese arrendamiento
esté vivo, ningún otro agente puede reclamar la misma misión, que es
exactamente la regla anti-solapamiento de la casa convertida en mecanismo.
El dueño mantiene vivo su reclamo con latidos; si se queda callado y el
arrendamiento vence, la misión vuelve a estar libre para que otro la tome,
porque un agente caído no puede bloquear la cola para siempre. Y el cierre
tiene dos candados: solo puede cerrar el dueño con el arrendamiento vivo, y
solo si adjunta evidencia, porque en esta casa «listo» sin prueba no es
listo. El reloj es inyectable, así que las pruebas de vencimiento son
deterministas y no dependen de dormir segundos reales.

La verificación se corrió en esta misma carpeta y quedó así: `gofmt -l .`
sin salida (formato limpio), `go vet ./...` sin hallazgos, y
`go test -race -count=1 -v ./...` con las cinco pruebas en verde. Entre
ellas está la garantía central probada bajo concurrencia real: cincuenta
agentes reclamando la misma misión al mismo tiempo producen exactamente un
ganador, nunca dos, y el detector de carreras de Go no reportó ninguna
condición de carrera. Las demás pruebas cubren el bloqueo mientras el
arrendamiento vive, la liberación tras el vencimiento, el latido que
extiende, el cierre rechazado sin evidencia o por quien no es dueño, y los
errores de agente o misión desconocidos.

## El PR mínimo, y por qué solo uno

La orden fue abrir un PR mínimo y humanizado solo si era seguro y sin CLA.
De los quince, el único donde se encontró una fricción real, pequeña y
verificable fue `marian2js/opengoat`: su README abre diciendo que permite
construir organizaciones «herarchical» de agentes, cuando la palabra en
inglés es «hierarchical». Antes de tocar nada se buscó en la API si ya
existía un PR o issue sobre esa errata (búsquedas por «hierarchical»,
«herarchical» y «typo type:pr», todas con cero resultados) y se leyó su
`CONTRIBUTING.md`, que solo habla de changesets y versionado CalVer, sin
ningún CLA. Con eso claro se creó el fork `iglm/opengoat`, la rama
`fix-readme-hierarchical-typo`, un solo commit que cambia esa única palabra
y el PR https://github.com/marian2js/opengoat/pull/21, abierto y verificado
después por la API con 1 archivo cambiado, 1 línea añadida y 1 retirada. El
texto del PR está escrito como lo escribiría una persona que estaba leyendo
el README para entender el proyecto, explica que es solo documentación y
ofrece añadir un changeset si los mantenedores lo prefieren para todo PR.
El detalle quedó en `pr.json`.

En los demás repositorios no se abrió PR por razones concretas, no por
pereza: en xarray ya hay tres PR propios abiertos de otra tanda y uno más
sería duplicado; en los proyectos grandes (coolify, browser-use, godot,
requests, los de Google) la probabilidad de duplicar trabajo en curso sin
coordinación previa es alta; y en los pequeños restantes (hermes-agent-
control-room, first-customer-finder, turbovec, opentick) se revisó el
material accesible y no apareció una fricción real que corregir sin
inventarla, y un PR inventado para cumplir cuota es exactamente el ruido
que la casa no quiere firmar.

## Archivos de esta tanda

- `TANDA.md` — este informe.
- `controlroom.go` — el prototipo Go de la sala de control.
- `controlroom_test.go` — las cinco pruebas, incluida la de concurrencia.
- `go.mod` — módulo `p2utiles`, Go 1.22, sin dependencias.
- `evidencia-api.json` — licencia, rama, push, issues, archivos de
  contribución y PR propios de los quince, verificados por la API.
- `pr.json` — el PR abierto, su rama, la corrección y la verificación de
  duplicados y de ausencia de CLA.
# M-414 — Caza PR extra (tanda pr-extra)

Fecha de la revisión: 2026-12-24 (America/Bogota). Todo se hizo por la API de GitHub con el helper de la casa `custom.github` (`github-api.py`), empezando por el listado pedido: `GET /users/iglm/repos?per_page=100&sort=created&direction=desc`. De ahí se tomaron los forks recientes, se resolvió el repositorio padre de cada uno y se cruzaron contra los 76 pull requests que la cuenta `iglm` ya tiene en GitHub (`GET /search/issues?q=author:iglm type:pr`), para no repetir trabajo de las tandas anteriores ni de cosechas previas.

## Exclusiones aplicadas

Quedaron fuera desde el arranque, tal como se pidió: todo lo de `mingzi206` (GemBridge), `trycua/cua` porque ya tiene el PR #10300 abierto, y `antigravity-android` por su licencia restrictiva. También quedaron fuera los forks con licencia AGPL (`browser`, `MiroFish`), los que GitHub clasifica como `NOASSERTION` sin licencia clara (`AetherHub`, `awesome-uncensored-ai-apis`, `awesome-harness-engineering`, `awesome-ai-agents`) y los repositorios donde Lucas ya tiene pull requests abiertos o cerrados de tandas anteriores, entre ellos `golang/go`, `ldjx7/multi-agent-account-manager`, las listas awesome donde ya se propuso Chase, `pydata/bottleneck`, `pydata/sparse`, `pydata/xarray`, `pygments/pygments`, `poetry-in-the-code/pip-licenses`, `blader/humanizer`, `haris-musa/excel-mcp-server`, `Jonnyhlkw/muse-xkit`, `OoneBreath/project-brain`, `vshulcz/deja-vu`, `Armorys/MEIS` y `DaBinBinah/gemini-mcp-bridge`. No se encontró en el workspace un archivo con la lista literal de rechazados de M-409, así que esa exclusión se aplicó con los nombres dados en la orden y con el cruce de pull requests existentes, sin inventar una lista.

## Método de revisión

En cada repositorio padre se leyó el README por la API y se verificó, con datos de la propia API y no a ojo: que los enlaces relativos apunten a archivos que existen en el árbol del repositorio (`git/trees?recursive=1`), que las anclas internas correspondan a encabezados o a identificadores `<a id=...>` reales, que la versión mencionada en el README coincida con el último release publicado, que la licencia mencionada coincida con la que GitHub detecta en el repositorio, que no hubiera errores ortográficos evidentes ni palabras duplicadas, que las rutas de archivos mencionadas en comandos existan, y que los enlaces a otros repositorios de GitHub resuelvan. En este último punto hubo que distinguir dos casos que se parecen pero no son lo mismo: un enlace que devuelve 404 está roto de verdad, mientras que un enlace que devuelve una redirección apunta al nombre antiguo de un repositorio renombrado y hoy solo funciona porque GitHub lo redirige. También se leyó el `CONTRIBUTING.md` de cada candidato buscando pedidos de CLA o de firma DCO, porque la orden fue no firmar ningún CLA y reportar si alguno lo pedía.

## Los 20 repositorios activos y permisivos revisados

| Fork de Lucas | Padre | Licencia | Último push del padre | Resultado |
|---|---|---|---|---|
| Decepticon | BitterSecurity/Decepticon | Apache-2.0 | 2026-12-23 | Sin fricción: el `v3.0.0` del README es una meta futura enlazada a su issue #1254, no la versión actual (release v2.2.2). |
| free-home-line | Jonnyhlkw/free-home-line | MIT | 2026-12-23 | Sin fricción: el `./setup.sh` de la guía rápida sí existe en la raíz. |
| secondphone | sweetheart-dev/secondphone | MIT | 2026-12-23 | Sin fricción: el README y su versión coreana fijan `v0.4.13`, que es exactamente el último release. |
| toon | toon-format/toon | MIT | 2026-12-14 | Sin fricción: las anclas con doble guion (`#installation--quick-start`) son correctas, así genera GitHub los encabezados con «&». |
| rustyard | rustyardorg/rustyard | MIT | 2026-12-24 | Sin fricción verificable en enlaces, versión ni licencia. |
| skills | google/skills | Apache-2.0 | 2026-12-23 | Enlaces a nombres antiguos (`flutter/skills`, `gemini-cli-extensions/google-cloud-storage`) que hoy redirigen; no se propuso PR porque es un repositorio de Google y el arreglo es cosmético frente a su proceso de contribución. |
| harness2 | google-research/harness2 | Apache-2.0 | 2026-11-02 | Pide firmar el CLA de Google en su CONTRIBUTING; excluido por la regla de no firmar CLA. Además lleva desde noviembre sin push. |
| opentick | RitOnchain/opentick | MIT | 2026-12-20 | Sin fricción: `anthropics/rattle`, al que enlaza como su lenguaje, existe y responde 200. |
| claude-first-customer-finder-skill | carolinacherry/claude-first-customer-finder-skill | MIT | 2026-11-18 | Sin fricción: la estructura de carpetas que describe el README coincide archivo por archivo con el árbol real. |
| CasaOS | IceWhaleTech/CasaOS | Apache-2.0 | 2026-11-17 | Sin fricción real: las anclas «raras» son de la tabla de all-contributors y funcionan; el enlace a `all-contributors/all-contributors` redirige a su nombre actual. |
| coolify | coollabsio/coolify | Apache-2.0 | 2026-12-23 | Sin fricción verificable. |
| wazero | wazero/wazero | Apache-2.0 | 2026-12-07 | Tiene dos enlaces a nombres antiguos que redirigen (`tetratelabs/wazero`, `actions/virtual-environments`), pero su CONTRIBUTING exige línea de firma DCO en cada commit; no se firmó nada y por eso no se envió PR. |
| graphiti | getzep/graphiti | Apache-2.0 | 2026-12-21 | Su CONTRIBUTING pide firmar el CLA cuando el bot lo solicite; excluido por la regla de no firmar CLA. |
| playwright-mcp | microsoft/playwright-mcp | Apache-2.0 | 2026-12-23 | Pide el CLA de Microsoft con bot automático; excluido por la regla de no firmar CLA. |
| muse4ai | andrew-babo/muse4ai | MIT | 2026-12-22 | Sin fricción: la versión `2.1.1-beta.4` del README existe como release (marcado prerelease, como debe ser). |
| browser-use | browser-use/browser-use | MIT | 2026-12-21 | Sin fricción que valga un PR: el único hallazgo fue «judgement», que es ortografía británica válida. |
| local-deep-research | LearningCircuit/local-deep-research | MIT | 2026-12-23 | **Fricción real y corregida**: ver la sección del pull request. |
| gpt-researcher | assafelovic/gpt-researcher | Apache-2.0 | 2026-12-19 | Sin fricción verificable; el ancla `#top` es la que el propio GitHub resuelve al inicio de la página. |
| ECC | affaan-m/ECC | MIT | 2026-12-23 | Sin fricción: los comandos fijan `ecc-universal@2.2.3` y ese es exactamente el release vigente; el README incluso explica por qué fija la versión. |
| turbovec | RyanCodrai/turbovec | MIT | 2026-10-07 | Sin fricción, pero lleva desde octubre sin push, así que es el menos activo de la tanda. |

Como la cosecha principal salió limpia en casi todo, se revisaron además diez forks más para no cerrar la tanda con las manos vacías: `THU-MAIC/OpenMAIC` (MIT, push 2026-12-24), `HKUDS/Game-Anything` (MIT, push 2026-12-24), `homieyangg/muse-auto-approve` (MIT), `Egv2/awesome-agentos` y `Agenta-AI/awesome-ai-agent-platforms` y `elyase/awesome-personal-ai-assistants` (CC0, pero ya tienen PR de Chase abiertos), `psf/requests` (Apache-2.0), `godotengine/godot` (MIT), `Aenvo/MuseLink` (MIT, push 2026-12-23) y `vshulcz/deja-vu` (ya con PR previos). En OpenMAIC el escáner marcó una imagen `assets/generation-pipeline.gif` inexistente, pero al leer la línea resultó estar dentro de un comentario HTML, o sea que no se muestra ni se rompe nada; sus anclas de Lemonade y FunASR tienen su `<a id=...>` correspondiente. En Game-Anything el supuesto error «licence» es ortografía británica usada de forma consistente en todo el README. En MuseLink la mención a `v0.7.0` describe de qué versión son las capturas de pantalla, no la versión actual, así que tampoco es un error. En muse-auto-approve el `./scripts/pack.sh` de la sección de empaquetado sí existe.

## Pull request enviado

La única fricción real, verificable y segura de corregir sin firmar nada fue en **LearningCircuit/local-deep-research**: en la sección «Infrastructure & Frameworks» del README, el enlace de LangChain apuntaba a `https://github.com/hwchase17/langchain`, la casa antigua del proyecto. La API confirma que ese repositorio ya no vive ahí —responde con redirección— y que la casa actual es `langchain-ai/langchain`, que responde 200. El enlace solo funcionaba gracias a la redirección de GitHub, que es exactamente el tipo de cosa que se rompe en silencio el día que alguien reutiliza el nombre antiguo.

Antes de enviar se buscó duplicado en el propio repositorio (`repo:LearningCircuit/local-deep-research langchain link`): salieron 46 resultados sobre la integración con LangChain en el código, pero ninguno sobre este enlace del README, así que no hay issue ni PR previo que lo cubra. El CONTRIBUTING del proyecto no pide CLA ni firma DCO.

El cambio es mínimo y humanizado, una sola línea: se creó la rama `docs/langchain-canonical-link` en el fork `iglm/local-deep-research` desde el `main` actual del padre (`79f0960e9cc2a35a3f9558248303f194fe3ac1ca`), se hizo el commit `31f781f80181f45ad8c0c1f83145d82b20ee3711` cambiando únicamente esa URL, y se abrió el pull request:

**https://github.com/LearningCircuit/local-deep-research/pull/11621** — «docs(readme): point the LangChain link at its current home», verificado por la API después de crearlo: estado abierto, 1 archivo cambiado, 1 línea añadida y 1 eliminada, sin pedidos de CLA hasta el momento de cerrar este informe.

## Lo que no se hizo y por qué

No se firmó ningún CLA ni ninguna línea DCO. Tres repositorios de la tanda los piden y quedaron reportados arriba con ese motivo: `google-research/harness2` y `microsoft/playwright-mcp` y `getzep/graphiti` piden CLA, y `wazero/wazero` pide firma DCO en cada commit. Si Lucas quiere que alguno de esos reciba PR de todas formas, la decisión de firmar es suya por pieza.

Tampoco se enviaron PR cosméticos a repositorios enormes por enlaces que hoy redirigen y funcionan (`google/skills`, `IceWhaleTech/CasaOS`), porque en proyectos de ese tamaño un cambio de una línea sin fricción real para el lector suele cerrarse como ruido; la excepción fue local-deep-research porque ahí el enlace es parte de la lista pública de infraestructura del proyecto y el nombre antiguo pertenece a una cuenta personal, con más riesgo de reutilización. Y no se tocaron la cola de misiones ni los documentos de la casa, como se ordenó.

Los scripts de escaneo usados quedan en esta misma carpeta (`scan.py`, `scan2.py`, `scan3.py`, `inspect.py`, `pr.py`) por si la siguiente tanda quiere repetir la revisión sobre forks nuevos.
# PR MuseLink — misión M-414 (2026-12-24)

Lucas ordenó abrir muchos pull requests y este es el de MuseLink, que la tanda
P1 de cerebro había dejado propuesto como el candidato mínimo seguro. El
pull request quedó abierto y verificado en el repositorio original:
**https://github.com/Aenvo/MuseLink/pull/72** — «docs: add Spanish README
translation (README.es.md)», desde la rama `docs/readme-espanol` del fork
`iglm/MuseLink` hacia `main` de `Aenvo/MuseLink`.

## Qué se verificó antes de abrirlo

Con la API de GitHub de la casa (`custom.github`, ayudante `github-api.py`)
se confirmó que el upstream `Aenvo/MuseLink` declara licencia MIT, que su
rama `main` y la del fork `iglm/MuseLink` estaban en el mismo commit
(`27a2e84346a697c87d57e97d4729a56afca456e0`), que no había ningún pull
request abierto y que la búsqueda de duplicados
(`repo:Aenvo/MuseLink is:pr is:open spanish OR español OR README.es`)
devolvió cero resultados. La documentación existía en chino simplificado,
inglés, japonés y coreano, sin español, tal como decía la tanda. Como
antecedente, el pull request #13 con una traducción al turco se cerró sin
fusionarse y era parcial (183 líneas añadidas); esta traducción es completa,
con las 326 líneas del README en inglés.

## Qué contiene el aporte

Un solo commit (`aa27bd98a771afe4ba90b9e994e56599e2c8fd0f`) con cinco
archivos y +330/−4 líneas. El archivo nuevo es `README.es.md` (326 líneas,
64.952 bytes), traducción fiel y completa de `README.en.md`: conserva la
misma estructura de 30 encabezados y 18 filas de tabla, las capturas, y
comandos, nombres de archivo, URL y nombres propios carácter por carácter;
los enlaces internos de ancla apuntan a los encabezados en español. La
verificación mecánica confirmó que los seis bloques de código y el conjunto
de URL externas son idénticos a los del original en inglés. En los otros
cuatro README (`README.md`, `README.en.md`, `README.ja.md` y
`README.ko.md`) se añadió únicamente el enlace «Español» en la línea del
selector de idioma, para que la traducción sea alcanzable desde la
documentación existente. Es un cambio solo de documentación: no toca código
ni cadenas de la interfaz, y el propio README sigue describiendo la
interfaz como disponible en los cuatro idiomas actuales. La copia local de
la traducción quedó en `README.es.md`, en esta misma carpeta.

El texto del pull request se escribió en inglés, en tono humano y breve:
explica el hueco de idioma, enumera los cambios, aclara que es solo
documentación y deja abierta la puerta a ajustes de redacción del
mantenedor.

## Estado verificado tras abrirlo

La API devolvió el pull request #72 en estado `open`, con 1 commit, 5
archivos cambiados y `mergeable: true`. El estado de fusión es `unstable`
únicamente porque el workflow «Windows» quedó en `action_required`: es la
aprobación que GitHub pide al mantenedor antes de correr CI de un
contribuyente por primera vez, no un fallo. No hay check-runs ni estados
publicados todavía, ni comentarios de bots. No apareció ninguna exigencia
de CLA ni de DCO y, conforme a la orden, no se firmó ningún CLA. Queda
esperando la revisión del mantenedor; si pide cambios de redacción o
prefiere no enlazar desde los otros README, se ajusta en la misma rama.
