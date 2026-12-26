package pdfread

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
)

// ToUnicode CMaps: subsetted Type0 fonts (WeasyPrint, LaTeX, many
// book pipelines) show text as 2-byte CIDs that mean nothing in
// WinAnsi — decoding them as Latin-1 yields the classic garbage
// "& R Q J U H Y H V" for "Congreves". The font's /ToUnicode CMap is
// the authoritative CID -> Unicode table, so we parse it per font
// and decode content strings through the font selected with Tf.
// A CID with no mapping is dropped, never shown as garbage.

type toUnicode struct {
	m      map[uint64]string // key: codeLen<<32 | code
	maxLen int
}

func cmapKey(code []byte) uint64 {
	var v uint64
	for _, c := range code {
		v = v<<8 | uint64(c)
	}
	return uint64(len(code))<<32 | v
}

var (
	bfcharRe  = regexp.MustCompile(`(?s)beginbfchar(.*?)endbfchar`)
	bfrangeRe = regexp.MustCompile(`(?s)beginbfrange(.*?)endbfrange`)
	hexTokRe  = regexp.MustCompile(`<([0-9A-Fa-f\s]+)>`)
)

// parseToUnicode parses bfchar/bfrange sections of a decoded CMap
// stream. Destination strings are UTF-16BE hex (possibly several
// code units, e.g. ligatures). Bounded: at most 65536 entries.
func parseToUnicode(data []byte) *toUnicode {
	cm := &toUnicode{m: map[uint64]string{}}
	add := func(src, dst []byte) {
		if len(src) == 0 || len(src) > 4 || len(cm.m) >= 65536 {
			return
		}
		cm.m[cmapKey(src)] = decodeUTF16BE(dst)
		if len(src) > cm.maxLen {
			cm.maxLen = len(src)
		}
	}
	for _, sec := range bfcharRe.FindAllSubmatch(data, -1) {
		toks := hexTokRe.FindAllSubmatch(sec[1], -1)
		for i := 0; i+1 < len(toks); i += 2 {
			add(hexBytes(toks[i][1]), hexBytes(toks[i+1][1]))
		}
	}
	for _, sec := range bfrangeRe.FindAllSubmatch(data, -1) {
		for _, line := range strings.Split(string(sec[1]), "\n") {
			toks := hexTokRe.FindAllStringSubmatch(line, -1)
			if len(toks) < 3 {
				continue
			}
			lo, hi := hexBytes([]byte(toks[0][1])), hexBytes([]byte(toks[1][1]))
			if len(lo) != len(hi) || len(lo) == 0 || len(lo) > 4 {
				continue
			}
			loV, hiV := codeValue(lo), codeValue(hi)
			if hiV < loV || hiV-loV > 65536 {
				continue
			}
			if strings.Contains(line, "[") {
				// <lo> <hi> [<dst1> <dst2> ...]
				for k := 0; k < len(toks)-2 && loV+uint32(k) <= hiV; k++ {
					add(codeBytes(loV+uint32(k), len(lo)), hexBytes([]byte(toks[2+k][1])))
				}
				continue
			}
			dst := hexBytes([]byte(toks[2][1]))
			if len(dst) < 2 {
				continue
			}
			base := codeValue(dst[len(dst)-2:])
			for v := loV; v <= hiV; v++ {
				d := append([]byte(nil), dst...)
				nv := base + (v - loV)
				d[len(d)-2] = byte(nv >> 8)
				d[len(d)-1] = byte(nv)
				add(codeBytes(v, len(lo)), d)
			}
		}
	}
	if len(cm.m) == 0 {
		return nil
	}
	return cm
}

func hexBytes(s []byte) []byte {
	var digits []byte
	for _, c := range s {
		if isHexDigit(c) {
			digits = append(digits, c)
		}
	}
	if len(digits)%2 == 1 {
		digits = append([]byte{'0'}, digits...)
	}
	out := make([]byte, len(digits)/2)
	for k := range out {
		out[k] = hexVal(digits[2*k])<<4 | hexVal(digits[2*k+1])
	}
	return out
}

func codeValue(b []byte) uint32 {
	var v uint32
	for _, c := range b {
		v = v<<8 | uint32(c)
	}
	return v
}

