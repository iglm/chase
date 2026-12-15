package convert

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustConvert(t *testing.T, name, data string, target Format, opts Options) Result {
	t.Helper()
	res, err := Convert(name, []byte(data), target, opts)
	if err != nil {
		t.Fatalf("Convert(%s -> %s): %v", name, target, err)
	}
	return res
}

func lossKinds(res Result) map[string]int {
	out := map[string]int{}
	for _, l := range res.Report.Losses {
		out[l.Kind] += l.Count
	}
	return out
}

func TestCSVSemicolonToJSONAndActaHashes(t *testing.T) {
	src := "nombre;cantidad;nota\ncafé;10;\"con; punto\"\nplátano;3;simple\n"
	res := mustConvert(t, "datos.csv", src, FormatJSON, Options{})
	var rows []map[string]string
	if err := json.Unmarshal(res.Data, &rows); err != nil {
		t.Fatalf("salida JSON ilegible: %v\n%s", err, res.Data)
	}
	if len(rows) != 2 || rows[0]["nombre"] != "café" || rows[0]["nota"] != "con; punto" || rows[1]["cantidad"] != "3" {
		t.Fatalf("filas inesperadas: %+v", rows)
	}
	// Key order follows the header, not the alphabet.
	if !strings.Contains(string(res.Data), `"nombre": "café", "cantidad": "10"`) {
		t.Fatalf("orden de claves no conservado:\n%s", res.Data)
	}
	sum := sha256.Sum256([]byte(src))
	if res.Report.SourceSHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("SHA-256 origen mal: %s", res.Report.SourceSHA256)
	}
	osum := sha256.Sum256(res.Data)
	if res.Report.OutputSHA256 != hex.EncodeToString(osum[:]) || res.Report.Rows != 2 || res.Report.Columns != 3 {
		t.Fatalf("acta incompleta: %+v", res.Report)
	}
	acta := res.Report.Acta()
	for _, want := range []string{"Acta de conversión y pérdidas", res.Report.SourceSHA256, res.Report.OutputSHA256} {
		if !strings.Contains(acta, want) {
			t.Fatalf("acta sin %q:\n%s", want, acta)
		}
	}
	if _, err := res.Report.JSON(); err != nil {
		t.Fatalf("acta JSON: %v", err)
	}
}

func TestFormulaInjectionNeutralised(t *testing.T) {
	src := "a,b,c,d,e,f,g\n=cmd|' /C calc'!A0,+2+2,-2+2,@SUM(A1:A9),-5,\"  =HYPERLINK(x)\",+57 3001234\n"
	res := mustConvert(t, "x.csv", src, FormatCSV, Options{})
	out := string(res.Data)
	for _, want := range []string{"'=cmd", "'+2+2", "'-2+2", "'@SUM", ",-5,", "'=HYPERLINK", "'+57 3001234"} {
		if !strings.Contains(out, want) {
			t.Fatalf("salida sin %q:\n%s", want, out)
		}
	}
	if lossKinds(res)[LossFormula] != 6 {
		t.Fatalf("acta debe contar 6 fórmulas neutralizadas: %+v", res.Report.Losses)
	}
	// Unit-level: plain numbers and text pass, formulas do not.
	for cell, changed := range map[string]bool{
		"-5": false, "+3,5": false, "-12%": false, "café": false, "": false,
		"=1+1": true, "\t=1+1": true, "@SUM(A1)": true, "-2+2": true, "＝1+1": true,
	} {
		if _, got := NeutralizeFormulaCell(cell); got != changed {
			t.Errorf("NeutralizeFormulaCell(%q) changed=%v, want %v", cell, got, changed)
		}
	}
	// TSV output defuses too.
	res = mustConvert(t, "x.csv", "a\n=1+1\n", FormatTSV, Options{})
	if !strings.Contains(string(res.Data), "'=1+1") {
		t.Fatalf("TSV sin neutralizar: %q", res.Data)
	}
}

