package documentos

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strconv"
	"strings"
)

// Lectura real de OpenDocument (.odt texto y .ods hoja de cálculo)
// con solo la biblioteca estándar: contenedor ZIP acotado +
// content.xml en flujo. Es el lector que respalda lo que el
// preflight de flujo.go promete para estas extensiones: si el
// contenedor no es un ODF del tipo declarado, si una entrada del
// ZIP intenta salir del paquete (path traversal, absoluta, enlace
// simbólico, duplicada) o si se superan los límites, se rechaza con
// error declarado en vez de encolar algo que luego no se puede leer.
//
// Alcance deliberado: párrafos/títulos/viñetas y tablas del .odt;
// hojas, filas y celdas (con valores máquina de número, fecha, hora,
// porcentaje, moneda y booleano, y repeticiones de filas/columnas
// acotadas) del .ods. Fuera: estilos, imágenes, fórmulas
// recalculadas (se usa el valor cacheado que trae el archivo),
// notas al margen y cambios registrados (se omiten, no se mezclan
// con el texto vigente).

// ErrODFInvalido marca un contenedor que no es el ODF declarado:
// no es ZIP, falta content.xml, el mimetype o el cuerpo
// (office:text / office:spreadsheet) no coinciden con la extensión,
// el XML está roto o una entrada del ZIP es insegura.
var ErrODFInvalido = errors.New("documentos: ODF inválido")

// ErrODFLimite marca un límite duro de seguridad superado (tamaño
// del paquete, número de entradas o tamaño descomprimido). El
// volumen de contenido (filas, celdas, texto) no es error duro: se
// acota y se declara en DocumentoODF.Truncado.
var ErrODFLimite = errors.New("documentos: ODF supera el límite")

type TipoODF string

const (
	ODFTexto TipoODF = "odt"
	ODFHoja  TipoODF = "ods"
)

func (t TipoODF) mimetype() string {
	if t == ODFHoja {
		return "application/vnd.oasis.opendocument.spreadsheet"
	}
	return "application/vnd.oasis.opendocument.text"
}

// TablaODF es una tabla del .odt o una hoja del .ods: filas de
// celdas ya como texto visible (el valor máquina cuando el formato
// lo declara: 120.5, 2026-12-26, TRUE…). Las filas vacías de relleno
// al final no se materializan; las interiores sí, hasta el límite.
type TablaODF struct {
	Nombre string
	Filas  [][]string
}

// DocumentoODF es el resultado de leer un .odt/.ods. Texto es la
// vista plana en orden de aparición (títulos con «#», viñetas con
// «- », filas separadas por tabulador y, en .ods, cada hoja
// precedida por «[hoja Nombre]»); Parrafos trae los párrafos del
// .odt sin marca (en .ods queda vacío) y Tablas la estructura.
type DocumentoODF struct {
	Tipo     TipoODF
	Texto    string
	Parrafos []string
	Tablas   []TablaODF
	// Truncado declara que algún límite de contenido acotó el
	// resultado (filas/celdas/texto): lo devuelto es parcial y el
	// llamador no debe presentarlo como el documento entero.
	Truncado bool
}

// limitesODF acota memoria y trabajo. Los de contenedor son error
// duro; los de contenido truncan con declaración.
type limitesODF struct {
	maxPaqueteBytes    int64
	maxEntradas        int
	maxEntradaBytes    int64
	maxDescomprimido   int64
	maxContentXMLBytes int64
	maxTablas          int
	maxFilasPorTabla   int
	maxColumnas        int
	maxCeldas          int
	maxParrafos        int
	maxTextoBytes      int
	maxCeldaBytes      int
}

func limitesODFDefecto() limitesODF {
	return limitesODF{
		maxPaqueteBytes:    32 << 20,
		maxEntradas:        1024,
		maxEntradaBytes:    32 << 20,
		maxDescomprimido:   64 << 20,
		maxContentXMLBytes: 32 << 20,
		maxTablas:          256,
		maxFilasPorTabla:   100_000,
		maxColumnas:        1024,
		maxCeldas:          1_000_000,
		maxParrafos:        200_000,
		maxTextoBytes:      8 << 20,
		maxCeldaBytes:      1 << 20,
	}
}

