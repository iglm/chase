package pdf

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image/jpeg"
	"io"
	"strings"
	"time"
)

// Generación de PDF (capacidad 3): informes estructurados A4 con
// encabezados, párrafos con ajuste de línea, viñetas, tablas con
// encabezado repetido al cambiar de página e imágenes JPEG.
// Fuentes base Helvetica (sin incrustar); texto en WinAnsi, que
// cubre el español completo. Fuera: fuentes TTF incrustadas,
// columnas, notas al pie y enlaces.
type Documento struct {
	Titulo string
	Autor  string
	elems  []elemento
}

type elemento struct {
	tipo    string // titulo, parrafo, vineta, tabla, imagen, salto
	nivel   int
	texto   string
	encab   []string
	filas   [][]string
	anchos  []float64
	jpeg    []byte
	anchoPt float64
	pie     string
}

func NuevoDocumento(titulo, autor string) *Documento {
	return &Documento{Titulo: titulo, Autor: autor}
}

func (d *Documento) Encabezado(nivel int, texto string) *Documento {
	if nivel < 1 {
		nivel = 1
	}
	if nivel > 3 {
		nivel = 3
	}
	d.elems = append(d.elems, elemento{tipo: "titulo", nivel: nivel, texto: texto})
	return d
}

func (d *Documento) Parrafo(texto string) *Documento {
	d.elems = append(d.elems, elemento{tipo: "parrafo", texto: texto})
	return d
}

func (d *Documento) Vineta(texto string) *Documento {
	d.elems = append(d.elems, elemento{tipo: "vineta", texto: texto})
	return d
}

// Tabla añade una tabla; anchos son pesos relativos por columna
// (nil = columnas iguales).
func (d *Documento) Tabla(encabezados []string, filas [][]string, anchos []float64) *Documento {
	d.elems = append(d.elems, elemento{tipo: "tabla", encab: encabezados, filas: filas, anchos: anchos})
	return d
}

func (d *Documento) ImagenJPEG(datos []byte, anchoPt float64, pie string) *Documento {
	d.elems = append(d.elems, elemento{tipo: "imagen", jpeg: datos, anchoPt: anchoPt, pie: pie})
	return d
}

func (d *Documento) SaltoPagina() *Documento {
	d.elems = append(d.elems, elemento{tipo: "salto"})
	return d
}

const (
	anchoPagina = 595.28 // A4
	altoPagina  = 841.89
	margen      = 56.0
	anchoUtil   = anchoPagina - 2*margen
)

type lienzo struct {
	paginas  []bytes.Buffer
	imagenes [][]byte // por página no; global con nombre ImN
	imgs     []imgRef
	y        float64
	numPag   int
	total    int // se conoce solo al final: pie sin total
}

type imgRef struct {
	datos       []byte
	ancho, alto int
}

func (l *lienzo) nuevaPagina() {
	l.paginas = append(l.paginas, bytes.Buffer{})
	l.y = altoPagina - margen
	l.numPag++
}

func (l *lienzo) actual() *bytes.Buffer { return &l.paginas[len(l.paginas)-1] }

func (l *lienzo) asegurar(alto float64) {
	if l.y-alto < margen {
		l.nuevaPagina()
	}
}

func (l *lienzo) texto(x, y float64, fuente string, tam float64, s string) {
	fmt.Fprintf(l.actual(), "BT /%s %.1f Tf %.2f %.2f Td (%s) Tj ET\n",
		fuente, tam, x, y, escaparWinAnsi(s))
}

func (l *lienzo) linea(x1, y1, x2, y2, gris, grosor float64) {
	fmt.Fprintf(l.actual(), "%.2f G %.2f w %.2f %.2f m %.2f %.2f l S\n", gris, grosor, x1, y1, x2, y2)
}

func (l *lienzo) rectRelleno(x, y, w, h, gris float64) {
	fmt.Fprintf(l.actual(), "%.2f g %.2f %.2f %.2f %.2f re f 0 g\n", gris, x, y, w, h)
}

