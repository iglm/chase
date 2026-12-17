package canal

import (
	"strings"
	"testing"
)

func TestBienvenidaDosOpciones(t *testing.T) {
	for _, want := range []string{"1) Pregúntame algo", "2) Pídeme una tarea", "0 tokens"} {
		if !strings.Contains(Bienvenida, want) {
			t.Fatalf("bienvenida sin %q: %s", want, Bienvenida)
		}
	}
	if strings.Count(Bienvenida, "\n1)") != 1 || strings.Count(Bienvenida, "\n2)") != 1 || strings.Contains(Bienvenida, "\n3)") {
		t.Fatalf("la bienvenida debe ofrecer exactamente 2 opciones: %s", Bienvenida)
	}
}

func TestEsSaludo(t *testing.T) {
	for _, s := range []string{"hola", "¡Hola!", "menú", "MENU", "ayuda", "/start", "buenas tardes"} {
		if !EsSaludo(s) {
			t.Fatalf("%q debio ser saludo", s)
		}
	}
	for _, s := range []string{"hola, ¿cuánto es 2+2?", "recuérdame tomar agua", "", "1", "anota que mi talla es M"} {
		if EsSaludo(s) {
			t.Fatalf("%q no debio disparar la bienvenida", s)
		}
	}
}
