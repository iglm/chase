// Package etiquetas genera etiquetas para muestras/lotes/libros:
// matriz QR propia (byte mode, EC nivel M, versiones 1-4, máscara 0),
// comandos ESC/POS para impresora térmica (incluye QR nativo GS ( k) y
// petición IPP Print-Job. La lectura QR aquí es parseo del texto ya
// escaneado; decodificar la imagen QR lo hace la cámara/escáner.
package etiquetas

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
)

// ---------- QR matriz (versiones 1-4, EC M, byte mode) ----------

type qrSpec struct {
	totalCW, ecPorBloque, bloques int
	alineacion                    []int
	restoBits                     int
}

var qrSpecs = map[int]qrSpec{
	1: {26, 10, 1, nil, 0},
	2: {44, 16, 1, []int{6, 18}, 7},
	3: {70, 26, 1, []int{6, 22}, 7},
	4: {100, 18, 2, []int{6, 26}, 7},
}

// CapacidadBytesQR según versión (nivel M).
func CapacidadBytesQR(version int) int {
	s, ok := qrSpecs[version]
	if !ok {
		return 0
	}
	return s.totalCW - s.ecPorBloque*s.bloques - 2 // modo+longitud
}

var gfExp [512]byte
var gfLog [256]byte

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		gfExp[i] = byte(x)
		gfLog[x] = byte(i)
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11d
		}
	}
	for i := 255; i < 512; i++ {
		gfExp[i] = gfExp[i-255]
	}
}

func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return gfExp[int(gfLog[a])+int(gfLog[b])]
}

// reedSolomonECC calcula los codewords de corrección de un bloque.
func reedSolomonECC(datos []byte, n int) []byte {
	// polinomio generador
	gen := []byte{1}
	for i := 0; i < n; i++ {
		gen = polyMul(gen, []byte{1, gfExp[i]})
	}
	resto := make([]byte, n)
	for _, b := range datos {
		factor := b ^ resto[0]
		copy(resto, resto[1:])
		resto[n-1] = 0
		for i := 0; i < n; i++ {
			resto[i] ^= gfMul(gen[i+1], factor)
		}
	}
	return resto
}

func polyMul(a, b []byte) []byte {
	out := make([]byte, len(a)+len(b)-1)
	for i, x := range a {
		for j, y := range b {
			out[i+j] ^= gfMul(x, y)
		}
	}
	return out
}

type bitBuffer struct{ bits []bool }

func (b *bitBuffer) appendBits(valor, n int) {
	for i := n - 1; i >= 0; i-- {
		b.bits = append(b.bits, (valor>>i)&1 == 1)
	}
}

// codewordsQR: datos codificados + ECC entrelazados por bloque.
func codewordsQR(texto string, version int) ([]byte, error) {
	spec := qrSpecs[version]
	dataCW := spec.totalCW - spec.ecPorBloque*spec.bloques
	datos := []byte(texto)
	if len(datos) > dataCW-2 {
		return nil, fmt.Errorf("etiquetas: texto de %d bytes no cabe en QR v%d-M (máx %d)", len(datos), version, dataCW-2)
	}
	var bb bitBuffer
	bb.appendBits(0b0100, 4) // byte mode
	bb.appendBits(len(datos), 8)
	for _, d := range datos {
		bb.appendBits(int(d), 8)
	}
	terminador := dataCW*8 - len(bb.bits)
	if terminador > 4 {
		terminador = 4
	}
	bb.appendBits(0, terminador)
	for len(bb.bits)%8 != 0 {
		bb.appendBits(0, 1)
	}
	for pad := 0; len(bb.bits) < dataCW*8; pad++ {
		if pad%2 == 0 {
			bb.appendBits(0xEC, 8)
		} else {
			bb.appendBits(0x11, 8)
		}
	}
	cw := make([]byte, dataCW)
	for i, bit := range bb.bits {
		if bit {
			cw[i/8] |= 1 << (7 - i%8)
		}
	}
	// bloques (en v1-v4 M todos los bloques tienen igual tamaño de datos)
	porBloque := dataCW / spec.bloques
	var bloquesDatos, bloquesECC [][]byte
	for i := 0; i < spec.bloques; i++ {
		bloque := cw[i*porBloque : (i+1)*porBloque]
		bloquesDatos = append(bloquesDatos, bloque)
		bloquesECC = append(bloquesECC, reedSolomonECC(bloque, spec.ecPorBloque))
	}
	var out []byte
	for i := 0; i < porBloque; i++ {
		for _, b := range bloquesDatos {
			out = append(out, b[i])
		}
	}
	for i := 0; i < spec.ecPorBloque; i++ {
		for _, b := range bloquesECC {
			out = append(out, b[i])
		}
	}
	return out, nil
}

