package graficos

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"image/png"
	"math"
	"os"
	"strings"
	"testing"
)

var (
	etiquetasPrueba = []string{"Ene", "Feb", "Mar", "Abr"}
	seriesPrueba    = []Serie{
		{Nombre: "Cosecha", Valores: []float64{12, 19, -4, 15}},
		{Nombre: "Meta", Valores: []float64{10, 14, 14, 18}},
	}
	seriesXYPrueba = []SerieXY{
		{Nombre: "Lote A", Puntos: []Punto{{1, 2.1}, {2, 3.9}, {3, 6.2}, {4, 7.8}, {5, 10.1}}},
		{Nombre: "Lote B", Puntos: []Punto{{1, 5}, {2, 5.5}, {3, 6.5}, {4, 8}, {5, 9.5}}},
	}
	valoresPrueba = []float64{12.5, 9, 14.25, 11, 18.75, 10.5, 13, 16.5, 8.25, 15, 12, 19.5, 11.75, 14, 10, 17.25, 13.5, 9.75, 15.5, 42}
	opPrueba      = Opciones{Titulo: "Cosecha & meta <2026>", EjeX: "Mes", EjeY: "kg", Ancho: 800, Alto: 500}
)

// contarClases parsea el SVG como XML (falla si no es válido) y cuenta
// elementos por atributo class.
func contarClases(t *testing.T, svg []byte) map[string]int {
	t.Helper()
	dec := xml.NewDecoder(bytes.NewReader(svg))
	conteo := map[string]int{}
	raiz := ""
	for {
		tok, err := dec.Token()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			t.Fatalf("SVG no es XML válido: %v", err)
		}
		if se, ok := tok.(xml.StartElement); ok {
			if raiz == "" {
				raiz = se.Name.Local
			}
			for _, a := range se.Attr {
				if a.Name.Local == "class" {
					conteo[a.Value]++
				}
			}
		}
	}
	if raiz != "svg" {
		t.Fatalf("raíz XML = %q, se esperaba svg", raiz)
	}
	return conteo
}

func TestBarrasSVG(t *testing.T) {
	svg, err := BarrasSVG(etiquetasPrueba, seriesPrueba, opPrueba)
	if err != nil {
		t.Fatal(err)
	}
	c := contarClases(t, svg)
	if c["barra"] != 8 || c["categoria"] != 4 || c["leyenda-marca"] != 2 || c["titulo"] != 1 {
		t.Errorf("conteos inesperados: %v", c)
	}
	if c["eje-x"] != 1 || c["eje-y"] != 1 || c["etiqueta-x"] != 1 || c["etiqueta-y"] != 1 || c["marca-y"] < 3 {
		t.Errorf("ejes/etiquetas inesperados: %v", c)
	}
	if !strings.Contains(string(svg), "Cosecha &amp; meta &lt;2026&gt;") {
		t.Error("el título no quedó escapado en XML")
	}
	if !strings.Contains(string(svg), PaletaAccesible[0]) || !strings.Contains(string(svg), PaletaAccesible[1]) {
		t.Error("no se usó la paleta accesible")
	}
}

func TestLineasYDispersionSVG(t *testing.T) {
	svg, err := LineasSVG(seriesXYPrueba, opPrueba)
	if err != nil {
		t.Fatal(err)
	}
	c := contarClases(t, svg)
	if c["linea-serie"] != 2 || c["punto"] != 10 || c["marca-x"] < 3 {
		t.Errorf("líneas: conteos inesperados: %v", c)
	}

	svg, err = DispersionSVG(seriesXYPrueba, true, opPrueba)
	if err != nil {
		t.Fatal(err)
	}
	c = contarClases(t, svg)
	if c["punto"] != 10 || c["regresion"] != 2 {
		t.Errorf("dispersión con regresión: conteos inesperados: %v", c)
	}

	svg, err = DispersionSVG(seriesXYPrueba, false, opPrueba)
	if err != nil {
		t.Fatal(err)
	}
	if contarClases(t, svg)["regresion"] != 0 {
		t.Error("sin regresión no debe haber recta")
	}
}

