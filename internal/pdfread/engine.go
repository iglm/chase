package pdfread

// Motor único de lectura PDF de Chase (ítem 4 de la Ola 1): este
// paquete es la única implementación que analiza objetos, expande
// flujos de objetos (ObjStm) y decodifica filtros con predictores.
// internal/documentos/pdf ya no duplica ese trabajo: su lectura de
// texto y su manipulación (unir/dividir/extraer) se apoyan en
// ParseRaw y en la extracción de este paquete, compartiendo los
// mismos Limits anti zip-bomb.

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// --- utilidades de diccionario sobre bytes ---

// dictValue devuelve el valor crudo de /Clave en un diccionario:
// diccionario <<...>> balanceado, arreglo [...] balanceado,
// referencia "n g R", nombre o número.
func dictValue(dict []byte, key string) ([]byte, bool) {
	needle := []byte("/" + key)
	for from := 0; ; {
		j := bytes.Index(dict[from:], needle)
		if j < 0 {
			return nil, false
		}
		p := from + j + len(needle)
		if p < len(dict) && isNameChar(dict[p]) {
			from = p // era /ClaveX, no /Clave
			continue
		}
		rest := bytes.TrimLeft(dict[p:], " \t\r\n\f\x00")
		switch {
		case bytes.HasPrefix(rest, []byte("<<")):
			return balancedBytes(rest, "<<", ">>"), true
		case bytes.HasPrefix(rest, []byte("[")):
			return balancedBytes(rest, "[", "]"), true
		default:
			if m := refRe.FindSubmatch(rest); m != nil && bytes.HasPrefix(rest, m[1]) {
				return m[0], true
			}
			fields := bytes.Fields(rest)
			if len(fields) == 0 {
				return nil, false
			}
			return fields[0], true
		}
	}
}

func balancedBytes(s []byte, open, close string) []byte {
	depth := 0
	for i := 0; i < len(s); {
		if bytes.HasPrefix(s[i:], []byte(open)) {
			depth++
			i += len(open)
			continue
		}
		if bytes.HasPrefix(s[i:], []byte(close)) {
			depth--
			i += len(close)
			if depth == 0 {
				return s[:i]
			}
			continue
		}
		i++
	}
	return s
}

func dictInt(dict []byte, key string) (int, bool) {
	v, ok := dictValue(dict, key)
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(string(bytes.TrimSpace(v)))
	return n, err == nil
}

func dictRef(dict []byte, key string) (int, bool) {
	v, ok := dictValue(dict, key)
	if !ok {
		return 0, false
	}
	m := refRe.FindSubmatch(v)
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(string(m[1]))
	return n, err == nil
}

func dictRefs(dict []byte, key string) []int {
	v, ok := dictValue(dict, key)
	if !ok {
		return nil
	}
	var out []int
	for _, m := range refRe.FindAllSubmatch(v, -1) {
		if n, err := strconv.Atoi(string(m[1])); err == nil {
			out = append(out, n)
		}
	}
	return out
}

var numRe = regexp.MustCompile(`[-+]?\d+(?:\.\d+)?`)

// dictNumbers extrae los números de un arreglo /Clave [a b c d].
func dictNumbers(dict []byte, key string) []float64 {
	v, ok := dictValue(dict, key)
	if !ok {
		return nil
	}
	var out []float64
	for _, m := range numRe.FindAll(v, -1) {
		if n, err := strconv.ParseFloat(string(m), 64); err == nil {
			out = append(out, n)
		}
	}
	return out
}

// --- decodificación de flujos: filtros + predictores, con límites ---

// filtersOf lista los filtros declarados en /Filter (nombre o arreglo).
func (o *object) filtersOf() []string {
	v, ok := dictValue(o.dict, "Filter")
	if !ok {
		return nil
	}
	var out []string
	for _, m := range regexp.MustCompile(`/([A-Za-z0-9]+)`).FindAllSubmatch(v, -1) {
		out = append(out, string(m[1]))
	}
	return out
}