func codeBytes(v uint32, n int) []byte {
	out := make([]byte, n)
	for i := n - 1; i >= 0; i-- {
		out[i] = byte(v)
		v >>= 8
	}
	return out
}

// decode maps raw content-string bytes through the CMap, longest
// code first. Unmapped codes are skipped (declared loss, no garbage).
func (cm *toUnicode) decode(raw []byte) string {
	var b strings.Builder
	for i := 0; i < len(raw); {
		matched := false
		for n := cm.maxLen; n >= 1; n-- {
			if i+n > len(raw) {
				continue
			}
			if s, ok := cm.m[cmapKey(raw[i:i+n])]; ok {
				b.WriteString(s)
				i += n
				matched = true
				break
			}
		}
		if !matched {
			// Skip one presumed code (2 bytes for Type0) rather
			// than emitting a Latin-1 guess.
			step := cm.maxLen
			if step < 1 {
				step = 1
			}
			i += step
		}
	}
	return b.String()
}

// --- font resolution ----------------------------------------------------

// fontInfo reúne lo que el motor sabe de una fuente de recurso: su
// ToUnicode (si trae), si es CID de 2 bytes y los anchos de glifo
// en milésimas de em para avanzar x con coordenadas reales.
type fontInfo struct {
	cmap         *toUnicode
	isCID        bool
	widths       map[uint32]float64
	defaultWidth float64 // /DW en CID; 0 = estimar
}

// fontResolver resuelve nombres de recurso (/KTGASA, /F1, ...) a su
// fontInfo por página, siguiendo /Resources (en línea o indirecto),
// /Font y la herencia por /Parent. Cachea por objeto de fuente.
type fontResolver struct {
	byNum map[int]*object
	lim   Limits
	cache map[int]*fontInfo
}

func (fr *fontResolver) fontForObj(num int) *fontInfo {
	if fi, ok := fr.cache[num]; ok {
		return fi
	}
	fi := &fontInfo{widths: map[uint32]float64{}}
	fr.cache[num] = fi
	o, ok := fr.byNum[num]
	if !ok {
		return fi
	}
	fi.isCID = bytes.Contains(o.dict, []byte("/Type0")) || bytes.Contains(o.dict, []byte("/CIDFont"))
	if n, ok := refAfter(o.dict, "/ToUnicode"); ok {
		if cmObj, ok := fr.byNum[n]; ok && cmObj.hasStrm {
			if dec, err := cmObj.decode(fr.lim); err == nil {
				fi.cmap = parseToUnicode(dec)
			}
		}
	}
	// Fuentes simples: /FirstChar + /Widths [w...] (arreglo en línea
	// o referencia indirecta).
	if first, ok := dictInt(o.dict, "FirstChar"); ok {
		for i, w := range fr.numberArray(o.dict, "Widths") {
			fi.widths[uint32(first+i)] = w
		}
	}
	// CID: el descendiente trae /DW y /W con dos formas:
	// "c [w1 w2 ...]" y "cPrimero cUltimo w".
	if refs := dictRefs(o.dict, "DescendantFonts"); len(refs) > 0 {
		if desc, ok := fr.byNum[refs[0]]; ok {
			fi.isCID = true
			if dw, ok := dictInt(desc.dict, "DW"); ok {
				fi.defaultWidth = float64(dw)
			}
			fr.parseCIDWidths(desc.dict, fi)
		}
	}
	if dw, ok := dictInt(o.dict, "DW"); ok && fi.defaultWidth == 0 {
		fi.defaultWidth = float64(dw)
	}
	return fi
}

// numberArray lee /Clave [n n n] o /Clave n 0 R apuntando a un
// objeto cuyo cuerpo es el arreglo.
func (fr *fontResolver) numberArray(dict []byte, key string) []float64 {
	v, ok := dictValue(dict, key)
	if !ok {
		return nil
	}
	if m := refRe.FindSubmatch(bytes.TrimSpace(v)); m != nil && bytes.HasPrefix(bytes.TrimSpace(v), m[1]) {
		n, _ := strconv.Atoi(string(m[1]))
		if o, ok := fr.byNum[n]; ok {
			v = o.dict
		}
	}
	var out []float64
	for _, m := range numRe.FindAll(v, -1) {
		if f, err := strconv.ParseFloat(string(m), 64); err == nil {
			out = append(out, f)
		}
		if len(out) > 65536 {
			break
		}
	}
	return out
}

