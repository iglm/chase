package office

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"image/jpeg"
	"image/png"
	"io"
	"strings"
)

// Word .docx, subconjunto (capacidad 7): párrafos con runs
// negrita/cursiva, títulos 1-3, viñetas, tablas e imágenes PNG/JPEG
// incrustadas (word/media/). Fuera: encabezados/pies, notas, campos,
// control de cambios y estilos complejos; al leer se conserva el
// texto, el estilo de párrafo y las imágenes, no el formato fino.

type RunWord struct {
	Texto   string
	Negrita bool
	Cursiva bool
}

// ImagenOffice es una imagen PNG o JPEG para incrustar en un .docx
// (word/media/) o un .pptx (ppt/media/). Descripcion es el texto
// alternativo (descr) del dibujo.
type ImagenOffice struct {
	Datos       []byte
	Descripcion string
}

// MaxImagenOfficeBytes acota cada imagen incrustada: un gráfico de
// internal/graficos pesa decenas de KB; 10 MiB deja margen amplio sin
// permitir que un adjunto gigante infle el documento sin cota.
const MaxImagenOfficeBytes = 10 << 20

// imagenValidada es una ImagenOffice ya verificada (magic PNG/JPEG,
// cabecera decodificable y dimensiones acotadas) lista para empaquetar.
type imagenValidada struct {
	datos       []byte
	ext         string // "png" o "jpg"
	anchoPx     int
	altoPx      int
	descripcion string
}

// validarImagenOffice verifica magic bytes y decodificación real
// PNG/JPEG. No basta el magic ni la cabecera: un PNG truncado con
// firma e IHDR válidos rompería el documento en Word/PowerPoint, así
// que se acotan tamaño, dimensiones y píxeles y se decodifica entero.
func validarImagenOffice(img ImagenOffice) (imagenValidada, error) {
	datos := img.Datos
	if len(datos) == 0 {
		return imagenValidada{}, fmt.Errorf("imagen vacía")
	}
	if len(datos) > MaxImagenOfficeBytes {
		return imagenValidada{}, fmt.Errorf("imagen de %d bytes (máximo %d)", len(datos), MaxImagenOfficeBytes)
	}
	var ext string
	var ancho, alto int
	var decodificar func() error
	switch {
	case len(datos) >= 8 && bytes.Equal(datos[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}):
		cfg, err := png.DecodeConfig(bytes.NewReader(datos))
		if err != nil {
			return imagenValidada{}, fmt.Errorf("PNG corrupto: %w", err)
		}
		ext, ancho, alto = "png", cfg.Width, cfg.Height
		decodificar = func() error {
			_, err := png.Decode(bytes.NewReader(datos))
			return err
		}
	case len(datos) >= 3 && datos[0] == 0xFF && datos[1] == 0xD8 && datos[2] == 0xFF:
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(datos))
		if err != nil {
			return imagenValidada{}, fmt.Errorf("JPEG corrupto: %w", err)
		}
		ext, ancho, alto = "jpg", cfg.Width, cfg.Height
		decodificar = func() error {
			_, err := jpeg.Decode(bytes.NewReader(datos))
			return err
		}
	default:
		return imagenValidada{}, fmt.Errorf("formato de imagen no soportado (solo PNG o JPEG)")
	}
	if ancho <= 0 || alto <= 0 || ancho > 16384 || alto > 16384 || int64(ancho)*int64(alto) > 64<<20 {
		return imagenValidada{}, fmt.Errorf("dimensiones de imagen fuera de rango: %dx%d", ancho, alto)
	}
	// Decodificación completa tras acotar dimensiones: la cabecera sola
	// aceptaría un PNG/JPEG truncado que Word/PowerPoint rechazaría.
	if err := decodificar(); err != nil {
		return imagenValidada{}, fmt.Errorf("imagen %s corrupta o truncada: %w", ext, err)
	}
	return imagenValidada{datos: datos, ext: ext, anchoPx: ancho, altoPx: alto, descripcion: img.Descripcion}, nil
}