// decodeParmsOf devuelve el diccionario /DecodeParms (o /DP) que
// corresponde al filtro i: puede ser un diccionario único o un
// arreglo de diccionarios/null alineado con /Filter.
func (o *object) decodeParmsOf(i int) []byte {
	v, ok := dictValue(o.dict, "DecodeParms")
	if !ok {
		v, ok = dictValue(o.dict, "DP")
		if !ok {
			return nil
		}
	}
	v = bytes.TrimSpace(v)
	if bytes.HasPrefix(v, []byte("<<")) {
		return v
	}
	if bytes.HasPrefix(v, []byte("[")) {
		// Elementos de primer nivel: <<...>> o null.
		rest := v[1:]
		idx := 0
		for len(rest) > 0 {
			rest = bytes.TrimLeft(rest, " \t\r\n\f\x00")
			if len(rest) == 0 || rest[0] == ']' {
				break
			}
			var elem []byte
			if bytes.HasPrefix(rest, []byte("<<")) {
				elem = balancedBytes(rest, "<<", ">>")
			} else {
				fields := bytes.Fields(rest)
				if len(fields) == 0 {
					break
				}
				elem = fields[0]
			}
			if idx == i {
				if bytes.HasPrefix(elem, []byte("<<")) {
					return elem
				}
				return nil
			}
			rest = rest[len(elem):]
			idx++
		}
	}
	return nil
}

// decode decodifica el flujo aplicando la cadena de filtros en
// orden. Cada etapa está acotada por Limits.MaxStreamBytes: superar
// el límite es error (ErrStreamTooLarge), nunca truncamiento mudo,
// para que una bomba de descompresión no pase por contenido válido.
func (o *object) decode(lim Limits) ([]byte, error) {
	if o.decDone {
		if o.decErr != nil {
			return nil, o.decErr
		}
		return o.decoded, nil
	}
	o.decDone = true
	dec, err := o.decodeUncached(lim)
	o.decoded, o.decErr = dec, err
	return dec, err
}

func (o *object) decodeUncached(lim Limits) ([]byte, error) {
	if !o.hasStrm {
		return nil, errors.New("pdfread: objeto sin flujo")
	}
	data := o.stream
	filters := o.filtersOf()
	if len(filters) == 0 {
		if len(data) > lim.MaxStreamBytes {
			return nil, fmt.Errorf("%w: flujo sin comprimir de %d bytes, límite %d", ErrStreamTooLarge, len(data), lim.MaxStreamBytes)
		}
		return data, nil
	}
	for i, f := range filters {
		var err error
		switch f {
		case "FlateDecode", "Fl":
			data, err = inflateBounded(data, lim.MaxStreamBytes)
			if err == nil {
				data, err = applyPredictor(o.decodeParmsOf(i), data, lim.MaxStreamBytes)
			}
		case "ASCIIHexDecode", "AHx":
			data, err = decodeASCIIHex(data, lim.MaxStreamBytes)
		case "ASCII85Decode", "A85":
			data, err = decodeASCII85(data, lim.MaxStreamBytes)
		case "RunLengthDecode", "RL":
			data, err = decodeRunLength(data, lim.MaxStreamBytes)
		default:
			return nil, fmt.Errorf("pdfread: filtro no soportado %s", f)
		}
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}

func inflateBounded(data []byte, max int) ([]byte, error) {
	r, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		// Algunos productores emiten DEFLATE crudo pese a la norma.
		r = flate.NewReader(bytes.NewReader(data))
	}
	defer r.Close()
	dec, err := io.ReadAll(io.LimitReader(r, int64(max)+1))
	if err != nil && len(dec) == 0 {
		return nil, err
	}
	if len(dec) > max {
		return nil, fmt.Errorf("%w: flujo FlateDecode supera %d bytes descomprimidos", ErrStreamTooLarge, max)
	}
	return dec, nil
}

