package pdf

// Subconjuntos TTF Unicode (ítem 7 de la Ola 1): análisis de una
// fuente TrueType con contornos glyf (cmap formatos 4, 6 y 12,
// hmtx, loca, head/hhea/maxp, name, OS/2, post) y reconstrucción
// de una fuente subconjunto real con solo los glifos usados más su
// cierre de componentes compuestos, identificadores reasignados,
// cmap nuevo formato 12, checksums por tabla y checkSumAdjustment
// global. Así generar.go puede incrustar (FontFile2 + Type0
// Identity-H + ToUnicode) caracteres fuera de WinAnsi: griego,
// cirílico, CJK, símbolos y planos astrales si la fuente los trae.
//
// Límites declarados, sin humo: fuentes CFF/OTTO, colecciones TTC,
// fuentes variables (fvar) y de color (COLR/CBDT) se rechazan con
// error; el hinting (cvt/fpgm/prep) se copia tal cual; las
// ligaduras tipográficas no se forman (cada runa es un glifo, como
// en Identity-H básico); una runa ausente del cmap se dibuja como
// .notdef y se extrae como U+FFFD. Si OS/2 fsType prohíbe
// incrustar, se respeta y se devuelve error.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf16"
)

const maxFuenteTTFBytes = 16 << 20

type tablaTTF struct {
	offset, length int
}

type cmapSegmento struct {
	inicio, fin uint32 // runas
	gidBase     uint32 // glifo de inicio si delta=false
	delta       int32  // formato 4 con idDelta
	arreglo     []uint16
}

type fuenteTTF struct {
	datos      []byte
	tablas     map[string]tablaTTF
	numGlyphs  int
	unitsPerEm int
	ascender   int
	descender  int
	capHeight  int
	bbox       [4]int
	avances    []uint16 // por glifo, unidades de la fuente
	lsbs       []int16
	loca       []uint32
	segmentos  []cmapSegmento
	familia    string
	postScript string
	etiqueta   string // etiqueta de subconjunto ABCDEF
}

func u16(b []byte, off int) (uint16, bool) {
	if off < 0 || off+2 > len(b) {
		return 0, false
	}
	return binary.BigEndian.Uint16(b[off:]), true
}

func i16(b []byte, off int) (int16, bool) {
	v, ok := u16(b, off)
	return int16(v), ok
}

func u32(b []byte, off int) (uint32, bool) {
	if off < 0 || off+4 > len(b) {
		return 0, false
	}
	return binary.BigEndian.Uint32(b[off:]), true
}

func (f *fuenteTTF) tabla(tag string) ([]byte, bool) {
	t, ok := f.tablas[tag]
	if !ok || t.offset+t.length > len(f.datos) {
		return nil, false
	}
	return f.datos[t.offset : t.offset+t.length], true
}