func TestTabularRoundTripsAndEscaping(t *testing.T) {
	src := "nombre,nota\n\"a|b\",\"línea1\nlínea2 <script>alert(1)</script>\"\n"
	md := mustConvert(t, "x.csv", src, FormatMD, Options{})
	if !strings.Contains(string(md.Data), `a\|b`) || !strings.Contains(string(md.Data), "línea1<br>línea2") ||
		!strings.Contains(string(md.Data), `\<script>`) {
		t.Fatalf("Markdown mal escapado:\n%s", md.Data)
	}
	if lossKinds(md)[LossNewlines] != 1 {
		t.Fatalf("acta sin pérdida de saltos: %+v", md.Report.Losses)
	}
	// Markdown back to CSV restores pipe and newline.
	back := mustConvert(t, "x.md", string(md.Data), FormatCSV, Options{})
	if !strings.Contains(string(back.Data), "a|b") || !strings.Contains(string(back.Data), "línea1\r\nlínea2") {
		t.Fatalf("vuelta MD->CSV perdió datos:\n%s", back.Data)
	}
	htmlRes := mustConvert(t, "x.csv", src, FormatHTML, Options{})
	out := string(htmlRes.Data)
	if strings.Contains(out, "<script>alert") || !strings.Contains(out, "&lt;script&gt;") ||
		!strings.Contains(out, "<th>nombre</th>") || !strings.Contains(out, "<!DOCTYPE html>") {
		t.Fatalf("HTML inseguro o incompleto:\n%s", out)
	}
	tsv := mustConvert(t, "x.csv", "a,b\n1,2\n", FormatTSV, Options{})
	if string(tsv.Data) != "a\tb\n1\t2\n" {
		t.Fatalf("TSV inesperado: %q", tsv.Data)
	}
	csvRes := mustConvert(t, "x.tsv", "a\tb\n1\t2\n", FormatCSV, Options{})
	if !strings.Contains(string(csvRes.Data), "a,b\r\n1,2\r\n") {
		t.Fatalf("CSV inesperado: %q", csvRes.Data)
	}
}

func TestJSONInputOrderedNestedNullDuplicate(t *testing.T) {
	src := `[{"b":1,"a":"x","extra":{"k":true},"n":null},{"a":"y","b":2,"b":3}]`
	res := mustConvert(t, "x.json", src, FormatCSV, Options{})
	lines := strings.Split(strings.TrimSpace(string(res.Data)), "\r\n")
	if lines[0] != "b,a,extra,n" {
		t.Fatalf("encabezado sin orden de primera aparición: %q", lines[0])
	}
	if !strings.Contains(lines[1], `"{""k"":true}"`) {
		t.Fatalf("anidado no quedó como JSON compacto: %q", lines[1])
	}
	if !strings.HasSuffix(lines[2], ",3,,") && !strings.Contains(lines[2], "y") {
		t.Fatalf("fila 2 inesperada: %q", lines[2])
	}
	kinds := lossKinds(res)
	if kinds[LossNestedValue] != 1 || kinds[LossNullValue] != 1 || kinds[LossDuplicateKey] != 1 {
		t.Fatalf("acta incompleta: %+v", res.Report.Losses)
	}
	// Array of arrays and NoHeader conventions.
	res = mustConvert(t, "x.json", `[[1,2],[3,4]]`, FormatJSON, Options{})
	if !strings.Contains(string(res.Data), `"col1": "1"`) {
		t.Fatalf("arreglo de arreglos sin colN:\n%s", res.Data)
	}
	res = mustConvert(t, "x.csv", "1,2\n3,4\n", FormatJSON, Options{NoHeader: true})
	if strings.Count(string(res.Data), `"col1"`) != 2 {
		t.Fatalf("NoHeader debe conservar ambas filas:\n%s", res.Data)
	}
	// Trailing garbage and excessive nesting are rejected.
	if _, err := Convert("x.json", []byte(`[] []`), FormatCSV, Options{}); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("JSON con cola: err=%v", err)
	}
	deep := strings.Repeat("[", 100) + strings.Repeat("]", 100)
	if _, err := Convert("x.json", []byte(deep), FormatCSV, Options{}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("JSON profundo: err=%v", err)
	}
}

