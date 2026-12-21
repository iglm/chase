package textoweb

// Capacidad 12: frontmatter (python-frontmatter): YAML entre ---, TOML entre
// +++, JSON entre { }. YAML subconjunto seguro: escalares tipados, listas
// en línea/bloque, mapas anidados por sangría, cadenas entrecomilladas,
// comentarios. Sin anclas/etiquetas YAML (se rechazan implícitamente como texto).

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Frontmatter es el resultado de separar metadatos y cuerpo.
type Frontmatter struct {
	Has    bool
	Format string // "yaml" | "toml" | "json" | ""
	Meta   map[string]any
	Body   string
}

// ParseFrontmatter separa el frontmatter inicial, si existe.
func ParseFrontmatter(src string) (Frontmatter, error) {
	trimmed := strings.TrimPrefix(src, "\ufeff")
	lines := strings.Split(strings.ReplaceAll(trimmed, "\r\n", "\n"), "\n")
	if len(lines) == 0 {
		return Frontmatter{Body: src}, nil
	}
	first := strings.TrimSpace(lines[0])
	if first == "---" || first == "+++" {
		format, closer := "yaml", "---"
		if first == "+++" {
			format, closer = "toml", "+++"
		}
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == closer {
				raw := strings.Join(lines[1:i], "\n")
				body := strings.Join(lines[i+1:], "\n")
				body = strings.TrimPrefix(body, "\n")
				var meta map[string]any
				var err error
				if format == "yaml" {
					meta, err = parseYAMLMap(raw)
				} else {
					meta, err = parseTOMLMap(raw)
				}
				if err != nil {
					return Frontmatter{}, err
				}
				return Frontmatter{Has: true, Format: format, Meta: meta, Body: body}, nil
			}
		}
		return Frontmatter{Body: src}, nil // sin cierre: no es frontmatter
	}
	if strings.HasPrefix(first, "{") {
		dec := json.NewDecoder(strings.NewReader(trimmed))
		var meta map[string]any
		if err := dec.Decode(&meta); err == nil {
			body := strings.TrimSpace(trimmed[dec.InputOffset():])
			if body != "" || strings.Contains(trimmed, "\n") {
				return Frontmatter{Has: true, Format: "json", Meta: meta, Body: body}, nil
			}
		}
	}
	return Frontmatter{Body: src}, nil
}

// GetString / GetStrings / GetBool / GetFloat: accesos tipados cómodos.
func (f Frontmatter) GetString(key string) string {
	if v, ok := f.Meta[key].(string); ok {
		return v
	}
	return ""
}
func (f Frontmatter) GetStrings(key string) []string {
	var out []string
	if arr, ok := f.Meta[key].([]any); ok {
		for _, v := range arr {
			out = append(out, fmt.Sprint(v))
		}
	} else if s := f.GetString(key); s != "" {
		out = []string{s}
	}
	return out
}
func (f Frontmatter) GetBool(key string) bool {
	b, _ := f.Meta[key].(bool)
	return b
}
func (f Frontmatter) GetFloat(key string) float64 {
	switch v := f.Meta[key].(type) {
	case float64:
		return v
	case int64:
		return float64(v)
	case int:
		return float64(v)
	}
	return 0
}

// --- YAML subconjunto ---

type yamlLine struct {
	indent int
	text   string
}

func parseYAMLMap(raw string) (map[string]any, error) {
	var lines []yamlLine
	for _, l := range strings.Split(raw, "\n") {
		if strings.TrimSpace(l) == "" || strings.HasPrefix(strings.TrimSpace(l), "#") {
			continue
		}
		indent := len(l) - len(strings.TrimLeft(l, " "))
		lines = append(lines, yamlLine{indent, strings.TrimSpace(l)})
	}
	if len(lines) == 0 {
		return map[string]any{}, nil
	}
	val, next, err := parseYAMLBlock(lines, 0, lines[0].indent)
	if err != nil {
		return nil, err
	}
	_ = next
	m, ok := val.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("frontmatter YAML: se esperaba un mapa")
	}
	return m, nil
}

