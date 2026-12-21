// Package textoweb cosecha capacidades de texto/web (oleada 2: 11-16, 30, 92)
// en Go puro, solo biblioteca estándar, sin cgo. Sin os/net en la librería:
// compila también a Wasm (GOOS=js GOARCH=wasm).
package textoweb

import (
	"regexp"
	"strings"
	"unicode"
)

// --- Capacidad 30: normalización de texto (ftfy/unicodedata) ---

var mojibake = []struct{ from, to string }{
	{"Ã¡", "á"}, {"Ã©", "é"}, {"Ã­", "í"}, {"Ã³", "ó"}, {"Ãº", "ú"},
	{"Ã±", "ñ"}, {"Ã¼", "ü"}, {"Ã§", "ç"}, {"Ã£", "ã"}, {"Ãµ", "õ"},
	{"Ã ", "à"}, {"Ã¨", "è"}, {"Ãª", "ê"}, {"Ã®", "î"}, {"Ã´", "ô"},
	{"Ã\u0081", "Á"}, {"Ã‰", "É"}, {"Ã\u008d", "Í"}, {"Ã“", "Ó"}, {"Ãš", "Ú"}, {"Ã‘", "Ñ"},
	{"â€œ", "“"}, {"â€\u009d", "”"}, {"â€™", "’"}, {"â€˜", "‘"},
	{"â€“", "–"}, {"â€”", "—"}, {"â€¦", "…"}, {"Â¡", "¡"}, {"Â¿", "¿"}, {"Â°", "°"}, {"Â ", " "},
}

// FixMojibake repara secuencias UTF-8 leídas como Latin-1/Windows-1252 más comunes.
func FixMojibake(s string) string {
	for _, m := range mojibake {
		s = strings.ReplaceAll(s, m.from, m.to)
	}
	return s
}

var accentBase = map[rune]rune{}

func init() {
	groups := map[rune]string{
		'a': "àáâãäåāăąǎȁȃạảấầẩẫậắằẳẵặ", 'A': "ÀÁÂÃÄÅĀĂĄǍȀȂẠẢẤẦẨẪẬẮẰẲẴẶ",
		'c': "çćĉċč", 'C': "ÇĆĈĊČ", 'd': "ďđð", 'D': "ĎĐÐ",
		'e': "èéêëēĕėęěȅȇẹẻẽếềểễệ", 'E': "ÈÉÊËĒĔĖĘĚȄȆẸẺẼẾỀỂỄỆ",
		'g': "ĝğġģ", 'G': "ĜĞĠĢ", 'h': "ĥħ", 'H': "ĤĦ",
		'i': "ìíîïĩīĭįıǐȉȋịỉ", 'I': "ÌÍÎÏĨĪĬĮİǏȈȊỊỈ",
		'j': "ĵ", 'J': "Ĵ", 'k': "ķ", 'K': "Ķ", 'l': "ĺļľŀł", 'L': "ĹĻĽĿŁ",
		'n': "ñńņň", 'N': "ÑŃŅŇ",
		'o': "òóôõöøōŏőǒȍȏọỏốồổỗộớờởỡợơ", 'O': "ÒÓÔÕÖØŌŎŐǑȌȎỌỎỐỒỔỖỘỚỜỞỠỢƠ",
		'r': "ŕŗř", 'R': "ŔŖŘ", 's': "śŝşšș", 'S': "ŚŜŞŠȘ",
		't': "ţťŧț", 'T': "ŢŤŦȚ",
		'u': "ùúûüũūŭůűųǔȕȗụủứừửữựư", 'U': "ÙÚÛÜŨŪŬŮŰŲǓȔȖỤỦỨỪỬỮỰƯ",
		'y': "ýÿŷỳỵỷỹ", 'Y': "ÝŶỲỴỶỸ", 'z': "źżž", 'Z': "ŹŻŽ",
	}
	for base, chars := range groups {
		for _, r := range chars {
			accentBase[r] = base
		}
	}
}

