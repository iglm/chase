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
permiso, abrir Termux, modo campo, rotar token, compartir
auditoría y **modo pánico** (apaga el puente al instante).

## Activación en el Reno7 (una sola vez)

1. Instala Termux y Termux:API desde F-Droid (misma fuente;
   mezclar Play Store con F-Droid rompe la firma).
2. En Termux: `pkg install termux-api` y activa apps externas:
   en `~/.termux/termux.properties` la línea
   `allow-external-apps=true`; reinicia Termux.
3. Ajustes → Apps → Chase → Permisos → Permisos adicionales →
   «Ejecutar comandos en el entorno de Termux»: solo a Chase.
4. Ajustes → Apps → Termux:API → Permisos: uno a uno los que
   quieras usar.
5. ColorOS/Reno7: Ajustes → Batería → Termux y Chase →
   «Permitir actividad en segundo plano» e «Inicio automático».
6. En Chase.apk toca **📱 Termux** y luego dile «termux estado»:
   los semáforos confirman qué quedó vivo.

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
