// Package ingest es la carpeta sandbox de adjuntos de Chase: todo archivo
// que entra va a cuarentena con hash, tipo real por magic bytes, límites
// de tamaño y etiqueta de dato no confiable. Así Chase puede leer el PDF
// que el usuario adjunta sin abrir su raíz ni obedecer su contenido.
// Extracción de texto solo stdlib: TXT/MD/CSV, Office OpenXML (docx/xlsx
// vía zip+xml) y PDF básico (streams FlateDecode y operadores Tj/TJ).
// Límites honestos: sin OCR, PDF cifrado no se lee, fuentes con codificación
// exótica pueden extraer texto parcial; en esos casos devuelve error o
// texto parcial declarado, nunca inventa contenido.
package ingest

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Kind es el tipo real detectado por magic bytes.
type Kind string

const (
	KindPDF   Kind = "pdf"
	KindZIP   Kind = "zip" // incluye docx/xlsx (se distinguen por extensión+contenido)
	KindPNG   Kind = "png"
	KindJPEG  Kind = "jpeg"
	KindText  Kind = "texto"
	KindOther Kind = "otro"
)

// DetectKind clasifica por magic bytes, no por extensión.
func DetectKind(data []byte) Kind {
	switch {
	case bytes.HasPrefix(data, []byte("%PDF-")):
		return KindPDF
	case bytes.HasPrefix(data, []byte("PK\x03\x04")):
		return KindZIP
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return KindPNG
	case bytes.HasPrefix(data, []byte("\xff\xd8\xff")):
		return KindJPEG
	case utf8.Valid(data):
		return KindText
	default:
		return KindOther
	}
}

// Record describe un adjunto en cuarentena.
type Record struct {
	Name        string // nombre original declarado (no confiable)
	StoredPath  string // ruta en cuarentena, nombre por hash
	SHA256      string
	Size        int64
	Kind        Kind
	ExtMismatch bool   // la extensión no coincide con el tipo real
	Trust       string // siempre "no-confiable"
}

// Limits acota la ingestión.
type Limits struct {
	MaxBytes int64
}

func (l Limits) max() int64 {
	if l.MaxBytes <= 0 {
		return 50 << 20
	}
	return l.MaxBytes
}

func extKind(name string) Kind {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".pdf":
		return KindPDF
	case ".zip", ".docx", ".xlsx", ".pptx", ".odt":
		return KindZIP
	case ".png":
		return KindPNG
	case ".jpg", ".jpeg":
		return KindJPEG
	case ".txt", ".md", ".csv", ".json", ".xml", ".gpx", ".kml":
		return KindText
	default:
		return KindOther
	}
}

// Quarantine guarda el adjunto en dir con nombre por hash y permisos
// 0600. Rechaza si supera el límite. No ejecuta ni interpreta nada.
func Quarantine(dir, name string, data []byte, limits Limits) (Record, error) {
	if int64(len(data)) > limits.max() {
		return Record{}, fmt.Errorf("ingest: adjunto de %d bytes supera el límite %d", len(data), limits.max())
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return Record{}, err
	}
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	stored := filepath.Join(dir, hash)
	if _, err := os.Stat(stored); os.IsNotExist(err) {
		if err := os.WriteFile(stored, data, 0o600); err != nil {
			return Record{}, err
		}
	}
	kind := DetectKind(data)
	return Record{
		Name: filepath.Base(name), StoredPath: stored, SHA256: hash,
		Size: int64(len(data)), Kind: kind,
		ExtMismatch: extKind(name) != KindOther && extKind(name) != kind,
		Trust:       "no-confiable",
	}, nil
}

// ExtractText extrae texto según el tipo real. El resultado siempre debe
// tratarse como dato no confiable (ver policy.WrapData).
func ExtractText(rec Record, data []byte) (string, error) {
	ext := strings.ToLower(filepath.Ext(rec.Name))
	switch {
	case rec.Kind == KindText:
		if !utf8.Valid(data) {
			return "", errors.New("ingest: texto no es UTF-8 válido")
		}
		return string(data), nil
	case rec.Kind == KindZIP && ext == ".docx":
		return extractDocx(data)
	case rec.Kind == KindZIP && ext == ".xlsx":
		return extractXlsx(data)
	case rec.Kind == KindPDF:
		return extractPDF(data)
	default:
		return "", fmt.Errorf("ingest: sin extractor de texto para tipo %s (%s); se declara, no se inventa", rec.Kind, ext)
	}
}

func zipEntry(data []byte, name string) ([]byte, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	for _, f := range r.File {
		if f.Name == name {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			return io.ReadAll(io.LimitReader(rc, 64<<20))
		}
	}
	return nil, fmt.Errorf("ingest: entrada %s no encontrada en el zip", name)
}

