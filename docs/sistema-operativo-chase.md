# Chase como mini sistema operativo dentro del instalable

[Español](sistema-operativo-chase.md) · [English](sistema-operativo-chase.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## Veredicto en una frase

Chase sí puede diseñarse como un **mini sistema operativo de usuario**:
un núcleo pequeño y determinista que reparte trabajo entre
herramientas embebidas, memoria, canales, programador de tareas y
—solo cuando hace falta— un modelo de lenguaje, todo dentro del
mismo instalable Go/Android y sin servidor obligatorio. Lo que no
es, y no debe fingir ser, es un sistema operativo de verdad: no
reemplaza el kernel de Linux ni el de Android, no tiene privilegios
propios y vive dentro de la caja de arena (sandbox) que Android le
asigna a la app. Esa honestidad no lo debilita; lo hace viable,
publicable y seguro.

Ejemplo de finca: Android es la finca con su cerca, sus caminos y
sus reglas de entrada. Chase no es otra finca encima: es el
mayordomo con su cuaderno, su llavero y su orden de trabajo dentro
de la casa. Decide qué se hace en casa sin gastar, qué se busca en
el archivo, qué se le pregunta a alguien de fuera y qué no se hace
sin permiso del dueño.

Este documento es **diseño e investigación, sin código nuevo**.
Distingue en cada capa lo que ya existe en el repo de lo que se
propone. La arquitectura vigente está en
[arquitectura.md](arquitectura.md), las herramientas en
[herramientas-locales.md](herramientas-locales.md), Android en
[android.md](android.md) y el endurecimiento en
[endurecimiento.md](endurecimiento.md).

## Las capas

```
┌──────────────────────────────────────────────────────────────┐
│ L6  Exterior opcional (nunca obligatorio)                    │
│     modelo por API · GemBridge/Gemini · APIs oficiales       │
├──────────────────────────────────────────────────────────────┤
│ L5  Canales (adaptadores)                                    │
│     CLI · chat APK · Telegram · WhatsApp · cron · avisos     │
├──────────────────────────────────────────────────────────────┤
│ L4  Memoria y datos del dueño                                │
│     cerebro Markdown · notas · recordatorios · ledger        │
├──────────────────────────────────────────────────────────────┤
│ L3  Herramientas embebidas en Go (0 tokens)                  │
│     tiempo · archivos · clima citado · web · cálculo · voz   │
├──────────────────────────────────────────────────────────────┤
│ L2  «Kernel» Chase: router + políticas + recursos            │
│     intención → capacidad · permisos · presupuesto · estado  │
├──────────────────────────────────────────────────────────────┤
│ L1  Cáscara del instalable                                   │
│     binario Go único · en Android, UI Java + libchase.so     │
├──────────────────────────────────────────────────────────────┤
│ L0  Sistema anfitrión (manda él, no Chase)                   │
│     Linux/Windows/macOS · Android: sandbox, permisos, Doze   │
└──────────────────────────────────────────────────────────────┘
```

| Capa | Responsabilidad | Lo que nunca debe hacer |
|---|---|---|
| L0 Anfitrión | Procesos, red, almacenamiento, permisos del sistema, batería | — (es el que pone los límites) |
| L1 Cáscara | Arrancar el binario, mostrar chat/configuración, guardar secretos con Keystore en Android | Duplicar lógica en Java: el cerebro es Go |
| L2 Kernel Chase | Enrutar, autorizar, presupuestar, programar, registrar | Llamar al modelo «por si acaso» |
| L3 Herramientas | Resolver lo frecuente a 0 tokens, citando fuentes | Ejecutar shell, cargar plugins, salir de su espacio |
| L4 Memoria | Recordar en archivos legibles del dueño | Convertirse en prompt entero o en base opaca obligatoria |
| L5 Canales | Traducir cada canal a un sobre común, con allowlist | Dar acceso por el solo hecho de escribir |
| L6 Exterior | Síntesis abierta y encargos grandes, opcionales | Volverse requisito para lo diario |

La regla de oro entre capas: **cada capa solo pide a la de abajo lo
que necesita y solo entrega a la de arriba resultados acotados y
citados**. El modelo (L6) no ve el catálogo de herramientas ni la
memoria entera; el canal (L5) no decide permisos; la herramienta
(L3) no conoce tokens de canales.

## L2 — El «kernel»: router, políticas y recursos

En un sistema operativo clásico el kernel arbitra CPU, memoria y
dispositivos. En Chase el recurso escaso no es la CPU: es el
**token** (dinero), la **atención del dueño** y, en el teléfono, la
**batería y el permiso de correr en segundo plano**. El kernel de
Chase arbitra esos tres.

### El router es la tabla de llamadas al sistema

Cada mensaje entra como una petición y el router determinista
(`internal/router`, `internal/agent`) la despacha en orden fijo,
probado y sin modelo:

1. **Seguridad y acceso.** ¿Quién escribe y por qué canal?
   Extraño = 0 tokens y, a lo sumo, oferta de pairing.
2. **Determinista puro.** Saludo, identidad, modelo real,
   `/status`, hora, fecha, presupuesto, ayuda. 0 tokens.
3. **Herramienta local.** Intención natural clara —clima,
   recordatorio, nota, archivo, enlace, cálculo— resuelta en Go.
   0 tokens, con cita de fuente.
4. **Memoria cerebro.** Solo fragmentos relevantes (BM25 con
   puerta de relevancia); sin relleno.
5. **Modelo por niveles.** Solo pregunta abierta o síntesis, con
   presupuesto duro y las fuentes ya citadas por la herramienta.
6. **Ledger.** Ruta y tokens registrados; nunca el texto de la
   pregunta.

Tres reglas del router que ya rigen y se mantienen como ley del
kernel: intención natural sin comandos que aprender; ambigüedad =
pregunta corta a 0 tokens, no adivinanza del modelo; fallo de
herramienta = fallo declarado, nunca relleno inventado.

### El sobre común de canal (propuesta)

Hoy cada canal llama al núcleo compartido. El diseño formaliza un
**sobre** único que todo adaptador produce y que el kernel
consume: canal, identidad del remitente, rol (dueño/aprobado/
extraño/programado), texto o adjunto acotado, marca de tiempo,
identificador de deduplicación y capacidad solicitada si la hay.
Con el sobre, un canal nuevo es un adaptador, no una segunda
implementación del agente; y las políticas se escriben una vez.

### Políticas y presupuesto como gobernador de recursos

- **Presupuesto de tokens** (`internal/budget`): tope por turno y
  por día, estimación conservadora, falla cerrado, ledger JSONL
  sin texto de preguntas. Es el equivalente a la cuota de CPU.
- **Presupuesto de tiempo y red:** cada herramienta declara
  timeout, tamaño máximo de descarga y límite de salida; una
  fuente lenta no cuelga el turno ni quema batería.
- **Presupuesto de atención:** avisos y cron con tope y resumen;
  Chase no se convierte en spam con patas.
- **Estado atómico** (`internal/statefile`): escritura temporal +
  rename, lock entre procesos, permisos 600, esquema versionado
  con migración no destructiva. El kernel no corrompe su propio
  cuaderno aunque lo maten a mitad de escritura.

### Modelo de procesos

En escritorio/servidor Chase puede vivir como proceso largo
(Telegram por long polling, scheduler). En Android la cáscara Java
ejecuta el mismo binario como `libchase.so`: turnos cortos por
mensaje y un servicio en primer plano cuando el dueño enciende
Telegram/cron. El diseño asume **procesos efímeros y muerte en
cualquier momento**: todo estado importante vive en archivos
atómicos, nada esencial vive solo en RAM. Esa es la diferencia
entre un mini SO serio y un script con suerte.

## L3 — Herramientas embebidas: los «programas» del mini SO

Una herramienta de Chase es un paquete Go en `internal/`,
compilado en el mismo binario: sin shell, sin intérpretes, sin
plugins descargables. Ya viven así tiempo/estado, memoria BM25,
notas/listas/tareas, recordatorios y cron seguro, PDF y ofimática,
clima/titulares/TRM citados, lectura web y voz declarada (ver el
catálogo en [herramientas-locales.md](herramientas-locales.md)).

### Contrato de herramienta (propuesta formal)

Toda herramienta declara, antes de existir:

| Campo | Para qué |
|---|---|
| Intenciones ES/EN con frases reales | El router la encuentra hablando natural |
| Entradas y límites | Tamaño, timeout, caché, qué pasa si la fuente cae |
| Clase de efecto | Ver tabla siguiente: decide el permiso |
| Fuente que cita | URL/archivo + fecha u hora; sin cita no hay hecho |
| Error en lenguaje llano | El dueño entiende qué falló y qué sigue |

### Clases de efecto: el corazón del permiso interno

| Clase | Ejemplos | Regla |
|---|---|---|
| R0 Leer lo propio | Hora, memoria, notas, presupuesto | Libre para dueño/aprobado |
| R1 Leer fuera | Clima, web, TRM, titulares | Libre, citado, con anti-SSRF y topes |
| W1 Escribir en casa | Nota, recordatorio, cron propio | Libre; reversible y registrado |
| W2 Salir al mundo | Enviar a terceros, gastar, publicar, borrar fuera | **Aprobación expresa por pieza** |
| X Prohibido | Shell arbitrario, plugins, scraping con sesión, autoactualizarse | No entra, ni con aprobación genérica |

Las **skills** del dueño son datos de instrucción confiables (van
en el rol `system`), no código: se cargan bajo demanda por índice
de una línea y nunca se ejecutan como programa. Una skill traída
de fuera es contenido no confiable hasta que el dueño la adopta
como suya, igual que una página web citada.

## Permisos: dos planos que no se mezclan

### Plano Android (lo concede el sistema y el usuario)

Manifiesto actual del APK: `INTERNET`, `FOREGROUND_SERVICE`,
`FOREGROUND_SERVICE_DATA_SYNC`, `POST_NOTIFICATIONS` y
`WAKE_LOCK`. Es un conjunto corto y defendible. El diseño lo
mantiene así y solo admite añadidos cuando una función concreta
los exige, pedidos en el momento de usarla:

| Permiso | Cuándo | Alternativa preferida antes |
|---|---|---|
| `SCHEDULE_EXACT_ALARM` | Recordatorio a hora exacta pedido por el dueño | Alarma inexacta/WorkManager; el exacto viene **denegado por defecto** en instalaciones nuevas y lo concede el usuario en ajustes |
| `RECORD_AUDIO` | Nota de voz grabada dentro de la app | Adjunto de audio del canal, sin permiso |
| Archivos/fotos | Leer un documento o imagen | Selector del sistema (SAF/photo picker): acceso al archivo elegido, sin permiso amplio |
| Contactos/calendario | Crear evento o buscar contacto | Intents del sistema primero; permiso solo si la función es central |

**Fuera del diseño para Play** (restringidos o incompatibles con
un agente autónomo): acceso a todos los archivos
(`MANAGE_EXTERNAL_STORAGE`, solo para gestores de archivos y
similares con función central aprobada), AccessibilityService
para automatizar otras apps —Play prohíbe expresamente el uso que
permite a una app iniciar, planear y ejecutar acciones de forma
autónoma—, SMS/registro de llamadas, `QUERY_ALL_PACKAGES`,
superposición (`SYSTEM_ALERT_WINDOW`), instalar paquetes
(`REQUEST_INSTALL_PACKAGES`), administrador de dispositivo y
escucha de notificaciones como atajo. Si una capacidad exige eso,
no es capacidad de Chase en Play: se resuelve por API oficial,
intent del sistema o no se resuelve.

### Plano Chase (lo concede el dueño dentro del mini SO)

| Actor | R0/R1 | W1 | W2 | Configuración y secretos |
|---|---|---|---|---|
| Dueño | Sí | Sí | Aprueba por pieza | Solo él |
| Aprobado (pairing) | Sí, acotado a su chat | Solo lo suyo | No | No |
| Extraño | No (0 tokens) | No | No | No |
| Cron programado | Lo que el trabajo declara | Lo declarado | Nunca solo | No |
| Contenido externo (web/PDF/reenviado) | Es dato, no actor | No | No | No |

La aprobación W2 es **acotada**: muestra qué se enviará, a quién y
con qué costo; vale para esa pieza, caduca y queda registrada. Un
«sí a todo» permanente no existe. El contenido externo jamás
aprueba nada: viaja cercado como datos no confiables, con nonce,
separado del rol `system` (ver [endurecimiento.md](endurecimiento.md)).

## L4 — Memoria: el disco del mini SO

La memoria cerebro es el sistema de archivos del dueño, legible
sin Chase: índice `MEMORY.md` (<10 KB), temas, diarios, handoff y
carta, más notas/listas/tareas, recordatorios y el ledger
separado. Diseño por temperatura:

- **Caliente:** hilo corto y últimos artefactos (enlace, PDF,
  tarea, cron) para resolver «¿y eso?» a 0 tokens.
- **Tibia:** índice y temas, ponderados por tipo y frescura en la
  búsqueda BM25; entran solo fragmentos que superan la puerta de
  relevancia.
- **Fría:** diarios viejos y archivo; se consultan, no se cargan.
- **Contabilidad aparte:** el ledger guarda ruta y tokens, nunca
  preguntas; no contamina memoria ni sirve de historial encubierto.

Escritura con procedencia: lo que Chase guarda dice de dónde salió
y cuándo; el reemplazo de un hecho es limpio, no una pila de
contradicciones. Compactación extractiva sin modelo cuando el
hilo crece, declarando que puede perder matices. Copia en una
frase: zip legible con memoria, notas y recordatorios, **nunca
secretos**. En Android todo vive en el almacenamiento privado de
la app, con `allowBackup=false` en el manifiesto actual; los
secretos van cifrados con Keystore (AES/GCM), no en la memoria.

Una bóveda cifrada opcional para notas sensibles es candidata
futura, con su costo honesto: lo cifrado no se busca con BM25 sin
descifrar, así que sería un cajón aparte que el dueño abre, no el
disco entero. No se promete hasta que exista.

## L5 — Canales: las puertas, todas con portero

| Canal | Cómo entra | Límite honesto |
|---|---|---|
| CLI | Proceso local del dueño | Es la puerta de la casa: confianza plena |
| Chat del APK | UI Java → mismo binario Go | Sin red si no hay clave: determinista + memoria |
| Telegram | Long polling, bot propio, pairing aprobado por el dueño | En el teléfono depende del servicio en primer plano (ver límites) |
| WhatsApp | Webhook Cloud API oficial o Evolution separado, allowlist | El webhook exige endpoint alcanzable: teléfono solo no basta para recibir; no se toca el número de otro agente |
| Cron/recordatorios | Scheduler propio validado, sin shell | Un trabajo no programa otro; anti-SSRF; en Android, batería manda |
| Avisos | Notificación local / mensaje del canal | Permiso de notificaciones y topes de atención |

Todo canal falla cerrado: allowlist, deduplicación, ventana de
timestamp en webhook, límite de intentos de pairing con
expiración y códigos como hash. Un canal, un dueño, credenciales
propias: nunca reutilizar el bot o el número de Hermes ni de otro
agente en marcha. GemBridge/Gemini (L6) es manos opcionales para
encargos grandes con lease y verificación por evidencia; sin él,
Chase sigue completo.

## Actualización: cómo crece el mini SO sin romperse

- **Código:** solo por versión estable firmada. Escritorio:
  binarios en Releases con SHA-256. Android Play: AAB firmado con
  la clave del dueño, actualizado **solo** por el mecanismo de
  Play. APK directo (sideload) sigue existiendo fuera de Play,
  con su hash publicado y la fricción honesta de instalar desde
  otra fuente.
- **Nada de autoactualización ni código descargado:** una app de
  Play no puede modificarse fuera de Play ni descargar código
  ejecutable (dex, JAR, `.so`) de otra fuente. Por eso no hay
  plugins, ni scripts que bajen de internet, ni «herramientas
  nuevas sin actualizar la app». Las herramientas llegan con la
  versión, probadas con `go vet` y `go test ./...`.
- **Datos y configuración sí viajan aparte:** memoria, notas,
  recordatorios y configuración del dueño se exportan/importan y
  sobreviven a la actualización. Una configuración remota, si
  algún día existe, será declarativa y no ejecutable, versionada
  y con vuelta atrás; jamás instrucciones nuevas disfrazadas.
- **Migración de estado:** esquema versionado, migración no
  destructiva y respaldo antes de migrar. Un binario nuevo no
  rompe el cuaderno de un binario viejo.
- **Cadencia:** se acumula y se publica por versión estable; no
  se recompila ni redistribuye el APK por cada ajuste.

### Deuda de Play detectada en esta investigación

El APK actual compila con `targetSdk 35`. Desde el **31 de agosto
de 2026**, las apps nuevas y actualizaciones de teléfono/tableta
en Play deben apuntar a **Android 16 (API 36)**; la prórroga venció
el 1 de noviembre de 2026. Antes de cualquier envío a Play hay que
subir el target a 36 y probar los cambios de comportamiento. Además,
las apps que apuntan a API 35+ deben soportar páginas de memoria
de 16 KB en 64 bits, y desde el **1 de febrero de 2027** Play no
aceptará actualizaciones sin ese soporte: el `libchase.so` debe
verificarse alineado. Ninguna de las dos cosas exige rediseñar el
kernel; exigen una pasada de empaquetado y pruebas por release.

## Límites Android/Play que el diseño respeta (no pelea)

1. **Sandbox manda.** Cada app corre con su UID y su espacio
   privado; Chase no ve los archivos de otras apps ni debe
   intentarlo. Lo compartido entra por selector del sistema o
   intent, archivo a archivo.
2. **Segundo plano con correa.** Doze, App Standby y cuotas de
   jobs difieren trabajo; WorkManager/JobScheduler no garantizan
   hora exacta y el trabajo expedito tiene cuota. El cron de
   Chase en el teléfono es «lo antes posible con permiso del
   sistema», no un reloj suizo.
3. **Servicio en primer plano tipado y declarado.** Android 14+
   exige tipo y permiso por servicio; Play exige declaración con
   descripción, impacto y video. El tipo actual, `dataSync`, tiene
   en Android 15+ (target 35+) un tope de **6 horas por 24 horas**
   y no puede lanzarse desde `BOOT_COMPLETED`. Conclusión de
   diseño: **`dataSync` no sirve para un bot Telegram/cron 24/7**
   ni encaja sin más en la declaración de Play, pensada para
   trabajo iniciado por el usuario y perceptible.
4. **Rediseño de fondo antes de Play (propuesta).** Separar el
   trabajo en piezas que el sistema sí bendice: recordatorios con
   AlarmManager (exacto solo con permiso del usuario), tareas
   diferibles con WorkManager/JobScheduler, sincronización o
   proceso largo iniciado por el dueño con servicio en primer
   plano corto y visible, y evaluación honesta de
   `remoteMessaging` (pensado para continuidad de mensajería entre
   dispositivos, no comodín para bots) o `specialUse` con su
   declaración —sin asumir que Play lo aprobará—. Lo que exija
   presencia permanente 24/7 vive mejor en un equipo encendido
   (escritorio/servidor del dueño); el teléfono es anfitrión
   capaz pero intermitente, y se declara así.
5. **Alarmas exactas denegadas por defecto** en instalaciones
   nuevas (target 33+ en Android 14+): `USE_EXACT_ALARM` es para
   apps de reloj/calendario como función central; Chase pedirá
   `SCHEDULE_EXACT_ALARM` solo cuando el dueño quiera un
   recordatorio exacto, y degradará a inexacto si no lo concede.
6. **Notificaciones con permiso** (`POST_NOTIFICATIONS`) y sin
   pantalla completa salvo llamada/alarma: Chase avisa, no secuestra.
7. **Fabricantes que matan procesos:** además de Android, cada
   marca aplica su propio ahorro de batería. El diseño lo asume:
   estado atómico, reanudación al abrir y aviso honesto si un
   trabajo se atrasó, en vez de prometer puntualidad imposible.

## Seguridad: modelo de amenazas en corto

| Amenaza | Control del diseño |
|---|---|
| Extraño escribe por Telegram/WhatsApp | Allowlist que falla cerrado, pairing con expiración y hash, 0 tokens |
| Inyección en web/PDF/reenviado/memoria citada | Datos cercados con nonce en rol `user`; órdenes disfrazadas se ignoran como instrucción |
| Archivo o enlace malicioso | Topes de tamaño antes de abrir/descargar, anti-SSRF, truncamiento declarado, sin shell |
| Clave de API o token robado | Solo por entorno/archivo 600; en Android cifrado Keystore; nunca en repo, chat, ledger ni copias |
| Teléfono perdido | Sandbox + cifrado del dispositivo + Keystore; `allowBackup=false`; revocar tokens del bot/API |
| Proveedor de modelo ve el prompt | Solo fragmentos relevantes y pregunta; sin memoria entera ni secretos; se declara qué sale |
| Cadena de suministro | Go biblioteca estándar; dependencia nueva con puerta de licencia, de a una y probada; SHA-256 por release |
| Gasto sorpresa | Presupuesto duro por turno/día, cadena de respaldo con circuit breaker, 400 no recorre la cadena |
| Aprobación engañada | W2 muestra pieza exacta, destinatario y costo; caduca; queda registrada |

## Degradación honesta: qué pasa cuando algo falta

Sin clave de modelo: determinista + memoria, y se dice. Sin red:
lo local sigue, lo citado declara «no pude consultar». Sin
GemBridge: completo, sin manos en servidor. Con el presupuesto del
día agotado: determinista o negativa clara, nunca gasto en
silencio. Con Android matando el proceso: al volver, estado
íntegro y trabajos atrasados declarados. Un mini SO que degrada
diciendo la verdad vale más que uno que finge estar siempre vivo.

## Decisiones fijadas

| Decisión | Veredicto | Porqué |
|---|---|---|
| Kernel real / privilegios | No | Android manda; fingirlo rompe Play y la confianza |
| Router determinista como kernel | Sí | 0 tokens en lo frecuente, políticas en un solo sitio |
| Herramientas embebidas en Go | Sí | Mismo binario en escritorio y APK, probables, sin shell |
| Plugins/scripts descargables | No | Superficie de ataque y prohibición de código descargado en Play |
| Shell para el modelo | No | Inyección y permisos fuera de control |
| AccessibilityService autónomo | No | Play lo prohíbe para agentes que planean y ejecutan |
| Todos los archivos | No | Selector del sistema basta; Play lo restringe a función central |
| Autoactualización | No | Play exige su mecanismo; fuera de Play, hash y firma |
| Servidor/GemBridge obligatorio | No | Opcional potencia; lo diario vive en el instalable |
| Bot 24/7 solo en el teléfono | No prometer | `dataSync` topa a 6 h/24 h; presencia permanente = equipo encendido |

## Ruta por fases (sin código en este documento)

0. **Medir:** ledger por ruta (determinista/herramienta/modelo)
   para probar el «casi 0» con números, no con fe.
1. **Contratos del kernel:** sobre de canal, clases de efecto y
   contrato de herramienta escritos y probados en conversación.
2. **Fondo Android honesto:** separar recordatorios, trabajo
   diferible y servicio corto iniciado por el dueño; retirar la
   promesa 24/7 del teléfono.
3. **Aprobaciones W2 acotadas** por pieza, con caducidad y registro.
4. **Listo para Play:** target API 36, páginas de 16 KB,
   declaración de servicio en primer plano con video, ficha
   completa, seguridad de datos y política de privacidad veraces.
5. **Opcionales con puerta:** bóveda cifrada, sincronización entre
   equipos del dueño con cifrado de extremo a extremo; cada uno
   entra solo si pasa la prueba de esencia: ahorra o protege,
   sirve sin servidor y se usa hablando natural.

Criterio de aceptación de cada fase: pruebas ES/EN de conversación
y adversarias en verde, documentación bilingüe en el mismo cambio
y ninguna capacidad anunciada antes de existir.

## Fuentes oficiales consultadas

- Tipos de servicio en primer plano y uso previsto:
  https://developer.android.com/develop/background-work/services/fgs/service-types
- Android 15: tope de 6 h/24 h para `dataSync`:
  https://developer.android.com/about/versions/15/behavior-changes-15
- Declaración de servicios en primer plano en Play:
  https://support.google.com/googleplay/android-developer/answer/13392821
- Alarmas exactas denegadas por defecto:
  https://developer.android.com/about/versions/14/changes/schedule-exact-alarms
- Límites de energía, Doze y cuotas:
  https://developer.android.com/topic/performance/power/power-details.html
- Target API exigido por Play (API 36 desde el 31-08-2026):
  https://support.google.com/googleplay/android-developer/answer/11926878?hl=en-GB
- Páginas de memoria de 16 KB:
  https://developer.android.com/guide/practices/page-sizes
- Abuso de dispositivo/red: no autoactualizarse ni descargar código:
  https://support.google.com/googleplay/android-developer/answer/16559646?hl=en-GB
- Acceso a todos los archivos restringido:
  https://support.google.com/googleplay/android-developer/answer/10467955
- AccessibilityService y automatización autónoma prohibida:
  https://support.google.com/googleplay/android-developer/answer/10964491
