package agent

import (
	"strings"
	"testing"
)

// Maratón M-205 (2026-12-15): frases reales que la batería negra
// encontró secuestradas o perdidas. Cada una debe resolverse local.
func TestMaratonSecuestros(t *testing.T) {
	a, _ := naturalAgent(t)
	fakeNaturalModel(t, a)
	ask := func(msg string) Reply {
		rep, err := a.Answer(msg, false)
		if err != nil {
			t.Fatalf("%q: %v", msg, err)
		}
		return rep
	}
	// El mercado: anotar lista-primero entra a la lista.
	ask("anota en el mercado: cafe, panela, huevos y queso")
	ask("agrega leche al mercado")
	for _, q := range []string{"lista del mercado", "que tengo en el mercado", "que hay en el mercado"} {
		rep := ask(q)
		for _, item := range []string{"café", "panela", "huevos", "queso", "leche"} {
			if !strings.Contains(strings.ToLower(rep.Text), item) {
				t.Errorf("%q no trae %q: %s", q, item, rep.Text)
			}
		}
	}
	// Notas y agenda no son listas de compras.
	ask("anota que la finca queda en El Venado")
	if rep := ask("muestrame mis notas"); !strings.Contains(rep.Text, "El Venado") {
		t.Errorf("muestrame mis notas: %s", rep.Text)
	}
	if rep := ask("que hay en mi agenda"); strings.Contains(rep.Text, "lista mi agenda") {
		t.Errorf("agenda secuestrada por lista: %s", rep.Text)
	}
	// Agenda: crear con "agenda una visita…" es evento, no CRON.
	rep := ask("agenda una visita a Palmichal el jueves a las 9")
	if !strings.Contains(rep.Text, "Evento creado") {
		t.Errorf("agenda una visita: %s", rep.Text)
	}
	if rep := ask("que tengo en la agenda hoy"); strings.Contains(rep.Text, "búsqueda web") {
		t.Errorf("consulta agenda a web: %s", rep.Text)
	}
	// Preguntas personales/calculables no salen a la web.
	for _, q := range []string{
		"que hago si el platano tiene sigatoka negra",
		"cuantas plantas de cafe caben en una hectarea a 1x1.5",
		"donde queda mi finca",
	} {
		if _, _, ok := naturalWebIntent(q); ok {
			t.Errorf("%q no debe ir a web", q)
		}
	}
	// Cálculo con typos y formatos de Lucas, 0 tokens.
	for msg, want := range map[string]string{
		"cuant es 45 mas 78":                          "123",
		"sumame 120000 + 85000 + 43000":               "248",
		"cuanto es 1.500.000 dividido entre 3 socios": "500",
	} {
		rep := ask(msg)
		if rep.Origin != origenModelo || !strings.Contains(rep.Text, want) {
			t.Errorf("%q -> ruta %s: %s", msg, rep.Route, rep.Text)
		}
	}
}
