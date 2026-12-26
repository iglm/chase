package biz

// Operaciones de tabla dinámica (PivotTable) y métricas de retención SaaS
// (NRR, GRR y ChurnRate) en Go puro, reutilizando los tipos y utilidades
// de internal/biz/table.go.

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// PivotTable transforma una Table en formato largo a formato ancho agrupando
// por rowCol (filas) y colCol (columnas), agregando valCol con agg
// (sum, avg, min, max, count). El orden de filas y columnas es determinista
// (primera aparición).
//
// Para AggCount, valCol vacío o "*" cuenta todas las filas de cada celda;
// si se especifica columna, cuenta solo celdas no vacías.
func PivotTable(tbl Table, rowCol, colCol, valCol string, agg AggFunc) (Table, error) {
	rIdx := tbl.ColumnIndex(rowCol)
	if rIdx < 0 {
		return Table{}, fmt.Errorf("pivot: columna de fila no encontrada: %q", rowCol)
	}
	cIdx := tbl.ColumnIndex(colCol)
	if cIdx < 0 {
		return Table{}, fmt.Errorf("pivot: columna de columna no encontrada: %q", colCol)
	}

	fn := AggFunc(strings.ToLower(strings.TrimSpace(string(agg))))
	switch fn {
	case AggSum, AggAvg, AggMin, AggMax, AggCount:
	default:
		return Table{}, fmt.Errorf("pivot: función de agregación no soportada: %q", agg)
	}

	vCol := strings.TrimSpace(valCol)
	countAll := false
	vIdx := -1
	if fn == AggCount && (vCol == "" || vCol == "*") {
		countAll = true
	} else {
		vIdx = tbl.ColumnIndex(vCol)
		if vIdx < 0 {
			return Table{}, fmt.Errorf("pivot: columna de valor no encontrada: %q", valCol)
		}
	}

	rowSeen := make(map[string]bool)
	colSeen := make(map[string]bool)
	var rowOrder []string
	var colOrder []string
	cells := make(map[string]*aggState)

	for rowNum, row := range tbl.Rows {
		rk := cellAt(row, rIdx)
		ck := cellAt(row, cIdx)
		if !rowSeen[rk] {
			rowSeen[rk] = true
			rowOrder = append(rowOrder, rk)
		}
		if !colSeen[ck] {
			colSeen[ck] = true
			colOrder = append(colOrder, ck)
		}

		key := encodeKey([]string{rk, ck})
		st, ok := cells[key]
		if !ok {
			st = &aggState{}
			cells[key] = st
		}

		if fn == AggCount {
			if countAll || cellAt(row, vIdx) != "" {
				st.count++
				st.has = true
			}
			continue
		}

		raw := cellAt(row, vIdx)
		if raw == "" {
			continue
		}
		v, err := parseNumber(raw)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return Table{}, fmt.Errorf("pivot: valor numérico inválido %q en fila %d columna %q", raw, rowNum+1, tbl.Headers[vIdx])
		}
		if !st.has {
			st.min = v
			st.max = v
			st.has = true
		} else {
			if v < st.min {
				st.min = v
			}
			if v > st.max {
				st.max = v
			}
		}
		st.sum += v
		st.count++
	}

	headers := make([]string, 0, 1+len(colOrder))
	headers = append(headers, tbl.Headers[rIdx])
	headers = append(headers, colOrder...)

	outRows := make([][]string, 0, len(rowOrder))
	for _, rk := range rowOrder {
		out := make([]string, 1+len(colOrder))
		out[0] = rk
		for j, ck := range colOrder {
			st, ok := cells[encodeKey([]string{rk, ck})]
			if fn == AggCount {
				if !ok {
					out[1+j] = "0"
				} else {
					out[1+j] = strconv.Itoa(st.count)
				}
				continue
			}
			if !ok || !st.has {
				out[1+j] = ""
				continue
			}
			switch fn {
			case AggSum:
				out[1+j] = formatFloat(st.sum)
			case AggAvg:
				out[1+j] = formatFloat(st.sum / float64(st.count))
			case AggMin:
				out[1+j] = formatFloat(st.min)
			case AggMax:
				out[1+j] = formatFloat(st.max)
			}
		}
		outRows = append(outRows, out)
	}

	return Table{Headers: headers, Rows: outRows}, nil
}

// SaaSResult contiene las métricas porcentuales de retención SaaS.
type SaaSResult struct {
	NRR       float64 // Net Revenue Retention (%)
	GRR       float64 // Gross Revenue Retention (%)
	ChurnRate float64 // Gross MRR Churn Rate (%)
}

// SaaSRetention calcula las métricas de retención SaaS en porcentaje:
//   - NRR       = (startMRR + expansionMRR - contractionMRR - churnMRR) / startMRR * 100
//   - GRR       = (startMRR - contractionMRR - churnMRR) / startMRR * 100 (mínimo 0)
//   - ChurnRate = churnMRR / startMRR * 100
//
// Requiere startMRR > 0 y expansionMRR, contractionMRR, churnMRR >= 0,
// todos finitos (sin NaN ni Inf).
func SaaSRetention(startMRR, expansionMRR, contractionMRR, churnMRR float64) (SaaSResult, error) {
	for _, pair := range []struct {
		name string
		val  float64
	}{
		{"startMRR", startMRR},
		{"expansionMRR", expansionMRR},
		{"contractionMRR", contractionMRR},
		{"churnMRR", churnMRR},
	} {
		if math.IsNaN(pair.val) || math.IsInf(pair.val, 0) {
			return SaaSResult{}, fmt.Errorf("saas: %s debe ser un número finito", pair.name)
		}
	}
	if startMRR <= 0 {
		return SaaSResult{}, fmt.Errorf("saas: startMRR debe ser mayor que cero")
	}
	if expansionMRR < 0 {
		return SaaSResult{}, fmt.Errorf("saas: expansionMRR no puede ser negativo")
	}
	if contractionMRR < 0 {
		return SaaSResult{}, fmt.Errorf("saas: contractionMRR no puede ser negativo")
	}
	if churnMRR < 0 {
		return SaaSResult{}, fmt.Errorf("saas: churnMRR no puede ser negativo")
	}

	nrr := (startMRR + expansionMRR - contractionMRR - churnMRR) / startMRR * 100
	grr := (startMRR - contractionMRR - churnMRR) / startMRR * 100
	if grr < 0 {
		grr = 0
	}
	churnRate := churnMRR / startMRR * 100

	return SaaSResult{
		NRR:       nrr,
		GRR:       grr,
		ChurnRate: churnRate,
	}, nil
}
