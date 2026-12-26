package biz

// Analítica CSV local de Chase Negocios: Pareto/ABC y RFM.
// Determinista, 0 tokens, sin red. Las filas que no se pueden
// leer se cuentan y se reportan como omitidas; nunca se rellenan
// con valores inventados.

import (
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

// NamedAmount es un ítem con su monto (producto, cliente, canal…).
type NamedAmount struct {
	Name   string
	Amount float64
}

// ParetoRow es una fila del análisis ABC: clase A hasta acumular
// ~80 % del total, B hasta ~95 %, C el resto.
type ParetoRow struct {
	Name     string
	Amount   float64
	SharePct float64
	CumPct   float64
	Class    string // A | B | C
}

// Pareto ordena de mayor a menor y clasifica ABC. Montos
// negativos o total <= 0 son error claro, no un gráfico bonito.
func Pareto(items []NamedAmount) ([]ParetoRow, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("pareto: no hay ítems")
	}
	total := 0.0
	for _, it := range items {
		if strings.TrimSpace(it.Name) == "" {
			return nil, fmt.Errorf("pareto: ítem sin nombre")
		}
		if it.Amount < 0 {
			return nil, fmt.Errorf("pareto: monto negativo en %q (para devoluciones usa otro análisis)", it.Name)
		}
		total += it.Amount
	}
	if total <= 0 {
		return nil, fmt.Errorf("pareto: el total es 0, no hay nada que repartir")
	}
	sorted := append([]NamedAmount(nil), items...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Amount > sorted[j].Amount })
	rows := make([]ParetoRow, 0, len(sorted))
	cum := 0.0
	for _, it := range sorted {
		share := it.Amount / total * 100
		cumBefore := cum
		cum += share
		class := "C"
		switch {
		case cumBefore < 80:
			class = "A"
		case cumBefore < 95:
			class = "B"
		}
		rows = append(rows, ParetoRow{Name: it.Name, Amount: it.Amount, SharePct: share, CumPct: cum, Class: class})
	}
	return rows, nil
}

// parseNumber acepta "1234.56", "1234,56" y "1.234,56" (miles con
// punto y decimal con coma, formato común en Colombia). Un punto que
// agrupa miles es miles: "9.500" y "$9.500" valen 9500, nunca 9,5;
// "0.500" sigue siendo decimal.
func parseNumber(s string) (float64, error) {
	s = strings.TrimSpace(strings.Trim(s, "\"' $"))
	if s == "" {
		return 0, fmt.Errorf("vacío")
	}
	if strings.Contains(s, ",") && strings.Contains(s, ".") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	} else if strings.Contains(s, ",") {
		s = strings.Replace(s, ",", ".", 1)
	} else if esMilesConPunto(s) {
		s = strings.ReplaceAll(s, ".", "")
	}
	return strconv.ParseFloat(s, 64)
}

// esMilesConPunto reconoce miles con punto es-CO: primer grupo de
// 1-3 dígitos sin cero inicial y grupos siguientes de tres
// ("9.500", "1.234.567"). "0.500" no califica: es decimal.
func esMilesConPunto(s string) bool {
	s = strings.TrimPrefix(strings.TrimPrefix(s, "-"), "+")
	parts := strings.Split(s, ".")
	if len(parts) < 2 || len(parts[0]) == 0 || len(parts[0]) > 3 || parts[0][0] == '0' {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		for i := 0; i < len(p); i++ {
			if p[i] < '0' || p[i] > '9' {
				return false
			}
		}
	}
	for _, p := range parts[1:] {
		if len(p) != 3 {
			return false
		}
	}
	return true
}

func readCSVRows(r io.Reader) ([][]string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(string(data))
	if text == "" {
		return nil, fmt.Errorf("csv: archivo vacío")
	}
	sep := ','
	if first := strings.SplitN(text, "\n", 2)[0]; strings.Contains(first, ";") && !strings.Contains(first, ",") {
		sep = ';'
	}
	cr := csv.NewReader(strings.NewReader(text))
	cr.Comma = sep
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	return cr.ReadAll()
}

