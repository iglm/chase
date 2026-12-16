package agent

// Correo, nubes y Tailscale en lenguaje natural (0 tokens):
//   conecta mi correo / conecta mi nube / conecta tailscale
//   revisa mi correo · correos sin leer · últimos correos
//   lista mi nube · lista mis nubes · nube <remoto>
//   estado de tailscale · mis dispositivos en tailscale
//   estado de correo y nubes
// Todo solo lectura: Chase no envía correo ni escribe en la nube.

import (
	"context"
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/connectors"
)

func (a *Agent) mailCloudAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }
	ctx := context.Background()

	switch {
	case strings.Contains(low, "conecta") && (strings.Contains(low, "correo") || strings.Contains(low, "nube") || strings.Contains(low, "tailscale") || strings.Contains(low, "drive")):
		return det(connectors.MailCloudText())
	case low == "estado de correo y nubes" || low == "estado de mis conectores" || low == "estado conectores":
		return det(connectors.MailCloudStatus(ctx))
	}

	// Tailscale
	if strings.Contains(low, "tailscale") {
		t := connectors.TailscaleFromEnv()
		if !t.Configured() {
			return det("🛜 Tailscale aún no está conectado en esta máquina.\n\n" + connectors.MailCloudText())
		}
		s, err := t.Status(ctx)
		if err != nil {
			return det("🛜 No pude consultar Tailscale: " + shortErr(err))
		}
		return det(s)
	}

	// Correo
	if strings.Contains(low, "correo") || strings.Contains(low, "correos") || strings.Contains(low, "bandeja de entrada") {
		verbos := []string{"revisa", "mira", "lee", "lista", "muestra", "sin leer", "ultimos", "nuevos", "tengo"}
		quiere := false
		for _, v := range verbos {
			if strings.Contains(low, v) {
				quiere = true
				break
			}
		}
		if quiere {
			m := connectors.MailFromEnv()
			if !m.Configured() {
				return det("📧 Tu correo aún no está conectado a Chase.\n\n" + connectors.MailCloudText())
			}
			sinLeer := strings.Contains(low, "sin leer") || strings.Contains(low, "nuevos")
			msgs, err := m.Recent(ctx, 10, sinLeer)
			if err != nil {
				return det("📧 No pude leer tu correo: " + shortErr(err))
			}
			if len(msgs) == 0 {
				if sinLeer {
					return det(fmt.Sprintf("📧 Sin correos sin leer en %s (%s). 0 tokens.", m.Mailbox, m.User))
				}
				return det(fmt.Sprintf("📧 Tu buzón %s (%s) está vacío. 0 tokens.", m.Mailbox, m.User))
			}
			titulo := "últimos correos"
			if sinLeer {
				titulo = "correos sin leer"
			}
			return det(fmt.Sprintf("📧 %s en %s (%s), solo lectura, 0 tokens:\n%s", titulo, m.Mailbox, m.User, connectors.FormatMessages(msgs)))
		}
	}

	// Nubes rclone: «lista mis nubes», «nube drive», «nube drive Libros»
	if strings.HasPrefix(low, "nube ") {
		partes := strings.Fields(strings.TrimSpace(msg))
		if len(partes) >= 2 {
			remote := partes[1]
			ruta := ""
			if len(partes) > 2 {
				ruta = strings.Join(partes[2:], " ")
			}
			names, err := connectors.RcloneList(ctx, remote, ruta)
			if err != nil {
				return det("☁️ No pude listar esa nube: " + shortErr(err) + "\nDime «lista mis nubes» para ver tus remotos rclone.")
			}
			if len(names) == 0 {
				return det(fmt.Sprintf("☁️ %s:%s está vacía. 0 tokens.", remote, ruta))
			}
			return det(fmt.Sprintf("☁️ %s:%s (%d, solo lectura, 0 tokens):\n- %s", remote, ruta, len(names), strings.Join(names, "\n- ")))
		}
	}
	if strings.Contains(low, "mis nubes") || low == "lista nubes" || low == "nubes" {
		remotes, err := connectors.RcloneRemotes(ctx)
		if err != nil {
			return det("☁️ rclone no está disponible en esta máquina.\n\n" + connectors.MailCloudText())
		}
		if len(remotes) == 0 {
			return det("☁️ rclone está instalado pero sin remotos: corre «rclone config» una vez (Drive, OneDrive, Dropbox, S3…) y vuelve a pedirme «lista mis nubes».")
		}
		return det(fmt.Sprintf("☁️ Tus nubes rclone: %s\nDime «nube %s» para listar la primera, solo lectura, 0 tokens.", strings.Join(remotes, ", "), remotes[0]))
	}

	// Nube WebDAV
	if strings.Contains(low, "mi nube") || strings.Contains(low, "la nube") {
		w := connectors.WebDAVFromEnv()
		if !w.Configured() {
			return det("☁️ Tu nube WebDAV aún no está conectada a Chase.\n\n" + connectors.MailCloudText())
		}
		items, err := w.List(ctx, "")
		if err != nil {
			return det("☁️ No pude listar tu nube: " + shortErr(err))
		}
		if len(items) == 0 {
			return det("☁️ Tu nube está vacía en la raíz. 0 tokens.")
		}
		return det(fmt.Sprintf("☁️ Tu nube (%d en la raíz, solo lectura, 0 tokens):\n%s", len(items), connectors.FormatItems(items, 30)))
	}
	return Reply{}, false
}
