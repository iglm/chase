// Paquete exif: capacidad 78. Lectura (solo lectura) de metadatos EXIF
// en JPEG (APP1) y TIFF suelto: fecha, cámara, orientación, exposición y GPS.
// No escribe ni borra metadatos; no lee HEIC ni XMP.
package exif

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// Datos EXIF extraídos. Los campos cero indican ausencia.
type Datos struct {
	Marca        string
	Modelo       string
	Software     string
	FechaHora    time.Time // DateTimeOriginal si existe; si no, DateTime
	Orientacion  int
	Ancho        int
	Alto         int
	ISO          int
	ExposicionS  float64 // segundos
	AperturaF    float64
	DistanciaMM  float64
	TieneGPS     bool
	Latitud      float64 // grados decimales, +N/-S
	Longitud     float64 // grados decimales, +E/-O
	AltitudM     float64
	TieneAltitud bool
	// Etiquetas crudas "IFD:tag" -> representación textual, para auditoría.
	Crudo map[string]string
}

// Leer extrae EXIF de un JPEG completo o de un bloque TIFF.
func Leer(datos []byte) (*Datos, error) {
	tiff, err := bloqueTIFF(datos)
	if err != nil {
		return nil, err
	}
	return parseTIFF(tiff)
}

func bloqueTIFF(d []byte) ([]byte, error) {
	if len(d) >= 2 && d[0] == 0xFF && d[1] == 0xD8 { // JPEG
		i := 2
		for i+4 <= len(d) {
			if d[i] != 0xFF {
				return nil, fmt.Errorf("exif: marcador JPEG inválido en %d", i)
			}
			marcador := d[i+1]
			if marcador == 0xDA || marcador == 0xD9 { // SOS/EOI: no hay más metadatos
				break
			}
			largo := int(binary.BigEndian.Uint16(d[i+2:]))
			if largo < 2 || i+2+largo > len(d) {
				return nil, fmt.Errorf("exif: segmento JPEG truncado")
			}
			seg := d[i+4 : i+2+largo]
			if marcador == 0xE1 && bytes.HasPrefix(seg, []byte("Exif\x00\x00")) {
				return seg[6:], nil
			}
			i += 2 + largo
		}
		return nil, fmt.Errorf("exif: JPEG sin segmento EXIF")
	}
	if len(d) >= 8 && (string(d[:2]) == "II" || string(d[:2]) == "MM") {
		return d, nil
	}
	return nil, fmt.Errorf("exif: formato no reconocido (se espera JPEG o TIFF)")
}

type lector struct {
	d     []byte
	orden binary.ByteOrder
}

func (l *lector) u16(off int) (uint16, bool) {
	if off < 0 || off+2 > len(l.d) {
		return 0, false
	}
	return l.orden.Uint16(l.d[off:]), true
}
func (l *lector) u32(off int) (uint32, bool) {
	if off < 0 || off+4 > len(l.d) {
		return 0, false
	}
	return l.orden.Uint32(l.d[off:]), true
}

var tamTipo = map[uint16]int{1: 1, 2: 1, 3: 2, 4: 4, 5: 8, 7: 1, 9: 4, 10: 8}

type entrada struct {
	tipo  uint16
	count uint32
	valor []byte // bytes del valor (ya resuelto el offset)
}

func (l *lector) ifd(off int) map[uint16]entrada {
	out := map[uint16]entrada{}
	n, ok := l.u16(off)
	if !ok {
		return out
	}
	for i := 0; i < int(n); i++ {
		e := off + 2 + i*12
		tag, ok1 := l.u16(e)
		tipo, ok2 := l.u16(e + 2)
		count, ok3 := l.u32(e + 4)
		if !ok1 || !ok2 || !ok3 {
			break
		}
		tam, ok := tamTipo[tipo]
		if !ok {
			continue
		}
		total := int(count) * tam
		var valor []byte
		if total <= 4 {
			if e+8+total <= len(l.d) {
				valor = l.d[e+8 : e+8+total]
			}
		} else {
			voff, ok := l.u32(e + 8)
			if ok && int(voff)+total <= len(l.d) {
				valor = l.d[voff : int(voff)+total]
			}
		}
		if valor != nil {
			out[tag] = entrada{tipo, count, valor}
		}
	}
	return out
}

func (l *lector) texto(e entrada) string {
	return strings.TrimRight(string(e.valor), "\x00 ")
}
func (l *lector) enteros(e entrada) []int64 {
	var out []int64
	switch e.tipo {
	case 1, 7:
		for _, b := range e.valor {
			out = append(out, int64(b))
		}
	case 3:
		for i := 0; i+2 <= len(e.valor); i += 2 {
			out = append(out, int64(l.orden.Uint16(e.valor[i:])))
		}
	case 4:
		for i := 0; i+4 <= len(e.valor); i += 4 {
			out = append(out, int64(l.orden.Uint32(e.valor[i:])))
		}
	case 9:
		for i := 0; i+4 <= len(e.valor); i += 4 {
			out = append(out, int64(int32(l.orden.Uint32(e.valor[i:]))))
		}
	}
	return out
}
func (l *lector) racionales(e entrada) []float64 {
	var out []float64
	for i := 0; i+8 <= len(e.valor); i += 8 {
		num := l.orden.Uint32(e.valor[i:])
		den := l.orden.Uint32(e.valor[i+4:])
		if e.tipo == 10 {
			if int32(den) == 0 {
				out = append(out, math.NaN())
			} else {
				out = append(out, float64(int32(num))/float64(int32(den)))
			}
		} else if den == 0 {
			out = append(out, math.NaN())
		} else {
			out = append(out, float64(num)/float64(den))
		}
	}
	return out
}
func (l *lector) primero(m map[uint16]entrada, tag uint16) (int64, bool) {
	e, ok := m[tag]
	if !ok {
		return 0, false
	}
	v := l.enteros(e)
	if len(v) == 0 {
		return 0, false
	}
	return v[0], true
}
func (l *lector) racional(m map[uint16]entrada, tag uint16) (float64, bool) {
	e, ok := m[tag]
	if !ok {
		return 0, false
	}
	v := l.racionales(e)
	if len(v) == 0 || math.IsNaN(v[0]) {
		return 0, false
	}
	return v[0], true
}

