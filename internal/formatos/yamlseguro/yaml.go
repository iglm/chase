// Package yamlseguro parsea un subconjunto seguro de YAML (capacidad 106):
// mapas y listas por indentación, escalares tipados, flujo [..]/{..},
// bloques | y >, anclas/alias, clave de fusión <<, comentarios y documentos
// múltiples. Rechaza etiquetas personalizadas, tabuladores y claves
// duplicadas; no ejecuta nada. Solo biblioteca estándar.
package yamlseguro

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

type line struct {
	indent int
	text   string
	num    int
}

// Parse parsea el primer documento.
func Parse(data []byte) (any, error) {
	docs, err := ParseAll(data)
	if err != nil {
		return nil, err
	}
	if len(docs) == 0 {
		return nil, nil
	}
	return docs[0], nil
}

// ParseAll parsea todos los documentos separados por ---.
func ParseAll(data []byte) ([]any, error) {
	raw := strings.ReplaceAll(string(data), "\r\n", "\n")
	var docs [][]string
	cur := []string{}
	flush := func() { docs = append(docs, cur); cur = []string{} }
	for _, l := range strings.Split(raw, "\n") {
		t := strings.TrimSpace(l)
		if t == "---" || strings.HasPrefix(t, "--- ") {
			if len(cur) > 0 {
				flush()
			}
			if rest := strings.TrimSpace(strings.TrimPrefix(t, "---")); rest != "" {
				cur = append(cur, rest)
			}
			continue
		}
		if t == "..." {
			flush()
			continue
		}
		cur = append(cur, l)
	}
	flush()
	var out []any
	for _, d := range docs {
		lines, err := lex(d)
		if err != nil {
			return nil, err
		}
		if len(lines) == 0 {
			continue
		}
		p := &parser{lines: lines, anchors: map[string]any{}}
		val, err := p.parseBlock(lines[0].indent)
		if err != nil {
			return nil, err
		}
		if p.pos < len(p.lines) {
			return nil, fmt.Errorf("línea %d: contenido inesperado %q", p.lines[p.pos].num, p.lines[p.pos].text)
		}
		out = append(out, val)
	}
	return out, nil
}

func lex(raw []string) ([]line, error) {
	var out []line
	for i, l := range raw {
		if strings.ContainsRune(strings.TrimRight(l, " "), '\t') && strings.HasPrefix(strings.TrimLeft(l, " "), "\t") {
			return nil, fmt.Errorf("línea %d: tabulador en la indentación", i+1)
		}
		trimmed := strings.TrimSpace(l)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := len(l) - len(strings.TrimLeft(l, " "))
		out = append(out, line{indent: indent, text: strings.TrimRight(l[indent:], " "), num: i + 1})
	}
	return out, nil
}

type parser struct {
	lines   []line
	pos     int
	anchors map[string]any
}

func stripComment(s string) string {
	inS, inD := false, false
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\'':
			if !inD {
				inS = !inS
			}
		case '"':
			if !inS && (i == 0 || s[i-1] != '\\') {
				inD = !inD
			}
		case '#':
			if !inS && !inD && (i == 0 || s[i-1] == ' ') {
				return strings.TrimRight(s[:i], " ")
			}
		}
	}
	return s
}

// splitKey separa "clave: resto" respetando comillas y flujo. ok=false si no es mapa.
func splitKey(s string) (key, rest string, ok bool) {
	inS, inD, depth := false, false, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\'':
			if !inD {
				inS = !inS
			}
		case '"':
			if !inS && (i == 0 || s[i-1] != '\\') {
				inD = !inD
			}
		case '[', '{':
			if !inS && !inD {
				depth++
			}
		case ']', '}':
			if !inS && !inD {
				depth--
			}
		case ':':
			if !inS && !inD && depth == 0 && (i+1 == len(s) || s[i+1] == ' ') {
				return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+1:]), true
			}
		}
	}
	return "", "", false
}

func (p *parser) parseBlock(indent int) (any, error) {
	if p.pos >= len(p.lines) {
		return nil, nil
	}
	l := p.lines[p.pos]
	if l.indent < indent {
		return nil, nil
	}
	text := stripComment(l.text)
	if text == "-" || strings.HasPrefix(text, "- ") {
		return p.parseSeq(indent)
	}
	if _, _, ok := splitKey(text); ok {
		return p.parseMap(indent)
	}
	p.pos++
	return p.parseScalarOrFlow(text, l.num)
}