// LeerODF lee un .odt o un .ods según la extensión del nombre. Otra
// extensión es error: el tipo no se adivina, porque un .ods
// renombrado a .odt debe declararse, no leerse como si nada.
func LeerODF(nombre string, datos []byte) (*DocumentoODF, error) {
	n := strings.ToLower(strings.TrimSpace(nombre))
	switch {
	case strings.HasSuffix(n, ".odt"):
		return LeerODT(datos)
	case strings.HasSuffix(n, ".ods"):
		return LeerODS(datos)
	default:
		return nil, fmt.Errorf("%w: %q no es .odt ni .ods", ErrODFInvalido, nombre)
	}
}

// LeerODT lee un documento de texto OpenDocument.
func LeerODT(datos []byte) (*DocumentoODF, error) {
	return leerODF(ODFTexto, datos, limitesODFDefecto())
}

// LeerODS lee una hoja de cálculo OpenDocument.
func LeerODS(datos []byte) (*DocumentoODF, error) {
	return leerODF(ODFHoja, datos, limitesODFDefecto())
}

func leerODF(tipo TipoODF, datos []byte, lim limitesODF) (*DocumentoODF, error) {
	if len(datos) == 0 {
		return nil, fmt.Errorf("%w: el archivo llegó vacío", ErrODFInvalido)
	}
	if int64(len(datos)) > lim.maxPaqueteBytes {
		return nil, fmt.Errorf("%w: paquete de %d bytes (máximo %d)", ErrODFLimite, len(datos), lim.maxPaqueteBytes)
	}
	zr, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return nil, fmt.Errorf("%w: no es un contenedor ZIP legible: %v", ErrODFInvalido, err)
	}
	if len(zr.File) > lim.maxEntradas {
		return nil, fmt.Errorf("%w: %d entradas en el ZIP (máximo %d)", ErrODFLimite, len(zr.File), lim.maxEntradas)
	}
	var contentXML, mimetype *zip.File
	vistas := make(map[string]bool, len(zr.File))
	var totalDescomprimido int64
	for _, f := range zr.File {
		if err := validarEntradaZIP(f.Name); err != nil {
			return nil, err
		}
		if vistas[f.Name] {
			return nil, fmt.Errorf("%w: entrada duplicada %q en el ZIP", ErrODFInvalido, f.Name)
		}
		vistas[f.Name] = true
		if f.Mode()&fs.ModeSymlink != 0 {
			return nil, fmt.Errorf("%w: entrada %q es un enlace simbólico", ErrODFInvalido, f.Name)
		}
		if f.Flags&0x1 != 0 {
			return nil, fmt.Errorf("%w: entrada %q está cifrada", ErrODFInvalido, f.Name)
		}
		if f.UncompressedSize64 > uint64(lim.maxEntradaBytes) {
			return nil, fmt.Errorf("%w: entrada %q descomprime a %d bytes (máximo %d)", ErrODFLimite, f.Name, f.UncompressedSize64, lim.maxEntradaBytes)
		}
		totalDescomprimido += int64(f.UncompressedSize64)
		if totalDescomprimido > lim.maxDescomprimido {
			return nil, fmt.Errorf("%w: el paquete descomprime a más de %d bytes", ErrODFLimite, lim.maxDescomprimido)
		}
		switch f.Name {
		case "content.xml":
			contentXML = f
		case "mimetype":
			mimetype = f
		}
	}
	if contentXML == nil {
		return nil, fmt.Errorf("%w: falta content.xml, no parece un .%s", ErrODFInvalido, tipo)
	}
	// El mimetype es obligatorio en el estándar, pero hay
	// generadores que lo omiten: si viene, manda; si no viene, el
	// cuerpo del content.xml decide y debe coincidir igual.
	if mimetype != nil {
		mt, err := leerEntradaZIP(mimetype, 1024)
		if err != nil {
			return nil, err
		}
		if got := strings.TrimSpace(string(mt)); got != tipo.mimetype() {
			return nil, fmt.Errorf("%w: el mimetype %q no corresponde a un .%s", ErrODFInvalido, got, tipo)
		}
	}
	contenido, err := leerEntradaZIP(contentXML, lim.maxContentXMLBytes)
	if err != nil {
		return nil, err
	}
	return parsearContentXML(tipo, contenido, lim)
}

