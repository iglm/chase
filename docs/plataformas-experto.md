# Chase experto en todas las plataformas

[Español](plataformas-experto.md) · [English](plataformas-experto.en.md) ·
[Experto en Termux](termux-experto.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase no es experto solo en Termux: es experto en **la
plataforma donde vive** — Windows, macOS, Linux, Android
(app y Termux), ChaseOS en USB, Raspberry Pi y servidores, e
iPhone como PWA. En cada una la promesa es la misma: que el
equipo **se sienta como nuevo** y que Chase siga vivo sin
estorbar, con la misma disciplina: capa cero de seguridad,
auditoría solo lectura primero, medición antes y después, y
todo cambio reversible y confirmado.

## El doctor: `chase plataforma`

Desde la **versión 0.01** de la serie nueva, un solo comando audita la
plataforma donde corre Chase, sin cambiar nada:

```bash
chase plataforma    # en Android/Termux, alias: chase termux
```

Reporta, ordenado por impacto y riesgo, con la reversa de cada
recomendación: sistema y arquitectura, versión de Chase y
canal de actualización, espacio libre, memoria y presión de
memoria, batería y energía (si aplica), red y DNS, permisos y
ubicación del binario y del `PATH`, arranque automático y
asesinos de segundo plano, respaldo y estado de la
configuración y el cerebro. Lo que no puede comprobar en esa
plataforma lo declara como no comprobado; no lo supone. Con un
En un Chase anterior a la serie nueva el comando no existe: actualiza con
`/update` o reinstala, y vuelve a correrlo.

Tu primer éxito en cualquier plataforma es el mismo: instalar,
correr `chase plataforma`, leer la auditoría y recién después
`chase setup`. En Termux el instalador corre esa auditoría
solo lectura automáticamente si el comando existe; guía
completa en [termux-experto.md](termux-experto.md).

## Capa cero, igual en todas partes

1. **Auditoría solo lectura antes que cualquier cambio.**
2. **Respaldo verificado** (abrir un archivo desde el respaldo)
   antes de borrar o mover copias locales.
3. **Descarga verificada:** SHA-256 contra el `SHA256SUMS.txt`
   de la misma release. Sin checksum válido no se instala, y
   un aviso de SmartScreen o Gatekeeper se resuelve verificando
   el checksum y el origen, nunca desactivando el antivirus ni
   la protección del sistema.
4. **Mínimo privilegio:** Chase corre como tu usuario, sin
   administrador ni `sudo` para el uso diario; si un paso pide
   elevación, la auditoría dice para qué y qué toca.
5. **Reversible y confirmado:** cada ajuste declara su inverso
   antes de aplicarse; lo destructivo o consecuente pide tu
   confirmación explícita. Nada de «optimizadores» de terceros,
   limpiadores de registro ni aceleradores de RAM.
6. **Parada por hardware:** batería hinchada, calor sin uso,
   disco con errores o apagones son taller, no software. Se
   declara y se para.

## Medición antes y después

La promesa «se siente como nuevo» se comprueba igual en un PC
que en un teléfono: línea base antes, mismos indicadores
24–48 horas después, en uso parecido. Indicadores mínimos por
plataforma: espacio libre (meta orientativa 10–15 % libre),
tiempo de apertura de tu app o tarea más usada (cronómetro, 3
veces, la del medio), memoria libre bajo tu carga típica,
drenaje de batería en reposo y con pantalla donde aplique, y
si Chase responde tras una hora sin tocar el equipo. Si una
cifra empeora, ese cambio se revierte y se anota.

## Experto por plataforma

### Windows 10/11

- Instalación por PowerShell o zip de Releases; `chase` en el
  `PATH` de tu usuario y acceso directo en el Escritorio. Si
  PowerShell estaba abierto, ciérralo y abre uno nuevo.
- SmartScreen: «Más información» → «Ejecutar de todas formas»
  **solo** tras verificar el SHA-256 y que bajó de la release
  oficial. Nunca desactivar Defender para instalar.
- Que siga vivo: suspensión e hibernación apagan también a
  Chase; para presencia continua, energía «nunca suspender»
  enchufado o un equipo dedicado. El inicio automático se hace
  con una tarea programada de tu usuario, declarada y
  reversible, no con servicios ocultos.
- Lentitud típica: disco casi lleno, inicio cargado de apps,
  Windows Update a medias y antivirus de terceros duplicado.
  Se mide, se desactiva del inicio lo que no usas (reversible
  desde el Administrador de tareas) y se vuelve a medir.
  Nada de limpiadores de registro.

### macOS (Intel y Apple Silicon)

- Instalador por terminal o tarball de tu arquitectura;
  Gatekeeper se resuelve con clic derecho → Abrir solo tras
  verificar checksum y origen. No desactivar Gatekeeper ni SIP.
- Que siga vivo: `caffeinate` o Ajustes → Batería/Energía para
  que no duerma enchufado si quieres presencia; el arranque al
  iniciar sesión va como ítem de inicio visible y reversible.
- Lentitud típica: disco lleno, ítems de inicio olvidados,
  indexación de Spotlight tras una actualización y apps
  Intel corriendo en Rosetta. Se mide con Monitor de
  Actividad antes de tocar nada.

### Linux (PC, servidor, Raspberry Pi)

- Binario estático: el mismo Chase corre en Debian, Ubuntu,
  Fedora, Arch, Alpine y derivados, en amd64, arm64, armv7,
  armv6, 386, riscv64, ppc64le y s390x; paquetes `.deb` donde
  aplican. Instalación en `~/.local/bin` con acceso directo de
  escritorio cuando hay escritorio.
- Que siga vivo: servicio de usuario de systemd
  (`systemctl --user`) con `loginctl enable-linger` en
  servidores y Raspberry, declarado y reversible; en portátiles,
  revisar la suspensión al cerrar la tapa antes de culpar a
  Chase.
- Lentitud típica: disco lleno (logs y cachés de paquetes),
  memoria sin margen con swap en disco lento, y servicios de
  inicio que ya nadie usa. Se mide con `df`, `free` y
  `systemd-analyze blame` antes de desactivar nada, y cada
  servicio desactivado se anota con su inverso.
- En Raspberry y placas ARM: tarjeta SD sana y fuente de poder
  suficiente valen más que cualquier ajuste; una SD agotada se
  declara, no se «optimiza».

### Android: app y Termux

- Dos caminos, un mismo Chase: la **app Android** cuando esté
  publicada en Releases, o **Termux** nativo arm64 sin root y
  sin proot, Android 11 a 15, Samsung, Xiaomi, Motorola, OPPO,
  Realme, Vivo y Pixel.
- El enemigo es el asesino de segundo plano de cada marca:
  batería sin restricción para Termux/Chase, inicio automático
  permitido y candado en Recientes. Tabla por marca, medición
  y reversa en [termux-experto.md](termux-experto.md); app en
  [android.md](android.md).
- Debloat solo opcional, reversible y tras compuerta de
  respaldo e inventario: [debloat-seguro.md](debloat-seguro.md).

### ChaseOS y USB

- **USB portable:** Chase viaja en la memoria y corre en el PC
  anfitrión (Windows, Linux, macOS) sin instalarse; el
  anfitrión debe quedar encendido y no hay autoejecución al
  conectar, por seguridad de los tres sistemas. Trata la USB
  como una llave: lleva tus claves. Guía:
  [usb-portable.md](usb-portable.md).
- **ChaseOS (mini sistema en USB):** arranca un PC x86_64
  desde la USB con un sistema mínimo y Chase en consola.
  Estado honesto: validado en máquina virtual; el arranque en
  hardware real se declara como pendiente hasta probarlo en
  cada equipo, y la auditoría lo dice en vez de suponerlo.
  Guía: [usb-mini-sistema-operativo.md](usb-mini-sistema-operativo.md).

### iPhone (PWA)

- Sin tienda: Safari → Compartir → Añadir a pantalla de inicio.
  Es una ventana al Chase que corre en tu PC, servidor o
  teléfono Android; si ese equipo duerme, la PWA no responde, y
  eso se declara en vez de disimularse. Guía:
  [pwa-iphone.md](pwa-iphone.md).

## Actualizar y revertir, en todas

- Actualizar: `/update` dentro del chat, con SHA-256 verificado
  y respaldo de la versión anterior; sin checksum, no instala.
- Revertir en Termux: `sh scripts/termux.sh revertir` vuelve a
  `~/.local/share/chase/chase.anterior`, conservando
  configuración y cerebro. En las demás plataformas la reversa
  es reinstalar el paquete de la release anterior verificando
  su checksum, o restaurar el binario respaldado por
  `/update`; la auditoría indica cuál aplica en tu equipo.
- Desinstalar conserva configuración y cerebro salvo que pidas
  el borrado completo de forma explícita.

## Honestidad de prueba

Cada plataforma declara su estado de prueba en la auditoría:
probado en equipo real, probado en máquina virtual o no
probado todavía. En particular, el paquete Termux experto
**no está probado en un OPPO Reno7 real**, y ChaseOS está
validado en máquina virtual con hardware real pendiente. Lo no
probado se marca como tal; nunca se anuncia como hecho.

Instalación por plataforma: [instalacion.md](instalacion.md) ·
Termux experto: [termux-experto.md](termux-experto.md)
