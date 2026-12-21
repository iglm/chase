package office

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// Word .docx, subconjunto (capacidad 7): párrafos con runs
// negrita/cursiva, títulos 1-3, viñetas y tablas. Fuera: imágenes,
// encabezados/pies, notas, campos, control de cambios y estilos
// complejos; al leer se conserva el texto y el estilo de párrafo,
// no el formato fino.

type RunWord struct {
	Texto   string
	Negrita bool
	Cursiva bool
}

// ElementoWord: Tipo es "parrafo", "titulo1".."titulo3", "vineta"
// o "tabla". En tabla manda Filas; en el resto, Runs (o Texto si
// Runs está vacío).
type ElementoWord struct {
	Tipo  string
	Texto string
	Runs  []RunWord
	Filas [][]string
}

type DocumentoWord struct {
	Titulo    string
	Elementos []ElementoWord
}

func TituloWord(nivel int, texto string) ElementoWord {
	if nivel < 1 {
		nivel = 1
	}
	if nivel > 3 {
		nivel = 3
	}
	return ElementoWord{Tipo: fmt.Sprintf("titulo%d", nivel), Texto: texto}
}
func ParrafoWord(texto string) ElementoWord   { return ElementoWord{Tipo: "parrafo", Texto: texto} }
func VinetaWord(texto string) ElementoWord    { return ElementoWord{Tipo: "vineta", Texto: texto} }
func TablaWord(filas [][]string) ElementoWord { return ElementoWord{Tipo: "tabla", Filas: filas} }

// TextoPlano devuelve el documento como texto: un elemento por
// línea, celdas de tabla separadas por tabulador.
func (d *DocumentoWord) TextoPlano() string {
	var lineas []string
	for _, e := range d.Elementos {
		if e.Tipo == "tabla" {
			for _, fila := range e.Filas {
				lineas = append(lineas, strings.Join(fila, "\t"))
			}
			continue
		}
		texto := e.Texto
		if len(e.Runs) > 0 {
			var sb strings.Builder
			for _, r := range e.Runs {
				sb.WriteString(r.Texto)
			}
			texto = sb.String()
		}
		lineas = append(lineas, texto)
	}
	return strings.Join(lineas, "\n")
}

const nsWord = `xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"`

