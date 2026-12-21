// Package msgpack implementa el códec MessagePack (capacidad 116) con la
// codificación canónica más corta, como msgpack de Python: nil, bool,
// enteros con signo y sin signo, flotantes 32/64, str, bin, arreglos,
// mapas y ext (incluido timestamp -1).
package msgpack

import (
	"encoding/binary"
	"fmt"
	"math"
	"sort"
	"time"
)

// Ext es un valor de extensión MessagePack.
type Ext struct {
	Type int8
	Data []byte
}

// Marshal codifica valores Go: nil, bool, int*, uint*, float32/64, string,
// []byte, []any, map[string]any, map[any]any, Ext y time.Time.
func Marshal(v any) ([]byte, error) {
	return appendValue(nil, v)
}

func appendValue(dst []byte, v any) ([]byte, error) {
	switch t := v.(type) {
	case nil:
		return append(dst, 0xc0), nil
	case bool:
		if t {
			return append(dst, 0xc3), nil
		}
		return append(dst, 0xc2), nil
	case int:
		return appendInt(dst, int64(t)), nil
	case int8:
		return appendInt(dst, int64(t)), nil
	case int16:
		return appendInt(dst, int64(t)), nil
	case int32:
		return appendInt(dst, int64(t)), nil
	case int64:
		return appendInt(dst, t), nil
	case uint:
		return appendUint(dst, uint64(t)), nil
	case uint8:
		return appendUint(dst, uint64(t)), nil
	case uint16:
		return appendUint(dst, uint64(t)), nil
	case uint32:
		return appendUint(dst, uint64(t)), nil
	case uint64:
		return appendUint(dst, t), nil
	case float32:
		dst = append(dst, 0xca)
		var buf [4]byte
		binary.BigEndian.PutUint32(buf[:], math.Float32bits(t))
		return append(dst, buf[:]...), nil
	case float64:
		dst = append(dst, 0xcb)
		var buf [8]byte
		binary.BigEndian.PutUint64(buf[:], math.Float64bits(t))
		return append(dst, buf[:]...), nil
	case string:
		dst = appendStrHeader(dst, len(t))
		return append(dst, t...), nil
	case []byte:
		dst = appendBinHeader(dst, len(t))
		return append(dst, t...), nil
	case []any:
		dst = appendArrayHeader(dst, len(t))
		var err error
		for _, e := range t {
			dst, err = appendValue(dst, e)
			if err != nil {
				return nil, err
			}
		}
		return dst, nil
	case map[string]any:
		dst = appendMapHeader(dst, len(t))
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys) // determinista; msgpack-python conserva inserción
		var err error
		for _, k := range keys {
			dst, err = appendValue(dst, k)
			if err != nil {
				return nil, err
			}
			dst, err = appendValue(dst, t[k])
			if err != nil {
				return nil, err
			}
		}
		return dst, nil
	case map[any]any:
		dst = appendMapHeader(dst, len(t))
		var err error
		for k, val := range t {
			dst, err = appendValue(dst, k)
			if err != nil {
				return nil, err
			}
			dst, err = appendValue(dst, val)
			if err != nil {
				return nil, err
			}
		}
		return dst, nil
	case Ext:
		return appendExt(dst, t), nil
	case time.Time:
		return appendTimestamp(dst, t), nil
	default:
		return nil, fmt.Errorf("tipo no soportado en MessagePack: %T", v)
	}
}

func appendInt(dst []byte, v int64) []byte {
	if v >= 0 {
		return appendUint(dst, uint64(v))
	}
	switch {
	case v >= -32:
		return append(dst, byte(v))
	case v >= math.MinInt8:
		return append(dst, 0xd0, byte(v))
	case v >= math.MinInt16:
		dst = append(dst, 0xd1)
		var buf [2]byte
		binary.BigEndian.PutUint16(buf[:], uint16(v))
		return append(dst, buf[:]...)
	case v >= math.MinInt32:
		dst = append(dst, 0xd2)
		var buf [4]byte
		binary.BigEndian.PutUint32(buf[:], uint32(v))
		return append(dst, buf[:]...)
	default:
		dst = append(dst, 0xd3)
		var buf [8]byte
		binary.BigEndian.PutUint64(buf[:], uint64(v))
		return append(dst, buf[:]...)
	}
}

