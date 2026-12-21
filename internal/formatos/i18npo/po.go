// Package i18npo parsea catálogos gettext .po (capacidad 118): cabecera con
// metadatos y Plural-Forms, msgctxt, plurales, entradas obsoletas y fuzzy,
// cadenas multilínea. Evalúa la expresión de plural como gettext.
package i18npo

import (
	"fmt"
	"strconv"
	"strings"
)

// Entry es una entrada del catálogo.
type Entry struct {
	Context  string
	ID       string
	IDPlural string
	Str      []string
	Fuzzy    bool
	Obsolete bool
	Comments []string
}

// Catalog es un .po parseado.
type Catalog struct {
	Header  map[string]string
	Entries []Entry
	index   map[string]*Entry
	plural  pluralExpr
	nplural int
}

func key(ctx, id string) string { return ctx + "\x04" + id }

// Parse parsea un archivo .po.
func Parse(data []byte) (*Catalog, error) {
	c := &Catalog{Header: map[string]string{}, index: map[string]*Entry{}, nplural: 2}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	var cur *Entry
	var field *string
	var fieldIdx int
	flush := func() {
		if cur != nil && (cur.ID != "" || len(cur.Str) > 0) {
			c.Entries = append(c.Entries, *cur)
		}
		cur = nil
		field = nil
	}
	ensure := func() {
		if cur == nil {
			cur = &Entry{}
		}
	}
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		obsolete := false
		if strings.HasPrefix(line, "#~") {
			obsolete = true
			line = strings.TrimSpace(line[2:])
			if line == "" {
				continue
			}
		}
		switch {
		case line == "":
			flush()
		case strings.HasPrefix(line, "#,"):
			ensure()
			if strings.Contains(line, "fuzzy") {
				cur.Fuzzy = true
			}
		case strings.HasPrefix(line, "#"):
			ensure()
			cur.Comments = append(cur.Comments, line)
		case strings.HasPrefix(line, "msgctxt "):
			ensure()
			cur.Obsolete = obsolete
			s, err := poString(strings.TrimSpace(line[8:]))
			if err != nil {
				return nil, fmt.Errorf("línea %d: %w", i+1, err)
			}
			cur.Context = s
			field = &cur.Context
		case strings.HasPrefix(line, "msgid_plural "):
			ensure()
			s, err := poString(strings.TrimSpace(line[13:]))
			if err != nil {
				return nil, fmt.Errorf("línea %d: %w", i+1, err)
			}
			cur.IDPlural = s
			field = &cur.IDPlural
		case strings.HasPrefix(line, "msgid "):
			// Nueva entrada si la actual ya tiene traducción.
			if cur != nil && len(cur.Str) > 0 {
				flush()
			}
			ensure()
			cur.Obsolete = obsolete
			s, err := poString(strings.TrimSpace(line[6:]))
			if err != nil {
				return nil, fmt.Errorf("línea %d: %w", i+1, err)
			}
			cur.ID = s
			field = &cur.ID
		case strings.HasPrefix(line, "msgstr["):
			ensure()
			close := strings.Index(line, "]")
			if close < 0 {
				return nil, fmt.Errorf("línea %d: msgstr[ sin cerrar", i+1)
			}
			idx, err := strconv.Atoi(line[7:close])
			if err != nil {
				return nil, fmt.Errorf("línea %d: índice msgstr inválido", i+1)
			}
			s, err := poString(strings.TrimSpace(line[close+1:]))
			if err != nil {
				return nil, fmt.Errorf("línea %d: %w", i+1, err)
			}
			for len(cur.Str) <= idx {
				cur.Str = append(cur.Str, "")
			}
			cur.Str[idx] = s
			fieldIdx = idx
			field = nil // continuación vía fieldIdx
		case strings.HasPrefix(line, "msgstr "):
			ensure()
			s, err := poString(strings.TrimSpace(line[7:]))
			if err != nil {
				return nil, fmt.Errorf("línea %d: %w", i+1, err)
			}
			cur.Str = []string{s}
			fieldIdx = 0
			field = nil
		case strings.HasPrefix(line, "\""):
			ensure()
			s, err := poString(line)
			if err != nil {
				return nil, fmt.Errorf("línea %d: %w", i+1, err)
			}
			if field != nil {
				*field += s
			} else if len(cur.Str) > fieldIdx {
				cur.Str[fieldIdx] += s
			}
		default:
			return nil, fmt.Errorf("línea %d: no reconocida %q", i+1, line)
		}
	}
	flush()
	// Cabecera e índice.
	for i := range c.Entries {
		e := &c.Entries[i]
		if e.ID == "" && len(e.Str) > 0 {
			for _, hl := range strings.Split(e.Str[0], "\n") {
				if k, v, ok := strings.Cut(hl, ":"); ok {
					c.Header[strings.TrimSpace(k)] = strings.TrimSpace(v)
				}
			}
			continue
		}
		if !e.Obsolete {
			c.index[key(e.Context, e.ID)] = e
		}
	}
	if pf, ok := c.Header["Plural-Forms"]; ok {
		for _, part := range strings.Split(pf, ";") {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(part, "nplurals=") {
				if n, err := strconv.Atoi(strings.TrimSpace(part[9:])); err == nil {
					c.nplural = n
				}
			}
			if strings.HasPrefix(part, "plural=") {
				expr, err := parsePlural(strings.TrimSpace(part[7:]))
				if err == nil {
					c.plural = expr
				}
			}
		}
	}
	return c, nil
}