// Render produce los bytes del PDF.
func (d *Documento) Render() ([]byte, error) {
	l := &lienzo{}
	l.nuevaPagina()
	if d.Titulo != "" {
		l.textoBloque(d.Titulo, "F2", 20, 26, 0)
		l.y -= 6
		l.linea(margen, l.y, anchoPagina-margen, l.y, 0.4, 1.2)
		l.y -= 18
	}
	for _, e := range d.elems {
		switch e.tipo {
		case "salto":
			l.nuevaPagina()
		case "titulo":
			tam := []float64{0, 16, 13.5, 11.5}[e.nivel]
			l.asegurar(tam + 22)
			l.y -= 10
			l.textoBloque(e.texto, "F2", tam, tam*1.35, 0)
			l.y -= 4
		case "parrafo":
			l.textoBloque(e.texto, "F1", 10.5, 15, 0)
			l.y -= 6
		case "vineta":
			l.asegurar(15)
			l.texto(margen+4, l.y-10.5, "F1", 10.5, "•")
			l.textoBloque(e.texto, "F1", 10.5, 15, 18)
			l.y -= 2
		case "tabla":
			l.tabla(e)
			l.y -= 8
		case "imagen":
			if err := l.imagen(e); err != nil {
				return nil, err
			}
		}
	}
	// Pie con número de página.
	for i := range l.paginas {
		fmt.Fprintf(&l.paginas[i], "BT /F1 8 Tf %.2f 32 Td (%s) Tj ET\n",
			anchoPagina/2-30, escaparWinAnsi(fmt.Sprintf("Página %d de %d", i+1, len(l.paginas))))
	}
	return d.ensamblar(l)
}

func (d *Documento) Escribir(w io.Writer) error {
	b, err := d.Render()
	if err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}

func (l *lienzo) textoBloque(texto, fuente string, tam, interlineado, sangria float64) {
	for _, linea := range ajustar(texto, tam, anchoUtil-sangria) {
		l.asegurar(interlineado)
		l.texto(margen+sangria, l.y-tam, fuente, tam, linea)
		l.y -= interlineado
	}
}

func (l *lienzo) tabla(e elemento) {
	ncol := len(e.encab)
	if ncol == 0 && len(e.filas) > 0 {
		ncol = len(e.filas[0])
	}
	if ncol == 0 {
		return
	}
	pesos := make([]float64, ncol)
	suma := 0.0
	for i := range pesos {
		pesos[i] = 1
		if i < len(e.anchos) && e.anchos[i] > 0 {
			pesos[i] = e.anchos[i]
		}
		suma += pesos[i]
	}
	anchos := make([]float64, ncol)
	for i := range anchos {
		anchos[i] = anchoUtil * pesos[i] / suma
	}
	const tam, inter = 9.5, 12.5
	var fila func(celdas []string, encabezado bool)
	fila = func(celdas []string, encabezado bool) {
		// Alto según la celda con más líneas.
		lineas := make([][]string, ncol)
		maxLin := 1
		for i := 0; i < ncol; i++ {
			texto := ""
			if i < len(celdas) {
				texto = celdas[i]
			}
			lineas[i] = ajustar(texto, tam, anchos[i]-8)
			if len(lineas[i]) > maxLin {
				maxLin = len(lineas[i])
			}
		}
		alto := float64(maxLin)*inter + 6
		if l.y-alto < margen {
			l.nuevaPagina()
			if !encabezado && len(e.encab) > 0 {
				fila(e.encab, true)
			}
		}
		ySup := l.y
		if encabezado {
			l.rectRelleno(margen, ySup-alto, anchoUtil, alto, 0.88)
		}
		x := margen
		fuente := "F1"
		if encabezado {
			fuente = "F2"
		}
		for i := 0; i < ncol; i++ {
			for j, lin := range lineas[i] {
				l.texto(x+4, ySup-4-tam-float64(j)*inter, fuente, tam, lin)
			}
			l.linea(x, ySup, x, ySup-alto, 0.75, 0.5)
			x += anchos[i]
		}
		l.linea(margen+anchoUtil, ySup, margen+anchoUtil, ySup-alto, 0.75, 0.5)
		l.linea(margen, ySup, margen+anchoUtil, ySup, 0.75, 0.5)
		l.linea(margen, ySup-alto, margen+anchoUtil, ySup-alto, 0.75, 0.5)
		l.y -= alto
	}
	if len(e.encab) > 0 {
		fila(e.encab, true)
	}
	for _, f := range e.filas {
		fila(f, false)
	}
}

