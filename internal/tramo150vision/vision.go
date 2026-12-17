// Package tramo150vision implements deterministic, 0-token cores of
// ideas 11-20: leaf measurement + guided-photo checklist (11), assisted
// counting with user correction (12), OCR-text invoice/screenshot
// extraction that marks doubtful figures instead of inventing them
// (13, 16, 18), document binarization/border crop (14), video-to-report
// merge (15), hand-sketch polygon area (17), before/after green-cover
// comparison (19) and a perceptual-hash visual library (20). OCR and
// vision models stay outside; this package consumes their text/pixels.
package tramo150vision

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ---- Idea 11: measure first, ask for missing photos, never guess ----

type LeafMetrics struct {
	GreenPct   float64 // healthy-green share of non-background pixels
	YellowPct  float64
	BrownPct   float64 // necrotic-looking share
	LeafPixels int
}

// MeasureLeaf classifies pixels by hue family. Background (near-white
// or near-black) is excluded. This is measurement, not diagnosis.
func MeasureLeaf(img image.Image) LeafMetrics {
	b := img.Bounds()
	var green, yellow, brown, total int
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			R, G, B := float64(r>>8), float64(g>>8), float64(bl>>8)
			if (R > 235 && G > 235 && B > 235) || (R < 15 && G < 15 && B < 15) {
				continue
			}
			total++
			switch {
			case G > R && G > B:
				green++
			case R > 120 && G > 100 && B < 90:
				yellow++
			case R > B && G > B && R < 170:
				brown++
			}
		}
	}
	if total == 0 {
		return LeafMetrics{}
	}
	p := func(n int) float64 { return 100 * float64(n) / float64(total) }
	return LeafMetrics{p(green), p(yellow), p(brown), total}
}

// MissingShots returns the guided photos still needed before any
// diagnostic opinion is allowed.
func MissingShots(have map[string]bool) []string {
	var out []string
	for _, need := range []string{"envés", "planta_completa", "fruto", "hoja_cercana"} {
		if !have[need] {
			out = append(out, need)
		}
	}
	return out
}

// ---- Idea 12: assisted counting, user correction is the final value ----

type CountSession struct {
	Marks     []image.Point // one per counted object, drawn on the photo
	Corrected *int          // user-corrected total; wins over marks
	Lot       string
	At        time.Time
}

func (c *CountSession) AddMark(p image.Point) { c.Marks = append(c.Marks, p) }
func (c *CountSession) Correct(total int)     { c.Corrected = &total }
func (c CountSession) Total() int {
	if c.Corrected != nil {
		return *c.Corrected
	}
	return len(c.Marks)
}

// GridCells splits a photo into a counting grid for humble devices
// (manual assisted counting without a detector).
func GridCells(w, h, cols, rows int) []image.Rectangle {
	if cols <= 0 || rows <= 0 || w <= 0 || h <= 0 {
		return nil
	}
	var out []image.Rectangle
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			out = append(out, image.Rect(c*w/cols, r*h/rows, (c+1)*w/cols, (r+1)*h/rows))
		}
	}
	return out
}

// ---- Ideas 13/16/18: extract figures from OCR text, doubt stays doubt ----

type InvoiceLine struct {
	Text      string
	Amount    float64
	HasAmount bool
	Doubtful  bool // illegible/ambiguous figure: "por confirmar"
}

var amountRe = regexp.MustCompile(`\$?\s*(\d{1,3}(?:[.,]\d{3})*(?:[.,]\d{1,2})?|\d+(?:[.,]\d{1,2})?)`)
var doubtRe = regexp.MustCompile(`[?�]|ilegible|borroso`)

// ParseAmountCO parses Colombian formats: 1.234.567,89 or 1234.56.
func ParseAmountCO(s string) (float64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "$", ""))
	if s == "" {
		return 0, fmt.Errorf("monto vacío")
	}
	if strings.Contains(s, ",") { // comma decimal, dots are thousands
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	} else if strings.Count(s, ".") > 1 || (strings.Contains(s, ".") && len(strings.Split(s, ".")[1]) == 3) {
		s = strings.ReplaceAll(s, ".", "") // thousands separators
	}
	return strconv.ParseFloat(s, 64)
}