// validarEntradaZIP rechaza nombres que podrían salir del paquete
// si algún día se extrajeran a disco: absolutos, con «..», con
// barra invertida o unidad de Windows, vacíos o con NUL. Aquí nunca
// se extrae a disco, pero el rechazo es la misma defensa en
// profundidad que pide el resto de la casa.
func validarEntradaZIP(nombre string) error {
	if nombre == "" || strings.ContainsRune(nombre, '\x00') ||
		strings.HasPrefix(nombre, "/") || strings.Contains(nombre, "\\") {
		return fmt.Errorf("%w: nombre de entrada inseguro %q", ErrODFInvalido, nombre)
	}
	if len(nombre) >= 2 && nombre[1] == ':' {
		return fmt.Errorf("%w: nombre de entrada inseguro %q", ErrODFInvalido, nombre)
	}
	for _, parte := range strings.Split(nombre, "/") {
		if parte == ".." {
			return fmt.Errorf("%w: entrada %q intenta salir del paquete", ErrODFInvalido, nombre)
		}
	}
	return nil
}

// leerEntradaZIP lee una entrada con tope real de bytes leídos (no
// solo el declarado en la cabecera, que podría mentir).
func leerEntradaZIP(f *zip.File, max int64) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("%w: no pude abrir %q: %v", ErrODFInvalido, f.Name, err)
	}
	defer rc.Close()
	datos, err := io.ReadAll(io.LimitReader(rc, max+1))
	if err != nil {
		return nil, fmt.Errorf("%w: no pude leer %q: %v", ErrODFInvalido, f.Name, err)
	}
	if int64(len(datos)) > max {
		return nil, fmt.Errorf("%w: %q supera %d bytes descomprimida", ErrODFLimite, f.Name, max)
	}
	return datos, nil
}

// --- análisis de content.xml -------------------------------------

type celdaODF struct {
	texto     strings.Builder
	repite    int64
	tipoValor string
	valor     string
}

type tablaODFEnCurso struct {
	nombre     string
	filas      [][]string
	fila       []string
	filaActiva bool
	filaRepite int64
	hueco      int64 // filas vacías pendientes: solo cuentan si sigue dato
	celda      *celdaODF
}

type parserODF struct {
	tipo TipoODF
	lim  limitesODF
	doc  *DocumentoODF

	lineas     []string
	textoBytes int
	celdas     int

	vioRaiz, raizCerrada bool
	vioCuerpo, vioTipo   bool
	omitir               int // dentro de annotation/tracked-changes
	tablas               []*tablaODFEnCurso
	tablasIgnoradas      int // tablas anidadas dentro de una celda .ods
	listaProfundidad     int
	itemProfundidad      int

	para            *strings.Builder
	paraProfundidad int
	paraNivel       int // 0 párrafo, 1-6 título
	paraVineta      bool
}

