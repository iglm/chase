package comandos

import (
	"strings"
	"testing"
)

func TestParseSlashYFrases(t *testing.T) {
	casos := []struct{ msg, nombre, arg string }{
		{"/restart", "restart", ""},
		{"/reiniciar", "restart", ""},
		{"reiníciate", "restart", ""},
		{"como reinicio chase", "restart", ""},
		{"¿Cómo reinicio Chase?", "restart", ""},
		{"/status@ChaseBot", "status", ""},
		{"/memory buscar café", "memory", "buscar café"},
		{"busca en tu memoria café", "memory", "cafe"},
		{"/nuevo", "new", ""},
		{"nueva conversación", "new", ""},
		{"/comandos", "commands", ""},
		{"/quien-soy", "whoami", ""},
		{"/termux", "termux", ""},
		{"termux estado", "termux", ""},
	}
	for _, c := range casos {
		cmd, arg, ok := Parse(c.msg)
		if !ok || cmd.Nombre != c.nombre || arg != c.arg {
			t.Errorf("Parse(%q) = %v,%q,%v; quiero %s,%q", c.msg, cmd, arg, ok, c.nombre, c.arg)
		}
	}
}

func TestParseNoSecuestraConversacion(t *testing.T) {
	for _, msg := range []string{
		"¿cómo reinicio el router de la casa?",
		"cuéntame del estado del café",
		"para mañana necesito ayuda",
		"/inventado",
		"hola, ¿cómo estás?",
		"",
	} {
		if cmd, _, ok := Parse(msg); ok {
			t.Errorf("Parse(%q) reclamó %s y no debía", msg, cmd.Nombre)
		}
	}
}

func TestRegistroCompletoYSalidas(t *testing.T) {
	esperados := []string{"help", "commands", "status", "doctor", "restart", "new",
		"compact", "sessions", "memory", "tools", "usage", "stop", "undo",
		"export", "logs", "version", "whoami", "model", "provider", "api",
		"cli", "update", "goal", "skills", "termux", "potencia", "verificar", "arnes", "aprendizaje", "toon", "rustyard", "premortem", "redsegura", "guardianes", "gain"}
	if len(Registro) != len(esperados) {
		t.Fatalf("registro %d comandos, quiero %d", len(Registro), len(esperados))
	}
	ayuda := Ayuda("es")
	for _, n := range esperados {
		if !strings.Contains(ayuda, "/"+n) {
			t.Errorf("ayuda sin /%s", n)
		}
	}
	if len(MenuTelegram()) != len(Registro) || len(TarjetasDesktop()) != len(Registro) {
		t.Error("menú/tarjetas no salen completos del registro")
	}
	if !EsSoloDueno("/aprendizaje") || !EsSoloDueno("activa aprendizaje") {
		t.Error("/aprendizaje debe ser solo dueño")
	}
	if cmd, arg, ok := Parse("/aprendizaje ciclo"); !ok || cmd.Nombre != "aprendizaje" || arg != "ciclo" {
		t.Errorf("Parse /aprendizaje ciclo mal: %v %q %v", cmd, arg, ok)
	}
	if !EsSoloDueno("/restart") || EsSoloDueno("/status") {
		t.Error("compuerta de dueño mal marcada")
	}
	if !strings.Contains(ListaWhatsApp(), "/restart") {
		t.Error("lista WhatsApp sin /restart")
	}
}

// Lucas escribió «/uodate» y «update» sin barra en Termux y Chase no
// lo reconoció: las variantes exactas del caso son regresión.
func TestParseVariantesUpdateLucas(t *testing.T) {
	for _, msg := range []string{"/update", "/uodate", "update", "uodate", "/actualizar"} {
		cmd, _, ok := Parse(msg)
		if !ok || cmd.Nombre != "update" {
			t.Errorf("Parse(%q) = %v,%v; quiero update", msg, cmd, ok)
		}
	}
}
