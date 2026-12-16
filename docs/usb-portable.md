# Chase portable en memoria USB

Sí: Chase puede viajar en una USB y ser manejado por Telegram desde tu teléfono. El computador donde conectes la USB hace el trabajo; Telegram es el control remoto. Ese computador debe permanecer encendido, con internet y con Chase abierto. Si se apaga, se duerme o retiras la USB, el bot deja de responder.

## Descargar y preparar

1. Descarga `chase-usb-portable.zip` desde la última release de Chase.
2. Descomprime **todo el contenido** en la raíz de la USB o en una carpeta `ChaseUSB`.
3. No muevas los binarios fuera de esa carpeta: el archivo `chase-portable.txt` le dice a Chase que guarde configuración, cerebro, ledger y acceso Telegram dentro de la USB, no en el computador anfitrión.

La USB puede estar en exFAT para funcionar en Windows, macOS y Linux. Una memoria de 1 GB basta para Chase; deja más espacio si guardarás documentos o modelos locales.

## Primera vez y uso por Telegram

- **Windows:** doble clic en `Chase-Telegram-Windows.bat`.
- **Linux:** ejecuta `Chase-Telegram-Linux.sh`.
- **macOS:** doble clic en `Chase-Telegram-macOS.command`. Si Gatekeeper bloquea el binario sin firmar, ábrelo una vez con clic derecho → Abrir, solo si descargaste el paquete oficial y verificaste `SHA256SUMS.txt`.

La primera vez se abre `chase setup`. Elige proveedor/modelo, activa Telegram con un bot propio de BotFather y registra tu ID como dueño. Después el lanzador inicia `chase -telegram`; deja esa ventana abierta y escribe al bot desde tu teléfono.

En usos siguientes basta conectar la USB y abrir el mismo lanzador. No hay instalación en el computador anfitrión.

## Desktop sin Telegram

Usa `Chase-Desktop-Windows.bat`, `Chase-Desktop-Linux.sh` o `Chase-Desktop-macOS.command`. Abre la interfaz local en ese computador y usa el mismo cerebro de la USB.

## Límites reales

- **No se autoejecuta solo al conectar.** Windows, macOS y Linux bloquean el autorun de programas desde USB por seguridad. Hay que abrir el lanzador una vez en cada computador.
- **Un solo Chase por bot.** Si el mismo bot ya corre en tu servidor o PC, Telegram dará conflicto de polling. Apaga la otra instancia o crea un bot separado para la USB.
- **No convierte cualquier aparato en servidor.** Funciona en Windows x64, Linux x64/ARM64 y macOS Intel/Apple Silicon incluidos en el paquete. Android/iOS no ejecutan programas desde una USB como un PC; ahí usa la APK o maneja por Telegram el Chase que corre en el computador anfitrión.
- **Manos locales con permiso.** Chase puede trabajar con archivos autorizados del computador anfitrión según sus reglas de confirmación; su memoria y configuración siguen en la USB.
- **Actualización:** `/update` actualiza el binario de la plataforma en uso. Para renovar todos los sistemas, descarga el nuevo `chase-usb-portable.zip` y reemplaza `bin/` y lanzadores, conservando `config/` y `cerebro/`.

## Seguridad de la USB

`config/chase.env` contiene claves API y el token del bot. exFAT no ofrece permisos Unix `0600` reales. Trata la USB como una llave: no la compartas, haz respaldo cifrado de `config/` y `cerebro/`, y considera cifrar toda la memoria con BitLocker To Go, VeraCrypt o el cifrado del sistema. Si se pierde, revoca el token en BotFather y rota las claves API.

Antes de retirar la memoria, detén Chase con `Ctrl+C` y expulsa la USB desde el sistema operativo.

Swap en la USB: ver [swap-usb.md](swap-usb.md) — colchón de emergencia, no RAM; Chase solo no lo necesita.

¿Quieres que el computador arranque desde la USB como mini sistema operativo agente? Ver [usb-mini-sistema-operativo.md](usb-mini-sistema-operativo.md).
