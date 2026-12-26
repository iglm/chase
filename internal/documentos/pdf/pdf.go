// Paquete pdf: subconjunto de PDF con solo biblioteca estándar.
//
// Capacidades de la oleada 2 que cubre: 1 (extracción de texto),
// 2 (unir/dividir) y 3 (generación). Sin dependencias externas:
// las licencias de pdfcpu/gofpdf no se verificaron en esta corrida,
// así que se implementa el subconjunto stdlib y se declara el alcance.
//
// Alcance de lectura: PDF sin cifrar, objetos clásicos y flujos de
// objetos (ObjStm), filtros Flate/ASCIIHex/ASCII85/RunLength con
// predictores PNG/TIFF, fuentes simples WinAnsi y fuentes CID con
// ToUnicode (bfchar/bfrange). Fuera: PDF cifrado, texto como
// contornos vectoriales, OCR (eso es ocrparse sobre salida externa),
// y orden de lectura multicolumna fino (se sigue el orden del flujo
// de contenido, como hacen los extractores básicos).
package pdf

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	// ErrCifrado: el PDF está cifrado; no se intenta descifrar.
	ErrCifrado = errors.New("pdf: documento cifrado, fuera de alcance")
	// ErrNoPDF: la entrada no empieza como un PDF.
	ErrNoPDF = errors.New("pdf: la entrada no es un PDF")
)

type objeto struct {
	num       int
	dict      string // diccionario (o cuerpo completo si no hay flujo)
	flujo     []byte // bytes crudos del flujo, aún codificados
	hayFlujo  bool
	expandido bool // vino de un ObjStm
}

type documento struct {
	objetos map[int]*objeto
	paginas []*pagina
}

type pagina struct {
	num       int
	obj       *objeto
	recursos  string // valor crudo de /Resources (ref o dict), heredado si falta
	mediaBox  string
	heredados map[string]string
}

var reObj = regexp.MustCompile(`(?m)(?:^|\n)(\d+)[ \t]+(\d+)[ \t]+obj\b`)
var reRef = regexp.MustCompile(`(\d+)[ \t]+(\d+)[ \t]+R\b`)

func analizar(datos []byte) (*documento, error) {
	if !bytes.Contains(datos[:min(len(datos), 1024)], []byte("%PDF-")) {
		return nil, ErrNoPDF
	}
	if bytes.Contains(datos, []byte("/Encrypt")) {
		// Solo es cifrado si /Encrypt aparece en el trailer/diccionario
		// xref; un texto que mencione la palabra no debe bloquear.
		if bytes.Contains(datos, []byte("trailer")) || bytes.Contains(datos, []byte("/Type/XRef")) || bytes.Contains(datos, []byte("/Type /XRef")) {
			return nil, ErrCifrado
		}
	}
	d := &documento{objetos: map[int]*objeto{}}
	locs := reObj.FindAllSubmatchIndex(datos, -1)
	for i, loc := range locs {
		num, _ := strconv.Atoi(string(datos[loc[2]:loc[3]]))
		inicio := loc[1]
		fin := len(datos)
		if i+1 < len(locs) {
			fin = locs[i+1][0]
		}
		cuerpo := datos[inicio:fin]
		if idx := bytes.Index(cuerpo, []byte("endobj")); idx >= 0 {
			cuerpo = cuerpo[:idx]
		}
		o := &objeto{num: num}
		if idx := indiceFlujo(cuerpo); idx >= 0 {
			o.dict = string(cuerpo[:idx])
			resto := cuerpo[idx+len("stream"):]
			resto = bytes.TrimPrefix(resto, []byte("\r\n"))
			resto = bytes.TrimPrefix(resto, []byte("\n"))
			resto = bytes.TrimPrefix(resto, []byte("\r"))
			// /Length puede ser referencia indirecta (LibreOffice lo
			// hace): en ese caso manda la búsqueda de endstream.
			largo, ok := enteroEnDict(o.dict, "Length")
			if regexp.MustCompile(`/Length\s+\d+\s+\d+\s+R\b`).MatchString(o.dict) {
				ok = false
			}
			if ok && largo <= len(resto) {
				o.flujo = resto[:largo]
			} else if finFlujo := bytes.LastIndex(resto, []byte("endstream")); finFlujo >= 0 {
				o.flujo = bytes.TrimRight(resto[:finFlujo], "\r\n")
			} else {
				o.flujo = resto
			}
			o.hayFlujo = true
		} else {
			o.dict = string(cuerpo)
		}
		d.objetos[num] = o // la revisión más reciente gana
	}
	d.expandirObjStm()
	if err := d.resolverPaginas(); err != nil {
		return nil, err
	}
	return d, nil
}

