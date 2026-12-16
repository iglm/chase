# Chase 0.19.1: correo, nubes y Tailscale

[Español](version-0.19.1.md) · [English](version-0.19.1.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Orden de Lucas (2026-12-15): «que se pueda conectar a correos
electrónicos, nubes, a tailscale, etc». Implementado solo lectura
y a 0 tokens, en el mismo binario para terminal, desktop,
Android, Termux y Linux. Detalle:
[correo-nubes-tailscale.md](correo-nubes-tailscale.md).

- **Correo IMAP solo lectura** (`EXAMINE` + `BODY.PEEK`, nunca
  envía ni marca leído): Gmail, Outlook, Yahoo, iCloud y Zoho se
  detectan por el dominio; solo pegas correo y clave de
  aplicación en `chase.env`. «revisa mi correo», «correos sin leer».
- **Nube WebDAV** (Nextcloud/ownCloud): «lista mi nube».
- **Drive/OneDrive/Dropbox/S3 vía rclone** ya configurado por el
  dueño: «lista mis nubes», «nube drive». Solo lectura.
- **Tailscale** por CLI local sin configurar nada, o API oficial
  donde no hay CLI: «estado de tailscale» con tus dispositivos.
- Entradas en el catálogo «conectores», variables en
  `.env.example` y documentación bilingüe. Credenciales solo en
  `chase.env` (600), nunca impresas.
