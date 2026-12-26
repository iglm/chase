package tools

import (
	"strings"
	"testing"
)

func TestWiredSuite(t *testing.T) {
	t.Run("velas-svg", func(t *testing.T) {
		out, ok := Try("velas-svg: titulo=BTC Paper | D1:100,108,98,106,1200; D2:106,110,101,103,950")
		if !ok || !strings.Contains(out, "<svg") || !strings.Contains(out, "BTC Paper") || !strings.Contains(out, "<title>") {
			t.Fatalf("velas-svg inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("heatmap-svg", func(t *testing.T) {
		out, ok := Try("heatmap-svg: titulo=Correlación | filas=A,B | cols=A,B | 1,0.8; 0.8,1")
		if !ok || !strings.Contains(out, "<svg") || !strings.Contains(out, "Correlación") {
			t.Fatalf("heatmap-svg inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("prueba-ab ztest", func(t *testing.T) {
		out, ok := Try("prueba-ab: a=100/1000, b=135/1000")
		if !ok || !strings.Contains(out, "Prueba z A/B") || !strings.Contains(out, "significativa") {
			t.Fatalf("prueba-ab ztest inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("prueba-ab sample size", func(t *testing.T) {
		out, ok := Try("prueba-ab: base=0.10, mde=0.02")
		if !ok || !strings.Contains(out, "3841 por variante") {
			t.Fatalf("prueba-ab sample size inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("kelly-paper", func(t *testing.T) {
		out, ok := Try("kelly-paper: acierto=0.55, ganancia=2, perdida=1, max=0.25")
		if !ok || !strings.Contains(out, "Kelly PAPER") || !strings.Contains(out, "25.00%") {
			t.Fatalf("kelly-paper inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("cohortes-csv", func(t *testing.T) {
		out, ok := Try("cohortes-csv: cliente,fecha\nA,2026-01-05\nA,2026-02-10\nB,2026-01-12")
		if !ok || !strings.Contains(out, "Cohortes mensuales") || !strings.Contains(out, "2026-01") {
			t.Fatalf("cohortes-csv inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("outliers-iqr", func(t *testing.T) {
		out, ok := Try("outliers-iqr: 10, 11, 10, 12, 95, 11")
		if !ok || !strings.Contains(out, "IQR") || !strings.Contains(out, "95") {
			t.Fatalf("outliers-iqr inesperado: ok=%v out=%q", ok, out)
		}
	})
}
