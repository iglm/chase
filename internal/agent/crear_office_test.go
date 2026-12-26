package agent

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func zipEntryBytes(t *testing.T, path, entry string) []byte {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatalf("no se pudo abrir zip %s: %v", path, err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == entry {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer rc.Close()
			datos, err := io.ReadAll(rc)
			if err != nil {
				t.Fatal(err)
			}
			return datos
		}
	}
	t.Fatalf("el zip %s no contiene %s", path, entry)
	return nil
}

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

func TestCrearWordConGraficoIncrustado(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("CHASE_OUTPUT_DIR", tmp)
	a := &Agent{Cerebro: tmp}

	spec := strings.Join([]string{
		"ARCHIVO: informe-graficos.docx",
		"TITULO: Informe con gráficos",
		"# Ventas",
		"GRAFICO: barras | titulo=Ventas Q1 | Ene=10, Feb=25, Mar=18",
		"El precio cerró así:",
		"GRÁFICO: velas | titulo=Precio | D1:100,108,98,106,1200; D2:106,110,101,103,950",
	}, "\n")

	out, code := a.crearWordAnswer(spec)
	if code != "" {
		t.Fatalf("crearWordAnswer con GRAFICO falló: %s", code)
	}
	_ = out
	if len(a.pendingFiles) != 1 {
		t.Fatalf("adjuntos = %d", len(a.pendingFiles))
	}
	path := a.pendingFiles[0].Path
	for _, media := range []string{"word/media/image1.png", "word/media/image2.png"} {
		datos := zipEntryBytes(t, path, media)
		if len(datos) < 8 || !bytes.Equal(datos[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}) {
			t.Errorf("%s no es un PNG real", media)
		}
	}
	docXML := string(zipEntryBytes(t, path, "word/document.xml"))
	if n := strings.Count(docXML, "<a:blip r:embed="); n != 2 {
		t.Errorf("document.xml con %d blips, esperaba 2", n)
	}
	for _, frag := range []string{`r:embed="rId3"`, `r:embed="rId4"`, `descr="Ventas Q1"`, `descr="Precio"`} {
		if !strings.Contains(docXML, frag) {
			t.Errorf("document.xml sin %q", frag)
		}
	}
	rels := string(zipEntryBytes(t, path, "word/_rels/document.xml.rels"))
	for _, frag := range []string{`Target="media/image1.png"`, `Target="media/image2.png"`, "relationships/image"} {
		if !strings.Contains(rels, frag) {
			t.Errorf("document.xml.rels sin %q", frag)
		}
	}
	tipos := string(zipEntryBytes(t, path, "[Content_Types].xml"))
	if !strings.Contains(tipos, `<Default Extension="png" ContentType="image/png"/>`) {
		t.Error("[Content_Types].xml sin tipo png")
	}
}

func TestCrearPPTXConGraficoIncrustado(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("CHASE_OUTPUT_DIR", tmp)
	a := &Agent{Cerebro: tmp}

	spec := strings.Join([]string{
		"ARCHIVO: charla-graficos.pptx",
		"TITULO: Charla",
		"DIAPOSITIVA: Ventas",
		"- Subió el precio",
		"GRAFICO: barras | titulo=Ventas | Ene=10, Feb=25",
		"DIAPOSITIVA: Precio",
		"GRAFICO: velas | titulo=Precio | D1:100,108,98,106; D2:106,110,101,103",
	}, "\n")

	if _, code := a.crearPPTXAnswer(spec); code != "" {
		t.Fatalf("crearPPTXAnswer con GRAFICO falló: %s", code)
	}
	if len(a.pendingFiles) != 1 {
		t.Fatalf("adjuntos = %d", len(a.pendingFiles))
	}
	path := a.pendingFiles[0].Path
	for _, media := range []string{"ppt/media/image1.png", "ppt/media/image2.png"} {
		datos := zipEntryBytes(t, path, media)
		if len(datos) < 8 || !bytes.Equal(datos[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}) {
			t.Errorf("%s no es un PNG real", media)
		}
	}
	slide1 := string(zipEntryBytes(t, path, "ppt/slides/slide1.xml"))
	for _, frag := range []string{"<p:pic>", `<a:blip r:embed="rId2"/>`, `descr="Ventas"`, "Subió el precio"} {
		if !strings.Contains(slide1, frag) {
			t.Errorf("slide1.xml sin %q", frag)
		}
	}
	rels1 := string(zipEntryBytes(t, path, "ppt/slides/_rels/slide1.xml.rels"))
	if !strings.Contains(rels1, `Target="../media/image1.png"`) {
		t.Error("rels de slide1 sin imagen")
	}
	slide2 := string(zipEntryBytes(t, path, "ppt/slides/slide2.xml"))
	if !strings.Contains(slide2, `<a:blip r:embed="rId2"/>`) || !strings.Contains(slide2, `descr="Precio"`) {
		t.Error("slide2.xml sin el gráfico de velas")
	}
	rels2 := string(zipEntryBytes(t, path, "ppt/slides/_rels/slide2.xml.rels"))
	if !strings.Contains(rels2, `Target="../media/image2.png"`) {
		t.Error("rels de slide2 sin imagen")
	}
}

func TestCrearOfficeGraficoInvalidoFallaLimpio(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("CHASE_OUTPUT_DIR", tmp)
	a := &Agent{Cerebro: tmp}
	if _, code := a.crearWordAnswer("TITULO: X\nGRAFICO: velas | titulo=X | D1:100,90,98,95"); !strings.HasPrefix(code, "INVALID_ARGS:") {
		t.Fatalf("crear_word con velas inválidas debió fallar limpio: %q", code)
	}
	if _, code := a.crearPPTXAnswer("DIAPOSITIVA: X\nGRAFICO: barras | titulo=X | foo=bar"); !strings.HasPrefix(code, "INVALID_ARGS:") {
		t.Fatalf("crear_pptx con gráfico sin datos debió fallar limpio: %q", code)
	}
	if len(a.pendingFiles) != 0 {
		t.Fatalf("no debió adjuntar nada: %+v", a.pendingFiles)
	}
}
