# Chase universal: USB, Termux y servidor

Chase es el mismo agente en todas partes: mismo binario Go, mismo cerebro
(Markdown tuyo) y misma configuración. Lo que cambia es **dónde corre** y
**qué copia escucha Telegram**.

## La regla de oro de Telegram

Un bot de Telegram solo puede ser escuchado por **un** proceso a la vez.
Si el servidor, la USB y Termux escuchan el mismo bot, Telegram responde
conflicto (409) y se pelean los mensajes. Por eso cada copia declara su rol:

- `CHASE_TELEGRAM_ROLE=active` — la única que escucha el bot (normalmente el servidor, siempre encendido).
- `CHASE_TELEGRAM_ROLE=standby` — copia en espera: comparte cerebro y sirve en terminal/desktop, pero **nunca** roba mensajes.
- `CHASE_TELEGRAM_ROLE=off` — Telegram apagado en esa copia.

Para pasar el control a otra copia: pon la actual en `standby`, reiníciala,
y pon la nueva en `active`. O crea un bot separado por copia en BotFather.

## Ver dónde corre tu Chase

```bash
chase instancia
```

Muestra nombre, tipo (usb/termux/server/desktop), rol Telegram, cerebro y
configuración, sin mostrar ninguna clave. Nombre propio opcional:
`CHASE_INSTANCE_NAME=servidor-casa`.

## Las tres rutas

### 1. Servidor (recomendado como activo 24/7)

Instalador de una línea, `chase setup`, y el servicio systemd de
`deploy/chase-telegram.service` con rol `active`. Es el que responde por
Telegram aunque tu PC y teléfono estén apagados.

### 2. Termux en Android

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
chase setup
chase instancia
```

El instalador detecta Termux y deja el binario listo. Si el servidor ya
escucha tu bot, deja Termux en `standby` y úsalo en terminal; si quieres
que el teléfono sea el activo, apaga primero el del servidor. Android
puede matar procesos en segundo plano: para 24/7 real, el servidor manda.

### 3. USB portable

Descarga `chase-usb-portable.zip` de la última release, descomprime en la
USB y abre el lanzador de tu sistema (ver [usb-portable.md](usb-portable.md)).
Configuración, cerebro y acceso Telegram viajan en la USB. El computador
anfitrión debe estar encendido y con internet; no hay autoejecución al
conectar, por seguridad de los sistemas operativos.

## Mismo cerebro en todas partes

Apunta cada copia al mismo cerebro sincronizado (Git privado, carpeta
sincronizada o la propia USB) con `CHASE_CEREBRO=/ruta/al/cerebro`, o deja
que la USB lo lleve consigo. Nunca subas `config/chase.env` a un repo:
contiene claves y el token del bot.