func TestHistogramaYCajaSVG(t *testing.T) {
	svg, err := HistogramaSVG(valoresPrueba, 6, opPrueba)
	if err != nil {
		t.Fatal(err)
	}
	if c := contarClases(t, svg); c["bin"] != 6 {
		t.Errorf("histograma: bins = %d, se esperaban 6", c["bin"])
	}
	svg, err = HistogramaSVG(valoresPrueba, 0, opPrueba) // Sturges: ceil(log2 20)+1 = 6
	if err != nil {
		t.Fatal(err)
	}
	if c := contarClases(t, svg); c["bin"] != 6 {
		t.Errorf("histograma Sturges: bins = %d, se esperaban 6", c["bin"])
	}

	svg, err = CajaSVG([]Grupo{
		{Nombre: "Lote A", Valores: valoresPrueba},
		{Nombre: "Lote B", Valores: []float64{5, 6, 7, 8, 9, 10}},
	}, opPrueba)
	if err != nil {
		t.Fatal(err)
	}
	c := contarClases(t, svg)
	if c["caja"] != 2 || c["mediana"] != 2 || c["bigote"] != 2 || c["categoria"] != 2 {
		t.Errorf("caja: conteos inesperados: %v", c)
	}
	if c["atipico"] != 1 { // el 42 del lote A
		t.Errorf("caja: atípicos = %d, se esperaba 1", c["atipico"])
	}
}

func TestPNGDecodificableYDimensiones(t *testing.T) {
	casos := map[string]func() ([]byte, error){
		"barras":     func() ([]byte, error) { return BarrasPNG(etiquetasPrueba, seriesPrueba, opPrueba) },
		"lineas":     func() ([]byte, error) { return LineasPNG(seriesXYPrueba, opPrueba) },
		"dispersion": func() ([]byte, error) { return DispersionPNG(seriesXYPrueba, true, opPrueba) },
	}
	for nombre, fn := range casos {
		datos, err := fn()
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(datos))
		if err != nil {
			t.Fatalf("%s: PNG no decodificable: %v", nombre, err)
		}
		if cfg.Width != 800 || cfg.Height != 500 {
			t.Errorf("%s: dimensiones %dx%d, se esperaba 800x500", nombre, cfg.Width, cfg.Height)
		}
		img, err := png.Decode(bytes.NewReader(datos))
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		noBlancos := 0
		for y := 0; y < cfg.Height; y += 3 {
			for x := 0; x < cfg.Width; x += 3 {
				r, g, b, _ := img.At(x, y).RGBA()
				if r < 0xF000 || g < 0xF000 || b < 0xF000 {
					noBlancos++
				}
			}
		}
		if noBlancos < 500 {
			t.Errorf("%s: solo %d píxeles no blancos muestreados, gráfico sospechosamente vacío", nombre, noBlancos)
		}
	}
}

func TestDeterminismoByteAByte(t *testing.T) {
	generadores := map[string]func() ([]byte, error){
		"barras-svg":     func() ([]byte, error) { return BarrasSVG(etiquetasPrueba, seriesPrueba, opPrueba) },
		"lineas-svg":     func() ([]byte, error) { return LineasSVG(seriesXYPrueba, opPrueba) },
		"dispersion-svg": func() ([]byte, error) { return DispersionSVG(seriesXYPrueba, true, opPrueba) },
		"histograma-svg": func() ([]byte, error) { return HistogramaSVG(valoresPrueba, 6, opPrueba) },
		"caja-svg": func() ([]byte, error) {
			return CajaSVG([]Grupo{{Nombre: "A", Valores: valoresPrueba}}, opPrueba)
		},
		"barras-png":     func() ([]byte, error) { return BarrasPNG(etiquetasPrueba, seriesPrueba, opPrueba) },
		"lineas-png":     func() ([]byte, error) { return LineasPNG(seriesXYPrueba, opPrueba) },
		"dispersion-png": func() ([]byte, error) { return DispersionPNG(seriesXYPrueba, true, opPrueba) },
	}
	for nombre, fn := range generadores {
		a, err := fn()
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		b, err := fn()
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		if !bytes.Equal(a, b) {
			t.Errorf("%s: salida no determinista (%d vs %d bytes)", nombre, len(a), len(b))
		}
	}
}