func poString(s string) (string, error) {
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return "", fmt.Errorf("se esperaba cadena entre comillas: %q", s)
	}
	return strconv.Unquote(s)
}

// Gettext devuelve la traducción o el msgid si falta/está vacía/fuzzy.
func (c *Catalog) Gettext(id string) string { return c.Pgettext("", id) }

// Pgettext es Gettext con contexto.
func (c *Catalog) Pgettext(ctx, id string) string {
	if e, ok := c.index[key(ctx, id)]; ok && !e.Fuzzy && len(e.Str) > 0 && e.Str[0] != "" {
		return e.Str[0]
	}
	return id
}

// Ngettext elige la forma plural según Plural-Forms del catálogo.
func (c *Catalog) Ngettext(singular, plural string, n int) string {
	idx := 0
	if c.plural != nil {
		idx = c.plural.eval(n)
	} else if n != 1 {
		idx = 1
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= c.nplural {
		idx = c.nplural - 1
	}
	if e, ok := c.index[key("", singular)]; ok && !e.Fuzzy && idx < len(e.Str) && e.Str[idx] != "" {
		return e.Str[idx]
	}
	if n == 1 {
		return singular
	}
	return plural
}

// PluralIndex expone el índice plural para n (útil para pruebas).
func (c *Catalog) PluralIndex(n int) int {
	if c.plural == nil {
		if n == 1 {
			return 0
		}
		return 1
	}
	return c.plural.eval(n)
}

// Marshal re-emite el catálogo en formato .po.
func (c *Catalog) Marshal() []byte {
	var b strings.Builder
	for _, e := range c.Entries {
		for _, cm := range e.Comments {
			b.WriteString(cm + "\n")
		}
		if e.Fuzzy {
			b.WriteString("#, fuzzy\n")
		}
		prefix := ""
		if e.Obsolete {
			prefix = "#~ "
		}
		if e.Context != "" {
			b.WriteString(prefix + "msgctxt " + strconv.Quote(e.Context) + "\n")
		}
		b.WriteString(prefix + "msgid " + strconv.Quote(e.ID) + "\n")
		if e.IDPlural != "" {
			b.WriteString(prefix + "msgid_plural " + strconv.Quote(e.IDPlural) + "\n")
			for i, s := range e.Str {
				b.WriteString(fmt.Sprintf("%smsgstr[%d] %s\n", prefix, i, strconv.Quote(s)))
			}
		} else {
			s := ""
			if len(e.Str) > 0 {
				s = e.Str[0]
			}
			b.WriteString(prefix + "msgstr " + strconv.Quote(s) + "\n")
		}
		b.WriteString("\n")
	}
	return []byte(b.String())
}

// --- Expresión de plural estilo C: n, números, %, ==, !=, <, >, <=, >=,
// &&, ||, !, ternario ?: y paréntesis. ---

type pluralExpr interface{ eval(n int) int }

type pNum int
type pVar struct{}
type pUnary struct {
	op string
	x  pluralExpr
}
type pBinary struct {
	op   string
	l, r pluralExpr
}
type pTernary struct{ c, a, b pluralExpr }

func (e pNum) eval(int) int { return int(e) }
func (pVar) eval(n int) int { return n }
func (e pUnary) eval(n int) int {
	if e.op == "!" {
		if e.x.eval(n) == 0 {
			return 1
		}
		return 0
	}
	return -e.x.eval(n)
}
func (e pBinary) eval(n int) int {
	l, r := e.l.eval(n), e.r.eval(n)
	boolToInt := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	switch e.op {
	case "%":
		if r == 0 {
			return 0
		}
		return l % r
	case "+":
		return l + r
	case "-":
		return l - r
	case "*":
		return l * r
	case "/":
		if r == 0 {
			return 0
		}
		return l / r
	case "==":
		return boolToInt(l == r)
	case "!=":
		return boolToInt(l != r)
	case "<":
		return boolToInt(l < r)
	case ">":
		return boolToInt(l > r)
	case "<=":
		return boolToInt(l <= r)
	case ">=":
		return boolToInt(l >= r)
	case "&&":
		return boolToInt(l != 0 && r != 0)
	case "||":
		return boolToInt(l != 0 || r != 0)
	}
	return 0
}
func (e pTernary) eval(n int) int {
	if e.c.eval(n) != 0 {
		return e.a.eval(n)
	}
	return e.b.eval(n)
}

type pluralParser struct {
	s string
	i int
}

func parsePlural(s string) (pluralExpr, error) {
	p := &pluralParser{s: s}
	e, err := p.ternary()
	if err != nil {
		return nil, err
	}
	p.skip()
	if p.i < len(p.s) {
		return nil, fmt.Errorf("sobra %q en Plural-Forms", p.s[p.i:])
	}
	return e, nil
}

func (p *pluralParser) skip() {
	for p.i < len(p.s) && p.s[p.i] == ' ' {
		p.i++
	}
}

func (p *pluralParser) match(op string) bool {
	p.skip()
	if strings.HasPrefix(p.s[p.i:], op) {
		p.i += len(op)
		return true
	}
	return false
}

func (p *pluralParser) ternary() (pluralExpr, error) {
	cond, err := p.or()
	if err != nil {
		return nil, err
	}
	if p.match("?") {
		a, err := p.ternary()
		if err != nil {
			return nil, err
		}
		if !p.match(":") {
			return nil, fmt.Errorf("se esperaba : en ternario plural")
		}
		b, err := p.ternary()
		if err != nil {
			return nil, err
		}
		return pTernary{cond, a, b}, nil
	}
	return cond, nil
}

func (p *pluralParser) binary(next func() (pluralExpr, error), ops ...string) (pluralExpr, error) {
	left, err := next()
	if err != nil {
		return nil, err
	}
	for {
		matched := ""
		for _, op := range ops {
			save := p.i
			if p.match(op) {
				// Evita confundir < con <= ya ordenado por el llamador.
				matched = op
				_ = save
				break
			}
		}
		if matched == "" {
			return left, nil
		}
		right, err := next()
		if err != nil {
			return nil, err
		}
		left = pBinary{matched, left, right}
	}
}

func (p *pluralParser) or() (pluralExpr, error)  { return p.binary(p.and, "||") }
func (p *pluralParser) and() (pluralExpr, error) { return p.binary(p.equality, "&&") }
func (p *pluralParser) equality() (pluralExpr, error) {
	return p.binary(p.relational, "==", "!=")
}
func (p *pluralParser) relational() (pluralExpr, error) {
	return p.binary(p.additive, "<=", ">=", "<", ">")
}
func (p *pluralParser) additive() (pluralExpr, error) { return p.binary(p.term, "+", "-") }
func (p *pluralParser) term() (pluralExpr, error)     { return p.binary(p.unary, "*", "/", "%") }

func (p *pluralParser) unary() (pluralExpr, error) {
	if p.match("!") {
		x, err := p.unary()
		return pUnary{"!", x}, err
	}
	if p.match("-") {
		x, err := p.unary()
		return pUnary{"-", x}, err
	}
	return p.primary()
}

func (p *pluralParser) primary() (pluralExpr, error) {
	p.skip()
	if p.i >= len(p.s) {
		return nil, fmt.Errorf("expresión plural incompleta")
	}
	switch {
	case p.s[p.i] == '(':
		p.i++
		e, err := p.ternary()
		if err != nil {
			return nil, err
		}
		if !p.match(")") {
			return nil, fmt.Errorf("se esperaba ) en plural")
		}
		return e, nil
	case p.s[p.i] == 'n':
		p.i++
		return pVar{}, nil
	case p.s[p.i] >= '0' && p.s[p.i] <= '9':
		start := p.i
		for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
			p.i++
		}
		n, _ := strconv.Atoi(p.s[start:p.i])
		return pNum(n), nil
	}
	return nil, fmt.Errorf("token plural inesperado %q", string(p.s[p.i]))
}
