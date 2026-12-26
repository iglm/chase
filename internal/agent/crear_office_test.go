package agent

import (
	"archive/zip"
	"os"
	"strings"
	"testing"
)

func zipHasEntry(t *testing.T, path, entry string) bool {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatalf("no se pudo abrir zip %s: %v", path, err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == entry {
			return true
		}
	}
	return false
}

func TestCrearWordAnswerGeneraDocxRealYAdjunta(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("CHASE_OUTPUT_DIR", tmp)
	a := &Agent{Cerebro: tmp}

	spec := strings.Join([]string{
		"ARCHIVO: ../../etc/informe-cafe.docx",
		"TITULO: Informe Técnico de Café",
		"## Resumen",
		"Este es un párrafo de **prueba**.",
		"- Punto uno",
		"| Lote | Kilos |",
		"|---|---|",
		"| A | 120 |",
	}, "\n")

	out, code := a.crearWordAnswer(spec)
	if code != "" {
		t.Fatalf("crearWordAnswer falló: %s", code)
	}
	if !strings.Contains(out, "Word .docx real creado y adjunto") {
		t.Fatalf("salida inesperada: %q", out)
	}
	if len(a.pendingFiles) != 1 || a.pendingFiles[0].Name != "informe-cafe.docx" {
		t.Fatalf("adjunto inesperado: %+v", a.pendingFiles)
	}
	if !zipHasEntry(t, a.pendingFiles[0].Path, "word/document.xml") {
		t.Fatal("el .docx no contiene word/document.xml")
	}
	if info, err := os.Stat(a.pendingFiles[0].Path); err != nil || info.Size() < 400 {
		t.Fatalf(".docx inválido o vacío: err=%v info=%v", err, info)
	}
}

func TestCrearPPTXAnswerGeneraPptxRealYAdjunta(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("CHASE_OUTPUT_DIR", tmp)
	a := &Agent{Cerebro: tmp}

	spec := strings.Join([]string{
		"ARCHIVO: demo-chase",
		"TITULO: Presentación Chase",
		"DIAPOSITIVA: Arquitectura",
		"- Go puro sin CGO",
		"- 0 tokens en herramientas locales",
		"## Próximos pasos",
		"- Conectar RAG persistente",
	}, "\n")

	out, code := a.crearPPTXAnswer(spec)
	if code != "" {
		t.Fatalf("crearPPTXAnswer falló: %s", code)
	}
	if !strings.Contains(out, "2 diapositivas") {
		t.Fatalf("salida inesperada: %q", out)
	}
	if len(a.pendingFiles) != 1 || a.pendingFiles[0].Name != "demo-chase.pptx" {
		t.Fatalf("adjunto inesperado: %+v", a.pendingFiles)
	}
	if !zipHasEntry(t, a.pendingFiles[0].Path, "ppt/slides/slide1.xml") || !zipHasEntry(t, a.pendingFiles[0].Path, "ppt/slides/slide2.xml") {
		t.Fatal("el .pptx no contiene ambas diapositivas")
	}
}

func TestCrearOfficeSinContenidoFallaLimpio(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()}
	if _, code := a.crearWordAnswer("ARCHIVO: vacio.docx\nTITULO: Nada"); !strings.HasPrefix(code, "INVALID_ARGS:") {
		t.Fatalf("crear_word debió rechazar vacío: %q", code)
	}
	if _, code := a.crearPPTXAnswer("ARCHIVO: vacio.pptx\nTITULO: Nada"); !strings.HasPrefix(code, "INVALID_ARGS:") {
		t.Fatalf("crear_pptx debió rechazar vacío: %q", code)
	}
}
