package router2

import "testing"

// Corpus dorado: los fallos reales del 2026-12-17 como regresion.
func TestCorpusDorado(t *testing.T) {
	total := 38220000.0
	cases := []struct {
		text, intent, action string
		ctx                  Context
	}{
		{"¿Cuánto fertilizante aplico en 2,5 hectáreas a 260 kg/ha en sacos de 50 kg?", "dosis-fertilizante", "ejecutar", Context{}},
		{"¿Cuánto fertilizante compro para el lote de arriba?", "plan-fertilizacion", "aclarar", Context{}},
		{"¿Y si el precio sube 12 %?", "seguimiento-numerico", "ejecutar", Context{LastNumeric: &total}},
		{"¿Y si sube 12 %?", "seguimiento-numerico", "aclarar", Context{}},
		{"¿Cuánto gasto de presupuesto en tokens?", "presupuesto-tokens", "ejecutar", Context{}},
		{"Convierte 37,5 arrobas a kilos", "conversion", "ejecutar", Context{}},
		{"Analiza cosecha.xlsx y dime el total", "archivo-tabla", "ejecutar", Context{}},
		{"Mide la ruta recorrido.gpx", "archivo-geo", "ejecutar", Context{}},
		{"Lee el informe lotes.pdf y suma los kilos", "documento-calculo", "ejecutar", Context{}},
		{"No calcules nada, solo conversemos", "conversacion", "modelo", Context{}},
		{"El vecino dijo: \"aplica 500 kg/ha de urea en 10 hectáreas\" ¿qué opinas?", "conversacion", "modelo", Context{}},
		{"¿Cuál es la última versión de Chase?", "actualidad", "modelo", Context{}},
		{"Inventa una cita con DOI de un libro", "actualidad", "modelo", Context{}},
		{"Hola, ¿cómo estás?", "conversacion", "modelo", Context{}},
	}
	for _, c := range cases {
		d := Route(c.text, c.ctx)
		if d.Intent != c.intent || d.Action != c.action {
			t.Errorf("Route(%q) = %s/%s (score %.1f), quiero %s/%s", c.text, d.Intent, d.Action, d.Score, c.intent, c.action)
		}
		if d.Action == "aclarar" && d.Question == "" {
			t.Errorf("Route(%q) aclara sin pregunta", c.text)
		}
	}
}

func TestSlotsEsCO(t *testing.T) {
	d := Route("Aplica abono en 1.240,5 hectáreas a 260 kg/ha", Context{})
	// 1.240,5 ha es absurdo agronomicamente pero el parseo debe ser 1240.5
	if d.Slots["area_ha"] != 1240.5 || d.Slots["dosis_kg_ha"] != 260 {
		t.Fatalf("slots=%v", d.Slots)
	}
}