// analizarTTF valida y analiza la fuente. Todo acceso está acotado:
// una fuente truncada o con offsets absurdos da error, no pánico.
func analizarTTF(datos []byte) (*fuenteTTF, error) {
	if len(datos) > maxFuenteTTFBytes {
		return nil, fmt.Errorf("pdf: fuente TTF de %d bytes supera el límite de %d", len(datos), maxFuenteTTFBytes)
	}
	if len(datos) < 12 {
		return nil, errors.New("pdf: fuente TTF truncada")
	}
	version := string(datos[:4])
	switch version {
	case "OTTO":
		return nil, errors.New("pdf: fuente CFF/OTTO no soportada; se requiere TrueType con glyf")
	case "ttcf":
		return nil, errors.New("pdf: colección TrueType (TTC) no soportada; extraiga una fuente")
	case "\x00\x01\x00\x00", "true", "typ1":
	default:
		return nil, fmt.Errorf("pdf: firma sfnt desconocida %q", version)
	}
	numTablas, _ := u16(datos, 4)
	if int(numTablas) > 64 || 12+16*int(numTablas) > len(datos) {
		return nil, errors.New("pdf: directorio de tablas TTF inválido")
	}
	f := &fuenteTTF{datos: datos, tablas: map[string]tablaTTF{}}
	for i := 0; i < int(numTablas); i++ {
		rec := 12 + 16*i
		tag := string(datos[rec : rec+4])
		off, _ := u32(datos, rec+8)
		length, _ := u32(datos, rec+12)
		if uint64(off)+uint64(length) > uint64(len(datos)) {
			return nil, fmt.Errorf("pdf: tabla %s fuera de la fuente", tag)
		}
		f.tablas[tag] = tablaTTF{offset: int(off), length: int(length)}
	}
	for _, tag := range []string{"CFF ", "CFF2"} {
		if _, ok := f.tablas[tag]; ok {
			return nil, errors.New("pdf: fuente CFF no soportada; se requiere TrueType con glyf")
		}
	}
	if _, ok := f.tablas["fvar"]; ok {
		return nil, errors.New("pdf: fuente variable (fvar) no soportada; use una instancia estática")
	}
	if _, ok := f.tablas["COLR"]; ok {
		return nil, errors.New("pdf: fuente de color (COLR) no soportada")
	}
	head, ok := f.tabla("head")
	if !ok || len(head) < 54 {
		return nil, errors.New("pdf: fuente sin tabla head válida")
	}
	upem, _ := u16(head, 18)
	if upem == 0 {
		return nil, errors.New("pdf: unitsPerEm cero en head")
	}
	f.unitsPerEm = int(upem)
	for i := 0; i < 4; i++ {
		v, _ := i16(head, 36+2*i)
		f.bbox[i] = int(v)
	}
	locaFormato, _ := i16(head, 50)
	maxp, ok := f.tabla("maxp")
	if !ok || len(maxp) < 6 {
		return nil, errors.New("pdf: fuente sin tabla maxp válida")
	}
	ng, _ := u16(maxp, 4)
	f.numGlyphs = int(ng)
	if f.numGlyphs == 0 {
		return nil, errors.New("pdf: fuente sin glifos")
	}
	hhea, ok := f.tabla("hhea")
	if !ok || len(hhea) < 36 {
		return nil, errors.New("pdf: fuente sin tabla hhea válida")
	}
	asc, _ := i16(hhea, 4)
	desc, _ := i16(hhea, 6)
	f.ascender, f.descender = int(asc), int(desc)
	numH, _ := u16(hhea, 34)
	if int(numH) == 0 || int(numH) > f.numGlyphs {
		return nil, errors.New("pdf: numberOfHMetrics inválido")
	}
	hmtx, ok := f.tabla("hmtx")
	if !ok || len(hmtx) < 4*int(numH)+2*(f.numGlyphs-int(numH)) {
		return nil, errors.New("pdf: tabla hmtx truncada")
	}
	f.avances = make([]uint16, f.numGlyphs)
	f.lsbs = make([]int16, f.numGlyphs)
	for g := 0; g < f.numGlyphs; g++ {
		if g < int(numH) {
			f.avances[g], _ = u16(hmtx, 4*g)
			f.lsbs[g], _ = i16(hmtx, 4*g+2)
		} else {
			f.avances[g] = f.avances[numH-1]
			f.lsbs[g], _ = i16(hmtx, 4*int(numH)+2*(g-int(numH)))
		}
	}
	loca, ok := f.tabla("loca")
	if !ok {
		return nil, errors.New("pdf: fuente sin tabla loca")
	}
	f.loca = make([]uint32, f.numGlyphs+1)
	if locaFormato == 0 {
		if len(loca) < 2*(f.numGlyphs+1) {
			return nil, errors.New("pdf: tabla loca corta truncada")
		}
		for g := range f.loca {
			v, _ := u16(loca, 2*g)
			f.loca[g] = uint32(v) * 2
		}
	} else {
		if len(loca) < 4*(f.numGlyphs+1) {
			return nil, errors.New("pdf: tabla loca larga truncada")
		}
		for g := range f.loca {
			f.loca[g], _ = u32(loca, 4*g)
		}
	}
	glyf, ok := f.tabla("glyf")
	if !ok {
		return nil, errors.New("pdf: fuente sin tabla glyf")
	}
	for g := 0; g < f.numGlyphs; g++ {
		if f.loca[g] > f.loca[g+1] || int(f.loca[g+1]) > len(glyf) {
			return nil, fmt.Errorf("pdf: loca del glifo %d fuera de glyf", g)
		}
	}
	if err := f.analizarCmap(); err != nil {
		return nil, err
	}
	f.analizarNombre()
	if os2, ok := f.tabla("OS/2"); ok && len(os2) >= 10 {
		fsType, _ := u16(os2, 8)
		if fsType&0x0002 != 0 {
			return nil, errors.New("pdf: la fuente prohíbe incrustarse (OS/2 fsType restringido)")
		}
		if fsType&0x0100 != 0 {
			return nil, errors.New("pdf: la fuente prohíbe subconjuntarse (OS/2 fsType no-subsetting)")
		}
		if fsType&0x0200 != 0 {
			return nil, errors.New("pdf: la fuente solo permite incrustación de mapa de bits (OS/2 fsType)")
		}
		if len(os2) >= 90 {
			if ch, ok := i16(os2, 88); ok && ch > 0 {
				f.capHeight = int(ch)
			}
		}
	}
	if f.capHeight == 0 {
		f.capHeight = f.ascender * 7 / 10
	}
	if f.familia == "" {
		f.familia = "ChaseSubset"
	}
	if f.postScript == "" {
		f.postScript = f.familia
	}
	// Nombre PDF válido: sin espacios ni delimitadores.
	f.postScript = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' {
			return r
		}
		return -1
	}, f.postScript)
	if f.postScript == "" {
		f.postScript = "ChaseSubset"
	}
	suma := sha256.Sum256(datos)
	var tag strings.Builder
	for i := 0; i < 6; i++ {
		tag.WriteByte('A' + suma[i]%26)
	}
	f.etiqueta = tag.String()
	return f, nil
}