func parseTIFF(d []byte) (*Datos, error) {
	if len(d) < 8 {
		return nil, fmt.Errorf("exif: TIFF truncado")
	}
	l := &lector{d: d}
	switch string(d[:2]) {
	case "II":
		l.orden = binary.LittleEndian
	case "MM":
		l.orden = binary.BigEndian
	default:
		return nil, fmt.Errorf("exif: orden de bytes TIFF inválido")
	}
	if magic, ok := l.u16(2); !ok || magic != 42 {
		return nil, fmt.Errorf("exif: magic TIFF inválido")
	}
	off0, ok := l.u32(4)
	if !ok {
		return nil, fmt.Errorf("exif: offset IFD0 inválido")
	}
	out := &Datos{Crudo: map[string]string{}}
	ifd0 := l.ifd(int(off0))
	registrar(l, out, "IFD0", ifd0)
	if e, ok := ifd0[0x010F]; ok {
		out.Marca = l.texto(e)
	}
	if e, ok := ifd0[0x0110]; ok {
		out.Modelo = l.texto(e)
	}
	if e, ok := ifd0[0x0131]; ok {
		out.Software = l.texto(e)
	}
	if v, ok := l.primero(ifd0, 0x0112); ok {
		out.Orientacion = int(v)
	}
	if v, ok := l.primero(ifd0, 0x0100); ok {
		out.Ancho = int(v)
	}
	if v, ok := l.primero(ifd0, 0x0101); ok {
		out.Alto = int(v)
	}
	fecha := ""
	if e, ok := ifd0[0x0132]; ok {
		fecha = l.texto(e)
	}
	if ptr, ok := l.primero(ifd0, 0x8769); ok { // ExifIFD
		ex := l.ifd(int(ptr))
		registrar(l, out, "Exif", ex)
		if e, ok := ex[0x9003]; ok && l.texto(e) != "" {
			fecha = l.texto(e)
		}
		if v, ok := l.primero(ex, 0xA002); ok {
			out.Ancho = int(v)
		}
		if v, ok := l.primero(ex, 0xA003); ok {
			out.Alto = int(v)
		}
		if v, ok := l.primero(ex, 0x8827); ok {
			out.ISO = int(v)
		}
		if v, ok := l.racional(ex, 0x829A); ok {
			out.ExposicionS = v
		}
		if v, ok := l.racional(ex, 0x829D); ok {
			out.AperturaF = v
		}
		if v, ok := l.racional(ex, 0x920A); ok {
			out.DistanciaMM = v
		}
	}
	if fecha != "" {
		if t, err := time.ParseInLocation("2006:01:02 15:04:05", fecha, time.Local); err == nil {
			out.FechaHora = t
		}
	}
	if ptr, ok := l.primero(ifd0, 0x8825); ok { // GPS IFD
		gps := l.ifd(int(ptr))
		registrar(l, out, "GPS", gps)
		lat := grados(l, gps, 2)
		lon := grados(l, gps, 4)
		if lat != nil && lon != nil {
			out.TieneGPS = true
			out.Latitud = *lat
			out.Longitud = *lon
			if e, ok := gps[1]; ok && strings.HasPrefix(l.texto(e), "S") {
				out.Latitud = -out.Latitud
			}
			if e, ok := gps[3]; ok && strings.HasPrefix(l.texto(e), "W") {
				out.Longitud = -out.Longitud
			}
			if v, ok := l.racional(gps, 6); ok {
				out.AltitudM = v
				out.TieneAltitud = true
				if ref, ok := l.primero(gps, 5); ok && ref == 1 {
					out.AltitudM = -v
				}
			}
		}
	}
	return out, nil
}

func grados(l *lector, gps map[uint16]entrada, tag uint16) *float64 {
	e, ok := gps[tag]
	if !ok {
		return nil
	}
	v := l.racionales(e)
	if len(v) < 3 {
		return nil
	}
	g := v[0] + v[1]/60 + v[2]/3600
	return &g
}

func registrar(l *lector, out *Datos, nombre string, m map[uint16]entrada) {
	for tag, e := range m {
		clave := nombre + ":0x" + strconv.FormatInt(int64(tag), 16)
		switch {
		case e.tipo == 2:
			out.Crudo[clave] = l.texto(e)
		case e.tipo == 5 || e.tipo == 10:
			partes := []string{}
			for _, v := range l.racionales(e) {
				partes = append(partes, strconv.FormatFloat(v, 'g', -1, 64))
			}
			out.Crudo[clave] = strings.Join(partes, ",")
		default:
			partes := []string{}
			for _, v := range l.enteros(e) {
				partes = append(partes, strconv.FormatInt(v, 10))
			}
			out.Crudo[clave] = strings.Join(partes, ",")
		}
	}
}
