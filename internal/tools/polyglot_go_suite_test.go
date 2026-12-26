package tools

import (
	"strings"
	"testing"
)

func TestPolyglotGoSuite(t *testing.T) {
	t.Run("fuzzy-match", func(t *testing.T) {
		out, ok := Try("fuzzy-match: k=2 | cafe || café, casa, cafeto, perro")
		if !ok || !strings.Contains(out, "Fuzzy top-2") || !strings.Contains(out, "café") {
			t.Fatalf("fuzzy-match inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("simhash-dup", func(t *testing.T) {
		out, ok := Try("simhash-dup: El café de Sevilla crece bien || El café de Sevilla crece muy bien")
		if !ok || !strings.Contains(out, "SimHash64") || !strings.Contains(out, "Hamming=") {
			t.Fatalf("simhash-dup inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("extraer-claves", func(t *testing.T) {
		out, ok := Try("extraer-claves: café, roya, suelo || La roya afecta el café y el suelo húmedo.")
		if !ok || !strings.Contains(out, "3 coincidencia(s)") {
			t.Fatalf("extraer-claves inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("json-patch diff", func(t *testing.T) {
		out, ok := Try(`json-patch: {"a":1,"b":2} || {"a":1,"b":3,"c":true}`)
		if !ok || !strings.Contains(out, "JSON Diff RFC 6902") || !strings.Contains(out, `"replace"`) {
			t.Fatalf("json-patch diff inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("json-patch pointer", func(t *testing.T) {
		out, ok := Try(`json-patch: /a/b || {"a":{"b":42}}`)
		if !ok || !strings.Contains(out, "42") {
			t.Fatalf("json-patch pointer inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("html-a-md", func(t *testing.T) {
		out, ok := Try(`html-a-md: <h1>Hola</h1><script>alert(1)</script><p>Ver <a href="https://example.com/?utm_source=x&id=1">sitio</a></p>`)
		if !ok || !strings.Contains(out, "# Hola") || strings.Contains(out, "alert(1)") || strings.Contains(out, "utm_source") {
			t.Fatalf("html-a-md inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("cola-mmc", func(t *testing.T) {
		out, ok := Try("cola-mmc: llegada=3, servicio=2, servidores=2")
		if !ok || !strings.Contains(out, "Cola M/M/2 Erlang-C") || !strings.Contains(out, "75.0%") {
			t.Fatalf("cola-mmc inesperado: ok=%v out=%q", ok, out)
		}
	})
	t.Run("walkforward-paper", func(t *testing.T) {
		out, ok := Try("walkforward-paper: rapida=2, lenta=4, train=8, test=4 | 100, 102, 101, 103, 105, 107, 106, 108, 110, 109, 111, 113, 112, 114, 116, 118")
		if !ok || !strings.Contains(out, "Walk-Forward PAPER SMA(2/4)") {
			t.Fatalf("walkforward-paper inesperado: ok=%v out=%q", ok, out)
		}
	})
}