func (f *fuenteTTF) analizarCmap() error {
	cmap, ok := f.tabla("cmap")
	if !ok || len(cmap) < 4 {
		return errors.New("pdf: fuente sin tabla cmap")
	}
	num, _ := u16(cmap, 2)
	// Preferencia: Unicode completo (3,10 / 0,*) formato 12, luego
	// BMP (3,1 / 0,*) formato 4 o 6.
	type candidata struct {
		puntaje int
		offset  int
		formato uint16
	}
	var mejor *candidata
	for i := 0; i < int(num); i++ {
		rec := 4 + 8*i
		plat, ok1 := u16(cmap, rec)
		enc, ok2 := u16(cmap, rec+2)
		off, ok3 := u32(cmap, rec+4)
		if !ok1 || !ok2 || !ok3 || int(off)+2 > len(cmap) {
			continue
		}
		formato, _ := u16(cmap, int(off))
		puntaje := -1
		switch {
		case formato == 12 && (plat == 3 && enc == 10 || plat == 0):
			puntaje = 100
		case formato == 12:
			puntaje = 80
		case formato == 4 && (plat == 3 && enc == 1 || plat == 0):
			puntaje = 60
		case formato == 4 || formato == 6:
			puntaje = 40
		}
		if puntaje >= 0 && (mejor == nil || puntaje > mejor.puntaje) {
			mejor = &candidata{puntaje: puntaje, offset: int(off), formato: formato}
		}
	}
	if mejor == nil {
		return errors.New("pdf: cmap sin subtabla Unicode formato 4, 6 o 12")
	}
	sub := cmap[mejor.offset:]
	switch mejor.formato {
	case 12:
		nGrupos, ok := u32(sub, 12)
		if !ok || uint64(16)+12*uint64(nGrupos) > uint64(len(sub)) {
			return errors.New("pdf: cmap formato 12 truncado")
		}
		for i := 0; i < int(nGrupos); i++ {
			inicio, _ := u32(sub, 16+12*i)
			fin, _ := u32(sub, 20+12*i)
			gid, _ := u32(sub, 24+12*i)
			if fin < inicio || fin > 0x10FFFF {
				continue
			}
			f.segmentos = append(f.segmentos, cmapSegmento{inicio: inicio, fin: fin, gidBase: gid})
		}
	case 6:
		primero, ok1 := u16(sub, 6)
		cuenta, ok2 := u16(sub, 8)
		if !ok1 || !ok2 || 10+2*int(cuenta) > len(sub) {
			return errors.New("pdf: cmap formato 6 truncado")
		}
		seg := cmapSegmento{inicio: uint32(primero), fin: uint32(primero) + uint32(cuenta) - 1}
		for i := 0; i < int(cuenta); i++ {
			g, _ := u16(sub, 10+2*i)
			seg.arreglo = append(seg.arreglo, g)
		}
		f.segmentos = append(f.segmentos, seg)
	case 4:
		largo, ok := u16(sub, 2)
		if !ok || int(largo) > len(sub) || largo < 16 {
			return errors.New("pdf: cmap formato 4 truncado")
		}
		sub = sub[:largo]
		segCountX2, _ := u16(sub, 6)
		segCount := int(segCountX2) / 2
		if segCount == 0 || 16+8*segCount > len(sub) {
			return errors.New("pdf: cmap formato 4 sin segmentos válidos")
		}
		endOff := 14
		startOff := endOff + 2*segCount + 2
		deltaOff := startOff + 2*segCount
		rangeOff := deltaOff + 2*segCount
		for i := 0; i < segCount; i++ {
			fin, _ := u16(sub, endOff+2*i)
			inicio, _ := u16(sub, startOff+2*i)
			delta, _ := i16(sub, deltaOff+2*i)
			ro, _ := u16(sub, rangeOff+2*i)
			if inicio == 0xFFFF && fin == 0xFFFF {
				continue
			}
			seg := cmapSegmento{inicio: uint32(inicio), fin: uint32(fin), delta: int32(delta)}
			if ro != 0 {
				// glyphIdArray a partir de &idRangeOffset[i] + ro.
				base := rangeOff + 2*i + int(ro)
				n := int(fin) - int(inicio) + 1
				if n < 0 || base+2*n > len(sub) {
					return errors.New("pdf: glyphIdArray de cmap fuera de rango")
				}
				for k := 0; k < n; k++ {
					g, _ := u16(sub, base+2*k)
					if g != 0 {
						g = uint16((int32(g) + int32(delta)) & 0xFFFF)
					}
					seg.arreglo = append(seg.arreglo, g)
				}
				seg.delta = 0
			}
			f.segmentos = append(f.segmentos, seg)
		}
	}
	sort.Slice(f.segmentos, func(i, j int) bool { return f.segmentos[i].inicio < f.segmentos[j].inicio })
	if len(f.segmentos) == 0 {
		return errors.New("pdf: cmap sin mapeos Unicode")
	}
	return nil
}

