package graficos

import (
	"encoding/xml"
	"math"
	"strings"
	"testing"
)

func validarXML(t *testing.T, svg string) {
	t.Helper()
	var doc struct{}
	if err := xml.Unmarshal([]byte(svg), &doc); err != nil {
		t.Fatalf("SVG no es XML válido: %v\n%s", err, svg)
	}
}

func TestSparklineSVGBasico(t *testing.T) {
	svg, err := SparklineSVG([]float64{1, 3, 2, 5, 4}, 100, 24, "#D55E00")
	if err != nil {
		t.Fatalf("SparklineSVG falló: %v", err)
	}
	validarXML(t, svg)
	for _, want := range []string{
		`width="100"`,
		`height="24"`,
		`viewBox="0 0 100 24"`,
		`class="sparkline-linea"`,
		`class="sparkline-punto"`,
		`stroke="#D55E00"`,
		`fill="#D55E00"`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG no contiene %q\n%s", want, svg)
		}
	}
	svg2, err := SparklineSVG([]float64{1, 3, 2, 5, 4}, 100, 24, "#D55E00")
	if err != nil || svg != svg2 {
		t.Fatalf("SparklineSVG no es determinista")
	}
}

func TestSparklineSVGDefaultsYCasosBorde(t *testing.T) {
	// Valores por defecto cuando w, h <= 0 y color vacío.
	svg, err := SparklineSVG([]float64{10, 10, 10}, 0, 0, "  ")
	if err != nil {
		t.Fatalf("SparklineSVG defaults falló: %v", err)
	}
	validarXML(t, svg)
	if !strings.Contains(svg, `width="120"`) || !strings.Contains(svg, `height="32"`) {
		t.Errorf("no aplicó dimensiones por defecto 120x32:\n%s", svg)
	}
	if !strings.Contains(svg, PaletaAccesible[0]) {
		t.Errorf("no aplicó color por defecto %s:\n%s", PaletaAccesible[0], svg)
	}
	if strings.Contains(svg, "NaN") || strings.Contains(svg, "Inf") {
		t.Errorf("SVG contiene NaN/Inf:\n%s", svg)
	}

	// Un solo punto: sin polyline, con círculo.
	uno, err := SparklineSVG([]float64{42}, 80, 20, "#009E73")
	if err != nil {
		t.Fatalf("SparklineSVG con 1 punto falló: %v", err)
	}
	validarXML(t, uno)
	if strings.Contains(uno, "<polyline") {
		t.Errorf("no debería emitir polyline con 1 solo punto:\n%s", uno)
	}
	if !strings.Contains(uno, `class="sparkline-punto"`) {
		t.Errorf("falta punto para serie de 1 elemento:\n%s", uno)
	}
}

func TestSparklineSVGErrores(t *testing.T) {
	casos := []struct {
		nombre string
		vals   []float64
		w, h   int
	}{
		{"vacio", nil, 100, 20},
		{"nan", []float64{1, math.NaN(), 2}, 100, 20},
		{"inf", []float64{1, math.Inf(1)}, 100, 20},
		{"ancho_chico", []float64{1, 2}, 10, 20},
		{"alto_chico", []float64{1, 2}, 100, 4},
		{"ancho_grande", []float64{1, 2}, MaxAncho + 1, 20},
		{"alto_grande", []float64{1, 2}, 100, MaxAlto + 1},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			if _, err := SparklineSVG(tc.vals, tc.w, tc.h, ""); err == nil {
				t.Fatalf("esperaba error para caso %s", tc.nombre)
			}
		})
	}
}

func TestMatrizConfusionSVGBasico(t *testing.T) {
	clases := []string{"Gato", "Perro", "Ave"}
	matriz := [][]int{
		{18, 2, 0},
		{1, 15, 4},
		{0, 2, 18},
	}
	op := Opciones{Titulo: "Clasificador v1", Ancho: 500, Alto: 400}
	svg, err := MatrizConfusionSVG(clases, matriz, op)
	if err != nil {
		t.Fatalf("MatrizConfusionSVG falló: %v", err)
	}
	validarXML(t, svg)

	for _, want := range []string{
		`width="500"`,
		`height="400"`,
		`Clasificador v1`,
		`class="celda diagonal"`,
		`Gato × Gato: 18 (90.0%)`,
		`Perro × Ave: 4 (20.0%)`,
		`>Real</text>`,
		`>Predicha</text>`,
		`exactitud 85.0% (51/60)`,
		`id="escala-confusion"`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG no contiene %q\n%s", want, svg)
		}
	}

	if got := strings.Count(svg, `class="celda diagonal"`); got != len(clases) {
		t.Errorf("esperaba %d celdas diagonales, obtuve %d", len(clases), got)
	}

	svg2, err := MatrizConfusionSVG(clases, matriz, op)
	if err != nil || svg != svg2 {
		t.Fatalf("MatrizConfusionSVG no es determinista")
	}
}

func TestMatrizConfusionSVGEscapeYCeros(t *testing.T) {
	clases := []string{"A<1>", "B&2"}
	matriz := [][]int{{0, 0}, {0, 0}}
	op := Opciones{
		Titulo: "Matriz <test> & \"demo\"",
		EjeX:   "Pred",
		EjeY:   "True",
	}
	svg, err := MatrizConfusionSVG(clases, matriz, op)
	if err != nil {
		t.Fatalf("MatrizConfusionSVG con ceros falló: %v", err)
	}
	validarXML(t, svg)
	for _, want := range []string{
		"Matriz &lt;test&gt; &amp; &quot;demo&quot;",
		"A&lt;1&gt;",
		"B&amp;2",
		">Pred</text>",
		">True</text>",
		"exactitud 0.0% (0/0)",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG no contiene %q\n%s", want, svg)
		}
	}
	if strings.Contains(svg, "NaN") || strings.Contains(svg, "Inf") {
		t.Errorf("SVG contiene NaN/Inf:\n%s", svg)
	}
}

func TestMatrizConfusionSVGErrores(t *testing.T) {
	casos := []struct {
		nombre string
		clases []string
		matriz [][]int
		op     Opciones
	}{
		{"sin_clases", nil, nil, Opciones{}},
		{"filas_distintas", []string{"A", "B"}, [][]int{{1, 0}}, Opciones{}},
		{"cols_distintas", []string{"A", "B"}, [][]int{{1, 0}, {0}}, Opciones{}},
		{"negativo", []string{"A", "B"}, [][]int{{1, -1}, {0, 2}}, Opciones{}},
		{"dims_chicas", []string{"A", "B"}, [][]int{{1, 0}, {0, 1}}, Opciones{Ancho: 100, Alto: 100}},
		{"dims_grandes", []string{"A", "B"}, [][]int{{1, 0}, {0, 1}}, Opciones{Ancho: MaxAncho + 1, Alto: 400}},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			if _, err := MatrizConfusionSVG(tc.clases, tc.matriz, tc.op); err == nil {
				t.Fatalf("esperaba error para caso %s", tc.nombre)
			}
		})
	}
}
