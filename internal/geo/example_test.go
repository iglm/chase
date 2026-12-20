package geo_test

import (
	"fmt"
	"os"

	"github.com/iglm/chase/internal/geo"
)

// Example: measure a coffee lot from a KML file and estimate soil pH at
// its centre from field samples.
func Example() {
	f, err := os.Open("testdata/lote_cafe.kml")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	doc, err := geo.ReadKML(f)
	if err != nil {
		panic(err)
	}
	summary, err := geo.Summarize(doc.Polygons[0])
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s: %.3f ha, perímetro %.1f m\n",
		summary.Name, summary.AreaSphericalHa, summary.PerimeterM)

	samples := []geo.Sample{
		{Point: geo.Point{Lat: 4.270200, Lon: -75.929800}, Value: 5.1},
		{Point: geo.Point{Lat: 4.270700, Lon: -75.929300}, Value: 5.9},
	}
	ph, err := geo.IDW(summary.Centroid, samples, 2)
	if err != nil {
		panic(err)
	}
	fmt.Printf("pH estimado en el centroide: %.2f\n", ph)
	// Output:
	// Lote café 1: 0.999 ha, perímetro 399.7 m
	// pH estimado en el centroide: 5.50
}
