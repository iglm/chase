// Package tomlmini parsea y emite TOML 1.0 (capacidad 107) con solo la
// biblioteca estándar: tablas, tablas-arreglo, claves punteadas, cadenas
// básicas/literales (también multilínea), enteros hex/oct/bin, flotantes,
// booleanos, fechas/horas, arreglos y tablas en línea. Equivale a tomllib
// para el subconjunto de configuración de Chase.
package tomlmini

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

type parser struct {
	s string
	i int
	// tablas definidas explícitamente para detectar duplicados
	defined map[string]bool
}

// Parse devuelve el documento como map[string]any anidado. Las fechas se
// devuelven como time.Time y las horas como string "15:04:05".
func Parse(data []byte) (map[string]any, error) {
	p := &parser{s: strings.ReplaceAll(string(data), "\r\n", "\n"), defined: map[string]bool{}}
	root := map[string]any{}
	current := root
	currentPath := ""
	for {
		p.skipSpaceAndComments(true)
		if p.i >= len(p.s) {
			break
		}
		if p.s[p.i] == '[' {
			isArray := strings.HasPrefix(p.s[p.i:], "[[")
			p.i++
			if isArray {
				p.i++
			}
			p.skipInline()
			keys, err := p.parseKeyPath()
			if err != nil {
				return nil, err
			}
			p.skipInline()
			if isArray {
				if !strings.HasPrefix(p.s[p.i:], "]]") {
					return nil, p.errf("se esperaba ]]")
				}
				p.i += 2
			} else {
				if p.i >= len(p.s) || p.s[p.i] != ']' {
					return nil, p.errf("se esperaba ]")
				}
				p.i++
			}
			path := strings.Join(keys, ".")
			if isArray {
				parent := ensureTable(root, keys[:len(keys)-1])
				last := keys[len(keys)-1]
				var arr []any
				if existing, ok := parent[last]; ok {
					a, ok := existing.([]any)
					if !ok {
						return nil, p.errf("%s ya existe y no es arreglo de tablas", path)
					}
					arr = a
				}
				elem := map[string]any{}
				parent[last] = append(arr, elem)
				current = elem
				currentPath = path
			} else {
				if p.defined[path] {
					return nil, p.errf("tabla duplicada [%s]", path)
				}
				p.defined[path] = true
				current = ensureTable(root, keys)
				currentPath = path
			}
			if err := p.endOfLine(); err != nil {
				return nil, err
			}
			continue
		}
		keys, err := p.parseKeyPath()
		if err != nil {
			return nil, err
		}
		p.skipInline()
		if p.i >= len(p.s) || p.s[p.i] != '=' {
			return nil, p.errf("se esperaba = tras la clave")
		}
		p.i++
		p.skipInline()
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		target := ensureTable(current, keys[:len(keys)-1])
		last := keys[len(keys)-1]
		if _, dup := target[last]; dup {
			return nil, p.errf("clave duplicada %q", strings.Join(append([]string{currentPath}, keys...), "."))
		}
		target[last] = val
		if err := p.endOfLine(); err != nil {
			return nil, err
		}
	}
	return root, nil
}

func ensureTable(root map[string]any, keys []string) map[string]any {
	cur := root
	for _, k := range keys {
		next, ok := cur[k]
		if !ok {
			m := map[string]any{}
			cur[k] = m
			cur = m
			continue
		}
		switch t := next.(type) {
		case map[string]any:
			cur = t
		case []any:
			if len(t) > 0 {
				if m, ok := t[len(t)-1].(map[string]any); ok {
					cur = m
					continue
				}
			}
			m := map[string]any{}
			cur[k] = m
			cur = m
		default:
			m := map[string]any{}
			cur[k] = m
			cur = m
		}
	}
	return cur
}

func (p *parser) errf(format string, args ...any) error {
	line := 1 + strings.Count(p.s[:min(p.i, len(p.s))], "\n")
	return fmt.Errorf("línea %d: %s", line, fmt.Sprintf(format, args...))
}

