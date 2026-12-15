package tools

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

type SeriesStats struct {
	Count        int
	Sum          float64
	Mean         float64
	Median       float64
	Modes        []float64
	Min          float64
	Max          float64
	Range        float64
	PopVariance  float64
	SampVariance float64
	PopStdDev    float64
	SampStdDev   float64
	StdError     float64
	CVPercent    float64
	Q1           float64
	Q3           float64
	IQR          float64
	Outliers     []float64
}

func ComputeSeriesStats(vals []float64) (SeriesStats, error) {
	n := len(vals)
	if n == 0 {
		return SeriesStats{}, errors.New("se requiere al menos un valor numérico")
	}
	sorted := make([]float64, n)
	copy(sorted, vals)
	sort.Float64s(sorted)

	var sum float64
	freq := make(map[float64]int, n)
	maxFreq := 0
	for _, v := range sorted {
		sum += v
		freq[v]++
		if freq[v] > maxFreq {
			maxFreq = freq[v]
		}
	}

	mean := sum / float64(n)
	median := computePercentileSorted(sorted, 50)
	q1 := computePercentileSorted(sorted, 25)
	q3 := computePercentileSorted(sorted, 75)
	iqr := q3 - q1

	var modes []float64
	if maxFreq > 1 {
		for k, c := range freq {
			if c == maxFreq {
				modes = append(modes, k)
			}
		}
		sort.Float64s(modes)
	}

	var sqDiffSum float64
	for _, v := range sorted {
		d := v - mean
		sqDiffSum += d * d
	}

	popVar := sqDiffSum / float64(n)
	popStd := math.Sqrt(popVar)

	var sampVar, sampStd, stdErr float64
	if n > 1 {
		sampVar = sqDiffSum / float64(n-1)
		sampStd = math.Sqrt(sampVar)
		stdErr = sampStd / math.Sqrt(float64(n))
	}

	var cv float64
	if math.Abs(mean) > 1e-12 && n > 1 {
		cv = (sampStd / math.Abs(mean)) * 100
	}

	lowerFence := q1 - 1.5*iqr
	upperFence := q3 + 1.5*iqr
	var outliers []float64
	for _, v := range sorted {
		if v < lowerFence || v > upperFence {
			outliers = append(outliers, v)
		}
	}

	return SeriesStats{
		Count:        n,
		Sum:          sum,
		Mean:         mean,
		Median:       median,
		Modes:        modes,
		Min:          sorted[0],
		Max:          sorted[n-1],
		Range:        sorted[n-1] - sorted[0],
		PopVariance:  popVar,
		SampVariance: sampVar,
		PopStdDev:    popStd,
		SampStdDev:   sampStd,
		StdError:     stdErr,
		CVPercent:    cv,
		Q1:           q1,
		Q3:           q3,
		IQR:          iqr,
		Outliers:     outliers,
	}, nil
}

func computePercentileSorted(sorted []float64, p float64) float64 {
	n := len(sorted)
	if n == 1 || p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[n-1]
	}
	pos := (p / 100.0) * float64(n-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	frac := pos - float64(lo)
	return sorted[lo] + frac*(sorted[hi]-sorted[lo])
}

func ComputeWeightedMean(values, weights []float64) (float64, error) {
	if len(values) == 0 || len(values) != len(weights) {
		return 0, errors.New("valores y pesos deben tener la misma longitud y no estar vacíos")
	}
	var num, den float64
	for i := range values {
		if weights[i] < 0 {
			return 0, errors.New("los pesos no pueden ser negativos")
		}
		num += values[i] * weights[i]
		den += weights[i]
	}
	if den == 0 {
		return 0, errors.New("la suma de los pesos no puede ser cero")
	}
	return num / den, nil
}

