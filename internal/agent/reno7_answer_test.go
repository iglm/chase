package agent

import (
	"strings"
	"testing"
)

func TestReno7GuiaNatural(t *testing.T) {
	casos := []struct {
		msg    string
		quiere []string
	}{
		{"mi Reno7 está lento, ¿qué hago?", []string{"diagnóstico", "Batería, lentitud y calor"}},
		{"hazme una limpieza segura para mi reno 7 paso a paso", []string{"Respaldo primero", "Borrar caché", "Caché sí, datos no"}},
		{"se me llena el almacenamiento del Reno7", []string{"Administrar almacenamiento", "10–15 %"}},
		{"la batería del Reno7 dura poco y se calienta", []string{"servicio técnico", "funda"}},
		{"Chase se muere en Termux, ColorOS lo mata", []string{"chase-arranque", "Inicio automático", "candado"}},
		{"diagnostica mi Reno7", []string{"Limpieza segura", "Que ColorOS no mate a Chase"}},
	}
	for _, c := range casos {
		rep, ok := reno7Answer(c.msg)
		if !ok {
			t.Fatalf("%q no despachó a la guía Reno7", c.msg)
		}
		for _, q := range c.quiere {
			if !strings.Contains(rep.Text, q) {
				t.Fatalf("%q: falta %q en %q", c.msg, q, rep.Text)
			}
		}
		if rep.Route != "reno7-guia" {
			t.Fatalf("ruta=%q", rep.Route)
		}
	}
}

func TestReno7NoSecuestra(t *testing.T) {
	for _, msg := range []string{
		"¿cuánto cuesta el Reno7?",
		"¿qué opinas del Reno7?",
		"busca novedades de ColorOS 14",
		"limpia la cocina por favor",
		"hola chase",
	} {
		if _, ok := reno7Answer(msg); ok {
			t.Fatalf("%q no debió despachar a la guía Reno7", msg)
		}
	}
}

// El despacho vive en el flujo completo: lenguaje natural entra
// por Answer y sale la guía, sin modelo ni red.
func TestReno7EnFlujoCompleto(t *testing.T) {
	a := &Agent{LedgerPath: t.TempDir() + "/ledger.jsonl"}
	fakeNaturalModel(t, a)
	rep, err := a.Answer("mi reno7 está lento y se llena el almacenamiento, limpieza segura paso a paso", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Origin != origenModelo || !strings.Contains(rep.Text, "Respaldo primero") {
		t.Fatalf("route=%q text=%q", rep.Route, rep.Text)
	}
}
