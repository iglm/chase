// Package parquetarrow: lector columnar acotado, solo stdlib.
//
// Subconjunto Parquet soportado (documentado, todo lo demás = error declarado):
//   - esquema plano (sin anidamiento), campos REQUIRED u OPTIONAL
//   - tipos BOOLEAN, INT32, INT64, FLOAT, DOUBLE, BYTE_ARRAY, FIXED_LEN_BYTE_ARRAY
//   - codificación PLAIN en páginas de datos v1; niveles de definición RLE/bit-packed-hybrid
//   - códec UNCOMPRESSED (0) o GZIP (2). SNAPPY/ZSTD/LZ4: error, no se finge.
//   - metadatos Thrift Compact Protocol del pie (FileMetaData) completos para lo anterior.
//
// Arrow: lector de metadatos IPC (pie + esquema FlatBuffers: nombres/nulabilidad/tipo)
// y tabla columnar en memoria con exportación CSV. Los buffers Arrow completos
// quedan fuera del subconjunto y se declaran.
package parquetarrow

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
)

type Tipo int

const (
	Boolean Tipo = iota
	Int32
	Int64
	Float
	Double
	ByteArray
	FixedLenByteArray
)

func (t Tipo) String() string {
	return []string{"BOOLEAN", "INT32", "INT64", "FLOAT", "DOUBLE", "BYTE_ARRAY", "FIXED_LEN_BYTE_ARRAY"}[t]
}

type Columna struct {
	Nombre     string
	Tipo       Tipo
	Opcional   bool
	LongFija   int
	Valores    []any // nil = nulo; int64/float64/bool/string
	Codec      int
	NumValores int64
}

type Tabla struct {
	Columnas  []Columna
	NumFilas  int64
	CreadoPor string
	Version   int32
}

func (t *Tabla) CSV() string {
	var b strings.Builder
	nombres := make([]string, len(t.Columnas))
	for i, c := range t.Columnas {
		nombres[i] = c.Nombre
	}
	b.WriteString(strings.Join(nombres, ",") + "\n")
	for r := int64(0); r < t.NumFilas; r++ {
		celdas := make([]string, len(t.Columnas))
		for i, c := range t.Columnas {
			if r < int64(len(c.Valores)) && c.Valores[r] != nil {
				celdas[i] = fmt.Sprint(c.Valores[r])
			}
		}
		b.WriteString(strings.Join(celdas, ",") + "\n")
	}
	return b.String()
}

// ---- Thrift Compact Protocol: decodificador genérico ----
type tval struct {
	kind   byte // 's' struct,'l' list,'i' int,'b' bool,'x' bytes,'d' double
	i      int64
	b      bool
	by     []byte
	d      float64
	list   []*tval
	fields map[int16]*tval
}

type tdec struct {
	data []byte
	pos  int
}

func (d *tdec) byte() (byte, error) {
	if d.pos >= len(d.data) {
		return 0, io.ErrUnexpectedEOF
	}
	c := d.data[d.pos]
	d.pos++
	return c, nil
}
func (d *tdec) varint() (uint64, error) {
	var v uint64
	var s uint
	for {
		c, err := d.byte()
		if err != nil {
			return 0, err
		}
		v |= uint64(c&0x7f) << s
		if c&0x80 == 0 {
			return v, nil
		}
		s += 7
		if s > 63 {
			return 0, errors.New("varint demasiado largo")
		}
	}
}
func zigzag(v uint64) int64 { return int64(v>>1) ^ -int64(v&1) }

const (
	ctStop   = 0
	ctTrue   = 1
	ctFalse  = 2
	ctByte   = 3
	ctI16    = 4
	ctI32    = 5
	ctI64    = 6
	ctDouble = 7
	ctBinary = 8
	ctList   = 9
	ctSet    = 10
	ctMap    = 11
	ctStruct = 12
)