func EscribirWord(w io.Writer, doc DocumentoWord) error {
	zw := zip.NewWriter(w)
	escribir := func(nombre, contenido string) error {
		f, err := zw.Create(nombre)
		if err != nil {
			return err
		}
		_, err = io.WriteString(f, contenido)
		return err
	}
	partes := []struct{ nombre, contenido string }{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
			`<Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
			`<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>` +
			`<Override PartName="/word/numbering.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"/>` +
			`<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/></Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>` +
			`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/></Relationships>`},
		{"word/_rels/document.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
			`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering" Target="numbering.xml"/></Relationships>`},
		{"docProps/core.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/">` +
			`<dc:title>` + escaparXML(doc.Titulo) + `</dc:title></cp:coreProperties>`},
		{"word/styles.xml", estilosWord()},
		{"word/numbering.xml", numeracionWord()},
		{"word/document.xml", documentoWordXML(doc)},
	}
	for _, p := range partes {
		if err := escribir(p.nombre, p.contenido); err != nil {
			return err
		}
	}
	return zw.Close()
}

func estilosWord() string {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:styles ` + nsWord + `>`)
	sb.WriteString(`<w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri"/><w:sz w:val="22"/></w:rPr></w:rPrDefault></w:docDefaults>`)
	sb.WriteString(`<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style>`)
	tamanos := []int{36, 30, 26}
	for i := 1; i <= 3; i++ {
		fmt.Fprintf(&sb, `<w:style w:type="paragraph" w:styleId="Heading%d"><w:name w:val="heading %d"/>`+
			`<w:basedOn w:val="Normal"/><w:pPr><w:outlineLvl w:val="%d"/><w:spacing w:before="240" w:after="120"/></w:pPr>`+
			`<w:rPr><w:b/><w:sz w:val="%d"/></w:rPr></w:style>`, i, i, i-1, tamanos[i-1])
	}
	sb.WriteString(`<w:style w:type="paragraph" w:styleId="ListBullet"><w:name w:val="List Bullet"/>` +
		`<w:basedOn w:val="Normal"/><w:pPr><w:numPr><w:numId w:val="1"/></w:numPr><w:ind w:left="720" w:hanging="360"/></w:pPr></w:style>`)
	sb.WriteString(`<w:style w:type="table" w:styleId="TableGrid"><w:name w:val="Table Grid"/>` +
		`<w:tblPr><w:tblBorders>` +
		`<w:top w:val="single" w:sz="4" w:color="B0B0B0"/><w:left w:val="single" w:sz="4" w:color="B0B0B0"/>` +
		`<w:bottom w:val="single" w:sz="4" w:color="B0B0B0"/><w:right w:val="single" w:sz="4" w:color="B0B0B0"/>` +
		`<w:insideH w:val="single" w:sz="4" w:color="B0B0B0"/><w:insideV w:val="single" w:sz="4" w:color="B0B0B0"/>` +
		`</w:tblBorders></w:tblPr></w:style>`)
	sb.WriteString(`</w:styles>`)
	return sb.String()
}

func numeracionWord() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:numbering ` + nsWord + `>` +
		`<w:abstractNum w:abstractNumId="0"><w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="bullet"/>` +
		`<w:lvlText w:val="•"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="720" w:hanging="360"/></w:pPr></w:lvl></w:abstractNum>` +
		`<w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num></w:numbering>`
}

func runsXML(e ElementoWord) string {
	runs := e.Runs
	if len(runs) == 0 {
		runs = []RunWord{{Texto: e.Texto}}
	}
	var sb strings.Builder
	for _, r := range runs {
		sb.WriteString(`<w:r>`)
		if r.Negrita || r.Cursiva {
			sb.WriteString(`<w:rPr>`)
			if r.Negrita {
				sb.WriteString(`<w:b/>`)
			}
			if r.Cursiva {
				sb.WriteString(`<w:i/>`)
			}
			sb.WriteString(`</w:rPr>`)
		}
		fmt.Fprintf(&sb, `<w:t xml:space="preserve">%s</w:t></w:r>`, escaparXML(r.Texto))
	}
	return sb.String()
}

func documentoWordXML(doc DocumentoWord) string {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:document ` + nsWord + `><w:body>`)
	estilos := map[string]string{"titulo1": "Heading1", "titulo2": "Heading2", "titulo3": "Heading3", "vineta": "ListBullet"}
	for _, e := range doc.Elementos {
		if e.Tipo == "tabla" {
			ncol := 0
			for _, fila := range e.Filas {
				if len(fila) > ncol {
					ncol = len(fila)
				}
			}
			sb.WriteString(`<w:tbl><w:tblPr><w:tblStyle w:val="TableGrid"/><w:tblW w:w="0" w:type="auto"/></w:tblPr><w:tblGrid>`)
			for i := 0; i < ncol; i++ {
				sb.WriteString(`<w:gridCol w:w="2400"/>`)
			}
			sb.WriteString(`</w:tblGrid>`)
			for r, fila := range e.Filas {
				sb.WriteString(`<w:tr>`)
				for _, celda := range fila {
					sb.WriteString(`<w:tc><w:p>`)
					if r == 0 {
						fmt.Fprintf(&sb, `<w:r><w:rPr><w:b/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r>`, escaparXML(celda))
					} else {
						fmt.Fprintf(&sb, `<w:r><w:t xml:space="preserve">%s</w:t></w:r>`, escaparXML(celda))
					}
					sb.WriteString(`</w:p></w:tc>`)
				}
				sb.WriteString(`</w:tr>`)
			}
			sb.WriteString(`</w:tbl><w:p/>`)
			continue
		}
		sb.WriteString(`<w:p>`)
		if estilo, ok := estilos[e.Tipo]; ok {
			fmt.Fprintf(&sb, `<w:pPr><w:pStyle w:val="%s"/></w:pPr>`, estilo)
		}
		sb.WriteString(runsXML(e))
		sb.WriteString(`</w:p>`)
	}
	sb.WriteString(`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1134" w:bottom="1134" w:left="1134" w:right="1134"/></w:sectPr>`)
	sb.WriteString(`</w:body></w:document>`)
	return sb.String()
}