// MatrizQR genera la matriz de módulos (true = oscuro) eligiendo la menor
// versión 1-4 que quepa. Máscara fija 0, declarada en la info de formato.
func MatrizQR(texto string) ([][]bool, int, error) {
	version := 0
	for v := 1; v <= 4; v++ {
		if len(texto) <= CapacidadBytesQR(v) {
			version = v
			break
		}
	}
	if version == 0 {
		return nil, 0, fmt.Errorf("etiquetas: texto de %d bytes supera QR v4-M (%d); usar ESC/POS QR nativo o texto más corto", len(texto), CapacidadBytesQR(4))
	}
	cw, err := codewordsQR(texto, version)
	if err != nil {
		return nil, 0, err
	}
	spec := qrSpecs[version]
	size := 17 + 4*version
	mod := make([][]bool, size)
	funcion := make([][]bool, size)
	for i := range mod {
		mod[i] = make([]bool, size)
		funcion[i] = make([]bool, size)
	}
	set := func(x, y int, oscuro bool) {
		if x >= 0 && x < size && y >= 0 && y < size {
			mod[y][x] = oscuro
			funcion[y][x] = true
		}
	}
	// patrones buscadores
	for _, c := range [][2]int{{3, 3}, {size - 4, 3}, {3, size - 4}} {
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				dist := maxInt(abs(dx), abs(dy))
				set(c[0]+dx, c[1]+dy, dist != 2 && dist != 4)
			}
		}
	}
	// alineación
	for _, cy := range spec.alineacion {
		for _, cx := range spec.alineacion {
			if (cx == spec.alineacion[0] && cy == spec.alineacion[0]) ||
				(cx == spec.alineacion[0] && cy == spec.alineacion[len(spec.alineacion)-1]) ||
				(cx == spec.alineacion[len(spec.alineacion)-1] && cy == spec.alineacion[0]) {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					set(cx+dx, cy+dy, maxInt(abs(dx), abs(dy)) != 1)
				}
			}
		}
	}
	// temporización
	for i := 0; i < size; i++ {
		if !funcion[6][i] {
			set(i, 6, i%2 == 0)
		}
		if !funcion[i][6] {
			set(6, i, i%2 == 0)
		}
	}
	// reservar info de formato
	reservarFormato := func(x, y int) { set(x, y, false) }
	for i := 0; i <= 5; i++ {
		reservarFormato(8, i)
	}
	reservarFormato(8, 7)
	reservarFormato(8, 8)
	reservarFormato(7, 8)
	for i := 9; i <= 14; i++ {
		reservarFormato(14-i, 8)
	}
	for i := 0; i <= 7; i++ {
		reservarFormato(size-1-i, 8)
	}
	for i := 8; i <= 14; i++ {
		reservarFormato(8, size-15+i)
	}
	set(8, size-8, true) // módulo oscuro
	// datos en zigzag
	var bits []bool
	for _, b := range cw {
		for i := 7; i >= 0; i-- {
			bits = append(bits, (b>>i)&1 == 1)
		}
	}
	for i := 0; i < spec.restoBits; i++ {
		bits = append(bits, false)
	}
	idx := 0
	for derecha := size - 1; derecha >= 1; derecha -= 2 {
		if derecha == 6 {
			derecha = 5
		}
		for vert := 0; vert < size; vert++ {
			for j := 0; j < 2; j++ {
				x := derecha - j
				sube := ((derecha+1)/2)%2 == 0
				y := vert
				if sube {
					y = size - 1 - vert
				}
				if !funcion[y][x] {
					oscuro := false
					if idx < len(bits) {
						oscuro = bits[idx]
						idx++
					}
					if (x+y)%2 == 0 { // máscara 0
						oscuro = !oscuro
					}
					mod[y][x] = oscuro
				}
			}
		}
	}
	// info de formato: EC M = 00, máscara 000
	datosFmt := 0b00000
	rem := datosFmt
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ (((rem >> 9) & 1) * 0x537)
	}
	fmtBits := ((datosFmt << 10) | (rem & 0x3FF)) ^ 0x5412
	getBit := func(i int) bool { return (fmtBits>>i)&1 == 1 }
	for i := 0; i <= 5; i++ {
		set(8, i, getBit(i))
	}
	set(8, 7, getBit(6))
	set(8, 8, getBit(7))
	set(7, 8, getBit(8))
	for i := 9; i <= 14; i++ {
		set(14-i, 8, getBit(i))
	}
	for i := 0; i <= 7; i++ {
		set(size-1-i, 8, getBit(i))
	}
	for i := 8; i <= 14; i++ {
		set(8, size-15+i, getBit(i))
	}
	set(8, size-8, true)
	return mod, version, nil
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// QRTexto dibuja la matriz con bloques Unicode y zona tranquila.
func QRTexto(texto string) (string, error) {
	mod, _, err := MatrizQR(texto)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	borde := strings.Repeat("██", len(mod)+4)
	sb.WriteString(borde + "\n" + borde + "\n")
	for _, fila := range mod {
		sb.WriteString("████")
		for _, oscuro := range fila {
			if oscuro {
				sb.WriteString("  ")
			} else {
				sb.WriteString("██")
			}
		}
		sb.WriteString("████\n")
	}
	sb.WriteString(borde + "\n" + borde + "\n")
	return sb.String(), nil
}

