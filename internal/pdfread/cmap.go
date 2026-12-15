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

// fontCMaps resolves resource font names (/KTGASA, /F1, ...) to their
// ToUnicode maps for one page, following /Resources (inline or
// indirect), /Font (inline or indirect) and /Parent inheritance.
// Results are cached per font object across pages.
type fontResolver struct {
	byNum map[int]*object
	lim   Limits
	cache map[int]*toUnicode // font object num -> cmap (nil = none)
}

func (fr *fontResolver) cmapForFontObj(num int) *toUnicode {
	if cm, ok := fr.cache[num]; ok {
		return cm
	}
	fr.cache[num] = nil
	o, ok := fr.byNum[num]
	if !ok {
		return nil
	}
	n, ok := refAfter(o.dict, "/ToUnicode")
	if !ok {
		return nil
	}
	cmObj, ok := fr.byNum[n]
	if !ok || !cmObj.hasStrm {
		return nil
	}
	dec, err := cmObj.decode(fr.lim)
	if err != nil {
		return nil
	}
	cm := parseToUnicode(dec)
	fr.cache[num] = cm
	return cm
}

var fontEntryRe = regexp.MustCompile(`/([^\s/<>\[\](){}%]+)\s+(\d+)\s+\d+\s+R`)

// dictAfter returns the balanced <<...>> dictionary following key in
// dict, resolving an indirect reference when present.
func (fr *fontResolver) dictAfter(dict []byte, key string) []byte {
	j := bytes.Index(dict, []byte(key))
	if j < 0 {
		return nil
	}
	rest := dict[j+len(key):]
	rest = bytes.TrimLeft(rest, " \t\r\n\f\x00")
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
	if !bytes.HasPrefix(rest, []byte("<<")) {
		return nil
	}
	depth := 0
	for i := 0; i+1 < len(rest); i++ {
		if rest[i] == '<' && rest[i+1] == '<' {
			depth++
			i++
		} else if rest[i] == '>' && rest[i+1] == '>' {
			depth--
			i++
			if depth == 0 {
				return rest[:i+1]
			}
		}
	}
	return rest
}

// pageFonts returns name -> cmap for a page object (nil-safe).
func (fr *fontResolver) pageFonts(page *object) map[string]*toUnicode {
	for o := page; o != nil; {
		if res := fr.dictAfter(o.dict, "/Resources"); res != nil {
			if fontDict := fr.dictAfter(res, "/Font"); fontDict != nil {
				out := map[string]*toUnicode{}
				for _, m := range fontEntryRe.FindAllSubmatch(fontDict, -1) {
					num, _ := strconv.Atoi(string(m[2]))
					if cm := fr.cmapForFontObj(num); cm != nil {
						out[decodeName(string(m[1]))] = cm
					}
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
func (fr *fontResolver) globalFonts(uniq []*object) map[string]*toUnicode {
	out := map[string]*toUnicode{}
	for _, o := range uniq {
		if fontDict := fr.dictAfter(o.dict, "/Font"); fontDict != nil {
			for _, m := range fontEntryRe.FindAllSubmatch(fontDict, -1) {
				num, _ := strconv.Atoi(string(m[2]))
				if cm := fr.cmapForFontObj(num); cm != nil {
					out[decodeName(string(m[1]))] = cm
				}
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
					if cm := fr.cmapForFontObj(o.num); cm != nil {
						out[string(name[:plus])] = cm
					}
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