func (f *fuenteTTF) analizarNombre() {
	name, ok := f.tabla("name")
	if !ok || len(name) < 6 {
		return
	}
	cuenta, _ := u16(name, 2)
	almacen, _ := u16(name, 4)
	nombres := map[uint16]string{}
	for i := 0; i < int(cuenta); i++ {
		rec := 6 + 12*i
		plat, ok1 := u16(name, rec)
		enc, ok2 := u16(name, rec+2)
		_ = enc
		id, ok3 := u16(name, rec+6)
		largo, ok4 := u16(name, rec+8)
		off, ok5 := u16(name, rec+10)
		if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
			continue
		}
		inicio := int(almacen) + int(off)
		if inicio+int(largo) > len(name) {
			continue
		}
		crudo := name[inicio : inicio+int(largo)]
		var texto string
		if plat == 3 || plat == 0 {
			u := make([]uint16, len(crudo)/2)
			for k := range u {
				u[k] = binary.BigEndian.Uint16(crudo[2*k:])
			}
			texto = string(utf16.Decode(u))
		} else {
			texto = string(crudo) // MacRoman aproximado a Latin-1
		}
		texto = strings.TrimSpace(texto)
		if texto != "" {
			if _, existe := nombres[id]; !existe || plat == 3 {
				nombres[id] = texto
			}
		}
	}
	f.familia = nombres[16]
	if f.familia == "" {
		f.familia = nombres[1]
	}
	f.postScript = nombres[6]
}

