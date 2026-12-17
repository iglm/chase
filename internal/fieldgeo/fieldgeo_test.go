package fieldgeo

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Fixture: 5 puntos separados 0,001° de latitud = 111,19 m por tramo,
// 4 tramos = 444,8 m; elevaciones 100→140 de 10 en 10 = 40 m de desnivel.
const gpxFixture = `<?xml version="1.0"?>
<gpx version="1.1"><trk><trkseg>
<trkpt lat="4.6000" lon="-75.7000"><ele>100</ele></trkpt>
<trkpt lat="4.6010" lon="-75.7000"><ele>110</ele></trkpt>
<trkpt lat="4.6020" lon="-75.7000"><ele>120</ele></trkpt>
<trkpt lat="4.6030" lon="-75.7000"><ele>130</ele></trkpt>
<trkpt lat="4.6040" lon="-75.7000"><ele>140</ele></trkpt>
</trkseg></trk></gpx>`

func TestGPXKnownValues(t *testing.T) {
	res, err := ParseGPX(strings.NewReader(gpxFixture), 3)
	if err != nil {
		t.Fatal(err)
	}
	if res.Points != 5 || res.Segments != 1 {
		t.Fatalf("puntos/segmentos: %+v", res)
	}
	if math.Abs(res.DistanceM-444.8) > 1.0 {
		t.Fatalf("distancia %.2f, esperaba ~444,8 m", res.DistanceM)
	}
	if math.Abs(res.ElevationUpM-40) > 0.01 {
		t.Fatalf("desnivel %.2f, esperaba 40 m", res.ElevationUpM)
	}
}

func TestGPXSegmentsDoNotJump(t *testing.T) {
	// Dos segmentos idénticos separados ~1 km (0,009°): la distancia debe
	// ser la de los dos segmentos, sin contar el kilómetro entre ellos.
	seg := func(base float64) string {
		return fmt.Sprintf(`<trkseg><trkpt lat="%f" lon="-75.7"><ele>100</ele></trkpt><trkpt lat="%f" lon="-75.7"><ele>100</ele></trkpt></trkseg>`, base, base+0.001)
	}
	gpx := `<gpx><trk>` + seg(4.600) + seg(4.610) + `</trk></gpx>`
	res, err := ParseGPX(strings.NewReader(gpx), 3)
	if err != nil {
		t.Fatal(err)
	}
	if res.Segments != 2 || math.Abs(res.DistanceM-222.4) > 1.0 {
		t.Fatalf("distancia %.2f segmentos %d; el salto entre segmentos se contó", res.DistanceM, res.Segments)
	}
}

func TestElevationHysteresis(t *testing.T) {
	if got := ElevationGain([]float64{100, 101, 100, 110}, 3); got != 10 {
		t.Fatalf("ruido ±1 m no debe inflar: got %v, esperaba 10", got)
	}
}

func squareKML(cx, cy, halfM float64, holeHalfM float64) string {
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
	// Exterior 200×200 m = 40.000 m², hueco 55×55 m = 3.025 m²,
	// neto 36.975 m² ≈ 36.948 m² con tolerancia declarada del 1 %.
	res, err := ParseKML(strings.NewReader(squareKML(-75.7, 4.6, 100, 27.5)))
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(res.AreaM2-36948) > 36948*0.01 {
		t.Fatalf("área %.1f m², esperaba ~36.948 m² ±1%%", res.AreaM2)
	}
	if math.Abs(res.AreaHa-res.AreaM2/10000) > 1e-9 {
		t.Fatalf("hectáreas incoherentes: %+v", res)
	}
}

func TestXXERejected(t *testing.T) {
	evil := `<?xml version="1.0"?><!DOCTYPE gpx [<!ENTITY xxe SYSTEM "file:///etc/passwd">]><gpx><trk><trkseg><trkpt lat="1" lon="1"/></trkseg></trk></gpx>`
	if _, err := ParseGPX(strings.NewReader(evil), 3); err == nil {
		t.Fatal("DOCTYPE/entidades deben rechazarse")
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