func parsearContentXML(tipo TipoODF, contenido []byte, lim limitesODF) (*DocumentoODF, error) {
	p := &parserODF{tipo: tipo, lim: lim, doc: &DocumentoODF{Tipo: tipo}}
	dec := xml.NewDecoder(bytes.NewReader(contenido))
	dec.CharsetReader = charsetODF
	dec.Entity = map[string]string{
		"nbsp": "\u00a0", "copy": "©", "reg": "®", "deg": "°",
		"plusmn": "±", "middot": "·", "laquo": "«", "raquo": "»",
		"iexcl": "¡", "iquest": "¿", "hellip": "…", "mdash": "—",
		"ndash": "–", "lsquo": "‘", "rsquo": "’", "ldquo": "“",
		"rdquo": "”",
	}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: content.xml ilegible: %v", ErrODFInvalido, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if err := p.inicio(t); err != nil {
				return nil, err
			}
		case xml.EndElement:
			p.fin(t)
		case xml.CharData:
			if p.para != nil && p.omitir == 0 {
				p.escribirEnParrafo(string(t))
			} else if !p.vioRaiz && strings.TrimSpace(string(t)) != "" {
				return nil, fmt.Errorf("%w: texto antes de la raíz de content.xml", ErrODFInvalido)
			}
		}
	}
	if !p.vioRaiz || !p.vioCuerpo || !p.vioTipo {
		return nil, fmt.Errorf("%w: content.xml sin cuerpo de .%s reconocible", ErrODFInvalido, tipo)
	}
	p.cerrarParrafo()
	for len(p.tablas) > 0 {
		p.cerrarTabla()
	}
	p.doc.Texto = strings.Join(p.lineas, "\n")
	return p.doc, nil
}

func (p *parserODF) inicio(t xml.StartElement) error {
	nombre := t.Name.Local
	if !p.vioRaiz {
		if nombre != "document-content" {
			return fmt.Errorf("%w: la raíz de content.xml es %q, no document-content", ErrODFInvalido, nombre)
		}
		p.vioRaiz = true
		return nil
	}
	if p.raizCerrada {
		return fmt.Errorf("%w: contenido tras cerrar document-content", ErrODFInvalido)
	}
	switch nombre {
	case "body":
		p.vioCuerpo = true
	case "text", "spreadsheet", "presentation", "drawing", "chart", "image", "database":
		if p.vioCuerpo && !p.vioTipo {
			esperado := "text"
			if p.tipo == ODFHoja {
				esperado = "spreadsheet"
			}
			if nombre != esperado {
				return fmt.Errorf("%w: el cuerpo es office:%s y no corresponde a un .%s", ErrODFInvalido, nombre, p.tipo)
			}
			p.vioTipo = true
		}
	case "annotation", "tracked-changes":
		p.omitir++
	case "list":
		if p.omitir == 0 {
			p.listaProfundidad++
		}
	case "list-item":
		if p.omitir == 0 && p.listaProfundidad > 0 {
			p.itemProfundidad++
		}
	case "table":
		if p.omitir == 0 {
			p.abrirTabla(t)
		}
	case "table-row":
		if p.omitir == 0 && p.tablasIgnoradas == 0 && len(p.tablas) > 0 {
			tb := p.tablas[len(p.tablas)-1]
			p.cerrarFila(tb)
			tb.filaActiva = true
			tb.filaRepite = repiteAttr(t, "number-rows-repeated")
		}
	case "table-cell", "covered-table-cell":
		if p.omitir == 0 && p.tablasIgnoradas == 0 && len(p.tablas) > 0 {
			tb := p.tablas[len(p.tablas)-1]
			if !tb.filaActiva {
				tb.filaActiva = true
				tb.filaRepite = 1
			}
			p.cerrarCelda(tb)
			celda := &celdaODF{
				repite:    repiteAttr(t, "number-columns-repeated"),
				tipoValor: attrODF(t, "value-type"),
			}
			for _, a := range []string{"value", "date-value", "time-value", "boolean-value"} {
				if celda.valor == "" {
					celda.valor = attrODF(t, a)
				}
			}
			if nombre == "covered-table-cell" {
				// Celda cubierta por una combinación: conserva la
				// columna como vacía, su texto no se duplica.
				celda.tipoValor = "covered"
			}
			tb.celda = celda
		}
	case "p", "h":
		if p.omitir == 0 {
			if p.para == nil {
				p.para = &strings.Builder{}
				p.paraProfundidad = 0
				p.paraNivel = 0
				p.paraVineta = p.itemProfundidad > 0
				if nombre == "h" {
					nivel, err := strconv.Atoi(attrODF(t, "outline-level"))
					if err != nil || nivel < 1 {
						nivel = 1
					}
					if nivel > 6 {
						nivel = 6
					}
					p.paraNivel = nivel
				}
			} else if p.para.Len() > 0 {
				p.escribirEnParrafo(" ")
			}
			p.paraProfundidad++
		}
	case "s":
		if p.para != nil && p.omitir == 0 {
			n, err := strconv.Atoi(attrODF(t, "c"))
			if err != nil || n < 1 {
				n = 1
			}
			if n > 1000 {
				n = 1000
			}
			p.escribirEnParrafo(strings.Repeat(" ", n))
		}
	case "tab":
		if p.para != nil && p.omitir == 0 {
			p.escribirEnParrafo("\t")
		}
	case "line-break":
		if p.para != nil && p.omitir == 0 {
			p.escribirEnParrafo(" ")
		}
	}
	return nil
}

