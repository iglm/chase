package pdfread

import (
	"strings"
	"testing"
)

// WeasyPrint-style subset font: text is 2-byte CIDs, meaningless as
// Latin-1 ("& R Q J..." for "Congre..."), and only the /ToUnicode
// CMap knows the real letters. Regression for the corrupted
// citations Lucas saw searching his humic-acids book.
func TestToUnicodeSubsetFont(t *testing.T) {
	cmap := []byte(`/CIDInit /ProcSet findresource begin
12 dict begin begincmap
1 begincodespacerange <0000> <ffff> endcodespacerange
8 beginbfchar
<0026> <0043> <0052> <006f> <0051> <006e> <004a> <0067>
<0055> <0072> <0048> <0065> <0059> <0076> <0056> <0073>
endbfchar
1 beginbfrange <0010> <0012> <0061> endbfrange
endcmap end end`)
	content := []byte("BT 1 0 0 -1 72 720 Tm /KTGASA 12 Tf " +
		"[<0026>0<0052>0<0051>0<004a>0<0055>0<0048>0<0059>0<0048>0<0056>] TJ " +
		"1 0 0 -1 72 740 Tm [<0010>0<0011>0<0012>] TJ ET")
	objs := []pdfObj{
		{1, []byte("<< /Type /Catalog /Pages 2 0 R >>")},
		{2, []byte("<< /Type /Pages /Kids [5 0 R] /Count 1 >>")},
		{3, []byte("<< /Type /Font /Subtype /Type0 /BaseFont /KTGASA+DejaVu-Serif /Encoding /Identity-H /ToUnicode 4 0 R >>")},
		{4, streamBody("", cmap, true)},
		{5, []byte("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 6 0 R /Resources << /Font << /KTGASA 3 0 R >> >> >>")},
		{6, streamBody("", content, true)},
		{7, []byte("<< /Title (Prueba) >>")},
	}
	doc := mustOpen(t, buildPDF(objs, 1, 7, ""))
	text, err := doc.ExtractText(1, 1)
	if err != nil {
		t.Fatalf("ExtractText: %v", err)
	}
	if !strings.Contains(text, "Congreves") {
		t.Fatalf("texto=%q, esperaba Congreves decodificado por ToUnicode", text)
	}
	if !strings.Contains(text, "abc") {
		t.Fatalf("texto=%q, esperaba abc por bfrange", text)
	}
	if strings.Contains(text, "& R Q") {
		t.Fatalf("texto corrupto filtrado: %q", text)
	}
}

func TestGarbledLineFilter(t *testing.T) {
	garbage := "& R Q J U H Y H V . $ 2 W F K H U H 2 ) H U O D Q G"
	if !isGarbledLine(garbage) {
		t.Fatalf("no detectó basura: %q", garbage)
	}
	prose := "la fertilización del café con humato de potasio mejora el suelo"
	if isGarbledLine(prose) {
		t.Fatalf("marcó prosa como basura: %q", prose)
	}
	if got := normalizeText(garbage + "\n" + prose); got != prose {
		t.Fatalf("normalize=%q", got)
	}
}

func TestCIDWithoutMapDropped(t *testing.T) {
	raw := []byte{0, 0x26, 0, 0x52, 0, 0x51, 0, 0x4a}
	if !looksLikeCID(raw) {
		t.Fatal("CID no detectado")
	}
	utf16 := []byte{0xFE, 0xFF, 0, 'H', 0, 'o', 0, 'l', 0, 'a'}
	if looksLikeCID(utf16) {
		t.Fatal("UTF-16BE con BOM marcado como CID")
	}
}