// ajustarEMU convierte píxeles a EMU (9525 EMU/px a 96 dpi) escalando
// solo hacia abajo para caber en maxCx×maxCy conservando el aspecto.
func ajustarEMU(anchoPx, altoPx int, maxCx, maxCy int64) (cx, cy int64) {
	cx = int64(anchoPx) * 9525
	cy = int64(altoPx) * 9525
	if cx > maxCx {
		cy = cy * maxCx / cx
		cx = maxCx
	}
	if cy > maxCy {
		cx = cx * maxCy / cy
		cy = maxCy
	}
	if cx < 1 {
		cx = 1
	}
	if cy < 1 {
		cy = 1
	}
	return cx, cy
}

// ElementoWord: Tipo es "parrafo", "titulo1".."titulo3", "vineta",
// "tabla" o "imagen". En tabla manda Filas; en imagen, Imagen; en el
// resto, Runs (o Texto si Runs está vacío).
type ElementoWord struct {
	Tipo   string
	Texto  string
	Runs   []RunWord
	Filas  [][]string
	Imagen ImagenOffice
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
func ImagenWord(datos []byte, descripcion string) ElementoWord {
	return ElementoWord{Tipo: "imagen", Imagen: ImagenOffice{Datos: datos, Descripcion: descripcion}}
}

// TextoPlano devuelve el documento como texto: un elemento por
// línea, celdas de tabla separadas por tabulador.
func (d *DocumentoWord) TextoPlano() string {
	var lineas []string
	for _, e := range d.Elementos {
		if e.Tipo == "imagen" {
			if e.Imagen.Descripcion != "" {
				lineas = append(lineas, "[Imagen: "+e.Imagen.Descripcion+"]")
			} else {
				lineas = append(lineas, "[Imagen]")
			}
			continue
		}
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
	// Validar todas las imágenes antes de escribir un solo byte: un
	// error a mitad dejaría un zip parcial que parece documento.
	imagenes := map[int]imagenValidada{} // índice de elemento -> imagen
	hayPNG, hayJPG := false, false
	for i, e := range doc.Elementos {
		if e.Tipo != "imagen" {
			continue
		}
		img, err := validarImagenOffice(e.Imagen)
		if err != nil {
			return fmt.Errorf("docx: elemento %d: %w", i, err)
		}
		imagenes[i] = img
		if img.ext == "png" {
			hayPNG = true
		} else {
			hayJPG = true
		}
	}

	zw := zip.NewWriter(w)
	escribir := func(nombre, contenido string) error {
		f, err := zw.Create(nombre)
		if err != nil {
			return err
		}
		_, err = io.WriteString(f, contenido)
		return err
	}
	escribirBytes := func(nombre string, contenido []byte) error {
		f, err := zw.Create(nombre)
		if err != nil {
			return err
		}
		_, err = f.Write(contenido)
		return err
	}

	tipos := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>`
	if hayPNG {
		tipos += `<Default Extension="png" ContentType="image/png"/>`
	}
	if hayJPG {
		tipos += `<Default Extension="jpg" ContentType="image/jpeg"/>`
	}
	tipos += `<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
		`<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>` +
		`<Override PartName="/word/numbering.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"/>` +
		`<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/></Types>`

	// Relaciones del documento: rId1 estilos, rId2 numeración y una
	// relación image por imagen en orden de aparición (rId3...).
	relsDoc := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
		`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering" Target="numbering.xml"/>`
	ridPorElemento := map[int]string{}
	nImagen := 0
	for i := range doc.Elementos {
		img, ok := imagenes[i]
		if !ok {
			continue
		}
		nImagen++
		rid := fmt.Sprintf("rId%d", nImagen+2)
		ridPorElemento[i] = rid
		relsDoc += fmt.Sprintf(`<Relationship Id="%s" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/image%d.%s"/>`,
			rid, nImagen, img.ext)
	}
	relsDoc += `</Relationships>`

	partes := []struct{ nombre, contenido string }{
		{"[Content_Types].xml", tipos},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>` +
			`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/></Relationships>`},
		{"word/_rels/document.xml.rels", relsDoc},
		{"docProps/core.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/">` +
			`<dc:title>` + escaparXML(doc.Titulo) + `</dc:title></cp:coreProperties>`},
		{"word/styles.xml", estilosWord()},
		{"word/numbering.xml", numeracionWord()},
		{"word/document.xml", documentoWordXML(doc, imagenes, ridPorElemento)},
	}
	for _, parte := range partes {
		if err := escribir(parte.nombre, parte.contenido); err != nil {
			return err
		}
	}
	nImagen = 0
	for i := range doc.Elementos {
		img, ok := imagenes[i]
		if !ok {
			continue
		}
		nImagen++
		if err := escribirBytes(fmt.Sprintf("word/media/image%d.%s", nImagen, img.ext), img.datos); err != nil {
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

const (
	nsWordDrawing = `xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"` +
		` xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"` +
		` xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"` +
		` xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
	// Ancho útil A4 con márgenes de 1134 twips: 6 pulgadas; alto
	// máximo 7.5 pulgadas para que una imagen vertical no se salga.
	maxImagenWordCx = 6 * 914400
	maxImagenWordCy = 6858000
)

// dibujoWordXML es el párrafo con wp:inline + pic:pic que referencia
// la imagen por su rId de relación (a:blip r:embed).
func dibujoWordXML(img imagenValidada, rid string, id int) string {
	cx, cy := ajustarEMU(img.anchoPx, img.altoPx, maxImagenWordCx, maxImagenWordCy)
	nombre := fmt.Sprintf("Imagen %d", id)
	return fmt.Sprintf(`<w:p><w:r><w:drawing>`+
		`<wp:inline distT="0" distB="0" distL="0" distR="0">`+
		`<wp:extent cx="%d" cy="%d"/>`+
		`<wp:docPr id="%d" name="%s" descr="%s"/>`+
		`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture">`+
		`<pic:pic><pic:nvPicPr><pic:cNvPr id="%d" name="%s" descr="%s"/>`+
		`<pic:cNvPicPr><a:picLocks noChangeAspect="1"/></pic:cNvPicPr></pic:nvPicPr>`+
		`<pic:blipFill><a:blip r:embed="%s"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>`+
		`<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm>`+
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic>`+
		`</a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`,
		cx, cy, id, nombre, escaparXML(img.descripcion),
		id, nombre, escaparXML(img.descripcion), rid, cx, cy)
}

func documentoWordXML(doc DocumentoWord, imagenes map[int]imagenValidada, ridPorElemento map[int]string) string {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:document ` + nsWord + ` ` + nsWordDrawing + `><w:body>`)
	estilos := map[string]string{"titulo1": "Heading1", "titulo2": "Heading2", "titulo3": "Heading3", "vineta": "ListBullet"}
	nImagen := 0
	for i, e := range doc.Elementos {
		if img, ok := imagenes[i]; ok {
			nImagen++
			sb.WriteString(dibujoWordXML(img, ridPorElemento[i], nImagen))
			continue
		}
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
	rels := relaciones(archivos, "word/_rels/document.xml.rels", "word")
	dec := xml.NewDecoder(bytes.NewReader(contenido))
	// Estado: pila de contextos tabla/fila/celda; párrafo actual.
	var tabla [][]string
	var fila []string
	var celda []string
	enTabla, enCelda := 0, false
	var parrafo *ElementoWord
	var run *RunWord
	var imagenesParrafo []ImagenOffice // a:blip del párrafo actual
	descrImagen := ""                  // descr del pic:cNvPr en curso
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
		} else {
			if parrafo.Texto != "" || len(parrafo.Runs) > 0 {
				doc.Elementos = append(doc.Elementos, *parrafo)
			}
			for _, img := range imagenesParrafo {
				doc.Elementos = append(doc.Elementos, ElementoWord{Tipo: "imagen", Imagen: img})
			}
		}
		parrafo = nil
		estiloParrafo = ""
		imagenesParrafo = nil
		descrImagen = ""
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
				imagenesParrafo = nil
				descrImagen = ""
			case "cNvPr":
				if d := atributo(t, "descr"); d != "" {
					descrImagen = d
				}
			case "blip":
				if rid := atributo(t, "embed"); rid != "" {
					if datos, ok := archivos[rels[rid]]; ok {
						imagenesParrafo = append(imagenesParrafo, ImagenOffice{Datos: datos, Descripcion: descrImagen})
						descrImagen = ""
					}
				}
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
