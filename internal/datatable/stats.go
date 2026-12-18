package datatable

import (
	"fmt"
	"math"
	"sort"

	"github.com/iglm/chase/internal/decimalx"
)

// Stats describes one numeric column. Quartiles use linear
// interpolation (the R-7 / Excel PERCENTILE.INC method). StdDev is
// the sample standard deviation (n-1; 0 when n == 1), PopulationStdDev
// divides by n. Outliers counts points outside
// [Q1-1.5*IQR, Q3+1.5*IQR].
type Stats struct {
	Column     string
	Count      int // numeric values used
	Nulls      int
	NonNumeric int // non-null cells that are not numbers
	Sum        float64
	// SumExact is the exact es-CO total ("0,3", "20.050.000")
	// when every numeric cell carried its exact decimal text.
	SumExact         string
	Mean             float64
	Median           float64
	Q1, Q3, IQR      float64
	Min, Max         float64
	Variance         float64 // sample variance (n-1)
	StdDev           float64 // sample
	PopulationStdDev float64
	Outliers         int
}

// numericColumn extracts the numbers of a column plus the counts of
// what was skipped, so callers can report the holes honestly.
func (t *Table) numericColumn(column string) (vals []float64, nulls, nonNumeric int, err error) {
	idx, err := t.ColumnIndex(column)
	if err != nil {
		return nil, 0, 0, err
	}
	for _, row := range t.Rows {
		cell := row[idx]
		switch cell.Kind {
		case KindNumber:
			vals = append(vals, cell.Num)
		case KindNull:
			nulls++
		default:
			nonNumeric++
		}
	}
	return vals, nulls, nonNumeric, nil
}

// Quantile returns the p-quantile (0..1) of sorted data by linear
// interpolation. sorted must be ascending and non-empty.
func Quantile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return math.NaN()
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 1 {
		return sorted[len(sorted)-1]
	}
	pos := p * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	return sorted[lo] + (sorted[hi]-sorted[lo])*(pos-float64(lo))
}

// Describe computes descriptive statistics for a numeric column.
// A column with no numeric values is ErrNoData, not zeros.
func (t *Table) Describe(column string) (*Stats, error) {
	vals, nulls, nonNumeric, err := t.numericColumn(column)
	if err != nil {
		return nil, err
	}
	if len(vals) == 0 {
		return nil, fmt.Errorf("%w: la columna %q no tiene valores numéricos (%d nulos, %d no numéricos)",
			ErrNoData, column, nulls, nonNumeric)
	}
	sorted := append([]float64(nil), vals...)
	sort.Float64s(sorted)
	st := &Stats{
		Column:     column,
		Count:      len(vals),
		Nulls:      nulls,
		NonNumeric: nonNumeric,
		Min:        sorted[0],
		Max:        sorted[len(sorted)-1],
		Median:     Quantile(sorted, 0.5),
		Q1:         Quantile(sorted, 0.25),
		Q3:         Quantile(sorted, 0.75),
	}
	st.IQR = st.Q3 - st.Q1
	for _, v := range vals {
		st.Sum += v
	}
	// Exact total from the cells' decimal text, when complete.
	if idx, err := t.ColumnIndex(column); err == nil {
		var acc decimalx.Decimal
		exactN := 0
		for _, row := range t.Rows {
			cell := row[idx]
			if cell.Kind == KindNumber && cell.Exact != "" {
				if d, err := decimalx.ParsePlain(cell.Exact); err == nil {
					acc = acc.Add(d)
					exactN++
				}
			}
		}
		if exactN == len(vals) && exactN > 0 {
			st.SumExact = acc.FormatES()
		}
	}
	if math.IsInf(st.Sum, 0) || math.IsNaN(st.Sum) {
		return nil, fmt.Errorf("%w: sumando la columna %q", ErrOverflow, column)
	}
	st.Mean = st.Sum / float64(len(vals))
	var sqSum float64
	for _, v := range vals {
		d := v - st.Mean
		sqSum += d * d
	}
	if math.IsInf(sqSum, 0) || math.IsNaN(sqSum) {
		return nil, fmt.Errorf("%w: varianza de la columna %q", ErrOverflow, column)
	}
	st.PopulationStdDev = math.Sqrt(sqSum / float64(len(vals)))
	if len(vals) > 1 {
		st.Variance = sqSum / float64(len(vals)-1)
		st.StdDev = math.Sqrt(st.Variance)
	}
	lo, hi := st.Q1-1.5*st.IQR, st.Q3+1.5*st.IQR
	for _, v := range vals {
		if v < lo || v > hi {
			st.Outliers++
		}
	}
	return st, nil
}

