// Package protobufwire implementa el formato cable básico de Protocol
// Buffers (capacidad 115) sin generación de código: varint, zigzag,
// fixed32/64, length-delimited, campos empaquetados y preservación de
// campos desconocidos para ida y vuelta exacta.
package protobufwire

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Tipos de cable.
const (
	WireVarint  = 0
	WireFixed64 = 1
	WireBytes   = 2
	WireFixed32 = 5
)

// Field es un campo decodificado genérico.
type Field struct {
	Number  int
	Wire    int
	Varint  uint64
	Bytes   []byte
	Fixed32 uint32
	Fixed64 uint64
}

// AppendVarint añade un varint sin signo.
func AppendVarint(dst []byte, v uint64) []byte {
	for v >= 0x80 {
		dst = append(dst, byte(v)|0x80)
		v >>= 7
	}
	return append(dst, byte(v))
}

// ConsumeVarint lee un varint; devuelve valor y bytes consumidos (0 si falla).
func ConsumeVarint(b []byte) (uint64, int) {
	var v uint64
	for i := 0; i < len(b) && i < 10; i++ {
		c := b[i]
		if i == 9 && c > 1 {
			return 0, 0 // desborda 64 bits
		}
		v |= uint64(c&0x7f) << (7 * i)
		if c < 0x80 {
			return v, i + 1
		}
	}
	return 0, 0
}

// ZigzagEncode codifica sint32/sint64; ZigzagDecode lo revierte.
func ZigzagEncode(v int64) uint64 { return uint64(v<<1) ^ uint64(v>>63) }
func ZigzagDecode(v uint64) int64 { return int64(v>>1) ^ -int64(v&1) }

// AppendTag añade la etiqueta campo+tipo.
func AppendTag(dst []byte, number, wire int) []byte {
	return AppendVarint(dst, uint64(number)<<3|uint64(wire))
}

// AppendInt64 codifica int32/int64/uint32/uint64/bool/enum (varint).
func AppendInt64(dst []byte, number int, v int64) []byte {
	return AppendVarint(AppendTag(dst, number, WireVarint), uint64(v))
}

// AppendSint codifica sint32/sint64 con zigzag.
func AppendSint(dst []byte, number int, v int64) []byte {
	return AppendVarint(AppendTag(dst, number, WireVarint), ZigzagEncode(v))
}

// AppendBool codifica un bool.
func AppendBool(dst []byte, number int, v bool) []byte {
	if v {
		return AppendInt64(dst, number, 1)
	}
	return AppendInt64(dst, number, 0)
}

// AppendBytes codifica bytes/string/mensaje embebido (length-delimited).
func AppendBytes(dst []byte, number int, b []byte) []byte {
	dst = AppendTag(dst, number, WireBytes)
	dst = AppendVarint(dst, uint64(len(b)))
	return append(dst, b...)
}

// AppendString codifica un string.
func AppendString(dst []byte, number int, s string) []byte {
	return AppendBytes(dst, number, []byte(s))
}

// AppendDouble codifica double (fixed64); AppendFloat, float (fixed32).
func AppendDouble(dst []byte, number int, f float64) []byte {
	dst = AppendTag(dst, number, WireFixed64)
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], math.Float64bits(f))
	return append(dst, buf[:]...)
}

func AppendFloat(dst []byte, number int, f float32) []byte {
	dst = AppendTag(dst, number, WireFixed32)
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], math.Float32bits(f))
	return append(dst, buf[:]...)
}

// AppendPackedVarints codifica un repeated numérico empaquetado.
func AppendPackedVarints(dst []byte, number int, vals []uint64) []byte {
	var payload []byte
	for _, v := range vals {
		payload = AppendVarint(payload, v)
	}
	return AppendBytes(dst, number, payload)
}

// AppendPackedSints codifica repeated sint empaquetado.
func AppendPackedSints(dst []byte, number int, vals []int64) []byte {
	u := make([]uint64, len(vals))
	for i, v := range vals {
		u[i] = ZigzagEncode(v)
	}
	return AppendPackedVarints(dst, number, u)
}

