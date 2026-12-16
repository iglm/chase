# Mail, clouds, and Tailscale in Chase

[Español](correo-nubes-tailscale.md) · [English](correo-nubes-tailscale.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase connects to your mail, your clouds, and your Tailscale from
the machine where it is installed (terminal, desktop, Android,
Termux, Linux), in natural language and at **0 tokens**: these are
deterministic calls, the model neither thinks nor charges.
Everything is **read-only by construction**: sending mail,
deleting, moving, or uploading files does not exist in these
connectors.

## What to say

| Phrase | What it does |
|---|---|
| "conecta mi correo" / "conecta mi nube" / "conecta tailscale" | Exact steps and status per connector |
| "revisa mi correo" · "correos sin leer" · "últimos correos" | Headers (sender, subject, date) without marking read |
| "lista mi nube" | Root of your WebDAV cloud (Nextcloud/ownCloud) |
| "lista mis nubes" · "nube drive" | rclone remotes and their contents (Drive, OneDrive, Dropbox, S3…) |
| "estado de tailscale" | Your devices, 100.x IPs, and who is online |
| "estado de correo y nubes" | Live summary of everything connected |

## Mail (read-only IMAP)

In `chase.env` (mode 600), once:

```ini
CHASE_MAIL_USER=you@mail.example
CHASE_MAIL_PASSWORD=<app password>
```

Gmail, Outlook, Yahoo, iCloud, and Zoho are detected from the
domain; you never type a server or port. Other providers:
`CHASE_MAIL_HOST=imap.example.com` (993, TLS). For Gmail create an
**app password** (Google account → Security → App passwords);
never use your normal password or paste it into chat. Chase opens
the mailbox with `EXAMINE` and reads with `BODY.PEEK`: it does not
mark read, delete, or send. Plain IMAP is only allowed to a local
bridge (e.g. Proton Mail Bridge on 127.0.0.1 with
`CHASE_MAIL_TLS=off`).

## WebDAV cloud (Nextcloud, ownCloud)

```ini
CHASE_WEBDAV_URL=https://your-nextcloud/remote.php/dav/files/user/
CHASE_WEBDAV_USER=user
CHASE_WEBDAV_PASSWORD=<Nextcloud app password>
```

Lists folders and reads text files. HTTPS is required (HTTP only
on localhost or over your encrypted Tailscale network).

## Drive, OneDrive, Dropbox, S3… via rclone

If you already use [rclone](https://rclone.org), Chase reuses
your remotes without asking for new credentials: install rclone,
run `rclone config` once, and say "lista mis nubes". Read-only
commands only (`listremotes`, `lsf`); it never copies, moves, or
deletes.

## Tailscale

With the `tailscale` program installed and connected on the
machine, there is nothing to configure: "estado de tailscale"
reads the local CLI. Where there is no CLI (Android), use the
official read-only API:

```ini
CHASE_TAILSCALE_API_KEY=<key from the Tailscale console>
CHASE_TAILSCALE_TAILNET=your-domain.ts.net
```

Chase never brings your connection up or down or changes network
settings.

## Security

- Credentials live only in `chase.env` (600); they are never
  printed, not even masked with length, and never enter the repo.
- Read-only: sending mail or writing to the cloud would require a
  future explicit order with confirmation; today it is impossible.
- No key rotation or limit evasion: if the service errors, Chase
  reports it as-is and keeps working locally.
- With no connector configured, Chase stays complete and local.