// Correlation is the result of Correlate: Pearson r, Spearman rho
// (rank correlation, robust to outliers and monotone curves) and
// the least-squares line y = Intercept + Slope*x. Warnings are in
// Spanish and meant to be relayed to the owner: small samples,
// outliers and the standing reminder that correlation is not
// causation are always called out instead of hidden.
type Correlation struct {
	XColumn, YColumn string
	N                int // complete pairs used
	Skipped          int // rows dropped (null or non-numeric on either side)
	Pearson          float64
	Spearman         float64
	Slope            float64
	Intercept        float64
	RSquared         float64
	MinX, MaxX       float64 // observed x range, for extrapolation checks
	Warnings         []string
}

// Predict evaluates the regression line at x. The second result is
// a warning when x lies outside the observed range (extrapolation),
// empty otherwise.
func (c *Correlation) Predict(x float64) (float64, string) {
	y := c.Intercept + c.Slope*x
	if x < c.MinX || x > c.MaxX {
		return y, fmt.Sprintf("extrapolación: x=%s está fuera del rango observado [%s, %s]; la recta puede no seguir valiendo ahí",
			formatNumber(x), formatNumber(c.MinX), formatNumber(c.MaxX))
	}
	return y, ""
}

// Correlate computes Pearson/Spearman correlation and linear
// regression between two numeric columns over complete pairs.
// Fewer than 3 pairs or a constant variable is an error: a number
// computed from that would be a lie with decimals.
func (t *Table) Correlate(xColumn, yColumn string) (*Correlation, error) {
	xi, err := t.ColumnIndex(xColumn)
	if err != nil {
		return nil, err
	}
	yi, err := t.ColumnIndex(yColumn)
	if err != nil {
		return nil, err
	}
	var xs, ys []float64
	skipped := 0
	for _, row := range t.Rows {
		if row[xi].Kind == KindNumber && row[yi].Kind == KindNumber {
			xs = append(xs, row[xi].Num)
			ys = append(ys, row[yi].Num)
		} else {
			skipped++
		}
	}
	if len(xs) < 3 {
		return nil, fmt.Errorf("%w: solo %d pares completos entre %q y %q (mínimo 3)",
			ErrNoData, len(xs), xColumn, yColumn)
	}
	res := &Correlation{
		XColumn: xColumn, YColumn: yColumn,
		N: len(xs), Skipped: skipped,
		MinX: xs[0], MaxX: xs[0],
	}
	var sumX, sumY float64
	for i := range xs {
		sumX += xs[i]
		sumY += ys[i]
		if xs[i] < res.MinX {
			res.MinX = xs[i]
		}
		if xs[i] > res.MaxX {
			res.MaxX = xs[i]
		}
	}
	meanX, meanY := sumX/float64(len(xs)), sumY/float64(len(ys))
	var sxx, syy, sxy float64
	for i := range xs {
		dx, dy := xs[i]-meanX, ys[i]-meanY
		sxx += dx * dx
		syy += dy * dy
		sxy += dx * dy
	}
	if sxx == 0 || syy == 0 {
		constant := xColumn
		if syy == 0 {
			constant = yColumn
		}
		return nil, fmt.Errorf("%w: la columna %q es constante", ErrNoVariance, constant)
	}
	if math.IsInf(sxx+syy+math.Abs(sxy), 0) {
		return nil, fmt.Errorf("%w: correlación entre %q y %q", ErrOverflow, xColumn, yColumn)
	}
	res.Pearson = clampUnit(sxy / math.Sqrt(sxx*syy))
	res.Slope = sxy / sxx
	res.Intercept = meanY - res.Slope*meanX
	res.RSquared = res.Pearson * res.Pearson
	res.Spearman = clampUnit(pearsonOf(ranks(xs), ranks(ys)))
	if math.IsInf(res.Slope, 0) || math.IsNaN(res.Slope) ||
		math.IsInf(res.Intercept, 0) || math.IsNaN(res.Intercept) {
		return nil, fmt.Errorf("%w: regresión entre %q y %q", ErrOverflow, xColumn, yColumn)
	}

	// Honest warnings, always attached, in relay-ready Spanish.
	if res.N < 30 {
		res.Warnings = append(res.Warnings,
			fmt.Sprintf("muestra pequeña (n=%d): la correlación es inestable y un solo dato nuevo puede cambiarla mucho", res.N))
	}
	if skipped > 0 {
		res.Warnings = append(res.Warnings,
			fmt.Sprintf("se excluyeron %d filas con datos faltantes o no numéricos", skipped))
	}
	if outliers := countOutliers(xs) + countOutliers(ys); outliers > 0 {
		res.Warnings = append(res.Warnings,
			fmt.Sprintf("hay %d valores atípicos (fuera de 1,5×IQR) que pueden arrastrar la recta; compare Pearson con Spearman", outliers))
	}
	if math.Abs(res.Pearson-res.Spearman) > 0.2 {
		res.Warnings = append(res.Warnings,
			"Pearson y Spearman difieren bastante: puede haber atípicos o una relación no lineal")
	}
	res.Warnings = append(res.Warnings,
		"correlación no implica causalidad: que dos cosas se muevan juntas no prueba que una cause la otra")
	return res, nil
}

