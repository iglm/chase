package chartsvg

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func TestBarBasicAndEscaping(t *testing.T) {
	svg, err := Bar(
		[]string{"<script>alert(1)</script>", "Plátano & café", "Yuca"},
		[]float64{10, 25.5, 7},
		Options{Title: `Producción "2026"`, YLabel: "Toneladas"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(svg, "<script>") {
		t.Fatal("label was not escaped")
	}
	if !strings.Contains(svg, "&lt;script&gt;") || !strings.Contains(svg, "Plátano &amp; café") {
		t.Fatalf("escaped labels missing:\n%s", svg)
	}
	if !strings.Contains(svg, "&quot;2026&quot;") {
		t.Fatal("title not escaped")
	}
	if n := strings.Count(svg, "<rect"); n != 3 {
		t.Fatalf("rects=%d, want 3", n)
	}
	if !strings.HasPrefix(svg, "<svg ") || !strings.HasSuffix(svg, "</svg>") {
		t.Fatal("not a standalone svg")
	}
	if strings.Contains(svg, "http://") && !strings.Contains(svg, `xmlns="http://www.w3.org/2000/svg"`) {
		t.Fatal("unexpected external reference")
	}
	// Value labels on by default for few bars, decimal comma.
	if !strings.Contains(svg, "25,5") {
		t.Fatal("value label with decimal comma missing")
	}
}

func TestBarNegativeAndColorInjection(t *testing.T) {
	svg, err := Bar([]string{"A", "B"}, []float64{-5, 10},
		Options{Color: `red" onload="alert(1)`, Background: "url(evil)"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(svg, "onload") || strings.Contains(svg, "url(evil)") {
		t.Fatal("colour injection reached the SVG")
	}
	if !strings.Contains(svg, palette[0]) {
		t.Fatal("invalid colour must fall back to palette")
	}
	// A valid hex colour is honoured.
	svg, err = Bar([]string{"A"}, []float64{3}, Options{Color: "#0a5c2e"})
	if err != nil || !strings.Contains(svg, "#0a5c2e") {
		t.Fatalf("valid colour not honoured: %v", err)
	}
}

func TestBarErrors(t *testing.T) {
	if _, err := Bar(nil, nil, Options{}); !errors.Is(err, ErrNoData) {
		t.Fatalf("err=%v", err)
	}
	if _, err := Bar([]string{"a"}, []float64{1, 2}, Options{}); !errors.Is(err, ErrMismatch) {
		t.Fatalf("err=%v", err)
	}
	if _, err := Bar([]string{"a"}, []float64{math.NaN()}, Options{}); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("err=%v", err)
	}
	if _, err := Bar([]string{"a"}, []float64{math.Inf(1)}, Options{}); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("err=%v", err)
	}
	labels := make([]string, MaxBars+1)
	values := make([]float64, MaxBars+1)
	if _, err := Bar(labels, values, Options{}); !errors.Is(err, ErrTooMany) {
		t.Fatalf("err=%v", err)
	}
}

func TestLineAndLines(t *testing.T) {
	svg, err := Line([]string{"ene", "feb", "mar"}, []float64{1, 4, 2},
		Options{Title: "Lluvia", YLabel: "mm"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(svg, "<polyline") || strings.Count(svg, "<circle") != 3 {
		t.Fatalf("line svg missing polyline/points:\n%s", svg)
	}

	svg, err = Lines(nil, []Series{
		{Name: "Café <b>", Values: []float64{1, 2, 3}},
		{Name: "Plátano", Values: []float64{3, 2, 1}, Color: "#123456"},
	}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(svg, "<polyline") != 2 {
		t.Fatal("want 2 polylines")
	}
	if !strings.Contains(svg, "Café &lt;b&gt;") || !strings.Contains(svg, "#123456") {
		t.Fatal("legend escaping/colour wrong")
	}
	// Flat series and single point must not divide by zero.
	if _, err := Line(nil, []float64{5, 5, 5}, Options{}); err != nil {
		t.Fatal(err)
	}
	if svg, err := Line(nil, []float64{5}, Options{}); err != nil || !strings.Contains(svg, "<circle") {
		t.Fatalf("single point: %v", err)
	}
	if _, err := Lines(nil, []Series{{Values: []float64{1}}, {Values: []float64{1, 2}}}, Options{}); !errors.Is(err, ErrMismatch) {
		t.Fatalf("err=%v", err)
	}
}

func TestHistogramBinsAndSVG(t *testing.T) {
	values := []float64{1, 1.5, 2, 2.5, 3, 3.5, 4, 9, 9.5, 10}
	bins, err := HistogramBins(values, 5)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, b := range bins {
		total += b.Count
	}
	if total != len(values) || len(bins) != 5 {
		t.Fatalf("bins=%+v total=%d", bins, total)
	}
	if bins[4].Count != 3 { // 9, 9.5 and the max 10 in the last bucket
		t.Fatalf("last bin=%+v", bins[4])
	}
	svg, err := Histogram(values, 5, Options{Title: "Distribución"})
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(svg, "<rect"); n != 5 {
		t.Fatalf("histogram rects=%d, want 5", n)
	}
	if !strings.Contains(svg, "Frecuencia") {
		t.Fatal("default y label missing")
	}
	// Constant input: one bucket, no crash.
	bins, err = HistogramBins([]float64{7, 7, 7}, 0)
	if err != nil || len(bins) != 1 || bins[0].Count != 3 {
		t.Fatalf("constant bins=%+v err=%v", bins, err)
	}
	if _, err := Histogram(nil, 0, Options{}); !errors.Is(err, ErrNoData) {
		t.Fatalf("err=%v", err)
	}
	if _, err := HistogramBins([]float64{1, math.NaN()}, 0); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("err=%v", err)
	}
}

func TestNiceTicksAndFormatting(t *testing.T) {
	c := &canvas{}
	c.setDomain(0, 97)
	// Nice domain: ticks on 0,20,40,... with 100 at the top.
	if c.domHi != 100 || len(c.ticks) < 4 {
		t.Fatalf("domain=%v..%v ticks=%v", c.domLo, c.domHi, c.ticks)
	}
	for _, tick := range c.ticks {
		if math.Mod(tick, 20) != 0 {
			t.Fatalf("tick %v is not nice", tick)
		}
	}
	if got := formatValue(1234.5); got != "1.234,5" {
		t.Fatalf("formatValue=%q", got)
	}
	if got := formatValue(-0.25); got != "-0,25" {
		t.Fatalf("formatValue=%q", got)
	}
	if got := formatValue(1000000); got != "1.000.000" {
		t.Fatalf("formatValue=%q", got)
	}
	// Dimensions clamp instead of exploding.
	svg, err := Bar([]string{"a"}, []float64{1}, Options{Width: 99999, Height: 1})
	if err != nil || !strings.Contains(svg, `width="4000"`) || !strings.Contains(svg, `height="180"`) {
		t.Fatalf("clamp failed: %v", err)
	}
}