func (d *tdec) valor(ct byte) (*tval, error) {
	switch ct {
	case ctTrue:
		return &tval{kind: 'b', b: true}, nil
	case ctFalse:
		return &tval{kind: 'b'}, nil
	case ctByte:
		c, err := d.byte()
		return &tval{kind: 'i', i: int64(int8(c))}, err
	case ctI16, ctI32, ctI64:
		v, err := d.varint()
		return &tval{kind: 'i', i: zigzag(v)}, err
	case ctDouble:
		if d.pos+8 > len(d.data) {
			return nil, io.ErrUnexpectedEOF
		}
		bits := binary.LittleEndian.Uint64(d.data[d.pos:])
		d.pos += 8
		return &tval{kind: 'd', d: math.Float64frombits(bits)}, nil
	case ctBinary:
		n, err := d.varint()
		if err != nil || d.pos+int(n) > len(d.data) {
			return nil, io.ErrUnexpectedEOF
		}
		by := append([]byte(nil), d.data[d.pos:d.pos+int(n)]...)
		d.pos += int(n)
		return &tval{kind: 'x', by: by}, nil
	case ctList, ctSet:
		h, err := d.byte()
		if err != nil {
			return nil, err
		}
		size := int(h >> 4)
		et := h & 0x0f
		if size == 15 {
			n, err := d.varint()
			if err != nil {
				return nil, err
			}
			size = int(n)
		}
		out := &tval{kind: 'l'}
		for i := 0; i < size; i++ {
			v, err := d.valor(et)
			if err != nil {
				return nil, err
			}
			out.list = append(out.list, v)
		}
		return out, nil
	case ctMap:
		n, err := d.varint()
		if err != nil {
			return nil, err
		}
		out := &tval{kind: 'l'}
		if n == 0 {
			return out, nil
		}
		kv, err := d.byte()
		if err != nil {
			return nil, err
		}
		for i := uint64(0); i < n; i++ {
			k, err := d.valor(kv >> 4)
			if err != nil {
				return nil, err
			}
			v, err := d.valor(kv & 0x0f)
			if err != nil {
				return nil, err
			}
			out.list = append(out.list, k, v)
		}
		return out, nil
	case ctStruct:
		return d.estructura()
	}
	return nil, fmt.Errorf("tipo compacto desconocido %d", ct)
}

func (d *tdec) estructura() (*tval, error) {
	out := &tval{kind: 's', fields: map[int16]*tval{}}
	var last int16
	for {
		h, err := d.byte()
		if err != nil {
			return nil, err
		}
		if h == 0 {
			return out, nil
		}
		ct := h & 0x0f
		delta := int16(h >> 4)
		var fid int16
		if delta == 0 {
			// i16 big-endian
			if d.pos+2 > len(d.data) {
				return nil, io.ErrUnexpectedEOF
			}
			fid = int16(binary.BigEndian.Uint16(d.data[d.pos:]))
			d.pos += 2
		} else {
			fid = last + delta
		}
		last = fid
		v, err := d.valor(ct)
		if err != nil {
			return nil, err
		}
		out.fields[fid] = v
	}
}

func (v *tval) f(id int16) *tval {
	if v == nil {
		return nil
	}
	return v.fields[id]
}
func (v *tval) entero() int64 {
	if v == nil {
		return 0
	}
	return v.i
}
func (v *tval) texto() string {
	if v == nil {
		return ""
	}
	return string(v.by)
}

// ---- Lectura Parquet ----
var ErrFueraDeSubconjunto = errors.New("fuera del subconjunto Parquet documentado")