func foldHeader(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	repl := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n")
	return repl.Replace(s)
}

// ParseNamedAmountsCSV lee un CSV de dos columnas (nombre, monto)
// con encabezado opcional. Devuelve los ítems agregados por nombre
// y cuántas filas se omitieron por no poder leerse.
func ParseNamedAmountsCSV(r io.Reader) (items []NamedAmount, skipped int, err error) {
	rows, err := readCSVRows(r)
	if err != nil {
		return nil, 0, err
	}
	agg := map[string]float64{}
	var order []string
	for i, row := range rows {
		if len(row) < 2 {
			skipped++
			continue
		}
		name := strings.TrimSpace(row[0])
		amount, perr := parseNumber(row[1])
		if perr != nil {
			if i == 0 {
				continue // encabezado
			}
			skipped++
			continue
		}
		if name == "" {
			skipped++
			continue
		}
		if _, ok := agg[name]; !ok {
			order = append(order, name)
		}
		agg[name] += amount
	}
	if len(order) == 0 {
		return nil, skipped, fmt.Errorf("csv: no se encontró ninguna fila nombre,monto válida")
	}
	for _, name := range order {
		items = append(items, NamedAmount{Name: name, Amount: agg[name]})
	}
	return items, skipped, nil
}

// ---------------------------------------------------------------------------
// RFM
// ---------------------------------------------------------------------------

// Transaction es una compra: cliente, fecha y monto.
type Transaction struct {
	Customer string
	Date     time.Time
	Amount   float64
}

// RFMRow: recencia en días desde la última compra al corte,
// frecuencia (nº de compras), monto total, puntajes 1-5 por
// quintiles del propio grupo y segmento con nombre.
type RFMRow struct {
	Customer    string
	RecencyDays int
	Frequency   int
	Monetary    float64
	R, F, M     int
	Segment     string
	Warning     string
}

// RFM calcula recencia/frecuencia/monto al corte asOf (si es cero,
// usa la fecha de la compra más reciente). Puntajes por quintiles
// del grupo: 5 es lo mejor (recencia corta, frecuencia y monto
// altos). Los empates comparten el puntaje de su rango promedio.
// Con menos de 5 clientes los quintiles son gruesos y cada fila
// incluye una advertencia clara en Warning.
func RFM(txs []Transaction, asOf time.Time) ([]RFMRow, error) {
	if len(txs) == 0 {
		return nil, fmt.Errorf("rfm: no hay transacciones")
	}
	type agg struct {
		last  time.Time
		count int
		total float64
	}
	byCustomer := map[string]*agg{}
	latest := time.Time{}
	for _, tx := range txs {
		name := strings.TrimSpace(tx.Customer)
		if name == "" {
			return nil, fmt.Errorf("rfm: transacción sin cliente")
		}
		if tx.Date.IsZero() {
			return nil, fmt.Errorf("rfm: transacción de %q sin fecha", name)
		}
		a := byCustomer[name]
		if a == nil {
			a = &agg{}
			byCustomer[name] = a
		}
		if tx.Date.After(a.last) {
			a.last = tx.Date
		}
		if tx.Date.After(latest) {
			latest = tx.Date
		}
		a.count++
		a.total += tx.Amount
	}
	if asOf.IsZero() {
		asOf = latest
	}
	rows := make([]RFMRow, 0, len(byCustomer))
	for name, a := range byCustomer {
		days := int(asOf.Sub(a.last).Hours() / 24)
		if days < 0 {
			days = 0
		}
		rows = append(rows, RFMRow{Customer: name, RecencyDays: days, Frequency: a.count, Monetary: a.total})
	}
	// Puntajes por quintil de rango con empate por rango promedio:
	// se ordena cada dimensión y los valores iguales reciben el mismo
	// puntaje basado en su posición promedio (start+end-1)/2.
	// En aritmética entera exacta: 1 + (start+end-1)*5/(2*n), en [1,5].
	// Recencia invertida (menos días es mejor).
	score := func(get func(RFMRow) float64, invert bool, set func(*RFMRow, int)) {
		n := len(rows)
		idx := make([]int, n)
		for i := range idx {
			idx[i] = i
		}
		sort.SliceStable(idx, func(a, b int) bool {
			va, vb := get(rows[idx[a]]), get(rows[idx[b]])
			if invert {
				return va > vb
			}
			return va < vb
		})
		for start := 0; start < n; {
			val := get(rows[idx[start]])
			end := start + 1
			for end < n && get(rows[idx[end]]) == val {
				end++
			}
			s := 1 + (start+end-1)*5/(2*n)
			if s < 1 {
				s = 1
			}
			if s > 5 {
				s = 5
			}
			for pos := start; pos < end; pos++ {
				set(&rows[idx[pos]], s)
			}
			start = end
		}
	}
	score(func(r RFMRow) float64 { return float64(r.RecencyDays) }, true, func(r *RFMRow, s int) { r.R = s })
	score(func(r RFMRow) float64 { return float64(r.Frequency) }, false, func(r *RFMRow, s int) { r.F = s })
	score(func(r RFMRow) float64 { return r.Monetary }, false, func(r *RFMRow, s int) { r.M = s })
	warn := ""
	if len(rows) < 5 {
		warn = fmt.Sprintf("advertencia: menos de 5 clientes (%d); los quintiles RFM son gruesos y deben interpretarse con cautela", len(rows))
	}
	for i := range rows {
		rows[i].Segment = rfmSegment(rows[i])
		rows[i].Warning = warn
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Monetary != rows[j].Monetary {
			return rows[i].Monetary > rows[j].Monetary
		}
		return rows[i].Customer < rows[j].Customer
	})
	return rows, nil
}

