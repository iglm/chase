# Chase universal y móvil: Android sin depender de Play, iPhone futuro y un solo núcleo Go

[Español](universal-movil.md) · [English](universal-movil.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase es **un solo agente con muchas puertas**: el mismo núcleo en Go
—router determinista que resuelve lo frecuente a 0 tokens, memoria
cerebro en Markdown, herramientas locales, presupuesto duro y modelo
solo para la pregunta abierta— compilado para escritorio, servidor,
Android y, en el futuro, iPhone. Lo que cambia entre plataformas no
es la inteligencia de Chase: es **qué le permite hacer el sistema
anfitrión** y **por qué tienda o camino llega el instalable**.

Este documento reúne las soluciones a las limitaciones móviles sin
maquillaje: cómo trabajar dentro de las reglas de Android
(AlarmManager, WorkManager, servicio en primer plano), cómo
distribuir sin depender de Google Play (APK firmado propio por
sideload, F-Droid, Termux, PWA/companion), cómo sería un Chase para
iPhone con Go (gomobile + SwiftUI) y qué límites de iOS no se pueden
prometer, y la tabla universal de compilación Go por `GOOS`/`GOARCH`.

Documentos compañeros: [plataformas.md](plataformas.md) (qué esperar
en cada plataforma), [android.md](android.md) (el APK actual),
[sistema-operativo-chase.md](sistema-operativo-chase.md) (capas,
permisos y límites Android/Play) e [instalacion.md](instalacion.md).
Lo que hoy existe y lo que es ruta futura se distingue siempre: el
APK Android y Termux existen; la app iPhone, el listado en F-Droid y
la PWA/companion son **diseño y ruta**, no anuncios.

## Principios que mandan en todo lo móvil

1. **Ninguna tienda es dueña de Chase.** Play y App Store son
   vitrinas opcionales, no cimientos. El núcleo no depende de
   servicios de Play (sin FCM obligatorio, sin APIs exclusivas de
   tienda) y siempre debe existir al menos un camino de instalación
   y actualización fuera de la tienda: APK firmado propio y F-Droid
   en Android; companion/PWA como puerta en iPhone.
2. **El sistema anfitrión manda en segundo plano.** Android e iOS
   protegen la batería matando o difiriendo procesos. Chase no pelea
   contra eso con trucos: separa su trabajo en piezas que el sistema
   sí bendice (alarmas, trabajo diferible, sesiones visibles
   iniciadas por el dueño, notificaciones) y declara con honestidad
   lo que se atrasó.
3. **Presencia permanente vive en un equipo encendido.** Un bot que
   nunca duerme y un cron de reloj suizo son trabajo de un PC, una
   Raspberry Pi o un VPS del dueño (el *companion*). El teléfono es
   anfitrión capaz pero intermitente, y también puerta excelente
   hacia ese companion.
4. **El tamaño del archivo no importa; el presupuesto de tokens
   sí.** Unos megas más de binario se pagan una vez al descargar;
   los tokens se pagan en cada turno, para siempre. Nunca se recorta
   una herramienta local que ahorra modelo para ahorrar megas
   (detalle abajo).
5. **Datos del dueño, exportables siempre.** Memoria en Markdown,
   copia en una frase en zip legible (nunca secretos). Si una tienda
   cierra la puerta, el dueño se lleva su cuaderno y sigue por otro
   camino sin perder nada.

Ejemplo de finca: Chase es el mismo mayordomo en todas partes. En la
casa de la finca (escritorio/servidor) tiene la puerta abierta todo
el día; en el bolsillo (teléfono) trabaja con el horario que el
dueño de la casa —Android o iOS— le impone. No se le cambia el
cerebro al mayordomo por cambiar de casa; se le respeta el horario
de cada casa y se dice la verdad sobre qué puede hacer en cada una.

## Android: limitaciones reales y su solución pieza por pieza

Android no es un Linux de bolsillo sin reglas: es un sistema que
difiere, agrupa y mata trabajo en segundo plano para cuidar la
batería (Doze, App Standby, cuotas de jobs) y cada fabricante añade
su propio ahorro agresivo. La respuesta de Chase no es un proceso
eterno disfrazado, sino **repartir el trabajo** entre los mecanismos
oficiales, cada uno para lo que sirve:

| Necesidad | Mecanismo correcto | Qué garantiza | Límite honesto |
|---|---|---|---|
| Recordatorio a una hora | **AlarmManager** | Despierta la app a la hora (exacta con permiso; inexacta sin él) | Exacto exige permiso del dueño; las alarmas se borran al reiniciar y hay que reprogramarlas |
| Trabajo diferible (sincronizar, resumen de la mañana, limpieza, reintentos de red) | **WorkManager** | Sobrevive a muerte del proceso y reinicio; respeta condiciones (red, carga, batería) y reintenta con backoff | No es reloj: el sistema decide el momento; periódico mínimo de 15 minutos; el trabajo expedito tiene cuota |
| Sesión larga iniciada por el dueño (atender Telegram un rato, procesar algo grande) | **Servicio en primer plano** tipado, con notificación visible | El sistema lo respeta mientras dura, porque el dueño lo ve y lo inició | Tipado y declarado; el tipo actual `dataSync` topa a 6 horas por 24 horas en Android 15+ y no arranca desde el encendido |
| Bot/cron 24/7 sin dormir | **Companion encendido** (PC/Raspberry/VPS) o Termux con wake-lock | Presencia real y puntualidad de equipo encendido | El teléfono solo no lo promete; Termux depende del fabricante y la batería |
| Avisar al dueño | Notificación local / mensaje del canal | Aviso sin secuestrar la pantalla | Permiso de notificaciones; sin pantalla completa salvo alarma |
| Leer un archivo del dueño | Selector del sistema (SAF/photo picker) | Acceso solo al archivo elegido | Sandbox: nada de ver archivos de otras apps ni pedir acceso total |

### AlarmManager: recordatorios con hora, sin fingir

- El recordatorio que el dueño pide «mañana a las 7» se programa con
  AlarmManager, no con un proceso dormido contando segundos. Si el
  proceso muere, la alarma sigue existiendo en el sistema.
- **Exacto solo con permiso.** En instalaciones nuevas el permiso de
  alarmas exactas (`SCHEDULE_EXACT_ALARM`) viene denegado por
  defecto y lo concede el dueño en ajustes cuando quiere
  puntualidad. Sin ese permiso, Chase degrada a alarma inexacta
  (puede agruparse con otras y llegar minutos después) **y lo
  dice**, en vez de fingir exactitud. El permiso amplio
  `USE_EXACT_ALARM` es para apps de reloj/calendario como función
  central; Chase no lo pide.
- **Reprogramar siempre:** las alarmas se pierden al reiniciar el
  teléfono, al actualizar la app y si cambia la zona horaria. Al
  arrancar, Chase reprograma desde su estado guardado (recordatorios
  en disco, escritura atómica) y declara los que ya vencieron.
- Una alarma despierta, avisa y termina: no es una puerta trasera
  para quedarse viviendo en segundo plano.

### WorkManager: lo diferible, diferido con garantías

- Todo lo que puede esperar —sincronización, resumen de la mañana,
  reintentos con red, limpieza, copias— va a WorkManager con
  condiciones (hay red, está cargando, batería no crítica) y
  reintentos con espera creciente. Sobrevive a que Android mate el
  proceso y a reinicios, porque la cola la guarda el sistema.
- WorkManager **no promete hora exacta**: promete «cuando se pueda,
  con estas condiciones». El trabajo periódico tiene un mínimo de
  15 minutos y el expedito (casi inmediato) tiene cuota según el
  uso de la app. Por eso el cron de Chase en el teléfono se declara
  como «lo antes posible con permiso del sistema» y el trabajo
  atrasado se reporta al volver, no se disimula.
- Trabajo único con nombre para que dos sincronizaciones no se pisen,
  y estado en disco para reanudar sin duplicar efectos (un mensaje
  no se envía dos veces porque el proceso murió a mitad).

### Servicio en primer plano: sesiones visibles, no residencia encubierta

- Cuando el dueño enciende «Telegram/cron» en el APK, corre un
  servicio en primer plano **visible**, con su notificación, como
  exige Android. Es una sesión que el dueño inició y puede detener,
  no un demonio escondido.
- Android 14+ exige declarar el **tipo** del servicio y su permiso,
  y Play exige además declaración con descripción, impacto y video.
  El tipo actual, `dataSync`, tiene en Android 15+ un tope de
  **6 horas por 24 horas** y no puede lanzarse desde el encendido
  del teléfono: por eso **no se promete un bot 24/7 solo desde el
  teléfono**. Tipos como `shortService` (sesiones de pocos minutos),
  `remoteMessaging` (continuidad de mensajería entre dispositivos) o
  `specialUse` (con declaración y justificación) se evalúan por su
  uso previsto real, sin asumir que Play los aprobará ni usarlos
  como comodín.
- La exención de optimización de batería la puede conceder el dueño
  a mano en ajustes (en sideload/Termux ayuda mucho); pedirla desde
  la app está restringido en Play a casos concretos, así que Chase
  no la exige: la explica y degrada con honestidad si no está.

### Lo que Android no deja, dicho de frente

- **WhatsApp recibiendo no vive solo en el teléfono:** el webhook
  oficial exige un endpoint alcanzable desde internet. Eso es
  trabajo del companion; el APK es puerta para chatear y para
  Telegram.
- **Nada de automatizar otras apps** con accesibilidad, ni SMS, ni
  superposición, ni acceso a todos los archivos: eso no es Chase,
  y Play además lo restringe o lo prohíbe para agentes autónomos.
  Lo compartido entra por selector del sistema o intent, archivo a
  archivo.
- **Nada de código descargado:** las herramientas nuevas llegan con
  la versión firmada del APK, no como plugins que bajan de
  internet. Actualizar es instalar la versión estable siguiente,
  verificada por SHA-256.

## Distribuir en Android sin depender de Play

Play puede ser una vitrina más el día que exista ficha completa
(AAB firmado, target al día, declaración de servicio en primer
plano, seguridad de datos veraz). Pero Chase **no depende de Play**
para existir, instalarse ni actualizarse. Los caminos, de más
directo a más acompañado:

### 1. Sideload: APK firmado propio, sin Play

- El APK se firma con **la clave propia del dueño** (keystore
  guardado fuera del repo, con respaldo serio: perder esa clave
  significa no poder actualizar las instalaciones existentes, porque
  Android solo acepta actualizaciones con la misma firma; tocaría
  desinstalar y reinstalar, salvando antes la copia de datos).
- Se publica en Releases con su **SHA-256** y la huella del
  certificado de firma, para que cualquiera verifique que el archivo
  es el de verdad antes de instalarlo. La clave de depuración local
  nunca es la de publicación.
- Fricción honesta: Android pide permitir «instalar desde esta
  fuente» la primera vez y Play Protect puede mostrar su aviso. Se
  explica en la guía de instalación, sin atajos que pidan permisos
  peligrosos. La actualización es instalar el APK nuevo encima
  (misma firma, `versionCode` mayor); Chase puede **avisar** que hay
  versión nueva, pero no se autoactualiza en silencio ni descarga
  código ejecutable por su cuenta.
- Ventaja decisiva: nadie puede retirar a Chase de los teléfonos de
  su gente por una revisión de tienda. La confianza la dan la firma,
  el hash publicado y el código abierto MIT, no un sello de tienda.

### 2. F-Droid: la tienda libre (ruta, aún no listado)

- **F-Droid oficial** compila desde el código fuente, exige licencia
  libre en todo lo incluido (Chase es MIT y Go con biblioteca
  estándar, buen punto de partida), metadatos completos y revisa
  anti-características (rastreo, servicios no libres, etc.). Firma
  con su clave, salvo compilaciones reproducibles verificadas, en
  las que puede entregar el APK con la firma del desarrollador.
  A cambio: actualizaciones con la cadencia de su cola de
  compilación, no instantáneas.
- **Repositorio propio de F-Droid** (alojado por el dueño): el
  usuario añade el repo una vez en su cliente F-Droid y recibe
  actualizaciones con la firma propia y al ritmo propio. Más rápido
  y bajo control total; la confianza descansa en verificar la huella
  del repo al añadirlo.
- En ambos casos F-Droid encaja con la esencia: sin servicios de
  Play, sin rastreo, código abierto. Es ruta declarada, no un
  listado que ya exista.

### 3. Termux: el binario libre en el teléfono

- Termux (instalado desde F-Droid, no la versión vieja de Play)
  corre el binario Android ARM64 real de Chase en terminal, sin
  root: **más libre que el APK** —procesos largos a tu manera,
  archivos del espacio Termux y almacenamiento compartido con
  permiso, convivencia con las herramientas del entorno—.
- Con `termux-wake-lock` y sin optimización de batería para Termux,
  Telegram y cron pueden vivir en el teléfono; add-ons como
  Termux:Boot pueden relanzarlo al encender. Aun así, algunos
  fabricantes matan Termux igual: presencia garantizada sigue
  siendo del companion.
- Costos honestos: es terminal (quien no quiere pantalla negra, que
  use el APK) y los secretos van por entorno/archivo 600 dentro de
  Termux, no en el Keystore como en el APK.

### 4. PWA/companion: el teléfono como puerta, el companion como casa

- Una **PWA** (web instalable) sola no puede ser Chase completo: el
  navegador no deja un demonio en segundo plano, ni acceso libre a
  archivos, ni guardar secretos como un Keystore. Como **puerta**
  hacia un companion, en cambio, es excelente.
- El **companion** es Chase corriendo en un equipo encendido del
  dueño (PC, Raspberry Pi, VPS): ahí viven Telegram/WhatsApp/cron
  24/7, el webhook alcanzable y la memoria completa. El teléfono
  abre la PWA (o Telegram/WhatsApp) y habla con él; las
  notificaciones push web llegan en Android y, en iPhone, desde iOS
  16.4 con la PWA añadida a la pantalla de inicio.
- Seguridad sin negociación: el companion no se expone a internet
  sin autenticación; acceso por red local, VPN/Tailscale o túnel
  con TLS y credencial del dueño. Los secretos viven en el
  companion, no en el navegador del teléfono.
- Esta ruta además es el puente universal: la misma puerta sirve en
  Android, iPhone y cualquier navegador, mientras cada app nativa
  madura a su ritmo.

| Camino Android | Para quién | Fondo 24/7 | Actualización | Dependencia |
|---|---|---|---|---|
| APK sideload firmado propio | Cualquiera, sin terminal | Sesión visible; alarmas y diferible | APK nuevo verificado por SHA-256 | Ninguna tienda |
| F-Droid (oficial o repo propio) | Quien ya vive en software libre | Igual que el APK | Cliente F-Droid | F-Droid como canal, no como dueño |
| Play (cuando exista ficha) | Quien solo instala de Play | Igual, con declaración de servicio | Play | Vitrina opcional |
| Termux | Quien quiere libertad y terminal | Con wake-lock, según fabricante | Binario nuevo | Termux/F-Droid para instalar Termux |
| PWA + companion | Presencia permanente y WhatsApp | Sí, en el companion | En el companion | Equipo encendido del dueño |


## iPhone futuro: el mismo Go, cáscara SwiftUI, límites de iOS de frente

Hoy **no hay app de iPhone**; esto es el diseño de ruta para cuando
se haga, sin anunciar nada que no exista. La buena noticia: Go
compila para iOS y el núcleo de Chase no hay que reescribirlo. La
noticia honesta: iOS es todavía más estricto que Android en segundo
plano, y parte de Chase en iPhone será puerta hacia el companion,
no residente.

### Cómo se construye: gomobile bind + XCFramework + SwiftUI

- El núcleo Go se empaqueta como librería con **`gomobile bind`**,
  que genera un **XCFramework** (slices para iPhone real arm64 y
  para el simulador) listo para enlazar en un proyecto Xcode. No es
  un binario suelto como en escritorio: en iOS todo vive dentro de
  la app firmada.
- La **cáscara es SwiftUI** nativa: chat, configuración, selector de
  archivos, hoja de compartir (share extension para «enviar a
  Chase» un enlace o documento), notificaciones locales y, si
  aportan, widgets y App Intents/atajos. La cáscara es fina a
  propósito: la lógica —router, memoria, presupuesto, herramientas—
  sigue en Go, compartida con Android y escritorio.
- La frontera Go↔Swift se mantiene **estrecha**: `gomobile bind`
  solo admite tipos sencillos (números, booleanos, cadenas,
  `[]byte`, interfaces y estructuras de campos sencillos), así que
  la API entre núcleo y cáscara viaja como texto/JSON acotado, igual
  que hoy el APK habla con su binario. Nada de filtrar la
  arquitectura interna a la cáscara.
- Secretos en el **Keychain** de iOS (el equivalente al Keystore de
  Android); memoria y datos en el sandbox de la app, exportables en
  la copia zip legible de siempre. Sin clave de modelo, determinista
  y memoria a 0 tokens, igual que en todas partes.
- Compilar y firmar exige **macOS con Xcode** y cuenta de
  desarrollador Apple para distribuir. No se puede producir la app
  iPhone desde Linux como se cruzan los binarios de escritorio:
  cruzar código no es lo mismo que empaquetar y firmar para iOS.

### Cómo se distribuye: App Store, TestFlight y AltStore/UE

| Camino | Qué es | Límite honesto |
|---|---|---|
| **App Store** | La vitrina oficial: revisión de Apple, etiquetas de privacidad veraces, programa de desarrollador de pago | Revisión puede rechazar o pedir cambios; nada de descargar código ejecutable ni autoactualizarse fuera de la tienda |
| **TestFlight** | Beta oficial: internos del equipo y hasta miles de probadores externos con revisión beta | Las compilaciones caducan (90 días); es para probar, no distribución permanente |
| **AltStore / tiendas alternativas en la UE** | En la Unión Europea, la DMA obliga a Apple a permitir tiendas alternativas y distribución web, con notarización de Apple | Solo UE y con sus reglas y costos; fuera de la UE no hay sideload general como en Android |
| **AltStore clásico fuera de la UE** | Instala con tu propio Apple ID desde un computador | Firma personal que caduca a los 7 días con cuenta gratuita y cupo de pocas apps: apaño para el dueño, no canal público |
| **PWA + companion** | Puerta web instalable hacia el Chase encendido del dueño | Sin demonio local; depende del companion para fondo y canales |

La lección es la misma que con Play, más dura: en iPhone la tienda
manda mucho más, así que el diseño **no pone los huevos en la App
Store**. Si Apple dice que no, Chase en iPhone sigue existiendo como
puerta PWA/Telegram/WhatsApp hacia el companion, y la app nativa es
mejora, no condición de existencia. Ad Hoc y Enterprise no son
canales públicos y no se fingen como tales.

### Límites de fondo en iOS y su solución pieza por pieza

iOS no permite demonios de usuario: no hay proceso vivo 24/7, ni
long polling eterno de Telegram, ni cron de reloj, ni Termux
equivalente (sin shell general ni JIT para apps normales). Lo que sí
bendice el sistema, y cómo lo usaría Chase:

| Necesidad | Mecanismo iOS | Límite honesto |
|---|---|---|
| Recordatorio a una hora | **Notificación local programada** por adelantado | El sistema guarda un cupo limitado de pendientes (64 por app): se programan las próximas y se reponen al abrir la app |
| Trabajo diferible (sincronizar, resumen) | **BGTaskScheduler** (`BGAppRefreshTask`/`BGProcessingTask`) | Oportunista: iOS decide si y cuándo, según uso y batería; no hay hora garantizada |
| Descargas/subidas largas | `URLSession` en segundo plano | Solo transferencia de red gestionada por el sistema, no cómputo libre |
| Avisar desde el companion | **Push (APNs)**, incluido push silencioso para despertar un momento | El push silencioso se limita y puede no llegar; no es un canal de comandos garantizado |
| Presencia 24/7 (Telegram, WhatsApp, cron exacto) | **Companion encendido** + iPhone como puerta | En el iPhone solo, no se promete; es la misma verdad que en Android, más estricta |
| Mirar de reojo (próximo recordatorio, estado) | Widgets y Live Activities | Líneas de tiempo con presupuesto del sistema; no son procesos vivos |

Paridad honesta en iPhone: chat completo con el mismo núcleo,
memoria local, determinista a 0 tokens, modelo bajo presupuesto en
primer plano, recordatorios por notificación, compartir enlaces y
archivos hacia Chase. Lo que no: bot residente, cron exacto en
segundo plano y libertad de archivos. Quien necesite eso, companion;
el iPhone, puerta de primera clase.

## Universal: un núcleo Go, tabla de compilación GOOS/GOARCH

Go cruza compilación desde cualquier equipo de desarrollo con solo
declarar sistema (`GOOS`) y arquitectura (`GOARCH`). Chase, con solo
biblioteca estándar y `CGO_ENABLED=0` en escritorio/servidor, sale
como **binario estático único**: el mismo archivo corre en todas las
distribuciones Linux de su arquitectura sin depender de glibc/musl.
Cruzar no sustituye probar en el aparato real ni empaquetar/firmar
para cada tienda.

| Destino | `GOOS` | `GOARCH` | Empaque | Notas |
|---|---|---|---|---|
| Linux PC/servidor 64 bits | `linux` | `amd64` | Binario estático, `.deb` | La casa completa 24/7 |
| Linux ARM 64 (Raspberry Pi 4/5, servidores ARM) | `linux` | `arm64` | Binario estático, `.deb` | Companion ideal de bajo consumo |
| Linux ARM 32 (Pi viejas) | `linux` | `arm` (`GOARM=7`, o `6`/`5` según la placa) | Binario estático | Declarar el `GOARM` correcto importa |
| Linux 32 bits x86 | `linux` | `386` | Binario estático | Equipos viejos rescatados |
| Linux RISC-V / POWER / s390x | `linux` | `riscv64` / `ppc64le` / `s390x` | Binario estático | Mismo código, sin tocar nada |
| macOS Apple Silicon | `darwin` | `arm64` | Binario nativo | Gatekeeper pide un clic la primera vez |
| macOS Intel | `darwin` | `amd64` | Binario nativo | Igual que arriba |
| Windows 10/11 64 bits | `windows` | `amd64` | `chase.exe` | SmartScreen avisa sin firma comercial; verificar SHA-256 |
| Windows ARM | `windows` | `arm64` | `chase.exe` | Portátiles ARM |
| Android teléfono real | `android` | `arm64` | Embebido en el APK (`libchase.so`, arm64-v8a) o binario para Termux | El APK actual; Android 8.0+ |
| Android ARM 32 / emulador | `android` | `arm` / `amd64` / `386` | APK por arquitectura o bundle | No cargar todas las arquitecturas en un solo APK si se puede repartir |
| iPhone real (futuro) | `ios` | `arm64` | XCFramework vía `gomobile bind`, dentro de la app SwiftUI firmada | Exige macOS + Xcode para empaquetar y firmar |
| Simulador iOS (futuro) | `ios` | `amd64` (y slice arm64 según el Mac) | Slice del XCFramework | Solo para desarrollar |
| FreeBSD y otros Unix | `freebsd` (etc.) | `amd64` / `arm64` | Binario estático | Si alguien lo pide, el código ya está |

Reglas de la casa al compilar: una arquitectura por artefacto (nada
de APK gordo con todas si la tienda o el sideload permiten repartir),
SHA-256 publicado por cada archivo, versión estable acumulada en vez
de recompilar por cada ajuste, y prueba en el aparato o sistema real
antes de anunciar. La CI compila y verifica; el anuncio llega cuando
existe el artefacto, no antes.

## El tamaño del archivo no importa; el presupuesto de tokens sí

Esta es una decisión de diseño, no un descuido:

- **El archivo se paga una vez.** Descargar unos megas más de
  binario o APK cuesta segundos y un rincón de almacenamiento. A
  cambio, cada herramienta local embebida —router determinista,
  memoria BM25, notas, clima citado, lectura de enlaces y archivos—
  responde sin llamar al modelo.
- **Los tokens se pagan siempre.** Cada turno que mete historial
  entero, catálogos de skills o preguntas triviales al modelo es un
  peaje diario que nunca termina. Por eso Chase tiene presupuesto
  duro por turno y por día, ledger, fragmentos que caben y falla
  cerrado: la métrica que manda es **tokens por turno y costo por
  día**, no megas por instalable.
- Ejemplo de finca: el binario es el bulto de abono que se compra
  una vez y se guarda en la bodega; los tokens son el jornal que se
  paga cada día. Nadie ahorra bodega despidiendo al trabajador que
  hace gratis lo frecuente.
- Límites honestos del «no importa»: conexiones pobres y teléfonos
  con poco espacio existen, así que el tamaño se mantiene razonable
  sin obsesión —una arquitectura por artefacto, releases comprimidos
  donde ayude, sin embutir datos que no se usan— y las tiendas
  tienen sus topes. Lo que no se hace es recortar capacidad local
  que ahorra modelo para presumir un instalable flaco, ni usar
  compresores exóticos que disparen antivirus o ralenticen el
  arranque.

## Ruta recomendada, sin prometer fechas

1. **Android fondo honesto:** recordatorios con AlarmManager
   (exacto solo con permiso, reprogramación al arrancar),
   diferible con WorkManager y servicio en primer plano como sesión
   visible y corta del dueño; retirar cualquier promesa de bot 24/7
   solo desde el teléfono.
2. **Distribución sin Play primero:** APK sideload firmado con la
   clave propia, SHA-256 y huella publicados, guía de instalación
   clara; evaluar F-Droid oficial y/o repositorio propio. Play,
   cuando exista ficha completa, como vitrina adicional.
3. **PWA/companion:** puerta web instalable y autenticada hacia el
   Chase encendido del dueño, para presencia 24/7, WhatsApp y
   cualquier teléfono —incluido iPhone— sin esperar tiendas.
4. **iPhone cuando haya Mac, cuenta y tiempo de revisión:**
   prototipo `gomobile bind` → XCFramework + cáscara SwiftUI fina,
   TestFlight primero, App Store si la revisión lo permite y
   AltStore/UE donde aplique; la PWA/companion sigue siendo el
   suelo que nadie puede retirar.

Criterio de aceptación de cada paso: funciona en el aparato real,
documentación bilingüe en el mismo cambio, límites declarados sin
maquillaje y ninguna capacidad anunciada antes de existir. Estado
actual veraz en [ESTADO.md](ESTADO.md).