func FormatSeriesStatsReport(title string, st SeriesStats) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Resultado — %s (N = %d):\n", title, st.Count)
	fmt.Fprintf(&b, "• Suma: %s | Media: %s | Mediana: %s\n", FormatFloatClean(st.Sum, 4), FormatFloatClean(st.Mean, 4), FormatFloatClean(st.Median, 4))
	fmt.Fprintf(&b, "• Mínimo: %s | Máximo: %s | Rango: %s\n", FormatFloatClean(st.Min, 4), FormatFloatClean(st.Max, 4), FormatFloatClean(st.Range, 4))
	fmt.Fprintf(&b, "• Cuartiles: Q1 = %s | Q2 = %s | Q3 = %s | IQR = %s\n",
		FormatFloatClean(st.Q1, 4), FormatFloatClean(st.Median, 4), FormatFloatClean(st.Q3, 4), FormatFloatClean(st.IQR, 4))
	if st.Count > 1 {
		fmt.Fprintf(&b, "• Desv. Estándar muestral (s): %s (varianza s² = %s | error estándar = %s)\n",
			FormatFloatClean(st.SampStdDev, 4), FormatFloatClean(st.SampVariance, 4), FormatFloatClean(st.StdError, 4))
		fmt.Fprintf(&b, "• Desv. Estándar poblacional (σ): %s (σ² = %s) | CV: %s%%\n",
			FormatFloatClean(st.PopStdDev, 4), FormatFloatClean(st.PopVariance, 4), FormatFloatClean(st.CVPercent, 2))
	}
	if len(st.Modes) > 0 {
		var ms []string
		for _, m := range st.Modes {
			ms = append(ms, FormatFloatClean(m, 4))
		}
		fmt.Fprintf(&b, "• Moda(s): %s\n", strings.Join(ms, ", "))
	} else {
		b.WriteString("• Moda: sin valores repetidos\n")
	}
	b.WriteString("• Fórmulas: μ = Σxᵢ/N | s = √[Σ(xᵢ-μ)²/(N-1)] | IQR = Q3 - Q1\n")
	if st.Count == 1 {
		b.WriteString("• Advertencia: con N=1 la desviación muestral (N-1=0) no aplica.\n")
	}
	if len(st.Outliers) > 0 {
		var os []string
		for _, o := range st.Outliers {
			os = append(os, FormatFloatClean(o, 4))
		}
		fmt.Fprintf(&b, "• Advertencia — Valores atípicos detectados (criterio 1.5×IQR): %s", strings.Join(os, ", "))
	} else {
		b.WriteString("• Advertencias: sin valores atípicos fuera de [Q1 - 1.5×IQR, Q3 + 1.5×IQR].")
	}
	return b.String()
}

var rePercentilReq = regexp.MustCompile(`(?i)percentil\s+(\d+(?:[.,]\d+)?)\s+(?:de|:)\s*(.+)`)

func RunStatsSeries(input string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(input))
	if !strings.Contains(low, "estadística") && !strings.Contains(low, "estadistica") &&
		!strings.Contains(low, "desviación") && !strings.Contains(low, "desviacion") &&
		!strings.Contains(low, "mediana") && !strings.Contains(low, "cuartil") &&
		!strings.Contains(low, "percentil") && !strings.Contains(low, "ponderado") {
		return "", false
	}

	if strings.Contains(low, "ponderado") {
		idxW := strings.Index(low, "peso")
		if idxW == -1 {
			return "Falta especificar los pesos (ejemplo: promedio ponderado: valores [4.5, 3.8] pesos [0.4, 0.6]).", true
		}
		vals := ExtractNumbers(input[:idxW])
		weights := ExtractNumbers(input[idxW:])
		wm, err := ComputeWeightedMean(vals, weights)
		if err != nil {
			return "Error en promedio ponderado: " + err.Error(), true
		}
		return fmt.Sprintf("Resultado — Promedio ponderado: %s\n• Desglose: N = %d pares valor-peso\n• Fórmula: Σ(xᵢ·wᵢ) / Σwᵢ",
			FormatFloatClean(wm, 6), len(vals)), true
	}

	if m := rePercentilReq.FindStringSubmatch(input); len(m) == 3 {
		p, err := ParseFlexibleNumber(m[1])
		if err != nil || p < 0 || p > 100 {
			return "El percentil debe estar entre 0 y 100.", true
		}
		vals := ExtractNumbers(m[2])
		if len(vals) == 0 {
			return "No encontré valores numéricos para calcular el percentil.", true
		}
		sort.Float64s(vals)
		res := computePercentileSorted(vals, p)
		return fmt.Sprintf("Resultado — Percentil %s (P%s): %s\n• Desglose: N = %d | Rango = [%s, %s]\n• Fórmula: interpolación lineal R-7 pos = (p/100)·(N-1)",
			FormatFloatClean(p, 2), FormatFloatClean(p, 2), FormatFloatClean(res, 6),
			len(vals), FormatFloatClean(vals[0], 4), FormatFloatClean(vals[len(vals)-1], 4)), true
	}

	payload := input
	if idx := strings.Index(input, ":"); idx != -1 {
		payload = input[idx+1:]
	}
	vals := ExtractNumbers(payload)
	if len(vals) == 0 {
		return "Faltan datos numéricos. Ejemplo: estadística de: 12, 15, 18, 22, 14", true
	}

	st, err := ComputeSeriesStats(vals)
	if err != nil {
		return "Error: " + err.Error(), true
	}
	return FormatSeriesStatsReport("Estadística descriptiva", st), true
}