// ParseInvoiceLines takes OCR text lines; a line whose figure carries
// OCR doubt markers is flagged, never silently "fixed".
func ParseInvoiceLines(ocr string) []InvoiceLine {
	var out []InvoiceLine
	for _, line := range strings.Split(ocr, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		il := InvoiceLine{Text: line, Doubtful: doubtRe.MatchString(line)}
		if m := amountRe.FindAllStringSubmatch(line, -1); len(m) > 0 {
			if v, err := ParseAmountCO(m[len(m)-1][1]); err == nil {
				il.Amount, il.HasAmount = v, true
			}
		}
		out = append(out, il)
	}
	return out
}

// FertilizerNPK (idea 18): formula 15-15-15, 100 kg -> 15 kg each.
func FertilizerNPK(formula string, kg float64) (n, p, k float64, err error) {
	parts := strings.Split(strings.TrimSpace(formula), "-")
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("fórmula inválida: %q (esperado N-P-K)", formula)
	}
	vals := make([]float64, 3)
	for i, s := range parts {
		v, e := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if e != nil || v < 0 || v > 100 {
			return 0, 0, 0, fmt.Errorf("componente inválido: %q", s)
		}
		vals[i] = kg * v / 100
	}
	return vals[0], vals[1], vals[2], nil
}

var dateRe = regexp.MustCompile(`\b(\d{4}-\d{2}-\d{2}|\d{1,2}/\d{1,2}/\d{4})\b`)

// ScreenshotFacts (idea 16): product-ish line, price and date from OCR.
func ScreenshotFacts(ocr string) (price float64, hasPrice bool, date string) {
	for _, il := range ParseInvoiceLines(ocr) {
		if il.HasAmount && !il.Doubtful && il.Amount > price {
			price, hasPrice = il.Amount, true
		}
	}
	if m := dateRe.FindString(ocr); m != "" {
		date = m
	}
	return price, hasPrice, date
}

// TableToCSV (idea 18): whitespace/pipe OCR table -> CSV, units kept.
func TableToCSV(ocr string) string {
	var rows []string
	for _, line := range strings.Split(ocr, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var cells []string
		if strings.Contains(line, "|") {
			for _, c := range strings.Split(line, "|") {
				cells = append(cells, strings.TrimSpace(c))
			}
		} else {
			cells = strings.Fields(line)
		}
		for i, c := range cells {
			if strings.ContainsAny(c, ",\"") {
				cells[i] = "\"" + strings.ReplaceAll(c, "\"", "\"\"") + "\""
			}
		}
		rows = append(rows, strings.Join(cells, ","))
	}
	return strings.Join(rows, "\n")
}

// ---- Idea 14: document cleanup (binarize + crop borders) ----

// Binarize thresholds to black/white using Otsu's method.
func Binarize(img image.Image) *image.Gray {
	b := img.Bounds()
	gray := image.NewGray(b)
	var hist [256]int
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			g := color.GrayModel.Convert(img.At(x, y)).(color.Gray)
			gray.SetGray(x, y, g)
			hist[g.Y]++
		}
	}
	total := float64(b.Dx() * b.Dy())
	sum := 0.0
	for i, n := range hist {
		sum += float64(i) * float64(n)
	}
	var sumB, wB, maxVar float64
	threshold := 127
	for i, n := range hist {
		wB += float64(n)
		if wB == 0 {
			continue
		}
		wF := total - wB
		if wF == 0 {
			break
		}
		sumB += float64(i) * float64(n)
		mB, mF := sumB/wB, (sum-sumB)/wF
		if v := wB * wF * (mB - mF) * (mB - mF); v > maxVar {
			maxVar, threshold = v, i
		}
	}
	out := image.NewGray(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if int(gray.GrayAt(x, y).Y) > threshold {
				out.SetGray(x, y, color.Gray{255})
			}
		}
	}
	return out
}