func LeerParquet(data []byte) (*Tabla, error) {
	if len(data) < 12 || string(data[:4]) != "PAR1" || string(data[len(data)-4:]) != "PAR1" {
		return nil, errors.New("no es Parquet (magia PAR1 ausente)")
	}
	metaLen := int(binary.LittleEndian.Uint32(data[len(data)-8:]))
	if metaLen <= 0 || 4+metaLen > len(data)-8 {
		return nil, errors.New("longitud de metadatos inválida")
	}
	metaBytes := data[len(data)-8-metaLen : len(data)-8]
	dec := &tdec{data: metaBytes}
	meta, err := dec.estructura()
	if err != nil {
		return nil, fmt.Errorf("metadatos thrift: %w", err)
	}
	tabla := &Tabla{Version: int32(meta.f(1).entero()), NumFilas: meta.f(3).entero(), CreadoPor: meta.f(7).texto()}
	esquema := meta.f(2)
	if esquema == nil || len(esquema.list) == 0 {
		return nil, errors.New("sin esquema")
	}
	// primer elemento = raíz
	for _, el := range esquema.list[1:] {
		if el.f(5).entero() > 0 {
			return nil, fmt.Errorf("%w: esquema anidado %s", ErrFueraDeSubconjunto, el.f(4).texto())
		}
		col := Columna{Nombre: el.f(4).texto(), Tipo: Tipo(el.f(1).entero()), LongFija: int(el.f(2).entero())}
		if el.f(3) != nil && el.f(3).entero() == 1 { // OPTIONAL
			col.Opcional = true
		} else if el.f(3) != nil && el.f(3).entero() == 2 {
			return nil, fmt.Errorf("%w: REPEATED %s", ErrFueraDeSubconjunto, col.Nombre)
		}
		tabla.Columnas = append(tabla.Columnas, col)
	}
	grupos := meta.f(4)
	if grupos == nil {
		return tabla, nil
	}
	for _, rg := range grupos.list {
		cols := rg.f(1)
		if cols == nil || len(cols.list) != len(tabla.Columnas) {
			return nil, errors.New("grupo de filas con columnas distintas al esquema")
		}
		for ci, chunk := range cols.list {
			md := chunk.f(3)
			if md == nil {
				return nil, errors.New("columna sin metadatos")
			}
			codec := int(md.f(4).entero())
			tabla.Columnas[ci].Codec = codec
			tabla.Columnas[ci].NumValores = md.f(5).entero()
			if codec != 0 && codec != 2 {
				return nil, fmt.Errorf("%w: códec %d (solo UNCOMPRESSED/GZIP)", ErrFueraDeSubconjunto, codec)
			}
			offset := md.f(9).entero()
			if md.f(11) != nil && md.f(11).entero() > 0 && md.f(11).entero() < offset {
				return nil, fmt.Errorf("%w: página diccionario en %s", ErrFueraDeSubconjunto, tabla.Columnas[ci].Nombre)
			}
			totalComp := md.f(7).entero()
			if offset < 4 || offset+totalComp > int64(len(data)) {
				return nil, errors.New("chunk fuera del archivo")
			}
			vals, err := leerChunk(data[offset:offset+totalComp], &tabla.Columnas[ci], rg.f(3).entero(), codec)
			if err != nil {
				return nil, err
			}
			tabla.Columnas[ci].Valores = append(tabla.Columnas[ci].Valores, vals...)
		}
	}
	return tabla, nil
}

func leerChunk(chunk []byte, col *Columna, numFilas int64, codec int) ([]any, error) {
	// Una o más páginas de datos v1 hasta completar numFilas valores.
	var out []any
	pos := 0
	for int64(len(out)) < numFilas {
		if pos >= len(chunk) {
			return nil, io.ErrUnexpectedEOF
		}
		dec := &tdec{data: chunk[pos:]}
		hdr, err := dec.estructura()
		if err != nil {
			return nil, fmt.Errorf("cabecera de página: %w", err)
		}
		pos += dec.pos
		// PageHeader: 1 tipo,2 uncompressed_page_size,3 compressed_page_size,5 data_page_header
		if hdr.f(1).entero() != 0 {
			return nil, fmt.Errorf("%w: tipo de página %d", ErrFueraDeSubconjunto, hdr.f(1).entero())
		}
		compSize := int(hdr.f(3).entero())
		if pos+compSize > len(chunk) {
			return nil, io.ErrUnexpectedEOF
		}
		pagina := chunk[pos : pos+compSize]
		pos += compSize
		if codec == 2 {
			r, err := gzip.NewReader(bytes.NewReader(pagina))
			if err != nil {
				return nil, err
			}
			pagina, err = io.ReadAll(r)
			if err != nil {
				return nil, err
			}
		}
		dph := hdr.f(5)
		if dph == nil {
			return nil, errors.New("sin data_page_header")
		}
		n := int(dph.f(1).entero())
		if dph.f(2).entero() != 0 { // PLAIN=0
			return nil, fmt.Errorf("%w: codificación de valores %d (solo PLAIN)", ErrFueraDeSubconjunto, dph.f(2).entero())
		}
		p := 0
		var defs []int
		if col.Opcional {
			// RLE/bit-packed hybrid con longitud prefijada i32, ancho 1 bit
			if len(pagina) < 4 {
				return nil, io.ErrUnexpectedEOF
			}
			l := int(binary.LittleEndian.Uint32(pagina))
			if 4+l > len(pagina) {
				return nil, io.ErrUnexpectedEOF
			}
			defs, err = decodificarRLE(pagina[4:4+l], 1, n)
			if err != nil {
				return nil, err
			}
			p = 4 + l
		} else {
			defs = make([]int, n)
			for i := range defs {
				defs[i] = 1
			}
		}
		noNulos := 0
		for _, d := range defs {
			if d == 1 {
				noNulos++
			}
		}
		vals, consumidos, err := leerPLAIN(pagina[p:], col, noNulos)
		if err != nil {
			return nil, err
		}
		_ = consumidos
		vi := 0
		for _, d := range defs {
			if d == 1 {
				out = append(out, vals[vi])
				vi++
			} else {
				out = append(out, nil)
			}
		}
	}
	return out, nil
}

