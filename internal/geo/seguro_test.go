package geo

// Pruebas migradas de internal/fieldgeo (retirado en la 0.28):
// segmentos sin salto, histéresis, huecos KML, anti-XXE y
// confinamiento de rutas siguen garantizados, ahora en geo.

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const gpxFixtureSeguro = `<?xml version="1.0"?>
<gpx version="1.1"><trk><trkseg>
<trkpt lat="4.6000" lon="-75.7000"><ele>100</ele></trkpt>
<trkpt lat="4.6010" lon="-75.7000"><ele>110</ele></trkpt>
<trkpt lat="4.6020" lon="-75.7000"><ele>120</ele></trkpt>
<trkpt lat="4.6030" lon="-75.7000"><ele>130</ele></trkpt>
<trkpt lat="4.6040" lon="-75.7000"><ele>140</ele></trkpt>
</trkseg></trk></gpx>`

func TestGPXKnownValuesSeguro(t *testing.T) {
	doc, err := ReadGPX(strings.NewReader(gpxFixtureSeguro))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Tracks) != 1 || len(doc.Tracks[0].Points) != 5 || len(doc.Tracks[0].Segments) != 1 {
		t.Fatalf("tracks: %+v", doc.Tracks)
	}
	d, err := TrackDistanceM(doc.Tracks[0])
	if err != nil || math.Abs(d-444.8) > 1.0 {
		t.Fatalf("distancia %.2f err %v, esperaba ~444,8 m", d, err)
	}
	if up := TrackElevationGainM(doc.Tracks[0], 3); math.Abs(up-40) > 0.01 {
		t.Fatalf("desnivel %.2f, esperaba 40 m", up)
	}
}

func TestGPXSegmentsDoNotJump(t *testing.T) {
	seg := func(base float64) string {
		return fmt.Sprintf(`<trkseg><trkpt lat="%f" lon="-75.7"><ele>100</ele></trkpt><trkpt lat="%f" lon="-75.7"><ele>100</ele></trkpt></trkseg>`, base, base+0.001)
	}
	doc, err := ReadGPX(strings.NewReader(`<gpx><trk>` + seg(4.600) + seg(4.610) + `</trk></gpx>`))
	if err != nil {
		t.Fatal(err)
	}
	d, err := TrackDistanceM(doc.Tracks[0])
	if err != nil || len(doc.Tracks[0].Segments) != 2 || math.Abs(d-222.4) > 1.0 {
		t.Fatalf("distancia %.2f segmentos %d; el salto entre segmentos se contó", d, len(doc.Tracks[0].Segments))
	}
}

func TestElevationHysteresis(t *testing.T) {
	if got := ElevationGain([]float64{100, 101, 100, 110}, 3); got != 10 {
		t.Fatalf("ruido ±1 m no debe inflar: got %v, esperaba 10", got)
	}
}

func squareKMLSeguro(cx, cy, halfM, holeHalfM float64) string {
	deg := func(m float64) float64 { return m / 111194.9266 }
	ring := func(h float64) string {
		d := deg(h)
		return fmt.Sprintf("%f,%f %f,%f %f,%f %f,%f %f,%f",
			cx-d, cy-d, cx+d, cy-d, cx+d, cy+d, cx-d, cy+d, cx-d, cy-d)
	}
	inner := ""
	if holeHalfM > 0 {
		inner = "<innerBoundaryIs><LinearRing><coordinates>" + ring(holeHalfM) + "</coordinates></LinearRing></innerBoundaryIs>"
	}
	return `<kml><Placemark><Polygon><outerBoundaryIs><LinearRing><coordinates>` + ring(halfM) +
		`</coordinates></LinearRing></outerBoundaryIs>` + inner + `</Polygon></Placemark></kml>`
}

func TestKMLHoleArea(t *testing.T) {
	doc, err := ReadKML(strings.NewReader(squareKMLSeguro(-75.7, 4.6, 100, 27.5)))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Polygons) != 1 || len(doc.Polygons[0].Holes) != 1 {
		t.Fatalf("polígonos: %+v", doc.Polygons)
	}
	sum, err := Summarize(doc.Polygons[0])
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(sum.AreaSphericalHa*10000-36948) > 36948*0.01 {
		t.Fatalf("área %.1f m², esperaba ~36.948 m² ±1%%", sum.AreaSphericalHa*10000)
	}
	// Ida y vuelta conserva el hueco.
	var b strings.Builder
	if err := WriteKML(&b, doc); err != nil {
		t.Fatal(err)
	}
	doc2, err := ReadKML(strings.NewReader(b.String()))
	if err != nil || len(doc2.Polygons) != 1 || len(doc2.Polygons[0].Holes) != 1 {
		t.Fatalf("ida y vuelta KML con hueco: %+v err %v", doc2.Polygons, err)
	}
}

func TestXXERejected(t *testing.T) {
	evil := `<?xml version="1.0"?><!DOCTYPE gpx [<!ENTITY xxe SYSTEM "file:///etc/passwd">]><gpx><trk><trkseg><trkpt lat="1" lon="1"/></trkseg></trk></gpx>`
	if _, err := ReadGPX(strings.NewReader(evil)); err == nil {
		t.Fatal("DOCTYPE/entidades deben rechazarse en GPX")
	}
	if _, err := ReadKML(strings.NewReader(strings.Replace(evil, "gpx", "kml", -1))); err == nil {
		t.Fatal("DOCTYPE/entidades deben rechazarse en KML")
	}
	big := strings.NewReader(strings.Repeat(" ", MaxInputBytes+1))
	if _, err := ReadGPX(big); err == nil {
		t.Fatal("archivo sobre el tope debe rechazarse")
	}
}

func TestCheckPathAllowlist(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, "lote.gpx")
	if err := os.WriteFile(inside, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckPath(root, inside); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckPath(root, filepath.Join(root, "..", "fuera.gpx")); err == nil {
		t.Fatal("ruta fuera de la raíz debe rechazarse")
	}
	link := filepath.Join(root, "enlace.gpx")
	if err := os.Symlink("/etc/passwd", link); err == nil {
		if _, err := CheckPath(root, link); err == nil {
			t.Fatal("symlink que escapa de la raíz debe rechazarse")
		}
	}
}
