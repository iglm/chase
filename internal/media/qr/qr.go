// Paquete qr: capacidad 81. Generador QR propio (sin dependencias),
// modo byte UTF-8, corrección de errores M, versiones 1-10
// (hasta 213 bytes), máscara fija 0 (válida según ISO 18004; la
// elección por penalización es solo optimización visual).
// Fuera de alcance declarado: lectura de QR, logos, niveles L/Q/H,
// modo Kanji/ECI, versiones >10.
package qr

import (
	"fmt"
	"image"
	"image/color"
)

// Matriz de módulos: true = oscuro. Sin zona tranquila.
type Matriz struct {
	Version int
	Modulos [][]bool
}

// Tamano en módulos por lado.
func (m *Matriz) Tamano() int { return len(m.Modulos) }

// Tablas ISO 18004 para nivel M, versiones 1..10 (índice 0 sin uso).
var totalCodewords = []int{0, 26, 44, 70, 100, 134, 172, 196, 242, 292, 346}
var eccPorBloqueM = []int{0, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26}
var bloquesM = []int{0, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5}
var bitsResto = []int{0, 7, 7, 7, 7, 7, 7, 0, 0, 0, 0}
var alineacion = [][]int{
	{}, {}, {6, 18}, {6, 22}, {6, 26}, {6, 30}, {6, 34},
	{6, 22, 38}, {6, 24, 42}, {6, 26, 46}, {6, 28, 50},
}

// CapacidadBytesM devuelve los bytes útiles de una versión (modo byte, M).
func CapacidadBytesM(version int) int {
	if version < 1 || version > 10 {
		return 0
	}
	datos := totalCodewords[version] - eccPorBloqueM[version]*bloquesM[version]
	cabecera := 12 // modo 4 + conteo 8
	if version >= 10 {
		cabecera = 20 // modo 4 + conteo 16
	}
	return (datos*8 - cabecera) / 8
}

// Generar crea el QR del texto (UTF-8) en la menor versión que cabe.
func Generar(texto string) (*Matriz, error) {
	datos := []byte(texto)
	if len(datos) == 0 {
		return nil, fmt.Errorf("qr: texto vacío")
	}
	version := 0
	for v := 1; v <= 10; v++ {
		if len(datos) <= CapacidadBytesM(v) {
			version = v
			break
		}
	}
	if version == 0 {
		return nil, fmt.Errorf("qr: %d bytes superan la capacidad M v10 (%d)", len(datos), CapacidadBytesM(10))
	}
	codewords := datosYEcc(datos, version)
	return dibujar(codewords, version), nil
}

type bits struct{ b []bool }

func (s *bits) poner(valor, n int) {
	for i := n - 1; i >= 0; i-- {
		s.b = append(s.b, (valor>>i)&1 == 1)
	}
}

func datosYEcc(datos []byte, version int) []byte {
	totalDatos := totalCodewords[version] - eccPorBloqueM[version]*bloquesM[version]
	var s bits
	s.poner(0b0100, 4) // modo byte
	if version >= 10 {
		s.poner(len(datos), 16)
	} else {
		s.poner(len(datos), 8)
	}
	for _, c := range datos {
		s.poner(int(c), 8)
	}
	// Terminador y alineación a byte.
	terminador := min(4, totalDatos*8-len(s.b))
	s.poner(0, terminador)
	for len(s.b)%8 != 0 {
		s.b = append(s.b, false)
	}
	// Bytes de relleno alternos EC 11.
	for relleno := 0xEC; len(s.b) < totalDatos*8; relleno ^= 0xEC ^ 0x11 {
		s.poner(relleno, 8)
	}
	datosCW := make([]byte, totalDatos)
	for i, bit := range s.b {
		if bit {
			datosCW[i/8] |= 1 << (7 - i%8)
		}
	}
	// Bloques: cortos primero, luego largos (1 codeword más).
	nb := bloquesM[version]
	eccN := eccPorBloqueM[version]
	corto := totalDatos / nb
	largos := totalDatos % nb
	type bloque struct{ datos, ecc []byte }
	bl := make([]bloque, nb)
	pos := 0
	for i := 0; i < nb; i++ {
		largo := corto
		if i >= nb-largos {
			largo++
		}
		bl[i].datos = datosCW[pos : pos+largo]
		pos += largo
		bl[i].ecc = reedSolomon(bl[i].datos, eccN)
	}
	// Entrelazado datos y luego ECC.
	var out []byte
	maxLargo := corto + 1
	for i := 0; i < maxLargo; i++ {
		for _, b := range bl {
			if i < len(b.datos) {
				out = append(out, b.datos[i])
			}
		}
	}
	for i := 0; i < eccN; i++ {
		for _, b := range bl {
			out = append(out, b.ecc[i])
		}
	}
	return out
}

