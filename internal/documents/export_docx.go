package documents

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/documentos/office"
)

// maxDOCXMarkdownBytes acota la entrada directa de ExportDOCX. Los
// documentos del cajón ya están acotados a maxDocBytes (2 MiB); el
// margen extra cubre llamadores que renderizan una plantilla sin
// guardarla antes, sin convertir la exportación en una vía para
// construir paquetes ZIP sin límite en memoria.
const maxDOCXMarkdownBytes = 8 << 20

// maxDOCXElements acota el número de párrafos/tablas generados: un
// Markdown de líneas diminutas no debe producir un document.xml
// desproporcionado respecto a su entrada.
const maxDOCXElements = 200_000

// ExportDOCX convierte Markdown sencillo (el que producen las
// plantillas carta/informe/acta y el cajón de documentos) a bytes
// .docx reales usando el escritor Word ya existente de
// internal/documentos/office: títulos 1-3, párrafos con negrita y
// cursiva, viñetas, listas numeradas (número conservado como texto,
// porque el subconjunto Word de la casa no numera párrafos sueltos),
// citas, reglas horizontales y tablas de tuberías. Los enlaces se
// conservan como «texto (url)» solo con esquema http/https/mailto;
// cualquier otro esquema deja únicamente el texto, igual que la
// exportación HTML. Si el Markdown no trae título «# » y title no
// está vacío, el título se antepone como título 1 (caso de una nota
// .txt); si ya lo trae, no se duplica.
func ExportDOCX(title, markdown string) ([]byte, error) {
	if len(markdown) > maxDOCXMarkdownBytes {
		return nil, fmt.Errorf("%w: documento demasiado grande para exportar a docx (%d bytes)", ErrInvalid, len(markdown))
	}
	elementos, err := markdownToWordElements(title, markdown)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	doc := office.DocumentoWord{Titulo: strings.TrimSpace(title), Elementos: elementos}
	if err := office.EscribirWord(&buf, doc); err != nil {
		return nil, fmt.Errorf("exportar a docx: %w", err)
	}
	return buf.Bytes(), nil
}

func markdownToWordElements(title, markdown string) ([]office.ElementoWord, error) {
	normalized := strings.ReplaceAll(strings.ReplaceAll(markdown, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(normalized, "\n")

	hasH1 := false
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "# ") {
			hasH1 = true
			break
		}
	}

	var elementos []office.ElementoWord
	agregar := func(e office.ElementoWord) error {
		if len(elementos) >= maxDOCXElements {
			return fmt.Errorf("%w: documento con demasiados elementos para exportar a docx", ErrInvalid)
		}
		elementos = append(elementos, e)
		return nil
	}

	if !hasH1 && strings.TrimSpace(title) != "" {
		if err := agregar(office.TituloWord(1, strings.TrimSpace(title))); err != nil {
			return nil, err
		}
	}

	enCodigo := false
	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		switch {
		case strings.HasPrefix(trimmed, "```"):
			enCodigo = !enCodigo
		case enCodigo:
			// Bloque de código: texto literal, sin interpretar
			// Markdown dentro. El subconjunto Word no tiene estilo
			// monoespaciado; se conserva el contenido.
			if err := agregar(office.ElementoWord{Tipo: "parrafo", Texto: lines[i]}); err != nil {
				return nil, err
			}
		case trimmed == "":
			// Línea en blanco: separador, no genera párrafo vacío.
		case isTableRow(trimmed) && i+1 < len(lines) && isTableSeparator(strings.TrimSpace(lines[i+1])):
			filas := [][]string{plainCells(trimmed)}
			i += 2
			for ; i < len(lines); i++ {
				row := strings.TrimSpace(lines[i])
				if !isTableRow(row) {
					i--
					break
				}
				filas = append(filas, plainCells(row))
			}
			// Filas desparejas se rellenan al ancho del encabezado:
			// una tabla Word con celdas faltantes se ve rota.
			for r := range filas {
				for len(filas[r]) < len(filas[0]) {
					filas[r] = append(filas[r], "")
				}
			}
			if err := agregar(office.TablaWord(filas)); err != nil {
				return nil, err
			}
		case isHeading(trimmed):
			nivel, texto := headingParts(trimmed)
			if nivel > 3 {
				nivel = 3
			}
			if err := agregar(office.ElementoWord{
				Tipo: fmt.Sprintf("titulo%d", nivel),
				Runs: inlineWordRuns(texto),
			}); err != nil {
				return nil, err
			}
		case trimmed == "---" || trimmed == "***" || trimmed == "___":
			if err := agregar(office.ParrafoWord("—")); err != nil {
				return nil, err
			}
		case strings.HasPrefix(trimmed, "> "):
			runs := inlineWordRuns(strings.TrimSpace(trimmed[2:]))
			for j := range runs {
				runs[j].Cursiva = true
			}
			if err := agregar(office.ElementoWord{Tipo: "parrafo", Runs: runs}); err != nil {
				return nil, err
			}
		case strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "+ "):
			if err := agregar(office.ElementoWord{Tipo: "vineta", Runs: inlineWordRuns(strings.TrimSpace(trimmed[2:]))}); err != nil {
				return nil, err
			}
		case reOLItem.MatchString(trimmed):
			// Se conserva el número escrito («1. …») como texto del
			// párrafo: perderlo cambiaría el sentido de un acta o
			// de un orden del día.
			if err := agregar(office.ElementoWord{Tipo: "parrafo", Runs: inlineWordRuns(trimmed)}); err != nil {
				return nil, err
			}
		default:
			if err := agregar(office.ElementoWord{Tipo: "parrafo", Runs: inlineWordRuns(trimmed)}); err != nil {
				return nil, err
			}
		}
	}
	if len(elementos) == 0 {
		// Un .docx sin cuerpo sigue siendo válido con un párrafo
		// vacío; nunca se devuelve un paquete sin document.xml.
		elementos = append(elementos, office.ParrafoWord(""))
	}
	return elementos, nil
}

