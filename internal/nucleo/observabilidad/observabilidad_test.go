package observabilidad

import (
	"strings"
	"testing"
)

func TestExplicarYReplay(t *testing.T) {
	tr := Nuevo()
	tr.Registrar("c1", Lectura, "leyó fragmento", map[string]string{"fuente": "libro.pdf", "pagina": "12"})
	tr.Registrar("c1", Supuesto, "supuso precio vigente", nil)
	tr.RegistrarCosto("c1", "modelo", 1500, 0.02)
	tr.Registrar("otra", Lectura, "no debe salir", nil)
	exp := tr.Explicar("c1")
	for _, esperado := range []string{"libro.pdf", "supuso", "1500 tokens", "US$0.0200"} {
		if !strings.Contains(exp, esperado) {
			t.Fatalf("explicación sin %q:\n%s", esperado, exp)
		}
	}
	if strings.Contains(exp, "no debe salir") {
		t.Fatal("mezcla de corridas")
	}
	datos, err := tr.Exportar("c1")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	if err := Replay(datos, func(e Evento) error { n++; return nil }); err != nil || n != 3 {
		t.Fatalf("replay: %d %v", n, err)
	}
	if r := tr.Resumen("c1"); r.Tokens != 1500 || r.PorTipo[Lectura] != 1 {
		t.Fatalf("resumen: %+v", r)
	}
}
