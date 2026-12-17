package tramo150vision

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"time"
)

func solid(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func TestLeafAndShots(t *testing.T) {
	m := MeasureLeaf(solid(10, 10, color.RGBA{20, 160, 20, 255}))
	if m.GreenPct < 99 {
		t.Fatalf("%+v", m)
	}
	miss := MissingShots(map[string]bool{"hoja_cercana": true})
	if len(miss) != 3 {
		t.Fatalf("%v", miss)
	}
}

func TestCountCorrectionWins(t *testing.T) {
	c := CountSession{Lot: "3", At: time.Now()}
	for i := 0; i < 47; i++ {
		c.AddMark(image.Pt(i, i))
	}
	if c.Total() != 47 {
		t.Fatal(c.Total())
	}
	c.Correct(45)
	if c.Total() != 45 {
		t.Fatal(c.Total())
	}
	if len(GridCells(100, 80, 4, 2)) != 8 {
		t.Fatal("grid")
	}
}

func TestInvoiceDoubtAndNPK(t *testing.T) {
	lines := ParseInvoiceLines("Urea 50kg $ 120.000\nFlete 1?5.000 ilegible")
	if !lines[0].HasAmount || lines[0].Amount != 120000 {
		t.Fatalf("%+v", lines[0])
	}
	if !lines[1].Doubtful {
		t.Fatalf("%+v", lines[1])
	}
	n, p, k, err := FertilizerNPK("15-15-15", 100)
	if err != nil || n != 15 || p != 15 || k != 15 {
		t.Fatalf("%v %v %v %v", n, p, k, err)
	}
	price, ok, date := ScreenshotFacts("Fertilizante\n$ 185.000\n2026-12-17")
	if !ok || price != 185000 || date != "2026-12-17" {
		t.Fatalf("%v %v %q", price, ok, date)
	}
	if !strings.Contains(TableToCSV("a|b\n1|2"), "a,b") {
		t.Fatal("csv")
	}
}

func TestBinarizeCropSketchCover(t *testing.T) {
	img := solid(20, 20, color.RGBA{255, 255, 255, 255})
	for y := 5; y < 15; y++ {
		for x := 5; x < 15; x++ {
			img.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
		}
	}
	bin := Binarize(img)
	r := CropBorders(bin, 1)
	if r.Dx() != 12 || r.Dy() != 12 {
		t.Fatalf("%v", r)
	}
	area, err := PolygonAreaM2([]image.Point{{0, 0}, {80, 0}, {80, 50}, {0, 50}}, 1)
	if err != nil || area != 4000 {
		t.Fatalf("%v %v", area, err)
	}
	if _, err := PolygonAreaM2([]image.Point{{0, 0}, {1, 0}, {1, 1}}, 0); err == nil {
		t.Fatal("área sin escala aceptada")
	}
	_, _, delta := CompareCover(solid(10, 10, color.RGBA{200, 180, 60, 255}),
		solid(10, 10, color.RGBA{20, 160, 20, 255}))
	if delta < 90 {
		t.Fatal(delta)
	}
}

func TestVideoAndLibrary(t *testing.T) {
	rep := VideoReport([]VideoNote{{80 * time.Second, "lote 3, broca en fruto caído", "f80.jpg"}})
	if !strings.Contains(rep, "[01:20]") || !strings.Contains(rep, "f80.jpg") {
		t.Fatal(rep)
	}
	lib := []PhotoEntry{{"a.jpg", "3", time.Now(), 0}, {"b.jpg", "4", time.Now(), ^uint64(0)}}
	got := SimilarPhotos(lib, 0, "3", 1)
	if len(got) != 1 || got[0].Path != "a.jpg" {
		t.Fatalf("%+v", got)
	}
	if Hamming(0, 0b1011) != 3 {
		t.Fatal("hamming")
	}
	_ = DHash(solid(18, 16, color.RGBA{10, 200, 10, 255}))
}
