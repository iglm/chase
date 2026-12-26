package trading

import (
	"math"
	"strings"
	"testing"
)

func TestKellyPaper(t *testing.T) {
	// Caso positivo sin saturar: p=0.6, avgWin=2, avgLoss=1 => b=2, f = 0.6 - 0.4/2 = 0.4.
	f, ok := KellyPaper(0.6, 2, 1, 0.5)
	if !ok || math.Abs(f-0.4) > 1e-9 {
		t.Fatalf("KellyPaper(0.6, 2, 1, 0.5) = (%v, %v), esperaba (0.4, true)", f, ok)
	}

	// Caso saturado por maxFraction.
	f, ok = KellyPaper(0.6, 2, 1, 0.25)
	if !ok || math.Abs(f-0.25) > 1e-9 {
		t.Fatalf("KellyPaper acotado = (%v, %v), esperaba (0.25, true)", f, ok)
	}

	// Esperanza <= 0 devuelve (0, true).
	f, ok = KellyPaper(0.3, 1, 1, 0.5)
	if !ok || f != 0 {
		t.Fatalf("KellyPaper esperanza negativa = (%v, %v), esperaba (0, true)", f, ok)
	}

	// maxFraction > 1 se limita a 1.
	f, ok = KellyPaper(1.0, 2, 1, 2.0)
	if !ok || math.Abs(f-1.0) > 1e-9 {
		t.Fatalf("KellyPaper maxFraction > 1 = (%v, %v), esperaba (1.0, true)", f, ok)
	}

	// Entradas inválidas.
	invalids := [][4]float64{
		{-0.1, 1, 1, 0.5},
		{1.1, 1, 1, 0.5},
		{0.5, 0, 1, 0.5},
		{0.5, 1, 0, 0.5},
		{0.5, 1, -1, 0.5},
		{0.5, 1, 1, 0},
		{0.5, 1, 1, -0.2},
		{math.NaN(), 1, 1, 0.5},
		{0.5, math.Inf(1), 1, 0.5},
		{0.5, 1, math.NaN(), 0.5},
		{0.5, 1, 1, math.Inf(-1)},
	}
	for _, tc := range invalids {
		if got, ok := KellyPaper(tc[0], tc[1], tc[2], tc[3]); ok || got != 0 {
			t.Errorf("KellyPaper(%v) = (%v, %v), esperaba (0, false)", tc, got, ok)
		}
	}
}

func TestSortinoRatio(t *testing.T) {
	// Caso conocido: returns = [0.02, -0.01, 0.03, -0.02], rf = 0
	// mean = 0.005, downside = sqrt((0.0001 + 0.0004) / 4) = sqrt(0.000125)
	got := SortinoRatio([]float64{0.02, -0.01, 0.03, -0.02}, 0)
	want := 0.005 / math.Sqrt(0.000125)
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("SortinoRatio = %v, esperaba %v", got, want)
	}

	// Con rf > 0.
	gotRF := SortinoRatio([]float64{0.02, 0.00, 0.04, 0.02}, 0.01)
	// excess = [0.01, -0.01, 0.03, 0.01] => mean = 0.01, dd = sqrt(0.0001/4) = 0.005 => 2.0
	if math.Abs(gotRF-2.0) > 1e-9 {
		t.Fatalf("SortinoRatio con rf = %v, esperaba 2.0", gotRF)
	}

	// Sin retornos bajo rf => desviación bajista 0 => devuelve 0.
	if v := SortinoRatio([]float64{0.01, 0.02, 0.03}, 0); v != 0 {
		t.Errorf("SortinoRatio sin pérdidas = %v, esperaba 0", v)
	}

	// Serie vacía o valores no finitos => 0.
	if v := SortinoRatio(nil, 0); v != 0 {
		t.Errorf("SortinoRatio nil = %v, esperaba 0", v)
	}
	if v := SortinoRatio([]float64{0.01, math.NaN(), -0.01}, 0); v != 0 {
		t.Errorf("SortinoRatio NaN = %v, esperaba 0", v)
	}
	if v := SortinoRatio([]float64{0.01, -0.01}, math.Inf(1)); v != 0 {
		t.Errorf("SortinoRatio rf Inf = %v, esperaba 0", v)
	}
}

func TestCalmarRatio(t *testing.T) {
	r, ok := CalmarRatio(0.24, 0.12)
	if !ok || math.Abs(r-2.0) > 1e-9 {
		t.Fatalf("CalmarRatio(0.24, 0.12) = (%v, %v), esperaba (2.0, true)", r, ok)
	}

	r, ok = CalmarRatio(-0.10, 0.20)
	if !ok || math.Abs(r+0.5) > 1e-9 {
		t.Fatalf("CalmarRatio(-0.10, 0.20) = (%v, %v), esperaba (-0.5, true)", r, ok)
	}

	for _, tc := range [][2]float64{
		{0.10, 0},
		{0.10, -0.05},
		{math.NaN(), 0.10},
		{0.10, math.Inf(1)},
	} {
		if got, ok := CalmarRatio(tc[0], tc[1]); ok || got != 0 {
			t.Errorf("CalmarRatio(%v) = (%v, %v), esperaba (0, false)", tc, got, ok)
		}
	}
}

func TestEquityCurveSVG(t *testing.T) {
	svg := EquityCurveSVG([]float64{1000, 1050, 980, 1020, 1100}, "Paper <Test> & Co")
	checks := []string{
		"<svg",
		"</svg>",
		"Paper &lt;Test&gt; &amp; Co",
		`class="drawdown-area"`,
		`class="peak-line"`,
		`class="equity-line"`,
		"Max DD: 6.67%",
	}
	for _, c := range checks {
		if !strings.Contains(svg, c) {
			t.Errorf("SVG no contiene %q:\n%s", c, svg)
		}
	}
	if strings.Contains(svg, "NaN") {
		t.Errorf("SVG contiene NaN:\n%s", svg)
	}

	// Serie vacía.
	empty := EquityCurveSVG(nil, "")
	if !strings.Contains(empty, "<svg") || !strings.Contains(empty, "Sin datos") || !strings.Contains(empty, "</svg>") {
		t.Errorf("SVG vacío inesperado:\n%s", empty)
	}

	// Un solo punto.
	single := EquityCurveSVG([]float64{500}, "Único")
	if !strings.Contains(single, `class="equity-point"`) || strings.Contains(single, "NaN") {
		t.Errorf("SVG de un punto inesperado:\n%s", single)
	}

	// Datos inválidos.
	bad := EquityCurveSVG([]float64{100, math.NaN(), 120}, "Malo")
	if !strings.Contains(bad, "Datos inválidos") || strings.Contains(bad, "NaN") {
		t.Errorf("SVG con NaN inesperado:\n%s", bad)
	}
}
