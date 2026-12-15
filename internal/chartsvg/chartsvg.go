// Package chartsvg renders bar, line and histogram charts as
// standalone SVG strings using only the Go standard library — no
// JavaScript, no external references, deterministic output, so the
// result can be dropped into an HTML page, a report or a file as-is.
//
// Safety is the design centre: every caller-supplied string (title,
// labels, series names) is XML-escaped, colours are accepted only as
// #rgb/#rrggbb/#rrggbbaa hex (anything else falls back to the
// palette, so a colour can never break out of its attribute), NaN
// and ±Inf values are rejected, dimensions are clamped and point
// counts are capped. Numbers in text use the Colombian decimal comma;
// numbers in attributes always use a dot, as SVG requires.
package chartsvg

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Errors returned by this package. Wrap-check with errors.Is.
var (
	ErrNoData       = errors.New("chartsvg: sin datos para graficar")
	ErrMismatch     = errors.New("chartsvg: etiquetas y valores no coinciden en cantidad")
	ErrInvalidValue = errors.New("chartsvg: valor no finito (NaN o infinito)")
	ErrTooMany      = errors.New("chartsvg: demasiados puntos para un gráfico legible")
)

// Caps: beyond these a chart is a smear, not information.
const (
	MaxBars    = 500
	MaxPoints  = 2000 // per line series
	MaxSeries  = 12
	MaxSamples = 100000 // histogram input
)

// Options customises a chart. Zero values take defaults:
// 800×480, palette colours, gridlines on, value labels on bars and
// histograms when they fit (≤30 bars) unless HideValues is set.
type Options struct {
	Width      int    // clamped to [240, 4000]
	Height     int    // clamped to [180, 3000]
	Title      string // escaped; also the SVG <title> for screen readers
	XLabel     string
	YLabel     string
	Color      string // single-series colour, #hex only (else palette)
	Background string // #hex only; "" = transparent
	HideValues bool   // suppress value labels on bars/histogram
	HideGrid   bool   // suppress horizontal gridlines
}

// Series is one line in a line chart.
type Series struct {
	Name   string
	Values []float64
	Color  string // #hex only; "" or invalid = next palette colour
}

// Bin is one histogram bucket: [Lo, Hi) except the last, which also
// includes Hi.
type Bin struct {
	Lo    float64
	Hi    float64
	Count int
}

var palette = []string{
	"#2563eb", "#dc2626", "#059669", "#d97706",
	"#7c3aed", "#0891b2", "#db2777", "#65a30d",
}

var hexColorRe = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)

// safeColor returns c when it is a plain hex colour, else fallback.
// This is what makes colour injection impossible: nothing with
// quotes, semicolons or url(...) ever reaches an attribute.
func safeColor(c, fallback string) string {
	if hexColorRe.MatchString(strings.TrimSpace(c)) {
		return strings.TrimSpace(c)
	}
	return fallback
}

func (o Options) size() (int, int) {
	w, h := o.Width, o.Height
	if w == 0 {
		w = 800
	}
	if h == 0 {
		h = 480
	}
	return clampInt(w, 240, 4000), clampInt(h, 180, 3000)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func checkValues(values []float64) error {
	for i, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("%w: posición %d", ErrInvalidValue, i+1)
		}
	}
	return nil
}

// Bar renders a vertical bar chart. Negative values hang below the
// zero baseline, which is always inside the domain.
func Bar(labels []string, values []float64, opts Options) (string, error) {
	if len(values) == 0 {
		return "", ErrNoData
	}
	if len(labels) != len(values) {
		return "", fmt.Errorf("%w: %d etiquetas y %d valores", ErrMismatch, len(labels), len(values))
	}
	if len(values) > MaxBars {
		return "", fmt.Errorf("%w: %d barras (máximo %d)", ErrTooMany, len(values), MaxBars)
	}
	if err := checkValues(values); err != nil {
		return "", err
	}
	color := safeColor(opts.Color, palette[0])
	bars := make([]barSpec, len(values))
	for i, v := range values {
		bars[i] = barSpec{label: labels[i], value: v, color: color}
	}
	return renderBars(bars, opts), nil
}