func appendUint(dst []byte, v uint64) []byte {
	switch {
	case v <= 0x7f:
		return append(dst, byte(v))
	case v <= math.MaxUint8:
		return append(dst, 0xcc, byte(v))
	case v <= math.MaxUint16:
		dst = append(dst, 0xcd)
		var buf [2]byte
		binary.BigEndian.PutUint16(buf[:], uint16(v))
		return append(dst, buf[:]...)
	case v <= math.MaxUint32:
		dst = append(dst, 0xce)
		var buf [4]byte
		binary.BigEndian.PutUint32(buf[:], uint32(v))
		return append(dst, buf[:]...)
	default:
		dst = append(dst, 0xcf)
		var buf [8]byte
		binary.BigEndian.PutUint64(buf[:], v)
		return append(dst, buf[:]...)
	}
}

func appendStrHeader(dst []byte, n int) []byte {
	switch {
	case n < 32:
		return append(dst, 0xa0|byte(n))
	case n <= math.MaxUint8:
		return append(dst, 0xd9, byte(n))
	case n <= math.MaxUint16:
		dst = append(dst, 0xda)
		var buf [2]byte
		binary.BigEndian.PutUint16(buf[:], uint16(n))
		return append(dst, buf[:]...)
	default:
		dst = append(dst, 0xdb)
		var buf [4]byte
		binary.BigEndian.PutUint32(buf[:], uint32(n))
		return append(dst, buf[:]...)
	}
}

func appendBinHeader(dst []byte, n int) []byte {
	switch {
	case n <= math.MaxUint8:
		return append(dst, 0xc4, byte(n))
	case n <= math.MaxUint16:
		dst = append(dst, 0xc5)
		var buf [2]byte
		binary.BigEndian.PutUint16(buf[:], uint16(n))
		return append(dst, buf[:]...)
	default:
		dst = append(dst, 0xc6)
		var buf [4]byte
		binary.BigEndian.PutUint32(buf[:], uint32(n))
		return append(dst, buf[:]...)
	}
}

func appendArrayHeader(dst []byte, n int) []byte {
	switch {
	case n < 16:
		return append(dst, 0x90|byte(n))
	case n <= math.MaxUint16:
		dst = append(dst, 0xdc)
		var buf [2]byte
		binary.BigEndian.PutUint16(buf[:], uint16(n))
		return append(dst, buf[:]...)
	default:
		dst = append(dst, 0xdd)
		var buf [4]byte
		binary.BigEndian.PutUint32(buf[:], uint32(n))
		return append(dst, buf[:]...)
	}
}

func appendMapHeader(dst []byte, n int) []byte {
	switch {
	case n < 16:
		return append(dst, 0x80|byte(n))
	case n <= math.MaxUint16:
		dst = append(dst, 0xde)
		var buf [2]byte
		binary.BigEndian.PutUint16(buf[:], uint16(n))
		return append(dst, buf[:]...)
	default:
		dst = append(dst, 0xdf)
		var buf [4]byte
		binary.BigEndian.PutUint32(buf[:], uint32(n))
		return append(dst, buf[:]...)
	}
}

func appendExt(dst []byte, e Ext) []byte {
	n := len(e.Data)
	switch n {
	case 1:
		dst = append(dst, 0xd4)
	case 2:
		dst = append(dst, 0xd5)
	case 4:
		dst = append(dst, 0xd6)
	case 8:
		dst = append(dst, 0xd7)
	case 16:
		dst = append(dst, 0xd8)
	default:
		switch {
		case n <= math.MaxUint8:
			dst = append(dst, 0xc7, byte(n))
		case n <= math.MaxUint16:
			dst = append(dst, 0xc8)
			var buf [2]byte
			binary.BigEndian.PutUint16(buf[:], uint16(n))
			dst = append(dst, buf[:]...)
		default:
			dst = append(dst, 0xc9)
			var buf [4]byte
			binary.BigEndian.PutUint32(buf[:], uint32(n))
			dst = append(dst, buf[:]...)
		}
	}
	dst = append(dst, byte(e.Type))
	return append(dst, e.Data...)
}