func (l *lienzo) imagen(e elemento) error {
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(e.jpeg))
	if err != nil {
		return fmt.Errorf("pdf: imagen no es JPEG válido: %w", err)
	}
	ancho := e.anchoPt
	if ancho <= 0 || ancho > anchoUtil {
		ancho = anchoUtil
	}
	alto := ancho * float64(cfg.Height) / float64(cfg.Width)
	extra := 0.0
	if e.pie != "" {
		extra = 16
	}
	l.asegurar(alto + extra)
	l.imgs = append(l.imgs, imgRef{datos: e.jpeg, ancho: cfg.Width, alto: cfg.Height})
	nombre := fmt.Sprintf("Im%d", len(l.imgs))
	x := margen + (anchoUtil-ancho)/2
	fmt.Fprintf(l.actual(), "q %.2f 0 0 %.2f %.2f %.2f cm /%s Do Q\n",
		ancho, alto, x, l.y-alto, nombre)
	l.y -= alto
	if e.pie != "" {
		l.y -= 4
		anchoPie := anchoTexto(e.pie, 8.5)
		l.texto((anchoPagina-anchoPie)/2, l.y-8.5, "F3", 8.5, e.pie)
		l.y -= 14
	}
	l.y -= 6
	return nil
}

func (d *Documento) ensamblar(l *lienzo) ([]byte, error) {
	// Objetos: 1 catálogo, 2 páginas, 3-5 fuentes, luego imágenes,
	// luego por página: página + contenido. Info al final.
	type obj struct {
		cuerpo string
		flujo  []byte
	}
	var objetos []obj // índice+1 = número
	agregar := func(cuerpo string, flujo []byte) int {
		objetos = append(objetos, obj{cuerpo, flujo})
		return len(objetos)
	}
	agregar("", nil) // 1 catálogo (se rellena luego)
	agregar("", nil) // 2 páginas
	agregar("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>", nil)
	agregar("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>", nil)
	agregar("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Oblique /Encoding /WinAnsiEncoding >>", nil)
	var xobjects strings.Builder
	for i, img := range l.imgs {
		num := agregar(fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>",
			img.ancho, img.alto, len(img.datos)), img.datos)
		fmt.Fprintf(&xobjects, " /Im%d %d 0 R", i+1, num)
	}
	recursos := fmt.Sprintf("<< /Font << /F1 3 0 R /F2 4 0 R /F3 5 0 R >> /XObject <<%s >> >>", xobjects.String())
	var kids []string
	for i := range l.paginas {
		var comprimido bytes.Buffer
		zw := zlib.NewWriter(&comprimido)
		zw.Write(l.paginas[i].Bytes())
		zw.Close()
		numContenido := agregar(fmt.Sprintf("<< /Length %d /Filter /FlateDecode >>", comprimido.Len()), comprimido.Bytes())
		numPagina := agregar(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources %s /Contents %d 0 R >>",
			anchoPagina, altoPagina, recursos, numContenido), nil)
		kids = append(kids, fmt.Sprintf("%d 0 R", numPagina))
	}
	fecha := time.Now().Format("D:20060102150405")
	numInfo := agregar(fmt.Sprintf("<< /Title (%s) /Author (%s) /Producer (chase/documentos) /CreationDate (%s) >>",
		escaparWinAnsi(d.Titulo), escaparWinAnsi(d.Autor), fecha), nil)
	objetos[0].cuerpo = "<< /Type /Catalog /Pages 2 0 R >>"
	objetos[1].cuerpo = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(kids))

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")
	desp := make([]int, len(objetos)+1)
	for i, o := range objetos {
		desp[i+1] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\n", i+1, o.cuerpo)
		if o.flujo != nil {
			buf.WriteString("stream\n")
			buf.Write(o.flujo)
			buf.WriteString("\nendstream\n")
		}
		buf.WriteString("endobj\n")
	}
	inicio := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objetos)+1)
	for i := 1; i <= len(objetos); i++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", desp[i])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R /Info %d 0 R >>\nstartxref\n%d\n%%%%EOF\n",
		len(objetos)+1, numInfo, inicio)
	return buf.Bytes(), nil
}