func indiceFlujo(cuerpo []byte) int {
	// "stream" como palabra suelta, no dentro de "endstream".
	for desde := 0; ; {
		idx := bytes.Index(cuerpo[desde:], []byte("stream"))
		if idx < 0 {
			return -1
		}
		idx += desde
		if idx >= 3 && string(cuerpo[idx-3:idx]) == "end" {
			desde = idx + 6
			continue
		}
		return idx
	}
}

func (d *documento) expandirObjStm() {
	for _, o := range d.objetos {
		if !o.hayFlujo || !strings.Contains(o.dict, "/ObjStm") {
			continue
		}
		dec, err := decodificarFlujo(o)
		if err != nil {
			continue
		}
		n, _ := enteroEnDict(o.dict, "N")
		primero, _ := enteroEnDict(o.dict, "First")
		if primero > len(dec) {
			continue
		}
		campos := strings.Fields(string(dec[:primero]))
		for i := 0; i+1 < len(campos) && i/2 < n; i += 2 {
			num, err1 := strconv.Atoi(campos[i])
			desp, err2 := strconv.Atoi(campos[i+1])
			if err1 != nil || err2 != nil {
				continue
			}
			inicio := primero + desp
			fin := len(dec)
			if i+3 < len(campos) {
				if sig, err := strconv.Atoi(campos[i+3]); err == nil {
					fin = primero + sig
				}
			}
			if inicio < 0 || inicio > len(dec) || fin > len(dec) || fin < inicio {
				continue
			}
			if _, existe := d.objetos[num]; !existe {
				d.objetos[num] = &objeto{num: num, dict: string(dec[inicio:fin]), expandido: true}
			}
		}
	}
}

func (d *documento) resolverPaginas() error {
	// Catálogo -> /Pages -> árbol Kids, heredando Resources/MediaBox.
	var raiz int
	for num, o := range d.objetos {
		if tipoDe(o.dict) == "Catalog" {
			raiz = num
			break
		}
	}
	if raiz > 0 {
		if ref, ok := refEnDict(d.objetos[raiz].dict, "Pages"); ok {
			d.recorrer(ref, map[string]string{}, map[int]bool{})
		}
	}
	if len(d.paginas) == 0 {
		// Respaldo: objetos /Type /Page ordenados por número.
		var nums []int
		for num, o := range d.objetos {
			if tipoDe(o.dict) == "Page" {
				nums = append(nums, num)
			}
		}
		sort.Ints(nums)
		for _, num := range nums {
			d.paginas = append(d.paginas, &pagina{num: num, obj: d.objetos[num], heredados: map[string]string{}})
		}
	}
	if len(d.paginas) == 0 {
		return errors.New("pdf: no se encontraron páginas")
	}
	return nil
}

func (d *documento) recorrer(num int, heredados map[string]string, vistos map[int]bool) {
	o, ok := d.objetos[num]
	if !ok {
		return
	}
	// Solo los nodos internos se marcan: una página repetida en
	// Kids (extraer [2,2]) debe aparecer dos veces.
	esHoja := len(refsEnArreglo(o.dict, "Kids")) == 0 || tipoDe(o.dict) == "Page"
	if !esHoja {
		if vistos[num] {
			return
		}
		vistos[num] = true
	}
	h := map[string]string{}
	for k, v := range heredados {
		h[k] = v
	}
	for _, clave := range []string{"Resources", "MediaBox", "CropBox", "Rotate"} {
		if val, ok := valorEnDict(o.dict, clave); ok {
			h[clave] = val
		}
	}
	kids := refsEnArreglo(o.dict, "Kids")
	if len(kids) == 0 || tipoDe(o.dict) == "Page" {
		d.paginas = append(d.paginas, &pagina{num: num, obj: o, recursos: h["Resources"], mediaBox: h["MediaBox"], heredados: h})
		return
	}
	for _, k := range kids {
		d.recorrer(k, h, vistos)
	}
}

// --- utilidades de diccionario (texto, sin parser completo) ---

var reTipo = regexp.MustCompile(`/Type\s*/([A-Za-z]+)`)

func tipoDe(dict string) string {
	m := reTipo.FindStringSubmatch(dict)
	if m == nil {
		return ""
	}
	return m[1]
}