type barSpec struct {
	label string
	value float64
	color string
}

func renderBars(bars []barSpec, opts Options) string {
	c := newCanvas(opts)
	lo, hi := 0.0, 0.0
	for _, b := range bars {
		lo = math.Min(lo, b.value)
		hi = math.Max(hi, b.value)
	}
	c.setDomain(lo, hi)
	c.axes(opts)

	slot := c.plotW / float64(len(bars))
	barW := math.Min(slot*0.62, 90)
	if barW < 1 {
		barW = 1
	}
	zeroY := c.y(0)
	showValues := !opts.HideValues && len(bars) <= 30
	for i, b := range bars {
		x := c.left + slot*float64(i) + (slot-barW)/2
		yv := c.y(b.value)
		top, height := math.Min(yv, zeroY), math.Abs(zeroY-yv)
		if height < 0.5 && b.value != 0 {
			height = 0.5 // a nonzero bar must stay visible
		}
		fmt.Fprintf(&c.sb, `<rect x="%s" y="%s" width="%s" height="%s" fill="%s"><title>%s: %s</title></rect>`,
			num(x), num(top), num(barW), num(height), b.color, esc(b.label), esc(formatValue(b.value)))
		if showValues {
			vy := top - 4
			if b.value < 0 {
				vy = top + height + 13
			}
			fmt.Fprintf(&c.sb, `<text x="%s" y="%s" text-anchor="middle" font-size="11" fill="#374151">%s</text>`,
				num(x+barW/2), num(vy), esc(formatValue(b.value)))
		}
		c.xTickLabel(x+slot/2, b.label, len(bars))
	}
	c.finish(opts)
	return c.sb.String()
}

// Line renders a single-series line chart. labels may be empty (the
// x axis then shows 1..n) or must match values in length. Unlike
// bars, the y domain hugs the data (padded), it is not forced to 0.
func Line(labels []string, values []float64, opts Options) (string, error) {
	name := opts.YLabel
	return Lines(labels, []Series{{Name: name, Values: values, Color: opts.Color}}, opts)
}