func (p *parser) skipInline() {
	for p.i < len(p.s) && (p.s[p.i] == ' ' || p.s[p.i] == '\t') {
		p.i++
	}
}

func (p *parser) skipSpaceAndComments(newlines bool) {
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == ' ' || c == '\t' || (newlines && c == '\n') {
			p.i++
			continue
		}
		if c == '#' {
			for p.i < len(p.s) && p.s[p.i] != '\n' {
				p.i++
			}
			continue
		}
		break
	}
}

func (p *parser) endOfLine() error {
	p.skipInline()
	if p.i < len(p.s) && p.s[p.i] == '#' {
		for p.i < len(p.s) && p.s[p.i] != '\n' {
			p.i++
		}
	}
	if p.i < len(p.s) && p.s[p.i] != '\n' {
		return p.errf("sobra %q al final de la línea", string(p.s[p.i]))
	}
	return nil
}

func (p *parser) parseKeyPath() ([]string, error) {
	var keys []string
	for {
		p.skipInline()
		k, err := p.parseKey()
		if err != nil {
			return nil, err
		}
		keys = append(keys, k)
		p.skipInline()
		if p.i < len(p.s) && p.s[p.i] == '.' {
			p.i++
			continue
		}
		return keys, nil
	}
}

func (p *parser) parseKey() (string, error) {
	if p.i >= len(p.s) {
		return "", p.errf("clave inesperada al final")
	}
	switch p.s[p.i] {
	case '"':
		v, err := p.parseBasicString()
		return v.(string), err
	case '\'':
		v, err := p.parseLiteralString()
		return v.(string), err
	}
	start := p.i
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-' {
			p.i++
		} else {
			break
		}
	}
	if start == p.i {
		return "", p.errf("clave inválida")
	}
	return p.s[start:p.i], nil
}

func (p *parser) parseValue() (any, error) {
	if p.i >= len(p.s) {
		return nil, p.errf("valor ausente")
	}
	switch {
	case strings.HasPrefix(p.s[p.i:], `"""`):
		return p.parseMultilineBasic()
	case strings.HasPrefix(p.s[p.i:], `'''`):
		return p.parseMultilineLiteral()
	case p.s[p.i] == '"':
		return p.parseBasicString()
	case p.s[p.i] == '\'':
		return p.parseLiteralString()
	case p.s[p.i] == '[':
		return p.parseArray()
	case p.s[p.i] == '{':
		return p.parseInlineTable()
	default:
		return p.parseBare()
	}
}

func (p *parser) parseBasicString() (any, error) {
	start := p.i
	p.i++
	for p.i < len(p.s) {
		if p.s[p.i] == '\\' {
			p.i += 2
			continue
		}
		if p.s[p.i] == '"' {
			p.i++
			return strconv.Unquote(p.s[start:p.i])
		}
		if p.s[p.i] == '\n' {
			return nil, p.errf("salto de línea en cadena básica")
		}
		p.i++
	}
	return nil, p.errf("cadena sin cerrar")
}

func (p *parser) parseLiteralString() (any, error) {
	p.i++
	start := p.i
	for p.i < len(p.s) && p.s[p.i] != '\'' && p.s[p.i] != '\n' {
		p.i++
	}
	if p.i >= len(p.s) || p.s[p.i] != '\'' {
		return nil, p.errf("cadena literal sin cerrar")
	}
	v := p.s[start:p.i]
	p.i++
	return v, nil
}