// xmlTexts recoge el texto de elementos con el nombre local dado.
func xmlTexts(data []byte, local string) ([]string, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var out []string
	var capture bool
	var sb strings.Builder
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == local {
				capture = true
				sb.Reset()
			}
		case xml.CharData:
			if capture {
				sb.Write(t)
			}
		case xml.EndElement:
			if t.Name.Local == local && capture {
				out = append(out, sb.String())
				capture = false
			}
		}
	}
	return out, nil
}

func extractDocx(data []byte) (string, error) {
	doc, err := zipEntry(data, "word/document.xml")
	if err != nil {
		return "", err
	}
	// Párrafos w:p con textos w:t, en un solo recorrido del decoder.
	dec := xml.NewDecoder(bytes.NewReader(doc))
	var paras []string
	var para strings.Builder
	var inT bool
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "t" {
				inT = true
			}
		case xml.CharData:
			if inT {
				para.Write(t)
			}
		case xml.EndElement:
			if t.Name.Local == "t" {
				inT = false
			}
			if t.Name.Local == "p" && para.Len() > 0 {
				paras = append(paras, para.String())
				para.Reset()
			}
		}
	}
	if len(paras) == 0 {
		return "", errors.New("ingest: docx sin texto extraíble")
	}
	return strings.Join(paras, "\n"), nil
}

func extractXlsx(data []byte) (string, error) {
	var shared []string
	if ss, err := zipEntry(data, "xl/sharedStrings.xml"); err == nil {
		shared, _ = xmlTexts(ss, "t")
	}
	sheet, err := zipEntry(data, "xl/worksheets/sheet1.xml")
	if err != nil {
		return "", err
	}
	// Filas y celdas: v = valor o índice a sharedStrings si t="s".
	dec := xml.NewDecoder(bytes.NewReader(sheet))
	var rows []string
	var row []string
	var cellType, cellVal string
	var inV, inIs bool
	flushCell := func() {
		if cellType == "s" {
			if idx, err := strconv.Atoi(strings.TrimSpace(cellVal)); err == nil && idx >= 0 && idx < len(shared) {
				row = append(row, shared[idx])
				return
			}
		}
		row = append(row, cellVal)
	}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "row":
				row = nil
			case "c":
				cellType, cellVal = "", ""
				for _, a := range t.Attr {
					if a.Name.Local == "t" {
						cellType = a.Value
					}
				}
			case "v":
				inV = true
			case "is":
				inIs = true
			case "t":
				if inIs {
					inV = true
				}
			}
		case xml.CharData:
			if inV {
				cellVal += string(t)
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "v", "t":
				inV = false
			case "is":
				inIs = false
			case "c":
				flushCell()
			case "row":
				rows = append(rows, strings.Join(row, "\t"))
			}
		}
	}
	if len(rows) == 0 {
		return "", errors.New("ingest: xlsx sin filas extraíbles en sheet1")
	}
	return strings.Join(rows, "\n"), nil
}

var (
	pdfStreamRe = regexp.MustCompile(`(?s)stream\r?\n(.*?)endstream`)
	pdfTextRe   = regexp.MustCompile(`\((?:\\.|[^\\()])*\)\s*Tj|\[(?:[^\]])*\]\s*TJ`)
	pdfStringRe = regexp.MustCompile(`\((?:\\.|[^\\()])*\)`)
)

func pdfUnescape(s string) string {
	s = s[1 : len(s)-1]
	r := strings.NewReplacer(`\(`, "(", `\)`, ")", `\\`, `\`, `\n`, "\n", `\r`, "", `\t`, "\t")
	return r.Replace(s)
}

// extractPDF es básico a propósito: streams FlateDecode (zlib) o planos,
// operadores Tj/TJ con cadenas literales. PDF cifrado o con fuentes de
// codificación exótica devuelve error declarado.
func extractPDF(data []byte) (string, error) {
	if bytes.Contains(data, []byte("/Encrypt")) {
		return "", errors.New("ingest: PDF cifrado, no se puede extraer sin clave (límite declarado)")
	}
	var parts []string
	collect := func(content []byte) {
		for _, m := range pdfTextRe.FindAll(content, -1) {
			for _, s := range pdfStringRe.FindAll(m, -1) {
				parts = append(parts, pdfUnescape(string(s)))
			}
		}
	}
	streams := pdfStreamRe.FindAllSubmatch(data, -1)
	if len(streams) == 0 {
		collect(data)
	}
	for _, st := range streams {
		raw := bytes.TrimRight(st[1], "\r\n")
		if zr, err := zlib.NewReader(bytes.NewReader(raw)); err == nil {
			plain, err := io.ReadAll(io.LimitReader(zr, 64<<20))
			zr.Close()
			if err == nil {
				collect(plain)
				continue
			}
		}
		collect(raw)
	}
	text := strings.Join(parts, " ")
	if strings.TrimSpace(text) == "" {
		return "", errors.New("ingest: PDF sin texto extraíble con el extractor básico (posible escaneo u OCR necesario; límite declarado)")
	}
	return text, nil
}
