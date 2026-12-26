package trading

// Métricas cuantitativas puras y solo-paper (sin red, sin órdenes reales).

import (
	"fmt"
	"html"
	"math"
	"strings"
)

// KellyPaper calcula la fracción de Kelly acotada por maxFraction.
// Devuelve (0, false) ante entradas inválidas (NaN/Inf, winRate fuera de [0,1],
// avgWin <= 0, avgLoss <= 0 o maxFraction <= 0).
// Si la esperanza matemática es <= 0, devuelve (0, true).
func KellyPaper(winRate, avgWin, avgLoss float64, maxFraction float64) (float64, bool) {
	if isInvalidFloat(winRate) || isInvalidFloat(avgWin) || isInvalidFloat(avgLoss) || isInvalidFloat(maxFraction) {
		return 0, false
	}
	if winRate < 0 || winRate > 1 {
		return 0, false
	}
	if avgWin <= 0 || avgLoss <= 0 || maxFraction <= 0 {
		return 0, false
	}
	if maxFraction > 1 {
		maxFraction = 1
	}

	b := avgWin / avgLoss
	f := winRate - (1-winRate)/b
	if f <= 0 {
		return 0, true
	}
	if f > maxFraction {
		f = maxFraction
	}
	return f, true
}

// SortinoRatio calcula el ratio de Sortino usando rf como retorno objetivo (MAR).
// Usa la desviación a la baja respecto a rf sobre toda la muestra.
// Devuelve 0 si no hay datos, hay valores no finitos o la desviación a la baja es 0.
func SortinoRatio(returns []float64, rf float64) float64 {
	if len(returns) == 0 || isInvalidFloat(rf) {
		return 0
	}

	var sumExcess float64
	var sumDownSq float64
	for _, r := range returns {
		if isInvalidFloat(r) {
			return 0
		}
		excess := r - rf
		sumExcess += excess
		if excess < 0 {
			sumDownSq += excess * excess
		}
	}

	n := float64(len(returns))
	meanExcess := sumExcess / n
	downsideDev := math.Sqrt(sumDownSq / n)
	if downsideDev == 0 {
		return 0
	}
	return meanExcess / downsideDev
}

// CalmarRatio calcula annualReturn / maxDrawdown (con maxDrawdown positivo,
// por ejemplo 0.20 para un drawdown del 20%).
// Devuelve (0, false) ante entradas no finitas o maxDrawdown <= 0.
func CalmarRatio(annualReturn, maxDrawdown float64) (float64, bool) {
	if isInvalidFloat(annualReturn) || isInvalidFloat(maxDrawdown) {
		return 0, false
	}
	if maxDrawdown <= 0 {
		return 0, false
	}
	return annualReturn / maxDrawdown, true
}