// applyPredictor revierte el predictor declarado en DecodeParms:
// 1 = ninguno, 2 = TIFF (cada componente suma el de la izquierda),
// 10–15 = PNG (byte de filtro 0–4 por fila; en PDF el algoritmo de
// decodificación es el mismo para 10–15, cambia solo la elección
// del codificador). Parámetros fuera de rango o filas truncadas son
// error, no salida parcial.
func applyPredictor(parms, data []byte, maxOut int) ([]byte, error) {
	if parms == nil {
		return data, nil
	}
	pred, ok := dictInt(parms, "Predictor")
	if !ok || pred <= 1 {
		return data, nil
	}
	columns, _ := dictInt(parms, "Columns")
	if columns <= 0 {
		columns = 1
	}
	colors, _ := dictInt(parms, "Colors")
	if colors <= 0 {
		colors = 1
	}
	bpc, _ := dictInt(parms, "BitsPerComponent")
	if bpc <= 0 {
		bpc = 8
	}
	if columns > 1_000_000 || colors > 32 || (bpc != 1 && bpc != 2 && bpc != 4 && bpc != 8 && bpc != 16) {
		return nil, fmt.Errorf("pdfread: parámetros de predictor fuera de rango (Columns=%d Colors=%d BitsPerComponent=%d)", columns, colors, bpc)
	}
	rowSize := (colors*columns*bpc + 7) / 8
	bpp := (colors*bpc + 7) / 8
	if bpp < 1 {
		bpp = 1
	}
	if pred == 2 {
		if len(data)%rowSize != 0 {
			return nil, fmt.Errorf("pdfread: predictor TIFF con fila truncada (%d bytes, fila de %d)", len(data), rowSize)
		}
		if len(data) > maxOut {
			return nil, fmt.Errorf("%w: predictor TIFF supera %d bytes", ErrStreamTooLarge, maxOut)
		}
		out := make([]byte, len(data))
		copy(out, data)
		for f := 0; f+rowSize <= len(out); f += rowSize {
			for i := bpp; i < rowSize; i++ {
				out[f+i] += out[f+i-bpp]
			}
		}
		return out, nil
	}
	if pred < 10 || pred > 15 {
		return nil, fmt.Errorf("pdfread: predictor %d no soportado", pred)
	}
	stride := rowSize + 1
	if len(data)%stride != 0 {
		return nil, fmt.Errorf("pdfread: predictor PNG con fila truncada (%d bytes, fila de %d+1)", len(data), rowSize)
	}
	rows := len(data) / stride
	if rows > 0 && rowSize > maxOut/rows {
		return nil, fmt.Errorf("%w: predictor PNG supera %d bytes", ErrStreamTooLarge, maxOut)
	}
	out := make([]byte, 0, rows*rowSize)
	var prev []byte
	for pos := 0; pos < len(data); pos += stride {
		filter := data[pos]
		if filter > 4 {
			return nil, fmt.Errorf("pdfread: filtro PNG %d desconocido", filter)
		}
		row := make([]byte, rowSize)
		copy(row, data[pos+1:pos+stride])
		for i := 0; i < rowSize; i++ {
			var left, up, diag byte
			if i >= bpp {
				left = row[i-bpp]
			}
			if prev != nil {
				up = prev[i]
				if i >= bpp {
					diag = prev[i-bpp]
				}
			}
			switch filter {
			case 0:
			case 1:
				row[i] += left
			case 2:
				row[i] += up
			case 3:
				row[i] += byte((int(left) + int(up)) / 2)
			case 4:
				row[i] += paeth(left, up, diag)
			}
		}
		out = append(out, row...)
		prev = row
	}
	return out, nil
}

