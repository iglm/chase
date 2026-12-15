package datatable

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ExportOptions controls the writers. The zero value writes
// comma-delimited CSV with decimal dots (machine-readable).
type ExportOptions struct {
	Delimiter    rune  // CSV only; 0 = ',' (or ';' when DecimalComma)
	DecimalComma bool  // CSV only: numbers as 1.234,56 for Colombian Excel
	MaxBytes     int64 // output cap; 0 = 64 MiB. Exceeding it writes nothing.
}

func (o ExportOptions) maxBytes() int64 {
	if o.MaxBytes <= 0 {
		return 64 << 20
	}
	return o.MaxBytes
}

// sanitizeFormulaCell neutralizes spreadsheet formula injection
// (OWASP): a text cell whose first non-space character is one of
// = + - @ | % gets an apostrophe prefix so Excel/Sheets show it as
// text instead of executing it ("=2+2", "@SUM(...)", DDE "|calc|").
// Only text cells are touched: a numeric -5 stays -5.
func sanitizeFormulaCell(s string) string {
	trimmed := strings.TrimLeft(s, " \t\r\n\ufeff")
	if trimmed == "" {
		return s
	}
	switch trimmed[0] {
	case '=', '+', '-', '@', '|', '%':
		return "'" + s
	}
	return s
}

// cellText renders one cell for CSV/Markdown, applying formula
// sanitization to text cells only.
func cellText(v Value, decimalComma bool) string {
	if v.Kind == KindString {
		return sanitizeFormulaCell(v.Text)
	}
	if v.Kind == KindNumber && decimalComma {
		return colombianFormat(v.Num)
	}
	return v.Display()
}

// colombianFormat renders 1234567.89 as "1.234.567,89".
func colombianFormat(f float64) string {
	s := formatNumber(f)
	if strings.ContainsAny(s, "eE") {
		return strings.Replace(s, ".", ",", 1)
	}
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	intPart, frac, hasFrac := strings.Cut(s, ".")
	var grouped strings.Builder
	for i, r := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			grouped.WriteByte('.')
		}
		grouped.WriteRune(r)
	}
	out := sign + grouped.String()
	if hasFrac {
		out += "," + frac
	}
	return out
}

func writeBounded(w io.Writer, buf []byte, max int64) error {
	if int64(len(buf)) > max {
		return fmt.Errorf("%w: la exportación daría %d bytes (máximo %d)", ErrTooLarge, len(buf), max)
	}
	_, err := w.Write(buf)
	return err
}

// WriteCSV writes the table as CSV. Everything is rendered into a
// buffer first, so a failure (oversize, invalid table) writes
// nothing instead of half a file.
func (t *Table) WriteCSV(w io.Writer, opts ExportOptions) error {
	if err := t.check(); err != nil {
		return err
	}
	delim := opts.Delimiter
	if delim == 0 {
		if opts.DecimalComma {
			delim = ';'
		} else {
			delim = ','
		}
	}
	if delim == '"' || delim == '\r' || delim == '\n' {
		return fmt.Errorf("%w: delimitador inválido %q", ErrInvalid, delim)
	}
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	writer.Comma = delim
	headers := make([]string, len(t.Columns))
	for i, c := range t.Columns {
		headers[i] = sanitizeFormulaCell(c.Name)
	}
	if err := writer.Write(headers); err != nil {
		return err
	}
	record := make([]string, len(t.Columns))
	for _, row := range t.Rows {
		for j, cell := range row {
			record[j] = cellText(cell, opts.DecimalComma)
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	return writeBounded(w, buf.Bytes(), opts.maxBytes())
}

// CSV returns the table as CSV bytes. See WriteCSV.
func (t *Table) CSV(opts ExportOptions) ([]byte, error) {
	var buf bytes.Buffer
	err := t.WriteCSV(&buf, opts)
	return buf.Bytes(), err
}

// escapeMarkdownCell makes a text cell safe inside a Markdown table:
// pipes and newlines cannot break the row, raw HTML cannot inject
// markup, and formula-looking text is neutralized for the day the
// table gets pasted into a spreadsheet.
func escapeMarkdownCell(s string) string {
	s = sanitizeFormulaCell(s)
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return s
}

// WriteMarkdown writes a GitHub-flavored Markdown table; numeric
// columns are right-aligned.
func (t *Table) WriteMarkdown(w io.Writer, opts ExportOptions) error {
	if err := t.check(); err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.WriteString("| ")
	for i, c := range t.Columns {
		if i > 0 {
			buf.WriteString(" | ")
		}
		buf.WriteString(escapeMarkdownCell(c.Name))
	}
	buf.WriteString(" |\n|")
	for _, c := range t.Columns {
		if c.Kind == KindNumber {
			buf.WriteString(" ---: |")
		} else {
			buf.WriteString(" --- |")
		}
	}
	buf.WriteByte('\n')
	for _, row := range t.Rows {
		buf.WriteString("| ")
		for j, cell := range row {
			if j > 0 {
				buf.WriteString(" | ")
			}
			if cell.Kind == KindString {
				buf.WriteString(escapeMarkdownCell(cell.Text))
			} else {
				buf.WriteString(escapeMarkdownCell(cell.Display()))
			}
		}
		buf.WriteString(" |\n")
	}
	return writeBounded(w, buf.Bytes(), opts.maxBytes())
}

// Markdown returns the table as Markdown bytes. See WriteMarkdown.
func (t *Table) Markdown(opts ExportOptions) ([]byte, error) {
	var buf bytes.Buffer
	err := t.WriteMarkdown(&buf, opts)
	return buf.Bytes(), err
}

// WriteJSON writes an array of objects with keys in column order.
// Numbers stay numbers, booleans stay booleans, nulls stay null,
// dates become ISO strings and text is preserved exactly (JSON is
// not a spreadsheet, so no formula sanitization applies; a text
// cell "=2+2" round-trips as data).
func (t *Table) WriteJSON(w io.Writer, opts ExportOptions) error {
	if err := t.check(); err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.WriteString("[\n")
	for i, row := range t.Rows {
		if i > 0 {
			buf.WriteString(",\n")
		}
		buf.WriteString("  {")
		for j, cell := range row {
			if j > 0 {
				buf.WriteString(", ")
			}
			key, _ := json.Marshal(t.Columns[j].Name)
			buf.Write(key)
			buf.WriteString(": ")
			switch cell.Kind {
			case KindNull:
				buf.WriteString("null")
			case KindNumber:
				buf.WriteString(formatNumber(cell.Num))
			case KindBool:
				buf.WriteString(strconv.FormatBool(cell.Bool))
			case KindDate:
				b, _ := json.Marshal(cell.Display())
				buf.Write(b)
			default:
				b, _ := json.Marshal(cell.Text)
				buf.Write(b)
			}
		}
		buf.WriteByte('}')
	}
	if len(t.Rows) > 0 {
		buf.WriteByte('\n')
	}
	buf.WriteString("]\n")
	return writeBounded(w, buf.Bytes(), opts.maxBytes())
}

// JSON returns the table as JSON bytes. See WriteJSON.
func (t *Table) JSON(opts ExportOptions) ([]byte, error) {
	var buf bytes.Buffer
	err := t.WriteJSON(&buf, opts)
	return buf.Bytes(), err
}
