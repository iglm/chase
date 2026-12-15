package pdfread

import (
	"strconv"
	"strings"
	"unicode/utf16"
)

// Content-stream text extraction: a small tokenizer over PDF operators.
// Only text-showing operators produce output (Tj, TJ, ', "); line-move
// operators (Td, TD, T*, ET) become newlines. Everything else (fonts,
// colours, paths, images) is skipped, which is exactly the point: a
// scanned page yields "" here, never invented text.

type operand struct {
	text  string
	num   float64
	isNum bool
	arr   []arrItem
	isArr bool
}

type arrItem struct {
	text  string
	num   float64
	isNum bool
}

func extractContentText(data []byte) string {
	var out strings.Builder
	var stack []operand
	lastText := func() string {
		for i := len(stack) - 1; i >= 0; i-- {
			if !stack[i].isNum && !stack[i].isArr {
				return stack[i].text
			}
		}
		return ""
	}
	newline := func() {
		if out.Len() > 0 {
			out.WriteByte('\n')
		}
	}

	i := 0
	for i < len(data) {
		c := data[i]
		switch {
		case isWS(c):
			i++
		case c == '%': // comment to end of line
			for i < len(data) && data[i] != '\n' && data[i] != '\r' {
				i++
			}
		case c == '(':
			s, next, ok := parseLiteralString(data, i)
			if !ok {
				return out.String()
			}
			stack = append(stack, operand{text: s})
			i = next
		case c == '<' && i+1 < len(data) && data[i+1] == '<':
			// Inline dictionary (e.g. marked content): skip to >>.
			if j := strings.Index(string(data[i:]), ">>"); j >= 0 {
				i += j + 2
			} else {
				return out.String()
			}
		case c == '<':
			s, next, ok := parseHexString(data, i)
			if !ok {
				i++
				continue
			}
			stack = append(stack, operand{text: s})
			i = next
		case c == '[':
			arr, next := parseArray(data, i)
			stack = append(stack, operand{arr: arr, isArr: true})
			i = next
		case c == '/' || c == ']':
			// Name or stray bracket: skip the token, keep stack clean
			// of non-text operands that could confuse lastText.
			i++
			for i < len(data) && !isWS(data[i]) && !strings.ContainsRune("()<>[]{}/%", rune(data[i])) {
				i++
			}
		case isNumberStart(data, i):
			j := i
			for j < len(data) && (data[j] >= '0' && data[j] <= '9' || data[j] == '.' || data[j] == '+' || data[j] == '-') {
				j++
			}
			if n, err := strconv.ParseFloat(string(data[i:j]), 64); err == nil {
				stack = append(stack, operand{num: n, isNum: true})
			}
			i = j
		default:
			// Operator word: letters plus ' " *.
			j := i
			for j < len(data) && (isNameChar(data[j]) || data[j] == '\'' || data[j] == '"' || data[j] == '*') {
				j++
			}
			if j == i {
				i++ // unknown byte: skip, never loop forever
				continue
			}
			op := string(data[i:j])
			i = j
			switch op {
			case "Tj":
				out.WriteString(lastText())
			case "'", "\"":
				newline()
				out.WriteString(lastText())
			case "TJ":
				for k := len(stack) - 1; k >= 0; k-- {
					if stack[k].isArr {
						out.WriteString(joinTJ(stack[k].arr))
						break
					}
				}
			case "Td", "TD", "T*", "ET":
				newline()
			}
			stack = stack[:0]
		}
	}
	return out.String()
}

// joinTJ concatenates a TJ array. Kerning numbers are in thousandths
// of an em and are subtracted from the glyph position, so a large
// negative number is a visible gap: below -100 we call it a word space
// (heuristic, documented; letter-spacing adjustments are smaller).
func joinTJ(arr []arrItem) string {
	var b strings.Builder
	for _, it := range arr {
		if it.isNum {
			if it.num <= -100 && b.Len() > 0 {
				b.WriteByte(' ')
			}
			continue
		}
		b.WriteString(it.text)
	}
	return b.String()
}

func parseArray(data []byte, i int) ([]arrItem, int) {
	// data[i] == '['
	var arr []arrItem
	i++
	for i < len(data) {
		c := data[i]
		switch {
		case isWS(c):
			i++
		case c == ']':
			return arr, i + 1
		case c == '(':
			s, next, ok := parseLiteralString(data, i)
			if !ok {
				return arr, len(data)
			}
			arr = append(arr, arrItem{text: s})
			i = next
		case c == '<' && !(i+1 < len(data) && data[i+1] == '<'):
			s, next, ok := parseHexString(data, i)
			if !ok {
				i++
				continue
			}
			arr = append(arr, arrItem{text: s})
			i = next
		case isNumberStart(data, i):
			j := i
			for j < len(data) && (data[j] >= '0' && data[j] <= '9' || data[j] == '.' || data[j] == '+' || data[j] == '-') {
				j++
			}
			if n, err := strconv.ParseFloat(string(data[i:j]), 64); err == nil {
				arr = append(arr, arrItem{num: n, isNum: true})
			}
			i = j
		default:
			i++
		}
	}
	return arr, i
}

