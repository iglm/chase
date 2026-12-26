package graficos

import (
	"bytes"
	"image/png"
	"math"
	"testing"
)

var pngMagic = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}

func verificarPNG(t *testing.T, datos []byte, ancho, alto int) {
	t.Helper()
	if len(datos) < len(pngMagic) || !bytes.Equal(datos[:len(pngMagic)], pngMagic) {
		t.Fatalf("cabecera PNG inválida: %x", datos[:min(len(datos), len(pngMagic))])
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(datos))
	if err != nil {
		t.Fatalf("PNG no decodificable: %v", err)
	}
	if cfg.Width != ancho || cfg.Height != alto {
		t.Errorf("dimensiones %dx%d, se esperaba %dx%d", cfg.Width, cfg.Height, ancho, alto)
	}
	img, err := png.Decode(bytes.NewReader(datos))
	if err != nil {
		t.Fatalf("error decodificando PNG: %v", err)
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
	if noBlancos < 200 {
		t.Errorf("solo %d píxeles no blancos muestreados, gráfico sospechosamente vacío", noBlancos)
	}
}

func TestHistogramaPNG(t *testing.T) {
	a, err := HistogramaPNG(valoresPrueba, 6, opPrueba)
	if err != nil {
		t.Fatalf("HistogramaPNG (6 bins): %v", err)
	}
	verificarPNG(t, a, opPrueba.Ancho, opPrueba.Alto)

	b, err := HistogramaPNG(valoresPrueba, 6, opPrueba)
	if err != nil {
		t.Fatalf("HistogramaPNG segunda llamada: %v", err)
	}
	if !bytes.Equal(a, b) {
		t.Errorf("HistogramaPNG no determinista (%d vs %d bytes)", len(a), len(b))
	}

	// Sturges (bins <= 0)
	sturges, err := HistogramaPNG(valoresPrueba, 0, opPrueba)
	if err != nil {
		t.Fatalf("HistogramaPNG (Sturges): %v", err)
	}
	verificarPNG(t, sturges, opPrueba.Ancho, opPrueba.Alto)

	// Valores constantes (único bin)
	constante, err := HistogramaPNG([]float64{5, 5, 5}, 4, Opciones{})
	if err != nil {
		t.Fatalf("HistogramaPNG constante: %v", err)
	}
	verificarPNG(t, constante, 800, 500)

	// Errores
	if _, err := HistogramaPNG(nil, 5, opPrueba); err == nil {
		t.Error("histograma PNG vacío debe fallar")
	}
	if _, err := HistogramaPNG([]float64{1, math.NaN()}, 2, opPrueba); err == nil {
		t.Error("histograma PNG con NaN debe fallar")
	}
	if _, err := HistogramaPNG(valoresPrueba, 4, Opciones{Ancho: 100, Alto: 100}); err == nil {
		t.Error("histograma PNG con dimensiones pequeñas debe fallar")
	}
}

func TestCajaPNG(t *testing.T) {
	grupos := []Grupo{
		{Nombre: "Lote A", Valores: valoresPrueba}, // incluye atípico 42
		{Nombre: "Lote B", Valores: []float64{5, 6, 7, 8, 9, 10}},
	}
	a, err := CajaPNG(grupos, opPrueba)
	if err != nil {
		t.Fatalf("CajaPNG: %v", err)
	}
	verificarPNG(t, a, opPrueba.Ancho, opPrueba.Alto)

	b, err := CajaPNG(grupos, opPrueba)
	if err != nil {
		t.Fatalf("CajaPNG segunda llamada: %v", err)
	}
	if !bytes.Equal(a, b) {
		t.Errorf("CajaPNG no determinista (%d vs %d bytes)", len(a), len(b))
	}

	// Errores
	if _, err := CajaPNG(nil, opPrueba); err == nil {
		t.Error("caja PNG sin grupos debe fallar")
	}
	if _, err := CajaPNG([]Grupo{{Nombre: "Mal", Valores: []float64{}}}, opPrueba); err == nil {
		t.Error("caja PNG con grupo vacío debe fallar")
	}
	if _, err := CajaPNG(grupos, Opciones{Ancho: 100, Alto: 100}); err == nil {
		t.Error("caja PNG con dimensiones pequeñas debe fallar")
	}
	muchos := make([]Grupo, MaxGrupos+1)
	for i := range muchos {
		muchos[i] = Grupo{Nombre: "G", Valores: []float64{1, 2, 3}}
	}
	if _, err := CajaPNG(muchos, opPrueba); err == nil {
		t.Error("caja PNG con exceso de grupos debe fallar")
	}
}
