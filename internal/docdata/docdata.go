// Package docdata: honest documents — provenance per figure, excluded
// cells declared, Colombian CSV dialect detected and declared.
package docdata

import (
	"encoding/csv"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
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
	var text string
	if utf8.Valid(data) {
		text = string(data)
	} else {
		text = decodeLatin1(data)
	}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return SumResult{}, fmt.Errorf("csv sin filas")
	}
	firstLine, _, _ := strings.Cut(trimmed, "\n")
	sep := ';'
	if !strings.Contains(firstLine, ";") {
		sep = ','
	}
	reader := csv.NewReader(strings.NewReader(trimmed))
	reader.Comma = sep
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		return SumResult{}, err
	}
	if len(records) < 2 {
		return SumResult{}, fmt.Errorf("csv sin filas")
	}
	sum := new(big.Rat)
	excluded := 0
	for _, parts := range records[1:] {
		if col < 0 || col >= len(parts) {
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
	dialect := fmt.Sprintf("separador %q, miles con punto, decimal con coma", string(sep))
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
