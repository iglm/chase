# Chase en Termux en un OPPO Reno7 (ColorOS): instalación, arranque y limpieza segura

[Español](termux-reno7-coloros.md) · [English](termux-reno7-coloros.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## Instalar (idempotente, arm64, SHA-256 verificado)

1. Instala Termux desde F-Droid (no la versión vieja de Play Store).
2. En Termux, un solo comando:

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh | sh
chase setup
```

El instalador solo acepta arm64, instala únicamente las
dependencias que falten (`curl`, `tar`, `coreutils`), resuelve la
última release una sola vez y verifica el SHA-256 de
`chase-termux-android-arm64.tar.gz` contra el `SHA256SUMS.txt` de
esa misma release: sin checksum válido no instala nada, y si algo
falla, el Chase anterior queda intacto. Es **idempotente**:
correrlo otra vez con la misma versión no re-descarga ni toca el
binario (queda un marcador tag+SHA-256 en
`~/.local/share/chase/.termux-instalado`), y sin red conserva el
Chase ya instalado. Forzar reinstalación:
`CHASE_TERMUX_FORCE=1` delante del comando.

## Arranque con wake-lock y límites de celular

```bash
chase-arranque            # chat, vivo con la pantalla apagada
chase-arranque -scheduler # trabajos programados
chase-arranque -telegram  # bot de Telegram, si lo configuraste
```

`chase-arranque` (lo deja el instalador) pide
`termux-wake-lock`, exporta límites de celular —
`CHASE_WASM_PERFIL=celular` (plásmidos Wasm: 4 MiB de memoria,
2 s por llamada, 1 MiB de entrada, 64 KiB de salida, frente a
16 MiB/5 s/16 MiB en escritorio), `GOMEMLIMIT=384MiB` y
`GOGC=50`, respetando valores que tú ya hayas puesto — y suelta
el wake-lock al salir, también con Ctrl-C. Dentro de Termux el
perfil Wasm celular se activa solo aunque arranques `chase` a
secas; ajuste fino acotado con `CHASE_WASM_MEMORIA_PAGINAS`,
`CHASE_WASM_TIMEOUT_MS`, `CHASE_WASM_ENTRADA_BYTES` y
`CHASE_WASM_SALIDA_BYTES`.

Arranque al encender el teléfono (opcional): instala Termux:Boot
desde F-Droid, ábrelo una vez y reinstala con
`CHASE_TERMUX_BOOT=1` delante del comando de arriba; queda
`~/.termux/boot/chase.sh` lanzando el scheduler con wake-lock
(edítalo a `-telegram` si tu Chase es bot).

## ColorOS: que no mate a Termux

Los nombres exactos varían según tu versión de ColorOS:

1. Mantén presionado el icono de Termux → **Información de la
   app** → **Uso de batería** → permite la actividad en segundo
   plano / sin restricción.
2. **Ajustes → Aplicaciones → Inicio automático** → activa
   Termux.
3. Excluye Termux del ahorro de batería si ColorOS lo ofrece.
4. En apps recientes, bloquea Termux con el **candado** y no
   uses «limpiar todo» deslizándola: eso la mata aunque tenga
   wake-lock.

Honesto: aun con todo esto, ColorOS puede matar Termux en
segundo plano. Presencia 24/7 garantizada sigue siendo un equipo
encendido en casa (PC, Raspberry o servidor); el Reno7 es un
gran Chase de bolsillo, no una promesa de servidor.

## Diagnóstico y limpieza segura del Reno7 (paso a paso)

En el chat de Chase basta decirlo natural —«mi Reno7 está
lento», «limpieza segura para mi reno 7 paso a paso», «se me
llena el almacenamiento del Reno7», «Chase se muere en Termux,
ColorOS lo mata»— y Chase entrega esta misma guía a 0 tokens.
Chase no borra nada de tu teléfono por su cuenta: te guía y tú
confirmas cada borrado.

**Diagnóstico primero (sin borrar nada):**

1. Ajustes → Almacenamiento: espacio libre y categoría que más
   ocupa. Meta sana: 10–15 % libre.
2. Ajustes → Batería: app que más gastó en 24 h; si una que casi
   no usas va primera, es la sospechosa.
3. ¿Se calienta sin jugar ni cargar? Versión de ColorOS en
   Ajustes → Acerca del dispositivo.

**Limpieza segura, en orden:**

1. Respaldo verificado primero (abre una foto desde la nube o el
   PC) antes de borrar copias locales.
2. Papeleras de Fotos y Archivos; Descargas e instaladores
   `.apk` repetidos, revisando uno a uno.
3. WhatsApp → Ajustes → Almacenamiento y datos → Administrar
   almacenamiento: videos grandes de los chats que más pesan,
   sin borrar chats enteros sin revisar.
4. Desinstala apps sin uso; en apps grandes que sí usas,
   «Borrar caché». **Caché sí, «Borrar datos» no** (cierra
   sesión y puede perder archivos locales).
5. Nada de apps «limpiadoras» ni aceleradores de RAM, y no
   borres carpetas `Android/data` a mano.
6. Reinicia, actualiza ColorOS y apps, y vuelve a medir.

**Batería y calor:** brillo automático y apagado de pantalla
corto; app que gasta sin uso se actualiza, se restringe o sale;
cargando con calor, fuera la funda y nada de cargar bajo la
almohada. Batería hinchada, olor raro o apagones con carga: deja
de cargarlo y ve a servicio técnico.