func TestErrores(t *testing.T) {
	if _, err := BarrasSVG(nil, seriesPrueba, opPrueba); err == nil {
		t.Error("barras sin categorías debe fallar")
	}
	if _, err := BarrasSVG(etiquetasPrueba, []Serie{{Nombre: "X", Valores: []float64{1}}}, opPrueba); err == nil {
		t.Error("barras con longitudes distintas debe fallar")
	}
	if _, err := LineasSVG(nil, opPrueba); err == nil {
		t.Error("líneas sin series debe fallar")
	}
	if _, err := DispersionSVG([]SerieXY{{Nombre: "X", Puntos: []Punto{{math.NaN(), 1}}}}, false, opPrueba); err == nil {
		t.Error("dispersión con NaN debe fallar")
	}
	if _, err := HistogramaSVG(nil, 5, opPrueba); err == nil {
		t.Error("histograma vacío debe fallar")
	}
	if _, err := CajaSVG(nil, opPrueba); err == nil {
		t.Error("caja sin grupos debe fallar")
	}
	if _, err := BarrasPNG(etiquetasPrueba, seriesPrueba, Opciones{Ancho: 100, Alto: 100}); err == nil {
		t.Error("dimensiones demasiado pequeñas debe fallar")
	}
	if _, _, _, err := RegresionLineal([]Punto{{1, 1}}); err == nil {
		t.Error("regresión con un punto debe fallar")
	}
	if _, _, _, err := RegresionLineal([]Punto{{2, 1}, {2, 3}}); err == nil {
		t.Error("regresión con x constante debe fallar")
	}
}

func TestNumericoConocido(t *testing.T) {
	// Cuartiles tipo 7 de 1..4: Q1=1.75, mediana=2.5, Q3=3.25
	q1, med, q3, err := Cuartiles([]float64{4, 1, 3, 2})
	if err != nil || q1 != 1.75 || med != 2.5 || q3 != 3.25 {
		t.Errorf("cuartiles 1..4 = %v %v %v (%v)", q1, med, q3, err)
	}
	// Regresión perfecta y=2x+1
	pend, inter, r2, err := RegresionLineal([]Punto{{0, 1}, {1, 3}, {2, 5}, {3, 7}})
	if err != nil || pend != 2 || inter != 1 || r2 != 1 {
		t.Errorf("regresión perfecta = %v %v %v (%v)", pend, inter, r2, err)
	}
	// Bins: conteos suman n y el máximo cae en el último bin
	bordes, conteos, err := BinsHistograma(valoresPrueba, 6)
	if err != nil {
		t.Fatal(err)
	}
	suma := 0
	for _, c := range conteos {
		suma += c
	}
	if suma != len(valoresPrueba) || len(bordes) != 7 || bordes[6] != 42 {
		t.Errorf("bins: suma=%d bordes=%v", suma, bordes)
	}
	// Todos iguales: un bin
	_, conteos, err = BinsHistograma([]float64{7, 7, 7}, 5)
	if err != nil || len(conteos) != 1 || conteos[0] != 3 {
		t.Errorf("bins constantes: %v (%v)", conteos, err)
	}
	// Escala: extremos exactos
	esc := EscalaLineal{D0: 0, D1: 20, R0: 444, R1: 52}
	if esc.Mapear(0) != 444 || esc.Mapear(20) != 52 || esc.Mapear(10) != 248 {
		t.Error("escala lineal incorrecta en extremos/medio")
	}
	// Ticks cubren el rango con paso uniforme
	ticks := TicksBonitos(-3.2, 47.8, 5)
	if ticks[0] > -3.2 || ticks[len(ticks)-1] < 47.8 {
		t.Errorf("ticks no cubren: %v", ticks)
	}
	paso := ticks[1] - ticks[0]
	for i := 2; i < len(ticks); i++ {
		if math.Abs(ticks[i]-ticks[i-1]-paso) > 1e-9 {
			t.Errorf("paso de ticks no uniforme: %v", ticks)
		}
	}
}