func (p *parser) parseSeq(indent int) (any, error) {
	var out []any
	for p.pos < len(p.lines) {
		l := p.lines[p.pos]
		text := stripComment(l.text)
		if l.indent != indent || !(text == "-" || strings.HasPrefix(text, "- ")) {
			break
		}
		rest := strings.TrimSpace(strings.TrimPrefix(text, "-"))
		if rest == "" {
			p.pos++
			if p.pos < len(p.lines) && p.lines[p.pos].indent > indent {
				v, err := p.parseBlock(p.lines[p.pos].indent)
				if err != nil {
					return nil, err
				}
				out = append(out, v)
			} else {
				out = append(out, nil)
			}
			continue
		}
		// Elemento en línea: puede abrir un mapa cuyo resto sigue indentado.
		if _, _, isMap := splitKey(rest); isMap {
			// Reescribe la línea actual como línea de mapa con indentación virtual.
			p.lines[p.pos] = line{indent: indent + 2, text: rest, num: l.num}
			v, err := p.parseMap(indent + 2)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
			continue
		}
		p.pos++
		v, err := p.parseValueInline(rest, indent, l.num)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func (p *parser) parseMap(indent int) (any, error) {
	out := map[string]any{}
	explicit := map[string]bool{}
	for p.pos < len(p.lines) {
		l := p.lines[p.pos]
		if l.indent != indent {
			break
		}
		text := stripComment(l.text)
		keyRaw, rest, ok := splitKey(text)
		if !ok {
			break
		}
		keyAny, err := p.parseScalarOrFlow(keyRaw, l.num)
		if err != nil {
			return nil, err
		}
		key := fmt.Sprint(keyAny)
		p.pos++
		var val any
		if rest == "" {
			if p.pos < len(p.lines) && p.lines[p.pos].indent > indent {
				val, err = p.parseBlock(p.lines[p.pos].indent)
				if err != nil {
					return nil, err
				}
			} else if p.pos < len(p.lines) && p.lines[p.pos].indent == indent &&
				(p.lines[p.pos].text == "-" || strings.HasPrefix(p.lines[p.pos].text, "- ")) {
				// Secuencia al mismo nivel que su clave (válido en YAML).
				val, err = p.parseSeq(indent)
				if err != nil {
					return nil, err
				}
			} else {
				val = nil
			}
		} else {
			val, err = p.parseValueInline(rest, indent, l.num)
			if err != nil {
				return nil, err
			}
		}
		if key == "<<" {
			mergeInto(out, val)
			continue
		}
		if explicit[key] {
			return nil, fmt.Errorf("línea %d: clave duplicada %q", l.num, key)
		}
		explicit[key] = true
		out[key] = val
	}
	return out, nil
}

func mergeInto(dst map[string]any, val any) {
	switch v := val.(type) {
	case map[string]any:
		for k, x := range v {
			if _, exists := dst[k]; !exists {
				dst[k] = x
			}
		}
	case []any:
		for _, item := range v {
			mergeInto(dst, item)
		}
	}
}

// parseValueInline maneja anclas, alias, bloques |/> y escalares/flujo.
func (p *parser) parseValueInline(s string, indent, num int) (any, error) {
	s = strings.TrimSpace(s)
	anchor := ""
	if strings.HasPrefix(s, "&") {
		parts := strings.SplitN(s, " ", 2)
		anchor = parts[0][1:]
		if len(parts) == 1 {
			// Ancla sobre bloque siguiente.
			if p.pos < len(p.lines) && p.lines[p.pos].indent > indent {
				v, err := p.parseBlock(p.lines[p.pos].indent)
				if err != nil {
					return nil, err
				}
				p.anchors[anchor] = v
				return v, nil
			}
			p.anchors[anchor] = nil
			return nil, nil
		}
		s = strings.TrimSpace(parts[1])
	}
	if strings.HasPrefix(s, "*") {
		name := strings.Fields(s[1:])[0]
		v, ok := p.anchors[name]
		if !ok {
			return nil, fmt.Errorf("línea %d: alias desconocido *%s", num, name)
		}
		return v, nil
	}
	if strings.HasPrefix(s, "!") {
		return nil, fmt.Errorf("línea %d: etiquetas YAML no permitidas en el subconjunto seguro", num)
	}
	if s == "|" || s == ">" || s == "|-" || s == ">-" || s == "|+" || s == ">+" ||
		(len(s) == 2 && (s[0] == '|' || s[0] == '>') && s[1] >= '1' && s[1] <= '9') {
		v, err := p.parseBlockScalar(s, indent)
		if err != nil {
			return nil, err
		}
		if anchor != "" {
			p.anchors[anchor] = v
		}
		return v, nil
	}
	v, err := p.parseScalarOrFlow(s, num)
	if err != nil {
		return nil, err
	}
	if anchor != "" {
		p.anchors[anchor] = v
	}
	return v, nil
}

func (p *parser) parseBlockScalar(header string, parentIndent int) (any, error) {
	folded := header[0] == '>'
	chomp := byte(0)
	if len(header) > 1 {
		chomp = header[1]
	}
	var block []line
	blockIndent := -1
	for p.pos < len(p.lines) && p.lines[p.pos].indent > parentIndent {
		l := p.lines[p.pos]
		if blockIndent < 0 {
			blockIndent = l.indent
		}
		block = append(block, l)
		p.pos++
	}
	var parts []string
	for _, l := range block {
		extra := l.indent - blockIndent
		if extra < 0 {
			extra = 0
		}
		parts = append(parts, strings.Repeat(" ", extra)+l.text)
	}
	var body string
	if folded {
		body = strings.Join(parts, " ")
	} else {
		body = strings.Join(parts, "\n")
	}
	switch chomp {
	case '-':
		return body, nil
	case '+':
		return body + "\n", nil
	default:
		if body == "" {
			return "", nil
		}
		return body + "\n", nil
	}
}

func (p *parser) parseScalarOrFlow(s string, num int) (any, error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "[") || strings.HasPrefix(s, "{") {
		f := &flowParser{s: s, p: p, num: num}
		v, err := f.parseValue()
		if err != nil {
			return nil, err
		}
		f.skip()
		if f.i < len(f.s) {
			return nil, fmt.Errorf("línea %d: sobra %q tras el flujo", num, f.s[f.i:])
		}
		return v, nil
	}
	return parseScalar(s, num)
}

func parseScalar(s string, num int) (any, error) {
	switch s {
	case "", "~", "null", "Null", "NULL":
		return nil, nil
	case "true", "True", "TRUE":
		return true, nil
	case "false", "False", "FALSE":
		return false, nil
	case ".inf", ".Inf", ".INF", "+.inf":
		return math.Inf(1), nil
	case "-.inf", "-.Inf":
		return math.Inf(-1), nil
	case ".nan", ".NaN", ".NAN":
		return math.NaN(), nil
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'"), nil
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return strconv.Unquote(s)
	}
	clean := strings.ReplaceAll(s, "_", "")
	if strings.HasPrefix(clean, "0x") || strings.HasPrefix(clean, "0X") {
		if n, err := strconv.ParseInt(clean[2:], 16, 64); err == nil {
			return n, nil
		}
	}
	if strings.HasPrefix(clean, "0o") {
		if n, err := strconv.ParseInt(clean[2:], 8, 64); err == nil {
			return n, nil
		}
	}
	if n, err := strconv.ParseInt(clean, 10, 64); err == nil {
		return n, nil
	}
	if strings.ContainsAny(clean, ".eE") {
		if f, err := strconv.ParseFloat(clean, 64); err == nil {
			return f, nil
		}
	}
	return s, nil
}

type flowParser struct {
	s   string
	i   int
	p   *parser
	num int
}

func (f *flowParser) skip() {
	for f.i < len(f.s) && f.s[f.i] == ' ' {
		f.i++
	}
}

func (f *flowParser) parseValue() (any, error) {
	f.skip()
	if f.i >= len(f.s) {
		return nil, fmt.Errorf("línea %d: flujo incompleto", f.num)
	}
	switch f.s[f.i] {
	case '[':
		f.i++
		var out []any
		f.skip()
		if f.i < len(f.s) && f.s[f.i] == ']' {
			f.i++
			return []any{}, nil
		}
		for {
			v, err := f.parseValue()
			if err != nil {
				return nil, err
			}
			out = append(out, v)
			f.skip()
			if f.i < len(f.s) && f.s[f.i] == ',' {
				f.i++
				continue
			}
			if f.i < len(f.s) && f.s[f.i] == ']' {
				f.i++
				return out, nil
			}
			return nil, fmt.Errorf("línea %d: se esperaba , o ] en flujo", f.num)
		}
	case '{':
		f.i++
		out := map[string]any{}
		f.skip()
		if f.i < len(f.s) && f.s[f.i] == '}' {
			f.i++
			return out, nil
		}
		for {
			kv, err := f.parseValue()
			if err != nil {
				return nil, err
			}
			f.skip()
			if f.i >= len(f.s) || f.s[f.i] != ':' {
				return nil, fmt.Errorf("línea %d: se esperaba : en mapa de flujo", f.num)
			}
			f.i++
			v, err := f.parseValue()
			if err != nil {
				return nil, err
			}
			key := fmt.Sprint(kv)
			if _, dup := out[key]; dup {
				return nil, fmt.Errorf("línea %d: clave duplicada %q", f.num, key)
			}
			out[key] = v
			f.skip()
			if f.i < len(f.s) && f.s[f.i] == ',' {
				f.i++
				continue
			}
			if f.i < len(f.s) && f.s[f.i] == '}' {
				f.i++
				return out, nil
			}
			return nil, fmt.Errorf("línea %d: se esperaba , o } en flujo", f.num)
		}
	case '"', '\'':
		quote := f.s[f.i]
		start := f.i
		f.i++
		for f.i < len(f.s) {
			if f.s[f.i] == quote && (quote == '\'' || f.s[f.i-1] != '\\') {
				f.i++
				return parseScalar(f.s[start:f.i], f.num)
			}
			f.i++
		}
		return nil, fmt.Errorf("línea %d: comilla sin cerrar en flujo", f.num)
	default:
		start := f.i
		for f.i < len(f.s) && !strings.ContainsRune(",]}:", rune(f.s[f.i])) {
			f.i++
		}
		return parseScalar(strings.TrimSpace(f.s[start:f.i]), f.num)
	}
}

// Marshal emite YAML determinista (claves ordenadas) del subconjunto.
func Marshal(v any) ([]byte, error) {
	var b strings.Builder
	if err := emit(&b, v, 0); err != nil {
		return nil, err
	}
	return []byte(b.String()), nil
}

func emit(b *strings.Builder, v any, indent int) error {
	pad := strings.Repeat("  ", indent)
	switch t := v.(type) {
	case map[string]any:
		if len(t) == 0 {
			b.WriteString(pad + "{}\n")
			return nil
		}
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			switch t[k].(type) {
			case map[string]any, []any:
				if isEmptyColl(t[k]) {
					b.WriteString(pad + k + ": " + emptyColl(t[k]) + "\n")
				} else {
					b.WriteString(pad + k + ":\n")
					if err := emit(b, t[k], indent+1); err != nil {
						return err
					}
				}
			default:
				b.WriteString(pad + k + ": " + scalarString(t[k]) + "\n")
			}
		}
	case []any:
		if len(t) == 0 {
			b.WriteString(pad + "[]\n")
			return nil
		}
		for _, item := range t {
			switch item.(type) {
			case map[string]any, []any:
				if isEmptyColl(item) {
					b.WriteString(pad + "- " + emptyColl(item) + "\n")
				} else {
					var sub strings.Builder
					if err := emit(&sub, item, indent+1); err != nil {
						return err
					}
					s := sub.String()
					b.WriteString(pad + "- " + strings.TrimPrefix(s, strings.Repeat("  ", indent+1)))
				}
			default:
				b.WriteString(pad + "- " + scalarString(item) + "\n")
			}
		}
	default:
		b.WriteString(pad + scalarString(v) + "\n")
	}
	return nil
}

func isEmptyColl(v any) bool {
	switch t := v.(type) {
	case map[string]any:
		return len(t) == 0
	case []any:
		return len(t) == 0
	}
	return false
}

func emptyColl(v any) string {
	if _, ok := v.(map[string]any); ok {
		return "{}"
	}
	return "[]"
}

func scalarString(v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(t)
	case string:
		if t == "" || strings.ContainsAny(t, ":#[]{}&*!|>'\"%@`") || strings.TrimSpace(t) != t {
			return strconv.Quote(t)
		}
		if _, err := strconv.ParseFloat(t, 64); err == nil {
			return strconv.Quote(t)
		}
		switch t {
		case "true", "false", "null", "~":
			return strconv.Quote(t)
		}
		return t
	case float64:
		return strconv.FormatFloat(t, 'g', -1, 64)
	default:
		return fmt.Sprint(t)
	}
}
