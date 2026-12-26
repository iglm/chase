package pdf

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/pdfread"
)

// Fuente TTF sintética construida en la prueba: glifos .notdef,
// espacio, A, Á compuesto (A + acento), acento, α, 中, un astral
// U+20000 y una Z sin usar con tabla de relleno para comprobar que
// el subconjunto adelgaza de verdad.
func glifoSimple(x1, y1 int16) []byte {
	var b bytes.Buffer
	w := func(v int16) { _ = binary.Write(&b, binary.BigEndian, v) }
	w(1) // un contorno
	w(0)
	w(0)
	w(x1)
	w(y1)                             // bbox
	w(2)                              // endPtsOfContours
	w(0)                              // instrucciones
	b.Write([]byte{0x01, 0x01, 0x01}) // on-curve, deltas int16
	w(0)
	w(x1)
	w(-x1) // deltas x
	w(0)
	w(0)
	w(y1) // deltas y
	for b.Len()%4 != 0 {
		b.WriteByte(0)
	}
	return b.Bytes()
}

func glifoCompuesto() []byte {
	var b bytes.Buffer
	w := func(v int16) { _ = binary.Write(&b, binary.BigEndian, v) }
	w(-1) // compuesto
	w(0)
	w(0)
	w(600)
	w(900)
	// Componente 1: glifo 2 (A), palabras, más componentes.
	_ = binary.Write(&b, binary.BigEndian, uint16(0x0001|0x0002|0x0020))
	_ = binary.Write(&b, binary.BigEndian, uint16(2))
	w(0)
	w(0)
	// Componente 2: glifo 4 (acento), desplazado.
	_ = binary.Write(&b, binary.BigEndian, uint16(0x0001|0x0002))
	_ = binary.Write(&b, binary.BigEndian, uint16(4))
	w(150)
	w(700)
	for b.Len()%4 != 0 {
		b.WriteByte(0)
	}
	return b.Bytes()
}

type opcionesFuenteSintetica struct {
	formatoCmap int
	fsType      uint16
	conFvar     bool
}

