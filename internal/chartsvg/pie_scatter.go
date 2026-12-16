package chartsvg

import (
	"fmt"
	"math"
	"strings"
)

// Pie renders a pie chart with a legend showing each slice's share.
// Negative values and a zero total are rejected: a slice cannot be
// less than nothing, and shares of nothing are meaningless.
func Pie(labels []string, values []float64, opts Options) (string, error) {
	if len(values) == 0 {
		return "", ErrNoData
	}
	if len(labels) != len(values) {
		return "", fmt.Errorf("%w: %d etiquetas y %d valores", ErrMismatch, len(labels), len(values))
	}
	if len(values) > 60 {
		return "", fmt.Errorf("%w: %d porciones (máximo 60)", ErrTooMany, len(values))
	}
	if err := checkValues(values); err != nil {
		return "", err
	}
	total := 0.0
	for _, v := range values {
		if v < 0 {
			return "", fmt.Errorf("%w: porción negativa %s", ErrInvalidValue, formatValue(v))
		}
		total += v
	}
	if total == 0 {
		return "", ErrNoData
	}
	w, h := opts.size()
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" font-family="system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif">`, w, h, w, h)
	if opts.Title != "" {
		fmt.Fprintf(&sb, `<title>%s</title><text x="%s" y="28" text-anchor="middle" font-size="16" font-weight="600" fill="#111827">%s</text>`,
			esc(opts.Title), num(float64(w)/2), esc(opts.Title))
	}
	if bg := safeColor(opts.Background, ""); bg != "" {
		fmt.Fprintf(&sb, `<rect x="0" y="0" width="%d" height="%d" fill="%s"/>`, w, h, bg)
	}
	top := 24.0
	if opts.Title != "" {
		top = 48
	}
	cx, cy := float64(w)*0.30, top+(float64(h)-top-16)/2
	r := math.Min(float64(w)*0.26, (float64(h)-top-32)/2)
	if r < 30 {
		r = 30
	}
	angle := -math.Pi / 2
	nonzero := 0
	for _, v := range values {
		if v > 0 {
			nonzero++
		}
	}
	for i, v := range values {
		color := palette[i%len(palette)]
		if i == 0 {
			color = safeColor(opts.Color, color)
		}
		pct := v / total * 100
		if v > 0 {
			if nonzero == 1 {
				fmt.Fprintf(&sb, `<circle cx="%s" cy="%s" r="%s" fill="%s"><title>%s: %s (%s%%)</title></circle>`,
					num(cx), num(cy), num(r), color, esc(labels[i]), esc(formatValue(v)), esc(formatValue(pct)))
			} else {
				a0 := angle
				angle += v / total * 2 * math.Pi
				x0, y0 := cx+r*math.Cos(a0), cy+r*math.Sin(a0)
				x1, y1 := cx+r*math.Cos(angle), cy+r*math.Sin(angle)
				large := 0
				if v/total > 0.5 {
					large = 1
				}
				fmt.Fprintf(&sb, `<path d="M %s %s L %s %s A %s %s 0 %d 1 %s %s Z" fill="%s" stroke="#ffffff" stroke-width="1.5"><title>%s: %s (%s%%)</title></path>`,
					num(cx), num(cy), num(x0), num(y0), num(r), num(r), large, num(x1), num(y1), color,
					esc(labels[i]), esc(formatValue(v)), esc(formatValue(pct)))
			}
		}
		ly := top + 14 + float64(i)*22
		if ly < float64(h)-6 {
			lx := cx + r + 28
			fmt.Fprintf(&sb, `<rect x="%s" y="%s" width="12" height="12" fill="%s"/>`, num(lx), num(ly-10), color)
			fmt.Fprintf(&sb, `<text x="%s" y="%s" font-size="12" fill="#374151">%s: %s (%s%%)</text>`,
				num(lx+18), num(ly), esc(labels[i]), esc(formatValue(v)), esc(formatValue(pct)))
		}
	}
	sb.WriteString("</svg>")
	return sb.String(), nil
}

// Point is one (x, y) observation for a scatter chart.
type Point struct{ X, Y float64 }

// LinearRegression returns least-squares slope, intercept and the
// Pearson correlation r. ok is false with fewer than 2 points or
// zero variance in x (a vertical cloud has no slope).
func LinearRegression(points []Point) (slope, intercept, r float64, ok bool) {
	n := float64(len(points))
	if len(points) < 2 {
		return 0, 0, 0, false
	}
	var sx, sy float64
	for _, p := range points {
		sx += p.X
		sy += p.Y
	}
	mx, my := sx/n, sy/n
	var sxy, sxx, syy float64
	for _, p := range points {
		dx, dy := p.X-mx, p.Y-my
		sxy += dx * dy
		sxx += dx * dx
		syy += dy * dy
	}
	if sxx == 0 {
		return 0, 0, 0, false
	}
	slope = sxy / sxx
	intercept = my - slope*mx
	if syy > 0 {
		r = sxy / math.Sqrt(sxx*syy)
	}
	return slope, intercept, r, true
}

