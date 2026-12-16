package connectors

// Correo, nubes y Tailscale (orden de Lucas 2026-12-15 19:13:
// «que se pueda conectar a correos electrónicos, nubes, a
// tailscale, etc»). Complementa el registro MCP/CLI de este
// paquete con conexiones concretas y deterministas, 0 tokens:
//
//   - Correo IMAP solo lectura (EXAMINE + BODY.PEEK): nunca
//     envía, borra ni marca leído. Presets por dominio para no
//     teclear servidores: Gmail, Outlook, Yahoo, iCloud, Zoho.
//   - Nube WebDAV solo lectura (Nextcloud, ownCloud, genérico).
//   - Nubes vía rclone solo lectura (Drive, OneDrive, Dropbox,
//     S3 y todo lo que rclone ya tenga configurado por el dueño).
//   - Tailscale: CLI local si está instalado y conectado, o API
//     oficial con clave del dueño donde no hay CLI (Android).
//
// Credenciales solo en chase.env (600), nunca impresas. TLS
// obligatorio salvo localhost o la red cifrada de Tailscale
// (100.64.0.0/10). Sin rotar claves ni evadir límites del
// servicio: el error se reporta tal cual.

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
)

// mailCloudTimeout acota cada operación de red de estos conectores.
const mailCloudTimeout = 20 * time.Second

func mcEnv(k string) string { return strings.TrimSpace(os.Getenv(k)) }

func lookPath(name string) string {
	p, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return p
}

// localOrTailnet: loopback o dirección CGNAT de Tailscale, donde
// HTTP plano es aceptable porque el túnel ya va cifrado.
func localOrTailnet(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	ip4 := ip.To4()
	return ip4 != nil && ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127
}

// MailCloudText explica cómo conectar correo, nubes y Tailscale
// con los pasos exactos y el estado actual, sin tocar la red.
func MailCloudText() string {
	mail := MailFromEnv()
	wd := WebDAVFromEnv()
	ts := TailscaleFromEnv()
	marca := func(ok bool) string {
		if ok {
			return "✅"
		}
		return "⬜"
	}
	var b strings.Builder
	b.WriteString("🔌 Correo, nubes y Tailscale en Chase (0 tokens, solo lectura):\n")
	fmt.Fprintf(&b, "\n%s 📧 Correo IMAP — %s\n", marca(mail.Configured()), mail.estado())
	fmt.Fprintf(&b, "%s ☁️ Nube WebDAV (Nextcloud/ownCloud) — %s\n", marca(wd.Configured()), wd.estado())
	fmt.Fprintf(&b, "%s ☁️ Nubes vía rclone (Drive/OneDrive/Dropbox/S3) — %s\n", marca(lookPath("rclone") != ""), rcloneEstado())
	fmt.Fprintf(&b, "%s 🛜 Tailscale — %s\n", marca(ts.Configured()), ts.estado())
	b.WriteString(`
Cómo conectar (una sola vez en tu chase.env, permisos 600; nunca pegues claves en el chat):

📧 Correo: CHASE_MAIL_USER=tu@correo y CHASE_MAIL_PASSWORD=<clave de aplicación>.
   Gmail, Outlook, Yahoo, iCloud y Zoho se detectan solos por el dominio;
   otro servidor: CHASE_MAIL_HOST=imap.ejemplo.com (993, TLS).
   En Gmail crea una «contraseña de aplicación» (Google → Seguridad), no la clave normal.
   Luego dime «revisa mi correo» o «correos sin leer».

☁️ WebDAV: CHASE_WEBDAV_URL=https://tu-nextcloud/remote.php/dav/files/usuario/
   con CHASE_WEBDAV_USER y CHASE_WEBDAV_PASSWORD (clave de aplicación).
   Luego dime «lista mi nube».

☁️ Drive/OneDrive/Dropbox/S3: instala rclone, corre «rclone config» una vez
   y dime «lista mis nubes».

🛜 Tailscale: con el programa tailscale instalado y conectado no configuras
   nada, dime «estado de tailscale». Sin CLI (Android):
   CHASE_TAILSCALE_API_KEY y CHASE_TAILSCALE_TAILNET.

Solo lectura siempre: Chase no envía correo, no borra ni sube archivos a tu nube.`)
	return b.String()
}

// MailCloudStatus resume en vivo lo configurado, 0 tokens. Lo no
// configurado se declara; nada se inventa.
func MailCloudStatus(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, mailCloudTimeout)
	defer cancel()
	var b strings.Builder
	b.WriteString("🔌 Estado de correo, nubes y Tailscale (0 tokens):\n")

	if m := MailFromEnv(); m.Configured() {
		msgs, err := m.Recent(ctx, 5, true)
		switch {
		case err != nil:
			fmt.Fprintf(&b, "\n📧 Correo %s: no pude leer (%v).\n", m.User, err)
		case len(msgs) == 0:
			fmt.Fprintf(&b, "\n📧 Correo %s: sin correos sin leer en %s.\n", m.User, m.Mailbox)
		default:
			fmt.Fprintf(&b, "\n📧 Correo %s, últimos sin leer en %s:\n%s\n", m.User, m.Mailbox, FormatMessages(msgs))
		}
	} else {
		b.WriteString("\n📧 Correo: sin conectar. Dime «conecta mi correo» y te doy los pasos.\n")
	}

	if w := WebDAVFromEnv(); w.Configured() {
		items, err := w.List(ctx, "")
		if err != nil {
			fmt.Fprintf(&b, "\n☁️ Nube WebDAV: no pude listar (%v).\n", err)
		} else {
			fmt.Fprintf(&b, "\n☁️ Nube WebDAV (%d en la raíz):\n%s\n", len(items), FormatItems(items, 15))
		}
	} else {
		b.WriteString("\n☁️ Nube WebDAV: sin conectar.\n")
	}

	if lookPath("rclone") != "" {
		remotes, err := RcloneRemotes(ctx)
		switch {
		case err != nil:
			fmt.Fprintf(&b, "\n☁️ rclone: no pude listar remotos (%v).\n", err)
		case len(remotes) == 0:
			b.WriteString("\n☁️ rclone instalado, sin remotos: corre «rclone config» una vez.\n")
		default:
			fmt.Fprintf(&b, "\n☁️ rclone remotos: %s\n", strings.Join(remotes, ", "))
		}
	}

	if t := TailscaleFromEnv(); t.Configured() {
		s, err := t.Status(ctx)
		if err != nil {
			fmt.Fprintf(&b, "\n🛜 Tailscale: no pude consultar (%v).\n", err)
		} else {
			b.WriteString("\n" + s + "\n")
		}
	} else {
		b.WriteString("\n🛜 Tailscale: sin CLI ni API en esta máquina.\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
