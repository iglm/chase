# Chase en cada plataforma: poderoso en todas, honesto en cada una

[Español](plataformas.md) · [English](plataformas.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase es **el mismo agente** en Linux, macOS, Windows, Android (APK)
y Termux: un solo binario en Go, solo biblioteca estándar, memoria
cerebro en Markdown, router determinista que resuelve lo frecuente a
0 tokens, herramientas locales embebidas, presupuesto duro y modelo
solo cuando la pregunta es abierta. No hay una versión «de verdad»
para escritorio y una versión recortada para el teléfono: el núcleo
—router, memoria, notas, recordatorios, archivos, clima citado, web,
cálculo— es idéntico porque es el mismo código compilado para cada
sistema.

Lo que cambia entre plataformas no es la inteligencia de Chase: es
**qué le permite hacer el sistema anfitrión**. Un computador encendido
puede tener un proceso vivo las 24 horas; Android, en cambio, protege
la batería y mata procesos en segundo plano. Este documento dice, sin
maquillaje, qué esperar en cada plataforma, para que nadie prometa lo
que el sistema no deja cumplir —y para que las limitaciones de
Android **no se impongan** al escritorio, donde no existen.

Instalación paso a paso: [instalacion.md](instalacion.md) ·
Android nativo: [android.md](android.md) · diseño interno:
[sistema-operativo-chase.md](sistema-operativo-chase.md) ·
herramientas: [herramientas-locales.md](herramientas-locales.md) ·
estado actual: [ESTADO.md](ESTADO.md).

## La idea en una frase por plataforma

- **Linux** (PC, servidor, Raspberry Pi): la casa completa. Proceso
  largo, Telegram/cron 24/7, systemd si quieres, todas las
  arquitecturas. Es donde Chase vive mejor sin pedir permiso a nadie.
- **macOS** (Intel y Apple Silicon): la misma casa completa en tu
  Mac. Binario nativo por arquitectura; solo Gatekeeper pide un clic
  la primera vez.
- **Windows 10/11**: la misma casa completa en `chase.exe`. Solo
  SmartScreen avisa la primera vez porque el binario no lleva firma
  comercial; se verifica el SHA-256 y se ejecuta.
- **Android APK nativo**: Chase completo en el bolsillo, sin Termux
  ni servidor, con chat propio y secretos cifrados con Keystore. El
  límite no es Chase: es Android cuidando la batería (ver abajo).
- **Termux en Android**: el binario Linux/Android real corriendo en
  una terminal del teléfono. **Más libre que el APK** —archivos,
  procesos largos, herramientas del entorno Termux— a cambio de usar
  terminal y cuidar tú el wake-lock y la batería.

## Tabla: qué esperar en cada plataforma

| Capacidad | Linux | macOS | Windows | Android APK | Termux |
|---|---|---|---|---|---|
| Núcleo completo (router 0 tokens, memoria, notas, recordatorios, archivos, clima citado, web, cálculo) | Sí | Sí | Sí | Sí, mismo binario `libchase.so` | Sí, mismo binario |
| Lenguaje natural sin comandos que aprender | Sí (CLI/Telegram) | Sí | Sí | Sí, chat en la app | Sí, por CLI/Telegram |
| Proceso vivo 24/7 (Telegram, cron) | Sí, sin fricción | Sí, mientras el Mac esté despierto | Sí, mientras el PC esté encendido | Con servicio en primer plano visible; Android puede limitarlo (ver límites) | Sí con `termux-wake-lock` y sin optimización de batería; el fabricante aún puede matar |
| Archivos del dueño | Todo tu disco, con tu permiso | Todo tu disco, con tu permiso | Todo tu disco, con tu permiso | Solo el espacio privado de la app + el archivo que elijas con el selector del sistema | El espacio de Termux + almacenamiento compartido si das permiso |
| Secretos | Entorno o archivo 600 del instalador | Entorno o archivo 600 | Entorno / configuración local | Cifrados con Keystore de Android | Entorno o archivo 600 en Termux |
| Actualización | Binario nuevo de Releases + SHA-256 | Binario nuevo + SHA-256 | Binario nuevo + SHA-256 | APK nuevo (o Play, cuando exista ficha) | Binario nuevo + SHA-256 |
| Sin clave de modelo | Determinista + memoria, 0 tokens | Igual | Igual | Igual | Igual |
| GemBridge/Gemini opcional | Sí, si lo configuras | Sí | Sí | Sí, como encargo opcional | Sí |

Lectura honesta de la tabla: en escritorio y servidor Chase es un
agente residente sin correa; en el teléfono es un agente completo
pero **intermitente por diseño del sistema**, no por recorte nuestro.
Quien necesite presencia permanente (bot que nunca duerme, cron a la
hora exacta siempre) lo pone en un equipo encendido —un PC viejo, una
Raspberry Pi, un VPS— y usa el teléfono como puerta. Quien solo
necesite a Chase en el bolsillo, el APK basta y sobra.

## Escritorio y servidor: sin limitaciones heredadas de Android

Esto merece decirse en claro, porque es una decisión de diseño:
**las reglas de Android no se aplican al escritorio.** En Linux,
macOS y Windows Chase puede:

- Vivir como proceso largo (Telegram por long polling, scheduler,
  scheduler) sin servicio en primer plano, sin cuotas de
  6 horas y sin que el sistema lo mate por batería.
- Leer y escribir los archivos que el dueño le autorice en su disco,
  no solo una carpeta privada de app.
- Programar cron y recordatorios con la puntualidad de un equipo
  encendido, y registrarse como servicio del sistema (systemd en
  Linux; ver `deploy/`).
- Actualizarse reemplazando un binario verificado por SHA-256,
  cuando el dueño decida, sin tienda de por medio.

El binario Linux es 100 % estático (`CGO_ENABLED=0`, sin glibc ni
musl): el mismo archivo corre en Debian, Ubuntu, Fedora, Arch,
Alpine y demás distros de su arquitectura, y hay builds para amd64,
arm64, armv7, armv6, 386, riscv64, ppc64le y s390x, además de
paquetes `.deb`. En macOS hay binario Intel y Apple Silicon; en
Windows, `chase.exe` para Windows 10/11. Detalle y descargas:
[instalacion.md](instalacion.md).

Ejemplo de finca: el escritorio es la casa de la finca, con su
cuaderno, su archivo y la puerta abierta todo el día. Nadie le pone
a la casa las reglas del bolsillo.

## Android APK: poderoso, con los límites honestos de Android

El APK lleva el binario Go real de Chase embebido (`libchase.so`,
arm64-v8a) y la misma interfaz desktop adaptada a celular: chat,
configuración cifrada con Keystore, memoria cerebro, ledger,
recordatorios y cron en el almacenamiento privado de la app, sin
Termux y sin servidor. Requiere Android 8.0+ (API 26). Ver
[android.md](android.md).

Los límites, dichos de frente:

1. **Segundo plano con correa.** Android (Doze, App Standby, cuotas
   de jobs) y cada fabricante con su ahorro de batería pueden
   diferir o matar procesos. El servicio Telegram/cron del APK corre
   en primer plano con notificación visible, como exige el sistema,
   y aun así no es un reloj suizo: un trabajo atrasado se declara al
   volver, no se finge puntualidad.
2. **El tipo de servicio actual tiene tope.** El servicio en primer
   plano tipo `dataSync` tiene en Android 15+ un límite de 6 horas
   por 24 horas y no arranca desde el encendido del teléfono. Por
   eso **no prometemos un bot 24/7 solo desde el teléfono**; el
   rediseño de fondo (recordatorios con AlarmManager, trabajo
   diferible con WorkManager, servicio corto iniciado por el dueño)
   está descrito en [sistema-operativo-chase.md](sistema-operativo-chase.md).
3. **Alarmas exactas con permiso.** Un recordatorio a hora exacta
   puede exigir que el dueño conceda el permiso en ajustes; sin él,
   Chase degrada a alarma inexacta y lo dice.
4. **Sandbox manda.** Chase no ve los archivos de otras apps. Lo
   compartido entra por el selector del sistema, archivo a archivo.
   No pedimos acceso a todos los archivos, ni accesibilidad para
   automatizar otras apps, ni SMS, ni superposición: eso no es
   Chase, y Google Play además lo restringe o lo prohíbe para
   agentes autónomos.
5. **Actualización por versión estable.** Nada de código descargado
   ni autoactualización: las herramientas nuevas llegan con la
   versión firmada del APK (con SHA-256), no una a una. No se
   recompila ni redistribuye el APK por cada ajuste.

Nada de esto recorta el núcleo: en el teléfono Chase sigue
respondiendo lo frecuente a 0 tokens, recordando, anotando,
recordando a su hora cuando el sistema lo deja, leyendo enlaces y
archivos, citando el clima y calculando. Poderoso en el bolsillo;
intermitente solo donde Android manda.

## Termux: más libre que el APK, con terminal

Termux es la vía para quien quiere **el binario real con libertad de
terminal** en el teléfono: se instala Termux desde F-Droid, se baja
el binario Android ARM64 de Chase y corre nativo, sin root. Ver
[instalacion.md](instalacion.md).

Qué gana frente al APK:

- **Procesos largos a tu manera:** Telegram y cron corriendo en la
  sesión de Termux, con `termux-wake-lock` para que no duerma con la
  pantalla apagada (y desactivando la optimización de batería de
  Termux en ajustes).
- **Archivos y entorno abiertos:** el espacio de Termux es tuyo;
  con el permiso de almacenamiento compartido, Chase trabaja sobre
  carpetas visibles del teléfono, y convive con las herramientas
  que instales en Termux.
- **Mismo ritmo que escritorio:** binario nuevo cuando quieras,
  configuración por entorno/archivo 600, `chase setup` igual que en
  Linux.

Qué cuesta, también de frente:

- Es terminal: quien no quiere ver una pantalla negra, mejor el APK.
- La batería y el fabricante siguen mandando: wake-lock ayuda, pero
  algunas marcas matan Termux igual; presencia 24/7 garantizada
  sigue siendo trabajo de un equipo encendido.
- Los secretos no van en Keystore como en el APK: van por entorno o
  archivo 600 dentro de Termux, y cuidar el teléfono es cuidar eso.

En corto: APK para usar Chase como app; Termux para tener a Chase
como agente residente y libre en el teléfono. Los dos son el mismo
Chase; cambia la puerta y la correa.

## Cómo elegir, en lenguaje llano

- **«Quiero que Chase atienda siempre, aunque yo duerma»** → Linux
  en un equipo encendido (PC, Raspberry Pi o VPS). El teléfono, como
  puerta por Telegram.
- **«Quiero a Chase en mi computador de trabajo»** → macOS o Windows,
  binario de Releases y `chase setup`. Sin limitaciones de móvil.
- **«Quiero a Chase en el bolsillo, sin terminal»** → APK Android.
  Completo para el día a día; cron y bot con la correa de Android.
- **«Quiero libertad total en el teléfono y no me asusta la
  terminal»** → Termux. Más libre que el APK, mismo binario.

Y en todas: sin clave de modelo, Chase igual trabaja determinista y
desde su memoria a 0 tokens; con clave (OpenRouter recomendado o cualquier oficial/local
API compatible con OpenAI, con cadena de respaldo automática), el
modelo entra solo para la pregunta abierta, bajo presupuesto duro.
GemBridge/Gemini es opcional en todas y obligatorio en ninguna.

## Regla permanente: todas las plataformas, siempre (Lucas, 2026-12-18)

Cada versión nueva de Chase actualiza y verifica **todas** las
plataformas —Windows, Linux, macOS, Termux Android y APK Android—
además del servidor, con instaladores regenerados y verificados en
cada una. Ninguna plataforma queda atrás ni se declara lista sin su
prueba. Si una plataforma no se puede verificar en una tanda, se
declara con honestidad cuál falta y por qué, sin vender la versión
como completa. La compuerta vive en el workflow de release: sin
instalador de cada plataforma, la release no se publica como
completa.