var cidWRe = regexp.MustCompile(`(\d+)\s+(?:\[([^\]]*)\]|(\d+)\s+([-+]?\d+(?:\.\d+)?))`)

func (fr *fontResolver) parseCIDWidths(dict []byte, fi *fontInfo) {
	v, ok := dictValue(dict, "W")
	if !ok {
		return
	}
	if m := refRe.FindSubmatch(bytes.TrimSpace(v)); m != nil && bytes.HasPrefix(bytes.TrimSpace(v), m[1]) {
		n, _ := strconv.Atoi(string(m[1]))
		if o, ok := fr.byNum[n]; ok {
			v = o.dict
		}
	}
	for _, m := range cidWRe.FindAllSubmatch(v, -1) {
		first, _ := strconv.Atoi(string(m[1]))
		if m[2] != nil {
			i := 0
			for _, wm := range numRe.FindAll(m[2], -1) {
				if w, err := strconv.ParseFloat(string(wm), 64); err == nil {
					fi.widths[uint32(first+i)] = w
				}
				i++
				if len(fi.widths) > 65536 {
					return
				}
			}
			continue
		}
		last, _ := strconv.Atoi(string(m[3]))
		w, _ := strconv.ParseFloat(string(m[4]), 64)
		if last < first || last-first > 65536 {
			continue
		}
		for c := first; c <= last; c++ {
			fi.widths[uint32(c)] = w
		}
	}
}

var fontEntryRe = regexp.MustCompile(`/([^\s/<>\[\](){}%]+)\s+(\d+)\s+\d+\s+R`)

// dictAfter returns the balanced <<...>> dictionary following key in
// dict, resolving an indirect reference when present.
func (fr *fontResolver) dictAfter(dict []byte, key string) []byte {
	j := bytes.Index(dict, []byte(key))
	if j < 0 {
		return nil
	}
	rest := bytes.TrimLeft(dict[j+len(key):], " \t\r\n\f\x00")
	if !bytes.HasPrefix(rest, []byte("<<")) {
		if m := refRe.FindSubmatch(rest); m != nil {
			if n, err := strconv.Atoi(string(m[1])); err == nil {
				if o, ok := fr.byNum[n]; ok {
					return o.dict
				}
			}
		}
		return nil
	}
	return balancedBytes(rest, "<<", ">>")
}

// pageFonts returns name -> fontInfo for a page object (nil-safe).
func (fr *fontResolver) pageFonts(page *object) map[string]*fontInfo {
	for o := page; o != nil; {
		if res := fr.dictAfter(o.dict, "/Resources"); res != nil {
			if fontDict := fr.dictAfter(res, "/Font"); fontDict != nil {
				out := map[string]*fontInfo{}
				for _, m := range fontEntryRe.FindAllSubmatch(fontDict, -1) {
					num, _ := strconv.Atoi(string(m[2]))
					out[decodeName(string(m[1]))] = fr.fontForObj(num)
				}
				if len(out) > 0 {
					return out
				}
			}
		}
		n, ok := refAfter(o.dict, "/Parent")
		if !ok {
			return nil
		}
		parent, ok := fr.byNum[n]
		if !ok || parent == o {
			return nil
		}
		o = parent
	}
	return nil
}