// TestParidadPython compara el núcleo numérico contra el oráculo en
// Python stdlib sobre los mismos datos sintéticos (testdata/datos.json).
// El oráculo no se embarca en el repo (0.28): su salida quedó como
// fixture testdata/paridad.json y la prueba la lee, sin ejecutar
// Python, igual que series/estadistica/geo.
func TestParidadPython(t *testing.T) {
	crudo, err := os.ReadFile("testdata/datos.json")
	if err != nil {
		t.Fatal(err)
	}
	var datos struct {
		Valores []float64    `json:"valores"`
		NBins   int          `json:"n_bins"`
		Puntos  [][2]float64 `json:"puntos"`
		Escala  struct {
			D0, D1, R0, R1 float64
			Muestras       []float64 `json:"muestras"`
		} `json:"escala"`
		Ticks struct {
			Min, Max float64
			Objetivo int `json:"objetivo"`
		} `json:"ticks"`
	}
	if err := json.Unmarshal(crudo, &datos); err != nil {
		t.Fatal(err)
	}
	salida, err := os.ReadFile("testdata/paridad.json")
	if err != nil {
		t.Fatal(err)
	}
	var oraculo struct {
		Cuartiles []float64 `json:"cuartiles"`
		Bigotes   []float64 `json:"bigotes"`
		Atipicos  []float64 `json:"atipicos"`
		Bordes    []float64 `json:"bordes"`
		Conteos   []int     `json:"conteos"`
		Regresion []float64 `json:"regresion"`
		Ticks     []float64 `json:"ticks"`
		Mapeos    []float64 `json:"mapeos"`
	}
	if err := json.Unmarshal(salida, &oraculo); err != nil {
		t.Fatal(err)
	}

	comparaciones, coincidencias := 0, 0
	cerca := func(nombre string, obtenido, esperado float64) {
		comparaciones++
		if math.Abs(obtenido-esperado) <= 1e-9 {
			coincidencias++
		} else {
			t.Errorf("%s: Go=%v Python=%v", nombre, obtenido, esperado)
		}
	}
	serie := func(nombre string, obtenidos, esperados []float64) {
		if len(obtenidos) != len(esperados) {
			t.Errorf("%s: longitudes %d (Go) vs %d (Python)", nombre, len(obtenidos), len(esperados))
			return
		}
		for i := range obtenidos {
			cerca(nombre, obtenidos[i], esperados[i])
		}
	}

	q1, med, q3, err := Cuartiles(datos.Valores)
	if err != nil {
		t.Fatal(err)
	}
	serie("cuartiles", []float64{q1, med, q3}, oraculo.Cuartiles)

	res, err := ResumenCaja(datos.Valores)
	if err != nil {
		t.Fatal(err)
	}
	serie("bigotes", []float64{res.BigoteInf, res.BigoteSup}, oraculo.Bigotes)
	serie("atipicos", res.Atipicos, oraculo.Atipicos)

	bordes, conteos, err := BinsHistograma(datos.Valores, datos.NBins)
	if err != nil {
		t.Fatal(err)
	}
	serie("bordes", bordes, oraculo.Bordes)
	if len(conteos) != len(oraculo.Conteos) {
		t.Fatalf("conteos: longitudes %d vs %d", len(conteos), len(oraculo.Conteos))
	}
	for i := range conteos {
		comparaciones++
		if conteos[i] == oraculo.Conteos[i] {
			coincidencias++
		} else {
			t.Errorf("conteos[%d]: Go=%d Python=%d", i, conteos[i], oraculo.Conteos[i])
		}
	}

	puntos := make([]Punto, len(datos.Puntos))
	for i, p := range datos.Puntos {
		puntos[i] = Punto{p[0], p[1]}
	}
	pend, inter, r2, err := RegresionLineal(puntos)
	if err != nil {
		t.Fatal(err)
	}
	serie("regresion", []float64{pend, inter, r2}, oraculo.Regresion)

	serie("ticks", TicksBonitos(datos.Ticks.Min, datos.Ticks.Max, datos.Ticks.Objetivo), oraculo.Ticks)

	esc := EscalaLineal{D0: datos.Escala.D0, D1: datos.Escala.D1, R0: datos.Escala.R0, R1: datos.Escala.R1}
	mapeos := make([]float64, len(datos.Escala.Muestras))
	for i, m := range datos.Escala.Muestras {
		mapeos[i] = esc.Mapear(m)
	}
	serie("mapeos-escala", mapeos, oraculo.Mapeos)

	t.Logf("paridad Python stdlib: %d/%d comparaciones coinciden (tol 1e-9)", coincidencias, comparaciones)
	if coincidencias != comparaciones {
		t.Errorf("paridad incompleta: %d/%d", coincidencias, comparaciones)
	}
}
