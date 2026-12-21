package pdf

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

// ContarPaginas devuelve el número de páginas del PDF.
func ContarPaginas(datos []byte) (int, error) {
	d, err := analizar(datos)
	if err != nil {
		return 0, err
	}
	return len(d.paginas), nil
}

// ExtraerTexto devuelve el texto de cada página, en orden del árbol
// de páginas. Los saltos de línea siguen los operadores de posición
// (Td/TD/T*/Tm) y los espacios de TJ con desplazamiento grande.
func ExtraerTexto(datos []byte) ([]string, error) {
	d, err := analizar(datos)
	if err != nil {
		return nil, err
	}
	paginas := make([]string, len(d.paginas))
	for i, p := range d.paginas {
		paginas[i] = d.textoPagina(p)
	}
	return paginas, nil
}

// ExtraerTextoCompleto une las páginas con una línea en blanco.
func ExtraerTextoCompleto(datos []byte) (string, error) {
	paginas, err := ExtraerTexto(datos)
	if err != nil {
		return "", err
	}
	return strings.Join(paginas, "\n\n"), nil
}

type fuente struct {
	toUnicode map[uint16]string
	esCID     bool
}

func (d *documento) fuentesDe(p *pagina) map[string]*fuente {
	fuentes := map[string]*fuente{}
	recursos := p.recursos
	if ref, ok := esRef(recursos); ok {
		if o, existe := d.objetos[ref]; existe {
			recursos = o.dict
		}
	}
	dictFuentes, ok := valorEnDict(recursos, "Font")
	if !ok {
		return fuentes
	}
	if ref, ok := esRef(dictFuentes); ok {
		if o, existe := d.objetos[ref]; existe {
			dictFuentes = o.dict
		}
	}
	re := regexp.MustCompile(`/([A-Za-z0-9_+\-.]+)\s+(\d+)\s+\d+\s+R\b`)
	for _, m := range re.FindAllStringSubmatch(dictFuentes, -1) {
		f := &fuente{}
		if num, err := strconv.Atoi(m[2]); err == nil {
			if o, existe := d.objetos[num]; existe {
				f.esCID = strings.Contains(o.dict, "/Type0") || strings.Contains(o.dict, "/CIDFont")
				if refTU, ok := refEnDict(o.dict, "ToUnicode"); ok {
					if tu, existe := d.objetos[refTU]; existe {
						if dec, err := decodificarFlujo(tu); err == nil {
							f.toUnicode = parsearToUnicode(string(dec))
						}
					}
				}
			}
		}
		fuentes[m[1]] = f
	}
	return fuentes
}