// Decode parsea todos los campos de un mensaje. Rechaza tipos de cable
// obsoletos (grupos 3/4) y longitudes que desbordan el búfer.
func Decode(b []byte) ([]Field, error) {
	var fields []Field
	for len(b) > 0 {
		tag, n := ConsumeVarint(b)
		if n == 0 {
			return nil, fmt.Errorf("etiqueta varint inválida")
		}
		b = b[n:]
		number, wire := int(tag>>3), int(tag&7)
		if number <= 0 {
			return nil, fmt.Errorf("número de campo inválido %d", number)
		}
		f := Field{Number: number, Wire: wire}
		switch wire {
		case WireVarint:
			v, n := ConsumeVarint(b)
			if n == 0 {
				return nil, fmt.Errorf("varint truncado en campo %d", number)
			}
			f.Varint = v
			b = b[n:]
		case WireFixed64:
			if len(b) < 8 {
				return nil, fmt.Errorf("fixed64 truncado en campo %d", number)
			}
			f.Fixed64 = binary.LittleEndian.Uint64(b)
			b = b[8:]
		case WireFixed32:
			if len(b) < 4 {
				return nil, fmt.Errorf("fixed32 truncado en campo %d", number)
			}
			f.Fixed32 = binary.LittleEndian.Uint32(b)
			b = b[4:]
		case WireBytes:
			l, n := ConsumeVarint(b)
			if n == 0 {
				return nil, fmt.Errorf("longitud truncada en campo %d", number)
			}
			b = b[n:]
			if l > uint64(len(b)) {
				return nil, fmt.Errorf("campo %d declara %d bytes y quedan %d", number, l, len(b))
			}
			f.Bytes = append([]byte(nil), b[:l]...)
			b = b[l:]
		default:
			return nil, fmt.Errorf("tipo de cable no soportado %d en campo %d", wire, number)
		}
		fields = append(fields, f)
	}
	return fields, nil
}

// Encode re-codifica campos decodificados (ida y vuelta de desconocidos).
func Encode(fields []Field) []byte {
	var out []byte
	for _, f := range fields {
		out = AppendTag(out, f.Number, f.Wire)
		switch f.Wire {
		case WireVarint:
			out = AppendVarint(out, f.Varint)
		case WireFixed64:
			var buf [8]byte
			binary.LittleEndian.PutUint64(buf[:], f.Fixed64)
			out = append(out, buf[:]...)
		case WireFixed32:
			var buf [4]byte
			binary.LittleEndian.PutUint32(buf[:], f.Fixed32)
			out = append(out, buf[:]...)
		case WireBytes:
			out = AppendVarint(out, uint64(len(f.Bytes)))
			out = append(out, f.Bytes...)
		}
	}
	return out
}

// Get devuelve los campos con ese número.
func Get(fields []Field, number int) []Field {
	var out []Field
	for _, f := range fields {
		if f.Number == number {
			out = append(out, f)
		}
	}
	return out
}

// UnpackVarints decodifica el payload de un campo empaquetado.
func UnpackVarints(b []byte) ([]uint64, error) {
	var out []uint64
	for len(b) > 0 {
		v, n := ConsumeVarint(b)
		if n == 0 {
			return nil, fmt.Errorf("varint empaquetado inválido")
		}
		out = append(out, v)
		b = b[n:]
	}
	return out, nil
}

// AsString interpreta un campo length-delimited como string.
func (f Field) AsString() string { return string(f.Bytes) }

// AsSint interpreta un varint como sint con zigzag.
func (f Field) AsSint() int64 { return ZigzagDecode(f.Varint) }

// AsDouble interpreta fixed64 como double; AsFloat fixed32 como float.
func (f Field) AsDouble() float64 { return math.Float64frombits(f.Fixed64) }
func (f Field) AsFloat() float32  { return math.Float32frombits(f.Fixed32) }
