package graficos

import (
	"math"
	"strings"
	"testing"
)

func TestHeatmapSVGHappyPath(t *testing.T) {
	filas := []string{"Lote A", "Lote B", "Lote C"}
	cols := []string{"Ene", "Feb", "Mar", "Abr"}
	matriz := [][]float64{
		{10, 20, 30, 40},
		{15, 25, 35, 45},
		{5, 10, 15, 50},
	}
	opts := Opciones{Titulo: "Rendimiento & Calor <2026>", EjeX: "Mes", EjeY: "Lote", Ancho: 800, Alto: 500}

	svg, err := HeatmapSVG(filas, cols, matriz, opts)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	c := contarClases(t, []byte(svg))
	if c["celda"] != 12 {
		t.Errorf("celdas = %d, se esperaban 12", c["celda"])
	}
	if c["etiqueta-fila"] != 3 || c["etiqueta-columna"] != 4 {
		t.Errorf("etiquetas fila/columna inesperadas: %v", c)
	}
	if c["leyenda-barra"] != 1 || c["leyenda-min"] != 1 || c["leyenda-max"] != 1 {
		t.Errorf("leyenda incompleta: %v", c)
	}
	if c["leyenda-cero"] != 0 {
		t.Errorf("escala secuencial no debería incluir marca 0: %v", c)
	}
	if c["titulo"] != 1 || c["etiqueta-x"] != 1 || c["etiqueta-y"] != 1 {
		t.Errorf("título/ejes inesperados: %v", c)
	}
	if !strings.Contains(svg, "Rendimiento &amp; Calor &lt;2026&gt;") {
		t.Error("título no escapado en XML")
	}
	if !strings.Contains(svg, "<title>Lote A × Ene: 10</title>") {
		t.Error("falta tooltip <title> de celda esperada")
	}
	if !strings.Contains(svg, `class="leyenda-min"`) || !strings.Contains(svg, ">5</text>") {
		t.Error("leyenda min no refleja el valor mínimo 5")
	}
	if !strings.Contains(svg, `class="leyenda-max"`) || !strings.Contains(svg, ">50</text>") {
		t.Error("leyenda max no refleja el valor máximo 50")
	}

	// Determinismo byte a byte
	svg2, err := HeatmapSVG(filas, cols, matriz, opts)
	if err != nil {
		t.Fatal(err)
	}
	if svg != svg2 {
		t.Error("HeatmapSVG no es determinista")
	}
}

func TestHeatmapSVGDivergenteCorrelacion(t *testing.T) {
	vars := []string{"X", "Y", "Z"}
	corr := [][]float64{
		{1.0, -0.8, 0.0},
		{-0.8, 1.0, 0.5},
		{0.0, 0.5, 1.0},
	}
	// Añadir un -1 para cubrir el rango exacto -1..1
	corr[0][1], corr[1][0] = -1.0, -1.0

	svg, err := HeatmapSVG(vars, vars, corr, Opciones{Titulo: "Correlación"})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	c := contarClases(t, []byte(svg))
	if c["celda"] != 9 {
		t.Errorf("celdas = %d, se esperaban 9", c["celda"])
	}
	if c["leyenda-cero"] != 1 {
		t.Errorf("escala divergente debe mostrar marca 0, obtuvo %d", c["leyenda-cero"])
	}
	if !strings.Contains(svg, hmDivNeg.hex()) || !strings.Contains(svg, hmDivPos.hex()) || !strings.Contains(svg, hmDivMid.hex()) {
		t.Error("escala divergente no usa los colores extremos y neutro esperados")
	}
	if !strings.Contains(svg, "<title>X × Y: -1</title>") {
		t.Error("falta tooltip para celda de correlación -1")
	}
	if !strings.Contains(svg, `>-1</text>`) || !strings.Contains(svg, `>1</text>`) {
		t.Error("leyenda divergente debe mostrar -1 y 1")
	}
}

func TestHeatmapSVGDimensionesInvalidas(t *testing.T) {
	casos := []struct {
		nombre string
		filas  []string
		cols   []string
		matriz [][]float64
		opts   Opciones
	}{
		{"sin filas", nil, []string{"A"}, [][]float64{}, Opciones{}},
		{"sin columnas", []string{"A"}, nil, [][]float64{{}}, Opciones{}},
		{"filas matriz no coinciden", []string{"A", "B"}, []string{"C"}, [][]float64{{1}}, Opciones{}},
		{"columnas matriz no coinciden", []string{"A"}, []string{"C", "D"}, [][]float64{{1}}, Opciones{}},
		{"valor NaN", []string{"A"}, []string{"C"}, [][]float64{{math.NaN()}}, Opciones{}},
		{"valor Inf", []string{"A"}, []string{"C"}, [][]float64{{math.Inf(1)}}, Opciones{}},
		{"ancho menor al minimo", []string{"A"}, []string{"C"}, [][]float64{{1}}, Opciones{Ancho: 100, Alto: 300}},
		{"alto menor al minimo", []string{"A"}, []string{"C"}, [][]float64{{1}}, Opciones{Ancho: 300, Alto: 100}},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			if _, err := HeatmapSVG(tc.filas, tc.cols, tc.matriz, tc.opts); err == nil {
				t.Errorf("%s: se esperaba error", tc.nombre)
			}
		})
	}
}

func TestTooltipsLineasYDispersionSVG(t *testing.T) {
	svgLineas, err := LineasSVG(seriesXYPrueba, opPrueba)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svgLineas), "<title>Lote A (1, 2.1)</title>") {
		t.Error("LineasSVG no incluye <title> en <circle>")
	}

	svgDisp, err := DispersionSVG(seriesXYPrueba, false, opPrueba)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svgDisp), "<title>Lote B (5, 9.5)</title>") {
		t.Error("DispersionSVG no incluye <title> en <circle>")
	}
}
