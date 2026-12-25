package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAgenticToolsInToolLoop(t *testing.T) {
	cerebro := t.TempDir()
	if err := os.WriteFile(filepath.Join(cerebro, "nota.md"), []byte("Cosecha de café en Armenia Quindío 2026"), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := New(cerebro, filepath.Join(t.TempDir(), "ledger.jsonl"))
	if err != nil {
		t.Fatal(err)
	}

	// 1. mapa_repo blocks ".." traversal and maps valid dirs.
	if _, errStr := a.mapaRepoTool("../fuera"); !strings.Contains(errStr, "PERMISSION_DENIED") {
		t.Fatalf("mapa_repo debió bloquear ..: %q", errStr)
	}
	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, "demo.go"), []byte("package demo\nfunc Hola() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	obs, errStr := a.mapaRepoTool(ws)
	if errStr != "" || !strings.Contains(obs, "func Hola") {
		t.Fatalf("mapa_repo falló: obs=%q err=%q", obs, errStr)
	}

	// 2. previsualizar_parche previews without mutating disk.
	patchJSON := `{"root":` + `"` + filepath.ToSlash(ws) + `"` + `,"edits":[{"path":"demo.go","old":"func Hola() {}","new":"func Adios() {}"}]}`
	pObs, pErr := a.previsualizarParcheTool(patchJSON)
	if pErr != "" || !strings.Contains(pObs, "-func Hola() {}") || !strings.Contains(pObs, "+func Adios() {}") {
		t.Fatalf("previsualizar_parche falló: obs=%q err=%q", pObs, pErr)
	}
	after, _ := os.ReadFile(filepath.Join(ws, "demo.go"))
	if !strings.Contains(string(after), "func Hola() {}") {
		t.Fatalf("previsualizar_parche no debió escribir en disco: %q", after)
	}

	// 3. compactar_contexto returns valid compacted JSON.
	cObs, cErr := a.compactarContextoTool(`[{"role":"user","content":"hola"},{"role":"assistant","content":"ok"}]`)
	if cErr != "" || !strings.Contains(cObs, `"tokens_after"`) {
		t.Fatalf("compactar_contexto falló: obs=%q err=%q", cObs, cErr)
	}

	// 4. buscar_memoria_bm25 finds note using accent-insensitive fuzzy BM25.
	bObs, bErr := a.buscarMemoriaBM25Tool("cafe quindio")
	if bErr != "" || !strings.Contains(bObs, "nota.md") {
		t.Fatalf("buscar_memoria_bm25 falló: obs=%q err=%q", bObs, bErr)
	}
}
