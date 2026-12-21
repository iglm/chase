package citas

import (
	"fmt"
	"sort"
	"strings"
)

// Entry es una entrada BibTeX. Fields guarda los valores ya sin llaves
// externas ni comillas, con las macros @string expandidas; Order
// conserva el orden de los campos tal como aparecieron.
type Entry struct {
	Type   string
	Key    string
	Fields map[string]string
	Order  []string
}

// ParseBibTeX parsea el subconjunto habitual de BibTeX:
//   - entradas @tipo{clave, campo = valor, ...} (o con paréntesis)
//   - valores entre llaves con anidamiento, entre comillas, números
//     y macros, concatenados con #
//   - @string{nombre = valor} con expansión posterior
//   - @comment y @preamble se saltan; % comenta fuera de valores
//
// No expande crossref ni valida campos por tipo. Los nombres de tipo
// y campo se pasan a minúsculas; la clave conserva su caso.
func ParseBibTeX(input string) ([]Entry, error) {
	p := &bibParser{s: input, strings_: map[string]string{}}
	var entries []Entry
	for {
		p.saltarEspaciosYComentarios()
		if p.i >= len(p.s) {
			return entries, nil
		}
		if p.s[p.i] != '@' {
			// Texto suelto entre entradas: se salta hasta la próxima @.
			for p.i < len(p.s) && p.s[p.i] != '@' {
				p.i++
			}
			continue
		}
		e, esEntrada, err := p.parseAt()
		if err != nil {
			return entries, err
		}
		if esEntrada {
			entries = append(entries, e)
		}
	}
}

type bibParser struct {
	s        string
	i        int
	strings_ map[string]string
}

func (p *bibParser) saltarEspaciosYComentarios() {
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			p.i++
		} else if c == '%' {
			for p.i < len(p.s) && p.s[p.i] != '\n' {
				p.i++
			}
		} else {
			return
		}
	}
}

func esLetraNombre(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' ||
		c >= '0' && c <= '9' || c == '_' || c == '-' || c == ':'
}

func (p *bibParser) parseAt() (Entry, bool, error) {
	p.i++ // @
	inicio := p.i
	for p.i < len(p.s) && esLetraNombre(p.s[p.i]) {
		p.i++
	}
	tipo := strings.ToLower(p.s[inicio:p.i])
	p.saltarEspaciosYComentarios()
	if p.i >= len(p.s) || (p.s[p.i] != '{' && p.s[p.i] != '(') {
		return Entry{}, false, fmt.Errorf("BibTeX: se esperaba { tras @%s (posición %d)", tipo, p.i)
	}
	cierre := byte('}')
	if p.s[p.i] == '(' {
		cierre = ')'
	}
	p.i++
	switch tipo {
	case "comment", "preamble":
		if err := p.saltarBloque(cierre); err != nil {
			return Entry{}, false, err
		}
		return Entry{}, false, nil
	case "string":
		nombre, valor, err := p.parseAsignacion(cierre)
		if err != nil {
			return Entry{}, false, err
		}
		p.strings_[strings.ToLower(nombre)] = valor
		p.saltarEspaciosYComentarios()
		if p.i < len(p.s) && p.s[p.i] == cierre {
			p.i++
		}
		return Entry{}, false, nil
	}
	// Clave hasta la primera coma o el cierre.
	p.saltarEspaciosYComentarios()
	inicio = p.i
	for p.i < len(p.s) && p.s[p.i] != ',' && p.s[p.i] != cierre {
		p.i++
	}
	e := Entry{
		Type:   tipo,
		Key:    strings.TrimSpace(p.s[inicio:p.i]),
		Fields: map[string]string{},
	}
	if p.i < len(p.s) && p.s[p.i] == cierre {
		p.i++
		return e, true, nil
	}
	p.i++ // coma
	for {
		p.saltarEspaciosYComentarios()
		if p.i >= len(p.s) {
			return e, true, fmt.Errorf("BibTeX: entrada @%s{%s sin cerrar", tipo, e.Key)
		}
		if p.s[p.i] == cierre {
			p.i++
			return e, true, nil
		}
		nombre, valor, err := p.parseAsignacion(cierre)
		if err != nil {
			return e, true, err
		}
		nombre = strings.ToLower(nombre)
		if _, ya := e.Fields[nombre]; !ya {
			e.Order = append(e.Order, nombre)
		}
		e.Fields[nombre] = valor
		p.saltarEspaciosYComentarios()
		if p.i < len(p.s) && p.s[p.i] == ',' {
			p.i++
		}
	}
}

