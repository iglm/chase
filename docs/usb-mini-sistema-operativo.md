# Chase en USB como mini sistema operativo agente

[Español](usb-mini-sistema-operativo.md) · [English](usb-mini-sistema-operativo.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Hay dos formas de llevar Chase en una USB. No son lo mismo:

| Forma | Qué hace | Cuándo usarla |
|---|---|---|
| **USB portable** (`chase-usb-portable.zip`) | Corre dentro de Windows, Linux o macOS ya encendido. Doble clic al lanzador; config y cerebro quedan en la USB. | Uso diario en computadores conocidos. Guía: [usb-portable.md](usb-portable.md) |
| **USB mini sistema operativo** (`chaseusb.apkovl.tar.gz`) | El computador arranca desde la USB con Alpine Linux diskless mínimo en RAM y Chase aparece en la consola como agente. No instala nada en el disco interno. | Equipo sin sistema útil, rescate, kiosco agente o llevar tu Chase a una máquina x86_64 y encenderla con él. |

Chase sigue siendo Chase: binario Go único, cerebro Markdown tuyo,
herramientas locales primero, modelo solo cuando hace falta y frenos
para publicar, gastar, borrar o enviar a terceros. Alpine es solo la
cáscara mínima que enciende red, consola y persistencia; no convierte
a Chase en una distro pesada ni en un kernel propio.

## Qué trae el paquete

Cada release incluye `chaseusb.apkovl.tar.gz`, una capa (apkovl) para
Alpine diskless con:

- Chase Linux x86_64 en `/usr/local/bin/chase`.
- Arranque en consola: tty1 abre el chat de Chase; tty2/tty3 quedan
  como consolas de rescate.
- Red cableada por DHCP (`eth0`) al arrancar.
- Persistencia fuera de RAM: busca primero una partición etiquetada
  `CHASEDATA`; si no existe, usa una carpeta `ChaseUSB/` en la
  partición de arranque montada.
- Configuración y cerebro en esa persistencia:
  `config/chase.env` y `cerebro/`.
- Rol Telegram seguro por defecto: en modo chat queda `standby`, para
  no robar mensajes al Chase del servidor. Solo el modo `telegram`
  explícito se vuelve el único escuchante activo del bot.

## Preparar la USB arrancable

Necesitas una USB de 2 GB o más; 8 GB o más si guardarás documentos.
**Prepararla borra su contenido.** Haz respaldo antes.

1. Descarga la imagen **standard x86_64** de Alpine Linux desde su
   sitio oficial y verifica su checksum publicado.
2. Crea el medio arrancable personalizable de Alpine en una partición
   FAT32 de la USB. La ruta oficial es `setup-bootable` desde Alpine;
   también puedes grabar la ISO con una herramienta de USB arrancable
   y luego usar una segunda partición persistente.
3. Copia `chaseusb.apkovl.tar.gz` de la release de Chase a la raíz de
   la partición de arranque. El nombre importa: el hostname del mini
   sistema es `chaseusb`.
4. Crea la persistencia, una de estas dos:
   - Recomendado: segunda partición etiquetada exactamente
     `CHASEDATA`, en ext4 si solo la usará este sistema o exFAT si
     también quieres leerla desde Windows/macOS.
   - Simple: carpeta `ChaseUSB/` en la partición de arranque, con
     subcarpetas `config/` y `cerebro/` si quieres prepararlas antes.
5. Arranca el computador desde la USB (menú de arranque UEFI/BIOS).
   Si Secure Boot bloquea el medio, usa el menú de arranque del
   fabricante o desactiva Secure Boot solo si entiendes el riesgo en
   ese equipo.
6. Primera vez: Chase abre `setup` en consola y guarda la
   configuración en la USB. Elige proveedor/modelo y, si quieres,
   Telegram con un bot propio. No pegues claves en chats ni repos.

## Modos de arranque

El archivo `chase-usb-mode.txt` en la persistencia decide el modo.
Si no existe, se crea con `chat`.

| Modo | Resultado |
|---|---|
| `chat` | Consola principal con Chase. Telegram en espera. |
| `telegram` | Chase escucha el bot como instancia activa única. Úsalo solo si el servidor/PC no está escuchando el mismo bot. |
| `desktop` | Interfaz local de Chase. En consola sin navegador puede no abrir ventana; el chat es la ruta confiable del mini sistema. |
| `scheduler` | Solo programador seguro de tareas. |
| `shell` | Consola de rescate para mantenimiento. |

Para cambiarlo, edita ese archivo desde otro computador o desde la
consola de rescate y reinicia.

## Actualizar sin perder memoria

Descarga el nuevo `chaseusb.apkovl.tar.gz`, reemplaza el anterior en
la partición de arranque y conserva `CHASEDATA` o `ChaseUSB/`. Tu
configuración, cerebro, ledger y modo quedan intactos. Verifica
siempre el SHA-256 publicado en la release.

## Límites honestos

- Hoy es **x86_64** (PC Intel/AMD). ARM, Raspberry Pi y Apple Silicon
  arrancando desde USB quedan fuera de este paquete.
- Red cableada es la ruta confiable. Wi-Fi depende del chip, firmware
  y configuración `wpa_supplicant`; no se promete en cualquier portátil.
- No hay autoejecución al conectar en Windows/macOS/Linux: eso lo
  bloquean los sistemas por seguridad. La forma portable exige abrir
  el lanzador; la forma mini sistema exige arrancar desde la USB.
- La USB contiene claves en `config/chase.env`. Trátala como llave:
  respaldo cifrado, no compartirla y, si se pierde, revocar token de
  Telegram y rotar claves API. FAT32/exFAT no dan permisos Unix reales.
- El disco interno no se toca por defecto. Las manos locales de Chase
  siguen pidiendo confirmación para acciones consecuentes.

## Verificación de esta capa

La capa se prueba sin hardware con `portable-os/test-usb-os.sh`:
modo chat en `standby`, modo telegram en `active`, persistencia
simulada y contenido del apkovl. La prueba que falta antes de
prometerlo en un equipo concreto es arrancar una USB real en ese
equipo y confirmar red, consola y persistencia tras reiniciar.