func (p *parser) parseMultilineBasic() (any, error) {
	p.i += 3
	if p.i < len(p.s) && p.s[p.i] == '\n' {
		p.i++
	}
	var b strings.Builder
	for p.i < len(p.s) {
		if strings.HasPrefix(p.s[p.i:], `"""`) {
			p.i += 3
			return b.String(), nil
		}
		if p.s[p.i] == '\\' && p.i+1 < len(p.s) {
			// Continuación de línea: \ + espacios + salto se descarta.
			j := p.i + 1
			for j < len(p.s) && (p.s[j] == ' ' || p.s[j] == '\t') {
				j++
			}
			if j < len(p.s) && p.s[j] == '\n' {
				p.i = j + 1
				for p.i < len(p.s) && (p.s[p.i] == ' ' || p.s[p.i] == '\t' || p.s[p.i] == '\n') {
					p.i++
				}
				continue
			}
			esc := p.s[p.i : p.i+2]
			unq, err := strconv.Unquote(`"` + esc + `"`)
			if err != nil {
				// \uXXXX y \UXXXXXXXX
				if p.s[p.i+1] == 'u' || p.s[p.i+1] == 'U' {
					n := 4
					if p.s[p.i+1] == 'U' {
						n = 8
					}
					if p.i+2+n <= len(p.s) {
						unq, err = strconv.Unquote(`"` + p.s[p.i:p.i+2+n] + `"`)
						if err == nil {
							b.WriteString(unq)
							p.i += 2 + n
							continue
						}
					}
				}
				return nil, p.errf("escape inválido %q", esc)
			}
			b.WriteString(unq)
			p.i += 2
			continue
		}
		b.WriteByte(p.s[p.i])
		p.i++
	}
	return nil, p.errf("cadena multilínea sin cerrar")
}

func (p *parser) parseMultilineLiteral() (any, error) {
	p.i += 3
	if p.i < len(p.s) && p.s[p.i] == '\n' {
		p.i++
	}
	end := strings.Index(p.s[p.i:], `'''`)
	if end < 0 {
		return nil, p.errf("cadena literal multilínea sin cerrar")
	}
	v := p.s[p.i : p.i+end]
	p.i += end + 3
	return v, nil
}

func (p *parser) parseArray() (any, error) {
	p.i++
	out := []any{}
	for {
		p.skipSpaceAndComments(true)
		if p.i < len(p.s) && p.s[p.i] == ']' {
			p.i++
			return out, nil
		}
		v, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		p.skipSpaceAndComments(true)
		if p.i < len(p.s) && p.s[p.i] == ',' {
			p.i++
			continue
		}
		if p.i < len(p.s) && p.s[p.i] == ']' {
			p.i++
			return out, nil
		}
		return nil, p.errf("se esperaba , o ] en arreglo")
	}
}

func (p *parser) parseInlineTable() (any, error) {
	p.i++
	out := map[string]any{}
	p.skipInline()
	if p.i < len(p.s) && p.s[p.i] == '}' {
		p.i++
		return out, nil
	}
	for {
		keys, err := p.parseKeyPath()
		if err != nil {
			return nil, err
		}
		p.skipInline()
		if p.i >= len(p.s) || p.s[p.i] != '=' {
			return nil, p.errf("se esperaba = en tabla en línea")
		}
		p.i++
		p.skipInline()
		v, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		target := ensureTable(out, keys[:len(keys)-1])
		if _, dup := target[keys[len(keys)-1]]; dup {
			return nil, p.errf("clave duplicada en tabla en línea")
		}
		target[keys[len(keys)-1]] = v
		p.skipInline()
		if p.i < len(p.s) && p.s[p.i] == ',' {
			p.i++
			p.skipInline()
			continue
		}
		if p.i < len(p.s) && p.s[p.i] == '}' {
			p.i++
			return out, nil
		}
		return nil, p.errf("se esperaba , o } en tabla en línea")
	}
}

