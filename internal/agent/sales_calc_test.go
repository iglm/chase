package agent

import (
	"strings"
	"testing"
)

func TestSalesCalcC01016(t *testing.T) {
	rep, ok := salesCalcAnswer("Fabio vende 81 bultos de fríjol a 8 mil pesos cada bulto. Calcula el ingreso total en mil pesos y luego el 10% de comisión.")
	if !ok {
		t.Fatal("no reclamó el cálculo de ventas")
	}
	for _, want := range []string{"648", "64.8"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("falta %q en %q", want, rep.Text)
		}
	}
	if rep.Route != "tool" {
		t.Fatalf("ruta %q, quiero tool (0 tokens)", rep.Route)
	}
}

func TestSalesCalcNoReclamaOtraCosa(t *testing.T) {
	for _, msg := range []string{
		"¿A cómo vende Fabio el bulto de fríjol?",
		"Fabio vende 81 bultos; además busca el precio y escribe un informe",
	} {
		if _, ok := salesCalcAnswer(msg); ok {
			t.Fatalf("reclamó de más: %q", msg)
		}
	}
}
