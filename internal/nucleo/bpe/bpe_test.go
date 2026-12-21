package bpe

import (
	"strings"
	"testing"
)

func TestEntrenarCodificarDecodificar(t *testing.T) {
	corpus := strings.Repeat("la roya del cafe y el suelo del cafetal. ", 50)
	tok := Entrenar(corpus, 60)
	if tok.TamanoVocabulario() <= 256 {
		t.Fatal("no aprendió fusiones")
	}
	texto := "la roya del cafe en el suelo"
	ids := tok.Codificar(texto)
	if tok.Decodificar(ids) != texto {
		t.Fatalf("ida y vuelta: %q", tok.Decodificar(ids))
	}
	if len(ids) >= len(texto) {
		t.Fatalf("BPE debe comprimir: %d ids vs %d bytes", len(ids), len(texto))
	}
	// Recargar fusiones exportadas = mismo tokenizador
	tok2, err := CargarFusiones(tok.Fusiones())
	if err != nil {
		t.Fatal(err)
	}
	ids2 := tok2.Codificar(texto)
	if len(ids) != len(ids2) {
		t.Fatal("fusiones recargadas difieren")
	}
	for i := range ids {
		if ids[i] != ids2[i] {
			t.Fatal("ids difieren tras recargar")
		}
	}
	// Unicode/acentos byte-level: ida y vuelta exacta
	raro := "café niño ¡roya! 🌿"
	if tok.Decodificar(tok.Codificar(raro)) != raro {
		t.Fatal("unicode")
	}
	trozos := tok.TrocearPorTokens(corpus, 20)
	for _, tr := range trozos {
		if tok.Contar(tr) > 20 {
			t.Fatal("trozo excede maxTokens")
		}
	}
	if strings.Join(trozos, "") != corpus {
		t.Fatal("troceo no reconstruye")
	}
}
