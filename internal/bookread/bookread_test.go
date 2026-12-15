package bookread

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// --- fixtures ---------------------------------------------------------

func zipBytes(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	// Deterministic order: mimetype first when present (EPUB rule).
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
    <item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
    <item id="c1" href="cap1.xhtml" media-type="application/xhtml+xml"/>
    <item id="c2" href="cap2.xhtml" media-type="application/xhtml+xml"/>
    <item id="c3" href="cap3.xhtml" media-type="application/xhtml+xml"/>
  </manifest>
  <spine><itemref idref="nav"/><itemref idref="c1"/><itemref idref="c2"/><itemref idref="c3"/></spine>
</package>`,
		"OEBPS/nav.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body>
<nav epub:type="toc"><ol>
  <li><a href="cap1.xhtml">La siembra</a>
    <ol><li><a href="cap1.xhtml#semilla">La semilla</a></li></ol></li>
  <li><a href="cap2.xhtml">La fertilización</a></li>
  <li><a href="cap3.xhtml">La cosecha</a></li>
</ol></nav>
<nav epub:type="landmarks"><ol><li><a href="cap1.xhtml">Inicio</a></li></ol></nav>
</body></html>`,
		"OEBPS/cap1.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><head><title>x</title><style>p{}</style></head><body>
<h1>La siembra</h1><p>El café se siembra en almácigo con sombra&nbsp;regulada y riego frecuente durante las primeras semanas.</p>
<script>alert("no")</script></body></html>`,
		"OEBPS/cap2.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body>
<h1>La fertilización</h1><p>La fertilización con nitrógeno y potasio sostiene la producción del cafetal en suelos ácidos del Valle.</p>
<p>El análisis de suelo manda la dosis: sin análisis, fertilizar es adivinar.</p></body></html>`,
		"OEBPS/cap3.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body>
<h1>La cosecha</h1><p>La cosecha selectiva recoge solo el grano maduro, cereza por cereza, en varias pasadas.</p></body></html>`,
	})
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

// --- EPUB -------------------------------------------------------------

func TestEPUBChaptersTOCAndSearch(t *testing.T) {
	book, err := OpenBytes("cafe.epub", epubFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if book.Title != "Café y plátano en la finca" || book.Author != "Lucas Mateo Tabares Franco" || book.Language != "es" {
		t.Fatalf("metadata: %+v", book)
	}
	if len(book.Chapters) != 3 {
		t.Fatalf("chapters=%d, want 3 (nav excluded): %+v", len(book.Chapters), book.Chapters)
	}
	if book.Chapters[1].Title != "La fertilización" {
		t.Fatalf("chapter 2 title=%q", book.Chapters[1].Title)
	}
	if strings.Contains(book.Text(), "alert") {
		t.Fatal("script content leaked into text")
	}
	// TOC: 4 entries (landmarks excluded), nested depth, chapter links.
	if len(book.TOC) != 4 {
		t.Fatalf("toc=%+v", book.TOC)
	}
	if book.TOC[1].Title != "La semilla" || book.TOC[1].Depth != 1 || book.TOC[1].Chapter != 1 {
		t.Fatalf("nested toc entry: %+v", book.TOC[1])
	}
	if book.TOC[2].Chapter != 2 {
		t.Fatalf("toc chapter link: %+v", book.TOC[2])
	}
	if book.Quality.Level != QualityGood {
		t.Fatalf("quality=%+v", book.Quality)
	}
	// BM25: accent-insensitive query finds chapter 2, with citation.
	hits := book.Search("fertilizacion nitrogeno suelo", 5)
	if len(hits) == 0 || hits[0].Chunk.Chapter != 2 {
		t.Fatalf("hits=%+v", hits)
	}
	if !strings.Contains(hits[0].Citation, "«Café y plátano en la finca»") ||
		!strings.Contains(hits[0].Citation, "cap. 2") ||
		!strings.Contains(hits[0].Citation, "fertilización") {
		t.Fatalf("citation=%q", hits[0].Citation)
	}
	if hits := book.Search("tractor submarino", 5); hits != nil {
		t.Fatalf("absent topic must return nil, got %+v", hits)
	}
	if !strings.Contains(book.Ficha(), "3 capítulos") {
		t.Fatalf("ficha=%q", book.Ficha())
	}
}

func TestEPUBNCXFallbackAndTraversal(t *testing.T) {
	data := zipBytes(t, map[string]string{
		"mimetype":               "application/epub+zip",
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="content.opf"/></rootfiles></container>`,
		"content.opf": `<package xmlns="http://www.idpf.org/2007/opf" version="2.0">
<metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Viejo</dc:title></metadata>
<manifest>
<item id="ncx" href="toc.ncx" media-type="application/x-dtbncx+xml"/>
<item id="a" href="a.xhtml" media-type="application/xhtml+xml"/>
<item id="evil" href="../fuera.xhtml" media-type="application/xhtml+xml"/>
</manifest>
<spine toc="ncx"><itemref idref="a"/><itemref idref="evil"/></spine></package>`,
		"toc.ncx": `<ncx xmlns="http://www.daisy.org/z3986/2005/ncx/"><navMap>
<navPoint><navLabel><text>Primero</text></navLabel><content src="a.xhtml"/>
<navPoint><navLabel><text>Anidado</text></navLabel><content src="a.xhtml#x"/></navPoint>
</navPoint></navMap></ncx>`,
		"a.xhtml": `<html><body><h1>Primero</h1><p>Texto del primer capítulo con palabras suficientes para contar.</p></body></html>`,
	})
	book, err := OpenBytes("viejo.epub", data)
	if err != nil {
		t.Fatal(err)
	}
	if len(book.Chapters) != 1 {
		t.Fatalf("traversal href must be skipped, chapters=%+v", book.Chapters)
	}
	if len(book.TOC) != 2 || book.TOC[1].Depth != 1 || book.TOC[0].Chapter != 1 {
		t.Fatalf("ncx toc=%+v", book.TOC)
	}
}