func paeth(a, b, c byte) byte {
	p := int(a) + int(b) - int(c)
	pa, pb, pc := absInt(p-int(a)), absInt(p-int(b)), absInt(p-int(c))
	if pa <= pb && pa <= pc {
		return a
	}
	if pb <= pc {
		return b
	}
	return c
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func decodeASCIIHex(data []byte, maxOut int) ([]byte, error) {
	var digits []byte
	for _, c := range data {
		if c == '>' {
			break
		}
		if isHexDigit(c) {
			digits = append(digits, c)
			if len(digits)/2 > maxOut {
				return nil, fmt.Errorf("%w: ASCIIHex supera %d bytes", ErrStreamTooLarge, maxOut)
			}
		} else if !isWS(c) {
			return nil, fmt.Errorf("pdfread: byte %q inválido en ASCIIHex", c)
		}
	}
	if len(digits)%2 == 1 {
		digits = append(digits, '0')
	}
	out := make([]byte, len(digits)/2)
	for i := range out {
		out[i] = hexVal(digits[2*i])<<4 | hexVal(digits[2*i+1])
	}
	return out, nil
}

func decodeASCII85(data []byte, maxOut int) ([]byte, error) {
	var out []byte
	var group []byte
	flush := func(final bool) error {
		if len(group) == 0 {
			return nil
		}
		n := len(group)
		if final && n == 1 {
			return errors.New("pdfread: grupo ASCII85 final de un solo carácter")
		}
		for len(group) < 5 {
			group = append(group, 'u')
		}
		var v uint32
		for _, g := range group {
			if g < '!' || g > 'u' {
				return fmt.Errorf("pdfread: byte %q inválido en ASCII85", g)
			}
			v = v*85 + uint32(g-'!')
		}
		b4 := []byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}
		if final {
			b4 = b4[:n-1]
		}
		out = append(out, b4...)
		if len(out) > maxOut {
			return fmt.Errorf("%w: ASCII85 supera %d bytes", ErrStreamTooLarge, maxOut)
		}
		group = group[:0]
		return nil
	}
	for i := 0; i < len(data); i++ {
		c := data[i]
		if c == '~' {
			break
		}
		if c == 'z' && len(group) == 0 {
			out = append(out, 0, 0, 0, 0)
			if len(out) > maxOut {
				return nil, fmt.Errorf("%w: ASCII85 supera %d bytes", ErrStreamTooLarge, maxOut)
			}
			continue
		}
		if isWS(c) {
			continue
		}
		group = append(group, c)
		if len(group) == 5 {
			if err := flush(false); err != nil {
				return nil, err
			}
		}
	}
	if err := flush(true); err != nil {
		return nil, err
	}
	return out, nil
}

func decodeRunLength(data []byte, maxOut int) ([]byte, error) {
	var out []byte
	for i := 0; i < len(data); {
		length := int(data[i])
		i++
		if length == 128 {
			break
		}
		if length < 128 {
			n := length + 1
			if n > len(data)-i {
				return nil, errors.New("pdfread: RunLength truncado")
			}
			out = append(out, data[i:i+n]...)
			i += n
		} else {
			if i >= len(data) {
				return nil, errors.New("pdfread: RunLength truncado")
			}
			for j := 0; j < 257-length; j++ {
				out = append(out, data[i])
			}
			i++
		}
		if len(out) > maxOut {
			return nil, fmt.Errorf("%w: RunLength supera %d bytes", ErrStreamTooLarge, maxOut)
		}
	}
	return out, nil
}

// --- expansión de flujos de objetos (ObjStm) ---