func esRef(s string) (int, bool) {
	m := reRef.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil || !strings.HasPrefix(strings.TrimSpace(s), m[1]) {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
}

func parsearToUnicode(cmap string) map[uint16]string {
	tabla := map[uint16]string{}
	decodifica := func(hex string) string {
		b, err := decASCIIHex([]byte(hex))
		if err != nil {
			return ""
		}
		if len(b)%2 == 0 && len(b) >= 2 {
			u := make([]uint16, len(b)/2)
			for i := range u {
				u[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
			}
			return string(utf16.Decode(u))
		}
		return string(b)
	}
	// bfchar: <XXXX> <YYYY>
	reChar := regexp.MustCompile(`<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>`)
	// bfrange: <XXXX> <YYYY> <ZZZZ>  o  <XXXX> <YYYY> [<..> <..>]
	reRange := regexp.MustCompile(`<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>\s*(?:<([0-9A-Fa-f]+)>|\[([^\]]*)\])`)
	for _, seccion := range strings.Split(cmap, "beginbfrange") {
		if idx := strings.Index(seccion, "endbfrange"); idx >= 0 {
			for _, m := range reRange.FindAllStringSubmatch(seccion[:idx], -1) {
				desde, _ := strconv.ParseUint(m[1], 16, 32)
				hasta, _ := strconv.ParseUint(m[2], 16, 32)
				if m[3] != "" {
					base := decodifica(m[3])
					runas := []rune(base)
					for c := desde; c <= hasta && c-desde < 65536; c++ {
						if len(runas) > 0 {
							r := make([]rune, len(runas))
							copy(r, runas)
							r[len(r)-1] += rune(c - desde)
							tabla[uint16(c)] = string(r)
						}
					}
				} else {
					partes := regexp.MustCompile(`<([0-9A-Fa-f]+)>`).FindAllStringSubmatch(m[4], -1)
					for i, parte := range partes {
						tabla[uint16(desde)+uint16(i)] = decodifica(parte[1])
					}
				}
			}
		}
	}
	for _, seccion := range strings.Split(cmap, "beginbfchar") {
		if idx := strings.Index(seccion, "endbfchar"); idx >= 0 {
			for _, m := range reChar.FindAllStringSubmatch(seccion[:idx], -1) {
				codigo, _ := strconv.ParseUint(m[1], 16, 32)
				tabla[uint16(codigo)] = decodifica(m[2])
			}
		}
	}
	return tabla
}

func (d *documento) contenidoDe(p *pagina) []byte {
	var refs []int
	if ref, ok := refEnDict(p.obj.dict, "Contents"); ok {
		refs = []int{ref}
	} else {
		refs = refsEnArreglo(p.obj.dict, "Contents")
	}
	var buf bytes.Buffer
	for _, ref := range refs {
		if o, ok := d.objetos[ref]; ok {
			if dec, err := decodificarFlujo(o); err == nil {
				buf.Write(dec)
				buf.WriteByte('\n')
			}
		}
	}
	return buf.Bytes()
}

// --- tokenizador de flujo de contenido ---

type token struct {
	tipo  string // "cadena", "numero", "nombre", "arreglo", "op"
	texto string
	bytes []byte
	num   float64
	elems []token
}

func tokenizar(contenido []byte) []token {
	var tokens []token
	i := 0
	for i < len(contenido) {
		c := contenido[i]
		switch {
		case c == '%':
			for i < len(contenido) && contenido[i] != '\n' {
				i++
			}
		case c == '(':
			b, n := leerCadenaLiteral(contenido[i:])
			tokens = append(tokens, token{tipo: "cadena", bytes: b})
			i += n
		case c == '<' && i+1 < len(contenido) && contenido[i+1] != '<':
			fin := bytes.IndexByte(contenido[i:], '>')
			if fin < 0 {
				i = len(contenido)
				break
			}
			b, _ := decASCIIHex(contenido[i+1 : i+fin])
			tokens = append(tokens, token{tipo: "cadena", bytes: b})
			i += fin + 1
		case c == '[':
			prof, j := 0, i
			for j < len(contenido) {
				if contenido[j] == '(' {
					_, n := leerCadenaLiteral(contenido[j:])
					j += n
					continue
				}
				if contenido[j] == '[' {
					prof++
				}
				if contenido[j] == ']' {
					prof--
					if prof == 0 {
						break
					}
				}
				j++
			}
			interior := contenido[i+1 : min(j, len(contenido))]
			tokens = append(tokens, token{tipo: "arreglo", elems: tokenizar(interior)})
			i = j + 1
		case c == '/':
			j := i + 1
			for j < len(contenido) && !esDelimitador(contenido[j]) {
				j++
			}
			tokens = append(tokens, token{tipo: "nombre", texto: string(contenido[i+1 : j])})
			i = j
		case c <= ' ' || c == '>' || c == ']' || c == '<' || c == '{' || c == '}':
			// Incluye << y >> de diccionarios en línea (BDC).
			i++
		default:
			j := i
			for j < len(contenido) && !esDelimitador(contenido[j]) {
				j++
			}
			if j == i {
				i++
				continue
			}
			palabra := string(contenido[i:j])
			if n, err := strconv.ParseFloat(palabra, 64); err == nil {
				tokens = append(tokens, token{tipo: "numero", num: n, texto: palabra})
			} else {
				tokens = append(tokens, token{tipo: "op", texto: palabra})
			}
			i = j
		}
	}
	return tokens
}

func esDelimitador(c byte) bool {
	return c <= ' ' || strings.ContainsRune("()<>[]{}/%", rune(c))
}

func leerCadenaLiteral(s []byte) ([]byte, int) {
	var salida []byte
	prof := 1
	i := 1
	for i < len(s) && prof > 0 {
		c := s[i]
		switch c {
		case '\\':
			i++
			if i >= len(s) {
				break
			}
			switch e := s[i]; {
			case e == 'n':
				salida = append(salida, '\n')
			case e == 'r':
				salida = append(salida, '\r')
			case e == 't':
				salida = append(salida, '\t')
			case e == 'b':
				salida = append(salida, '\b')
			case e == 'f':
				salida = append(salida, '\f')
			case e == '(' || e == ')' || e == '\\':
				salida = append(salida, e)
			case e >= '0' && e <= '7':
				v := int(e - '0')
				for k := 0; k < 2 && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '7'; k++ {
					i++
					v = v*8 + int(s[i]-'0')
				}
				salida = append(salida, byte(v))
			case e == '\n':
			case e == '\r':
				if i+1 < len(s) && s[i+1] == '\n' {
					i++
				}
			default:
				salida = append(salida, e)
			}
			i++
		case '(':
			prof++
			salida = append(salida, c)
			i++
		case ')':
			prof--
			if prof > 0 {
				salida = append(salida, c)
			}
			i++
		default:
			salida = append(salida, c)
			i++
		}
	}
	return salida, i
}

func (d *documento) textoPagina(p *pagina) string {
	fuentes := d.fuentesDe(p)
	var actual *fuente
	var pila []token
	var sb strings.Builder
	salto := func() {
		if sb.Len() > 0 && !strings.HasSuffix(sb.String(), "\n") {
			sb.WriteByte('\n')
		}
	}
	espacio := func() {
		s := sb.String()
		if len(s) > 0 && !strings.HasSuffix(s, " ") && !strings.HasSuffix(s, "\n") {
			sb.WriteByte(' ')
		}
	}
	decodifica := func(b []byte) string { return decodificarCadena(b, actual) }
	// Posición vertical: BT reinicia la matriz, Td acumula. Los runs
	// de una misma línea (LibreOffice los parte por formato) comparten
	// y absoluta y deben unirse con espacio, no con salto.
	yPos, yLinea := 0.0, 0.0
	hayLinea := false
	moverY := func(nuevaY float64) {
		if sb.Len() == 0 {
			return
		}
		if hayLinea && nuevaY-yLinea < 2.5 && yLinea-nuevaY < 2.5 {
			espacio()
		} else {
			salto()
		}
	}
	for _, t := range tokenizar(d.contenidoDe(p)) {
		if t.tipo != "op" {
			pila = append(pila, t)
			continue
		}
		switch t.texto {
		case "BT":
			yPos = 0
		case "Tf":
			if len(pila) >= 2 && pila[len(pila)-2].tipo == "nombre" {
				actual = fuentes[pila[len(pila)-2].texto]
			}
		case "Tj", "'", "\"":
			if t.texto != "Tj" {
				salto()
			}
			for _, op := range pila {
				if op.tipo == "cadena" {
					sb.WriteString(decodifica(op.bytes))
				}
			}
			yLinea, hayLinea = yPos, true
		case "TJ":
			for _, op := range pila {
				if op.tipo != "arreglo" {
					continue
				}
				for _, e := range op.elems {
					if e.tipo == "cadena" {
						sb.WriteString(decodifica(e.bytes))
					} else if e.tipo == "numero" && e.num < -120 {
						espacio()
					}
				}
			}
			yLinea, hayLinea = yPos, true
		case "Td", "TD":
			if len(pila) >= 2 {
				tx, ty := pila[len(pila)-2].num, pila[len(pila)-1].num
				yPos += ty
				if ty != 0 {
					moverY(yPos)
				} else if tx > 1 {
					espacio()
				}
			}
		case "Tm":
			if len(pila) >= 6 {
				yPos = pila[len(pila)-1].num
				moverY(yPos)
			}
		case "T*":
			salto()
		}
		pila = pila[:0]
	}
	return strings.TrimSpace(sb.String())
}

var winAnsiAltos = map[byte]rune{
	0x80: '€', 0x82: '‚', 0x83: 'ƒ', 0x84: '„', 0x85: '…',
	0x86: '†', 0x87: '‡', 0x88: 'ˆ', 0x89: '‰', 0x8A: 'Š',
	0x8B: '‹', 0x8C: 'Œ', 0x8E: 'Ž', 0x91: '‘', 0x92: '’',
	0x93: '“', 0x94: '”', 0x95: '•', 0x96: '–', 0x97: '—',
	0x98: '˜', 0x99: '™', 0x9A: 'š', 0x9B: '›', 0x9C: 'œ',
	0x9E: 'ž', 0x9F: 'Ÿ',
}

func decodificarCadena(b []byte, f *fuente) string {
	if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
		u := make([]uint16, 0, len(b)/2)
		for i := 2; i+1 < len(b); i += 2 {
			u = append(u, uint16(b[i])<<8|uint16(b[i+1]))
		}
		return string(utf16.Decode(u))
	}
	if f != nil && len(f.toUnicode) > 0 {
		var sb strings.Builder
		ancho := 1
		if f.esCID {
			ancho = 2
		}
		for i := 0; i+ancho <= len(b); i += ancho {
			var codigo uint16
			if ancho == 2 {
				codigo = uint16(b[i])<<8 | uint16(b[i+1])
			} else {
				codigo = uint16(b[i])
			}
			if s, ok := f.toUnicode[codigo]; ok {
				sb.WriteString(s)
			} else if ancho == 1 {
				sb.WriteString(decodificarWinAnsi(b[i : i+1]))
			}
		}
		return sb.String()
	}
	return decodificarWinAnsi(b)
}

func decodificarWinAnsi(b []byte) string {
	var sb strings.Builder
	for _, c := range b {
		if r, ok := winAnsiAltos[c]; ok {
			sb.WriteRune(r)
		} else {
			sb.WriteRune(rune(c)) // Latin-1 coincide en el resto
		}
	}
	return sb.String()
}