func TestEPUBCorruptAndZipBomb(t *testing.T) {
	if _, err := OpenBytes("x.epub", []byte("no soy zip")); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("err=%v, want ErrCorrupt", err)
	}
	big := zipBytes(t, map[string]string{
		"META-INF/container.xml": strings.Repeat("a", 100000),
	})
	_, err := OpenBytes("x.epub", big, WithLimits(Limits{MaxUncompressedBytes: 1000}))
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err=%v, want ErrTooLarge", err)
	}
}

// --- MD / TXT / DOCX / ODT --------------------------------------------

func TestMarkdownChapters(t *testing.T) {
	md := "---\ntitle: Guía de poda\nauthor: Lucas Mateo Tabares Franco\n---\n" +
		"# Guía de poda\n\nIntroducción breve al tema.\n\n" +
		"## Poda de formación\n\nLa poda de formación guía el **crecimiento** del árbol joven.\n\n" +
		"## Poda de renovación\n\nEl zoqueo renueva el cafetal viejo.\n"
	book, err := OpenBytes("guia.md", []byte(md))
	if err != nil {
		t.Fatal(err)
	}
	if book.Title != "Guía de poda" || book.Author != "Lucas Mateo Tabares Franco" {
		t.Fatalf("metadata title=%q author=%q", book.Title, book.Author)
	}
	if len(book.Chapters) != 3 { // Inicio + 2 sections
		t.Fatalf("chapters=%+v", book.Chapters)
	}
	if book.Chapters[1].Title != "Poda de formación" || strings.Contains(book.Chapters[1].Text, "**") {
		t.Fatalf("chapter=%+v", book.Chapters[1])
	}
	hits := book.Search("zoqueo cafetal", 3)
	if len(hits) == 0 || hits[0].Chunk.Chapter != 3 {
		t.Fatalf("hits=%+v", hits)
	}
}