// --- medición y ajuste con anchos Helvetica (AFM, unidades/1000) ---

var anchosHelvetica = map[rune]int{
	' ': 278, '!': 278, '"': 355, '#': 556, '$': 556, '%': 889, '&': 667,
	'\'': 222, '(': 333, ')': 333, '*': 389, '+': 584, ',': 278, '-': 333,
	'.': 278, '/': 278, ':': 278, ';': 278, '<': 584, '=': 584, '>': 584,
	'?': 556, '@': 1015, '[': 278, '\\': 278, ']': 278, '^': 469, '_': 556,
	'`': 222, '{': 334, '|': 260, '}': 334, '~': 584, '¡': 333, '¿': 611,
	'•': 350, '–': 556, '—': 1000, '€': 556,
}

func anchoTexto(s string, tam float64) float64 {
	total := 0
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			total += 556
		case r == 'i' || r == 'j' || r == 'l' || r == 'í' || r == 'ì':
			total += 278
		case r == 'f' || r == 't' || r == 'r':
			total += 333
		case r == 'm':
			total += 833
		case r == 'w':
			total += 722
		case r == 'M':
			total += 833
		case r == 'W':
			total += 944
		case r >= 'A' && r <= 'Z':
			total += 667
		default:
			if a, ok := anchosHelvetica[r]; ok {
				total += a
			} else {
				total += 556
			}
		}
	}
	return float64(total) * tam / 1000
}

func ajustar(texto string, tam, anchoMax float64) []string {
	var lineas []string
	for _, parrafo := range strings.Split(texto, "\n") {
		palabras := strings.Fields(parrafo)
		if len(palabras) == 0 {
			lineas = append(lineas, "")
			continue
		}
		actual := palabras[0]
		for _, p := range palabras[1:] {
			if anchoTexto(actual+" "+p, tam) <= anchoMax {
				actual += " " + p
			} else {
				lineas = append(lineas, actual)
				actual = p
			}
		}
		lineas = append(lineas, actual)
	}
	return lineas
}

var winAnsiDesdeRuna = map[rune]byte{
	'€': 0x80, '‚': 0x82, 'ƒ': 0x83, '„': 0x84, '…': 0x85, '†': 0x86,
	'‡': 0x87, 'ˆ': 0x88, '‰': 0x89, 'Š': 0x8A, '‹': 0x8B, 'Œ': 0x8C,
	'Ž': 0x8E, '‘': 0x91, '’': 0x92, '“': 0x93, '”': 0x94, '•': 0x95,
	'–': 0x96, '—': 0x97, '˜': 0x98, '™': 0x99, 'š': 0x9A, '›': 0x9B,
	'œ': 0x9C, 'ž': 0x9E, 'Ÿ': 0x9F,
}

// escaparWinAnsi codifica en WinAnsi y escapa para cadena literal PDF.
// Runas fuera de WinAnsi se reemplazan por '?'.
func escaparWinAnsi(s string) string {
	var sb strings.Builder
	for _, r := range s {
		var b byte
		switch {
		case r < 256:
			b = byte(r)
		default:
			if v, ok := winAnsiDesdeRuna[r]; ok {
				b = v
			} else {
				b = '?'
			}
		}
		switch b {
		case '(', ')', '\\':
			sb.WriteByte('\\')
			sb.WriteByte(b)
		default:
			if b < 32 || b > 126 {
				fmt.Fprintf(&sb, "\\%03o", b)
			} else {
				sb.WriteByte(b)
			}
		}
	}
	return sb.String()
}
