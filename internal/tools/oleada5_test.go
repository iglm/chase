package tools

import (
	"strings"
	"testing"
)

func TestOleada5Despacho(t *testing.T) {
	casos := []struct{ in, want string }{
		{"nucleo: rag: El café se siembra en almácigo y se trasplanta ;; La roya ataca la hoja del café ?? ¿dónde se siembra el café?", "documento-1"},
		{"nucleo: rag: El café se siembra en almácigo ;; La roya ataca la hoja ?? ¿cuál es la capital de Francia?", "me abstengo"},
		{"nucleo: coseno: 1 0 | 0 1", "Coseno"},
		{"nucleo: resolver: 2 1; 1 3 = 5 10", "x=[1 3]"},
		{"nucleo: presupuesto", "arranque ≤1 MiB"},
		{"nucleo: dag: a; b>a; c>b", "a → b → c"},
		{"nucleo: permisos: lector destructiva", "permitida=false"},
		{"nucleo: sincronia: a=1,b=2 | a=3,c=1", "Sincronía"},
	}
	for _, c := range casos {
		out, ok := Try(c.in)
		if !ok || !strings.Contains(out, c.want) {
			t.Errorf("%q -> ok=%v out=%q, want contiene %q", c.in, ok, out, c.want)
		}
	}
	if _, ok := Try("qué opinas del núcleo de la tierra"); ok {
		t.Error("opinión secuestrada por oleada5")
	}
	if got := len(Oleada5Catalog()); got != 1 {
		t.Errorf("catálogo oleada5 = %d, want 1", got)
	}
}
