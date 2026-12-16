# Correo, nubes y Tailscale en Chase

[Español](correo-nubes-tailscale.md) · [English](correo-nubes-tailscale.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase se conecta a tu correo, tus nubes y tu Tailscale desde la
máquina donde esté instalado (terminal, desktop, Android, Termux,
Linux), en lenguaje natural y a **0 tokens**: son llamadas
deterministas, el modelo no piensa ni cobra. Todo es **solo
lectura por construcción**: no existe enviar correo, borrar,
mover ni subir archivos en estos conectores.

## Qué decirle

| Frase | Qué hace |
|---|---|
| «conecta mi correo» / «conecta mi nube» / «conecta tailscale» | Pasos exactos y estado de cada conector |
| «revisa mi correo» · «correos sin leer» · «últimos correos» | Cabeceras (remitente, asunto, fecha) sin marcar leído |
| «lista mi nube» | Raíz de tu nube WebDAV (Nextcloud/ownCloud) |
| «lista mis nubes» · «nube drive» | Remotos rclone y su contenido (Drive, OneDrive, Dropbox, S3…) |
| «estado de tailscale» | Tus dispositivos, IPs 100.x y quién está en línea |
| «estado de correo y nubes» | Resumen en vivo de todo lo conectado |

## Correo (IMAP solo lectura)

En `chase.env` (permisos 600), una sola vez:

```ini
CHASE_MAIL_USER=tu@correo
CHASE_MAIL_PASSWORD=<clave de aplicación>
```

Gmail, Outlook, Yahoo, iCloud y Zoho se detectan solos por el
dominio; no tecleas servidor ni puerto. Otro proveedor:
`CHASE_MAIL_HOST=imap.ejemplo.com` (993, TLS). En Gmail crea una
**contraseña de aplicación** (cuenta Google → Seguridad →
Contraseñas de aplicaciones); nunca uses tu clave normal ni la
pegues en el chat. Chase abre el buzón con `EXAMINE` y lee con
`BODY.PEEK`: no marca leído, no borra, no envía. Sin TLS solo se
permite un puente local (p. ej. Proton Mail Bridge en 127.0.0.1
con `CHASE_MAIL_TLS=off`).

## Nube WebDAV (Nextcloud, ownCloud)

```ini
CHASE_WEBDAV_URL=https://tu-nextcloud/remote.php/dav/files/usuario/
CHASE_WEBDAV_USER=usuario
CHASE_WEBDAV_PASSWORD=<clave de aplicación de Nextcloud>
```

Lista carpetas y lee archivos de texto. HTTPS obligatorio (HTTP
solo en localhost o sobre tu red Tailscale cifrada).

## Drive, OneDrive, Dropbox, S3… vía rclone

Si ya usas [rclone](https://rclone.org), Chase aprovecha tus
remotos sin pedir credenciales nuevas: instala rclone, corre
`rclone config` una vez y dime «lista mis nubes». Solo comandos
de lectura (`listremotes`, `lsf`); nunca copia, mueve ni borra.

## Tailscale

Con el programa `tailscale` instalado y conectado en la máquina,
no configuras nada: «estado de tailscale» lee el CLI local.
Donde no hay CLI (Android), usa la API oficial solo lectura:

```ini
CHASE_TAILSCALE_API_KEY=<clave de la consola de Tailscale>
CHASE_TAILSCALE_TAILNET=tu-dominio.ts.net
```

Chase nunca sube ni baja tu conexión ni cambia ajustes de la red.

## Seguridad

- Credenciales solo en `chase.env` (600); nunca se imprimen, ni
  enmascaradas con longitud, y nunca van en el repo.
- Solo lectura: enviar correo o escribir en la nube exigiría una
  orden futura explícita con confirmación; hoy es imposible.
- Sin rotar claves ni evadir límites: si el servicio responde
  error, Chase lo reporta tal cual y sigue trabajando en local.
- Sin ningún conector configurado, Chase sigue completo y local.
