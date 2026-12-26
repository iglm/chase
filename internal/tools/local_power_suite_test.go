package tools

import (
	"strings"
	"testing"
)

func TestLocalPowerSuite(t *testing.T) {
	t.Run("indicadores-paper", func(t *testing.T) {
		out, ok := Try("indicadores-paper: 100, 102, 101, 103, 105, 104, 106, 108, 107, 109, 111, 110, 112, 114, 115")
		if !ok || !strings.Contains(out, "RSI(") || !strings.Contains(out, "MACD(") || !strings.Contains(out, "Bollinger(") || !strings.Contains(out, "paper") {
			t.Fatalf("indicadores-paper inesperado: ok=%v out=%q", ok, out)
		}
	})

	t.Run("backtest-paper", func(t *testing.T) {
		out, ok := Try("backtest-paper: rapida=3, lenta=6 | 100, 99, 98, 100, 103, 106, 108, 105, 102, 104, 107, 110")
		if !ok || !strings.Contains(out, "Backtest PAPER SMA(3/6)") || !strings.Contains(out, "Buy&Hold:") {
			t.Fatalf("backtest-paper inesperado: ok=%v out=%q", ok, out)
		}
	})

	t.Run("grafico-svg barras", func(t *testing.T) {
		out, ok := Try("grafico-svg: tipo=barras | titulo=Ventas | Ene=10, Feb=25, Mar=18")
		if !ok || !strings.HasPrefix(out, "<svg ") || !strings.Contains(out, "<rect ") || !strings.Contains(out, "Ventas") {
			t.Fatalf("grafico-svg barras inesperado: ok=%v out=%q", ok, out)
		}
	})

	t.Run("grafico-svg linea", func(t *testing.T) {
		out, ok := Try("grafico-svg: tipo=linea | titulo=Precio | D1=10, D2=12, D3=11, D4=15")
		if !ok || !strings.Contains(out, "<polyline ") || !strings.Contains(out, "<circle ") {
			t.Fatalf("grafico-svg linea inesperado: ok=%v out=%q", ok, out)
		}
	})

	t.Run("grafico-svg dispersion", func(t *testing.T) {
		out, ok := Try("grafico-svg: tipo=dispersion | titulo=Correlacion | 1=2, 2=4, 3=5, 4=8")
		if !ok || !strings.HasPrefix(out, "<svg ") || !strings.Contains(out, `<circle class="punto"`) || !strings.Contains(out, "Correlacion") {
			t.Fatalf("grafico-svg dispersion inesperado: ok=%v out=%q", ok, out)
		}
	})

	t.Run("analitica-negocio", func(t *testing.T) {
		out, ok := Try("analitica-negocio: arpu=50, margen=0.8, churn=0.05, cac=300, caja=60000, burn=10000, embudo=1000/200/50")
		if !ok || !strings.Contains(out, "LTV estimado: 800.00") || !strings.Contains(out, "LTV/CAC: 2.67x") || !strings.Contains(out, "Runway estimado: 6.0 meses") || !strings.Contains(out, "5.00%") {
			t.Fatalf("analitica-negocio inesperado: ok=%v out=%q", ok, out)
		}
	})

	t.Run("rag-local-bm25", func(t *testing.T) {
		out, ok := Try("rag-local-bm25: k=2 | fertilización café || La fertilización del café requiere análisis de suelo. | El clima frío afecta la cosecha. | El café arábica responde bien al compost.")
		if !ok || !strings.Contains(out, "[1]") || !strings.Contains(out, "fertilización del café") {
			t.Fatalf("rag-local-bm25 inesperado: ok=%v out=%q", ok, out)
		}
	})
}