// Scatter renders (x, y) points with numeric axes on both sides.
// With trend=true it overlays the least-squares line when one exists.
func Scatter(points []Point, opts Options, trend bool) (string, error) {
	if len(points) == 0 {
		return "", ErrNoData
	}
	if len(points) > MaxPoints {
		return "", fmt.Errorf("%w: %d puntos (máximo %d)", ErrTooMany, len(points), MaxPoints)
	}
	xs := make([]float64, len(points))
	ys := make([]float64, len(points))
	for i, p := range points {
		xs[i], ys[i] = p.X, p.Y
	}
	if err := checkValues(xs); err != nil {
		return "", err
	}
	if err := checkValues(ys); err != nil {
		return "", err
	}
	xLo, xHi := domain(xs)
	yLo, yHi := domain(ys)
	w, h := opts.size()
	left, top := 68.0, 24.0
	if opts.Title != "" {
		top = 48
	}
	plotW := float64(w) - left - 20
	plotH := float64(h) - top - 44
	if opts.XLabel != "" {
		plotH -= 20
	}
	px := func(v float64) float64 { return left + plotW*(v-xLo)/(xHi-xLo) }
	py := func(v float64) float64 { return top + plotH*(yHi-v)/(yHi-yLo) }

	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" font-family="system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif">`, w, h, w, h)
	if opts.Title != "" {
		fmt.Fprintf(&sb, `<title>%s</title><text x="%s" y="28" text-anchor="middle" font-size="16" font-weight="600" fill="#111827">%s</text>`,
			esc(opts.Title), num(float64(w)/2), esc(opts.Title))
	}
	if bg := safeColor(opts.Background, ""); bg != "" {
		fmt.Fprintf(&sb, `<rect x="0" y="0" width="%d" height="%d" fill="%s"/>`, w, h, bg)
	}
	for _, t := range ticks(yLo, yHi) {
		y := py(t)
		if !opts.HideGrid {
			fmt.Fprintf(&sb, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#e5e7eb"/>`, num(left), num(y), num(left+plotW), num(y))
		}
		fmt.Fprintf(&sb, `<text x="%s" y="%s" text-anchor="end" font-size="11" fill="#6b7280">%s</text>`, num(left-8), num(y+4), esc(formatValue(t)))
	}
	for _, t := range ticks(xLo, xHi) {
		fmt.Fprintf(&sb, `<text x="%s" y="%s" text-anchor="middle" font-size="11" fill="#6b7280">%s</text>`,
			num(px(t)), num(top+plotH+16), esc(formatValue(t)))
	}
	fmt.Fprintf(&sb, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#9ca3af"/><line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#9ca3af"/>`,
		num(left), num(top), num(left), num(top+plotH), num(left), num(top+plotH), num(left+plotW), num(top+plotH))
	if trend {
		if slope, intercept, _, ok := LinearRegression(points); ok {
			y0 := math.Max(yLo, math.Min(yHi, slope*xLo+intercept))
			y1 := math.Max(yLo, math.Min(yHi, slope*xHi+intercept))
			fmt.Fprintf(&sb, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="%s" stroke-width="2" stroke-dasharray="6 4"/>`,
				num(px(xLo)), num(py(y0)), num(px(xHi)), num(py(y1)), palette[1])
		}
	}
	color := safeColor(opts.Color, palette[0])
	for _, p := range points {
		fmt.Fprintf(&sb, `<circle cx="%s" cy="%s" r="4" fill="%s" fill-opacity="0.75"><title>(%s, %s)</title></circle>`,
			num(px(p.X)), num(py(p.Y)), color, esc(formatValue(p.X)), esc(formatValue(p.Y)))
	}
	if opts.YLabel != "" {
		fmt.Fprintf(&sb, `<text x="18" y="%s" text-anchor="middle" font-size="12" fill="#374151" transform="rotate(-90 18 %s)">%s</text>`,
			num(top+plotH/2), num(top+plotH/2), esc(opts.YLabel))
	}
	if opts.XLabel != "" {
		fmt.Fprintf(&sb, `<text x="%s" y="%s" text-anchor="middle" font-size="12" fill="#374151">%s</text>`,
			num(left+plotW/2), num(float64(h)-8), esc(opts.XLabel))
	}
	sb.WriteString("</svg>")
	return sb.String(), nil
}

// domain pads a value range onto nice tick boundaries.
func domain(values []float64) (float64, float64) {
	lo, hi := values[0], values[0]
	for _, v := range values {
		lo = math.Min(lo, v)
		hi = math.Max(hi, v)
	}
	if lo == hi {
		lo, hi = lo-1, hi+1
	} else {
		pad := (hi - lo) * 0.08
		lo, hi = lo-pad, hi+pad
	}
	step := niceStep((hi - lo) / 5)
	return math.Floor(lo/step) * step, math.Ceil(hi/step) * step
}

func ticks(lo, hi float64) []float64 {
	step := niceStep((hi - lo) / 5)
	var out []float64
	for v := lo; v <= hi+step*0.001 && len(out) < 20; v += step {
		out = append(out, v)
	}
	return out
}