func TestInferJSONTypesOnlyCanonical(t *testing.T) {
	src := "a,b,c,d,e,f\n123,00123,1.50,true,null,1.5\n"
	res := mustConvert(t, "x.csv", src, FormatJSON, Options{InferJSONTypes: true})
	out := string(res.Data)
	for _, want := range []string{`"a": 123`, `"b": "00123"`, `"c": "1.50"`, `"d": true`, `"e": null`, `"f": 1.5`} {
		if !strings.Contains(out, want) {
			t.Fatalf("sin %q en:\n%s", want, out)
		}
	}
	if lossKinds(res)[LossTypes] == 0 {
		t.Fatalf("acta sin tipos inferidos: %+v", res.Report.Losses)
	}
}

func TestMarkdownAndHTMLTableInput(t *testing.T) {
	md := "# Título\n\n| nombre | nota |\n| :--- | ---: |\n| café | a\\|b |\n| té | x<br>y |\n\n| otra | tabla |\n| --- | --- |\n| 1 | 2 |\n"
	res := mustConvert(t, "x.md", md, FormatJSON, Options{})
	if !strings.Contains(string(res.Data), `"nota": "a|b"`) || !strings.Contains(string(res.Data), `"x\ny"`) {
		t.Fatalf("MD mal leído:\n%s", res.Data)
	}
	kinds := lossKinds(res)
	if kinds[LossAlignment] != 1 || kinds[LossIgnoredTables] != 1 {
		t.Fatalf("acta MD incompleta: %+v", res.Report.Losses)
	}
	if _, err := Convert("x.md", []byte("# sin tabla\n"), FormatCSV, Options{}); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("MD sin tabla: err=%v", err)
	}

	htmlSrc := `<html><head><script>alert(1)</script></head><body>
<table><tr><th>nombre</th><th colspan="2">datos</th></tr>
<tr><td>caf&eacute;</td><td><a href="https://example.com">10</a></td><td><img alt="foto"></td></tr>
<tr><td rowspan="2">té</td><td>3</td><td>4</td></tr>
<tr><td>5</td><td>6</td></tr></table>
<table><tr><td>otra</td></tr></table></body></html>`
	res = mustConvert(t, "x.html", htmlSrc, FormatCSV, Options{})
	out := string(res.Data)
	for _, want := range []string{"nombre,datos,", "café,10,foto", "té,3,4", ",5,6"} {
		if !strings.Contains(out, want) {
			t.Fatalf("HTML->CSV sin %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "alert") {
		t.Fatalf("script filtrado a la salida:\n%s", out)
	}
	kinds = lossKinds(res)
	for _, kind := range []string{LossScriptStyle, LossLinks, LossImages, LossMergedCells, LossIgnoredTables} {
		if kinds[kind] == 0 {
			t.Fatalf("acta HTML sin %s: %+v", kind, res.Report.Losses)
		}
	}
}

func TestRaggedDuplicateAndEmptyHeaders(t *testing.T) {
	res := mustConvert(t, "x.csv", "a,a,\n1,2\n3,4,5,6\n", FormatJSON, Options{})
	out := string(res.Data)
	for _, want := range []string{`"a": "1"`, `"a_2": "2"`, `"col3": ""`, `"col4": "6"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("sin %q en:\n%s", want, out)
		}
	}
	kinds := lossKinds(res)
	if kinds[LossRenamedColumns] == 0 || kinds[LossRaggedRows] == 0 {
		t.Fatalf("acta incompleta: %+v", res.Report.Losses)
	}
}

func TestLimitsAndUnsupported(t *testing.T) {
	if _, err := Convert("x.csv", []byte("a\n1\n2\n"), FormatJSON,
		Options{Limits: Limits{MaxRows: 1}}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("límite de filas: err=%v", err)
	}
	if _, err := Convert("x.csv", []byte("a,b,c\n1,2,3\n"), FormatJSON,
		Options{Limits: Limits{MaxColumns: 2}}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("límite de columnas: err=%v", err)
	}
	if _, err := Convert("x.docx", []byte("no zip"), FormatCSV, Options{}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("docx->csv debe ser no soportado: err=%v", err)
	}
	if _, err := Convert("x.xyz", []byte("a"), FormatCSV, Options{}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("extensión desconocida: err=%v", err)
	}
	if _, err := Convert("x.csv", nil, FormatJSON, Options{}); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("vacío: err=%v", err)
	}
	if got := SuggestedName("datos café.csv", FormatJSON); got != "datos café.json" {
		t.Fatalf("SuggestedName=%q", got)
	}
	if !Supported(FormatEPUB, FormatMD) || Supported(FormatEPUB, FormatCSV) {
		t.Fatal("Supported mal")
	}
}

// --- ZIP fixtures (DOCX / ODT / EPUB) ---

func zipFixture(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	// Deterministic order is irrelevant; map order is fine here.
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

const docxDocumentXML = `<?xml version="1.0" encoding="UTF-8"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
<w:p><w:r><w:t>Acta de la finca</w:t></w:r></w:p>
<w:p><w:r><w:t>Se cosecharon 10 arrobas de café.</w:t></w:r></w:p>
<w:tbl>
<w:tr><w:tc><w:p><w:r><w:t>producto</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>cantidad</w:t></w:r></w:p></w:tc></w:tr>
<w:tr><w:tc><w:p><w:r><w:t>café</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>10</w:t></w:r></w:p></w:tc></w:tr>
</w:tbl>
</w:body></w:document>`

func TestDOCXToMarkdownAndTXT(t *testing.T) {
	data := zipFixture(t, map[string]string{
		"word/document.xml":   docxDocumentXML,
		"word/media/foto.png": "PNG",
		"word/header1.xml":    "<w:hdr/>",
		"word/vbaProject.bin": "MACRO",
	})
	res, err := Convert("acta.docx", data, FormatMD, Options{})
	if err != nil {
		t.Fatal(err)
	}
	out := string(res.Data)
	for _, want := range []string{"Acta de la finca", "10 arrobas", "| producto | cantidad |", "| --- | --- |", "| café | 10 |"} {
		if !strings.Contains(out, want) {
			t.Fatalf("DOCX->MD sin %q:\n%s", want, out)
		}
	}
	kinds := lossKinds(res)
	for _, kind := range []string{LossLayout, LossStructure, LossImages, LossMacros, LossHeadersFooters, LossTablesAssumedHdr} {
		if kinds[kind] == 0 {
			t.Fatalf("acta DOCX sin %s: %+v", kind, res.Report.Losses)
		}
	}
	if res.Report.Sheets != 1 {
		t.Fatalf("Sheets=%d", res.Report.Sheets)
	}
	txt, err := Convert("acta.docx", data, FormatTXT, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(txt.Data), "producto\tcantidad") {
		t.Fatalf("DOCX->TXT sin tabla tabulada:\n%s", txt.Data)
	}
}

func TestODTToMarkdown(t *testing.T) {
	content := `<?xml version="1.0"?>
<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0"
 xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0"
 xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0"><office:body><office:text>
<text:h>Notas del lote</text:h>
<text:p>Broca al 0,57 %.</text:p>
<table:table table:name="Datos">
<table:table-row><table:table-cell><text:p>plaga</text:p></table:table-cell><table:table-cell><text:p>nivel</text:p></table:table-cell></table:table-row>
<table:table-row><table:table-cell><text:p>broca</text:p></table:table-cell><table:table-cell><text:p>0,57</text:p></table:table-cell></table:table-row>
</table:table>
</office:text></office:body></office:document-content>`
	data := zipFixture(t, map[string]string{"content.xml": content, "Pictures/foto.png": "PNG"})
	res, err := Convert("notas.odt", data, FormatMD, Options{})
	if err != nil {
		t.Fatal(err)
	}
	out := string(res.Data)
	for _, want := range []string{"Notas del lote", "Broca", "| plaga | nivel |", "| broca | 0,57 |"} {
		if !strings.Contains(out, want) {
			t.Fatalf("ODT->MD sin %q:\n%s", want, out)
		}
	}
	if lossKinds(res)[LossImages] != 1 {
		t.Fatalf("acta ODT sin imagen: %+v", res.Report.Losses)
	}
}

func epubFixture(t *testing.T) []byte {
	t.Helper()
	return zipFixture(t, map[string]string{
		"mimetype":               "application/epub+zip",
		"META-INF/container.xml": `<?xml version="1.0"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"OEBPS/content.opf": `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
<dc:title>Café de altura</dc:title><dc:creator>Lucas Mateo Tabares Franco</dc:creator><dc:language>es</dc:language></metadata>
<manifest>
<item id="c2" href="cap2.xhtml" media-type="application/xhtml+xml"/>
<item id="c1" href="cap1.xhtml" media-type="application/xhtml+xml"/>
<item id="css" href="estilo.css" media-type="text/css"/>
<item id="img" href="foto.jpg" media-type="image/jpeg"/>
</manifest>
<spine><itemref idref="c1"/><itemref idref="c2"/></spine></package>`,
		"OEBPS/cap1.xhtml": `<?xml version="1.0" encoding="utf-8"?>
<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.1//EN" "http://www.w3.org/TR/xhtml11/DTD/xhtml11.dtd">
<html xmlns="http://www.w3.org/1999/xhtml"><head><title>Uno</title><style>p{}</style></head><body>
<h1>Capítulo uno</h1><p>El <strong>café</strong> y la <em>broca</em>.</p>
<ul><li>primero</li><li>segundo</li></ul>
<p><a href="https://example.com/cafe">referencia</a> y <a href="cap2.xhtml">siguiente</a>
<a href="javascript:alert(1)">malo</a></p>
<p><img src="foto.jpg" alt="lote de café"/></p>
</body></html>`,
		"OEBPS/cap2.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body>
<h2>Capítulo dos</h2>
<table><tr><th>mes</th><th>arrobas</th></tr><tr><td>mayo</td><td>10</td></tr></table>
</body></html>`,
		"OEBPS/estilo.css": "p { color: red; }",
		"OEBPS/foto.jpg":   "JPEG",
	})
}

func TestEPUBToMarkdownSpineOrder(t *testing.T) {
	res, err := Convert("libro.epub", epubFixture(t), FormatMD, Options{})
	if err != nil {
		t.Fatal(err)
	}
	out := string(res.Data)
	for _, want := range []string{
		"# Café de altura", "Lucas Mateo Tabares Franco",
		"# Capítulo uno", "**café**", "*broca*", "- primero",
		"[referencia](https://example.com/cafe)", "[Imagen: lote de café]",
		"## Capítulo dos", "| mes | arrobas |", "| mayo | 10 |",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("EPUB->MD sin %q:\n%s", want, out)
		}
	}
	if strings.Index(out, "Capítulo uno") > strings.Index(out, "Capítulo dos") {
		t.Fatalf("orden del spine no respetado:\n%s", out)
	}
	if strings.Contains(out, "javascript:") {
		t.Fatalf("enlace peligroso conservado:\n%s", out)
	}
	if res.Report.Chapters != 2 {
		t.Fatalf("Chapters=%d", res.Report.Chapters)
	}
	kinds := lossKinds(res)
	for _, kind := range []string{LossLayout, LossImages, LossUnsafeLink, LossLinks, LossExternalDTD} {
		if kinds[kind] == 0 {
			t.Fatalf("acta EPUB sin %s: %+v", kind, res.Report.Losses)
		}
	}
	txt, err := Convert("libro.epub", epubFixture(t), FormatTXT, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(txt.Data), "**") || !strings.Contains(string(txt.Data), "mes\tarrobas") {
		t.Fatalf("EPUB->TXT inesperado:\n%s", txt.Data)
	}
}

// --- Hostile archives ---

func TestZipBombTraversalAndXXE(t *testing.T) {
	// Highly compressible large entry: declared size and ratio trip.
	bomb := zipFixture(t, map[string]string{
		"word/document.xml":  docxDocumentXML,
		"word/media/big.bin": strings.Repeat("\x00", 2<<20),
	})
	if _, err := Convert("x.docx", bomb, FormatMD,
		Options{Limits: Limits{MaxUncompressedBytes: 1 << 20}}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("zip bomb por tamaño total: err=%v", err)
	}
	if _, err := Convert("x.docx", bomb, FormatMD,
		Options{Limits: Limits{MaxCompressionRatio: 10}}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("zip bomb por ratio: err=%v", err)
	}
	// Many entries.
	many := map[string]string{"word/document.xml": docxDocumentXML}
	for i := 0; i < 20; i++ {
		many[string(rune('a'+i))+".txt"] = "x"
	}
	if _, err := Convert("x.docx", zipFixture(t, many), FormatMD,
		Options{Limits: Limits{MaxZipEntries: 5}}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("límite de entradas: err=%v", err)
	}
	// Path traversal entry.
	trav := zipFixture(t, map[string]string{
		"word/document.xml": docxDocumentXML,
		"../fuera.txt":      "x",
	})
	if _, err := Convert("x.docx", trav, FormatMD, Options{}); !errors.Is(err, ErrUnsafe) {
		t.Fatalf("traversal: err=%v", err)
	}
	// XXE in the main XML part.
	xxe := zipFixture(t, map[string]string{
		"word/document.xml": `<?xml version="1.0"?><!DOCTYPE w [<!ENTITY xxe SYSTEM "file:///etc/passwd">]><w:document/>`,
	})
	if _, err := Convert("x.docx", xxe, FormatMD, Options{}); !errors.Is(err, ErrUnsafe) {
		t.Fatalf("XXE docx: err=%v", err)
	}
	// Billion laughs in an EPUB chapter.
	laughs := zipFixture(t, map[string]string{
		"META-INF/container.xml": `<?xml version="1.0"?><container><rootfiles><rootfile full-path="c.opf"/></rootfiles></container>`,
		"c.opf":                  `<package><manifest><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c1"/></spine></package>`,
		"c1.xhtml":               `<!DOCTYPE html [<!ENTITY a "xxxxxxxxxx"><!ENTITY b "&a;&a;&a;">]><html><body><p>&b;</p></body></html>`,
	})
	if _, err := Convert("x.epub", laughs, FormatMD, Options{}); !errors.Is(err, ErrUnsafe) {
		t.Fatalf("entity expansion epub: err=%v", err)
	}
	// EPUB href escaping the archive.
	escape := zipFixture(t, map[string]string{
		"META-INF/container.xml": `<?xml version="1.0"?><container><rootfiles><rootfile full-path="c.opf"/></rootfiles></container>`,
		"c.opf":                  `<package><manifest><item id="c1" href="../fuera.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c1"/></spine></package>`,
	})
	if _, err := Convert("x.epub", escape, FormatMD, Options{}); !errors.Is(err, ErrUnsafe) {
		t.Fatalf("href que escapa: err=%v", err)
	}
	// Corrupt zip / wrong content.
	if _, err := Convert("x.docx", []byte("esto no es zip"), FormatMD, Options{}); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("no-zip: err=%v", err)
	}
}