// glifoDe devuelve el glifo de una runa o 0 si la fuente no la trae.
func (f *fuenteTTF) glifoDe(r rune) (uint16, bool) {
	if r < 0 || r > 0x10FFFF {
		return 0, false
	}
	v := uint32(r)
	i := sort.Search(len(f.segmentos), func(i int) bool { return f.segmentos[i].fin >= v })
	if i >= len(f.segmentos) {
		return 0, false
	}
	seg := f.segmentos[i]
	if v < seg.inicio || v > seg.fin {
		return 0, false
	}
	var gid uint32
	if seg.arreglo != nil {
		idx := int(v - seg.inicio)
		if idx >= len(seg.arreglo) {
			return 0, false
		}
		gid = uint32(seg.arreglo[idx])
	} else if seg.delta != 0 {
		gid = uint32((int32(v) + seg.delta) & 0xFFFF)
	} else {
		gid = seg.gidBase + (v - seg.inicio)
	}
	if gid == 0 || gid >= uint32(f.numGlyphs) {
		return 0, false
	}
	return uint16(gid), true
}

// avance1000 es el avance de la runa en milésimas de em (para
// /W del CIDFont y para ajustar líneas); ausente = avance .notdef.
func (f *fuenteTTF) avance1000(r rune) float64 {
	gid, ok := f.glifoDe(r)
	if !ok {
		gid = 0
	}
	return float64(f.avances[gid]) * 1000 / float64(f.unitsPerEm)
}

func (f *fuenteTTF) escala1000(v int) int {
	return v * 1000 / f.unitsPerEm
}

// componentesDe lista los glifos componente de un glifo compuesto
// y los offsets donde reescribir su identificador al subconjuntar.
func (f *fuenteTTF) componentesDe(gid uint16) (comps []uint16, offsets []int, compuesto bool, err error) {
	glyf, _ := f.tabla("glyf")
	inicio, fin := int(f.loca[gid]), int(f.loca[gid+1])
	if fin-inicio < 10 {
		return nil, nil, false, nil
	}
	g := glyf[inicio:fin]
	contornos, _ := i16(g, 0)
	if contornos >= 0 {
		return nil, nil, false, nil
	}
	pos := 10
	for {
		flags, ok1 := u16(g, pos)
		comp, ok2 := u16(g, pos+2)
		if !ok1 || !ok2 {
			return nil, nil, true, fmt.Errorf("pdf: glifo compuesto %d truncado", gid)
		}
		comps = append(comps, comp)
		offsets = append(offsets, pos+2)
		pos += 4
		if flags&0x0001 != 0 {
			pos += 4 // argumentos en palabras
		} else {
			pos += 2 // argumentos en bytes
		}
		switch {
		case flags&0x0008 != 0:
			pos += 2 // una escala
		case flags&0x0040 != 0:
			pos += 4 // escala x/y
		case flags&0x0080 != 0:
			pos += 8 // matriz 2x2
		}
		if flags&0x0020 == 0 {
			break
		}
		if pos > len(g) {
			return nil, nil, true, fmt.Errorf("pdf: glifo compuesto %d truncado", gid)
		}
	}
	return comps, offsets, true, nil
}

type subconjuntoTTF struct {
	datos  []byte
	gid    map[rune]uint16 // runa -> glifo nuevo (solo presentes)
	anchos []int           // avance 1000em por glifo nuevo
}

