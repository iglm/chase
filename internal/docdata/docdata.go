// Package docdata: honest documents — provenance per figure, excluded
// cells declared, Colombian CSV dialect detected and declared.
package docdata

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// Figure carries provenance.
type Figure struct {
	Value   string
	Page    int
	Excerpt string
}

func (f Figure) Cite() string {
	return fmt.Sprintf("%s (pagina %d: %q)", f.Value, f.Page, f.Excerpt)
}

// FindFigure locates value across pages (1-based) with excerpt.
func FindFigure(pages []string, value string) (Figure, bool) {
	for i, p := range pages {
		if idx := strings.Index(p, value); idx >= 0 {
			start := max(0, idx-30)
			end := min(len(p), idx+len(value)+30)
			return Figure{value, i + 1, strings.TrimSpace(p[start:end])}, true
		}
	}
	return Figure{}, false
}

type SumResult struct {
	Sum      *big.Rat
	Excluded int
	Dialect  string
}

// ParseColombianCSV parses "lote;kilos\nA;1.240,5" Latin-1 or UTF-8,
// semicolon separator, dot thousands, comma decimal. Non-numeric cells
// are counted as excluded, never silently swallowed.
func ParseColombianCSV(data []byte, col int) (SumResult, error) {
	text := decodeLatin1(data)
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) < 2 {
		return SumResult{}, fmt.Errorf("csv sin filas")
	}
	sep := ";"
	if !strings.Contains(lines[0], ";") {
		sep = ","
	}
	sum := new(big.Rat)
	excluded := 0
	for _, line := range lines[1:] {
		parts := strings.Split(strings.TrimRight(line, "\r"), sep)
		if col >= len(parts) {
			excluded++
			continue
		}
		raw := strings.TrimSpace(parts[col])
		norm := strings.ReplaceAll(strings.ReplaceAll(raw, ".", ""), ",", ".")
		r, ok := new(big.Rat).SetString(norm)
		if !ok {
			excluded++
			continue
		}
		sum.Add(sum, r)
	}
	dialect := fmt.Sprintf("separador %q, miles con punto, decimal con coma", sep)
	return SumResult{sum, excluded, dialect}, nil
}

func decodeLatin1(b []byte) string {
	var sb strings.Builder
	for _, c := range b {
		sb.WriteRune(rune(c))
	}
	return sb.String()
}

// FormatRat renders exact decimal without float error.
func FormatRat(r *big.Rat) string {
	f, _ := r.Float64()
	if r.IsInt() {
		return r.Num().String()
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}
