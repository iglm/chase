package agent

import (
	"strings"
	"testing"
)

// Frases exactas de Lucas para correo, nubes y Tailscale: sin
// configurar deben dar los pasos (0 tokens), nunca caer al modelo
// ni secuestrar frases ajenas.
func TestMailCloudChatSurface(t *testing.T) {
	t.Setenv("CHASE_MAIL_USER", "")
	t.Setenv("CHASE_MAIL_PASSWORD", "")
	t.Setenv("CHASE_WEBDAV_URL", "")
	t.Setenv("CHASE_TAILSCALE_API_KEY", "")
	t.Setenv("CHASE_TAILSCALE_TAILNET", "")
	a := testAgent(t, nil)
	for _, msg := range []string{
		"conecta mi correo", "revisa mi correo", "correos sin leer",
		"lista mi nube", "conecta tailscale",
	} {
		rep, err := a.Answer(msg, false)
		if err != nil || rep.Route != "tool" || rep.Input+rep.Output != 0 || strings.Contains(rep.Text, "0 tokens") {
			t.Fatalf("%q -> %+v err=%v", msg, rep, err)
		}
	}
	// Sin secuestro: hablar de un correo ajeno no dispara el conector.
	rep, ok := a.mailCloudAnswer("mi correo es lucas@ejemplo.com, guárdalo")
	if ok {
		t.Fatalf("secuestro de frase ajena: %+v", rep)
	}
}