func isNumberStart(data []byte, i int) bool {
	c := data[i]
	if c >= '0' && c <= '9' {
		return true
	}
	if (c == '+' || c == '-' || c == '.') && i+1 < len(data) {
		n := data[i+1]
		return n >= '0' && n <= '9' || n == '.'
	}
	return false
}

// parseLiteralString parses "(...)" at data[i], honouring nested
// parentheses and the PDF escapes: \n \r \t \b \f \( \) \\, octal
// \ddd, and backslash-newline line continuation.
func parseLiteralString(data []byte, i int) (string, int, bool) {
	if i >= len(data) || data[i] != '(' {
		return "", i, false
	}
	var raw []byte
	depth := 1
	i++
	for i < len(data) {
		c := data[i]
		switch c {
		case '\\':
			i++
			if i >= len(data) {
				return decodeTextBytes(raw), i, true
			}
			e := data[i]
			switch {
			case e == 'n':
				raw = append(raw, '\n')
				i++
			case e == 'r':
				raw = append(raw, '\r')
				i++
			case e == 't':
				raw = append(raw, '\t')
				i++
			case e == 'b':
				raw = append(raw, '\b')
				i++
			case e == 'f':
				raw = append(raw, '\f')
				i++
			case e == '(' || e == ')' || e == '\\':
				raw = append(raw, e)
				i++
			case e == '\n':
				i++ // line continuation: adds nothing
			case e == '\r':
				i++
				if i < len(data) && data[i] == '\n' {
					i++
				}
			case e >= '0' && e <= '7':
				v := 0
				for k := 0; k < 3 && i < len(data) && data[i] >= '0' && data[i] <= '7'; k++ {
					v = v*8 + int(data[i]-'0')
					i++
				}
				raw = append(raw, byte(v))
			default:
				raw = append(raw, e)
				i++
			}
		case '(':
			depth++
			raw = append(raw, c)
			i++
		case ')':
			depth--
			i++
			if depth == 0 {
				return decodeTextBytes(raw), i, true
			}
			raw = append(raw, c)
		default:
			raw = append(raw, c)
			i++
		}
	}
	return decodeTextBytes(raw), i, true // unterminated: keep what we have
}

// parseHexString parses "<...>" at data[i] (not a << dict >>).
func parseHexString(data []byte, i int) (string, int, bool) {
	if i >= len(data) || data[i] != '<' {
		return "", i, false
	}
	var digits []byte
	i++
	for i < len(data) && data[i] != '>' {
		if isHexDigit(data[i]) {
			digits = append(digits, data[i])
		}
		i++
	}
	if i >= len(data) {
		return "", i, false
	}
	i++ // consume '>'
	if len(digits)%2 == 1 {
		digits = append(digits, '0') // PDF pads a trailing nibble
	}
	raw := make([]byte, len(digits)/2)
	for k := range raw {
		raw[k] = hexVal(digits[2*k])<<4 | hexVal(digits[2*k+1])
	}
	return decodeTextBytes(raw), i, true
}

func isHexDigit(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

func hexVal(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	default:
		return c - 'A' + 10
	}
}

// winAnsiHigh maps bytes 0x80-0x9F (undefined slots become space).
// Everything else is Latin-1, which covers Spanish á é í ó ú ñ ¡ ¿.
var winAnsiHigh = []rune{
	'€', ' ', '‚', 'ƒ', '„', '…', '†', '‡',
	'ˆ', '‰', 'Š', '‹', 'Œ', ' ', 'Ž', ' ',
	' ', '‘', '’', '“', '”', '•', '–', '—',
	'˜', '™', 'š', '›', 'œ', ' ', 'ž', 'Ÿ',
}

// decodeTextBytes turns PDF string bytes into Go text: UTF-16BE when
// a BOM (or the tell-tale zero-byte pattern) is present, WinAnsi /
// Latin-1 otherwise. Control bytes become spaces.
func decodeTextBytes(raw []byte) string {
	if len(raw) >= 2 && raw[0] == 0xFE && raw[1] == 0xFF {
		return decodeUTF16BE(raw[2:])
	}
	if len(raw) >= 4 && len(raw)%2 == 0 {
		zeros := 0
		for k := 0; k < len(raw); k += 2 {
			if raw[k] == 0 {
				zeros++
			}
		}
		if zeros*2 > len(raw)/2 {
			return decodeUTF16BE(raw)
		}
	}
	var b strings.Builder
	b.Grow(len(raw))
	for _, c := range raw {
		switch {
		case c == '\n' || c == '\r' || c == '\t':
			b.WriteByte(' ')
		case c < 0x20 || c == 0x7F:
			b.WriteByte(' ')
		case c >= 0x80 && c <= 0x9F:
			b.WriteRune(winAnsiHigh[c-0x80])
		default:
			b.WriteRune(rune(c))
		}
	}
	return b.String()
}

func decodeUTF16BE(raw []byte) string {
	u := make([]uint16, 0, len(raw)/2)
	for k := 0; k+1 < len(raw); k += 2 {
		u = append(u, uint16(raw[k])<<8|uint16(raw[k+1]))
	}
	return string(utf16.Decode(u))
}

// normalizeText collapses whitespace per line and drops blank lines,
// keeping line structure (headings stay headings).
func normalizeText(s string) string {
	var lines []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.Join(strings.Fields(line), " ")
		if line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}