func enteroEnDict(dict, clave string) (int, bool) {
	re := regexp.MustCompile(`/` + clave + `\s+(\d+)`)
	m := re.FindStringSubmatch(dict)
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
}

func refEnDict(dict, clave string) (int, bool) {
	re := regexp.MustCompile(`/` + clave + `\s+(\d+)\s+\d+\s+R\b`)
	m := re.FindStringSubmatch(dict)
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
}

func refsEnArreglo(dict, clave string) []int {
	val, ok := valorEnDict(dict, clave)
	if !ok {
		return nil
	}
	var refs []int
	for _, m := range reRef.FindAllStringSubmatch(val, -1) {
		n, _ := strconv.Atoi(m[1])
		refs = append(refs, n)
	}
	return refs
}

// valorEnDict devuelve el valor crudo de /Clave: una referencia, un
// diccionario <<...>> balanceado, un arreglo [...] balanceado, un
// nombre o un número.
func valorEnDict(dict, clave string) (string, bool) {
	idx := strings.Index(dict, "/"+clave)
	for idx >= 0 {
		despues := idx + 1 + len(clave)
		// La clave debe terminar ahí (no /ResourcesX).
		if despues < len(dict) && esLetraDict(dict[despues]) {
			sig := strings.Index(dict[despues:], "/"+clave)
			if sig < 0 {
				return "", false
			}
			idx = despues + sig
			continue
		}
		resto := strings.TrimLeft(dict[despues:], " \t\r\n")
		switch {
		case strings.HasPrefix(resto, "<<"):
			return balanceado(resto, "<<", ">>"), true
		case strings.HasPrefix(resto, "["):
			return balanceado(resto, "[", "]"), true
		default:
			// Referencia pegada a la siguiente clave: "45 0 R/MediaBox".
			if m := regexp.MustCompile(`^(\d+)\s+(\d+)\s+R\b`).FindStringSubmatch(resto); m != nil {
				return m[1] + " " + m[2] + " R", true
			}
			campos := strings.Fields(resto)
			if len(campos) >= 1 {
				return campos[0], true
			}
			return "", false
		}
	}
	return "", false
}

func esLetraDict(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
}

func balanceado(s, abre, cierra string) string {
	prof := 0
	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], abre) {
			prof++
			i += len(abre)
			continue
		}
		if strings.HasPrefix(s[i:], cierra) {
			prof--
			i += len(cierra)
			if prof == 0 {
				return s[:i]
			}
			continue
		}
		i++
	}
	return s
}

// --- decodificación de flujos ---

func decodificarFlujo(o *objeto) ([]byte, error) {
	if !o.hayFlujo {
		return nil, fmt.Errorf("pdf: objeto %d sin flujo", o.num)
	}
	datos := o.flujo
	var filtros []string
	if val, ok := valorEnDict(o.dict, "Filter"); ok {
		for _, m := range regexp.MustCompile(`/([A-Za-z0-9]+)`).FindAllStringSubmatch(val, -1) {
			filtros = append(filtros, m[1])
		}
	}
	for _, f := range filtros {
		var err error
		switch f {
		case "FlateDecode", "Fl":
			datos, err = inflar(datos)
			if err == nil {
				datos, err = aplicarPredictor(o.dict, datos)
			}
		case "ASCIIHexDecode", "AHx":
			datos, err = decASCIIHex(datos)
		case "ASCII85Decode", "A85":
			datos, err = decASCII85(datos)
		case "RunLengthDecode", "RL":
			datos = decRunLength(datos)
		default:
			return nil, fmt.Errorf("pdf: filtro no soportado %s", f)
		}
		if err != nil {
			return nil, err
		}
	}
	return datos, nil
}

// maxFlujoInflado limita el tamaño máximo tras descomprimir un flujo
// FlateDecode para prevenir ataques de descompresión (zip-bomb).
const maxFlujoInflado = 32 << 20 // 32 MiB

func inflar(datos []byte) ([]byte, error) {
	r, err := zlib.NewReader(bytes.NewReader(datos))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	out, err := io.ReadAll(io.LimitReader(r, maxFlujoInflado+1))
	if err != nil {
		return nil, err
	}
	if len(out) > maxFlujoInflado {
		return nil, fmt.Errorf("pdf: flujo FlateDecode excede límite de descompresión (%d bytes)", maxFlujoInflado)
	}
	return out, nil
}