func TestConvertFileAndLatin1(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "datos.csv")
	// Latin-1 "café" (é = 0xE9), as old Windows Excel wrote it.
	if err := os.WriteFile(path, []byte("nombre\ncaf\xe9\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := ConvertFile(path, FormatJSON, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(res.Data), "café") {
		t.Fatalf("Latin-1 mal recodificado:\n%s", res.Data)
	}
	if lossKinds(res)[LossEncoding] != 1 {
		t.Fatalf("acta sin recodificación: %+v", res.Report.Losses)
	}
}

func TestDOCXTruncationIsReportedNotSilent(t *testing.T) {
	data := zipFixture(t, map[string]string{"word/document.xml": docxDocumentXML})
	res, err := Convert("acta.docx", data, FormatMD, Options{Limits: Limits{MaxRows: 1}})
	if !errors.Is(err, ErrTruncated) {
		t.Fatalf("err=%v, want ErrTruncated", err)
	}
	if len(res.Data) == 0 || lossKinds(res)[LossTruncated] != 1 {
		t.Fatalf("salida parcial/acta inesperadas: %q %+v", res.Data, res.Report.Losses)
	}
}

func TestEPUBListItemParagraph(t *testing.T) {
	files := map[string]string{
		"META-INF/container.xml": `<?xml version="1.0"?><container><rootfiles><rootfile full-path="c.opf"/></rootfiles></container>`,
		"c.opf":                  `<package><manifest><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c1"/></spine></package>`,
		"c1.xhtml":               `<html><body><ol><li><p>uno</p></li><li><p>dos</p></li></ol></body></html>`,
	}
	res, err := Convert("x.epub", zipFixture(t, files), FormatMD, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(res.Data), "1. uno") || !strings.Contains(string(res.Data), "2. dos") {
		t.Fatalf("lista EPUB mal renderizada:\n%s", res.Data)
	}
}
