package chase

import (
	"strings"
	"testing"
)

func TestCableado(t *testing.T) {
	a := Nuevo(t.TempDir())
	if err := a.VerificarHuerfanos(); err != nil {
		t.Fatal(err)
	}
	s, err := a.Ejecutar([]string{"recordar", "visita", "Morroazul"})
	if err != nil || s != "Recordado." {
		t.Fatalf("%q %v", s, err)
	}
	s, _ = a.Ejecutar([]string{"memoria"})
	if !strings.Contains(s, "Morroazul") {
		t.Fatal(s)
	}
	if _, err := a.Ejecutar([]string{"borrar-todo"}); err == nil {
		t.Fatal("debió rechazar")
	}
	s, _ = a.Ejecutar([]string{"eco", "hola"})
	if s != "hola" {
		t.Fatal(s)
	}
}
