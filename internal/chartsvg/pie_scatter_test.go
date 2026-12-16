package chartsvg

import (
	"strings"
	"testing"
)

func TestPieSharesAndEscaping(t *testing.T) {
	svg, err := Pie([]string{"Café <b>", "Plátano"}, []float64{75, 25}, Options{Title: "Cosecha"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(svg, "<path") != 2 || !strings.Contains(svg, "75%") || !strings.Contains(svg, "Café &lt;b&gt;") {
		t.Fatalf("pie svg wrong:\n%s", svg)
	}
	if _, err := Pie([]string{"A"}, []float64{-1}, Options{}); err == nil {
		t.Fatal("negative slice accepted")
	}
	one, err := Pie([]string{"Solo"}, []float64{5}, Options{})
	if err != nil || !strings.Contains(one, "<circle") || !strings.Contains(one, "100%") {
		t.Fatalf("single slice: %v\n%s", err, one)
	}
}

func TestScatterAndRegression(t *testing.T) {
	pts := []Point{{1, 2}, {2, 4}, {3, 6}, {4, 8}}
	slope, intercept, r, ok := LinearRegression(pts)
	if !ok || slope != 2 || intercept != 0 || r < 0.999 {
		t.Fatalf("regression slope=%v intercept=%v r=%v ok=%v", slope, intercept, r, ok)
	}
	svg, err := Scatter(pts, Options{Title: "Dosis vs rendimiento", XLabel: "kg", YLabel: "cargas"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(svg, "<circle") != 4 || !strings.Contains(svg, "stroke-dasharray") {
		t.Fatalf("scatter svg wrong:\n%s", svg)
	}
	if _, _, _, ok := LinearRegression([]Point{{1, 1}, {1, 2}}); ok {
		t.Fatal("vertical cloud claimed a slope")
	}
}