func rfmSegment(r RFMRow) string {
	switch {
	case r.R >= 4 && r.F >= 4 && r.M >= 4:
		return "campeones"
	case r.R <= 2 && r.F >= 3:
		return "en_riesgo"
	case r.R >= 4 && r.F <= 2:
		return "nuevos_o_prometedores"
	case r.R <= 2 && r.F <= 2:
		return "dormidos"
	case r.F >= 3:
		return "leales"
	default:
		return "regulares"
	}
}

// ParseTransactionsCSV lee cliente,fecha,monto con encabezado
// (nombres flexibles: cliente/customer, fecha/date,
// monto/valor/amount/total) en cualquier orden. Fechas
// AAAA-MM-DD o DD/MM/AAAA. Filas ilegibles se cuentan omitidas.
func ParseTransactionsCSV(r io.Reader) (txs []Transaction, skipped int, err error) {
	rows, err := readCSVRows(r)
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		return nil, 0, fmt.Errorf("csv: sin filas")
	}
	colCustomer, colDate, colAmount := 0, 1, 2
	start := 0
	header := rows[0]
	isHeader := false
	for i, h := range header {
		switch foldHeader(h) {
		case "cliente", "customer", "nombre":
			colCustomer, isHeader = i, true
		case "fecha", "date", "dia":
			colDate, isHeader = i, true
		case "monto", "valor", "amount", "total", "venta":
			colAmount, isHeader = i, true
		}
	}
	if isHeader {
		start = 1
	}
	for _, row := range rows[start:] {
		if len(row) <= colCustomer || len(row) <= colDate || len(row) <= colAmount {
			skipped++
			continue
		}
		name := strings.TrimSpace(row[colCustomer])
		date, derr := parseDate(row[colDate])
		amount, aerr := parseNumber(row[colAmount])
		if name == "" || derr != nil || aerr != nil {
			skipped++
			continue
		}
		txs = append(txs, Transaction{Customer: name, Date: date, Amount: amount})
	}
	if len(txs) == 0 {
		return nil, skipped, fmt.Errorf("csv: no se encontró ninguna fila cliente,fecha,monto válida")
	}
	return txs, skipped, nil
}

func parseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01-02", "02/01/2006", "2006/01/02", time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("fecha no reconocida %q (usa AAAA-MM-DD)", s)
}