func parseYAMLBlock(lines []yamlLine, i, indent int) (any, int, error) {
	if i >= len(lines) {
		return nil, i, nil
	}
	if strings.HasPrefix(lines[i].text, "- ") || lines[i].text == "-" {
		var arr []any
		for i < len(lines) && lines[i].indent == indent && (strings.HasPrefix(lines[i].text, "- ") || lines[i].text == "-") {
			item := strings.TrimSpace(strings.TrimPrefix(lines[i].text, "-"))
			if item == "" {
				v, next, err := parseYAMLBlock(lines, i+1, lines[i+1].indent)
				if err != nil {
					return nil, i, err
				}
				arr = append(arr, v)
				i = next
			} else if k, rest, isMap := splitYAMLKey(item); isMap {
				// mapa dentro de lista: primera clave en la línea del guion
				m := map[string]any{}
				if rest == "" && i+1 < len(lines) && lines[i+1].indent > indent {
					v, next, err := parseYAMLBlock(lines, i+1, lines[i+1].indent)
					if err != nil {
						return nil, i, err
					}
					m[k] = v
					i = next
				} else {
					m[k] = parseYAMLScalar(rest)
					i++
					for i < len(lines) && lines[i].indent > indent {
						k2, rest2, ok := splitYAMLKey(lines[i].text)
						if !ok {
							break
						}
						m[k2] = parseYAMLScalar(rest2)
						i++
					}
				}
				arr = append(arr, m)
			} else {
				arr = append(arr, parseYAMLScalar(item))
				i++
			}
		}
		return arr, i, nil
	}
	m := map[string]any{}
	for i < len(lines) && lines[i].indent == indent {
		key, rest, ok := splitYAMLKey(lines[i].text)
		if !ok {
			return nil, i, fmt.Errorf("frontmatter YAML: línea sin clave: %q", lines[i].text)
		}
		if rest == "" {
			if i+1 < len(lines) && lines[i+1].indent > indent {
				v, next, err := parseYAMLBlock(lines, i+1, lines[i+1].indent)
				if err != nil {
					return nil, i, err
				}
				m[key] = v
				i = next
			} else if i+1 < len(lines) && lines[i+1].indent == indent && strings.HasPrefix(lines[i+1].text, "- ") {
				// lista al mismo nivel que la clave (estilo YAML común)
				v, next, err := parseYAMLBlock(lines, i+1, indent)
				if err != nil {
					return nil, i, err
				}
				m[key] = v
				i = next
			} else {
				m[key] = nil
				i++
			}
		} else {
			m[key] = parseYAMLScalar(rest)
			i++
		}
	}
	return m, i, nil
}

func splitYAMLKey(s string) (string, string, bool) {
	// clave: valor  (la clave puede ir entrecomillada)
	if strings.HasPrefix(s, `"`) || strings.HasPrefix(s, `'`) {
		q := s[0]
		if j := strings.IndexByte(s[1:], q); j >= 0 {
			rest := strings.TrimSpace(s[1+j+1:])
			if strings.HasPrefix(rest, ":") {
				return s[1 : 1+j], strings.TrimSpace(rest[1:]), true
			}
		}
		return "", "", false
	}
	idx := strings.Index(s, ":")
	if idx <= 0 {
		return "", "", false
	}
	rest := s[idx+1:]
	if rest != "" && !strings.HasPrefix(rest, " ") {
		return "", "", false // p. ej. una URL suelta no es clave
	}
	return strings.TrimSpace(s[:idx]), strings.TrimSpace(rest), true
}

func parseYAMLScalar(s string) any {
	s = stripYAMLComment(s)
	if s == "" || s == "~" || strings.EqualFold(s, "null") {
		return nil
	}
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		inner := strings.TrimSpace(s[1 : len(s)-1])
		if inner == "" {
			return []any{}
		}
		var arr []any
		for _, part := range splitTopLevel(inner, ',') {
			arr = append(arr, parseYAMLScalar(strings.TrimSpace(part)))
		}
		return arr
	}
	if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
		m := map[string]any{}
		for _, part := range splitTopLevel(s[1:len(s)-1], ',') {
			if k, v, ok := splitYAMLKey(strings.TrimSpace(part)); ok {
				m[k] = parseYAMLScalar(v)
			}
		}
		return m
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		if unq, err := strconv.Unquote(s); err == nil {
			return unq
		}
		return s[1 : len(s)-1]
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	switch strings.ToLower(s) {
	case "true", "yes", "on":
		return true
	case "false", "no", "off":
		return false
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil && strings.ContainsAny(s, ".eE") {
		return f
	}
	return s
}

func stripYAMLComment(s string) string {
	if strings.HasPrefix(s, `"`) || strings.HasPrefix(s, `'`) {
		return s
	}
	if i := strings.Index(s, " #"); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

func splitTopLevel(s string, sep byte) []string {
	var parts []string
	depth := 0
	var quote byte
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '[', '{':
			depth++
		case ']', '}':
			depth--
		default:
			if c == sep && depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, s[start:])
}

// --- TOML subconjunto (claves simples y [tabla], escalares y listas) ---

func parseTOMLMap(raw string) (map[string]any, error) {
	root := map[string]any{}
	cur := root
	for _, l := range strings.Split(raw, "\n") {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") && !strings.Contains(t, "=") {
			name := strings.TrimSpace(t[1 : len(t)-1])
			sub := map[string]any{}
			root[name] = sub
			cur = sub
			continue
		}
		k, v, ok := strings.Cut(t, "=")
		if !ok {
			return nil, fmt.Errorf("frontmatter TOML: línea inválida %q", t)
		}
		cur[strings.Trim(strings.TrimSpace(k), `"'`)] = parseYAMLScalar(strings.TrimSpace(v))
	}
	return root, nil
}