// parseAsignacion lee nombre = valor (con concatenaciones #).
func (p *bibParser) parseAsignacion(cierre byte) (string, string, error) {
	p.saltarEspaciosYComentarios()
	inicio := p.i
	for p.i < len(p.s) && esLetraNombre(p.s[p.i]) {
		p.i++
	}
	nombre := p.s[inicio:p.i]
	if nombre == "" {
		return "", "", fmt.Errorf("BibTeX: se esperaba nombre de campo (posición %d)", p.i)
	}
	p.saltarEspaciosYComentarios()
	if p.i >= len(p.s) || p.s[p.i] != '=' {
		return "", "", fmt.Errorf("BibTeX: se esperaba = tras %s (posición %d)", nombre, p.i)
	}
	p.i++
	var partes []string
	for {
		p.saltarEspaciosYComentarios()
		parte, err := p.parseValor(cierre)
		if err != nil {
			return "", "", err
		}
		partes = append(partes, parte)
		p.saltarEspaciosYComentarios()
		if p.i < len(p.s) && p.s[p.i] == '#' {
			p.i++
			continue
		}
		break
	}
	return nombre, strings.Join(partes, ""), nil
}

func (p *bibParser) parseValor(cierre byte) (string, error) {
	if p.i >= len(p.s) {
		return "", fmt.Errorf("BibTeX: valor ausente al final")
	}
	switch c := p.s[p.i]; {
	case c == '{':
		p.i++
		inicio := p.i
		profundidad := 1
		for p.i < len(p.s) {
			switch p.s[p.i] {
			case '\\':
				p.i += 2
				continue
			case '{':
				profundidad++
			case '}':
				profundidad--
				if profundidad == 0 {
					valor := p.s[inicio:p.i]
					p.i++
					return valor, nil
				}
			}
			p.i++
		}
		return "", fmt.Errorf("BibTeX: llaves sin cerrar")
	case c == '"':
		p.i++
		var b strings.Builder
		profundidad := 0
		for p.i < len(p.s) {
			c := p.s[p.i]
			if c == '\\' && p.i+1 < len(p.s) {
				b.WriteByte(c)
				b.WriteByte(p.s[p.i+1])
				p.i += 2
				continue
			}
			if c == '{' {
				profundidad++
			}
			if c == '}' && profundidad > 0 {
				profundidad--
			}
			if c == '"' && profundidad == 0 {
				p.i++
				return b.String(), nil
			}
			b.WriteByte(c)
			p.i++
		}
		return "", fmt.Errorf("BibTeX: comillas sin cerrar")
	default:
		// Número o macro.
		inicio := p.i
		for p.i < len(p.s) && esLetraNombre(p.s[p.i]) {
			p.i++
		}
		token := p.s[inicio:p.i]
		if token == "" {
			return "", fmt.Errorf("BibTeX: valor no reconocido (posición %d)", p.i)
		}
		if macro, ok := p.strings_[strings.ToLower(token)]; ok {
			return macro, nil
		}
		// Meses estándar de BibTeX.
		if mes, ok := mesesBibTeX[strings.ToLower(token)]; ok {
			return mes, nil
		}
		return token, nil
	}
}

func (p *bibParser) saltarBloque(cierre byte) error {
	apertura := byte('{')
	if cierre == ')' {
		apertura = '('
	}
	profundidad := 1
	for p.i < len(p.s) {
		switch p.s[p.i] {
		case '\\':
			p.i++
		case apertura:
			profundidad++
		case cierre:
			profundidad--
			if profundidad == 0 {
				p.i++
				return nil
			}
		}
		p.i++
	}
	return fmt.Errorf("BibTeX: bloque sin cerrar")
}

var mesesBibTeX = map[string]string{
	"jan": "January", "feb": "February", "mar": "March",
	"apr": "April", "may": "May", "jun": "June", "jul": "July",
	"aug": "August", "sep": "September", "oct": "October",
	"nov": "November", "dec": "December",
}

// FormatBibTeX serializa una entrada con valores entre llaves, en el
// orden de Order (campos no listados van después, ordenados).
func FormatBibTeX(e Entry) string {
	var b strings.Builder
	fmt.Fprintf(&b, "@%s{%s,\n", e.Type, e.Key)
	vistos := map[string]bool{}
	var campos []string
	for _, c := range e.Order {
		if _, ok := e.Fields[c]; ok && !vistos[c] {
			campos = append(campos, c)
			vistos[c] = true
		}
	}
	var resto []string
	for c := range e.Fields {
		if !vistos[c] {
			resto = append(resto, c)
		}
	}
	sort.Strings(resto)
	campos = append(campos, resto...)
	for _, c := range campos {
		fmt.Fprintf(&b, "  %s = {%s},\n", c, e.Fields[c])
	}
	b.WriteString("}\n")
	return b.String()
}

// FormatBibTeXAll serializa varias entradas separadas por línea en blanco.
func FormatBibTeXAll(entries []Entry) string {
	partes := make([]string, len(entries))
	for i, e := range entries {
		partes[i] = strings.TrimRight(FormatBibTeX(e), "\n")
	}
	return strings.Join(partes, "\n\n") + "\n"
}