func aplicarPredictor(dict string, datos []byte) ([]byte, error) {
	pred, ok := enteroEnDict(dict, "Predictor")
	if !ok || pred <= 1 {
		return datos, nil
	}
	columnas, _ := enteroEnDict(dict, "Columns")
	if columnas <= 0 {
		columnas = 1
	}
	colores, _ := enteroEnDict(dict, "Colors")
	if colores <= 0 {
		colores = 1
	}
	bpc, _ := enteroEnDict(dict, "BitsPerComponent")
	if bpc <= 0 {
		bpc = 8
	}
	anchoFila := (colores*columnas*bpc + 7) / 8
	bpp := max(1, (colores*bpc+7)/8)
	if pred == 2 { // TIFF: cada componente suma el de la izquierda
		salida := make([]byte, len(datos))
		copy(salida, datos)
		for f := 0; f+anchoFila <= len(salida); f += anchoFila {
			for i := bpp; i < anchoFila; i++ {
				salida[f+i] += salida[f+i-bpp]
			}
		}
		return salida, nil
	}
	// PNG (10-15): byte de filtro por fila.
	var salida []byte
	var anterior []byte
	for pos := 0; pos < len(datos); {
		if pos+1+anchoFila > len(datos) {
			break
		}
		filtro := datos[pos]
		fila := make([]byte, anchoFila)
		copy(fila, datos[pos+1:pos+1+anchoFila])
		pos += 1 + anchoFila
		for i := 0; i < anchoFila; i++ {
			izq, arr, diag := byte(0), byte(0), byte(0)
			if i >= bpp {
				izq = fila[i-bpp]
			}
			if anterior != nil {
				arr = anterior[i]
				if i >= bpp {
					diag = anterior[i-bpp]
				}
			}
			switch filtro {
			case 0:
			case 1:
				fila[i] += izq
			case 2:
				fila[i] += arr
			case 3:
				fila[i] += byte((int(izq) + int(arr)) / 2)
			case 4:
				fila[i] += paeth(izq, arr, diag)
			default:
				return nil, fmt.Errorf("pdf: filtro PNG %d desconocido", filtro)
			}
		}
		salida = append(salida, fila...)
		anterior = fila
	}
	return salida, nil
}

func paeth(a, b, c byte) byte {
	p := int(a) + int(b) - int(c)
	pa, pb, pc := abs(p-int(a)), abs(p-int(b)), abs(p-int(c))
	if pa <= pb && pa <= pc {
		return a
	}
	if pb <= pc {
		return b
	}
	return c
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func decASCIIHex(datos []byte) ([]byte, error) {
	var limpio []byte
	for _, c := range datos {
		if c == '>' {
			break
		}
		if !bytes.ContainsRune([]byte(" \t\r\n\f\x00"), rune(c)) {
			limpio = append(limpio, c)
		}
	}
	if len(limpio)%2 == 1 {
		limpio = append(limpio, '0')
	}
	salida := make([]byte, len(limpio)/2)
	for i := range salida {
		v, err := strconv.ParseUint(string(limpio[2*i:2*i+2]), 16, 8)
		if err != nil {
			return nil, err
		}
		salida[i] = byte(v)
	}
	return salida, nil
}

func decASCII85(datos []byte) ([]byte, error) {
	var salida []byte
	var grupo []byte
	for i := 0; i < len(datos); i++ {
		c := datos[i]
		if c == '~' {
			break
		}
		if c == 'z' && len(grupo) == 0 {
			salida = append(salida, 0, 0, 0, 0)
			continue
		}
		if c <= ' ' {
			continue
		}
		grupo = append(grupo, c)
		if len(grupo) == 5 {
			var v uint32
			for _, g := range grupo {
				v = v*85 + uint32(g-'!')
			}
			salida = append(salida, byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
			grupo = grupo[:0]
		}
	}
	if len(grupo) > 1 {
		n := len(grupo)
		for len(grupo) < 5 {
			grupo = append(grupo, 'u')
		}
		var v uint32
		for _, g := range grupo {
			v = v*85 + uint32(g-'!')
		}
		bytes4 := []byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}
		salida = append(salida, bytes4[:n-1]...)
	}
	return salida, nil
}

func decRunLength(datos []byte) []byte {
	var salida []byte
	for i := 0; i < len(datos); {
		largo := int(datos[i])
		i++
		if largo == 128 {
			break
		}
		if largo < 128 {
			n := min(largo+1, len(datos)-i)
			salida = append(salida, datos[i:i+n]...)
			i += n
		} else if i < len(datos) {
			for j := 0; j < 257-largo; j++ {
				salida = append(salida, datos[i])
			}
			i++
		}
	}
	return salida
}
