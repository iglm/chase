package agent

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/semsearch"
)

func TestNoFalseRefusalOfficeToolsExposed(t *testing.T) {
	hint := toolCatalogHint()
	for _, tool := range []string{"crear_excel", "crear_pdf", "crear_word", "crear_pptx"} {
		if !strings.Contains(hint, tool+"{consulta}") {
			t.Fatalf("toolCatalogHint no expone %s", tool)
		}
		if _, ok := toolArgSchema[tool]; !ok {
			t.Fatalf("toolArgSchema no declara %s", tool)
		}
		if !herramientasEscritura[tool] {
			t.Fatalf("herramientasEscritura no protege %s en modo Plan", tool)
		}
	}
	a := &Agent{}
	disc, code := a.execToolModoInner(toolCall{Tool: "descubrir_herramientas", Args: map[string]any{"consulta": "pdf word pptx excel"}}, modoBuild, false)
	if code != "" {
		t.Fatalf("descubrir_herramientas falló: %s", code)
	}
	for _, want := range []string{"crear_pdf", "crear_word", "crear_pptx", "crear_excel", "nunca digas que no puedes crear", "GRAFICO: barras|linea|dispersion|velas"} {
		if !strings.Contains(disc, want) {
			t.Fatalf("descubrir_herramientas no menciona %q", want)
		}
	}
}

func TestCrearPDFConGraficoEmbebido(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("CHASE_OUTPUT_DIR", tmp)
	a := &Agent{Cerebro: tmp}
	spec := strings.Join([]string{
		"ARCHIVO: informe-con-grafico.pdf",
		"TITULO: Informe con Gráfico Real",
		"## Ventas trimestrales",
		"GRAFICO: barras | titulo=Ventas Q1 | Ene=10, Feb=25, Mar=18",
		"Crecimiento sostenido en febrero.",
	}, "\n")
	out, code := a.crearPDFAnswer(spec)
	if code != "" || !strings.Contains(out, "PDF real creado y adjunto") {
		t.Fatalf("crearPDFAnswer con gráfico falló: code=%q out=%q", code, out)
	}
	data, err := os.ReadFile(a.pendingFiles[0].Path)
	if err != nil || !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("/DCTDecode")) {
		t.Fatalf("el PDF no embebió imagen JPEG del gráfico: err=%v len=%d", err, len(data))
	}
}

func TestLimpiarSalidasAntiguas(t *testing.T) {
	tmp := t.TempDir()
	oldPDF := filepath.Join(tmp, "viejo.pdf")
	newPDF := filepath.Join(tmp, "nuevo.pdf")
	keepTxt := filepath.Join(tmp, "nota.txt")
	_ = os.WriteFile(oldPDF, []byte("x"), 0o600)
	_ = os.WriteFile(newPDF, []byte("x"), 0o600)
	_ = os.WriteFile(keepTxt, []byte("x"), 0o600)
	oldTime := time.Now().Add(-10 * 24 * time.Hour)
	_ = os.Chtimes(oldPDF, oldTime, oldTime)
	_ = os.Chtimes(keepTxt, oldTime, oldTime)

	removed := limpiarSalidasAntiguas(tmp, defaultSalidasTTL)
	if removed != 1 {
		t.Fatalf("esperaba 1 archivo borrado, obtuve %d", removed)
	}
	if _, err := os.Stat(oldPDF); !os.IsNotExist(err) {
		t.Fatal("viejo.pdf debió borrarse")
	}
	if _, err := os.Stat(newPDF); err != nil {
		t.Fatal("nuevo.pdf no debió borrarse")
	}
	if _, err := os.Stat(keepTxt); err != nil {
		t.Fatal("nota.txt no debió borrarse")
	}
}

func TestAgentRAGStorePersistente(t *testing.T) {
	tmp := t.TempDir()
	a1 := &Agent{Cerebro: tmp}
	st1 := a1.ragStore()
	chunks := semsearch.ChunkStructured("doc1.md", "Demo", "El café de Sevilla crece con lluvia moderada.", 200, 40)
	st1.Upsert(chunks)
	if err := a1.saveRAGStore(); err != nil {
		t.Fatalf("saveRAGStore falló: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tmp, "rag-store.jsonl")); err != nil {
		t.Fatalf("no creó rag-store.jsonl: %v", err)
	}
	hits := st1.SearchHybrid("café Sevilla", 1, "doc1.md")
	if len(hits) != 1 {
		t.Fatalf("esperaba 1 hit en LocalStore persistente, obtuve %d", len(hits))
	}
}
