package library

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// --- fixtures ---------------------------------------------------------

func writeFile(t *testing.T, root, rel string, data []byte) string {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func zipBytes(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	if content, ok := files["mimetype"]; ok {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(content))
	}
	for name, content := range files {
		if name == "mimetype" {
			continue
		}
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(content))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// minimalPDF builds a small valid PDF; pageContents are content
// streams ("" = a page with no text operators, i.e. scanned-like).
func minimalPDF(title string, pageContents []string) []byte {
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := map[int]int{}
	writeObj := func(num int, body string) {
		offsets[num] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", num, body)
	}
	kids := make([]string, len(pageContents))
	for i := range pageContents {
		kids[i] = fmt.Sprintf("%d 0 R", 5+2*i)
	}
	writeObj(1, "<< /Type /Catalog /Pages 2 0 R >>")
	writeObj(2, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pageContents)))
	writeObj(3, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	writeObj(4, fmt.Sprintf("<< /Title (%s) >>", title))
	maxNum := 4
	for i, content := range pageContents {
		pageNum, contentNum := 5+2*i, 6+2*i
		maxNum = contentNum
		writeObj(pageNum, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents %d 0 R /Resources << /Font << /F1 3 0 R >> >> >>", contentNum))
		writeObj(contentNum, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content))
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", maxNum+1)
	for n := 1; n <= maxNum; n++ {
		fmt.Fprintf(&b, "%010d 00000 n \n", offsets[n])
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R /Info 4 0 R >>\nstartxref\n%d\n%%%%EOF\n", maxNum+1, xref)
	return b.Bytes()
}

func pdfTextPage(lines ...string) string {
	var b strings.Builder
	b.WriteString("BT /F1 12 Tf 72 720 Td")
	for i, line := range lines {
		if i > 0 {
			b.WriteString(" T*")
		}
		fmt.Fprintf(&b, " (%s) Tj", line)
	}
	b.WriteString(" ET")
	return b.String()
}

func epubFixture(t *testing.T) []byte {
	t.Helper()
	return zipBytes(t, map[string]string{
		"mimetype": "application/epub+zip",
		"META-INF/container.xml": `<?xml version="1.0"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles>
</container>`,
		"OEBPS/content.opf": `<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:title>Café y plátano en la finca</dc:title>
    <dc:creator>Lucas Mateo Tabares Franco</dc:creator>
    <dc:language>es</dc:language>
  </metadata>
  <manifest>
    <item id="c1" href="cap1.xhtml" media-type="application/xhtml+xml"/>
    <item id="c2" href="cap2.xhtml" media-type="application/xhtml+xml"/>
  </manifest>
  <spine><itemref idref="c1"/><itemref idref="c2"/></spine>
</package>`,
		"OEBPS/cap1.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body>
<h1>La siembra</h1><p>El café se siembra en almácigo con sombra regulada y riego frecuente durante las primeras semanas de crecimiento.</p>
</body></html>`,
		"OEBPS/cap2.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body>
<h1>La cosecha</h1><p>La cosecha selectiva recoge solo el grano maduro, cereza por cereza, en varias pasadas durante la temporada principal.</p>
</body></html>`,
	})
}

func xlsxFixture(t *testing.T) []byte {
	t.Helper()
	return zipBytes(t, map[string]string{
		"xl/workbook.xml": `<?xml version="1.0"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"
  xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<sheets><sheet name="Ventas" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/sharedStrings.xml": `<?xml version="1.0"?>
<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<si><t>producto</t></si><si><t>kilos</t></si><si><t>plátano</t></si></sst>`,
		"xl/worksheets/sheet1.xml": `<?xml version="1.0"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<sheetData>
<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row>
<row r="2"><c r="A2" t="s"><v>2</v></c><c r="B2"><v>120</v></c></row>
</sheetData></worksheet>`,
	})
}

func docxFixture(t *testing.T) []byte {
	t.Helper()
	return zipBytes(t, map[string]string{
		"word/document.xml": `<?xml version="1.0"?><w:document xmlns:w="urn:x"><w:body>` +
			`<w:p><w:r><w:t>Capítulo 1. Arranque</w:t></w:r></w:p>` +
			`<w:p><w:r><w:t>La broca del café ataca el grano en formación y reduce la calidad de la cosecha vendida.</w:t></w:r></w:p>` +
			`</w:body></w:document>`,
	})
}

func odtFixture(t *testing.T) []byte {
	t.Helper()
	return zipBytes(t, map[string]string{
		"mimetype": "application/vnd.oasis.opendocument.text",
		"content.xml": `<office:document-content xmlns:office="urn:x" xmlns:text="urn:y"><office:body><office:text>` +
			`<text:p>La roya amarilla defolia el cafetal susceptible cuando la humedad se mantiene alta por semanas.</text:p>` +
			`</office:text></office:body></office:document-content>`,
	})
}

// buildLibraryFolder creates a mixed folder: several PDFs and texts,
// office files, an exact duplicate, corrupt files, unsupported and
// hidden files. Returns the root.
func buildLibraryFolder(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	manual := minimalPDF("Manual de campo", []string{
		pdfTextPage("La sigatoka negra afecta el platano en zonas humedas del valle cafetero"),
		pdfTextPage("La fertilizacion con nitrogeno y potasio sostiene la produccion del cafetal"),
	})
	writeFile(t, root, "manual.pdf", manual)
	writeFile(t, root, "copia/manual.pdf", manual) // exact duplicate
	writeFile(t, root, "libros/guia.md", []byte(
		"# Guía de poda\n\nLa poda ordena el crecimiento del cafetal y facilita la cosecha de cada temporada en la finca.\n\n"+
			"## Poda de formación\n\nLa poda de formación guía el crecimiento del árbol joven hacia una estructura abierta y productiva.\n\n"+
			"## Poda de renovación\n\nEl zoqueo renueva el cafetal viejo cortando el tallo principal para provocar chupones vigorosos nuevos.\n"))
	writeFile(t, root, "notas.txt", []byte(
		"Capítulo 1. El suelo\nEl suelo franco retiene humedad y nutrientes para la raíz del café durante el verano.\n\n"+
			"Capítulo 2. El agua\nEl riego por goteo ahorra agua en verano y mantiene la humedad cerca de la raíz.\n"))
	writeFile(t, root, "datos/ventas.csv", []byte("producto;cantidad\nCafé pergamino;10\nCacao;15\n"))
	writeFile(t, root, "datos/libro.xlsx", xlsxFixture(t))
	writeFile(t, root, "libro.epub", epubFixture(t))
	writeFile(t, root, "informe.docx", docxFixture(t))
	writeFile(t, root, "acta.odt", odtFixture(t))
	writeFile(t, root, "datos.json", []byte(`[{"finca":"La Vega","cultivo":"aguacate hass","kilos":100}]`))
	writeFile(t, root, "pagina.html", []byte(`<html><head><title>Precios</title><script>var secreto = 1;</script></head>`+
		`<body><h1>Precios del mercado</h1><p>El precio del pergamino subió esta semana en la cooperativa local.</p></body></html>`))
	writeFile(t, root, "roto.epub", []byte("no soy un zip"))
	writeFile(t, root, "falso.xlsx", []byte("tampoco soy un zip"))
	writeFile(t, root, "foto.png", []byte("\x89PNG"))
	writeFile(t, root, ".oculto.txt", []byte("esto no se indexa por defecto"))
	writeFile(t, root, ".git/config.txt", []byte("tampoco esto"))
	return root
}

// --- scan + search ----------------------------------------------------

func TestScanRecursiveFormatsDedupeAndErrors(t *testing.T) {
	root := buildLibraryFolder(t)
	lib, report, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	// 10 unique documents: pdf, md, txt, csv, xlsx, epub, docx, odt,
	// json, html. The duplicate PDF is one document with two paths.
	if report.UniqueDocuments != 10 || report.IndexedFiles != 11 || report.Duplicates != 1 {
		t.Fatalf("report=%+v", report)
	}
	if report.ErrorFiles != 2 {
		t.Fatalf("errores=%+v", lib.Errors)
	}
	errPaths := map[string]bool{}
	for _, e := range lib.Errors {
		errPaths[e.Path] = true
		if e.Stage != "extraccion" || e.Error == "" {
			t.Fatalf("error mal registrado: %+v", e)
		}
	}
	if !errPaths["roto.epub"] || !errPaths["falso.xlsx"] {
		t.Fatalf("faltan errores por archivo: %+v", lib.Errors)
	}
	if report.SkippedUnsupported != 1 || report.SkippedHidden < 2 {
		t.Fatalf("skipped: %+v", report)
	}
	// Dedupe: primary path is the first in sorted order, both listed.
	doc, err := lib.FindDocument("manual.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if doc.PrimaryPath() != "copia/manual.pdf" || len(doc.Paths) != 2 {
		t.Fatalf("dedupe paths=%v", doc.PathStrings())
	}
	if len(doc.SHA256) != 64 || doc.ID != doc.SHA256 {
		t.Fatalf("sha=%q", doc.SHA256)
	}
	// Hidden content is not searchable.
	if hits := lib.Search("oculto indexa defecto", 5); len(hits) != 0 {
		t.Fatalf("lo oculto se filtró: %+v", hits)
	}
	if hits := lib.Search("secreto", 5); len(hits) != 0 {
		t.Fatalf("el script HTML se filtró: %+v", hits)
	}
}

func TestSearchMultiDocumentCitations(t *testing.T) {
	root := buildLibraryFolder(t)
	lib, _, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	// PDF: page citation, accent-insensitive, duplicate listed once.
	hits := lib.Search("fertilizacion nitrogeno potasio", 5)
	if len(hits) == 0 || hits[0].Format != "pdf" || hits[0].Page != 2 {
		t.Fatalf("hits pdf=%+v", hits)
	}
	if !strings.Contains(hits[0].Citation, "copia/manual.pdf") ||
		!strings.Contains(hits[0].Citation, "p. 2") ||
		len(hits[0].Paths) != 2 {
		t.Fatalf("citation=%q paths=%v", hits[0].Citation, hits[0].Paths)
	}
	// Markdown chapter citation.
	hits = lib.Search("zoqueo chupones", 5)
	if len(hits) == 0 || hits[0].Path != "libros/guia.md" || hits[0].Chapter == 0 ||
		!strings.Contains(hits[0].Citation, "cap.") {
		t.Fatalf("hits md=%+v", hits)
	}
	// EPUB chapter, DOCX, ODT, JSON, HTML, CSV, XLSX sheet+row.
	cases := []struct {
		query, path, citationPart string
	}{
		{"cosecha selectiva cereza", "libro.epub", "cap. 2"},
		{"broca grano formacion", "informe.docx", "informe.docx"},
		{"roya amarilla defolia", "acta.odt", "acta.odt"},
		{"aguacate hass", "datos.json", "datos.json"},
		{"precio pergamino cooperativa", "pagina.html", "pagina.html"},
		{"cacao cantidad", "datos/ventas.csv", "hoja"},
		{"platano kilos", "datos/libro.xlsx", "hoja «Ventas»"},
	}
	for _, c := range cases {
		hits := lib.Search(c.query, 5)
		found := false
		for _, h := range hits {
			if h.Path == c.path && strings.Contains(h.Citation, c.citationPart) {
				found = true
			}
		}
		if !found {
			t.Errorf("query %q: sin hit en %s con cita %q; hits=%+v", c.query, c.path, c.citationPart, hits)
		}
	}
	// XLSX hit carries sheet and row range.
	hits = lib.Search("platano", 5)
	foundSheet := false
	for _, h := range hits {
		if h.Sheet == "Ventas" && h.RowStart >= 1 && h.RowEnd >= h.RowStart {
			foundSheet = true
		}
	}
	if !foundSheet {
		t.Fatalf("hit xlsx sin hoja/filas: %+v", hits)
	}
	// Absent topic: honest nil. Title search finds the EPUB.
	if hits := lib.Search("tractor submarino", 5); hits != nil {
		t.Fatalf("tema ausente debe dar nil: %+v", hits)
	}
	if hits := lib.Search("Café y plátano en la finca", 5); len(hits) == 0 || hits[0].Path != "libro.epub" {
		t.Fatalf("búsqueda por título: %+v", hits)
	}
	// Diverse search caps per document.
	hits = lib.SearchDiverse("café cosecha suelo agua poda", 10, 1)
	seen := map[string]bool{}
	for _, h := range hits {
		if seen[h.DocumentID] {
			t.Fatalf("SearchDiverse repitió documento: %+v", hits)
		}
		seen[h.DocumentID] = true
	}
	if len(hits) < 3 {
		t.Fatalf("SearchDiverse debió traer varios documentos: %+v", hits)
	}
}

func TestFichaAndExtractiveSummary(t *testing.T) {
	root := buildLibraryFolder(t)
	lib, _, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	ficha := lib.Ficha()
	for _, want := range []string{"10 documentos únicos", "1 duplicados", "roto.epub", "Manual de campo", "Formatos:"} {
		if !strings.Contains(ficha, want) {
			t.Errorf("ficha sin %q:\n%s", want, ficha)
		}
	}
	docFicha, err := lib.DocumentFicha("libros/guia.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(docFicha, "Guía de poda") || !strings.Contains(docFicha, "Resumen extractivo") {
		t.Fatalf("document ficha:\n%s", docFicha)
	}
	summary, err := lib.Summarize("Guía de poda", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(summary) == 0 || len(summary) > 3 {
		t.Fatalf("summary=%+v", summary)
	}
	for _, s := range summary {
		if !strings.Contains(s.Citation, "libros/guia.md") || !strings.Contains(s.Citation, "cap.") {
			t.Fatalf("frase sin cita completa: %+v", s)
		}
		// Extractive: the sentence must exist verbatim in a chunk.
		doc, _ := lib.FindDocument("libros/guia.md")
		found := false
		for _, ch := range doc.Chunks {
			if strings.Contains(strings.Join(strings.Fields(ch.Text), " "), s.Text) {
				found = true
			}
		}
		if !found {
			t.Fatalf("frase no extractiva: %q", s.Text)
		}
	}
	all := lib.SummarizeAll(6, 1)
	if len(all) == 0 {
		t.Fatal("SummarizeAll vacío")
	}
	seen := map[string]bool{}
	for _, s := range all {
		if seen[s.DocumentID] {
			t.Fatalf("SummarizeAll repitió documento con tope 1: %+v", all)
		}
		seen[s.DocumentID] = true
	}
	// FindDocument: alias path, title, ambiguity, absence.
	if _, err := lib.FindDocument("copia/manual.pdf"); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.FindDocument("libr"); !errors.Is(err, ErrAmbiguous) {
		t.Fatalf("esperaba ErrAmbiguous, llegó %v", err)
	}
	if _, err := lib.FindDocument("no-existe-esto"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("esperaba ErrNotFound, llegó %v", err)
	}
}

// --- persistent index + incremental -----------------------------------

func TestEnsureIndexIncremental(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a.txt", []byte("Capítulo 1. Inicio\nEl almácigo de café necesita sombra regulada y riego frecuente.\n"))
	bPath := writeFile(t, root, "sub/b.md", []byte("# Notas\n\n## Riego\n\nEl riego por goteo ahorra agua durante el verano seco.\n"))
	writeFile(t, root, "roto.epub", []byte("no soy zip"))
	// Index inside the root with a supported extension: it must
	// never index itself.
	indexPath := filepath.Join(root, "indice.json")

	lib, report, err := EnsureIndex(root, indexPath)
	if err != nil {
		t.Fatal(err)
	}
	if !report.RebuiltIndex || report.ParsedFiles != 2 || report.ErrorFiles != 1 || report.UniqueDocuments != 2 {
		t.Fatalf("primer EnsureIndex: %+v errores=%+v", report, lib.Errors)
	}
	if st, err := os.Stat(indexPath); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("índice mode=%v err=%v", st.Mode(), err)
	}
	// Load alone (no folder access) searches fine.
	loaded, err := Load(indexPath)
	if err != nil {
		t.Fatal(err)
	}
	if hits := loaded.Search("almacigo sombra", 3); len(hits) == 0 {
		t.Fatal("Load+Search sin hits")
	}

	// Second run: everything trusted by size+mtime, nothing parsed,
	// the failing file is not retried, the index is not a document.
	lib, report, err = EnsureIndex(root, indexPath)
	if err != nil {
		t.Fatal(err)
	}
	if report.RebuiltIndex || report.ParsedFiles != 0 || report.ReusedFiles != 2 || report.ReusedErrors != 1 {
		t.Fatalf("segundo EnsureIndex: %+v", report)
	}
	if _, err := lib.FindDocument("indice.json"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("el índice se indexó a sí mismo: %v", err)
	}

	// Modify one file (content + mtime): only it is re-parsed.
	if err := os.WriteFile(bPath, []byte("# Notas\n\n## Riego\n\nEl fertirriego con venturi dosifica el abono en el agua.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(bPath, future, future); err != nil {
		t.Fatal(err)
	}
	lib, report, err = EnsureIndex(root, indexPath)
	if err != nil {
		t.Fatal(err)
	}
	if report.ParsedFiles != 1 || report.ReusedFiles != 1 {
		t.Fatalf("tras modificar: %+v", report)
	}
	if hits := lib.Search("fertirriego venturi", 3); len(hits) == 0 {
		t.Fatal("contenido nuevo no buscable")
	}
	if hits := lib.Search("goteo ahorra", 3); len(hits) != 0 {
		t.Fatalf("contenido viejo sigue en el índice: %+v", hits)
	}

	// Move a file: new path, known hash, no re-parse.
	if err := os.Rename(filepath.Join(root, "a.txt"), filepath.Join(root, "sub", "a-renombrado.txt")); err != nil {
		t.Fatal(err)
	}
	lib, report, err = EnsureIndex(root, indexPath)
	if err != nil {
		t.Fatal(err)
	}
	if report.ReusedByHash != 1 || report.ParsedFiles != 0 {
		t.Fatalf("tras mover: %+v", report)
	}
	if _, err := lib.FindDocument("sub/a-renombrado.txt"); err != nil {
		t.Fatal(err)
	}

	// Delete a file: it drops out and is counted as removed.
	if err := os.Remove(bPath); err != nil {
		t.Fatal(err)
	}
	lib, report, err = EnsureIndex(root, indexPath)
	if err != nil {
		t.Fatal(err)
	}
	if report.UniqueDocuments != 1 || report.RemovedFiles < 1 {
		t.Fatalf("tras borrar: %+v", report)
	}
	if hits := lib.Search("fertirriego", 3); len(hits) != 0 {
		t.Fatalf("documento borrado sigue buscable: %+v", hits)
	}

	// Corrupt index: rebuilt from the folder, reason declared.
	if err := os.WriteFile(indexPath, []byte("{no json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(indexPath); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("Load corrupto: %v", err)
	}
	lib, report, err = EnsureIndex(root, indexPath)
	if err != nil {
		t.Fatal(err)
	}
	if !report.RebuiltIndex || report.IndexLoadError == "" || report.UniqueDocuments != 1 {
		t.Fatalf("tras corromper índice: %+v", report)
	}
}

func TestForceRehashCatchesSameSizeSameMtime(t *testing.T) {
	root := t.TempDir()
	path := writeFile(t, root, "nota.txt", []byte("El gato duerme tranquilo en la casa de la finca durante la tarde.\n"))
	indexPath := filepath.Join(root, DefaultIndexName)
	if _, _, err := EnsureIndex(root, indexPath); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	// Same length ("gato" -> "pato"), mtime restored: the mtime
	// shortcut cannot see it, ForceRehash can.
	if err := os.WriteFile(path, []byte("El pato duerme tranquilo en la casa de la finca durante la tarde.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, st.ModTime(), st.ModTime()); err != nil {
		t.Fatal(err)
	}
	lib, report, err := EnsureIndex(root, indexPath)
	if err != nil {
		t.Fatal(err)
	}
	if report.ReusedFiles != 1 || len(lib.Search("gato", 3)) == 0 {
		t.Fatalf("atajo mtime debió reutilizar: %+v", report)
	}
	lib, report, err = EnsureIndex(root, indexPath, WithForceRehash(true))
	if err != nil {
		t.Fatal(err)
	}
	if report.ParsedFiles != 1 || len(lib.Search("pato", 3)) == 0 || len(lib.Search("gato", 3)) != 0 {
		t.Fatalf("ForceRehash debió detectar el cambio: %+v", report)
	}
}

func TestRaisingGlobalCapsTakesEffect(t *testing.T) {
	root := t.TempDir()
	long := strings.Repeat("El café de la finca se cosecha por pasadas selectivas cada semana. ", 30)
	writeFile(t, root, "a.txt", []byte(long+"\n"))
	writeFile(t, root, "b.txt", []byte("El plátano se cosecha por racimos maduros durante todo el año.\n"))
	indexPath := filepath.Join(root, DefaultIndexName)

	// Tight caps: one document, one chunk, the other file rejected.
	lib, report, err := EnsureIndex(root, indexPath, WithLimits(Limits{MaxDocuments: 1, MaxChunks: 1, ChunkRunes: 200}))
	if err != nil {
		t.Fatal(err)
	}
	if report.UniqueDocuments != 1 || lib.ChunkCount() != 1 || report.ErrorFiles != 1 {
		t.Fatalf("topes estrechos: %+v chunks=%d errores=%+v", report, lib.ChunkCount(), lib.Errors)
	}
	// Same caps again: mtime shortcut, nothing re-parsed.
	if _, report, err = EnsureIndex(root, indexPath, WithLimits(Limits{MaxDocuments: 1, MaxChunks: 1, ChunkRunes: 200})); err != nil || report.ParsedFiles != 0 {
		t.Fatalf("mismos topes: %+v err=%v", report, err)
	}
	// Raised caps: the rejected file indexes and the truncated
	// document is re-parsed to recover its chunks, despite mtimes.
	lib, report, err = EnsureIndex(root, indexPath, WithLimits(Limits{ChunkRunes: 200}))
	if err != nil {
		t.Fatal(err)
	}
	if report.UniqueDocuments != 2 || lib.ChunkCount() <= 2 || report.ErrorFiles != 0 {
		t.Fatalf("topes subidos: %+v chunks=%d errores=%+v", report, lib.ChunkCount(), lib.Errors)
	}
}

func TestEnsureDefaultIndexHidden(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "uno.txt", []byte("El café pergamino se seca en marquesina con ventilación constante.\n"))
	lib, report, err := Ensure(root)
	if err != nil {
		t.Fatal(err)
	}
	if report.UniqueDocuments != 1 {
		t.Fatalf("Ensure: %+v", report)
	}
	if _, err := os.Stat(DefaultIndexPath(root)); err != nil {
		t.Fatal(err)
	}
	// A plain Scan skips the hidden index instead of indexing it.
	lib, report, err = Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if report.UniqueDocuments != 1 || report.ErrorFiles != 0 {
		t.Fatalf("Scan con índice presente: %+v errores=%+v", report, lib.Errors)
	}
	// Second Ensure reuses.
	if _, report, err = Ensure(root); err != nil || report.ReusedFiles != 1 {
		t.Fatalf("segundo Ensure: %+v err=%v", report, err)
	}
}

// --- limits, scanned, symlinks, context --------------------------------

func TestLimitsAreDeclaredNotFatal(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a.txt", []byte("Texto corto sobre café y suelo franco de la finca.\n"))
	writeFile(t, root, "b.txt", []byte("Otro texto sobre plátano y riego por goteo en verano.\n"))
	writeFile(t, root, "grande.txt", []byte(strings.Repeat("palabra ", 500)))
	writeFile(t, root, "nivel1/c.txt", []byte("Texto en subcarpeta sobre cosecha selectiva de cereza.\n"))
	writeFile(t, root, "nivel1/nivel2/d.txt", []byte("Texto profundo sobre zoqueo y renovación del cafetal.\n"))

	// Per-file size: error for the big one, the rest indexes.
	lib, report, err := Scan(root, WithLimits(Limits{MaxFileBytes: 200}))
	if err != nil {
		t.Fatal(err)
	}
	foundLimit := false
	for _, e := range lib.Errors {
		if e.Path == "grande.txt" && e.Stage == "limite" {
			foundLimit = true
		}
	}
	if !foundLimit || report.UniqueDocuments == 0 {
		t.Fatalf("límite por archivo: report=%+v errores=%+v", report, lib.Errors)
	}

	// MaxFiles stops the scan and declares truncation.
	lib, report, err = Scan(root, WithLimits(Limits{MaxFiles: 2}))
	if err != nil {
		t.Fatal(err)
	}
	if report.ScannedFiles != 2 || !report.Truncated || !lib.Truncated || len(lib.LimitNotes) == 0 {
		t.Fatalf("MaxFiles: %+v notas=%v", report, lib.LimitNotes)
	}
	if !strings.Contains(lib.Ficha(), "truncado") {
		t.Fatalf("ficha debió declarar truncamiento:\n%s", lib.Ficha())
	}

	// MaxDepth: nivel1 sí, nivel2 no.
	lib, report, err = Scan(root, WithLimits(Limits{MaxDepth: 1}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lib.FindDocument("nivel1/c.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.FindDocument("nivel1/nivel2/d.txt"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("profundidad no respetada: %v", err)
	}
	if report.SkippedByDepth < 1 || !report.Truncated {
		t.Fatalf("MaxDepth report=%+v", report)
	}

	// MaxDocuments: extra uniques become limit errors, not a crash.
	lib, report, err = Scan(root, WithLimits(Limits{MaxDocuments: 1, MaxFileBytes: 200}))
	if err != nil {
		t.Fatal(err)
	}
	if report.UniqueDocuments != 1 || report.SkippedByLimit == 0 {
		t.Fatalf("MaxDocuments: %+v errores=%+v", report, lib.Errors)
	}

	// MaxChunks truncates chunk text and declares it.
	lib, _, err = Scan(root, WithLimits(Limits{MaxChunks: 1, ChunkRunes: 200}))
	if err != nil {
		t.Fatal(err)
	}
	if lib.ChunkCount() > 1 || !lib.Truncated {
		t.Fatalf("MaxChunks: chunks=%d truncated=%v", lib.ChunkCount(), lib.Truncated)
	}
}

func TestScannedPDFAndEmptyTextKeptHonestly(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "escaneado.pdf", minimalPDF("Escaneado", []string{"", "", ""}))
	writeFile(t, root, "vacio.txt", []byte(""))
	writeFile(t, root, "bueno.txt", []byte("El análisis de suelo manda la dosis de fertilizante en cada lote.\n"))
	lib, report, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if report.UniqueDocuments != 3 || report.ErrorFiles != 0 {
		t.Fatalf("report=%+v errores=%+v", report, lib.Errors)
	}
	doc, err := lib.FindDocument("escaneado.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if doc.Quality != "escaneado" || len(doc.Chunks) != 0 || !strings.Contains(doc.Ficha(), "OCR") {
		t.Fatalf("escaneado: quality=%q ficha=%q", doc.Quality, doc.Ficha())
	}
	if hits := lib.Search("cualquiera", 3); len(hits) != 0 {
		t.Fatalf("el escaneado no debe inventar hits: %+v", hits)
	}
	if summary, err := lib.Summarize("escaneado.pdf", 3); err != nil || len(summary) != 0 {
		t.Fatalf("resumen de escaneado: %+v err=%v", summary, err)
	}
}

func TestSymlinksSkippedByDefaultFollowedOnRequest(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "biblioteca")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "propio.txt", []byte("Documento propio sobre café de la finca y su cosecha.\n"))
	outside := writeFile(t, parent, "fuera.txt", []byte("Documento externo sobre aguacate hass de exportación.\n"))
	if err := os.Symlink(outside, filepath.Join(root, "enlace.txt")); err != nil {
		t.Skipf("sin symlinks en este entorno: %v", err)
	}
	if err := os.Symlink(root, filepath.Join(root, "bucle")); err != nil {
		t.Fatal(err)
	}
	lib, report, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if report.UniqueDocuments != 1 || report.SkippedSymlinks < 1 {
		t.Fatalf("default: %+v", report)
	}
	if hits := lib.Search("aguacate", 3); len(hits) != 0 {
		t.Fatalf("symlink seguido sin pedirlo: %+v", hits)
	}
	// Following terminates despite the cycle and indexes the target.
	lib, report, err = Scan(root, WithFollowSymlinks(true))
	if err != nil {
		t.Fatal(err)
	}
	if hits := lib.Search("aguacate hass", 3); len(hits) == 0 {
		t.Fatalf("FollowSymlinks no indexó el destino: %+v", report)
	}
}

func TestCSVChunkRowCitationAndHeader(t *testing.T) {
	root := t.TempDir()
	var sb strings.Builder
	sb.WriteString("producto;kilos\n")
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&sb, "lote-%02d;%d\n", i, 100+i)
	}
	sb.WriteString("maracuyá especial;999\n")
	writeFile(t, root, "lotes.csv", []byte(sb.String()))
	lib, _, err := Scan(root, WithLimits(Limits{ChunkRunes: 200}))
	if err != nil {
		t.Fatal(err)
	}
	hits := lib.Search("maracuyá especial", 3)
	if len(hits) == 0 {
		t.Fatal("sin hit en CSV largo")
	}
	h := hits[0]
	if h.RowStart <= 1 || !strings.Contains(h.Citation, "filas") {
		t.Fatalf("cita de filas: %+v", h)
	}
	if !strings.Contains(h.Text, "producto | kilos") {
		t.Fatalf("fragmento tardío sin encabezado repetido:\n%s", h.Text)
	}
}

func TestScanErrorsAndContext(t *testing.T) {
	if _, _, err := Scan(filepath.Join(t.TempDir(), "no-existe")); err == nil {
		t.Fatal("raíz inexistente debió fallar")
	}
	file := writeFile(t, t.TempDir(), "archivo.txt", []byte("hola"))
	if _, _, err := Scan(file); err == nil {
		t.Fatal("raíz archivo debió fallar")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := ScanContext(ctx, t.TempDir()); !errors.Is(err, context.Canceled) {
		t.Fatalf("contexto cancelado: %v", err)
	}
	if _, err := Load(filepath.Join(t.TempDir(), "nada.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Load ausente: %v", err)
	}
	// Empty folder: empty library, honest ficha, nil search.
	lib, report, err := Scan(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if report.UniqueDocuments != 0 || lib.Search("café", 3) != nil || !strings.Contains(lib.Ficha(), "0 documentos") {
		t.Fatalf("vacía: %+v ficha=%q", report, lib.Ficha())
	}
}

// A read-only folder (server cerebro under ProtectSystem=strict)
// must still be readable: the index falls back outside the folder
// and the next run reuses it from there.
func TestEnsureReadOnlyFolderFallsBackOutside(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "cafe.md", []byte("# Café\nLa fertilización del café con abonado orgánico.\n"))
	fallbackDir := t.TempDir()
	t.Setenv("CHASE_LIBRARY_INDEX_DIR", fallbackDir)
	if err := os.Chmod(root, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(root, 0o755) })
	blocker := writeFile(t, t.TempDir(), "bloqueo", []byte("x"))
	lib, rep, err := EnsureIndex(root, filepath.Join(blocker, ".chase-library.json"))
	if err != nil {
		t.Fatalf("carpeta de solo lectura debió leerse con fallback: %v", err)
	}
	if !rep.IndexFallback || rep.IndexPath == "" || filepath.Dir(rep.IndexPath) != fallbackDir {
		t.Fatalf("fallback no declarado: %+v", rep)
	}
	if _, err := os.Stat(DefaultIndexPath(root)); !os.IsNotExist(err) {
		t.Fatalf("no debió escribir dentro de la carpeta de solo lectura: %v", err)
	}
	if hits := lib.SearchHybrid("abonado", 3, 2); len(hits) == 0 {
		t.Fatal("sin hit híbrido en carpeta de solo lectura")
	}
	lib2, rep2, err := EnsureIndex(root, filepath.Join(blocker, ".chase-library.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !rep2.IndexFallback || rep2.SavedIndex || rep2.ParsedFiles != 0 || lib2.DocumentCount() != 1 {
		t.Fatalf("segunda corrida debió reutilizar el fallback: %+v", rep2)
	}
}