func appendTimestamp(dst []byte, t time.Time) []byte {
	sec := t.Unix()
	nsec := uint64(t.Nanosecond())
	if nsec == 0 && sec >= 0 && sec <= math.MaxUint32 {
		var buf [4]byte
		binary.BigEndian.PutUint32(buf[:], uint32(sec))
		return appendExt(dst, Ext{Type: -1, Data: buf[:]})
	}
	if sec >= 0 && sec < (1<<34) {
		v := nsec<<34 | uint64(sec)
		var buf [8]byte
		binary.BigEndian.PutUint64(buf[:], v)
		return appendExt(dst, Ext{Type: -1, Data: buf[:]})
	}
	var buf [12]byte
	binary.BigEndian.PutUint32(buf[:4], uint32(nsec))
	binary.BigEndian.PutUint64(buf[4:], uint64(sec))
	return appendExt(dst, Ext{Type: -1, Data: buf[:]})
}

// Unmarshal decodifica un valor. Mapas con claves string vuelven como
// map[string]any; otros como map[any]any. Enteros: int64 o uint64.
func Unmarshal(b []byte) (any, error) {
	d := &decoder{b: b}
	v, err := d.value(0)
	if err != nil {
		return nil, err
	}
	if d.i != len(b) {
		return nil, fmt.Errorf("sobran %d bytes tras el valor MessagePack", len(b)-d.i)
	}
	return v, nil
}

type decoder struct {
	b []byte
	i int
}

func (d *decoder) take(n int) ([]byte, error) {
	if d.i+n > len(d.b) {
		return nil, fmt.Errorf("MessagePack truncado")
	}
	out := d.b[d.i : d.i+n]
	d.i += n
	return out, nil
}

func (d *decoder) u8() (int, error) {
	b, err := d.take(1)
	if err != nil {
		return 0, err
	}
	return int(b[0]), nil
}

func (d *decoder) u16() (int, error) {
	b, err := d.take(2)
	if err != nil {
		return 0, err
	}
	return int(binary.BigEndian.Uint16(b)), nil
}

func (d *decoder) u32() (int, error) {
	b, err := d.take(4)
	if err != nil {
		return 0, err
	}
	return int(binary.BigEndian.Uint32(b)), nil
}