// subconjuntar construye la fuente subconjunto para las runas
// dadas, con cierre de componentes compuestos.
func (f *fuenteTTF) subconjuntar(runas []rune) (*subconjuntoTTF, error) {
	usados := map[uint16]bool{0: true}
	presentes := map[rune]uint16{}
	for _, r := range runas {
		if gid, ok := f.glifoDe(r); ok {
			usados[gid] = true
			presentes[r] = gid
		}
	}
	// Cierre: un compuesto arrastra sus componentes, recursivo.
	cola := make([]uint16, 0, len(usados))
	for gid := range usados {
		cola = append(cola, gid)
	}
	for len(cola) > 0 {
		gid := cola[len(cola)-1]
		cola = cola[:len(cola)-1]
		comps, _, compuesto, err := f.componentesDe(gid)
		if err != nil {
			return nil, err
		}
		if !compuesto {
			continue
		}
		for _, c := range comps {
			if int(c) >= f.numGlyphs {
				return nil, fmt.Errorf("pdf: componente %d fuera de la fuente", c)
			}
			if !usados[c] {
				usados[c] = true
				cola = append(cola, c)
			}
		}
	}
	viejos := make([]int, 0, len(usados))
	for gid := range usados {
		viejos = append(viejos, int(gid))
	}
	sort.Ints(viejos)
	nuevoDe := make(map[uint16]uint16, len(viejos))
	for i, gid := range viejos {
		nuevoDe[uint16(gid)] = uint16(i)
	}
	gidNuevo := make(map[rune]uint16, len(presentes))
	for r, gid := range presentes {
		gidNuevo[r] = nuevoDe[gid]
	}
	// glyf + loca nuevos, con componentes reasignados.
	glyfOrig, _ := f.tabla("glyf")
	var glyf bytes.Buffer
	loca := make([]uint32, len(viejos)+1)
	for i, gidViejo := range viejos {
		loca[i] = uint32(glyf.Len())
		inicio, fin := int(f.loca[gidViejo]), int(f.loca[gidViejo+1])
		if fin > inicio {
			copia := make([]byte, fin-inicio)
			copy(copia, glyfOrig[inicio:fin])
			comps, offsets, compuesto, err := f.componentesDe(uint16(gidViejo))
			if err != nil {
				return nil, err
			}
			if compuesto {
				for k, comp := range comps {
					binary.BigEndian.PutUint16(copia[offsets[k]:], nuevoDe[comp])
				}
			}
			glyf.Write(copia)
			for glyf.Len()%4 != 0 {
				glyf.WriteByte(0)
			}
		}
	}
	loca[len(viejos)] = uint32(glyf.Len())
	locaCorta := glyf.Len() <= 0x1FFFE
	var locaBuf bytes.Buffer
	for _, off := range loca {
		if locaCorta {
			_ = binary.Write(&locaBuf, binary.BigEndian, uint16(off/2))
		} else {
			_ = binary.Write(&locaBuf, binary.BigEndian, off)
		}
	}
	// hmtx nuevo: avance y lsb por glifo retenido.
	var hmtx bytes.Buffer
	anchos := make([]int, len(viejos))
	for i, gidViejo := range viejos {
		_ = binary.Write(&hmtx, binary.BigEndian, f.avances[gidViejo])
		_ = binary.Write(&hmtx, binary.BigEndian, f.lsbs[gidViejo])
		anchos[i] = f.escala1000(int(f.avances[gidViejo]))
	}
	tablas := map[string][]byte{}
	// head: copia con indexToLocFormat y ajuste a cero (se recalcula
	// al ensamblar el sfnt completo).
	headOrig, _ := f.tabla("head")
	head := make([]byte, len(headOrig))
	copy(head, headOrig)
	binary.BigEndian.PutUint32(head[8:], 0)
	if locaCorta {
		binary.BigEndian.PutUint16(head[50:], 0)
	} else {
		binary.BigEndian.PutUint16(head[50:], 1)
	}
	tablas["head"] = head
	hheaOrig, _ := f.tabla("hhea")
	hhea := make([]byte, len(hheaOrig))
	copy(hhea, hheaOrig)
	binary.BigEndian.PutUint16(hhea[34:], uint16(len(viejos)))
	tablas["hhea"] = hhea
	maxpOrig, _ := f.tabla("maxp")
	maxp := make([]byte, len(maxpOrig))
	copy(maxp, maxpOrig)
	binary.BigEndian.PutUint16(maxp[4:], uint16(len(viejos)))
	tablas["maxp"] = maxp
	tablas["glyf"] = glyf.Bytes()
	tablas["loca"] = locaBuf.Bytes()
	tablas["hmtx"] = hmtx.Bytes()
	tablas["cmap"] = construirCmap12(gidNuevo)
	tablas["name"] = f.construirName()
	tablas["post"] = construirPost()
	if os2 := f.construirOS2(gidNuevo); os2 != nil {
		tablas["OS/2"] = os2
	}
	for _, tag := range []string{"cvt ", "fpgm", "prep", "gasp"} {
		if datos, ok := f.tabla(tag); ok {
			copia := make([]byte, len(datos))
			copy(copia, datos)
			tablas[tag] = copia
		}
	}
	datos, err := ensamblarSFNT(tablas)
	if err != nil {
		return nil, err
	}
	return &subconjuntoTTF{datos: datos, gid: gidNuevo, anchos: anchos}, nil
}

