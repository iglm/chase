package graficos

import (
	"encoding/xml"
	"math"
	"strings"
	"testing"
)

func validarXMLApiladas(t *testing.T, svg string) {
	t.Helper()
	var v any
	if err := xml.Unmarshal([]byte(svg), &v); err != nil {
		t.Fatalf("SVG inválido como XML: %v\n%s", err, svg)
	}
}

func TestBarrasApiladasSVG(t *testing.T) {
	etiquetas := []string{"Q1", "Q2", "Q3"}
	series := []Serie{
		{Nombre: "Ventas <A>", Valores: []float64{10, 20, 15}},
		{Nombre: "Servicios & B", Valores: []float64{5, 10, 25}},
	}
	op := Opciones{Titulo: "Resumen Trimestral", EjeX: "Trimestre", EjeY: "Monto"}

	svg, err := BarrasApiladasSVG(etiquetas, series, op)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	validarXMLApiladas(t, svg)

	for _, want := range []string{
		`class="barra-apilada"`,
		`class="leyenda-marca"`,
		`class="categoria"`,
		`Resumen Trimestral`,
		`Ventas &lt;A&gt;`,
		`Servicios &amp; B`,
		`<title>Q1 Ventas &lt;A&gt;: 10</title>`,
		`<title>Q3 Servicios &amp; B: 25</title>`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("el SVG no contiene %q", want)
		}
	}
	if count := strings.Count(svg, `class="barra-apilada"`); count != 6 {
		t.Errorf("esperaba 6 segmentos de barra apilada, obtuvo %d", count)
	}

	// Determinismo byte a byte.
	svg2, err := BarrasApiladasSVG(etiquetas, series, op)
	if err != nil {
		t.Fatalf("error inesperado en segunda ejecución: %v", err)
	}
	if svg != svg2 {
		t.Error("la salida SVG no es determinista")
	}
}

func TestBarrasApiladasNegativas(t *testing.T) {
	etiquetas := []string{"Ene", "Feb"}
	series := []Serie{
		{Nombre: "Ingresos", Valores: []float64{30, 10}},
		{Nombre: "Costos", Valores: []float64{-12, -25}},
	}
	svg, err := BarrasApiladasSVG(etiquetas, series, Opciones{Titulo: "Balance"})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	validarXMLApiladas(t, svg)
	if !strings.Contains(svg, `class="eje-cero"`) {
		t.Error("esperaba línea eje-cero cuando hay valores negativos")
	}
}

func TestBarrasApiladasErrores(t *testing.T) {
	casos := []struct {
		nombre    string
		etiquetas []string
		series    []Serie
		op        Opciones
	}{
		{"sin etiquetas", nil, []Serie{{Nombre: "A", Valores: []float64{1}}}, Opciones{}},
		{"sin series", []string{"X"}, nil, Opciones{}},
		{"longitud distinta", []string{"X", "Y"}, []Serie{{Nombre: "A", Valores: []float64{1}}}, Opciones{}},
		{"valor NaN", []string{"X"}, []Serie{{Nombre: "A", Valores: []float64{math.NaN()}}}, Opciones{}},
		{"valor Inf", []string{"X"}, []Serie{{Nombre: "A", Valores: []float64{math.Inf(1)}}}, Opciones{}},
		{"dimensiones mínimas", []string{"X"}, []Serie{{Nombre: "A", Valores: []float64{1}}}, Opciones{Ancho: 100, Alto: 100}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if _, err := BarrasApiladasSVG(c.etiquetas, c.series, c.op); err == nil {
				t.Error("esperaba error, obtuvo nil")
			}
		})
	}
}

func TestAreaSVG(t *testing.T) {
	series := []SerieXY{
		{
			Nombre: "Serie <1>",
			Puntos: []Punto{{0, 10}, {1, 25}, {2, 18}},
		},
		{
			Nombre: "Serie & 2",
			Puntos: []Punto{{0, 5}, {1, 12}, {2, 30}},
		},
	}
	op := Opciones{Titulo: "Evolución", EjeX: "Tiempo", EjeY: "Valor"}

	svg, err := AreaSVG(series, op)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	validarXMLApiladas(t, svg)

	for _, want := range []string{
		`class="area-serie"`,
		`class="linea-serie"`,
		`class="punto"`,
		`class="leyenda-marca"`,
		`fill-opacity="0.25"`,
		`Evolución`,
		`Serie &lt;1&gt;`,
		`Serie &amp; 2`,
		`<title>Serie &lt;1&gt; (1, 25)</title>`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("el SVG no contiene %q", want)
		}
	}
	if count := strings.Count(svg, `class="area-serie"`); count != 2 {
		t.Errorf("esperaba 2 áreas, obtuvo %d", count)
	}

	// Determinismo byte a byte.
	svg2, err := AreaSVG(series, op)
	if err != nil {
		t.Fatalf("error inesperado en segunda ejecución: %v", err)
	}
	if svg != svg2 {
		t.Error("la salida SVG no es determinista")
	}
}

func TestAreaSVGNegativosYPuntoUnico(t *testing.T) {
	series := []SerieXY{
		{Nombre: "Delta", Puntos: []Punto{{-2, -5}, {0, 0}, {2, 10}}},
		{Nombre: "Aislado", Puntos: []Punto{{1, 4}}},
	}
	svg, err := AreaSVG(series, Opciones{Titulo: "Mixto"})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	validarXMLApiladas(t, svg)
	if !strings.Contains(svg, `class="eje-cero"`) {
		t.Error("esperaba línea eje-cero cuando hay valores negativos")
	}
}

func TestAreaSVGErrores(t *testing.T) {
	casos := []struct {
		nombre string
		series []SerieXY
		op     Opciones
	}{
		{"sin series", nil, Opciones{}},
		{"serie sin puntos", []SerieXY{{Nombre: "A"}}, Opciones{}},
		{"punto NaN", []SerieXY{{Nombre: "A", Puntos: []Punto{{0, math.NaN()}}}}, Opciones{}},
		{"punto Inf", []SerieXY{{Nombre: "A", Puntos: []Punto{{math.Inf(-1), 1}}}}, Opciones{}},
		{"dimensiones mínimas", []SerieXY{{Nombre: "A", Puntos: []Punto{{0, 1}}}}, Opciones{Ancho: 100, Alto: 100}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if _, err := AreaSVG(c.series, c.op); err == nil {
				t.Error("esperaba error, obtuvo nil")
			}
		})
	}
}
