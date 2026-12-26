package pdfread

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// PDF sintético con la página y el Info dentro de un ObjStm: el
// motor debe expandirlo y extraer texto, título y palabras.
func TestObjStmExpansion(t *testing.T) {
	content := textContent("Texto dentro de objeto comprimido")
	pageDict := "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>"
	infoDict := "<< /Title (Titulo en ObjStm) /Author (Prueba) >>"
	header := fmt.Sprintf("3 0 7 %d ", len(pageDict)+1)
	objStmBody := []byte(header + pageDict + " " + infoDict)
	objs := []pdfObj{
		{1, []byte("<< /Type /Catalog /Pages 2 0 R >>")},
		{2, []byte("<< /Type /Pages /Kids [3 0 R] /Count 1 >>")},
		{4, streamBody("", content, true)},
		{5, []byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")},
		{6, streamBody(fmt.Sprintf("/Type /ObjStm /N 2 /First %d", len(header)), objStmBody, true)},
	}
	data := buildPDF(objs, 1, 7, "")
	doc := mustOpen(t, data)
	if doc.Info().Title != "Titulo en ObjStm" {
		t.Fatalf("título desde ObjStm: %q", doc.Info().Title)
	}
	text, err := doc.PageText(1)
	if err != nil || !strings.Contains(text, "objeto comprimido") {
		t.Fatalf("texto desde ObjStm: %q, %v", text, err)
	}
	words, err := doc.PageWords(1)
	if err != nil || len(words) == 0 || words[0].Text != "Texto" {
		t.Fatalf("palabras desde ObjStm: %+v, %v", words, err)
	}
	raw, err := ParseRaw(data, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if !raw.Objects[3].Expanded || len(raw.Pages) != 1 {
		t.Fatalf("ParseRaw no expandió el ObjStm: %+v", raw.Pages)
	}
}

// encodePNGPredictor codifica filas con filtros PNG 0–4 rotando,
// como haría un productor real con /Predictor 15.
func encodePNGPredictor(data []byte, columns int) []byte {
	var out []byte
	var prev []byte
	rowIdx := 0
	for pos := 0; pos < len(data); pos += columns {
		row := data[pos : pos+columns]
		filter := byte(rowIdx % 5)
		out = append(out, filter)
		for i := 0; i < columns; i++ {
			var left, up, diag byte
			if i >= 1 {
				left = row[i-1]
			}
			if prev != nil {
				up = prev[i]
				if i >= 1 {
					diag = prev[i-1]
				}
			}
			var pred byte
			switch filter {
			case 1:
				pred = left
			case 2:
				pred = up
			case 3:
				pred = byte((int(left) + int(up)) / 2)
			case 4:
				pred = paeth(left, up, diag)
			}
			out = append(out, row[i]-pred)
		}
		prev = append([]byte(nil), row...)
		rowIdx++
	}
	return out
}

func padTo(data []byte, multiple int) []byte {
	for len(data)%multiple != 0 {
		data = append(data, ' ')
	}
	return data
}

func flateBytes(data []byte) []byte {
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	w.Write(data)
	w.Close()
	return buf.Bytes()
}

func docWithContentStream(t *testing.T, dict string, payload []byte) []byte {
	t.Helper()
	objs := []pdfObj{
		{1, []byte("<< /Type /Catalog /Pages 2 0 R >>")},
		{2, []byte("<< /Type /Pages /Kids [5 0 R] /Count 1 >>")},
		{3, []byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")},
		{4, []byte("<< /Title (Predictor) >>")},
		{5, []byte("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 6 0 R /Resources << /Font << /F1 3 0 R >> >> >>")},
		{6, []byte(fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(payload), payload))},
	}
	return buildPDF(objs, 1, 4, "")
}

func TestPredictorPNG(t *testing.T) {
	content := padTo(textContent("Contenido con predictor PNG de verdad"), 16)
	payload := flateBytes(encodePNGPredictor(content, 16))
	data := docWithContentStream(t,
		"/Filter /FlateDecode /DecodeParms << /Predictor 15 /Columns 16 >>", payload)
	doc := mustOpen(t, data)
	text, err := doc.PageText(1)
	if err != nil || !strings.Contains(text, "predictor PNG") {
		t.Fatalf("PNG predictor: %q, %v", text, err)
	}
}

func TestPredictorTIFF(t *testing.T) {
	content := padTo(textContent("Contenido con predictor TIFF"), 20)
	enc := make([]byte, len(content))
	copy(enc, content)
	for f := 0; f+20 <= len(enc); f += 20 {
		for i := 19; i >= 1; i-- {
			enc[f+i] -= enc[f+i-1]
		}
	}
	payload := flateBytes(enc)
	data := docWithContentStream(t,
		"/Filter /FlateDecode /DecodeParms << /Predictor 2 /Columns 20 /Colors 1 /BitsPerComponent 8 >>", payload)
	doc := mustOpen(t, data)
	text, err := doc.PageText(1)
	if err != nil || !strings.Contains(text, "predictor TIFF") {
		t.Fatalf("TIFF predictor: %q, %v", text, err)
	}
}

func ascii85Encode(data []byte) []byte {
	var out bytes.Buffer
	for i := 0; i < len(data); i += 4 {
		chunk := data[i:min(i+4, len(data))]
		var v uint32
		for k := 0; k < 4; k++ {
			v <<= 8
			if k < len(chunk) {
				v |= uint32(chunk[k])
			}
		}
		if len(chunk) == 4 && v == 0 {
			out.WriteByte('z')
			continue
		}
		var enc [5]byte
		for k := 4; k >= 0; k-- {
			enc[k] = byte(v%85) + '!'
			v /= 85
		}
		out.Write(enc[:len(chunk)+1])
	}
	out.WriteString("~>")
	return out.Bytes()
}

// Cadena de filtros con DecodeParms en arreglo alineado.
func TestFilterChainASCII85FlatePredictor(t *testing.T) {
	content := padTo(textContent("Cadena ASCII85 mas Flate mas PNG"), 16)
	payload := ascii85Encode(flateBytes(encodePNGPredictor(content, 16)))
	data := docWithContentStream(t,
		"/Filter [/ASCII85Decode /FlateDecode] /DecodeParms [null << /Predictor 12 /Columns 16 >>]", payload)
	doc := mustOpen(t, data)
	text, err := doc.PageText(1)
	if err != nil || !strings.Contains(text, "Cadena ASCII85") {
		t.Fatalf("cadena de filtros: %q, %v", text, err)
	}
}

func TestFiltersASCIIHexRunLength(t *testing.T) {
	content := textContent("Hex y RunLength tambien")
	var hex strings.Builder
	for _, b := range content {
		fmt.Fprintf(&hex, "%02X", b)
	}
	hex.WriteString(">")
	data := docWithContentStream(t, "/Filter /ASCIIHexDecode", []byte(hex.String()))
	if text, err := mustOpen(t, data).PageText(1); err != nil || !strings.Contains(text, "RunLength") {
		t.Fatalf("ASCIIHex: %q, %v", text, err)
	}
	// RunLength literal en tramos de hasta 128.
	var rl []byte
	for i := 0; i < len(content); i += 100 {
		chunk := content[i:min(i+100, len(content))]
		rl = append(rl, byte(len(chunk)-1))
		rl = append(rl, chunk...)
	}
	rl = append(rl, 128)
	data = docWithContentStream(t, "/Filter /RunLengthDecode", rl)
	if text, err := mustOpen(t, data).PageText(1); err != nil || !strings.Contains(text, "RunLength") {
		t.Fatalf("RunLength: %q, %v", text, err)
	}
}

func TestStreamBombAndLimits(t *testing.T) {
	bomb := flateBytes(make([]byte, 1<<20))
	data := docWithContentStream(t, "/Filter /FlateDecode", bomb)
	raw, err := ParseRaw(data, Limits{MaxStreamBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Objects[6].Decode(Limits{MaxStreamBytes: 1024}); !errors.Is(err, ErrStreamTooLarge) {
		t.Fatalf("bomba debió dar ErrStreamTooLarge, dio %v", err)
	}
	doc := mustOpen(t, data, WithLimits(Limits{MaxStreamBytes: 1024}))
	if doc.Info().HasText {
		t.Fatal("la bomba no debió producir texto")
	}
	// Límite de objetos.
	normal := makeDoc(t, "Objetos", false, [][]byte{textContent("hola mundo de prueba")})
	if _, err := OpenBytes(normal, WithLimits(Limits{MaxObjects: 3})); !errors.Is(err, ErrTooManyObjects) {
		t.Fatalf("MaxObjects: %v", err)
	}
	// Predictor con fila truncada y parámetros absurdos: error.
	trunc := docWithContentStream(t,
		"/Filter /FlateDecode /DecodeParms << /Predictor 15 /Columns 16 >>",
		flateBytes([]byte{0, 1, 2, 3}))
	raw, err = ParseRaw(trunc, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Objects[6].Decode(Limits{}); err == nil {
		t.Fatal("predictor truncado debió fallar")
	}
	absurd := docWithContentStream(t,
		"/Filter /FlateDecode /DecodeParms << /Predictor 15 /Columns 99999999 >>",
		flateBytes([]byte{0, 1}))
	raw, _ = ParseRaw(absurd, Limits{})
	if _, err := raw.Objects[6].Decode(Limits{}); err == nil {
		t.Fatal("Columns absurdo debió fallar")
	}
	// Filtro no soportado: error declarado, sin pánico.
	unsupported := docWithContentStream(t, "/Filter /JBIG2Decode", []byte{1, 2, 3})
	raw, _ = ParseRaw(unsupported, Limits{})
	if _, err := raw.Objects[6].Decode(Limits{}); err == nil || !strings.Contains(err.Error(), "no soportado") {
		t.Fatalf("filtro no soportado: %v", err)
	}
}

func TestEncryptMentionInContentIsNotEncrypted(t *testing.T) {
	data := makeDoc(t, "Menciones", false, [][]byte{
		textContent("El diccionario /Encrypt se explica aqui con calma"),
	})
	info, err := InspectBytes(data)
	if err != nil || info.Encrypted || !info.HasText {
		t.Fatalf("mención de /Encrypt marcó cifrado: %+v, %v", info, err)
	}
}