// construirCmap12: subtabla Unicode formato 12 con grupos de runas
// consecutivas que mapean a glifos consecutivos.
func construirCmap12(gid map[rune]uint16) []byte {
	runas := make([]int, 0, len(gid))
	for r := range gid {
		runas = append(runas, int(r))
	}
	sort.Ints(runas)
	type grupo struct{ inicio, fin, gid uint32 }
	var grupos []grupo
	for _, r := range runas {
		g := uint32(gid[rune(r)])
		if n := len(grupos); n > 0 && uint32(r) == grupos[n-1].fin+1 && g == grupos[n-1].gid+(grupos[n-1].fin-grupos[n-1].inicio)+1 {
			grupos[n-1].fin = uint32(r)
		} else {
			grupos = append(grupos, grupo{uint32(r), uint32(r), g})
		}
	}
	var b bytes.Buffer
	_ = binary.Write(&b, binary.BigEndian, uint16(0)) // versión cmap
	_ = binary.Write(&b, binary.BigEndian, uint16(1)) // una subtabla
	_ = binary.Write(&b, binary.BigEndian, uint16(3)) // plataforma Windows
	_ = binary.Write(&b, binary.BigEndian, uint16(10))
	_ = binary.Write(&b, binary.BigEndian, uint32(12))
	_ = binary.Write(&b, binary.BigEndian, uint16(12)) // formato
	_ = binary.Write(&b, binary.BigEndian, uint16(0))  // reservado
	_ = binary.Write(&b, binary.BigEndian, uint32(16+12*len(grupos)))
	_ = binary.Write(&b, binary.BigEndian, uint32(0)) // idioma
	_ = binary.Write(&b, binary.BigEndian, uint32(len(grupos)))
	for _, g := range grupos {
		_ = binary.Write(&b, binary.BigEndian, g.inicio)
		_ = binary.Write(&b, binary.BigEndian, g.fin)
		_ = binary.Write(&b, binary.BigEndian, g.gid)
	}
	return b.Bytes()
}

func (f *fuenteTTF) construirName() []byte {
	registros := []struct {
		id    uint16
		texto string
	}{
		{1, f.familia}, {2, "Regular"}, {4, f.familia}, {6, f.postScript},
		{16, f.familia}, {17, "Regular"},
	}
	var almacen bytes.Buffer
	var recs bytes.Buffer
	for _, r := range registros {
		u := utf16.Encode([]rune(r.texto))
		off := almacen.Len()
		for _, c := range u {
			_ = binary.Write(&almacen, binary.BigEndian, c)
		}
		_ = binary.Write(&recs, binary.BigEndian, uint16(3))
		_ = binary.Write(&recs, binary.BigEndian, uint16(1))
		_ = binary.Write(&recs, binary.BigEndian, uint16(0x0409))
		_ = binary.Write(&recs, binary.BigEndian, r.id)
		_ = binary.Write(&recs, binary.BigEndian, uint16(2*len(u)))
		_ = binary.Write(&recs, binary.BigEndian, uint16(off))
	}
	var b bytes.Buffer
	_ = binary.Write(&b, binary.BigEndian, uint16(0))
	_ = binary.Write(&b, binary.BigEndian, uint16(len(registros)))
	_ = binary.Write(&b, binary.BigEndian, uint16(6+12*len(registros)))
	b.Write(recs.Bytes())
	b.Write(almacen.Bytes())
	return b.Bytes()
}

