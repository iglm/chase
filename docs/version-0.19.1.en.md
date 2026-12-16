# Chase 0.19.1: mail, clouds, and Tailscale

[Español](version-0.19.1.md) · [English](version-0.19.1.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Order from Lucas (2026-12-15): connect to email, clouds,
Tailscale, etc. Implemented read-only and at 0 tokens, in the
same binary for terminal, desktop, Android, Termux, and Linux.
Details: [correo-nubes-tailscale.en.md](correo-nubes-tailscale.en.md).

- **Read-only IMAP mail** (`EXAMINE` + `BODY.PEEK`, never sends
  or marks read): Gmail, Outlook, Yahoo, iCloud, and Zoho are
  detected from the domain; you only add mail and app password
  to `chase.env`. "revisa mi correo", "correos sin leer".
- **WebDAV cloud** (Nextcloud/ownCloud): "lista mi nube".
- **Drive/OneDrive/Dropbox/S3 via rclone** already configured by
  the owner: "lista mis nubes", "nube drive". Read-only.
- **Tailscale** via local CLI with zero configuration, or the
  official API where there is no CLI: "estado de tailscale".
- Catalog entries under "conectores", variables in
  `.env.example`, bilingual docs. Credentials only in
  `chase.env` (600), never printed.