func (d *decoder) value(depth int) (any, error) {
	if depth > 512 {
		return nil, fmt.Errorf("MessagePack demasiado anidado")
	}
	head, err := d.u8()
	if err != nil {
		return nil, err
	}
	switch {
	case head <= 0x7f:
		return int64(head), nil
	case head >= 0xe0:
		return int64(int8(head)), nil
	case head >= 0x90 && head <= 0x9f:
		return d.array(head&0x0f, depth)
	case head >= 0x80 && head <= 0x8f:
		return d.mapping(head&0x0f, depth)
	case head >= 0xa0 && head <= 0xbf:
		b, err := d.take(head & 0x1f)
		return string(b), err
	}
	switch head {
	case 0xc0:
		return nil, nil
	case 0xc2:
		return false, nil
	case 0xc3:
		return true, nil
	case 0xc1:
		return nil, fmt.Errorf("byte 0xc1 reservado en MessagePack")
	case 0xcc:
		n, err := d.u8()
		return int64(n), err
	case 0xcd:
		n, err := d.u16()
		return int64(n), err
	case 0xce:
		b, err := d.take(4)
		if err != nil {
			return nil, err
		}
		return int64(binary.BigEndian.Uint32(b)), nil
	case 0xcf:
		b, err := d.take(8)
		if err != nil {
			return nil, err
		}
		return binary.BigEndian.Uint64(b), nil
	case 0xd0:
		n, err := d.u8()
		return int64(int8(n)), err
	case 0xd1:
		n, err := d.u16()
		return int64(int16(n)), err
	case 0xd2:
		b, err := d.take(4)
		if err != nil {
			return nil, err
		}
		return int64(int32(binary.BigEndian.Uint32(b))), nil
	case 0xd3:
		b, err := d.take(8)
		if err != nil {
			return nil, err
		}
		return int64(binary.BigEndian.Uint64(b)), nil
	case 0xca:
		b, err := d.take(4)
		if err != nil {
			return nil, err
		}
		return float64(math.Float32frombits(binary.BigEndian.Uint32(b))), nil
	case 0xcb:
		b, err := d.take(8)
		if err != nil {
			return nil, err
		}
		return math.Float64frombits(binary.BigEndian.Uint64(b)), nil
	case 0xd9:
		n, err := d.u8()
		if err != nil {
			return nil, err
		}
		b, err := d.take(n)
		return string(b), err
	case 0xda:
		n, err := d.u16()
		if err != nil {
			return nil, err
		}
		b, err := d.take(n)
		return string(b), err
	case 0xdb:
		n, err := d.u32()
		if err != nil {
			return nil, err
		}
		b, err := d.take(n)
		return string(b), err
	case 0xc4:
		n, err := d.u8()
		if err != nil {
			return nil, err
		}
		b, err := d.take(n)
		return append([]byte(nil), b...), err
	case 0xc5:
		n, err := d.u16()
		if err != nil {
			return nil, err
		}
		b, err := d.take(n)
		return append([]byte(nil), b...), err
	case 0xc6:
		n, err := d.u32()
		if err != nil {
			return nil, err
		}
		b, err := d.take(n)
		return append([]byte(nil), b...), err
	case 0xdc:
		n, err := d.u16()
		if err != nil {
			return nil, err
		}
		return d.array(n, depth)
	case 0xdd:
		n, err := d.u32()
		if err != nil {
			return nil, err
		}
		return d.array(n, depth)
	case 0xde:
		n, err := d.u16()
		if err != nil {
			return nil, err
		}
		return d.mapping(n, depth)
	case 0xdf:
		n, err := d.u32()
		if err != nil {
			return nil, err
		}
		return d.mapping(n, depth)
	case 0xd4, 0xd5, 0xd6, 0xd7, 0xd8:
		sizes := map[int]int{0xd4: 1, 0xd5: 2, 0xd6: 4, 0xd7: 8, 0xd8: 16}
		return d.ext(sizes[head])
	case 0xc7:
		n, err := d.u8()
		if err != nil {
			return nil, err
		}
		return d.ext(n)
	case 0xc8:
		n, err := d.u16()
		if err != nil {
			return nil, err
		}
		return d.ext(n)
	case 0xc9:
		n, err := d.u32()
		if err != nil {
			return nil, err
		}
		return d.ext(n)
	}
	return nil, fmt.Errorf("byte MessagePack desconocido 0x%02x", head)
}

func (d *decoder) array(n, depth int) (any, error) {
	out := make([]any, 0, n)
	for i := 0; i < n; i++ {
		v, err := d.value(depth + 1)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func (d *decoder) mapping(n, depth int) (any, error) {
	strMap := map[string]any{}
	anyMap := map[any]any{}
	allStr := true
	for i := 0; i < n; i++ {
		k, err := d.value(depth + 1)
		if err != nil {
			return nil, err
		}
		v, err := d.value(depth + 1)
		if err != nil {
			return nil, err
		}
		if ks, ok := k.(string); ok {
			strMap[ks] = v
		} else {
			allStr = false
		}
		anyMap[k] = v
	}
	if allStr {
		return strMap, nil
	}
	return anyMap, nil
}

func (d *decoder) ext(n int) (any, error) {
	tb, err := d.take(1)
	if err != nil {
		return nil, err
	}
	data, err := d.take(n)
	if err != nil {
		return nil, err
	}
	typ := int8(tb[0])
	if typ == -1 {
		switch n {
		case 4:
			return time.Unix(int64(binary.BigEndian.Uint32(data)), 0).UTC(), nil
		case 8:
			v := binary.BigEndian.Uint64(data)
			return time.Unix(int64(v&((1<<34)-1)), int64(v>>34)).UTC(), nil
		case 12:
			nsec := binary.BigEndian.Uint32(data[:4])
			sec := int64(binary.BigEndian.Uint64(data[4:]))
			return time.Unix(sec, int64(nsec)).UTC(), nil
		}
	}
	return Ext{Type: typ, Data: append([]byte(nil), data...)}, nil
}
