package ocrparse

import (
	"math"
	"os"
	"testing"
)

func TestTSVOraculo(t *testing.T) {
	f, err := os.Open("../testdata/oraculo.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	res, err := ParsearTSV(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Palabras) != 4 {
		t.Fatalf("palabras = %d, esperaba 4", len(res.Palabras))
	}
	if res.AnchoPagina != 1700 || res.AltoPagina != 2200 {
		t.Errorf("página %dx%d", res.AnchoPagina, res.AltoPagina)
	}
	if got := res.Texto(); got != "Fertilizante urea 25\nkg/ha" {
		t.Errorf("texto %q", got)
	}
	if p := res.Palabras[0]; p.X0 != 100 || p.X1 != 220 || p.Confianza != 96.5 {
		t.Errorf("primera palabra %+v", p)
	}
	if n := len(res.FiltrarConfianza(80).Palabras); n != 3 {
		t.Errorf("filtradas >=80: %d, esperaba 3", n)
	}
	media := res.ConfianzaMedia()
	if math.Abs(media-(96.5+91+45.2+88)/4) > 0.01 {
		t.Errorf("confianza media %f", media)
	}
}

func TestHOCROraculo(t *testing.T) {
	f, err := os.Open("../testdata/oraculo.hocr")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	res, err := ParsearHOCR(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Palabras) != 4 {
		t.Fatalf("palabras = %d, esperaba 4", len(res.Palabras))
	}
	if got := res.Texto(); got != "Fertilizante urea 25\nkg/ha" {
		t.Errorf("texto %q", got)
	}
	if res.AnchoPagina != 1700 {
		t.Errorf("ancho %d", res.AnchoPagina)
	}
}