func TestPlainTextChapterSplit(t *testing.T) {
	txt := "Prólogo del autor con contexto suficiente.\n\n" +
		"Capítulo 1. El suelo\nEl suelo franco retiene humedad y nutrientes para la raíz.\n\n" +
		"Capítulo 2. El agua\nEl riego por goteo ahorra agua en verano.\n"
	book, err := OpenBytes("libro.txt", []byte(txt))
	if err != nil {
		t.Fatal(err)
	}
	if len(book.Chapters) != 3 || book.Chapters[1].Title != "Capítulo 1. El suelo" {
		t.Fatalf("chapters=%+v", book.Chapters)
	}
	if len(book.TOC) != 2 || book.TOC[0].Chapter != 2 {
		t.Fatalf("toc=%+v", book.TOC)
	}
}

func TestDOCXAndODTBasic(t *testing.T) {
	docx := zipBytes(t, map[string]string{
		"word/document.xml": `<?xml version="1.0"?><w:document xmlns:w="urn:x"><w:body>` +
			`<w:p><w:r><w:t>Capítulo 1. Arranque</w:t></w:r></w:p>` +
			`<w:p><w:r><w:t>La broca del café ataca el grano en formación.</w:t></w:r></w:p>` +
			`</w:body></w:document>`,
	})
	book, err := OpenBytes("informe.docx", docx)
	if err != nil {
		t.Fatal(err)
	}
	if len(book.Chapters) != 1 || book.Chapters[0].Title != "Capítulo 1. Arranque" {
		t.Fatalf("docx chapters=%+v", book.Chapters)
	}
	if hits := book.Search("broca grano", 3); len(hits) == 0 {
		t.Fatal("docx search found nothing")
	}

	odt := zipBytes(t, map[string]string{
		"mimetype": "application/vnd.oasis.opendocument.text",
		"content.xml": `<office:document-content xmlns:office="urn:x" xmlns:text="urn:y"><office:body><office:text>` +
			`<text:p>La roya amarilla defolia el cafetal susceptible.</text:p>` +
			`</office:text></office:body></office:document-content>`,
	})
	book, err = OpenBytes("nota.odt", odt)
	if err != nil {
		t.Fatal(err)
	}
	if book.Words() == 0 || !strings.Contains(book.Text(), "roya") {
		t.Fatalf("odt text=%q", book.Text())
	}
}

// --- PDF quality --------------------------------------------------------

func TestPDFPagesQualityAndCitation(t *testing.T) {
	pdf := minimalPDF("Manual de campo", []string{
		pdfTextPage("La sigatoka negra afecta el platano en zonas humedas del valle"),
		pdfTextPage("El manejo integrado combina deshoje y fungicidas de contacto"),
		"", // scanned page inside a text PDF
		pdfTextPage("La cosecha de platano se hace por racimos maduros cada semana"),
	})
	book, err := OpenBytes("manual.pdf", pdf)
	if err != nil {
		t.Fatal(err)
	}
	if book.Title != "Manual de campo" || len(book.Chapters) != 4 {
		t.Fatalf("title=%q chapters=%d", book.Title, len(book.Chapters))
	}
	if book.Chapters[2].Text != "" || book.Chapters[2].Title != "Página 3" {
		t.Fatalf("empty page must keep its number: %+v", book.Chapters[2])
	}
	if book.Quality.Level != QualityPartial || book.Quality.EmptyUnits != 1 || book.Quality.NeedsOCR {
		t.Fatalf("quality=%+v", book.Quality)
	}
	hits := book.Search("sigatoka platano", 3)
	if len(hits) == 0 || hits[0].Chunk.Chapter != 1 || !strings.Contains(hits[0].Citation, "p. 1") {
		t.Fatalf("hits=%+v", hits)
	}
}