// LeerWord lee el subconjunto: párrafos (con estilo titulo/vineta
// si el estilo lo declara), runs con negrita/cursiva y tablas.
func LeerWord(datos []byte) (*DocumentoWord, error) {
	archivos, err := leerZip(datos)
	if err != nil {
		return nil, fmt.Errorf("docx: %w", err)
	}
	contenido, ok := archivos["word/document.xml"]
	if !ok {
		return nil, fmt.Errorf("docx: falta word/document.xml")
	}
	doc := &DocumentoWord{}
	dec := xml.NewDecoder(bytes.NewReader(contenido))
	// Estado: pila de contextos tabla/fila/celda; párrafo actual.
	var tabla [][]string
	var fila []string
	var celda []string
	enTabla, enCelda := 0, false
	var parrafo *ElementoWord
	var run *RunWord
	enTexto := false
	estiloParrafo := ""
	enPPr := false
	cerrarParrafo := func() {
		if parrafo == nil {
			return
		}
		var sb strings.Builder
		for _, r := range parrafo.Runs {
			sb.WriteString(r.Texto)
		}
		parrafo.Texto = sb.String()
		switch {
		case strings.HasPrefix(estiloParrafo, "Heading1") || estiloParrafo == "Ttulo1" || estiloParrafo == "Title":
			parrafo.Tipo = "titulo1"
		case strings.HasPrefix(estiloParrafo, "Heading2"):
			parrafo.Tipo = "titulo2"
		case strings.HasPrefix(estiloParrafo, "Heading3"):
			parrafo.Tipo = "titulo3"
		case strings.Contains(estiloParrafo, "Bullet") || strings.Contains(estiloParrafo, "List"):
			parrafo.Tipo = "vineta"
		default:
			parrafo.Tipo = "parrafo"
		}
		if enCelda {
			celda = append(celda, parrafo.Texto)
		} else if parrafo.Texto != "" || len(parrafo.Runs) > 0 {
			doc.Elementos = append(doc.Elementos, *parrafo)
		}
		parrafo = nil
		estiloParrafo = ""
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "tbl":
				enTabla++
				if enTabla == 1 {
					tabla = nil
				}
			case "tr":
				if enTabla == 1 {
					fila = nil
				}
			case "tc":
				if enTabla == 1 {
					enCelda = true
					celda = nil
				}
			case "p":
				parrafo = &ElementoWord{}
				estiloParrafo = ""
			case "pPr":
				enPPr = true
			case "pStyle":
				if enPPr {
					estiloParrafo = atributo(t, "val")
				}
			case "numPr":
				if enPPr && estiloParrafo == "" {
					estiloParrafo = "ListBullet"
				}
			case "r":
				run = &RunWord{}
			case "b":
				if run != nil && atributo(t, "val") != "false" && atributo(t, "val") != "0" {
					run.Negrita = true
				}
			case "i":
				if run != nil && atributo(t, "val") != "false" && atributo(t, "val") != "0" {
					run.Cursiva = true
				}
			case "t":
				enTexto = true
			case "tab":
				if run != nil {
					run.Texto += "\t"
				}
			case "br":
				if run != nil {
					run.Texto += "\n"
				}
			}
		case xml.CharData:
			if enTexto && run != nil {
				run.Texto += string(t)
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				enTexto = false
			case "pPr":
				enPPr = false
			case "r":
				if parrafo != nil && run != nil && run.Texto != "" {
					parrafo.Runs = append(parrafo.Runs, *run)
				}
				run = nil
			case "p":
				cerrarParrafo()
			case "tc":
				if enTabla == 1 {
					fila = append(fila, strings.Join(celda, "\n"))
					enCelda = false
				}
			case "tr":
				if enTabla == 1 {
					tabla = append(tabla, fila)
				}
			case "tbl":
				if enTabla == 1 {
					doc.Elementos = append(doc.Elementos, ElementoWord{Tipo: "tabla", Filas: tabla})
					tabla = nil
				}
				enTabla--
			}
		}
	}
	return doc, nil
}