// EquityCurveSVG genera un SVG autocontenido con la curva de capital paper,
// la línea de máximos acumulados y el sombreado de drawdown.
func EquityCurveSVG(equity []float64, title string) string {
	const (
		width  = 720.0
		height = 320.0
		padL   = 68.0
		padR   = 24.0
		padT   = 52.0
		padB   = 40.0
	)
	if strings.TrimSpace(title) == "" {
		title = "Curva de capital (paper)"
	}
	safeTitle := html.EscapeString(title)

	plotW := width - padL - padR
	plotH := height - padT - padB

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="%.0f" height="%.0f" role="img" aria-label="%s">`, width, height, width, height, safeTitle)
	b.WriteString("\n")
	fmt.Fprintf(&b, `  <rect x="0" y="0" width="%.0f" height="%.0f" rx="8" fill="#ffffff" stroke="#e2e8f0" stroke-width="1"/>`, width, height)
	b.WriteString("\n")
	fmt.Fprintf(&b, `  <text x="%.0f" y="26" font-family="system-ui, sans-serif" font-size="15" font-weight="600" fill="#0f172a">%s</text>`, padL, safeTitle)
	b.WriteString("\n")

	if len(equity) == 0 {
		fmt.Fprintf(&b, `  <text x="%.1f" y="%.1f" text-anchor="middle" font-family="system-ui, sans-serif" font-size="13" fill="#64748b">Sin datos de capital</text>`, width/2, height/2)
		b.WriteString("\n</svg>\n")
		return b.String()
	}

	minVal := equity[0]
	maxVal := equity[0]
	peaks := make([]float64, len(equity))
	peak := equity[0]
	maxDD := 0.0

	for i, v := range equity {
		if isInvalidFloat(v) {
			fmt.Fprintf(&b, `  <text x="%.1f" y="%.1f" text-anchor="middle" font-family="system-ui, sans-serif" font-size="13" fill="#b91c1c">Datos inválidos en la serie</text>`, width/2, height/2)
			b.WriteString("\n</svg>\n")
			return b.String()
		}
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
		if v > peak {
			peak = v
		}
		peaks[i] = peak
		if peak > 0 {
			dd := (peak - v) / peak
			if dd > maxDD {
				maxDD = dd
			}
		}
	}

	if minVal == maxVal {
		delta := math.Abs(minVal) * 0.05
		if delta == 0 {
			delta = 1
		}
		minVal -= delta
		maxVal += delta
	}
	rangeY := maxVal - minVal

	mapX := func(i int) float64 {
		if len(equity) == 1 {
			return padL + plotW/2
		}
		return padL + (float64(i)/float64(len(equity)-1))*plotW
	}
	mapY := func(v float64) float64 {
		return padT + plotH - ((v-minVal)/rangeY)*plotH
	}

	// Subtítulo con resumen numérico.
	fmt.Fprintf(&b, `  <text x="%.0f" y="42" font-family="system-ui, sans-serif" font-size="11" fill="#64748b">Inicio: %.2f · Fin: %.2f · Max DD: %.2f%%</text>`, padL, equity[0], equity[len(equity)-1], maxDD*100)
	b.WriteString("\n")

	// Grilla horizontal y etiquetas del eje Y.
	const ticks = 4
	for t := 0; t <= ticks; t++ {
		val := minVal + (float64(t)/float64(ticks))*rangeY
		y := mapY(val)
		fmt.Fprintf(&b, `  <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#f1f5f9" stroke-width="1"/>`, padL, y, width-padR, y)
		b.WriteString("\n")
		fmt.Fprintf(&b, `  <text x="%.1f" y="%.1f" text-anchor="end" font-family="system-ui, sans-serif" font-size="10" fill="#64748b">%.2f</text>`, padL-8, y+3, val)
		b.WriteString("\n")
	}

	// Ejes principales.
	fmt.Fprintf(&b, `  <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#cbd5e1" stroke-width="1"/>`, padL, padT, padL, padT+plotH)
	b.WriteString("\n")
	fmt.Fprintf(&b, `  <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#cbd5e1" stroke-width="1"/>`, padL, padT+plotH, width-padR, padT+plotH)
	b.WriteString("\n")

	if len(equity) > 1 {
		// Área de drawdown entre el máximo acumulado (ida) y la curva de capital (vuelta).
		var ddPts strings.Builder
		for i := range equity {
			if i > 0 {
				ddPts.WriteByte(' ')
			}
			fmt.Fprintf(&ddPts, "%.1f,%.1f", mapX(i), mapY(peaks[i]))
		}
		for i := len(equity) - 1; i >= 0; i-- {
			fmt.Fprintf(&ddPts, " %.1f,%.1f", mapX(i), mapY(equity[i]))
		}
		fmt.Fprintf(&b, `  <polygon class="drawdown-area" points="%s" fill="#ef4444" fill-opacity="0.18"/>`, ddPts.String())
		b.WriteString("\n")

		// Línea de máximos acumulados.
		var peakPts strings.Builder
		for i, p := range peaks {
			if i > 0 {
				peakPts.WriteByte(' ')
			}
			fmt.Fprintf(&peakPts, "%.1f,%.1f", mapX(i), mapY(p))
		}
		fmt.Fprintf(&b, `  <polyline class="peak-line" points="%s" fill="none" stroke="#94a3b8" stroke-width="1" stroke-dasharray="4,4"/>`, peakPts.String())
		b.WriteString("\n")

		// Curva de capital.
		var eqPts strings.Builder
		for i, v := range equity {
			if i > 0 {
				eqPts.WriteByte(' ')
			}
			fmt.Fprintf(&eqPts, "%.1f,%.1f", mapX(i), mapY(v))
		}
		fmt.Fprintf(&b, `  <polyline class="equity-line" points="%s" fill="none" stroke="#0f766e" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"/>`, eqPts.String())
		b.WriteString("\n")
	} else {
		cx := mapX(0)
		cy := mapY(equity[0])
		fmt.Fprintf(&b, `  <circle class="equity-point" cx="%.1f" cy="%.1f" r="4" fill="#0f766e"/>`, cx, cy)
		b.WriteString("\n")
	}

	// Etiquetas del eje X.
	fmt.Fprintf(&b, `  <text x="%.1f" y="%.1f" text-anchor="start" font-family="system-ui, sans-serif" font-size="10" fill="#64748b">0</text>`, padL, height-18)
	b.WriteString("\n")
	if len(equity) > 1 {
		fmt.Fprintf(&b, `  <text x="%.1f" y="%.1f" text-anchor="end" font-family="system-ui, sans-serif" font-size="10" fill="#64748b">%d</text>`, width-padR, height-18, len(equity)-1)
		b.WriteString("\n")
	}

	b.WriteString("</svg>\n")
	return b.String()
}

func isInvalidFloat(v float64) bool {
	return math.IsNaN(v) || math.IsInf(v, 0)
}