func (p *parserODF) fin(t xml.EndElement) {
	switch t.Name.Local {
	case "document-content":
		p.raizCerrada = true
	case "annotation", "tracked-changes":
		if p.omitir > 0 {
			p.omitir--
		}
	case "list":
		if p.omitir == 0 && p.listaProfundidad > 0 {
			p.listaProfundidad--
		}
	case "list-item":
		if p.omitir == 0 && p.itemProfundidad > 0 {
			p.itemProfundidad--
		}
	case "p", "h":
		if p.para != nil && p.omitir == 0 {
			p.paraProfundidad--
			if p.paraProfundidad <= 0 {
				p.cerrarParrafo()
			}
		}
	case "table-cell", "covered-table-cell":
		if p.tablasIgnoradas == 0 && len(p.tablas) > 0 {
			p.cerrarCelda(p.tablas[len(p.tablas)-1])
		}
	case "table-row":
		if p.tablasIgnoradas == 0 && len(p.tablas) > 0 {
			p.cerrarFila(p.tablas[len(p.tablas)-1])
		}
	case "table":
		if p.omitir == 0 {
			if p.tablasIgnoradas > 0 {
				p.tablasIgnoradas--
			} else if len(p.tablas) > 0 {
				p.cerrarTabla()
			}
		}
	}
}

func (p *parserODF) escribirEnParrafo(s string) {
	// Tope por párrafo/celda: el exceso se declara truncado y no se
	// sigue acumulando memoria.
	if p.para.Len()+len(s) > p.lim.maxCeldaBytes {
		p.doc.Truncado = true
		restante := p.lim.maxCeldaBytes - p.para.Len()
		if restante > 0 {
			p.para.WriteString(s[:restante])
		}
		return
	}
	p.para.WriteString(s)
}

func (p *parserODF) cerrarParrafo() {
	if p.para == nil {
		return
	}
	texto := strings.Join(strings.Fields(p.para.String()), " ")
	nivel, vineta := p.paraNivel, p.paraVineta
	p.para = nil
	p.paraProfundidad = 0
	p.paraNivel, p.paraVineta = 0, false
	if texto == "" {
		return
	}
	// Dentro de una celda manda la celda, no la lista de párrafos.
	if len(p.tablas) > 0 {
		if tb := p.tablas[len(p.tablas)-1]; tb.celda != nil {
			if tb.celda.texto.Len() > 0 {
				tb.celda.texto.WriteByte(' ')
			}
			tb.celda.texto.WriteString(texto)
			return
		}
	}
	if p.tipo == ODFHoja {
		// Texto suelto de una hoja (formas, rótulos): va a la vista
		// plana, no inventa una fila.
		p.agregarLinea(texto)
		return
	}
	if len(p.doc.Parrafos) < p.lim.maxParrafos {
		p.doc.Parrafos = append(p.doc.Parrafos, texto)
	} else {
		p.doc.Truncado = true
	}
	switch {
	case nivel > 0:
		p.agregarLinea(strings.Repeat("#", nivel) + " " + texto)
	case vineta:
		p.agregarLinea("- " + texto)
	default:
		p.agregarLinea(texto)
	}
}