// globalFonts is the fallback for pseudo-pages (page dicts hidden in
// object streams): every /Font entry anywhere, plus each font's
// subset tag (/KTGASA+DejaVu... -> KTGASA) as a name.
func (fr *fontResolver) globalFonts(uniq []*object) map[string]*fontInfo {
	out := map[string]*fontInfo{}
	for _, o := range uniq {
		if fontDict := fr.dictAfter(o.dict, "/Font"); fontDict != nil {
			for _, m := range fontEntryRe.FindAllSubmatch(fontDict, -1) {
				num, _ := strconv.Atoi(string(m[2]))
				out[decodeName(string(m[1]))] = fr.fontForObj(num)
			}
		}
		if j := bytes.Index(o.dict, []byte("/BaseFont")); j >= 0 {
			rest := bytes.TrimLeft(o.dict[j+len("/BaseFont"):], " \t\r\n")
			if len(rest) > 1 && rest[0] == '/' {
				name := rest[1:]
				if k := bytes.IndexAny(name, " \t\r\n/<>()[]{}%"); k >= 0 {
					name = name[:k]
				}
				if plus := bytes.IndexByte(name, '+'); plus > 0 {
					out[string(name[:plus])] = fr.fontForObj(o.num)
				}
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// decodeName expands #xx escapes in a PDF name.
func decodeName(s string) string {
	if !strings.Contains(s, "#") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '#' && i+2 < len(s) && isHexDigit(s[i+1]) && isHexDigit(s[i+2]) {
			b.WriteByte(hexVal(s[i+1])<<4 | hexVal(s[i+2]))
			i += 2
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// --- decodificación por glifo con ancho ---

type glyph struct {
	text  string
	width float64 // milésimas de em
}

// decodeGlyphs parte los bytes de una cadena mostrada en glifos con
// texto y ancho. Con ToUnicode manda el mapa (código más largo
// primero; código sin mapa se salta, nunca se muestra basura). Sin
// mapa: WinAnsi/UTF-16BE, salvo bytes con pinta de CID en un
// documento con fuentes mapeadas, que se descartan como antes.
func decodeGlyphs(raw []byte, fi *fontInfo, all map[string]*fontInfo) []glyph {
	if fi != nil && fi.cmap != nil {
		cm := fi.cmap
		var out []glyph
		for i := 0; i < len(raw); {
			matched := false
			for n := cm.maxLen; n >= 1; n-- {
				if i+n > len(raw) {
					continue
				}
				if s, ok := cm.m[cmapKey(raw[i:i+n])]; ok {
					code := codeValue(raw[i : i+n])
					out = append(out, glyph{text: s, width: fi.widthOf(code, s)})
					i += n
					matched = true
					break
				}
			}
			if !matched {
				step := cm.maxLen
				if step < 1 {
					step = 1
				}
				i += step
			}
		}
		return out
	}
	if fi != nil && fi.isCID {
		// CID sin ToUnicode: códigos de 2 bytes con ancho /W si lo
		// hay, pero texto ilegible sin mapa; no se inventa.
		return nil
	}
	anyCmap := false
	for _, f := range all {
		if f != nil && f.cmap != nil {
			anyCmap = true
			break
		}
	}
	if anyCmap && looksLikeCID(raw) {
		return nil
	}
	text := decodeTextBytes(raw)
	var out []glyph
	// Con anchos de fuente simple y bytes 1:1 con el texto, el ancho
	// sale de /Widths por código; si no, estimación por runa.
	if fi != nil && len(fi.widths) > 0 && len([]rune(text)) == len(raw) {
		for i, r := range []rune(text) {
			out = append(out, glyph{text: string(r), width: fi.widthOf(uint32(raw[i]), string(r))})
		}
		return out
	}
	for _, r := range text {
		out = append(out, glyph{text: string(r), width: estimateWidth(r)})
	}
	return out
}

func (fi *fontInfo) widthOf(code uint32, text string) float64 {
	if w, ok := fi.widths[code]; ok {
		return w
	}
	if fi.defaultWidth > 0 {
		return fi.defaultWidth
	}
	r := []rune(text)
	if len(r) == 1 {
		return estimateWidth(r[0])
	}
	return 500
}

// estimateWidth es la estimación AFM genérica (Helvetica) cuando la
// fuente no trae anchos: suficiente para cajas aproximadas de
// palabra, declarada como estimación en words.go.
func estimateWidth(r rune) float64 {
	switch {
	case r == ' ':
		return 278
	case r >= '0' && r <= '9':
		return 556
	case strings.ContainsRune("ijlíì.,:;'!|", r):
		return 278
	case strings.ContainsRune("ftr-()[]", r):
		return 333
	case r == 'm' || r == 'M':
		return 833
	case r == 'w':
		return 722
	case r == 'W':
		return 944
	case r >= 'A' && r <= 'Z':
		return 667
	case r >= 0x1100: // CJK y anchos: em completo aproximado
		return 1000
	default:
		return 556
	}
}