func clampUnit(f float64) float64 {
	if f > 1 {
		return 1
	}
	if f < -1 {
		return -1
	}
	return f
}

// ranks assigns average ranks (ties share the mean rank) for Spearman.
func ranks(vals []float64) []float64 {
	idx := make([]int, len(vals))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return vals[idx[a]] < vals[idx[b]] })
	out := make([]float64, len(vals))
	for i := 0; i < len(idx); {
		j := i
		for j+1 < len(idx) && vals[idx[j+1]] == vals[idx[i]] {
			j++
		}
		avg := float64(i+j)/2 + 1
		for k := i; k <= j; k++ {
			out[idx[k]] = avg
		}
		i = j + 1
	}
	return out
}

func pearsonOf(xs, ys []float64) float64 {
	n := float64(len(xs))
	var sumX, sumY float64
	for i := range xs {
		sumX += xs[i]
		sumY += ys[i]
	}
	meanX, meanY := sumX/n, sumY/n
	var sxx, syy, sxy float64
	for i := range xs {
		dx, dy := xs[i]-meanX, ys[i]-meanY
		sxx += dx * dx
		syy += dy * dy
		sxy += dx * dy
	}
	if sxx == 0 || syy == 0 {
		return 0
	}
	return sxy / math.Sqrt(sxx*syy)
}

func countOutliers(vals []float64) int {
	sorted := append([]float64(nil), vals...)
	sort.Float64s(sorted)
	q1, q3 := Quantile(sorted, 0.25), Quantile(sorted, 0.75)
	iqr := q3 - q1
	lo, hi := q1-1.5*iqr, q3+1.5*iqr
	n := 0
	for _, v := range vals {
		if v < lo || v > hi {
			n++
		}
	}
	return n
}
