package tools

import (
	"strings"
	"testing"
)

func TestBlueprintSuite(t *testing.T) {
	t.Run("pine-script", func(t *testing.T) {
		out, ok := Try("pine-script: nombre=EMA RSI Paper | rapida=9, lenta=21, rsi=14, sl_pct=2, tp_pct=4")
		if !ok || !strings.Contains(out, "//@version=5") || !strings.Contains(out, "strategy.exit") || !strings.Contains(out, "EMA RSI Paper") {
			t.Fatalf("pine-script inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("pine-script invalidema", func(t *testing.T) {
		out, ok := Try("pine-script: rapida=21, lenta=9")
		if !ok || !strings.Contains(out, "Error en `pine-script`") {
			t.Fatalf("debió validar lenta > rapida: ok=%v out=%q", ok, out)
		}
	})
	t.Run("rag-estructurado", func(t *testing.T) {
		out, ok := Try("rag-estructurado: k=2 | riego café || # Riego\nEl riego del café requiere medir la lámina bruta.\n# Suelo\nEl pH ácido afecta la absorción.")
		if !ok || !strings.Contains(out, "RAG estructurado RRF+MMR") || !strings.Contains(out, `sección="Riego"`) || !strings.Contains(out, "sha=") {
			t.Fatalf("rag-estructurado inesperado: ok=%v out=%q", ok, out)
		}
	})
}
