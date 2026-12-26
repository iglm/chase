package graficos

import (
	"math"
	"strings"
	"testing"
)

func TestVelasSVGHappyPath(t *testing.T) {
	velas := []Vela{
		{Etiqueta: "Lun", Apertura: 100, Maximo: 112, Minimo: 98, Cierre: 110, Volumen: 1200},
		{Etiqueta: "Mar", Apertura: 110, Maximo: 115, Minimo: 102, Cierre: 104, Volumen: 950},
		{Etiqueta: "Mié", Apertura: 104, Maximo: 108, Minimo: 100, Cierre: 104, Volumen: 500},
	}
	svg, err := VelasSVG(velas, Opciones{Titulo: "Precio OHLC", EjeX: "Día", EjeY: "USD"})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	for _, want := range []string{
		`<svg `,
		`role="img"`,
		`#009E73`,
		`#D55E00`,
		`class="vela"`,
		`class="mecha"`,
		`class="cuerpo"`,
		`class="volumen"`,
		`class="eje-volumen-y"`,
		`<title>Lun O=100 H=112 L=98 C=110 V=1200</title>`,
		`<title>Mar O=110 H=115 L=102 C=104 V=950</title>`,
		`<title>Mié O=104 H=108 L=100 C=104 V=500</title>`,
		`</svg>`,
	} {
		if !strings.Contains(svg, want) {
			t.Fatalf("SVG sin %q:\n%s", want, svg)
		}
	}
	if strings.Count(svg, `class="vela"`) != len(velas) {
		t.Fatalf("esperaba %d velas, obtuve %d", len(velas), strings.Count(svg, `class="vela"`))
	}

	// Determinismo byte a byte.
	svg2, err := VelasSVG(velas, Opciones{Titulo: "Precio OHLC", EjeX: "Día", EjeY: "USD"})
	if err != nil {
		t.Fatalf("error inesperado en segunda ejecución: %v", err)
	}
	if svg != svg2 {
		t.Fatal("salida no determinista")
	}
}

func TestVelasSVGSinVolumen(t *testing.T) {
	velas := []Vela{
		{Etiqueta: "D1", Apertura: 10, Maximo: 14, Minimo: 9, Cierre: 13},
		{Etiqueta: "D2", Apertura: 13, Maximo: 15, Minimo: 10, Cierre: 11},
	}
	svg, err := VelasSVG(velas, Opciones{Titulo: "Solo OHLC"})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if strings.Contains(svg, `class="volumen"`) || strings.Contains(svg, `class="eje-volumen-y"`) {
		t.Fatalf("no debería incluir subpanel de volumen cuando todos los volúmenes son 0:\n%s", svg)
	}
	if !strings.Contains(svg, `<title>D1 O=10 H=14 L=9 C=13 V=0</title>`) {
		t.Fatalf("tooltip faltante:\n%s", svg)
	}
}

func TestVelasSVGEscaping(t *testing.T) {
	velas := []Vela{
		{Etiqueta: `A & <B> "C"`, Apertura: 50, Maximo: 55, Minimo: 48, Cierre: 52, Volumen: 10},
	}
	svg, err := VelasSVG(velas, Opciones{Titulo: `Velas <script> & "x"`})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	for _, bad := range []string{`<script>`, `A & <B> "C"`} {
		if strings.Contains(svg, bad) {
			t.Fatalf("SVG contiene texto sin escapar %q:\n%s", bad, svg)
		}
	}
	for _, want := range []string{`A &amp; &lt;B&gt; &quot;C&quot;`, `Velas &lt;script&gt; &amp; &quot;x&quot;`} {
		if !strings.Contains(svg, want) {
			t.Fatalf("SVG sin escape esperado %q:\n%s", want, svg)
		}
	}
}

func TestVelasSVGInvalidInput(t *testing.T) {
	demasiadas := make([]Vela, MaxVelas+1)
	for i := range demasiadas {
		demasiadas[i] = Vela{Apertura: 1, Maximo: 2, Minimo: 0, Cierre: 1.5}
	}
	casos := []struct {
		nombre string
		velas  []Vela
		opts   Opciones
	}{
		{"vacío", nil, Opciones{}},
		{"máximo < mínimo", []Vela{{Apertura: 10, Maximo: 9, Minimo: 11, Cierre: 10}}, Opciones{}},
		{"máximo < cierre", []Vela{{Apertura: 10, Maximo: 11, Minimo: 9, Cierre: 12}}, Opciones{}},
		{"mínimo > apertura", []Vela{{Apertura: 8, Maximo: 12, Minimo: 9, Cierre: 11}}, Opciones{}},
		{"volumen negativo", []Vela{{Apertura: 10, Maximo: 12, Minimo: 9, Cierre: 11, Volumen: -1}}, Opciones{}},
		{"NaN", []Vela{{Apertura: math.NaN(), Maximo: 12, Minimo: 9, Cierre: 11}}, Opciones{}},
		{"Inf", []Vela{{Apertura: 10, Maximo: math.Inf(1), Minimo: 9, Cierre: 11}}, Opciones{}},
		{"excede MaxVelas", demasiadas, Opciones{}},
		{"dimensiones inválidas", []Vela{{Apertura: 10, Maximo: 12, Minimo: 9, Cierre: 11}}, Opciones{Ancho: 100, Alto: 100}},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			if _, err := VelasSVG(tc.velas, tc.opts); err == nil {
				t.Fatalf("esperaba error para caso %q", tc.nombre)
			}
		})
	}
}
