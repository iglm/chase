package tools

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	polishAlignCellRe = regexp.MustCompile(`^:?-{1,}:?$`)
	polishBodyCiteRe  = regexp.MustCompile(`\[(\d+)\]`)
)

type polishColAlign int

const (
	alignDefault polishColAlign = iota
	alignLeft
	alignCenter
	alignRight
)

func parsePolishTableRow(line string) []string {
	s := strings.TrimSpace(line)
	if strings.HasPrefix(s, "|") {
		s = s[1:]
	}
	if strings.HasSuffix(s, "|") {
		s = s[:len(s)-1]
	}
	parts := strings.Split(s, "|")
	cells := make([]string, len(parts))
	for i, p := range parts {
		cells[i] = strings.TrimSpace(p)
	}
	return cells
}

func isPolishAlignRow(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	for _, c := range cells {
		if c == "" || !polishAlignCellRe.MatchString(c) {
			return false
		}
	}
	return true
}

func detectPolishAlign(cell string) polishColAlign {
	left := strings.HasPrefix(cell, ":")
	right := strings.HasSuffix(cell, ":")
	switch {
	case left && right:
		return alignCenter
	case left:
		return alignLeft
	case right:
		return alignRight
	default:
		return alignDefault
	}
}

func formatPolishAlignCell(align polishColAlign, width int) string {
	if width < 3 {
		width = 3
	}
	switch align {
	case alignCenter:
		return ":" + strings.Repeat("-", width-2) + ":"
	case alignLeft:
		return ":" + strings.Repeat("-", width-1)
	case alignRight:
		return strings.Repeat("-", width-1) + ":"
	default:
		return strings.Repeat("-", width)
	}
}

func padPolishCell(cell string, width int, align polishColAlign) string {
	rw := utf8.RuneCountInString(cell)
	if rw >= width {
		return cell
	}
	pad := width - rw
	switch align {
	case alignRight:
		return strings.Repeat(" ", pad) + cell
	case alignCenter:
		left := pad / 2
		right := pad - left
		return strings.Repeat(" ", left) + cell + strings.Repeat(" ", right)
	default:
		return cell + strings.Repeat(" ", pad)
	}
}

// FormatMarkdownTableRuneSafe formatea una tabla Markdown calculando el ancho
// de cada columna en runas UTF-8 (no bytes) y respetando filas de alineación
// como ---:, :--- y :---:.
func FormatMarkdownTableRuneSafe(md string) string {
	md = strings.ReplaceAll(md, "\r\n", "\n")
	rawLines := strings.Split(md, "\n")

	type parsedRow struct {
		cells   []string
		isAlign bool
	}

	var rows []parsedRow
	maxCols := 0
	for _, line := range rawLines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || !strings.Contains(trimmed, "|") {
			continue
		}
		cells := parsePolishTableRow(trimmed)
		if len(cells) > maxCols {
			maxCols = len(cells)
		}
		rows = append(rows, parsedRow{
			cells:   cells,
			isAlign: isPolishAlignRow(cells),
		})
	}
	if len(rows) == 0 || maxCols == 0 {
		return strings.TrimSpace(md)
	}

	aligns := make([]polishColAlign, maxCols)
	widths := make([]int, maxCols)
	for i := range widths {
		widths[i] = 3
	}

	for _, r := range rows {
		for c := 0; c < len(r.cells); c++ {
			if r.isAlign {
				aligns[c] = detectPolishAlign(r.cells[c])
				continue
			}
			rw := utf8.RuneCountInString(r.cells[c])
			if rw > widths[c] {
				widths[c] = rw
			}
		}
	}

	out := make([]string, len(rows))
	for i, r := range rows {
		formatted := make([]string, maxCols)
		for c := 0; c < maxCols; c++ {
			if r.isAlign {
				formatted[c] = formatPolishAlignCell(aligns[c], widths[c])
				continue
			}
			cell := ""
			if c < len(r.cells) {
				cell = r.cells[c]
			}
			formatted[c] = padPolishCell(cell, widths[c], aligns[c])
		}
		out[i] = "| " + strings.Join(formatted, " | ") + " |"
	}
	return strings.Join(out, "\n")
}

// ExtractBodyCitations extrae los números de cita entre corchetes (p. ej. [1], [2])
// presentes en el cuerpo del documento, ignorando todo el texto a partir de
// "Referencias:" (insensible a mayúsculas). Devuelve los índices únicos ordenados.
func ExtractBodyCitations(doc string) []int {
	body := doc
	if idx := strings.Index(strings.ToLower(doc), "referencias:"); idx >= 0 {
		body = doc[:idx]
	}

	matches := polishBodyCiteRe.FindAllStringSubmatch(body, -1)
	if len(matches) == 0 {
		return nil
	}

	seen := make(map[int]struct{}, len(matches))
	nums := make([]int, 0, len(matches))
	for _, m := range matches {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		if _, ok := seen[n]; ok {
			continue
		}
		seen[n] = struct{}{}
		nums = append(nums, n)
	}
	sort.Ints(nums)
	return nums
}

// CleanURLTrailingJunk elimina parámetros utm_* y limpia signos '?' o '&'
// sobrantes al final de la URL (conservando el fragmento #... si existe).
func CleanURLTrailingJunk(url string) string {
	s := strings.TrimSpace(url)
	if s == "" {
		return ""
	}

	base, frag, hasFrag := strings.Cut(s, "#")
	if path, query, hasQuery := strings.Cut(base, "?"); hasQuery {
		rawParts := strings.Split(query, "&")
		kept := make([]string, 0, len(rawParts))
		for _, part := range rawParts {
			if part == "" {
				continue
			}
			key, _, _ := strings.Cut(part, "=")
			if strings.HasPrefix(strings.ToLower(key), "utm_") {
				continue
			}
			kept = append(kept, part)
		}
		if len(kept) > 0 {
			base = path + "?" + strings.Join(kept, "&")
		} else {
			base = path
		}
	}

	base = strings.TrimRight(base, "?&")
	if hasFrag {
		return base + "#" + frag
	}
	return base
}
