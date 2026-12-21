// Paquete office: subconjuntos .xlsx, .docx y .pptx con solo
// biblioteca estándar (archive/zip + encoding/xml). Capacidades
// 5, 7 y 8 de la oleada 2. Sin dependencias: excelize no se
// verificó en esta corrida, así que alcance stdlib declarado.
package office

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Formula es una celda de fórmula al escribir (sin valor cacheado:
// Excel/LibreOffice la calcula al abrir). Al leer, una celda con
// fórmula devuelve su valor cacheado si el archivo lo trae, y la
// fórmula se consulta con FormulasExcel.
type Formula string

type HojaExcel struct {
	Nombre string
	// Filas de celdas: string, float64/int, bool, time.Time,
	// Formula o nil (vacía).
	Filas               [][]any
	AnchosColumna       []float64
	EncabezadoNegrita   bool
	CongelarPrimeraFila bool
}

type LibroExcel struct {
	Hojas []HojaExcel
}

// ---------- escritura ----------

func EscribirExcel(w io.Writer, libro LibroExcel) error {
	if len(libro.Hojas) == 0 {
		return fmt.Errorf("xlsx: el libro no tiene hojas")
	}
	zw := zip.NewWriter(w)
	// Cadenas compartidas.
	indiceCadena := map[string]int{}
	var cadenas []string
	totalCadenas := 0
	for _, h := range libro.Hojas {
		if err := validarNombreHoja(h.Nombre); err != nil {
			return err
		}
		for _, fila := range h.Filas {
			for _, c := range fila {
				if s, ok := c.(string); ok {
					totalCadenas++
					if _, existe := indiceCadena[s]; !existe {
						indiceCadena[s] = len(cadenas)
						cadenas = append(cadenas, s)
					}
				}
			}
		}
	}
	var tipos strings.Builder
	tipos.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
		`<Override PartName="/xl/sharedStrings.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sharedStrings+xml"/>` +
		`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>`)
	for i := range libro.Hojas {
		fmt.Fprintf(&tipos, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, i+1)
	}
	tipos.WriteString(`</Types>`)
	escribirZip := func(nombre, contenido string) error {
		f, err := zw.Create(nombre)
		if err != nil {
			return err
		}
		_, err = io.WriteString(f, contenido)
		return err
	}
	if err := escribirZip("[Content_Types].xml", tipos.String()); err != nil {
		return err
	}
	if err := escribirZip("_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`+
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`); err != nil {
		return err
	}
	var wb, wbRels strings.Builder
	wb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`)
	wbRels.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for i, h := range libro.Hojas {
		fmt.Fprintf(&wb, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, escaparXML(h.Nombre), i+1, i+1)
		fmt.Fprintf(&wbRels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, i+1, i+1)
	}
	fmt.Fprintf(&wbRels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/sharedStrings" Target="sharedStrings.xml"/>`, len(libro.Hojas)+1)
	fmt.Fprintf(&wbRels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>`, len(libro.Hojas)+2)
	wb.WriteString(`</sheets></workbook>`)
	wbRels.WriteString(`</Relationships>`)
	if err := escribirZip("xl/workbook.xml", wb.String()); err != nil {
		return err
	}
	if err := escribirZip("xl/_rels/workbook.xml.rels", wbRels.String()); err != nil {
		return err
	}
	// Estilos: 0 normal, 1 fecha, 2 encabezado negrita con fondo.
	if err := escribirZip("xl/styles.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+
		`<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`+
		`<numFmts count="1"><numFmt numFmtId="164" formatCode="yyyy-mm-dd hh:mm"/></numFmts>`+
		`<fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts>`+
		`<fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill>`+
		`<fill><patternFill patternType="solid"><fgColor rgb="FFD9E2F3"/></patternFill></fill></fills>`+
		`<borders count="1"><border/></borders>`+
		`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>`+
		`<cellXfs count="3">`+
		`<xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>`+
		`<xf numFmtId="164" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/>`+
		`<xf numFmtId="0" fontId="1" fillId="2" borderId="0" xfId="0" applyFont="1" applyFill="1"/>`+
		`</cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`); err != nil {
		return err
	}
	var ss strings.Builder
	fmt.Fprintf(&ss, `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="%d" uniqueCount="%d">`, totalCadenas, len(cadenas))
	for _, s := range cadenas {
		fmt.Fprintf(&ss, `<si><t xml:space="preserve">%s</t></si>`, escaparXML(s))
	}
	ss.WriteString(`</sst>`)
	if err := escribirZip("xl/sharedStrings.xml", ss.String()); err != nil {
		return err
	}
	for i, h := range libro.Hojas {
		if err := escribirZip(fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1), hojaAXML(h, indiceCadena)); err != nil {
			return err
		}
	}
	return zw.Close()
}

func hojaAXML(h HojaExcel, indiceCadena map[string]int) string {
	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`)
	if h.CongelarPrimeraFila {
		sb.WriteString(`<sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews>`)
	}
	if len(h.AnchosColumna) > 0 {
		sb.WriteString(`<cols>`)
		for i, a := range h.AnchosColumna {
			fmt.Fprintf(&sb, `<col min="%d" max="%d" width="%.1f" customWidth="1"/>`, i+1, i+1, a)
		}
		sb.WriteString(`</cols>`)
	}
	sb.WriteString(`<sheetData>`)
	maxCol := 0
	for r, fila := range h.Filas {
		fmt.Fprintf(&sb, `<row r="%d">`, r+1)
		for c, celda := range fila {
			if celda == nil {
				continue
			}
			if c+1 > maxCol {
				maxCol = c + 1
			}
			ref := refCelda(c, r)
			estilo := ""
			if r == 0 && h.EncabezadoNegrita {
				estilo = ` s="2"`
			}
			switch v := celda.(type) {
			case string:
				fmt.Fprintf(&sb, `<c r="%s" t="s"%s><v>%d</v></c>`, ref, estilo, indiceCadena[v])
			case bool:
				n := 0
				if v {
					n = 1
				}
				fmt.Fprintf(&sb, `<c r="%s" t="b"%s><v>%d</v></c>`, ref, estilo, n)
			case time.Time:
				fmt.Fprintf(&sb, `<c r="%s" s="1"><v>%f</v></c>`, ref, fechaAExcel(v))
			case Formula:
				fmt.Fprintf(&sb, `<c r="%s"%s><f>%s</f></c>`, ref, estilo, escaparXML(strings.TrimPrefix(string(v), "=")))
			default:
				if n, ok := aFloat(celda); ok {
					fmt.Fprintf(&sb, `<c r="%s"%s><v>%s</v></c>`, ref, estilo, strconv.FormatFloat(n, 'g', -1, 64))
				} else {
					fmt.Fprintf(&sb, `<c r="%s" t="inlineStr"%s><is><t>%s</t></is></c>`, ref, estilo, escaparXML(fmt.Sprint(celda)))
				}
			}
		}
		sb.WriteString(`</row>`)
	}
	sb.WriteString(`</sheetData>`)
	if h.EncabezadoNegrita && len(h.Filas) > 0 && maxCol > 0 {
		fmt.Fprintf(&sb, `<autoFilter ref="A1:%s1"/>`, nombreColumna(maxCol-1))
	}
	sb.WriteString(`</worksheet>`)
	return sb.String()
}

func validarNombreHoja(n string) error {
	if n == "" || len([]rune(n)) > 31 || strings.ContainsAny(n, `[]:*?/\`) {
		return fmt.Errorf("xlsx: nombre de hoja inválido %q", n)
	}
	return nil
}

func nombreColumna(c int) string {
	s := ""
	for c >= 0 {
		s = string(rune('A'+c%26)) + s
		c = c/26 - 1
	}
	return s
}

func refCelda(c, r int) string { return fmt.Sprintf("%s%d", nombreColumna(c), r+1) }

var reRefCelda = regexp.MustCompile(`^([A-Z]+)([0-9]+)$`)

func parsearRefCelda(ref string) (col, fila int, ok bool) {
	m := reRefCelda.FindStringSubmatch(strings.ToUpper(ref))
	if m == nil {
		return 0, 0, false
	}
	col = 0
	for _, r := range m[1] {
		col = col*26 + int(r-'A'+1)
	}
	fila, _ = strconv.Atoi(m[2])
	return col - 1, fila - 1, true
}

var epocaExcel = time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)

func fechaAExcel(t time.Time) float64 {
	return t.UTC().Sub(epocaExcel).Hours() / 24
}

func excelAFecha(n float64) time.Time {
	return epocaExcel.Add(time.Duration(n * 24 * float64(time.Hour)))
}

func aFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case int32:
		return float64(n), true
	case uint64:
		return float64(n), true
	}
	return 0, false
}

func escaparXML(s string) string {
	var sb strings.Builder
	xml.EscapeText(&sb, []byte(s))
	return sb.String()
}

// ---------- lectura ----------

func leerZip(datos []byte) (map[string][]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return nil, err
	}
	archivos := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		archivos[f.Name] = b
	}
	return archivos, nil
}

// relaciones parsea un .rels: Id -> Target normalizado contra base.
func relaciones(archivos map[string][]byte, rutaRels, base string) map[string]string {
	salida := map[string]string{}
	datos, ok := archivos[rutaRels]
	if !ok {
		return salida
	}
	dec := xml.NewDecoder(bytes.NewReader(datos))
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		if el, ok := tok.(xml.StartElement); ok && el.Name.Local == "Relationship" {
			var id, target string
			for _, a := range el.Attr {
				if a.Name.Local == "Id" {
					id = a.Value
				}
				if a.Name.Local == "Target" {
					target = a.Value
				}
			}
			salida[id] = normalizarRuta(base, target)
		}
	}
	return salida
}

func normalizarRuta(base, target string) string {
	if strings.HasPrefix(target, "/") {
		return strings.TrimPrefix(target, "/")
	}
	partes := strings.Split(base, "/")
	for _, p := range strings.Split(target, "/") {
		switch p {
		case "..":
			if len(partes) > 0 {
				partes = partes[:len(partes)-1]
			}
		case ".", "":
		default:
			partes = append(partes, p)
		}
	}
	return strings.Join(partes, "/")
}

// LeerExcel lee un .xlsx: valores tipados (string, float64, bool,
// time.Time para celdas con formato de fecha, nil vacía).
// Fuera de alcance: gráficos, imágenes, tablas dinámicas, formato
// condicional y .xls/.xlsb (capacidad 6, fuera en la evaluación).
func LeerExcel(datos []byte) (*LibroExcel, error) {
	archivos, err := leerZip(datos)
	if err != nil {
		return nil, fmt.Errorf("xlsx: %w", err)
	}
	wb, ok := archivos["xl/workbook.xml"]
	if !ok {
		return nil, fmt.Errorf("xlsx: falta xl/workbook.xml")
	}
	rels := relaciones(archivos, "xl/_rels/workbook.xml.rels", "xl")
	cadenas := leerCadenasCompartidas(archivos)
	estilosFecha := leerEstilosFecha(archivos)
	libro := &LibroExcel{}
	dec := xml.NewDecoder(bytes.NewReader(wb))
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		el, ok := tok.(xml.StartElement)
		if !ok || el.Name.Local != "sheet" {
			continue
		}
		var nombre, rid string
		for _, a := range el.Attr {
			if a.Name.Local == "name" {
				nombre = a.Value
			}
			if a.Name.Local == "id" {
				rid = a.Value
			}
		}
		ruta := rels[rid]
		hoja := HojaExcel{Nombre: nombre}
		if contenido, ok := archivos[ruta]; ok {
			hoja.Filas = leerHoja(contenido, cadenas, estilosFecha)
		}
		libro.Hojas = append(libro.Hojas, hoja)
	}
	if len(libro.Hojas) == 0 {
		return nil, fmt.Errorf("xlsx: sin hojas")
	}
	return libro, nil
}

// FormulasExcel devuelve hoja -> referencia -> fórmula (sin '=').
func FormulasExcel(datos []byte) (map[string]map[string]string, error) {
	archivos, err := leerZip(datos)
	if err != nil {
		return nil, err
	}
	rels := relaciones(archivos, "xl/_rels/workbook.xml.rels", "xl")
	salida := map[string]map[string]string{}
	dec := xml.NewDecoder(bytes.NewReader(archivos["xl/workbook.xml"]))
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		el, ok := tok.(xml.StartElement)
		if !ok || el.Name.Local != "sheet" {
			continue
		}
		var nombre, rid string
		for _, a := range el.Attr {
			if a.Name.Local == "name" {
				nombre = a.Value
			}
			if a.Name.Local == "id" {
				rid = a.Value
			}
		}
		formulas := map[string]string{}
		if contenido, ok := archivos[rels[rid]]; ok {
			d2 := xml.NewDecoder(bytes.NewReader(contenido))
			refActual := ""
			enF := false
			for {
				t2, err := d2.Token()
				if err != nil {
					break
				}
				switch t := t2.(type) {
				case xml.StartElement:
					if t.Name.Local == "c" {
						refActual = atributo(t, "r")
					}
					if t.Name.Local == "f" {
						enF = true
					}
				case xml.CharData:
					if enF && refActual != "" {
						formulas[refActual] += string(t)
					}
				case xml.EndElement:
					if t.Name.Local == "f" {
						enF = false
					}
				}
			}
		}
		salida[nombre] = formulas
	}
	return salida, nil
}

func atributo(el xml.StartElement, nombre string) string {
	for _, a := range el.Attr {
		if a.Name.Local == nombre {
			return a.Value
		}
	}
	return ""
}

func leerCadenasCompartidas(archivos map[string][]byte) []string {
	datos, ok := archivos["xl/sharedStrings.xml"]
	if !ok {
		return nil
	}
	var cadenas []string
	dec := xml.NewDecoder(bytes.NewReader(datos))
	enSI, enT := false, false
	var actual strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "si" {
				enSI = true
				actual.Reset()
			}
			if t.Name.Local == "t" && enSI {
				enT = true
			}
		case xml.CharData:
			if enT {
				actual.WriteString(string(t))
			}
		case xml.EndElement:
			if t.Name.Local == "t" {
				enT = false
			}
			if t.Name.Local == "si" {
				enSI = false
				cadenas = append(cadenas, actual.String())
			}
		}
	}
	return cadenas
}

var formatosFechaBuiltin = map[int]bool{
	14: true, 15: true, 16: true, 17: true, 18: true, 19: true,
	20: true, 21: true, 22: true, 27: true, 28: true, 29: true,
	30: true, 31: true, 32: true, 33: true, 34: true, 35: true,
	36: true, 45: true, 46: true, 47: true, 50: true, 57: true,
}

// leerEstilosFecha devuelve el conjunto de índices de estilo (s="N")
// cuyo formato numérico es de fecha/hora.
func leerEstilosFecha(archivos map[string][]byte) map[int]bool {
	salida := map[int]bool{}
	datos, ok := archivos["xl/styles.xml"]
	if !ok {
		return salida
	}
	personalizados := map[int]string{}
	var xfs []int // numFmtId por índice de cellXfs
	dec := xml.NewDecoder(bytes.NewReader(datos))
	enCellXfs := false
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "numFmt":
				id, _ := strconv.Atoi(atributo(t, "numFmtId"))
				personalizados[id] = atributo(t, "formatCode")
			case "cellXfs":
				enCellXfs = true
			case "xf":
				if enCellXfs {
					id, _ := strconv.Atoi(atributo(t, "numFmtId"))
					xfs = append(xfs, id)
				}
			}
		case xml.EndElement:
			if t.Name.Local == "cellXfs" {
				enCellXfs = false
			}
		}
	}
	for i, id := range xfs {
		if formatosFechaBuiltin[id] {
			salida[i] = true
			continue
		}
		if formato, ok := personalizados[id]; ok && esFormatoFecha(formato) {
			salida[i] = true
		}
	}
	return salida
}

func esFormatoFecha(formato string) bool {
	f := strings.ToLower(formato)
	// Quitar literales entre comillas y secciones [..].
	f = regexp.MustCompile(`"[^"]*"`).ReplaceAllString(f, "")
	f = regexp.MustCompile(`\[[^\]]*\]`).ReplaceAllString(f, "")
	return strings.ContainsAny(f, "yd") || strings.Contains(f, "h:") ||
		(strings.Contains(f, "m") && strings.Contains(f, "/"))
}

func leerHoja(contenido []byte, cadenas []string, estilosFecha map[int]bool) [][]any {
	celdas := map[[2]int]any{}
	maxFila, maxCol := -1, -1
	dec := xml.NewDecoder(bytes.NewReader(contenido))
	var ref, tipo string
	var estilo int
	enV, enT := false, false
	var valor strings.Builder
	guardar := func() {
		col, fila, ok := parsearRefCelda(ref)
		if !ok {
			return
		}
		texto := valor.String()
		var v any
		switch tipo {
		case "s":
			if idx, err := strconv.Atoi(strings.TrimSpace(texto)); err == nil && idx >= 0 && idx < len(cadenas) {
				v = cadenas[idx]
			}
		case "inlineStr", "str":
			v = texto
		case "b":
			v = texto == "1" || strings.EqualFold(texto, "true")
		case "e":
			v = nil
		default:
			if n, err := strconv.ParseFloat(strings.TrimSpace(texto), 64); err == nil {
				if estilosFecha[estilo] {
					v = excelAFecha(n)
				} else {
					v = n
				}
			}
		}
		if v != nil {
			celdas[[2]int{fila, col}] = v
			if fila > maxFila {
				maxFila = fila
			}
			if col > maxCol {
				maxCol = col
			}
		}
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "c":
				ref = atributo(t, "r")
				tipo = atributo(t, "t")
				estilo, _ = strconv.Atoi(atributo(t, "s"))
				valor.Reset()
			case "v":
				enV = true
				if tipo != "inlineStr" {
					valor.Reset()
				}
			case "t":
				enT = true
			}
		case xml.CharData:
			if enV || enT {
				valor.WriteString(string(t))
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "v":
				enV = false
			case "t":
				enT = false
			case "c":
				guardar()
			}
		}
	}
	if maxFila < 0 {
		return nil
	}
	filas := make([][]any, maxFila+1)
	for i := range filas {
		filas[i] = make([]any, maxCol+1)
	}
	// Orden estable no necesario: acceso directo por coordenada.
	claves := make([][2]int, 0, len(celdas))
	for k := range celdas {
		claves = append(claves, k)
	}
	sort.Slice(claves, func(i, j int) bool {
		if claves[i][0] != claves[j][0] {
			return claves[i][0] < claves[j][0]
		}
		return claves[i][1] < claves[j][1]
	})
	for _, k := range claves {
		filas[k[0]][k[1]] = celdas[k]
	}
	return filas
}