func decodificarRLE(data []byte, ancho, n int) ([]int, error) {
	out := make([]int, 0, n)
	pos := 0
	leerVarint := func() (uint64, error) {
		var v uint64
		var s uint
		for {
			if pos >= len(data) {
				return 0, io.ErrUnexpectedEOF
			}
			c := data[pos]
			pos++
			v |= uint64(c&0x7f) << s
			if c&0x80 == 0 {
				return v, nil
			}
			s += 7
		}
	}
	anchoBytes := (ancho + 7) / 8
	for len(out) < n {
		cab, err := leerVarint()
		if err != nil {
			return nil, err
		}
		if cab&1 == 0 { // RLE run
			cuenta := int(cab >> 1)
			if pos+anchoBytes > len(data) {
				return nil, io.ErrUnexpectedEOF
			}
			v := 0
			for i := 0; i < anchoBytes; i++ {
				v |= int(data[pos+i]) << (8 * i)
			}
			pos += anchoBytes
			for i := 0; i < cuenta && len(out) < n; i++ {
				out = append(out, v)
			}
		} else { // bit-packed: grupos de 8
			grupos := int(cab >> 1)
			total := grupos * 8
			bits := 0
			acum := 0
			leidos := 0
			for leidos < total {
				for bits < ancho {
					if pos >= len(data) {
						return nil, io.ErrUnexpectedEOF
					}
					acum |= int(data[pos]) << bits
					pos++
					bits += 8
				}
				v := acum & ((1 << ancho) - 1)
				acum >>= ancho
				bits -= ancho
				leidos++
				if len(out) < n {
					out = append(out, v)
				}
			}
		}
	}
	return out, nil
}

func leerPLAIN(data []byte, col *Columna, n int) ([]any, int, error) {
	out := make([]any, 0, n)
	p := 0
	necesita := func(k int) error {
		if p+k > len(data) {
			return io.ErrUnexpectedEOF
		}
		return nil
	}
	switch col.Tipo {
	case Boolean:
		for i := 0; i < n; i++ {
			if err := necesita(i/8 + 1); err != nil {
				return nil, 0, err
			}
			out = append(out, data[i/8]>>(uint(i)%8)&1 == 1)
		}
		p = (n + 7) / 8
	case Int32:
		for i := 0; i < n; i++ {
			if err := necesita(4); err != nil {
				return nil, 0, err
			}
			out = append(out, int64(int32(binary.LittleEndian.Uint32(data[p:]))))
			p += 4
		}
	case Int64:
		for i := 0; i < n; i++ {
			if err := necesita(8); err != nil {
				return nil, 0, err
			}
			out = append(out, int64(binary.LittleEndian.Uint64(data[p:])))
			p += 8
		}
	case Float:
		for i := 0; i < n; i++ {
			if err := necesita(4); err != nil {
				return nil, 0, err
			}
			out = append(out, float64(math.Float32frombits(binary.LittleEndian.Uint32(data[p:]))))
			p += 4
		}
	case Double:
		for i := 0; i < n; i++ {
			if err := necesita(8); err != nil {
				return nil, 0, err
			}
			out = append(out, math.Float64frombits(binary.LittleEndian.Uint64(data[p:])))
			p += 8
		}
	case ByteArray:
		for i := 0; i < n; i++ {
			if err := necesita(4); err != nil {
				return nil, 0, err
			}
			l := int(binary.LittleEndian.Uint32(data[p:]))
			p += 4
			if err := necesita(l); err != nil {
				return nil, 0, err
			}
			out = append(out, string(data[p:p+l]))
			p += l
		}
	case FixedLenByteArray:
		for i := 0; i < n; i++ {
			if err := necesita(col.LongFija); err != nil {
				return nil, 0, err
			}
			out = append(out, string(data[p:p+col.LongFija]))
			p += col.LongFija
		}
	default:
		return nil, 0, fmt.Errorf("%w: tipo %d", ErrFueraDeSubconjunto, col.Tipo)
	}
	return out, p, nil
}