// Lines renders a multi-series line chart with a legend when there
// is more than one series (or the single series is named and a title
// leaves room). All series must share the same length.
func Lines(labels []string, series []Series, opts Options) (string, error) {
	if len(series) == 0 {
		return "", ErrNoData
	}
	if len(series) > MaxSeries {
		return "", fmt.Errorf("%w: %d series (máximo %d)", ErrTooMany, len(series), MaxSeries)
	}
	n := len(series[0].Values)
	if n == 0 {
		return "", ErrNoData
	}
	if n > MaxPoints {
		return "", fmt.Errorf("%w: %d puntos por serie (máximo %d)", ErrTooMany, n, MaxPoints)
	}
	if len(labels) != 0 && len(labels) != n {
		return "", fmt.Errorf("%w: %d etiquetas y %d puntos", ErrMismatch, len(labels), n)
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, s := range series {
		if len(s.Values) != n {
			return "", fmt.Errorf("%w: la serie %q tiene %d puntos y se esperaban %d", ErrMismatch, s.Name, len(s.Values), n)
		}
		if err := checkValues(s.Values); err != nil {
			return "", err
		}
		for _, v := range s.Values {
			lo = math.Min(lo, v)
			hi = math.Max(hi, v)
		}
	}
	if len(labels) == 0 {
		labels = make([]string, n)
		for i := range labels {
			labels[i] = strconv.Itoa(i + 1)
		}
	}

	c := newCanvas(opts)
	// Pad the domain so the line does not kiss the frame; a flat
	// series gets a unit span around its value.
	if lo == hi {
		lo, hi = lo-1, hi+1
	} else {
		pad := (hi - lo) * 0.08
		lo, hi = lo-pad, hi+pad
	}
	c.setDomain(lo, hi)
	c.axes(opts)

	xAt := func(i int) float64 {
		if n == 1 {
			return c.left + c.plotW/2
		}
		return c.left + c.plotW*float64(i)/float64(n-1)
	}
	// X tick labels: thin them out so they never overlap into mush.
	step := 1
	for n/step > 12 {
		step++
	}
	for i := 0; i < n; i += step {
		c.xTickLabel(xAt(i), labels[i], 12)
	}
	if n > 1 && (n-1)%step != 0 {
		c.xTickLabel(xAt(n-1), labels[n-1], 12)
	}

	for si, s := range series {
		color := safeColor(s.Color, palette[si%len(palette)])
		var pts strings.Builder
		for i, v := range s.Values {
			if i > 0 {
				pts.WriteByte(' ')
			}
			fmt.Fprintf(&pts, "%s,%s", num(xAt(i)), num(c.y(v)))
		}
		if n > 1 {
			fmt.Fprintf(&c.sb, `<polyline fill="none" stroke="%s" stroke-width="2.5" stroke-linejoin="round" stroke-linecap="round" points="%s"/>`,
				color, pts.String())
		}
		if n <= 60 {
			for i, v := range s.Values {
				fmt.Fprintf(&c.sb, `<circle cx="%s" cy="%s" r="3.5" fill="%s"><title>%s: %s</title></circle>`,
					num(xAt(i)), num(c.y(v)), color, esc(labels[i]), esc(formatValue(v)))
			}
		}
	}
	if len(series) > 1 {
		c.legend(series)
	}
	c.finish(opts)
	return c.sb.String(), nil
}

// HistogramBins buckets values into bins equal-width buckets. bins
// <= 0 picks sqrt(n) clamped to [5, 30]. Constant input yields one
// bucket. Exported so callers can reuse the numbers behind the SVG.
func HistogramBins(values []float64, bins int) ([]Bin, error) {
	if len(values) == 0 {
		return nil, ErrNoData
	}
	if len(values) > MaxSamples {
		return nil, fmt.Errorf("%w: %d valores (máximo %d)", ErrTooMany, len(values), MaxSamples)
	}
	if err := checkValues(values); err != nil {
		return nil, err
	}
	lo, hi := values[0], values[0]
	for _, v := range values {
		lo = math.Min(lo, v)
		hi = math.Max(hi, v)
	}
	if lo == hi {
		return []Bin{{Lo: lo, Hi: hi, Count: len(values)}}, nil
	}
	if bins <= 0 {
		bins = int(math.Sqrt(float64(len(values))) + 0.5)
		bins = clampInt(bins, 5, 30)
	}
	bins = clampInt(bins, 1, 200)
	width := (hi - lo) / float64(bins)
	out := make([]Bin, bins)
	for i := range out {
		out[i].Lo = lo + width*float64(i)
		out[i].Hi = lo + width*float64(i+1)
	}
	for _, v := range values {
		idx := int((v - lo) / width)
		if idx >= bins {
			idx = bins - 1 // the maximum falls in the last bucket
		}
		out[idx].Count++
	}
	return out, nil
}

// Histogram renders the distribution of values as bars labelled by
// bucket range, counts on the y axis.
func Histogram(values []float64, bins int, opts Options) (string, error) {
	buckets, err := HistogramBins(values, bins)
	if err != nil {
		return "", err
	}
	color := safeColor(opts.Color, palette[2])
	specs := make([]barSpec, len(buckets))
	for i, b := range buckets {
		label := formatValue(b.Lo) + "–" + formatValue(b.Hi)
		if b.Lo == b.Hi {
			label = formatValue(b.Lo)
		}
		specs[i] = barSpec{label: label, value: float64(b.Count), color: color}
	}
	if opts.YLabel == "" {
		opts.YLabel = "Frecuencia"
	}
	return renderBars(specs, opts), nil
}

// --- canvas ----------------------------------------------------------

type canvas struct {
	sb           strings.Builder
	w, h         int
	left, top    float64
	plotW, plotH float64
	domLo, domHi float64
	ticks        []float64
}

func newCanvas(opts Options) *canvas {
	w, h := opts.size()
	c := &canvas{w: w, h: h}
	c.left = 68
	c.top = 24
	if opts.Title != "" {
		c.top = 48
	}
	right := 20.0
	bottom := 44.0
	if opts.XLabel != "" {
		bottom = 64
	}
	c.plotW = float64(w) - c.left - right
	c.plotH = float64(h) - c.top - bottom

	fmt.Fprintf(&c.sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" font-family="system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif">`,
		w, h, w, h)
	if opts.Title != "" {
		fmt.Fprintf(&c.sb, `<title>%s</title>`, esc(opts.Title))
	}
	if bg := safeColor(opts.Background, ""); bg != "" {
		fmt.Fprintf(&c.sb, `<rect x="0" y="0" width="%d" height="%d" fill="%s"/>`, w, h, bg)
	}
	if opts.Title != "" {
		fmt.Fprintf(&c.sb, `<text x="%s" y="28" text-anchor="middle" font-size="16" font-weight="600" fill="#111827">%s</text>`,
			num(float64(w)/2), esc(opts.Title))
	}
	return c
}

// setDomain fixes the y domain on nice tick boundaries.
func (c *canvas) setDomain(lo, hi float64) {
	if lo == hi {
		lo, hi = lo-1, hi+1
	}
	step := niceStep((hi - lo) / 5)
	c.domLo = math.Floor(lo/step) * step
	c.domHi = math.Ceil(hi/step) * step
	if c.domLo == c.domHi {
		c.domHi = c.domLo + step
	}
	c.ticks = nil
	// Bounded loop: step is chosen so there are ~5-7 ticks, but a
	// pathological domain must never spin.
	for v := c.domLo; v <= c.domHi+step*0.001 && len(c.ticks) < 20; v += step {
		c.ticks = append(c.ticks, v)
	}
}

// niceStep rounds a raw step to 1/2/5 × 10^n.
func niceStep(raw float64) float64 {
	if raw <= 0 || math.IsNaN(raw) || math.IsInf(raw, 0) {
		return 1
	}
	pow := math.Pow(10, math.Floor(math.Log10(raw)))
	switch r := raw / pow; {
	case r <= 1:
		return pow
	case r <= 2:
		return 2 * pow
	case r <= 5:
		return 5 * pow
	default:
		return 10 * pow
	}
}

func (c *canvas) y(v float64) float64 {
	return c.top + c.plotH*(c.domHi-v)/(c.domHi-c.domLo)
}

// axes draws gridlines, y tick labels, the axis lines, the zero line
// when the domain crosses it, and the axis titles.
func (c *canvas) axes(opts Options) {
	for _, t := range c.ticks {
		y := c.y(t)
		if !opts.HideGrid {
			fmt.Fprintf(&c.sb, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#e5e7eb" stroke-width="1"/>`,
				num(c.left), num(y), num(c.left+c.plotW), num(y))
		}
		fmt.Fprintf(&c.sb, `<text x="%s" y="%s" text-anchor="end" font-size="11" fill="#6b7280">%s</text>`,
			num(c.left-8), num(y+4), esc(formatValue(t)))
	}
	axisY := c.top + c.plotH
	fmt.Fprintf(&c.sb, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#9ca3af" stroke-width="1"/>`,
		num(c.left), num(c.top), num(c.left), num(axisY))
	fmt.Fprintf(&c.sb, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#9ca3af" stroke-width="1"/>`,
		num(c.left), num(axisY), num(c.left+c.plotW), num(axisY))
	if c.domLo < 0 && c.domHi > 0 {
		zy := c.y(0)
		fmt.Fprintf(&c.sb, `<line x1="%s" y1="%s" x2="%s" y2="%s" stroke="#6b7280" stroke-width="1"/>`,
			num(c.left), num(zy), num(c.left+c.plotW), num(zy))
	}
	if opts.YLabel != "" {
		fmt.Fprintf(&c.sb, `<text x="18" y="%s" text-anchor="middle" font-size="12" fill="#374151" transform="rotate(-90 18 %s)">%s</text>`,
			num(c.top+c.plotH/2), num(c.top+c.plotH/2), esc(opts.YLabel))
	}
	if opts.XLabel != "" {
		fmt.Fprintf(&c.sb, `<text x="%s" y="%s" text-anchor="middle" font-size="12" fill="#374151">%s</text>`,
			num(c.left+c.plotW/2), num(float64(c.h)-8), esc(opts.XLabel))
	}
}

// xTickLabel draws one x label under the axis, rotated when there
// are many labels or the label is long, truncated so a hostile label
// cannot stretch the layout (full text stays in the bar tooltip).
func (c *canvas) xTickLabel(x float64, label string, count int) {
	y := c.top + c.plotH + 16
	display := label
	if r := []rune(display); len(r) > 28 {
		display = string(r[:27]) + "…"
	}
	if count > 8 || len([]rune(display)) > 12 {
		fmt.Fprintf(&c.sb, `<text x="%s" y="%s" text-anchor="end" font-size="11" fill="#374151" transform="rotate(-35 %s %s)">%s</text>`,
			num(x), num(y), num(x), num(y), esc(display))
	} else {
		fmt.Fprintf(&c.sb, `<text x="%s" y="%s" text-anchor="middle" font-size="11" fill="#374151">%s</text>`,
			num(x), num(y), esc(display))
	}
}

func (c *canvas) legend(series []Series) {
	x := c.left + 8
	y := c.top + 6
	for i, s := range series {
		name := s.Name
		if name == "" {
			name = fmt.Sprintf("Serie %d", i+1)
		}
		color := safeColor(s.Color, palette[i%len(palette)])
		fmt.Fprintf(&c.sb, `<rect x="%s" y="%s" width="12" height="12" fill="%s"/>`, num(x), num(y), color)
		fmt.Fprintf(&c.sb, `<text x="%s" y="%s" font-size="11" fill="#374151">%s</text>`,
			num(x+16), num(y+10), esc(name))
		// Rough text width estimate; wraps to a second column when
		// the legend would run past the plot.
		x += 28 + float64(len([]rune(name)))*6.5
		if x > c.left+c.plotW-80 {
			x = c.left + 8
			y += 18
		}
	}
}

func (c *canvas) finish(opts Options) {
	c.sb.WriteString("</svg>")
}

// esc XML-escapes caller text. Every label, title and series name
// passes through here; there is no other way text reaches the SVG.
func esc(s string) string {
	return strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	).Replace(s)
}

// num formats an SVG attribute number (dot decimals, trimmed).
func num(v float64) string {
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" || s == "" {
		s = "0"
	}
	return s
}

// formatValue renders a number for human eyes, Colombian style:
// thousands grouped with '.', decimals with ',' ("1.234,5").
func formatValue(v float64) string {
	if v == 0 {
		return "0"
	}
	// Round away float dust (tick arithmetic: 0.30000000004) while
	// keeping real decimals at any magnitude (1234.5 stays 1234.5).
	v = math.Round(v*10000) / 10000
	s := strconv.FormatFloat(v, 'f', -1, 64)
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	intPart, frac := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, frac = s[:i], ","+s[i+1:]
	}
	var out []byte
	for i, d := range []byte(intPart) {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, d)
	}
	return sign + string(out) + frac
}
