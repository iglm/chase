package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// M-328: algoritmos locales en lenguaje natural, 0 tokens.
func TestAlgoritmosAnswerNatural(t *testing.T) {
	a := &Agent{}
	// Dijkstra con tramos en palabras normales.
	rep, ok := a.algoritmosAnswer("ruta más corta de casa a beneficio con tramos: casa-cruce 5, cruce-lote 2, lote-beneficio 3, casa-beneficio 20")
	if !ok || !strings.Contains(rep.Text, "casa → cruce → lote → beneficio") ||
		!strings.Contains(rep.Text, "total 10") {
		t.Fatalf("ruta = %q ok=%v", rep.Text, ok)
	}
	// Sin tramos no devuelve la tarea: pide el dato concreto.
	rep, ok = a.algoritmosAnswer("cuál es la ruta más corta de casa a lote")
	if !ok || !strings.Contains(rep.Text, "tramos") {
		t.Fatalf("ruta sin tramos = %q ok=%v", rep.Text, ok)
	}
	// Aho-Corasick sobre un archivo real.
	dir := t.TempDir()
	file := filepath.Join(dir, "notas.md")
	if err := os.WriteFile(file, []byte("broca en el lote, roya leve y otra broca\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, ok = a.algoritmosAnswer("busca estos términos: broca, roya en " + file)
	if !ok || !strings.Contains(rep.Text, "«broca»: 2") || !strings.Contains(rep.Text, "«roya»: 1") {
		t.Fatalf("terminos = %q ok=%v", rep.Text, ok)
	}
	// Segunda vez: caché LRU, mismo resultado.
	rep2, ok := a.algoritmosAnswer("busca estos términos: broca, roya en " + file)
	if !ok || rep2.Text != rep.Text {
		t.Fatalf("cache LRU = %q vs %q", rep2.Text, rep.Text)
	}
	// En memoria (carpeta cerebro).
	a.Cerebro = dir
	rep, ok = a.algoritmosAnswer("busca los términos broca y roya en mi memoria")
	if !ok || !strings.Contains(rep.Text, "«broca»: 2") {
		t.Fatalf("memoria = %q ok=%v", rep.Text, ok)
	}
	// Levenshtein: corrección explícita y tecleo ejecutado.
	rep, ok = a.algoritmosAnswer("corrige el tecleo: herramietnas locales")
	if !ok || !strings.Contains(rep.Text, "herramientas locales") {
		t.Fatalf("tecleo = %q ok=%v", rep.Text, ok)
	}
	rep, ok = a.algoritmosAnswer("herramietnas locales")
	if !ok || !strings.Contains(rep.Text, "tecleo corregido") ||
		!strings.Contains(rep.Text, "duplicados en") {
		t.Fatalf("tecleo ejecutado = %q ok=%v", rep.Text, ok)
	}
	// Conversación común no secuestrada.
	if _, ok := a.algoritmosAnswer("cuéntame un chiste de la finca"); ok {
		t.Fatal("conversación secuestrada por algoritmos")
	}
	if _, ok := a.algoritmosAnswer("busca precio del oro hoy"); ok {
		t.Fatal("búsqueda web secuestrada por algoritmos")
	}
}