// ---- Escritor del mismo subconjunto (para paridad sintética y datasets propios) ----
type tenc struct{ buf bytes.Buffer }

func (e *tenc) varint(v uint64) {
	for {
		c := byte(v & 0x7f)
		v >>= 7
		if v == 0 {
			e.buf.WriteByte(c)
			return
		}
		e.buf.WriteByte(c | 0x80)
	}
}
func (e *tenc) campo(last *int16, fid int16, ct byte) {
	delta := fid - *last
	if delta > 0 && delta <= 15 {
		e.buf.WriteByte(byte(delta)<<4 | ct)
	} else {
		e.buf.WriteByte(ct)
		var b [2]byte
		binary.BigEndian.PutUint16(b[:], uint16(fid))
		e.buf.Write(b[:])
	}
	*last = fid
}
func (e *tenc) entero(last *int16, fid int16, v int64) {
	e.campo(last, fid, ctI64)
	e.varint(uint64(v<<1) ^ uint64(v>>63))
}
func (e *tenc) texto(last *int16, fid int16, s string) {
	e.campo(last, fid, ctBinary)
	e.varint(uint64(len(s)))
	e.buf.WriteString(s)
}
func (e *tenc) listaCab(last *int16, fid int16, et byte, n int) {
	e.campo(last, fid, ctList)
	if n < 15 {
		e.buf.WriteByte(byte(n)<<4 | et)
	} else {
		e.buf.WriteByte(0xf0 | et)
		e.varint(uint64(n))
	}
}

