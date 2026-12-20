package geo

import (
	"encoding/csv"
	"fmt"
	"html"
	"io"
	"math"
	"strconv"
)

// Sample is one measured value at a point (e.g. soil pH, organic matter
// %, phosphorus mg/kg) taken in the field.
type Sample struct {
	Point Point   `json:"point"`
	Value float64 `json:"value"`
}

// IDW estimates the value at p by inverse-distance weighting of samples
// with the given power (2 is the usual soil-map choice). A sample at
// (nearly) the same location wins outright, avoiding division by zero.
func IDW(p Point, samples []Sample, power float64) (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	if len(samples) == 0 {
		return 0, fmt.Errorf("geo: IDW needs at least one sample")
	}
	if power <= 0 || math.IsNaN(power) || math.IsInf(power, 0) {
		return 0, fmt.Errorf("geo: IDW power must be positive, got %v", power)
	}
	var num, den float64
	for i, s := range samples {
		if math.IsNaN(s.Value) || math.IsInf(s.Value, 0) {
			return 0, fmt.Errorf("geo: sample %d has non-finite value %v", i, s.Value)
		}
		d, err := HaversineM(p, s.Point)
		if err != nil {
			return 0, fmt.Errorf("geo: sample %d: %w", i, err)
		}
		if d < 1e-9 {
			return s.Value, nil
		}
		w := 1 / math.Pow(d, power)
		num += w * s.Value
		den += w
	}
	return num / den, nil
}

// GridSpec describes a regular interpolation grid over a bounding box.
// NX columns west→east, NY rows north→south; cell centres are sampled.
type GridSpec struct {
	Bounds BBox
	NX, NY int
	Power  float64
}

// Grid is an interpolated surface, row-major from the northern row.
type Grid struct {
	Spec   GridSpec
	Values []float64 // len == NX*NY
	Min    float64
	Max    float64
}

// CellCentre returns the geographic centre of column x, row y.
func (g Grid) CellCentre(x, y int) Point {
	b := g.Spec.Bounds
	lon := b.MinLon + (float64(x)+0.5)*(b.MaxLon-b.MinLon)/float64(g.Spec.NX)
	lat := b.MaxLat - (float64(y)+0.5)*(b.MaxLat-b.MinLat)/float64(g.Spec.NY)
	return Point{Lat: lat, Lon: lon}
}

// ValueAt returns the interpolated value at column x, row y.
func (g Grid) ValueAt(x, y int) float64 { return g.Values[y*g.Spec.NX+x] }

// IDWGrid interpolates samples onto the grid described by spec.
func IDWGrid(samples []Sample, spec GridSpec) (Grid, error) {
	if spec.NX < 1 || spec.NY < 1 {
		return Grid{}, fmt.Errorf("geo: grid size must be positive, got %dx%d", spec.NX, spec.NY)
	}
	b := spec.Bounds
	if !(b.MaxLat > b.MinLat) || !(b.MaxLon > b.MinLon) {
		return Grid{}, fmt.Errorf("geo: grid bounds are empty or inverted: %+v", b)
	}
	if err := (Point{Lat: b.MinLat, Lon: b.MinLon}).Validate(); err != nil {
		return Grid{}, err
	}
	if err := (Point{Lat: b.MaxLat, Lon: b.MaxLon}).Validate(); err != nil {
		return Grid{}, err
	}
	g := Grid{Spec: spec, Values: make([]float64, spec.NX*spec.NY),
		Min: math.Inf(1), Max: math.Inf(-1)}
	for y := 0; y < spec.NY; y++ {
		for x := 0; x < spec.NX; x++ {
			v, err := IDW(g.CellCentre(x, y), samples, spec.Power)
			if err != nil {
				return Grid{}, err
			}
			g.Values[y*spec.NX+x] = v
			g.Min = math.Min(g.Min, v)
			g.Max = math.Max(g.Max, v)
		}
	}
	return g, nil
}

// WriteGridCSV writes one row per cell: lat,lon,value.
func WriteGridCSV(w io.Writer, g Grid) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"lat", "lon", "value"}); err != nil {
		return err
	}
	for y := 0; y < g.Spec.NY; y++ {
		for x := 0; x < g.Spec.NX; x++ {
			c := g.CellCentre(x, y)
			rec := []string{
				strconv.FormatFloat(c.Lat, 'f', 8, 64),
				strconv.FormatFloat(c.Lon, 'f', 8, 64),
				strconv.FormatFloat(g.ValueAt(x, y), 'f', 6, 64),
			}
			if err := cw.Write(rec); err != nil {
				return err
			}
		}
	}
	cw.Flush()
	return cw.Error()
}

// colorScale maps t in [0,1] to a blue→green→yellow→red ramp.
func colorScale(t float64) string {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	stops := [][3]int{{49, 54, 149}, {69, 171, 105}, {254, 224, 139}, {215, 48, 39}}
	pos := t * float64(len(stops)-1)
	i := int(pos)
	if i >= len(stops)-1 {
		i = len(stops) - 2
	}
	f := pos - float64(i)
	var rgb [3]int
	for k := 0; k < 3; k++ {
		rgb[k] = int(math.Round(float64(stops[i][k]) + f*float64(stops[i+1][k]-stops[i][k])))
	}
	return fmt.Sprintf("#%02x%02x%02x", rgb[0], rgb[1], rgb[2])
}

// WriteGridSVG renders the grid as a simple heat-map SVG with title and
// a min/max legend. widthPx is the drawing width; height follows the
// grid aspect ratio.
func WriteGridSVG(w io.Writer, g Grid, title string, widthPx int) error {
	if widthPx <= 0 {
		widthPx = 640
	}
	cell := float64(widthPx) / float64(g.Spec.NX)
	heightPx := int(math.Round(cell * float64(g.Spec.NY)))
	legendH := 28
	span := g.Max - g.Min
	if _, err := fmt.Fprintf(w,
		`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n",
		widthPx, heightPx+legendH, widthPx, heightPx+legendH); err != nil {
		return err
	}
	if title != "" {
		if _, err := fmt.Fprintf(w,
			`<title>%s</title><text x="4" y="16" font-family="sans-serif" font-size="14">%s</text>`+"\n",
			html.EscapeString(title), html.EscapeString(title)); err != nil {
			return err
		}
	}
	for y := 0; y < g.Spec.NY; y++ {
		for x := 0; x < g.Spec.NX; x++ {
			t := 0.5
			if span > 0 {
				t = (g.ValueAt(x, y) - g.Min) / span
			}
			if _, err := fmt.Fprintf(w,
				`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="%s"><title>%.4f</title></rect>`+"\n",
				float64(x)*cell, float64(y)*cell, cell+0.5, cell+0.5,
				colorScale(t), g.ValueAt(x, y)); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintf(w,
		`<text x="4" y="%d" font-family="sans-serif" font-size="12">min %.4f</text>`+
			`<text x="%d" y="%d" font-family="sans-serif" font-size="12" text-anchor="end">max %.4f</text></svg>`+"\n",
		heightPx+20, g.Min, widthPx-4, heightPx+20, g.Max)
	return err
}