// QRSVG: SVG autocontenido de la matriz con zona tranquila de 4 módulos.
func QRSVG(texto string, moduloPx int) (string, error) {
	mod, _, err := MatrizQR(texto)
	if err != nil {
		return "", err
	}
	if moduloPx <= 0 {
		moduloPx = 4
	}
	n := len(mod) + 8
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d"><rect width="%d" height="%d" fill="#fff"/><path fill="#000" d="`,
		n*moduloPx, n*moduloPx, n, n, n, n)
	for y, fila := range mod {
		for x, oscuro := range fila {
			if oscuro {
				fmt.Fprintf(&sb, "M%d %dh1v1h-1z", x+4, y+4)
			}
		}
	}
	sb.WriteString(`"/></svg>`)
	return sb.String(), nil
}

// ParsearTextoQR valida el texto escaneado: si es CHASE1 devuelve campos.
func ParsearTextoQR(s string) (campos []string, esChase bool, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, false, errors.New("etiquetas: texto QR vacío")
	}
	if strings.HasPrefix(s, "CHASE1|") {
		campos = strings.Split(s, "|")
		if len(campos) != 6 {
			return nil, true, errors.New("etiquetas: CHASE1 exige 6 campos")
		}
		return campos, true, nil
	}
	return []string{s}, false, nil
}

// ---------- ESC/POS ----------

type EscPos struct{ buf bytes.Buffer }

func NuevoEscPos() *EscPos {
	e := &EscPos{}
	e.buf.Write([]byte{0x1B, 0x40}) // init
	return e
}
func (e *EscPos) Centrar() *EscPos   { e.buf.Write([]byte{0x1B, 0x61, 1}); return e }
func (e *EscPos) Izquierda() *EscPos { e.buf.Write([]byte{0x1B, 0x61, 0}); return e }
func (e *EscPos) Negrita(on bool) *EscPos {
	v := byte(0)
	if on {
		v = 1
	}
	e.buf.Write([]byte{0x1B, 0x45, v})
	return e
}

// Texto escribe UTF-8 tal cual; la página de códigos de la impresora
// decide cómo se ven las tildes (declarado: verificar en la impresora).
func (e *EscPos) Texto(s string) *EscPos { e.buf.WriteString(s); return e }
func (e *EscPos) Linea(s string) *EscPos { return e.Texto(s + "\n") }