func isHeading(s string) bool {
	nivel, _ := headingParts(s)
	return nivel > 0
}

// headingParts devuelve el nivel (1-6) y el texto de un encabezado
// ATX («## Texto»), o 0 si la línea no es encabezado.
func headingParts(s string) (int, string) {
	n := 0
	for n < len(s) && s[n] == '#' {
		n++
	}
	if n == 0 || n > 6 || n >= len(s) || s[n] != ' ' {
		return 0, ""
	}
	return n, strings.TrimSpace(s[n+1:])
}

func plainCells(row string) []string {
	cells := tableCells(row)
	for i := range cells {
		cells[i] = plainInline(cells[i])
	}
	return cells
}

// plainInline reduce el Markdown en línea a su texto visible.
func plainInline(s string) string {
	var b strings.Builder
	for _, r := range inlineWordRuns(s) {
		b.WriteString(r.Texto)
	}
	return b.String()
}

// inlineWordRuns parsea el subconjunto en línea que el cajón ya
// renderiza en HTML: **negrita**, *cursiva* (también con guiones
// bajos), `código` literal y [texto](url). Los marcadores sin
// cerrar quedan como texto literal, nunca se pierden caracteres.
func inlineWordRuns(s string) []office.RunWord {
	runs := parseInlineRuns(s, false, false)
	// Fusiona runs vecinos con el mismo estilo y descarta vacíos.
	var out []office.RunWord
	for _, r := range runs {
		if r.Texto == "" {
			continue
		}
		if n := len(out); n > 0 && out[n-1].Negrita == r.Negrita && out[n-1].Cursiva == r.Cursiva {
			out[n-1].Texto += r.Texto
			continue
		}
		out = append(out, r)
	}
	return out
}

func parseInlineRuns(s string, negrita, cursiva bool) []office.RunWord {
	var runs []office.RunWord
	var plain strings.Builder
	flush := func() {
		if plain.Len() > 0 {
			runs = append(runs, office.RunWord{Texto: plain.String(), Negrita: negrita, Cursiva: cursiva})
			plain.Reset()
		}
	}
	for i := 0; i < len(s); {
		rest := s[i:]
		switch {
		case strings.HasPrefix(rest, "***") || strings.HasPrefix(rest, "___"):
			marca := rest[:3]
			if cierre := strings.Index(rest[3:], marca); cierre > 0 {
				flush()
				runs = append(runs, parseInlineRuns(rest[3:3+cierre], true, true)...)
				i += 3 + cierre + 3
				continue
			}
		case strings.HasPrefix(rest, "**") || strings.HasPrefix(rest, "__"):
			marca := rest[:2]
			if cierre := strings.Index(rest[2:], marca); cierre > 0 {
				flush()
				runs = append(runs, parseInlineRuns(rest[2:2+cierre], true, cursiva)...)
				i += 2 + cierre + 2
				continue
			}
		case rest[0] == '*' || (rest[0] == '_' && underscoreAbre(s, i)):
			marca := rest[:1]
			if cierre := strings.Index(rest[1:], marca); cierre > 0 {
				flush()
				runs = append(runs, parseInlineRuns(rest[1:1+cierre], negrita, true)...)
				i += 1 + cierre + 1
				continue
			}
		case rest[0] == '`':
			if cierre := strings.Index(rest[1:], "`"); cierre >= 0 {
				flush()
				runs = append(runs, office.RunWord{Texto: rest[1 : 1+cierre], Negrita: negrita, Cursiva: cursiva})
				i += 1 + cierre + 1
				continue
			}
		case rest[0] == '[':
			if texto, url, consumido, ok := parseEnlace(rest); ok {
				flush()
				runs = append(runs, parseInlineRuns(texto, negrita, cursiva)...)
				lower := strings.ToLower(url)
				if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") ||
					strings.HasPrefix(lower, "mailto:") {
					runs = append(runs, office.RunWord{Texto: " (" + url + ")", Negrita: negrita, Cursiva: cursiva})
				}
				i += consumido
				continue
			}
		}
		plain.WriteByte(rest[0])
		i++
	}
	flush()
	return runs
}

// underscoreAbre evita que un identificador con guiones bajos
// (snake_case) se lea como cursiva: el «_» solo abre énfasis al
// inicio o tras un separador.
func underscoreAbre(s string, i int) bool {
	if i == 0 {
		return true
	}
	prev := s[i-1]
	return prev == ' ' || prev == '\t' || prev == '(' || prev == '"' || prev == '«'
}

// parseEnlace lee «[texto](url)» al inicio de s balanceando los
// paréntesis de la URL: «[malo](javascript:alert(1))» se consume
// entero y no deja un «)» suelto en el documento.
func parseEnlace(s string) (texto, url string, consumido int, ok bool) {
	cierreTexto := strings.Index(s, "](")
	if cierreTexto <= 1 {
		return "", "", 0, false
	}
	inicioURL := cierreTexto + 2
	profundidad := 1
	for i := inicioURL; i < len(s); i++ {
		switch s[i] {
		case ' ', '\t', '\n':
			return "", "", 0, false
		case '(':
			profundidad++
		case ')':
			profundidad--
			if profundidad == 0 {
				if i == inicioURL {
					return "", "", 0, false
				}
				return s[1:cierreTexto], s[inicioURL:i], i + 1, true
			}
		}
	}
	return "", "", 0, false
}
