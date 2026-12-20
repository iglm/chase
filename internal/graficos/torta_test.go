package graficos

import (
	"strings"
	"testing"
)

// Torta migrada de chartsvg (0.28): participaciones, escape y rechazos.
func TestTortaParticipacionesYEscape(t *testing.T) {
	svg, err := TortaSVG([]string{"Café & <cacao>", "Plátano"}, []float64{60, 40}, Opciones{Titulo: "Torta"})
	if err != nil {
		t.Fatal(err)
	}
	s := string(svg)
	for _, want := range []string{"Café &amp; &lt;cacao&gt;", "60", "40", "<path", `role="img"`} {
		if !strings.Contains(s, want) {
			t.Fatalf("torta sin %q:\n%s", want, s)
		}
	}
	if _, err := TortaSVG([]string{"a"}, []float64{-1}, Opciones{}); err == nil {
		t.Fatal("porción negativa aceptada")
	}
	if _, err := TortaSVG([]string{"a"}, []float64{0}, Opciones{}); err == nil {
		t.Fatal("total cero aceptado")
	}
	if _, err := BarrasPNG([]string{"a"}, []Serie{{Nombre: "s", Valores: []float64{1}}},
		Opciones{Ancho: MaxAncho + 1, Alto: 500}); err == nil {
		t.Fatal("PNG sin tope de dimensiones")
	}
}