// QRNativo usa GS ( k: la impresora genera el QR (admite textos largos).
func (e *EscPos) QRNativo(texto string, tamanoModulo int) error {
	if texto == "" || len(texto) > 2000 {
		return errors.New("etiquetas: QR nativo exige texto de 1..2000 bytes")
	}
	if tamanoModulo < 1 || tamanoModulo > 16 {
		return errors.New("etiquetas: tamaño de módulo QR 1..16")
	}
	// modelo 2
	e.buf.Write([]byte{0x1D, 0x28, 0x6B, 4, 0, 0x31, 0x41, 0x32, 0})
	// tamaño
	e.buf.Write([]byte{0x1D, 0x28, 0x6B, 3, 0, 0x31, 0x43, byte(tamanoModulo)})
	// corrección M (49)
	e.buf.Write([]byte{0x1D, 0x28, 0x6B, 3, 0, 0x31, 0x45, 49})
	// guardar datos
	n := len(texto) + 3
	e.buf.Write([]byte{0x1D, 0x28, 0x6B, byte(n % 256), byte(n / 256), 0x31, 0x50, 0x30})
	e.buf.WriteString(texto)
	// imprimir
	e.buf.Write([]byte{0x1D, 0x28, 0x6B, 3, 0, 0x31, 0x51, 0x30})
	return nil
}

func (e *EscPos) Cortar() *EscPos {
	e.buf.Write([]byte{0x1D, 0x56, 0x42, 0}) // corte parcial con avance
	return e
}
func (e *EscPos) Bytes() []byte { return e.buf.Bytes() }

// EtiquetaLote compone una etiqueta térmica completa.
func EtiquetaLote(titulo string, lineas []string, payloadQR string) ([]byte, error) {
	e := NuevoEscPos()
	e.Centrar().Negrita(true).Linea(titulo).Negrita(false).Izquierda()
	for _, l := range lineas {
		e.Linea(l)
	}
	e.Centrar()
	if err := e.QRNativo(payloadQR, 6); err != nil {
		return nil, err
	}
	e.Linea(payloadQR).Cortar()
	return e.Bytes(), nil
}

// ---------- IPP ----------

// PeticionIPPPrintJob construye el cuerpo IPP 1.1 Print-Job (atributos de
// operación + documento). El transporte HTTP lo hace el llamador.
func PeticionIPPPrintJob(printerURI, jobName, documentFormat string, requestID int32, documento []byte) ([]byte, error) {
	if printerURI == "" || documentFormat == "" {
		return nil, errors.New("etiquetas: IPP exige printer-uri y document-format")
	}
	var buf bytes.Buffer
	buf.Write([]byte{1, 1})                              // versión 1.1
	binary.Write(&buf, binary.BigEndian, uint16(0x0002)) // Print-Job
	binary.Write(&buf, binary.BigEndian, requestID)
	buf.WriteByte(0x01) // operation-attributes
	attr := func(tag byte, nombre, valor string) {
		buf.WriteByte(tag)
		binary.Write(&buf, binary.BigEndian, uint16(len(nombre)))
		buf.WriteString(nombre)
		binary.Write(&buf, binary.BigEndian, uint16(len(valor)))
		buf.WriteString(valor)
	}
	attr(0x47, "attributes-charset", "utf-8")
	attr(0x48, "attributes-natural-language", "es")
	attr(0x45, "printer-uri", printerURI)
	if jobName != "" {
		attr(0x42, "job-name", jobName)
	}
	attr(0x49, "document-format", documentFormat)
	buf.WriteByte(0x03) // end-of-attributes
	buf.Write(documento)
	return buf.Bytes(), nil
}

type RespuestaIPP struct {
	VersionMayor, VersionMenor int
	Estado                     int // 0x0000 = successful-ok
	RequestID                  int32
}

// ParsearRespuestaIPP lee la cabecera de respuesta IPP.
func ParsearRespuestaIPP(b []byte) (RespuestaIPP, error) {
	if len(b) < 8 {
		return RespuestaIPP{}, errors.New("etiquetas: respuesta IPP truncada")
	}
	return RespuestaIPP{
		VersionMayor: int(b[0]), VersionMenor: int(b[1]),
		Estado:    int(binary.BigEndian.Uint16(b[2:])),
		RequestID: int32(binary.BigEndian.Uint32(b[4:])),
	}, nil
}