func (p *parser) parseBare() (any, error) {
	start := p.i
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == '\n' || c == '#' || c == ',' || c == ']' || c == '}' {
			break
		}
		p.i++
	}
	tok := strings.TrimSpace(p.s[start:p.i])
	// Fecha-hora con espacio en vez de T: "1979-05-27 07:32:00" ya viene junta
	// porque el token incluye espacios internos; se recorta lo que sobre.
	if tok == "true" {
		return true, nil
	}
	if tok == "false" {
		return false, nil
	}
	clean := strings.ReplaceAll(tok, "_", "")
	switch clean {
	case "inf", "+inf":
		return math.Inf(1), nil
	case "-inf":
		return math.Inf(-1), nil
	case "nan", "+nan", "-nan":
		return math.NaN(), nil
	}
	if strings.HasPrefix(clean, "0x") {
		if n, err := strconv.ParseInt(clean[2:], 16, 64); err == nil {
			return n, nil
		}
	}
	if strings.HasPrefix(clean, "0o") {
		if n, err := strconv.ParseInt(clean[2:], 8, 64); err == nil {
			return n, nil
		}
	}
	if strings.HasPrefix(clean, "0b") {
		if n, err := strconv.ParseInt(clean[2:], 2, 64); err == nil {
			return n, nil
		}
	}
	if n, err := strconv.ParseInt(clean, 10, 64); err == nil {
		return n, nil
	}
	if f, err := strconv.ParseFloat(clean, 64); err == nil && strings.ContainsAny(clean, ".eE") {
		return f, nil
	}
	// Fechas y horas.
	iso := strings.Replace(tok, " ", "T", 1)
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, iso); err == nil {
			return t, nil
		}
	}
	if _, err := time.Parse("15:04:05", tok); err == nil {
		return tok, nil
	}
	return nil, p.errf("valor no reconocido %q", tok)
}

// Marshal emite TOML determinista (claves ordenadas, tablas tras escalares).
func Marshal(doc map[string]any) ([]byte, error) {
	var b strings.Builder
	if err := emitTable(&b, doc, nil); err != nil {
		return nil, err
	}
	return []byte(b.String()), nil
}

func isTable(v any) bool {
	_, ok := v.(map[string]any)
	return ok
}

func isArrayOfTables(v any) bool {
	arr, ok := v.([]any)
	if !ok || len(arr) == 0 {
		return false
	}
	for _, e := range arr {
		if !isTable(e) {
			return false
		}
	}
	return true
}

func emitTable(b *strings.Builder, table map[string]any, path []string) error {
	keys := make([]string, 0, len(table))
	for k := range table {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := table[k]
		if isTable(v) || isArrayOfTables(v) {
			continue
		}
		s, err := valueString(v)
		if err != nil {
			return err
		}
		b.WriteString(keyString(k) + " = " + s + "\n")
	}
	for _, k := range keys {
		v := table[k]
		if isTable(v) {
			b.WriteString("\n[" + strings.Join(append(path, keyString(k)), ".") + "]\n")
			if err := emitTable(b, v.(map[string]any), append(path, keyString(k))); err != nil {
				return err
			}
		} else if isArrayOfTables(v) {
			for _, e := range v.([]any) {
				b.WriteString("\n[[" + strings.Join(append(path, keyString(k)), ".") + "]]\n")
				if err := emitTable(b, e.(map[string]any), append(path, keyString(k))); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func keyString(k string) string {
	for _, r := range k {
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return strconv.Quote(k)
		}
	}
	if k == "" {
		return `""`
	}
	return k
}

func valueString(v any) (string, error) {
	switch t := v.(type) {
	case string:
		return strconv.Quote(t), nil
	case bool:
		return strconv.FormatBool(t), nil
	case int:
		return strconv.Itoa(t), nil
	case int64:
		return strconv.FormatInt(t, 10), nil
	case float64:
		s := strconv.FormatFloat(t, 'g', -1, 64)
		if !strings.ContainsAny(s, ".eE") && s != "inf" && s != "-inf" && s != "NaN" {
			s += ".0"
		}
		return strings.Replace(s, "NaN", "nan", 1), nil
	case time.Time:
		return t.Format(time.RFC3339), nil
	case []any:
		parts := make([]string, len(t))
		for i, e := range t {
			s, err := valueString(e)
			if err != nil {
				return "", err
			}
			parts[i] = s
		}
		return "[" + strings.Join(parts, ", ") + "]", nil
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			s, err := valueString(t[k])
			if err != nil {
				return "", err
			}
			parts = append(parts, keyString(k)+" = "+s)
		}
		return "{" + strings.Join(parts, ", ") + "}", nil
	default:
		return "", fmt.Errorf("tipo no soportado en TOML: %T", v)
	}
}
