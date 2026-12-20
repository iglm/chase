package geo

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"
)

// Synthetic coffee lot, ~100 m x ~100 m near Sevilla, Valle del Cauca.
var lot = []Point{
	{Lat: 4.270000, Lon: -75.930000},
	{Lat: 4.270000, Lon: -75.929100},
	{Lat: 4.270900, Lon: -75.929100},
	{Lat: 4.270900, Lon: -75.930000},
}

var soilSamples = []Sample{
	{Point: Point{Lat: 4.270200, Lon: -75.929800}, Value: 5.1},
	{Point: Point{Lat: 4.270200, Lon: -75.929300}, Value: 5.6},
	{Point: Point{Lat: 4.270700, Lon: -75.929800}, Value: 4.9},
	{Point: Point{Lat: 4.270700, Lon: -75.929300}, Value: 5.9},
	{Point: Point{Lat: 4.270450, Lon: -75.929550}, Value: 5.4},
}

func near(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v ± %v", name, got, want, tol)
	}
}

func TestHaversineKnown(t *testing.T) {
	// One degree of latitude on the mean sphere.
	d, err := HaversineM(Point{Lat: 0, Lon: 0}, Point{Lat: 1, Lon: 0})
	if err != nil {
		t.Fatal(err)
	}
	near(t, "1° lat", d, EarthRadiusM*math.Pi/180, 0.01)
	// Antipodal points: half circumference, no NaN.
	d, err = HaversineM(Point{Lat: 0, Lon: 0}, Point{Lat: 0, Lon: 180})
	if err != nil {
		t.Fatal(err)
	}
	near(t, "antipodal", d, math.Pi*EarthRadiusM, 0.01)
	d, err = HaversineM(lot[0], lot[0])
	if err != nil || d != 0 {
		t.Errorf("same point = %v, %v", d, err)
	}
}

func TestHaversineInvalid(t *testing.T) {
	if _, err := HaversineM(Point{Lat: 91}, lot[0]); err == nil {
		t.Error("latitude 91 accepted")
	}
	if _, err := HaversineM(Point{Lat: math.NaN()}, lot[0]); err == nil {
		t.Error("NaN latitude accepted")
	}
}

func TestBearingCardinals(t *testing.T) {
	cases := []struct {
		to   Point
		want float64
	}{
		{Point{Lat: 5, Lon: -75.93}, 0},      // north
		{Point{Lat: 3, Lon: -75.93}, 180},    // south
		{lot[1], 90},                         // east along the lot edge
		{Point{Lat: 4.27, Lon: -75.94}, 270}, // west (approx at this scale)
	}
	for _, c := range cases {
		got, err := BearingDeg(lot[0], c.to)
		if err != nil {
			t.Fatal(err)
		}
		near(t, "bearing", got, c.want, 0.01)
	}
}

func TestDestinationRoundTrip(t *testing.T) {
	dest, err := Destination(lot[0], 90, 100)
	if err != nil {
		t.Fatal(err)
	}
	d, err := HaversineM(lot[0], dest)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "round-trip distance", d, 100, 0.001)
	b, err := BearingDeg(lot[0], dest)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "round-trip bearing", b, 90, 0.001)
	if _, err := Destination(lot[0], 90, -1); err == nil {
		t.Error("negative distance accepted")
	}
}

func TestTrackLength(t *testing.T) {
	closed := append(append([]Point{}, lot...), lot[0])
	length, err := TrackLengthM(closed)
	if err != nil {
		t.Fatal(err)
	}
	per, err := PerimeterM(lot)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "closed track = perimeter", length, per, 1e-9)
	if _, err := TrackLengthM(lot[:1]); err == nil {
		t.Error("single-point track accepted")
	}
}

func TestAreaLotAboutOneHectare(t *testing.T) {
	sph, err := AreaSphericalHa(lot)
	if err != nil {
		t.Fatal(err)
	}
	pla, err := AreaPlanarHa(lot)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "spherical ha", sph, 0.9987, 0.001)
	near(t, "planar ha", pla, 0.9987, 0.001)
	// At farm scale the two methods must agree closely.
	near(t, "spherical vs planar", sph, pla, 0.0001)
}