// expandObjectStreams decodifica cada /Type /ObjStm y registra los
// objetos que contiene (diccionarios de página, fuentes, catálogo…)
// en byNum, sin pisar objetos directos ya presentes: en una
// actualización incremental el objeto directo es el vigente. Todo
// está acotado por Limits: número de objetos, tamaño descomprimido
// y cabecera /N + /First validados antes de cortar.
func expandObjectStreams(uniq []*object, byNum map[int]*object, lim Limits) ([][]byte, error) {
	var decoded [][]byte
	for _, o := range uniq {
		if !o.hasStrm || !hasType(o.dict, "ObjStm") {
			continue
		}
		dec, err := o.decode(lim)
		if err != nil {
			continue // ObjStm ilegible: se declara por ausencia, no se inventa
		}
		n, okN := dictInt(o.dict, "N")
		first, okF := dictInt(o.dict, "First")
		if !okN || !okF || n < 0 || first < 0 || first > len(dec) {
			continue
		}
		if n > lim.MaxObjects {
			return decoded, fmt.Errorf("%w: ObjStm declara %d objetos, límite %d", ErrTooManyObjects, n, lim.MaxObjects)
		}
		fields := strings.Fields(string(dec[:first]))
		if len(fields) < 2*n {
			continue
		}
		decoded = append(decoded, dec)
		for i := 0; i < n; i++ {
			num, err1 := strconv.Atoi(fields[2*i])
			off, err2 := strconv.Atoi(fields[2*i+1])
			if err1 != nil || err2 != nil || num <= 0 || off < 0 {
				continue
			}
			start := first + off
			end := len(dec)
			if i+1 < n {
				if next, err := strconv.Atoi(fields[2*i+3]); err == nil && next >= off {
					end = first + next
				}
			}
			if start > len(dec) || end > len(dec) || end < start {
				continue
			}
			if _, exists := byNum[num]; exists {
				continue
			}
			if len(byNum) >= lim.MaxObjects {
				return decoded, fmt.Errorf("%w: más de %d objetos", ErrTooManyObjects, lim.MaxObjects)
			}
			body := make([]byte, end-start)
			copy(body, dec[start:end])
			byNum[num] = &object{num: num, offset: o.offset, dict: body, expanded: true}
		}
	}
	return decoded, nil
}

// --- API cruda compartida (manipulación en documentos/pdf) ---

// RawObject es un objeto PDF tal como lo ve el motor único: su
// diccionario (o cuerpo si no hay flujo), los bytes crudos del
// flujo aún codificados y si vino expandido de un ObjStm.
type RawObject struct {
	Num       int
	Dict      string
	Stream    []byte
	HasStream bool
	Expanded  bool
	obj       *object
}

// Decode decodifica el flujo con la cadena de filtros y predictores
// del motor, acotado por lim (cero = límites por defecto).
func (r *RawObject) Decode(lim Limits) ([]byte, error) {
	return r.obj.decode(lim.normalized())
}

// RawPage es una página resuelta del árbol /Pages con los valores
// heredados que la manipulación necesita reinyectar al copiarla.
type RawPage struct {
	Num       int
	Dict      string
	Resources string
	MediaBox  string
	Inherited map[string]string
}

// RawDocument es el grafo de objetos ya expandido (ObjStm incluidos)
// con las páginas en orden de lectura.
type RawDocument struct {
	Objects   map[int]*RawObject
	Pages     []RawPage
	Encrypted bool
}

// ParseRaw analiza el PDF con el motor único sin extraer texto: es
// la base de unir/dividir/extraer páginas en documentos/pdf, para
// que exista un solo analizador y una sola decodificación.
func ParseRaw(data []byte, lim Limits) (*RawDocument, error) {
	lim = lim.normalized()
	if int64(len(data)) > lim.MaxFileBytes {
		return nil, fmt.Errorf("%w: %d bytes, límite %d", ErrTooLarge, len(data), lim.MaxFileBytes)
	}
	head := data
	if len(head) > 1024 {
		head = head[:1024]
	}
	if !bytes.Contains(head, []byte("%PDF-")) {
		return nil, ErrNotPDF
	}
	objs, err := parseObjects(data, lim)
	if err != nil {
		return nil, err
	}
	byNum := make(map[int]*object, len(objs))
	for _, o := range objs {
		byNum[o.num] = o
	}
	uniq := sortedObjects(byNum)
	if detectEncrypted(data, uniq) {
		return &RawDocument{Encrypted: true}, ErrEncrypted
	}
	if _, err := expandObjectStreams(uniq, byNum, lim); err != nil {
		return nil, err
	}
	uniq = sortedObjects(byNum)
	rd := &RawDocument{Objects: make(map[int]*RawObject, len(byNum))}
	for num, o := range byNum {
		rd.Objects[num] = &RawObject{
			Num: num, Dict: string(o.dict), Stream: o.stream,
			HasStream: o.hasStrm, Expanded: o.expanded, obj: o,
		}
	}
	rd.Pages = resolveRawPages(uniq, byNum)
	if len(rd.Pages) == 0 {
		return nil, errors.New("pdfread: no se encontraron páginas")
	}
	if len(rd.Pages) > lim.MaxPages {
		return nil, fmt.Errorf("%w: %d páginas, límite %d", ErrTooManyPages, len(rd.Pages), lim.MaxPages)
	}
	return rd, nil
}

