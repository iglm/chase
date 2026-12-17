package workstyle

import (
	"strings"
	"testing"
)

func TestPotenciaPlenaReglaCompleta(t *testing.T) {
	p := PotenciaPlena()
	for _, want := range []string{
		"Potencia plena real", "sin límites artificiales", "Herramientas locales",
		"0 tokens", "streaming", "fallback automático", "Nunca devuelvo la tarea",
		"Una tarea dominante", "evidencia", "Frenos reales",
	} {
		if !strings.Contains(p, want) {
			t.Fatalf("PotenciaPlena no contiene %q", want)
		}
	}
	// The compact hint must ride in the system prompt and the summary.
	if !strings.Contains(SystemHint(), "Potencia plena real") ||
		!strings.Contains(SystemHint(), "nunca devuelvas la tarea") {
		t.Fatal("SystemHint no lleva la potencia plena real")
	}
	if !strings.Contains(Summary(), "Potencia plena real") {
		t.Fatal("Summary no lleva la potencia plena real")
	}
}