// Reed-Solomon sobre GF(256) con polinomio primitivo 0x11D.
var gfExp [512]byte
var gfLog [256]byte

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		gfExp[i] = byte(x)
		gfLog[x] = byte(i)
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11D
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

func reedSolomon(datos []byte, n int) []byte {
	// Generador: producto (x - alfa^i), i=0..n-1.
	gen := []byte{1}
	for i := 0; i < n; i++ {
		nuevo := make([]byte, len(gen)+1)
		for j, c := range gen {
			nuevo[j] ^= gfMul(c, gfExp[i])
			nuevo[j+1] ^= c
		}
		gen = nuevo
	}
	// gen queda con coeficientes de menor a mayor grado; dividir.
	resto := make([]byte, n)
	for _, d := range datos {
		factor := d ^ resto[n-1]
		copy(resto[1:], resto[:n-1])
		resto[0] = 0
		for i := 0; i < n; i++ {
			resto[i] ^= gfMul(gen[i], factor)
		}
	}
	// resto está de menor a mayor grado: invertir.
	for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
		resto[i], resto[j] = resto[j], resto[i]
	}
	return resto
}

func dibujar(codewords []byte, version int) *Matriz {
	n := version*4 + 17
	m := &Matriz{Version: version, Modulos: make([][]bool, n)}
	funcion := make([][]bool, n)
	for i := range m.Modulos {
		m.Modulos[i] = make([]bool, n)
		funcion[i] = make([]bool, n)
	}
	poner := func(x, y int, oscuro bool) {
		if x >= 0 && x < n && y >= 0 && y < n {
			m.Modulos[y][x] = oscuro
			funcion[y][x] = true
		}
	}
	// Patrones buscadores + separadores.
	for _, esquina := range [][2]int{{0, 0}, {n - 7, 0}, {0, n - 7}} {
		for dy := -1; dy <= 7; dy++ {
			for dx := -1; dx <= 7; dx++ {
				x, y := esquina[0]+dx, esquina[1]+dy
				oscuro := dx >= 0 && dx <= 6 && (dy == 0 || dy == 6) ||
					dy >= 0 && dy <= 6 && (dx == 0 || dx == 6) ||
					dx >= 2 && dx <= 4 && dy >= 2 && dy <= 4
				poner(x, y, oscuro)
			}
		}
	}
	// Temporización.
	for i := 8; i < n-8; i++ {
		poner(i, 6, i%2 == 0)
		poner(6, i, i%2 == 0)
	}
	// Alineación.
	pos := alineacion[version]
	for _, cy := range pos {
		for _, cx := range pos {
			if (cx == pos[0] && cy == pos[0]) || (cx == pos[0] && cy == pos[len(pos)-1]) || (cx == pos[len(pos)-1] && cy == pos[0]) {
				continue // solapa con buscadores
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					poner(cx+dx, cy+dy, max(abs(dx), abs(dy)) != 1)
				}
			}
		}
	}
	// Reservar formato (se rellena al final) y módulo oscuro.
	for i := 0; i < 9; i++ {
		if !funcion[8][i] {
			poner(i, 8, false)
		}
		if !funcion[i][8] {
			poner(8, i, false)
		}
	}
	for i := 0; i < 8; i++ {
		poner(n-1-i, 8, false)
		poner(8, n-1-i, false)
	}
	poner(8, n-8, true) // módulo oscuro
	// Información de versión (>=7).
	if version >= 7 {
		rem := version
		for i := 0; i < 12; i++ {
			rem = (rem << 1) ^ ((rem >> 11) * 0x1F25)
		}
		info := version<<12 | rem
		for i := 0; i < 18; i++ {
			bit := (info>>i)&1 == 1
			poner(n-11+i%3, i/3, bit)
			poner(i/3, n-11+i%3, bit)
		}
	}
	// Datos en zigzag desde abajo a la derecha, máscara 0: (x+y)%2==0 invierte.
	bit := 0
	for derecha := n - 1; derecha >= 1; derecha -= 2 {
		if derecha == 6 {
			derecha = 5
		}
		for vert := 0; vert < n; vert++ {
			for j := 0; j < 2; j++ {
				x := derecha - j
				subiendo := ((derecha+1)/2)%2 == 0
				y := vert
				if subiendo {
					y = n - 1 - vert
				}
				if funcion[y][x] {
					continue
				}
				oscuro := false
				if bit < len(codewords)*8 {
					oscuro = (codewords[bit/8]>>(7-bit%8))&1 == 1
				}
				if (x+y)%2 == 0 {
					oscuro = !oscuro
				}
				m.Modulos[y][x] = oscuro
				bit++
			}
		}
	}
	// Formato: nivel M (00) + máscara 0 => datos 00000; BCH(15,5), máscara 0x5412.
	datosFormato := 0b00000
	rem := datosFormato
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	formato := (datosFormato<<10 | rem) ^ 0x5412
	bitF := func(i int) bool { return (formato>>i)&1 == 1 }
	// Primera copia.
	for i := 0; i <= 5; i++ {
		m.Modulos[8][i] = bitF(i)
	}
	m.Modulos[8][7] = bitF(6)
	m.Modulos[8][8] = bitF(7)
	m.Modulos[7][8] = bitF(8)
	for i := 9; i < 15; i++ {
		m.Modulos[14-i][8] = bitF(i)
	}
	// Segunda copia.
	for i := 0; i < 8; i++ {
		m.Modulos[8][n-1-i] = bitF(i)
	}
	for i := 8; i < 15; i++ {
		m.Modulos[n-15+i][8] = bitF(i)
	}
	m.Modulos[n-8][8] = true
	return m
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// Imagen renderiza con escala (px por módulo) y zona tranquila en módulos.
func (m *Matriz) Imagen(escala, zonaTranquila int) image.Image {
	if escala <= 0 {
		escala = 8
	}
	if zonaTranquila < 0 {
		zonaTranquila = 4
	}
	lado := (m.Tamano() + 2*zonaTranquila) * escala
	img := image.NewRGBA(image.Rect(0, 0, lado, lado))
	for y := 0; y < lado; y++ {
		for x := 0; x < lado; x++ {
			mx := x/escala - zonaTranquila
			my := y/escala - zonaTranquila
			c := color.White
			if mx >= 0 && my >= 0 && mx < m.Tamano() && my < m.Tamano() && m.Modulos[my][mx] {
				c = color.Black
			}
			img.Set(x, y, c)
		}
	}
	return img
}

// Texto devuelve el QR en bloques Unicode (útil en terminal).
func (m *Matriz) Texto() string {
	s := ""
	for _, fila := range m.Modulos {
		for _, oscuro := range fila {
			if oscuro {
				s += "██"
			} else {
				s += "  "
			}
		}
		s += "\n"
	}
	return s
}