func (p *parserODF) agregarLinea(linea string) {
	if p.textoBytes+len(linea)+1 > p.lim.maxTextoBytes {
		p.doc.Truncado = true
		return
	}
	p.lineas = append(p.lineas, linea)
	p.textoBytes += len(linea) + 1
}

func (p *parserODF) abrirTabla(t xml.StartElement) {
	// En .ods una tabla dentro de una celda no es otra hoja: su
	// texto se funde en la celda que la contiene. En .odt sí es una
	// tabla propia, anidada o no.
	if p.tipo == ODFHoja && len(p.tablas) > 0 {
		p.tablasIgnoradas++
		return
	}
	if len(p.tablas) >= 64 {
		// Anidamiento absurdo: se funde el texto en la celda
		// exterior y se declara, en vez de crecer sin tope.
		p.tablasIgnoradas++
		p.doc.Truncado = true
		return
	}
	nombre := strings.TrimSpace(attrODF(t, "name"))
	if nombre == "" {
		if p.tipo == ODFHoja {
			nombre = fmt.Sprintf("Hoja %d", len(p.doc.Tablas)+len(p.tablas)+1)
		} else {
			nombre = fmt.Sprintf("Tabla %d", len(p.doc.Tablas)+len(p.tablas)+1)
		}
	}
	p.tablas = append(p.tablas, &tablaODFEnCurso{nombre: nombre})
	if p.tipo == ODFHoja {
		p.agregarLinea("[hoja " + nombre + "]")
	}
}

func (p *parserODF) cerrarTabla() {
	tb := p.tablas[len(p.tablas)-1]
	p.tablas = p.tablas[:len(p.tablas)-1]
	p.cerrarFila(tb)
	// El hueco final es relleno de la hoja, no filas del documento.
	if len(p.doc.Tablas) < p.lim.maxTablas {
		filas := tb.filas
		if filas == nil {
			filas = [][]string{}
		}
		p.doc.Tablas = append(p.doc.Tablas, TablaODF{Nombre: tb.nombre, Filas: filas})
	} else {
		p.doc.Truncado = true
	}
}

func (p *parserODF) cerrarCelda(tb *tablaODFEnCurso) {
	if tb.celda == nil {
		return
	}
	celda := tb.celda
	tb.celda = nil
	visible := strings.Join(strings.Fields(celda.texto.String()), " ")
	switch celda.tipoValor {
	case "covered":
		visible = ""
	case "float", "currency", "date", "time":
		if celda.valor != "" {
			visible = celda.valor
		}
	case "boolean":
		if celda.valor != "" {
			visible = strings.ToUpper(celda.valor)
		}
	case "percentage":
		if visible == "" && celda.valor != "" {
			if v, err := strconv.ParseFloat(celda.valor, 64); err == nil {
				visible = strconv.FormatFloat(v*100, 'g', -1, 64) + " %"
			}
		}
	default:
		if visible == "" && celda.valor != "" && celda.tipoValor != "" {
			visible = celda.valor
		}
	}
	if len(tb.fila) > p.lim.maxColumnas {
		if visible != "" {
			p.doc.Truncado = true
		}
		return
	}
	repite := celda.repite
	// El relleno vacío repetido (LibreOffice declara miles de
	// columnas) no se materializa más allá del ancho útil; una
	// celda con dato repetida más allá del límite sí se declara.
	maximo := int64(p.lim.maxColumnas + 1 - len(tb.fila))
	if maximo < 1 {
		maximo = 1
	}
	if repite > maximo {
		if visible != "" {
			p.doc.Truncado = true
		}
		repite = maximo
	}
	for i := int64(0); i < repite; i++ {
		tb.fila = append(tb.fila, visible)
	}
}