// EscribirParquet escribe el subconjunto documentado (PLAIN, sin comprimir).
func EscribirParquet(t *Tabla) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString("PAR1")
	type chunkInfo struct{ offset, total int64 }
	infos := make([]chunkInfo, len(t.Columnas))
	for ci, col := range t.Columnas {
		infos[ci].offset = int64(out.Len())
		var pagina bytes.Buffer
		if col.Opcional {
			// niveles RLE: una corrida por tramo constante
			var rle bytes.Buffer
			enc := &tenc{}
			i := 0
			for i < len(col.Valores) {
				v := 0
				if col.Valores[i] != nil {
					v = 1
				}
				j := i
				for j < len(col.Valores) && (col.Valores[j] != nil) == (v == 1) {
					j++
				}
				enc.varint(uint64(j-i) << 1)
				enc.buf.WriteByte(byte(v))
				i = j
			}
			rle.Write(enc.buf.Bytes())
			var lb [4]byte
			binary.LittleEndian.PutUint32(lb[:], uint32(rle.Len()))
			pagina.Write(lb[:])
			pagina.Write(rle.Bytes())
		}
		for _, v := range col.Valores {
			if v == nil {
				continue
			}
			switch col.Tipo {
			case Boolean:
				// se acumula abajo; caso especial
			case Int32:
				var b [4]byte
				binary.LittleEndian.PutUint32(b[:], uint32(int32(v.(int64))))
				pagina.Write(b[:])
			case Int64:
				var b [8]byte
				binary.LittleEndian.PutUint64(b[:], uint64(v.(int64)))
				pagina.Write(b[:])
			case Float:
				var b [4]byte
				binary.LittleEndian.PutUint32(b[:], math.Float32bits(float32(v.(float64))))
				pagina.Write(b[:])
			case Double:
				var b [8]byte
				binary.LittleEndian.PutUint64(b[:], math.Float64bits(v.(float64)))
				pagina.Write(b[:])
			case ByteArray:
				s := v.(string)
				var b [4]byte
				binary.LittleEndian.PutUint32(b[:], uint32(len(s)))
				pagina.Write(b[:])
				pagina.WriteString(s)
			case FixedLenByteArray:
				pagina.WriteString(v.(string))
			}
		}
		if col.Tipo == Boolean {
			bits := make([]byte, 0)
			idx := 0
			for _, v := range col.Valores {
				if v == nil {
					continue
				}
				if idx/8 >= len(bits) {
					bits = append(bits, 0)
				}
				if v.(bool) {
					bits[idx/8] |= 1 << (uint(idx) % 8)
				}
				idx++
			}
			pagina.Write(bits)
		}
		// PageHeader thrift
		hdr := &tenc{}
		var last int16
		hdr.entero(&last, 1, 0)
		hdr.entero(&last, 2, int64(pagina.Len()))
		hdr.entero(&last, 3, int64(pagina.Len()))
		hdr.campo(&last, 5, ctStruct)
		var l2 int16
		hdr.entero(&l2, 1, int64(len(col.Valores)))
		hdr.entero(&l2, 2, 0) // PLAIN
		hdr.entero(&l2, 3, 2) // RLE
		hdr.entero(&l2, 4, 2)
		hdr.buf.WriteByte(0)
		hdr.buf.WriteByte(0)
		out.Write(hdr.buf.Bytes())
		out.Write(pagina.Bytes())
		infos[ci].total = int64(out.Len()) - infos[ci].offset
	}
	// FileMetaData
	m := &tenc{}
	var last int16
	m.entero(&last, 1, 1)
	m.listaCab(&last, 2, ctStruct, len(t.Columnas)+1)
	{ // raíz
		var l int16
		m.texto(&l, 4, "schema")
		m.entero(&l, 5, int64(len(t.Columnas)))
		m.buf.WriteByte(0)
	}
	for _, col := range t.Columnas {
		var l int16
		m.entero(&l, 1, int64(col.Tipo))
		if col.Tipo == FixedLenByteArray {
			m.entero(&l, 2, int64(col.LongFija))
		}
		rep := int64(0)
		if col.Opcional {
			rep = 1
		}
		m.entero(&l, 3, rep)
		m.texto(&l, 4, col.Nombre)
		m.buf.WriteByte(0)
	}
	m.entero(&last, 3, t.NumFilas)
	m.listaCab(&last, 4, ctStruct, 1)
	{
		var l int16
		m.listaCab(&l, 1, ctStruct, len(t.Columnas))
		for ci, col := range t.Columnas {
			var lc int16
			m.campo(&lc, 3, ctStruct) // meta_data
			var lm int16
			m.entero(&lm, 1, int64(col.Tipo))
			m.listaCab(&lm, 2, ctI32, 1)
			enc := &tenc{}
			enc.varint(0) // PLAIN zigzag 0
			m.buf.Write(enc.buf.Bytes())
			m.listaCab(&lm, 3, ctBinary, 1)
			m.varint(uint64(len(col.Nombre)))
			m.buf.WriteString(col.Nombre)
			m.entero(&lm, 4, 0)
			m.entero(&lm, 5, int64(len(col.Valores)))
			m.entero(&lm, 6, infos[ci].total)
			m.entero(&lm, 7, infos[ci].total)
			m.entero(&lm, 9, infos[ci].offset)
			m.buf.WriteByte(0) // fin meta_data
			m.buf.WriteByte(0) // fin chunk
		}
		m.entero(&l, 2, 0)
		m.entero(&l, 3, t.NumFilas)
		m.buf.WriteByte(0)
	}
	m.texto(&last, 7, "oleada8-parquetarrow")
	m.buf.WriteByte(0)
	out.Write(m.buf.Bytes())
	var lb [4]byte
	binary.LittleEndian.PutUint32(lb[:], uint32(m.buf.Len()))
	out.Write(lb[:])
	out.WriteString("PAR1")
	return out.Bytes(), nil
}

