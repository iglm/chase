package tools

import (
	"strings"
	"testing"
)

func TestWave20Suite(t *testing.T) {
	t.Run("sparkline-svg", func(t *testing.T) {
		out, ok := Try("sparkline-svg: 10, 12, 11, 14, 18, 16, 20")
		if !ok || !strings.HasPrefix(out, "<svg") {
			t.Fatalf("sparkline-svg inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("area-svg", func(t *testing.T) {
		out, ok := Try("area-svg: titulo=Ingresos | 10, 15, 13, 22, 28")
		if !ok || !strings.HasPrefix(out, "<svg") || !strings.Contains(out, "Ingresos") {
			t.Fatalf("area-svg inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("mann-whitney", func(t *testing.T) {
		out, ok := Try("mann-whitney: 10, 12, 11, 13 || 14, 16, 15, 18")
		if !ok || !strings.Contains(out, "Mann-Whitney U") {
			t.Fatalf("mann-whitney inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("saas-nrr", func(t *testing.T) {
		out, ok := Try("saas-nrr: inicio=10000, expansion=1500, contraccion=300, churn=500")
		if !ok || !strings.Contains(out, "NRR=107.00%") || !strings.Contains(out, "GRR=92.00%") {
			t.Fatalf("saas-nrr inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("van-tir", func(t *testing.T) {
		out, ok := Try("van-tir: tasa=0.10 | -1000, 400, 400, 500")
		if !ok || !strings.Contains(out, "VAN(10.0%)=") || !strings.Contains(out, "TIR=") {
			t.Fatalf("van-tir inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("var-paper", func(t *testing.T) {
		out, ok := Try("var-paper: alfa=0.95, periodos=252 | -0.02, 0.01, 0.03, -0.01, 0.02, -0.04, 0.015")
		if !ok || !strings.Contains(out, "VaR=") || !strings.Contains(out, "CVaR=") || !strings.Contains(out, "Sharpe=") {
			t.Fatalf("var-paper inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("pine-plantilla", func(t *testing.T) {
		out, ok := Try("pine-plantilla: tipo=bollinger | nombre=BB Chase")
		if !ok || !strings.Contains(out, "//@version=5") || !strings.Contains(out, "BB Chase") {
			t.Fatalf("pine-plantilla inesperado: ok=%v out=%q", ok, out)
		}
	})
}