func TestAreaOrientationAndClosure(t *testing.T) {
	base, _ := AreaSphericalHa(lot)
	reversed := []Point{lot[3], lot[2], lot[1], lot[0]}
	rev, err := AreaSphericalHa(reversed)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "reversed ring", rev, base, 1e-12)
	closed := append(append([]Point{}, lot...), lot[0])
	cl, err := AreaPlanarHa(closed)
	if err != nil {
		t.Fatal(err)
	}
	pla, _ := AreaPlanarHa(lot)
	near(t, "closed ring", cl, pla, 1e-12)
	if _, err := AreaSphericalHa(lot[:2]); err == nil {
		t.Error("2-point ring accepted")
	}
}

func TestPerimeterLot(t *testing.T) {
	per, err := PerimeterM(lot)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "perimeter m", per, 399.75, 0.1)
}

func TestCentroidLot(t *testing.T) {
	c, err := Centroid(lot)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "centroid lat", c.Lat, 4.270450, 1e-9)
	near(t, "centroid lon", c.Lon, -75.929550, 1e-9)
}

func TestCentroidDegenerate(t *testing.T) {
	// Collinear ring: zero area, falls back to the vertex mean.
	line := []Point{{Lat: 4.27, Lon: -75.93}, {Lat: 4.27, Lon: -75.929}, {Lat: 4.27, Lon: -75.928}}
	c, err := Centroid(line)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "degenerate lat", c.Lat, 4.27, 1e-12)
	near(t, "degenerate lon", c.Lon, -75.929, 1e-12)
}

func TestPointInPolygon(t *testing.T) {
	cases := []struct {
		name string
		p    Point
		want bool
	}{
		{"centre", Point{Lat: 4.270450, Lon: -75.929550}, true},
		{"outside north", Point{Lat: 4.271500, Lon: -75.929550}, false},
		{"outside west", Point{Lat: 4.270450, Lon: -75.931000}, false},
		{"vertex", lot[0], true},
		{"edge midpoint", Point{Lat: 4.270000, Lon: -75.929550}, true},
	}
	for _, c := range cases {
		got, err := PointInPolygon(c.p, lot)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestPointInPolygonConcave(t *testing.T) {
	// L-shaped lot: the notch must read as outside.
	lShape := []Point{
		{Lat: 0, Lon: 0}, {Lat: 0, Lon: 2}, {Lat: 1, Lon: 2},
		{Lat: 1, Lon: 1}, {Lat: 2, Lon: 1}, {Lat: 2, Lon: 0},
	}
	in, _ := PointInPolygon(Point{Lat: 0.5, Lon: 1.5}, lShape)
	out, _ := PointInPolygon(Point{Lat: 1.5, Lon: 1.5}, lShape)
	if !in || out {
		t.Errorf("concave: in=%v out=%v", in, out)
	}
}

func TestBounds(t *testing.T) {
	b, err := Bounds(lot)
	if err != nil {
		t.Fatal(err)
	}
	if b.MinLat != 4.27 || b.MaxLon != -75.9291 {
		t.Errorf("bounds = %+v", b)
	}
	if !b.Contains(lot[2]) || b.Contains(Point{Lat: 5, Lon: -75.93}) {
		t.Error("Contains wrong")
	}
}

func TestSummarize(t *testing.T) {
	s, err := Summarize(Polygon{Name: "Lote café 1", Ring: lot})
	if err != nil {
		t.Fatal(err)
	}
	if s.Vertices != 4 || s.Name != "Lote café 1" {
		t.Errorf("summary = %+v", s)
	}
	near(t, "summary ha", s.AreaSphericalHa, 0.9987, 0.001)
}

func TestGPXFixture(t *testing.T) {
	f, err := os.Open("testdata/lote_cafe.gpx")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	doc, err := ReadGPX(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Waypoints) != 2 || len(doc.Tracks) != 1 || len(doc.Tracks[0].Points) != 5 {
		t.Fatalf("doc = %+v", doc)
	}
	if doc.Waypoints[0].Name != "Casa" || doc.Waypoints[0].Ele != 1610 {
		t.Errorf("waypoint = %+v", doc.Waypoints[0])
	}
	// The closed boundary track measures the lot perimeter.
	length, err := TrackLengthM(doc.Tracks[0].Points)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "fixture track length", length, 399.75, 0.1)
}

func TestGPXRoundTrip(t *testing.T) {
	doc := Document{
		Name:      "Finca",
		Waypoints: []Point{{Lat: 4.27045, Lon: -75.92955, Ele: 1610, Name: "Casa"}},
		Tracks:    []Track{{Name: "Camino", Points: lot[:2]}},
		Polygons:  []Polygon{{Name: "Lote café 1", Ring: lot}},
	}
	var buf bytes.Buffer
	if err := WriteGPX(&buf, doc); err != nil {
		t.Fatal(err)
	}
	back, err := ReadGPX(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if back.Name != "Finca" || len(back.Waypoints) != 1 || len(back.Tracks) != 2 {
		t.Fatalf("round trip = %+v", back)
	}
	// Polygon returns as a closed track (GPX has no polygon element).
	polyTrack := back.Tracks[1]
	if len(polyTrack.Points) != 5 || polyTrack.Points[0] != polyTrack.Points[4] {
		t.Errorf("polygon track = %+v", polyTrack)
	}
	area, err := AreaSphericalHa(polyTrack.Points)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "round-trip area", area, 0.9987, 0.001)
}

func TestGPXInvalid(t *testing.T) {
	if _, err := ReadGPX(strings.NewReader("<gpx><wpt lat=\"999\" lon=\"0\"/></gpx>")); err == nil {
		t.Error("invalid waypoint latitude accepted")
	}
	if _, err := ReadGPX(strings.NewReader("not xml")); err == nil {
		t.Error("garbage accepted")
	}
}

func TestKMLFixture(t *testing.T) {
	f, err := os.Open("testdata/lote_cafe.kml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	doc, err := ReadKML(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Waypoints) != 1 || len(doc.Tracks) != 1 || len(doc.Polygons) != 1 {
		t.Fatalf("doc = %+v", doc)
	}
	// Placemarks inside the Folder were found, ring closure accepted.
	s, err := Summarize(doc.Polygons[0])
	if err != nil {
		t.Fatal(err)
	}
	if s.Name != "Lote café 1" || s.Vertices != 4 {
		t.Errorf("summary = %+v", s)
	}
	near(t, "KML lot ha", s.AreaSphericalHa, 0.9987, 0.001)
}

func TestKMLRoundTrip(t *testing.T) {
	doc := Document{
		Name:      "Finca & lote <1>",
		Waypoints: []Point{{Lat: 4.27045, Lon: -75.92955, Ele: 1610, Name: "Casa"}},
		Tracks:    []Track{{Name: "Camino", Points: lot[:3]}},
		Polygons:  []Polygon{{Name: "Lote café 1", Ring: lot}},
	}
	var buf bytes.Buffer
	if err := WriteKML(&buf, doc); err != nil {
		t.Fatal(err)
	}
	back, err := ReadKML(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if back.Name != doc.Name || len(back.Waypoints) != 1 ||
		len(back.Tracks) != 1 || len(back.Polygons) != 1 {
		t.Fatalf("round trip = %+v", back)
	}
	near(t, "waypoint lat", back.Waypoints[0].Lat, 4.27045, 1e-8)
	area, err := AreaPlanarHa(back.Polygons[0].Ring)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "round-trip area", area, 0.9987, 0.001)
}

func TestKMLInvalid(t *testing.T) {
	bad := `<kml><Document><Placemark><name>x</name>` +
		`<Point><coordinates>no-es-coordenada</coordinates></Point></Placemark></Document></kml>`
	if _, err := ReadKML(strings.NewReader(bad)); err == nil {
		t.Error("bad coordinate accepted")
	}
}

func TestIDWExactSampleWins(t *testing.T) {
	v, err := IDW(soilSamples[0].Point, soilSamples, 2)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "exact sample", v, 5.1, 1e-12)
}