// CropBorders removes uniform white margins, keeping a small pad.
func CropBorders(img *image.Gray, pad int) image.Rectangle {
	b := img.Bounds()
	minX, minY, maxX, maxY := b.Max.X, b.Max.Y, b.Min.X, b.Min.Y
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.GrayAt(x, y).Y < 250 {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < minX {
		return b
	}
	return image.Rect(max(b.Min.X, minX-pad), max(b.Min.Y, minY-pad),
		min(b.Max.X, maxX+pad+1), min(b.Max.Y, maxY+pad+1))
}

// ---- Idea 15: short field video -> report citing the minute ----

type VideoNote struct {
	At    time.Duration
	Text  string
	Frame string // frame file name at that second
}

func VideoReport(notes []VideoNote) string {
	sort.Slice(notes, func(i, j int) bool { return notes[i].At < notes[j].At })
	var b strings.Builder
	b.WriteString("# Informe de video de campo\n\n")
	for _, n := range notes {
		s := int(n.At.Seconds())
		fmt.Fprintf(&b, "- [%02d:%02d] %s", s/60, s%60, n.Text)
		if n.Frame != "" {
			fmt.Fprintf(&b, " (fotograma: %s)", n.Frame)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// ---- Idea 17: hand sketch -> polygon area with confirmed scale ----

// PolygonAreaM2: shoelace over sketch points scaled by metres-per-unit
// confirmed by the user (e.g. a labelled 80 m side). No scale, no area.
func PolygonAreaM2(pts []image.Point, metresPerUnit float64) (float64, error) {
	if len(pts) < 3 {
		return 0, fmt.Errorf("polígono necesita >=3 puntos")
	}
	if metresPerUnit <= 0 {
		return 0, fmt.Errorf("escala sin confirmar: no se inventa el área")
	}
	area := 0.0
	for i, p := range pts {
		q := pts[(i+1)%len(pts)]
		area += float64(p.X)*float64(q.Y) - float64(q.X)*float64(p.Y)
	}
	return math.Abs(area) / 2 * metresPerUnit * metresPerUnit, nil
}

// ---- Idea 19: before/after green cover, no invented causes ----

func CompareCover(before, after image.Image) (beforePct, afterPct, deltaPoints float64) {
	beforePct = MeasureLeaf(before).GreenPct
	afterPct = MeasureLeaf(after).GreenPct
	return beforePct, afterPct, afterPct - beforePct
}

// ---- Idea 20: visual library by perceptual hash (offline) ----

// DHash is a 64-bit difference hash: similar photos hash close.
func DHash(img image.Image) uint64 {
	b := img.Bounds()
	gray := func(x, y int) float64 {
		px := b.Min.X + x*b.Dx()/9
		py := b.Min.Y + y*b.Dy()/8
		r, g, bl, _ := img.At(px, py).RGBA()
		return float64(r>>8)*0.299 + float64(g>>8)*0.587 + float64(bl>>8)*0.114
	}
	var h uint64
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			h <<= 1
			if gray(x, y) > gray(x+1, y) {
				h |= 1
			}
		}
	}
	return h
}

type PhotoEntry struct {
	Path string
	Lot  string
	At   time.Time
	Hash uint64
}

func Hamming(a, b uint64) int {
	n := 0
	for x := a ^ b; x != 0; x &= x - 1 {
		n++
	}
	return n
}

// SimilarPhotos returns the k closest entries, same lot first on ties.
func SimilarPhotos(lib []PhotoEntry, query uint64, lot string, k int) []PhotoEntry {
	sorted := append([]PhotoEntry(nil), lib...)
	sort.Slice(sorted, func(i, j int) bool {
		di, dj := Hamming(sorted[i].Hash, query), Hamming(sorted[j].Hash, query)
		if di != dj {
			return di < dj
		}
		return sorted[i].Lot == lot && sorted[j].Lot != lot
	})
	if k > 0 && len(sorted) > k {
		sorted = sorted[:k]
	}
	return sorted
}
