# Chase.apk cableada a Termux

[Español](apk-termux.md) · [English](apk-termux.en.md)

Chase.apk y Chase en Termux ya no son dos islas: la APK usa las
capacidades de Termux:API (cámara, GPS, sensores, SMS con freno,
llamada con freno, contactos, portapapeles, voz, linterna,
batería, Wi-Fi, huella y las demás del catálogo) en palabras
ordinarias, igual que dentro de Termux: «toma una foto»,
«¿dónde estoy?», «termux estado».


> **Probado en teléfono real (0.43, 2026-12-21):** el dueño instaló el APK 0.43 en su OPPO Reno7, la APK importó su configuración Gemini de Termux al conceder el permiso y entró con modelo; confirmado por él: «sirvió». La APK sirve con y sin Termux, y el botón «Importar configuración de Termux» declara qué importó o qué eslabón faltó.

## Cómo funciona (sin destruir la app)

Cambios aditivos y reversibles sobre la app existente; nada se
reescribió. La APK no puede ejecutar binarios del sandbox de
Termux, así que usa el intent oficial `RUN_COMMAND` de Termux:

1. El binario Go embebido en la APK pide a su capa Java por
   loopback (127.0.0.1) con token de sesión que rota.
2. Java valida contra una allowlist cerrada de binarios
   `termux-*` y dispara el intent a `RunCommandService`.
3. Termux ejecuta en su contexto y devuelve stdout, stderr y
   código por `PendingIntent`; Chase responde en el chat.

SMS y llamada conservan el freno: primero se muestra el texto o
número exacto y solo la confirmación del dueño ejecuta; los
reintentos tras un corte no duplican (clave de idempotencia).
Cada intento queda en auditoría NDJSON local con rotación
(binario, decisión, duración; nunca textos ni secretos),
compartible como evidencia desde el panel.

En la interfaz, sección **En este teléfono → 📱 Termux**: panel
nativo ligero con tablero doctor (semáforos de Termux,
Termux:API, permiso, firmas compatibles y puente), pedir
permiso, importar la configuración de Termux, abrir Termux, modo
campo, rotar token, compartir auditoría y **modo pánico** (apaga
el puente al instante).

## Activación (una sola vez, casi todo automático)

Desde la 0.42/0.43 ya no activas el puente a mano: el instalador
de Termux y Chase corriendo en Termux escriben
`allow-external-apps=true` solos (idempotente y reversible), y la
APK pide el permiso de comandos al abrir si Termux está instalado
y no tiene configuración propia. Al concederlo, importa tu
configuración de Termux (cualquier proveedor del catálogo, con su
fallback, cifrada en el Keystore y sin pisar una configuración
propia de la APK) y reinicia el binario; cada apertura sin
configuración propia y con el permiso ya concedido importa sola
antes de arrancar y declara el resultado. El botón **«Importar
configuración de Termux»** (panel 📱 Termux, «Configurar Chase» y
pantalla de arranque) repite la importación cuando quieras y dice
qué importó o qué eslabón faltó, sin mostrar secretos.

Lo único que queda en tus manos:

1. Instala Termux y Termux:API desde F-Droid (misma fuente;
   mezclar Play Store con F-Droid rompe la firma) y, en Termux,
   `pkg install termux-api` con Chase instalado ahí (`/update`
   lo actualiza; tras la primera actualización, cierra Termux por
   completo y vuelve a abrirlo una vez para que el puente tome).
2. Abre la APK y concede el permiso «Ejecutar comandos en el
   entorno de Termux» cuando lo pida (solo a Chase).
3. Ajustes → Apps → Termux:API → Permisos: uno a uno los que
   quieras usar (cámara, ubicación, SMS…).
4. ColorOS/Reno7: Ajustes → Batería → Termux y Chase →
   «Permitir actividad en segundo plano» e «Inicio automático».
5. En Chase.apk toca **📱 Termux** y luego dile «termux estado»:
   los semáforos confirman qué quedó vivo.

Sin Termux la APK sirve igual: la interfaz abre, lo determinista
responde a cero tokens y la configuración se hace adentro, en
«Configurar Chase».

Foto y audio recogidos vía APK quedan en
`Download/Chase-campo` (almacenamiento compartido: Termux no
puede escribir en el sandbox privado de la APK). Cámara y
micrófono pueden exigir Termux visible en pantalla. El trabajo
persistente de Termux se programa desde Chase en Termux; en la
APK ya existe Telegram/cron propio.

Reversible: quita el permiso RUN_COMMAND, pon
`allow-external-apps=false` o activa el modo pánico, y el
puente se apaga sin tocar la app.

Autor: Lucas Mateo Tabares Franco · Licencia MIT