func TestIDWMidpointAndBounds(t *testing.T) {
	two := []Sample{
		{Point: Point{Lat: 4.27, Lon: -75.93}, Value: 4},
		{Point: Point{Lat: 4.27, Lon: -75.92}, Value: 6},
	}
	v, err := IDW(Point{Lat: 4.27, Lon: -75.925}, two, 2)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "midpoint", v, 5, 1e-9)
	// Any IDW estimate stays within the sample range.
	v, err = IDW(Point{Lat: 4.27045, Lon: -75.9297}, soilSamples, 2)
	if err != nil {
		t.Fatal(err)
	}
	if v < 4.9 || v > 5.9 {
		t.Errorf("IDW %v outside sample range", v)
	}
	if _, err := IDW(lot[0], nil, 2); err == nil {
		t.Error("empty samples accepted")
	}
	if _, err := IDW(lot[0], soilSamples, 0); err == nil {
		t.Error("zero power accepted")
	}
}

func lotGrid(t *testing.T) Grid {
	t.Helper()
	g, err := IDWGrid(soilSamples, GridSpec{
		Bounds: BBox{MinLat: 4.270000, MinLon: -75.930000, MaxLat: 4.270900, MaxLon: -75.929100},
		NX:     10, NY: 10, Power: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestIDWGrid(t *testing.T) {
	g := lotGrid(t)
	if len(g.Values) != 100 {
		t.Fatalf("values = %d", len(g.Values))
	}
	if g.Min < 4.9 || g.Max > 5.9 || g.Min >= g.Max {
		t.Errorf("min/max = %v/%v", g.Min, g.Max)
	}
	// North-east corner cell is nearest the pH 5.9 sample, so it must
	// read higher than the south-west cell (nearest pH 5.1).
	if g.ValueAt(9, 0) <= g.ValueAt(0, 9) {
		t.Errorf("NE %v should exceed SW %v", g.ValueAt(9, 0), g.ValueAt(0, 9))
	}
	// Cell centres stay inside the bounds.
	c := g.CellCentre(0, 0)
	if !g.Spec.Bounds.Contains(c) {
		t.Errorf("centre %+v outside bounds", c)
	}
	if _, err := IDWGrid(soilSamples, GridSpec{NX: 0, NY: 5, Power: 2}); err == nil {
		t.Error("zero-width grid accepted")
	}
}

func TestGridCSV(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteGridCSV(&buf, lotGrid(t)); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 101 || lines[0] != "lat,lon,value" {
		t.Fatalf("csv lines = %d, header %q", len(lines), lines[0])
	}
}

func TestGridSVG(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteGridSVG(&buf, lotGrid(t), "pH del suelo — lote café", 400); err != nil {
		t.Fatal(err)
	}
	svg := buf.String()
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, "</svg>") {
		t.Error("not an SVG document")
	}
	if n := strings.Count(svg, "<rect"); n != 100 {
		t.Errorf("rects = %d, want 100", n)
	}
	if !strings.Contains(svg, "pH del suelo") || !strings.Contains(svg, "min ") {
		t.Error("title or legend missing")
	}
}

// TestOracleParity compares Go results with the independent Python
// stdlib oracle (oracle not shipped -> testdata/oracle.json).
func TestOracleParity(t *testing.T) {
	raw, err := os.ReadFile("testdata/oracle.json")
	if err != nil {
		t.Fatal(err)
	}
	var o struct {
		Lot             []Point  `json:"lot"`
		Samples         []Sample `json:"samples"`
		Query           Point    `json:"query"`
		DistanceABM     float64  `json:"distance_ab_m"`
		BearingABDeg    float64  `json:"bearing_ab_deg"`
		BearingADDeg    float64  `json:"bearing_ad_deg"`
		PerimeterM      float64  `json:"perimeter_m"`
		AreaSphericalHa float64  `json:"area_spherical_ha"`
		AreaPlanarHa    float64  `json:"area_planar_ha"`
		Centroid        Point    `json:"centroid"`
		IDWQueryPower2  float64  `json:"idw_query_power2"`
		IDWQueryPower1  float64  `json:"idw_query_power1"`
	}
	if err := json.Unmarshal(raw, &o); err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		name string
		got  func() (float64, error)
		want float64
	}{
		{"distance AB", func() (float64, error) { return HaversineM(o.Lot[0], o.Lot[1]) }, o.DistanceABM},
		{"bearing AB", func() (float64, error) { return BearingDeg(o.Lot[0], o.Lot[1]) }, o.BearingABDeg},
		{"bearing AD", func() (float64, error) { return BearingDeg(o.Lot[0], o.Lot[3]) }, o.BearingADDeg},
		{"perimeter", func() (float64, error) { return PerimeterM(o.Lot) }, o.PerimeterM},
		{"area spherical", func() (float64, error) { return AreaSphericalHa(o.Lot) }, o.AreaSphericalHa},
		{"area planar", func() (float64, error) { return AreaPlanarHa(o.Lot) }, o.AreaPlanarHa},
		{"idw p=2", func() (float64, error) { return IDW(o.Query, o.Samples, 2) }, o.IDWQueryPower2},
		{"idw p=1", func() (float64, error) { return IDW(o.Query, o.Samples, 1) }, o.IDWQueryPower1},
	}
	for _, c := range checks {
		got, err := c.got()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		// Relative tolerance 1e-9: both sides use IEEE doubles.
		near(t, "oracle "+c.name, got, c.want, math.Max(1e-9, math.Abs(c.want)*1e-9))
	}
	cen, err := Centroid(o.Lot)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "oracle centroid lat", cen.Lat, o.Centroid.Lat, 1e-12)
	near(t, "oracle centroid lon", cen.Lon, o.Centroid.Lon, 1e-12)
}