func sortedObjects(byNum map[int]*object) []*object {
	uniq := make([]*object, 0, len(byNum))
	for _, o := range byNum {
		uniq = append(uniq, o)
	}
	sort.Slice(uniq, func(i, j int) bool {
		if uniq[i].offset != uniq[j].offset {
			return uniq[i].offset < uniq[j].offset
		}
		return uniq[i].num < uniq[j].num
	})
	return uniq
}

// resolveRawPages camina catálogo → /Pages → Kids heredando
// Resources/MediaBox/CropBox/Rotate; una página repetida en Kids
// aparece repetida (extraer [2,2]), un nodo interno repetido no se
// recorre dos veces. Sin árbol utilizable, respaldo por objetos
// /Type /Page en orden de número.
func resolveRawPages(uniq []*object, byNum map[int]*object) []RawPage {
	var pages []RawPage
	var walk func(num int, inherited map[string]string, seen map[int]bool, depth int)
	walk = func(num int, inherited map[string]string, seen map[int]bool, depth int) {
		o, ok := byNum[num]
		if !ok || depth > 64 {
			return
		}
		kids := dictRefs(o.dict, "Kids")
		isLeaf := len(kids) == 0 || hasType(o.dict, "Page")
		if !isLeaf {
			if seen[num] {
				return
			}
			seen[num] = true
		}
		h := make(map[string]string, len(inherited)+4)
		for k, v := range inherited {
			h[k] = v
		}
		for _, key := range []string{"Resources", "MediaBox", "CropBox", "Rotate"} {
			if val, ok := dictValue(o.dict, key); ok {
				h[key] = string(val)
			}
		}
		if isLeaf {
			pages = append(pages, RawPage{
				Num: num, Dict: string(o.dict),
				Resources: h["Resources"], MediaBox: h["MediaBox"],
				Inherited: h,
			})
			return
		}
		for _, k := range kids {
			walk(k, h, seen, depth+1)
		}
	}
	for _, o := range uniq {
		if hasType(o.dict, "Catalog") {
			if root, ok := dictRef(o.dict, "Pages"); ok {
				walk(root, map[string]string{}, map[int]bool{}, 0)
			}
			break
		}
	}
	if len(pages) == 0 {
		var nums []int
		for num, o := range byNum {
			if hasType(o.dict, "Page") {
				nums = append(nums, num)
			}
		}
		sort.Ints(nums)
		for _, num := range nums {
			pages = append(pages, RawPage{
				Num: num, Dict: string(byNum[num].dict),
				Inherited: map[string]string{},
			})
		}
	}
	return pages
}

// detectEncrypted solo marca cifrado si /Encrypt aparece donde la
// norma lo pone: el diccionario trailer o el diccionario del flujo
// XRef. Un texto de página que mencione la palabra no bloquea.
func detectEncrypted(data []byte, uniq []*object) bool {
	for _, o := range uniq {
		if hasType(o.dict, "XRef") && bytes.Contains(o.dict, []byte("/Encrypt")) {
			return true
		}
	}
	for from := 0; ; {
		j := bytes.Index(data[from:], []byte("trailer"))
		if j < 0 {
			return false
		}
		seg := data[from+j:]
		if k := bytes.Index(seg, []byte("startxref")); k >= 0 {
			seg = seg[:k]
		}
		if bytes.Contains(seg, []byte("/Encrypt")) {
			return true
		}
		from += j + len("trailer")
	}
}
