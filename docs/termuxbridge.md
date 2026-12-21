# termuxbridge: Widget, Tasker y Boot para Chase

Chase en Termux no solo usa Termux:API. Los complementos oficiales
amplían su radio: **Termux:Widget** pone acciones de un toque en la
pantalla de inicio, **Termux:Tasker** conecta eventos de Android
(Bluetooth del carro, cargador, zona) con scripts de Chase, y
**Termux:Boot** lo despierta al encender el teléfono. Float, X11,
services, backup y sshd se detectan y se declaran; sin root ni
proot para el núcleo.

## Contraste con la instalación real

El paquete original proponía binarios `termux-widget-run` y
`termux-tasker-emit` marcados [por verificar]. Contrastados contra
la documentación oficial de termux-widget y termux-tasker: **esos
binarios no existen**. El mecanismo real es por archivos, y así
quedó implementado en `internal/termuxbridge`:

| Canal | Carpeta real que el complemento descubre |
|---|---|
| Widget | `~/.shortcuts` (primer plano), `~/.shortcuts/tasks` (fondo) |
| Tasker | `~/.termux/tasker` |
| Boot | `~/.termux/boot` |

Emitir un evento *hacia* Tasker solo ocurre si el dueño configura
su propio envoltorio en `CHASE_TASKER_EMIT`; sin él, Chase declara
la ausencia en vez de inventar un binario.

## Protocolo estructurado

Toda invocación entra por `Bridge.Invocar` con una `Solicitud`
(canal, target, args, clave de idempotencia opcional) y sale con
un `Result` cuyo estado es uno de cuatro: `exito`, `fallo`,
`timeout` o `rechazado`. Concurrencia por canal (Widget no bloquea
a Tasker), timeout estricto, salida acotada a 64 KiB, idempotencia
por clave durante 10 minutos y auditoría NDJSON con rotación
(1 MiB, 3 copias) sin contenido ni secretos.

## Cancelación por grupo de procesos

Un comando colgado puede dejar nietos huérfanos gastando batería.
`internal/procgroup` pone cada subproceso en su propio grupo
(`Setpgid` en Unix/Termux, `CREATE_NEW_PROCESS_GROUP` en Windows);
al vencer el contexto va SIGTERM al grupo entero, gracia de 2 s y
SIGKILL. La prueba `TestNietoHuerfanoMuereConElGrupo` lo verifica
con un `sleep` nieto real.

## Frenos: qué salió y qué quedó

Orden de Lucas (2026-12-21): «si esos frenos limitan a Chase,
quitalos». Salieron el límite de tasa por canal, el límite de
SMS/llamadas por hora y la confirmación extra para Boot/Tasker.
Quedan solo los brakes irreversibles que él ya ordenó:
confirmación exacta del dueño antes de SMS y llamada, y secretos
que nunca viajan a la nube ni quedan en scriptlets (el puente
rechaza instalar un scriptlet con una clave evidente, y el
enmascarador local oculta credenciales antes de salir al
proveedor).

## Paquete de estabilización (Gemini) y poderes Termux

Contrastado contra el árbol vigente, sin rehacer lo existente:
el cortacircuitos nube→local y el planificador persistente ya
existían y se verificaron; entraron el freno determinista con
auditoría en Termux:API, la cola serializada con salida acotada,
el enmascarador de secretos cableado antes del proveedor, el
doctor con complementos detectados y los poderes poco explotados
en el catálogo (diálogo nativo, abrir URL, fondo de pantalla,
infrarrojo, keystore solo listar, NFC escribir y USB con freno,
celdas y escaneo wifi ya presentes).

## Activación en el teléfono

Instala Termux, Termux:API, Termux:Widget, Termux:Boot y
Termux:Tasker desde la misma fuente (F-Droid; mezclar fuentes
rompe la firma). En Chase di «accesos termux» para ver qué
complementos detecta y «crea acceso de estado» para dejar el
scriptlet de Widget de un toque.