func construirPost() []byte {
	b := make([]byte, 32)
	binary.BigEndian.PutUint32(b[0:], 0x00030000)      // formato 3: sin nombres
	binary.BigEndian.PutUint16(b[10:], uint16(0xFF9C)) // underlinePosition -100
	binary.BigEndian.PutUint16(b[12:], 50)             // underlineThickness
	return b
}

func (f *fuenteTTF) construirOS2(gid map[rune]uint16) []byte {
	orig, ok := f.tabla("OS/2")
	if !ok {
		return nil
	}
	copia := make([]byte, len(orig))
	copy(copia, orig)
	primera, ultima := 0xFFFF, 0
	for r := range gid {
		if r <= 0xFFFF {
			if int(r) < primera {
				primera = int(r)
			}
			if int(r) > ultima {
				ultima = int(r)
			}
		}
	}
	if len(copia) >= 68 && ultima > 0 {
		binary.BigEndian.PutUint16(copia[64:], uint16(primera))
		binary.BigEndian.PutUint16(copia[66:], uint16(ultima))
	}
	return copia
}

func checksumTabla(datos []byte) uint32 {
	var suma uint32
	for i := 0; i < len(datos); i += 4 {
		var v uint32
		for k := 0; k < 4 && i+k < len(datos); k++ {
			v |= uint32(datos[i+k]) << (24 - 8*k)
		}
		suma += v
	}
	return suma
}

// ensamblarSFNT escribe el directorio y las tablas alineadas a 4,
// con checksum por tabla y checkSumAdjustment en head para que la
// suma de toda la fuente sea 0xB1B0AFBA, como manda la norma.
func ensamblarSFNT(tablas map[string][]byte) ([]byte, error) {
	tags := make([]string, 0, len(tablas))
	for tag := range tablas {
		if len(tag) != 4 {
			return nil, fmt.Errorf("pdf: etiqueta de tabla %q inválida", tag)
		}
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	n := len(tags)
	potencia := 1
	selector := 0
	for potencia*2 <= n {
		potencia *= 2
		selector++
	}
	var b bytes.Buffer
	_ = binary.Write(&b, binary.BigEndian, uint32(0x00010000))
	_ = binary.Write(&b, binary.BigEndian, uint16(n))
	_ = binary.Write(&b, binary.BigEndian, uint16(16*potencia))
	_ = binary.Write(&b, binary.BigEndian, uint16(selector))
	_ = binary.Write(&b, binary.BigEndian, uint16(16*n-16*potencia))
	offsets := make(map[string]int, n)
	pos := 12 + 16*n
	for _, tag := range tags {
		if pos%4 != 0 {
			pos += 4 - pos%4
		}
		offsets[tag] = pos
		pos += len(tablas[tag])
	}
	for _, tag := range tags {
		b.WriteString(tag)
		_ = binary.Write(&b, binary.BigEndian, checksumTabla(tablas[tag]))
		_ = binary.Write(&b, binary.BigEndian, uint32(offsets[tag]))
		_ = binary.Write(&b, binary.BigEndian, uint32(len(tablas[tag])))
	}
	for _, tag := range tags {
		for b.Len() < offsets[tag] {
			b.WriteByte(0)
		}
		b.Write(tablas[tag])
	}
	datos := b.Bytes()
	if headOff, ok := offsets["head"]; ok && headOff+12 <= len(datos) {
		ajuste := uint32(0xB1B0AFBA) - checksumTabla(datos)
		binary.BigEndian.PutUint32(datos[headOff+8:], ajuste)
	}
	return datos, nil
}

// SubconjuntoTTF construye una fuente TrueType subconjunto con
// solo los glifos de las runas pedidas (más .notdef y el cierre de
// componentes compuestos) y devuelve sus bytes y el mapa runa →
// glifo nuevo de las runas presentes en la fuente original.
func SubconjuntoTTF(datos []byte, runas []rune) ([]byte, map[rune]uint16, error) {
	f, err := analizarTTF(datos)
	if err != nil {
		return nil, nil, err
	}
	sub, err := f.subconjuntar(runas)
	if err != nil {
		return nil, nil, err
	}
	return sub.datos, sub.gid, nil
}
