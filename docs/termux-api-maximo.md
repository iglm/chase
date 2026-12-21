# Chase en Termux al máximo: el teléfono completo

[Español](termux-api-maximo.md) · [English](termux-api-maximo.en.md) ·
[Termux experto](termux-experto.md) · [Reno7/ColorOS](termux-reno7-coloros.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## Qué cambió

El paquete Termux:API existía con 7 comandos declarados y ningún
llamador: capacidad declarada, no cableada. Ahora el catálogo
completo está cableado en palabras ordinarias, como herramienta
del modelo (`herramienta_termux`) y con comando `/termux`, todo
en Go a 0 tokens, sin shell: cada capacidad es un binario de una
allowlist cerrada con argumentos validados.

## Activación en tu teléfono (una sola vez)

1. Instala **Termux** y **Termux:API** desde **F-Droid** (la misma
   fuente para las dos; mezclar Play Store con F-Droid rompe la firma).
2. En Termux: `pkg install termux-api` y deja Chase instalado ahí
   (`/update` lo actualiza).
3. Ajustes > Apps > **Termux:API** > Permisos: concede **uno a uno**
   solo los que quieras usar — Cámara, Micrófono, Ubicación, SMS,
   Teléfono, Contactos, Notificaciones, Registro de llamadas. Sin
   un permiso, esa capacidad se declara y las demás siguen.
4. En ColorOS/Reno7 además: Ajustes > Batería > Termux > permitir
   actividad en segundo plano e inicio automático, para que Chase
   siga vivo con la pantalla apagada.
5. Abre Chase en Termux y dime «termux estado»: te confirmo qué
   quedó vivo y qué falta.

## En palabras ordinarias

| Pides | Chase hace |
|---|---|
| «toma una foto» | Foto con la cámara trasera, guardada y encolada offline |
| «graba audio de 30 segundos» | Nota de voz a archivo, encolada offline |
| «¿dónde estoy?» | GPS con altitud y precisión |
| «enciende/apaga la linterna» | Linterna real |
| «lee el sensor …» / «lista de sensores» | Sensores del teléfono |
| «últimos sms» / «mis contactos» / «registro de llamadas» | Lectura con tu permiso |
| «manda un sms a …: texto» | **Freno**: muestra el texto exacto y solo «confirma enviar sms a …: texto» envía |
| «llama a …» | **Freno**: solo «confirma llamar a …» llama |
| «di: …» | Habla con la voz del teléfono |
| «notifícame: …» | Notificación nativa |
| «copia al portapapeles: …» / «lee el portapapeles» | Portapapeles real |
| «batería del celular», «wifi actual», «redes wifi cercanas» | Estado real |
| «programa trabajo cada 6 horas» | Trabajo persistente que sobrevive reinicio |
| «mantenme despierto» / «puedes dormir» | Wake-lock puesto/suelto |
| «pendientes por sincronizar» | Cola offline de campo |
| «termux estado» / `/termux` | Qué hay vivo y qué falta |

## Campo sin señal

Foto y audio recogidos entran a la bandeja de salida idempotente
(misma huella = mismo registro): al volver la señal se entregan
una sola vez, sin duplicar y sin sobrescribir originales. Una
visita se registra con foto, audio y GPS sin escribir nada.

## Límites honestos

- Cámara y micrófono exigen Termux visible en pantalla (Android).
- Fuera de Android, Chase declara que esa capacidad vive en tu
  teléfono y da esta guía; nunca finge ejecutarla.
- SMS y llamada jamás salen sin tu confirmación exacta, y solo
  el dueño puede confirmarlas en canales con aprobados.
- **Probado en un Reno7 real lo básico, falta el resto**: el
  dueño corrió «termux estado» en su OPPO Reno7 (2026-12-21) con
  47 de 47 capacidades presentes, y la APK importó su
  configuración de Termux y entró con modelo (0.43: «sirvió»).
  Lo que falta probar en ese teléfono es el uso con permisos
  concedidos uno a uno —foto, GPS, linterna, audio— y el modo
  campo híbrido sin señal.