func (p *parserODF) cerrarFila(tb *tablaODFEnCurso) {
	if !tb.filaActiva {
		return
	}
	tb.filaActiva = false
	p.cerrarCelda(tb)
	fila := tb.fila
	tb.fila = nil
	for len(fila) > 0 && fila[len(fila)-1] == "" {
		fila = fila[:len(fila)-1]
	}
	if len(fila) == 0 {
		tb.hueco += tb.filaRepite
		if tb.hueco > int64(p.lim.maxFilasPorTabla)+1 {
			tb.hueco = int64(p.lim.maxFilasPorTabla) + 1
		}
		tb.filaRepite = 1
		return
	}
	if len(fila) > p.lim.maxColumnas {
		fila = fila[:p.lim.maxColumnas]
		p.doc.Truncado = true
	}
	// Hueco interior: filas vacías reales antes del dato, acotadas.
	if tb.hueco > 0 {
		agregar := tb.hueco
		if restante := int64(p.lim.maxFilasPorTabla - len(tb.filas)); agregar > restante {
			agregar = restante
			p.doc.Truncado = true
		}
		for i := int64(0); i < agregar; i++ {
			tb.filas = append(tb.filas, []string{})
			p.agregarLinea("")
		}
		tb.hueco = 0
	}
	repite := tb.filaRepite
	tb.filaRepite = 1
	if restante := int64(p.lim.maxFilasPorTabla - len(tb.filas)); repite > restante {
		repite = restante
		p.doc.Truncado = true
	}
	if len(fila) > 0 {
		if restanteCeldas := int64(p.lim.maxCeldas - p.celdas); repite*int64(len(fila)) > restanteCeldas {
			repite = restanteCeldas / int64(len(fila))
			p.doc.Truncado = true
		}
	}
	for i := int64(0); i < repite; i++ {
		copia := make([]string, len(fila))
		copy(copia, fila)
		tb.filas = append(tb.filas, copia)
		p.celdas += len(fila)
		p.agregarLinea(strings.Join(fila, "\t"))
	}
}

func attrODF(t xml.StartElement, local string) string {
	for _, a := range t.Attr {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

func repiteAttr(t xml.StartElement, local string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(attrODF(t, local)), 10, 64)
	if err != nil || n < 1 {
		return 1
	}
	if n > 100_000_000 {
		return 100_000_000
	}
	return n
}

// charsetODF acepta UTF-8 (el del estándar) y Latin-1/Windows-1252
// de generadores viejos; otra codificación se declara en vez de
// entregar texto corrupto en silencio.
func charsetODF(charset string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(strings.TrimSpace(charset)) {
	case "utf-8", "utf8", "us-ascii", "ascii":
		return input, nil
	case "iso-8859-1", "iso8859-1", "latin1", "windows-1252":
		datos, err := io.ReadAll(io.LimitReader(input, (32<<20)+1))
		if err != nil {
			return nil, err
		}
		var b strings.Builder
		b.Grow(len(datos))
		for _, c := range datos {
			if c >= 0x80 && c <= 0x9f {
				b.WriteRune(windows1252[c-0x80])
			} else {
				b.WriteRune(rune(c))
			}
		}
		return strings.NewReader(b.String()), nil
	default:
		return nil, fmt.Errorf("%w: codificación %q no soportada en content.xml", ErrODFInvalido, charset)
	}
}

var windows1252 = []rune{
	'€', '\u0081', '‚', 'ƒ', '„', '…', '†', '‡',
	'ˆ', '‰', 'Š', '‹', 'Œ', '\u008d', 'Ž', '\u008f',
	'\u0090', '‘', '’', '“', '”', '•', '–', '—',
	'˜', '™', 'š', '›', 'œ', '\u009d', 'ž', 'Ÿ',
}
