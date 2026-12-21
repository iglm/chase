# Modo campo híbrido offline con Termux

Chase en campo sin internet sigue trabajando, y con señal usa
la nube sin perder el hilo. Decisión local-primero:
determinista a 0 tokens → modelo local sin señal → nube cuando
haya señal. Si la nube falla, cae al campo local con el
contexto de la sesión y los fragmentos de tu biblioteca local,
en vez de degradar sin hilo.

## En palabras ordinarias

- «modo campo híbrido»: semáforos de señal, nube, modelo local,
  Termux, cola offline y biblioteca, con checklist Reno7.
- «nota de campo: …» y «gps de campo: lat,lon»: entran a la
  cola offline idempotente por huella; la misma captura dos
  veces es una.
- «destino sync: <carpeta>»: al volver la señal la cola se
  entrega sola, sin duplicar ni sobrescribir originales.
- «capa termux extra»: catálogo honesto de share, carpeta
  puente inbox/outbox, política de batería y el resto.

## Autosuficiente sin APK

El núcleo en Termux no depende de la APK: la UI es cliente
enchufable opcional. `ui_bridge` nace apagado
(`CHASE_UI_BRIDGE=1` lo enciende) y el panel local también
(`CHASE_PANEL_LOCAL=1`). Sin UI, todo degrada limpio.

## Aprobaciones

La cola local es la fuente de verdad para SMS, llamadas y
acciones irreversibles. Cada aprobación se consume atómica un
solo uso, anti-replay por target+digest: en carrera gana una.
La notificación Termux avisa pero nunca aprueba sola.

- CLI: `chase approvals list|approve|reject|inspect <id>|prune`
- Chat (solo dueño): «aprobaciones», «aprueba <id>»,
  «rechaza <id>».
- Auditoría NDJSON de cada transición, sin textos ni secretos.
- Prune seguro: solo terminales viejas; pendientes intactas.

## Shareinbox seguro

La carpeta puente `inbox/` recibe share intent, url-opener y
file-editor. Solo extensiones de datos, tope de tamaño, nada se
ejecuta de lo recibido. Un texto con patrón de credencial va a
`cuarentena/` y la auditoría NDJSON guarda solo huella y
motivo, nunca el secreto.

## Guía Reno7

1. Termux y Termux:API desde F-Droid (misma fuente).
2. Con señal, dile a Chase «descárgalo» para el modelo local
   recomendado por tu RAM: descarga única, luego offline.
3. Permisos uno a uno; batería sin restricción para Termux en
   ColorOS.
4. En campo: «modo campo híbrido», captura nota/GPS/foto/audio;
   al volver la señal sincroniza solo.

Honesto: falta tu prueba real en el Reno7 sin señal.

## Arranque en Termux

Script de arranque en `~/.termux/boot/chase.sh` (Termux:Boot):
`termux-wake-lock`, doctor de estado, lockfile para no duplicar
instancias y `chase daemon` en segundo plano. Sin wake-lock
Android puede matar el proceso; el doctor lo declara.

## Celular viejo, todas las ideas contrastadas

Las ideas de celular viejo entran por el mismo contrato:
zero-token primero, modelo diminuto offline, cola diferida,
compactación, política de energía y proveedores genéricos del
catálogo vivo completo —sin nombres fijos— con degradación
honesta de lo que el hardware no dé. Nada se destruye: cambios
aditivos y reversibles sobre la app y el proyecto.

Housekeeping: prune seguro de aprobaciones terminales, rotación
de auditoría y limpieza acotada aprobada. Atajos de widget:
«crea acceso de estado» deja scriptlet de un toque; nota, GPS y
modo campo híbrido se disparan en palabras ordinarias.

Scripts stop/status en Termux: `chase status` y `/status` dan
el estado real; `/restart` reinicia de verdad y avisa al volver;
parada limpia con lockfile y wake-lock liberado.

## Todas las superficies, no solo Termux

Todo esto aplica a computadoras y a todo el sistema Chase:
Linux, Windows, macOS, servidor, desktop, APK, Xbox y Termux
comparten la misma decisión híbrida, cola offline, aprobaciones
atómicas, telemetría, diff-audit y router genérico sobre el
catálogo vivo. Termux es una superficie más, no la única.

Panel WebUI: el desktop existente es la puerta visual única de
todo el sistema —mismo panel en computadora, APK y servidor—
con botones 🌱 Campo híbrido y ✅ Aprobaciones aditivos, sin
destruir ni duplicar la interfaz.

## Panel local `chase webui` (todo el sistema)

`chase webui [127.0.0.1:8080]` sirve la puerta visual ligera en
computadora, servidor y Termux: semáforo/doctor, selector de
perfil persistido (`profile_override` en el cerebro; `auto` lo
borra), consumo con filtros y diff-audit acotado a 8 MiB, todo
reutilizando campohibrido sin duplicar el desktop completo.
Solo escucha en loopback y rechaza Host ajenos. Ningún perfil
bloquea proveedores: el router sigue genérico sobre el catálogo
vivo completo. Atajo Termux:Widget en
`scripts/termux-shortcuts/abrir-chase.sh` (copiar a
`~/.shortcuts/`, `chmod +x`): levanta el panel si no corre y
abre el navegador.

Vistas con profundidad real: `/chat` (agente completo), `/diff`, `/approvals`, `/maintenance` y `/start`; lanzadores en `scripts/termux-shortcuts/abrir-chase.sh` y `scripts/chase-panel.desktop`. Tres botones no: cada tarjeta abre trabajo de verdad.
