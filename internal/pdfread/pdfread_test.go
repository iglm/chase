package pdfread

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

// --- programmatic PDF builder (valid xref, no fixture files) -----------

type pdfObj struct {
	num  int
	body []byte
}

func buildPDF(objs []pdfObj, root, info int, trailerExtra string) []byte {
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := map[int]int{}
	maxNum := 0
	for _, o := range objs {
		offsets[o.num] = b.Len()
		if o.num > maxNum {
			maxNum = o.num
		}
		fmt.Fprintf(&b, "%d 0 obj\n", o.num)
		b.Write(o.body)
		b.WriteString("\nendobj\n")
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", maxNum+1)
	for n := 1; n <= maxNum; n++ {
		fmt.Fprintf(&b, "%010d 00000 n \n", offsets[n])
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root %d 0 R /Info %d 0 R %s >>\nstartxref\n%d\n%%%%EOF\n",
		maxNum+1, root, info, trailerExtra, xref)
	return b.Bytes()
}

func streamBody(dict string, data []byte, compress bool) []byte {
	payload := data
	filter := ""
	if compress {
		var buf bytes.Buffer
		w := zlib.NewWriter(&buf)
		w.Write(data)
		w.Close()
		payload = buf.Bytes()
		filter = " /Filter /FlateDecode"
	}
	return []byte(fmt.Sprintf("<< %s /Length %d%s >>\nstream\n%s\nendstream", dict, len(payload), filter, payload))
}

// latin1Literal renders s as a PDF literal string body in WinAnsi:
// accents become octal escapes, parens/backslash are escaped.
func latin1Literal(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '(' || r == ')' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r > 127 && r <= 255:
			fmt.Fprintf(&b, "\\%03o", r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func textContent(lines ...string) []byte {
	var b strings.Builder
	b.WriteString("BT /F1 12 Tf 72 720 Td")
	for i, line := range lines {
		if i > 0 {
			b.WriteString(" T*")
		}
		fmt.Fprintf(&b, " (%s) Tj", latin1Literal(line))
	}
	b.WriteString(" ET")
	return []byte(b.String())
}

// makeDoc builds a normal multi-page PDF: 1 catalog, 2 pages, 3 font,
// 4 info, then page/content object pairs.
func makeDoc(t *testing.T, title string, compress bool, pageContents [][]byte) []byte {
	t.Helper()
	kids := make([]string, len(pageContents))
	for i := range pageContents {
		kids[i] = fmt.Sprintf("%d 0 R", 5+2*i)
	}
	objs := []pdfObj{
		{1, []byte("<< /Type /Catalog /Pages 2 0 R >>")},
		{2, []byte(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pageContents)))},
		{3, []byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")},
		{4, []byte(fmt.Sprintf("<< /Title (%s) /Author (Prueba) >>", latin1Literal(title)))},
	}
	for i, content := range pageContents {
		pageNum, contentNum := 5+2*i, 6+2*i
		objs = append(objs,
			pdfObj{pageNum, []byte(fmt.Sprintf(
				"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents %d 0 R /Resources << /Font << /F1 3 0 R >> >> >>", contentNum))},
			pdfObj{contentNum, streamBody("", content, compress)},
		)
	}
	return buildPDF(objs, 1, 4, "")
}

func mustOpen(t *testing.T, data []byte, opts ...Option) *Document {
	t.Helper()
	doc, err := OpenBytes(data, opts...)
	if err != nil {
		t.Fatalf("OpenBytes: %v", err)
	}
	return doc
}

// --- tests ---------------------------------------------------------------

func TestInspectAndExtractUncompressed(t *testing.T) {
	data := makeDoc(t, "Guía de café", false, [][]byte{
		textContent("Hola (finca) \\ café", "Primera página sobre fertilización del café"),
		textContent("Segunda página sobre plátano"),
	})
	info, err := InspectBytes(data)
	if err != nil {
		t.Fatalf("InspectBytes: %v", err)
	}
	if info.Title != "Guía de café" || info.Pages != 2 || info.SizeBytes != int64(len(data)) {
		t.Fatalf("info inesperada: %+v", info)
	}
	if !info.HasText || info.LooksScanned {
		t.Fatalf("debió detectar texto: %+v", info)
	}
	if !strings.Contains(info.Preview, "Primera página") {
		t.Fatalf("preview sin tema: %q", info.Preview)
	}
	ficha := info.Ficha()
	for _, want := range []string{"Guía de café", "2 páginas", "Tema (primeras líneas)"} {
		if !strings.Contains(ficha, want) {
			t.Fatalf("ficha %q no contiene %q", ficha, want)
		}
	}

	doc := mustOpen(t, data)
	p1, err := doc.PageText(1)
	if err != nil || !strings.Contains(p1, "Hola (finca) \\ café") {
		t.Fatalf("página 1: %q, %v", p1, err)
	}
	all, err := doc.ExtractText(1, 0)
	if err != nil || !strings.Contains(all, "Segunda página") {
		t.Fatalf("todo: %q, %v", all, err)
	}
	if _, err := doc.ExtractText(3, 3); !errors.Is(err, ErrPageRange) {
		t.Fatalf("rango fuera debió dar ErrPageRange, dio %v", err)
	}
	// Inspect from a real path too.
	path := filepath.Join(t.TempDir(), "guia.pdf")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if info2, err := Inspect(path); err != nil || info2.Pages != 2 {
		t.Fatalf("Inspect(path): %+v, %v", info2, err)
	}
}

func TestFlateTJHexAndQuoteOperators(t *testing.T) {
	content := []byte(`BT /F1 12 Tf 72 720 Td [(Hola) -300 (mundo) 40 ( caf\351)] TJ T* <506C6174616E6F> Tj T* (l\355nea dos) ' 1 2 (con comillas) " ET`)
	data := makeDoc(t, "Comprimido", true, [][]byte{content})
	doc := mustOpen(t, data)
	text, err := doc.PageText(1)
	if err != nil {
		t.Fatal(err)
	}
	want := "Hola mundo café\nPlatano\nlínea dos\ncon comillas"
	if text != want {
		t.Fatalf("texto:\n%q\nquería:\n%q", text, want)
	}
}

func TestTitleUTF16Hex(t *testing.T) {
	title := "Guía café"
	u := utf16.Encode([]rune(title))
	var hex strings.Builder
	hex.WriteString("FEFF")
	for _, c := range u {
		fmt.Fprintf(&hex, "%04X", c)
	}
	objs := []pdfObj{
		{1, []byte("<< /Type /Catalog /Pages 2 0 R >>")},
		{2, []byte("<< /Type /Pages /Kids [5 0 R] /Count 1 >>")},
		{3, []byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")},
		{4, []byte(fmt.Sprintf("<< /Title <%s> >>", hex.String()))},
		{5, []byte("<< /Type /Page /Parent 2 0 R /Contents 6 0 R >>")},
		{6, streamBody("", textContent("Contenido de prueba suficiente"), false)},
	}
	info, err := InspectBytes(buildPDF(objs, 1, 4, ""))
	if err != nil || info.Title != title {
		t.Fatalf("título UTF-16: %q, %v", info.Title, err)
	}
}

func TestScannedDeclaresNoOCR(t *testing.T) {
	objs := []pdfObj{
		{1, []byte("<< /Type /Catalog /Pages 2 0 R >>")},
		{2, []byte("<< /Type /Pages /Kids [5 0 R] /Count 1 >>")},
		{3, []byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")},
		{4, []byte("<< /Title (Escaneado) >>")},
		{5, []byte("<< /Type /Page /Parent 2 0 R /Contents 6 0 R /Resources << /XObject << /Im1 7 0 R >> >> >>")},
		{6, streamBody("", []byte("q 612 0 0 792 0 0 cm /Im1 Do Q"), false)},
		{7, streamBody("/Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8", []byte{0}, false)},
	}
	data := buildPDF(objs, 1, 4, "")
	info, err := InspectBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	if info.HasText || !info.LooksScanned || info.Pages != 1 {
		t.Fatalf("debió parecer escaneado: %+v", info)
	}
	ficha := info.Ficha()
	if !strings.Contains(ficha, "escaneado") || !strings.Contains(ficha, "no hace OCR") {
		t.Fatalf("ficha no declara el escaneo: %q", ficha)
	}
	doc := mustOpen(t, data)
	if _, err := doc.ExtractText(1, 0); !errors.Is(err, ErrScanned) {
		t.Fatalf("ExtractText debió dar ErrScanned, dio %v", err)
	}
	if len(doc.Chunks(0)) != 0 || doc.Search("café", 5) != nil {
		t.Fatal("un escaneado no debe producir trozos ni aciertos")
	}
}

func TestChunksAndBM25Search(t *testing.T) {
	data := makeDoc(t, "Temas", true, [][]byte{
		textContent("Fertilización del café con nitrógeno y potasio para el café"),
		textContent("Plátano y sigatoka negra en la plantación de plátano"),
		textContent("Roya del café y fungicida para la roya"),
	})
	doc := mustOpen(t, data)
	chunks := doc.Chunks(0)
	if len(chunks) != 3 {
		t.Fatalf("trozos: %+v", chunks)
	}
	for i, c := range chunks {
		if c.Page != i+1 || c.Index != i {
			t.Fatalf("trozo %d mal atribuido: %+v", i, c)
		}
	}
	// Accent-free query still matches; only relevant pages return.
	hits := doc.Search("fertilizacion cafe", 5)
	if len(hits) == 0 || hits[0].Chunk.Page != 1 {
		t.Fatalf("mejor acierto debió ser página 1: %+v", hits)
	}
	for _, h := range hits {
		if h.Chunk.Page == 2 || h.Score <= 0 {
			t.Fatalf("acierto irrelevante incluido: %+v", h)
		}
	}
	if got := doc.Search("tractor espacial submarino", 5); got != nil {
		t.Fatalf("consulta sin match debió dar nil: %+v", got)
	}
	if got := SearchChunks(chunks, "sigatoka", 1); len(got) != 1 || got[0].Chunk.Page != 2 {
		t.Fatalf("SearchChunks sigatoka: %+v", got)
	}
}

func TestChunkSizeLimit(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("palabra del cafetal ", 60))
	data := makeDoc(t, "Largo", false, [][]byte{textContent(long)})
	doc := mustOpen(t, data)
	chunks := doc.Chunks(100)
	if len(chunks) < 5 {
		t.Fatalf("debió trocear en varias partes: %d", len(chunks))
	}
	for _, c := range chunks {
		if len([]rune(c.Text)) > 100 || c.Page != 1 {
			t.Fatalf("trozo fuera de límite: %d runas, página %d", len([]rune(c.Text)), c.Page)
		}
	}
}

func TestKidsOrderBeatsObjectOrder(t *testing.T) {
	objs := []pdfObj{
		{1, []byte("<< /Type /Catalog /Pages 2 0 R >>")},
		{2, []byte("<< /Type /Pages /Kids [6 0 R 4 0 R] /Count 2 >>")},
		{3, []byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")},
		{4, []byte("<< /Type /Page /Parent 2 0 R /Contents 5 0 R >>")},
		{5, streamBody("", textContent("Segunda en el árbol"), false)},
		{6, []byte("<< /Type /Page /Parent 2 0 R /Contents 7 0 R >>")},
		{7, streamBody("", textContent("Primera en el árbol"), false)},
		{8, []byte("<< /Title (Orden) >>")},
	}
	doc := mustOpen(t, buildPDF(objs, 1, 8, ""))
	p1, _ := doc.PageText(1)
	p2, _ := doc.PageText(2)
	if !strings.Contains(p1, "Primera") || !strings.Contains(p2, "Segunda") {
		t.Fatalf("orden Kids ignorado: %q / %q", p1, p2)
	}
}

func TestLimitsAndErrors(t *testing.T) {
	data := makeDoc(t, "Límites", false, [][]byte{
		textContent("Página uno con texto bastante largo para truncar"),
		textContent("Página dos también con texto"),
	})
	if _, err := InspectBytes([]byte("esto no es un pdf")); !errors.Is(err, ErrNotPDF) {
		t.Fatalf("no-PDF: %v", err)
	}
	info, err := InspectBytes(data, WithLimits(Limits{MaxFileBytes: 10}))
	if !errors.Is(err, ErrTooLarge) || info.SizeBytes != int64(len(data)) {
		t.Fatalf("tamaño: %+v, %v", info, err)
	}
	info, err = InspectBytes(data, WithLimits(Limits{MaxPages: 1}))
	if !errors.Is(err, ErrTooManyPages) || info.Pages != 2 {
		t.Fatalf("páginas: %+v, %v", info, err)
	}
	if _, err := OpenBytes(data, WithLimits(Limits{MaxPages: 1})); !errors.Is(err, ErrTooManyPages) {
		t.Fatalf("Open con exceso de páginas: %v", err)
	}
	doc := mustOpen(t, data, WithLimits(Limits{MaxTextBytes: 20}))
	if !doc.Info().Truncated {
		t.Fatalf("debió marcar truncado: %+v", doc.Info())
	}
	text, err := doc.ExtractText(1, 0)
	if !errors.Is(err, ErrTextTooLarge) || text == "" {
		t.Fatalf("texto truncado: %q, %v", text, err)
	}
	if !strings.Contains(doc.Ficha(), "truncado") {
		t.Fatalf("ficha sin aviso de truncado: %q", doc.Ficha())
	}
}

func TestEncryptedDeclared(t *testing.T) {
	objs := []pdfObj{
		{1, []byte("<< /Type /Catalog /Pages 2 0 R >>")},
		{2, []byte("<< /Type /Pages /Kids [5 0 R] /Count 1 >>")},
		{3, []byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")},
		{4, []byte("<< /Title (Cifrado) >>")},
		{5, []byte("<< /Type /Page /Parent 2 0 R /Contents 6 0 R >>")},
		{6, streamBody("", textContent("Secreto"), false)},
		{9, []byte("<< /Filter /Standard /V 2 /R 3 >>")},
	}
	data := buildPDF(objs, 1, 4, "/Encrypt 9 0 R")
	info, err := InspectBytes(data)
	if err != nil || !info.Encrypted || info.LooksScanned {
		t.Fatalf("cifrado mal declarado: %+v, %v", info, err)
	}
	if !strings.Contains(info.Ficha(), "cifrado") {
		t.Fatalf("ficha sin cifrado: %q", info.Ficha())
	}
	doc := mustOpen(t, data)
	if _, err := doc.ExtractText(1, 0); !errors.Is(err, ErrEncrypted) {
		t.Fatalf("ExtractText cifrado: %v", err)
	}
}