// ---- Arrow IPC: metadatos (pie FlatBuffers) ----
type CampoArrow struct {
	Nombre string
	Nulo   bool
	Tipo   int8 // union type id de Arrow
}

var tiposArrow = map[int8]string{1: "Int", 2: "FloatingPoint", 3: "Binary", 4: "Utf8", 5: "Bool", 6: "Decimal", 7: "Date", 8: "Time", 9: "Timestamp", 10: "Interval", 11: "List", 12: "Struct", 13: "Union", 14: "FixedSizeBinary", 15: "FixedSizeList", 16: "Map", 17: "Duration", 18: "LargeBinary", 19: "LargeUtf8", 20: "LargeList", 21: "RunEndEncoded", 22: "BinaryView", 23: "Utf8View"}

func (c CampoArrow) TipoNombre() string {
	if s, ok := tiposArrow[c.Tipo]; ok {
		return s
	}
	return fmt.Sprintf("tipo-%d", c.Tipo)
}

// fb: lector FlatBuffers mínimo (tablas, vectores, strings, escalares)
type fb struct{ data []byte }

func (f *fb) u32(pos int) int { return int(binary.LittleEndian.Uint32(f.data[pos:])) }
func (f *fb) i32(pos int) int { return int(int32(binary.LittleEndian.Uint32(f.data[pos:]))) }
func (f *fb) campo(tabla, id int) int { // devuelve posición del campo o -1
	vt := tabla - f.i32(tabla)
	if vt < 0 || vt+4+id*2 > len(f.data) {
		return -1
	}
	off := int(binary.LittleEndian.Uint16(f.data[vt+4+id*2:]))
	if off == 0 {
		return -1
	}
	return tabla + off
}
func (f *fb) tablaCampo(tabla, id int) int {
	p := f.campo(tabla, id)
	if p < 0 {
		return -1
	}
	return p + f.u32(p)
}
func (f *fb) vector(tabla, id int) (pos, n int) {
	p := f.tablaCampo(tabla, id)
	if p < 0 {
		return -1, 0
	}
	return p + 4, f.u32(p)
}
func (f *fb) texto(tabla, id int) string {
	p := f.tablaCampo(tabla, id)
	if p < 0 {
		return ""
	}
	n := f.u32(p)
	return string(f.data[p+4 : p+4+n])
}

// LeerEsquemaArrowIPC lee el pie de un archivo Arrow IPC (formato file):
// magia ARROW1 ... pie FlatBuffers Footer{schema{fields[]}}.
func LeerEsquemaArrowIPC(data []byte) ([]CampoArrow, int, error) {
	if len(data) < 16 || string(data[:6]) != "ARROW1" {
		return nil, 0, errors.New("no es Arrow IPC file (magia ARROW1 ausente)")
	}
	footerLen := int(binary.LittleEndian.Uint32(data[len(data)-10:]))
	if footerLen <= 0 || footerLen+10 > len(data) {
		return nil, 0, errors.New("longitud de pie Arrow inválida")
	}
	footer := data[len(data)-10-footerLen : len(data)-10]
	f := &fb{data: footer}
	if len(footer) < 4 {
		return nil, 0, errors.New("pie Arrow truncado")
	}
	root := f.u32(0)
	schema := f.tablaCampo(root, 1)
	if schema < 0 {
		return nil, 0, errors.New("pie Arrow sin schema")
	}
	pos, n := f.vector(schema, 1)
	var campos []CampoArrow
	for i := 0; i < n; i++ {
		elem := pos + i*4
		campo := elem + f.u32(elem)
		c := CampoArrow{Nombre: f.texto(campo, 0)}
		if p := f.campo(campo, 1); p >= 0 {
			c.Nulo = f.data[p] != 0
		}
		if p := f.campo(campo, 2); p >= 0 {
			c.Tipo = int8(f.data[p])
		}
		campos = append(campos, c)
	}
	_, batches := f.vector(root, 3)
	sort.SliceStable(campos, func(i, j int) bool { return false })
	return campos, batches, nil
}
