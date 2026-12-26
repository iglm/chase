package modulos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/nucleo/evaluacion"
)

func TestLote06(t *testing.T) {
	dir := t.TempDir()

	suitePath := filepath.Join(dir, "suite.json")
	suite := evaluacion.Suite{
		Casos: []evaluacion.Caso{
			{ID: "c1", Entrada: "hola mundo", Contiene: []string{"hola"}, Origen: "test"},
			{ID: "c2", Entrada: "chase ok", Exacto: "chase ok", Origen: "test"},
		},
	}
	if err := suite.Guardar(suitePath); err != nil {
		t.Fatal(err)
	}

	mcpPath := filepath.Join(dir, "tools.json")
	mcpJSON := `{"tools":[{"name":"buscar","description":"Busca documentos","inputSchema":{"type":"object"}}]}`
	if err := os.WriteFile(mcpPath, []byte(mcpJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		cmd  string
		rest []string
		want string
	}{
		{"memoria-libreta-proponer", []string{"chat", "usar", "go"}, "estado=pendiente"},
		{"mision-tokens", []string{"hola", "mundo", "[ev:1]"}, "tokens="},
		{"ml-atipicos-iqr", []string{"1.5", "10", "11", "12", "13", "14", "100"}, "atipicos=100"},
		{"eval-suite-correr", []string{suitePath}, "pasan=2/2"},
		{"mcp-catalogo-listar", []string{mcpPath}, "buscar: Busca documentos"},
		{"nucleo-memoria-recordar", []string{"lucas", "decision:precio", "100", "chat"}, "valor=100"},
		{"multiagente-verificar", []string{"p1", "agenteA", "agenteB", "agenteC", "agenteD"}, "pieza=p1 veredicto="},
		{"observabilidad-traza", []string{"corrida-1", "decision", "ok"}, "corrida-1"},
		{"proyecto-tablero", []string{"chase", "lucas", "entregar", "lote"}, "en_curso=1"},
	}

	for _, tc := range cases {
		out, ok, err := runLote06(tc.cmd, tc.rest)
		if !ok {
			t.Fatalf("runLote06(%q) returned ok=false", tc.cmd)
		}
		if err != nil {
			t.Fatalf("runLote06(%q, %v) unexpected error: %v", tc.cmd, tc.rest, err)
		}
		if !strings.Contains(out, tc.want) {
			t.Fatalf("runLote06(%q, %v) = %q, want substring %q", tc.cmd, tc.rest, out, tc.want)
		}
	}

	// Unknown command returns ok=false.
	if out, ok, err := runLote06("no-existe-lote06", nil); ok || err != nil || out != "" {
		t.Fatalf("unknown cmd got (%q, %v, %v), want (\"\", false, nil)", out, ok, err)
	}

	// Invalid role separation fails cleanly.
	if _, ok, err := runLote06("multiagente-verificar", []string{"p2", "mismo", "mismo", "otro", "arbitro"}); !ok || err == nil {
		t.Fatalf("expected error on duplicate producer/reviewer, got ok=%v err=%v", ok, err)
	}

	// Invalid argument counts return errors cleanly.
	if _, ok, err := runLote06("ml-atipicos-iqr", []string{"1.5", "1"}); !ok || err == nil {
		t.Fatalf("expected error on short ml-atipicos-iqr args, got ok=%v err=%v", ok, err)
	}
}