// StripAccents quita diacríticos latinos (equivalente a NFD + borrar Mn en Python).
func StripAccents(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		switch r {
		case 'æ':
			b.WriteString("ae")
		case 'Æ':
			b.WriteString("AE")
		case 'œ':
			b.WriteString("oe")
		case 'Œ':
			b.WriteString("OE")
		case 'ß':
			b.WriteString("ss")
		default:
			if base, ok := accentBase[r]; ok {
				b.WriteRune(base)
			} else {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

// ComposeNFC compone base+marca combinante (agudo, grave, circunflejo, tilde,
// diéresis, cedilla) para vocales latinas y ñ/ç: subconjunto NFC útil ES/PT/FR.
func ComposeNFC(s string) string {
	marks := map[rune]map[rune]rune{
		'\u0301': {'a': 'á', 'e': 'é', 'i': 'í', 'o': 'ó', 'u': 'ú', 'y': 'ý', 'A': 'Á', 'E': 'É', 'I': 'Í', 'O': 'Ó', 'U': 'Ú'},
		'\u0300': {'a': 'à', 'e': 'è', 'i': 'ì', 'o': 'ò', 'u': 'ù', 'A': 'À', 'E': 'È', 'I': 'Ì', 'O': 'Ò', 'U': 'Ù'},
		'\u0302': {'a': 'â', 'e': 'ê', 'i': 'î', 'o': 'ô', 'u': 'û', 'A': 'Â', 'E': 'Ê', 'I': 'Î', 'O': 'Ô', 'U': 'Û'},
		'\u0303': {'a': 'ã', 'n': 'ñ', 'o': 'õ', 'A': 'Ã', 'N': 'Ñ', 'O': 'Õ'},
		'\u0308': {'a': 'ä', 'e': 'ë', 'i': 'ï', 'o': 'ö', 'u': 'ü', 'A': 'Ä', 'E': 'Ë', 'I': 'Ï', 'O': 'Ö', 'U': 'Ü'},
		'\u0327': {'c': 'ç', 'C': 'Ç'},
	}
	runes := []rune(s)
	out := make([]rune, 0, len(runes))
	for _, r := range runes {
		if table, ok := marks[r]; ok && len(out) > 0 {
			if composed, ok2 := table[out[len(out)-1]]; ok2 {
				out[len(out)-1] = composed
				continue
			}
		}
		out = append(out, r)
	}
	return string(out)
}

var multiSpace = regexp.MustCompile(`[ \t\f\v]+`)

// CollapseWhitespace colapsa espacios y líneas en blanco repetidas.
func CollapseWhitespace(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = multiSpace.ReplaceAllString(s, " ")
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	s = strings.Join(lines, "\n")
	for strings.Contains(s, "\n\n\n") {
		s = strings.ReplaceAll(s, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(s)
}

// NormalizeOptions controla NormalizeText.
type NormalizeOptions struct {
	FixMojibake bool
	SmartQuotes bool // “” ‘’ -> " '
	StripAccent bool
	Lower       bool
	Collapse    bool
}

// NormalizeText limpia texto de OCR/web/manuscritos.
func NormalizeText(s string, o NormalizeOptions) string {
	if o.FixMojibake {
		s = FixMojibake(s)
	}
	s = ComposeNFC(s)
	repl := strings.NewReplacer(
		"\u00a0", " ", "\u200b", "", "\u200c", "", "\u200d", "", "\ufeff", "",
		"\u202f", " ", "\u2009", " ", "–", "-", "—", "-", "…", "...",
	)
	s = repl.Replace(s)
	if o.SmartQuotes {
		s = strings.NewReplacer("“", `"`, "”", `"`, "‘", "'", "’", "'", "«", `"`, "»", `"`).Replace(s)
	}
	if o.StripAccent {
		s = StripAccents(s)
	}
	if o.Lower {
		s = strings.ToLower(s)
	}
	if o.Collapse {
		s = CollapseWhitespace(s)
	}
	return s
}

// DefaultNormalize es la limpieza habitual de la casa.
func DefaultNormalize(s string) string {
	return NormalizeText(s, NormalizeOptions{FixMojibake: true, SmartQuotes: true, Collapse: true})
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// Slugify produce un slug ASCII (sin acentos, minúsculas, guiones).
func Slugify(s string) string {
	s = strings.ToLower(StripAccents(FixMojibake(s)))
	return strings.Trim(nonSlug.ReplaceAllString(s, "-"), "-")
}

// FoldKey es clave de comparación insensible a acentos/mayúsculas/espacios.
func FoldKey(s string) string {
	return CollapseWhitespace(strings.ToLower(StripAccents(DefaultNormalize(s))))
}