func fuenteSintetica(t *testing.T, op opcionesFuenteSintetica) []byte {
	t.Helper()
	// Glifos: 0 .notdef, 1 espacio, 2 A, 3 Á, 4 acento, 5 α,
	// 6 中, 7 astral, 8 Z.
	glifos := [][]byte{
		glifoSimple(400, 700),
		{},
		glifoSimple(600, 700),
		glifoCompuesto(),
		glifoSimple(200, 150),
		glifoSimple(550, 500),
		glifoSimple(900, 900),
		glifoSimple(900, 900),
		glifoSimple(600, 700),
	}
	avances := []uint16{500, 250, 700, 700, 0, 600, 1000, 1000, 900}
	var glyf bytes.Buffer
	loca := make([]uint32, len(glifos)+1)
	for i, g := range glifos {
		loca[i] = uint32(glyf.Len())
		glyf.Write(g)
	}
	loca[len(glifos)] = uint32(glyf.Len())
	var locaBuf bytes.Buffer
	for _, off := range loca {
		_ = binary.Write(&locaBuf, binary.BigEndian, uint16(off/2))
	}
	var hmtx bytes.Buffer
	for _, a := range avances {
		_ = binary.Write(&hmtx, binary.BigEndian, a)
		_ = binary.Write(&hmtx, binary.BigEndian, int16(0))
	}
	head := make([]byte, 54)
	binary.BigEndian.PutUint32(head[0:], 0x00010000)
	binary.BigEndian.PutUint16(head[18:], 1000) // unitsPerEm
	binary.BigEndian.PutUint16(head[36:], 0)
	binary.BigEndian.PutUint16(head[38:], uint16(0xFF38)) // yMin -200
	binary.BigEndian.PutUint16(head[40:], 1000)
	binary.BigEndian.PutUint16(head[42:], 900)
	// indexToLocFormat 0 (corta) ya en cero.
	hhea := make([]byte, 36)
	binary.BigEndian.PutUint32(hhea[0:], 0x00010000)
	binary.BigEndian.PutUint16(hhea[4:], 800)
	binary.BigEndian.PutUint16(hhea[6:], uint16(0xFF38))
	binary.BigEndian.PutUint16(hhea[34:], uint16(len(glifos)))
	maxp := make([]byte, 32)
	binary.BigEndian.PutUint32(maxp[0:], 0x00010000)
	binary.BigEndian.PutUint16(maxp[4:], uint16(len(glifos)))
	os2 := make([]byte, 96)
	binary.BigEndian.PutUint16(os2[0:], 4)
	binary.BigEndian.PutUint16(os2[8:], op.fsType)
	binary.BigEndian.PutUint16(os2[88:], 700) // capHeight

	mapeo := map[rune]uint16{
		' ': 1, 'A': 2, 'Á': 3, 'α': 5, '中': 6, '\U00020000': 7, 'Z': 8,
	}
	var cmap []byte
	if op.formatoCmap == 4 {
		cmap = cmapFormato4(mapeo)
	} else {
		gid := map[rune]uint16{}
		for r, g := range mapeo {
			gid[r] = g
		}
		cmap = construirCmap12(gid)
	}
	nombre := (&fuenteTTF{familia: "Sintetica", postScript: "Sintetica"}).construirName()
	tablas := map[string][]byte{
		"head": head, "hhea": hhea, "maxp": maxp, "hmtx": hmtx.Bytes(),
		"loca": locaBuf.Bytes(), "glyf": glyf.Bytes(), "cmap": cmap,
		"name": nombre, "post": construirPost(), "OS/2": os2,
		"zzzz": make([]byte, 4096), // relleno: el subconjunto lo tira
	}
	if op.conFvar {
		tablas["fvar"] = make([]byte, 16)
	}
	datos, err := ensamblarSFNT(tablas)
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

func cmapFormato4(mapeo map[rune]uint16) []byte {
	type seg struct{ inicio, fin, delta uint16 }
	var segs []seg
	for r, g := range mapeo {
		if r > 0xFFFF {
			continue
		}
		segs = append(segs, seg{uint16(r), uint16(r), uint16(int32(g) - int32(r))})
	}
	segs = append(segs, seg{0xFFFF, 0xFFFF, 1})
	// Ordenar por fin.
	for i := 0; i < len(segs); i++ {
		for j := i + 1; j < len(segs); j++ {
			if segs[j].fin < segs[i].fin {
				segs[i], segs[j] = segs[j], segs[i]
			}
		}
	}
	n := len(segs)
	var sub bytes.Buffer
	w := func(v uint16) { _ = binary.Write(&sub, binary.BigEndian, v) }
	w(4)
	w(uint16(16 + 8*n))
	w(0)
	w(uint16(2 * n))
	w(0)
	w(0)
	w(0)
	for _, s := range segs {
		w(s.fin)
	}
	w(0) // reservedPad
	for _, s := range segs {
		w(s.inicio)
	}
	for _, s := range segs {
		w(s.delta)
	}
	for range segs {
		w(0) // idRangeOffset: manda idDelta
	}
	var b bytes.Buffer
	_ = binary.Write(&b, binary.BigEndian, uint16(0))
	_ = binary.Write(&b, binary.BigEndian, uint16(1))
	_ = binary.Write(&b, binary.BigEndian, uint16(3))
	_ = binary.Write(&b, binary.BigEndian, uint16(1))
	_ = binary.Write(&b, binary.BigEndian, uint32(12))
	b.Write(sub.Bytes())
	return b.Bytes()
}

func TestSubconjuntoTTFReal(t *testing.T) {
	original := fuenteSintetica(t, opcionesFuenteSintetica{})
	runas := []rune{'Á', 'α', '中', '\U00020000', 'Ω'} // Ω no está
	sub, gid, err := SubconjuntoTTF(original, runas)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := gid['Ω']; ok {
		t.Fatal("Ω ausente no debió mapear")
	}
	for _, r := range []rune{'Á', 'α', '中', '\U00020000'} {
		if _, ok := gid[r]; !ok {
			t.Fatalf("falta %q en el mapa del subconjunto", r)
		}
	}
	if len(sub) >= len(original) {
		t.Fatalf("subconjunto %d bytes no adelgazó frente a %d", len(sub), len(original))
	}
	// El subconjunto se re-analiza como fuente válida: .notdef +
	// 4 pedidos + A y acento por cierre compuesto = 7 glifos.
	f, err := analizarTTF(sub)
	if err != nil {
		t.Fatal(err)
	}
	if f.numGlyphs != 7 {
		t.Fatalf("glifos del subconjunto: %d, esperaba 7", f.numGlyphs)
	}
	for r, g := range gid {
		if got, ok := f.glifoDe(r); !ok || got != g {
			t.Fatalf("cmap del subconjunto: %q -> %d,%v; mapa dice %d", r, got, ok, g)
		}
	}
	// El compuesto Á sigue apuntando a componentes dentro del
	// subconjunto (reasignados, no a los ids viejos).
	comps, _, compuesto, err := f.componentesDe(gid['Á'])
	if err != nil || !compuesto || len(comps) != 2 {
		t.Fatalf("Á dejó de ser compuesto válido: %v %v %v", comps, compuesto, err)
	}
	for _, c := range comps {
		if int(c) >= f.numGlyphs {
			t.Fatalf("componente %d fuera del subconjunto", c)
		}
	}
	// Checksum global de la norma.
	if suma := checksumTabla(sub); suma != 0xB1B0AFBA {
		t.Fatalf("checksum global %08X, esperaba B1B0AFBA", suma)
	}
	// Anchos reales conservados.
	if got := f.avance1000('中'); got != 1000 {
		t.Fatalf("avance de 中: %v", got)
	}
}

func TestSubconjuntoTTFCmap4(t *testing.T) {
	original := fuenteSintetica(t, opcionesFuenteSintetica{formatoCmap: 4})
	_, gid, err := SubconjuntoTTF(original, []rune{'A', 'α', '中'})
	if err != nil {
		t.Fatal(err)
	}
	if len(gid) != 3 {
		t.Fatalf("cmap4: mapa %v", gid)
	}
}

func TestTTFErroresDeclarados(t *testing.T) {
	if _, _, err := SubconjuntoTTF([]byte("OTTO"+strings.Repeat("\x00", 100)), []rune{'A'}); err == nil || !strings.Contains(err.Error(), "CFF") {
		t.Fatalf("OTTO: %v", err)
	}
	if _, _, err := SubconjuntoTTF([]byte("ttcf"+strings.Repeat("\x00", 100)), []rune{'A'}); err == nil || !strings.Contains(err.Error(), "TTC") {
		t.Fatalf("TTC: %v", err)
	}
	if _, _, err := SubconjuntoTTF([]byte{0, 1, 0}, []rune{'A'}); err == nil {
		t.Fatal("truncada debió fallar")
	}
	restringida := fuenteSintetica(t, opcionesFuenteSintetica{fsType: 0x0002})
	if _, _, err := SubconjuntoTTF(restringida, []rune{'A'}); err == nil || !strings.Contains(err.Error(), "fsType") {
		t.Fatalf("fsType restringido: %v", err)
	}
	sinSubconjunto := fuenteSintetica(t, opcionesFuenteSintetica{fsType: 0x0100})
	if _, _, err := SubconjuntoTTF(sinSubconjunto, []rune{'A'}); err == nil || !strings.Contains(err.Error(), "subconjuntarse") {
		t.Fatalf("fsType no-subsetting: %v", err)
	}
	variable := fuenteSintetica(t, opcionesFuenteSintetica{conFvar: true})
	if _, _, err := SubconjuntoTTF(variable, []rune{'A'}); err == nil || !strings.Contains(err.Error(), "variable") {
		t.Fatalf("fvar: %v", err)
	}
}

func TestGenerarConTTFUnicode(t *testing.T) {
	doc := NuevoDocumento("Informe α 中", "Lucas Mateo Tabares Franco")
	if err := doc.IncrustarFuenteTTF(fuenteSintetica(t, opcionesFuenteSintetica{})); err != nil {
		t.Fatal(err)
	}
	doc.Parrafo("A Á α 中 \U00020000 A").
		Tabla([]string{"α", "中"}, [][]string{{"Á", "A"}}, nil)
	datos, err := doc.Render()
	if err != nil {
		t.Fatal(err)
	}
	for _, marca := range []string{"/FontFile2", "/Identity-H", "/ToUnicode", "/CIDFontType2", "/Length1"} {
		if !bytes.Contains(datos, []byte(marca)) {
			t.Fatalf("falta %s en el PDF con TTF", marca)
		}
	}
	texto, err := ExtraerTextoCompleto(datos)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragmento := range []string{"A Á α 中 \U00020000 A", "α", "中"} {
		if !strings.Contains(texto, fragmento) {
			t.Fatalf("texto extraído sin %q:\n%q", fragmento, texto)
		}
	}
	// El título Info fuera de WinAnsi va en UTF-16BE y se lee bien.
	leido, err := pdfread.OpenBytes(datos)
	if err != nil {
		t.Fatal(err)
	}
	if leido.Info().Title != "Informe α 中" {
		t.Fatalf("título Info: %q", leido.Info().Title)
	}
	// Palabras con coordenadas también sobre la fuente incrustada.
	palabras, err := ExtraerPalabras(datos, 1)
	if err != nil || len(palabras) == 0 {
		t.Fatalf("palabras TTF: %v %v", palabras, err)
	}
	if err := NuevoDocumento("x", "").IncrustarFuenteTTF([]byte("no es fuente")); err == nil {
		t.Fatal("fuente inválida debió fallar al registrarla")
	}
	_ = errors.Is
}