func TestPDFScannedDeclaresOCR(t *testing.T) {
	pdf := minimalPDF("Escaneado", []string{"", "", ""})
	book, err := OpenBytes("escaneado.pdf", pdf)
	if err != nil {
		t.Fatal(err)
	}
	if book.Quality.Level != QualityScanned || !book.Quality.NeedsOCR || book.Quality.Score != 0 {
		t.Fatalf("quality=%+v", book.Quality)
	}
	if !strings.Contains(book.Ficha(), "escaneado") {
		t.Fatalf("ficha=%q", book.Ficha())
	}
	if hits := book.Search("cualquiera", 3); hits != nil {
		t.Fatalf("scanned book must not invent hits: %+v", hits)
	}
}

// --- index --------------------------------------------------------------

func TestIndexSaveLoadSearchAndStale(t *testing.T) {
	dir := t.TempDir()
	bookPath := filepath.Join(dir, "cafe.epub")
	indexPath := filepath.Join(dir, "cafe.index.json")
	if err := os.WriteFile(bookPath, epubFixture(t), 0o644); err != nil {
		t.Fatal(err)
	}
	ix, rebuilt, err := EnsureIndex(bookPath, indexPath)
	if err != nil || !rebuilt {
		t.Fatalf("first EnsureIndex rebuilt=%v err=%v", rebuilt, err)
	}
	if len(ix.SHA256) != 64 || len(ix.Chunks) == 0 || len(ix.Postings) == 0 {
		t.Fatalf("index=%+v", ix)
	}
	// Second call reuses the JSON index (same hash).
	ix2, rebuilt, err := EnsureIndex(bookPath, indexPath)
	if err != nil || rebuilt {
		t.Fatalf("second EnsureIndex rebuilt=%v err=%v", rebuilt, err)
	}
	hits := ix2.Search("cosecha selectiva cereza", 3)
	if len(hits) == 0 || hits[0].Chunk.Chapter != 3 {
		t.Fatalf("index hits=%+v", hits)
	}
	if !strings.Contains(hits[0].Citation, "cap. 3") {
		t.Fatalf("citation=%q", hits[0].Citation)
	}
	// Replace the book: hash changes, index must rebuild.
	if err := os.WriteFile(bookPath, []byte("# Otro\n\n## Único\n\nContenido distinto sobre aguacate hass.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Same path, new extension-less content is Markdown by sniff? No:
	// .epub extension wins and fails honestly. Use a .md path instead.
	mdPath := filepath.Join(dir, "otro.md")
	if err := os.WriteFile(mdPath, []byte("# Otro\n\n## Único\n\nContenido distinto sobre aguacate hass.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ix3, rebuilt, err := EnsureIndex(mdPath, indexPath)
	if err != nil || !rebuilt {
		t.Fatalf("stale EnsureIndex rebuilt=%v err=%v", rebuilt, err)
	}
	if ix3.SHA256 == ix.SHA256 {
		t.Fatal("index hash did not change after book replacement")
	}
	if hits := ix3.Search("aguacate", 3); len(hits) == 0 {
		t.Fatal("rebuilt index does not find new content")
	}
	// Corrupt index file: LoadIndex rejects, EnsureIndex rebuilds.
	if err := os.WriteFile(indexPath, []byte("{no json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadIndex(indexPath); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("LoadIndex err=%v", err)
	}
	if _, rebuilt, err := EnsureIndex(mdPath, indexPath); err != nil || !rebuilt {
		t.Fatalf("corrupt-index EnsureIndex rebuilt=%v err=%v", rebuilt, err)
	}
}

// --- misc ---------------------------------------------------------------

func TestUnsupportedAndSniffing(t *testing.T) {
	if _, err := OpenBytes("cosa.xyz", []byte("hola")); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("err=%v, want ErrUnsupported", err)
	}
	// No extension: EPUB sniffed from zip entries.
	book, err := OpenBytes("sin-extension", epubFixture(t))
	if err != nil || book.Format != "epub" {
		t.Fatalf("sniffed format=%q err=%v", book.Format, err)
	}
	if _, err := OpenBytes("grande.txt", []byte(strings.Repeat("a", 100)),
		WithLimits(Limits{MaxFileBytes: 10})); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err=%v, want ErrTooLarge", err)
	}
}
