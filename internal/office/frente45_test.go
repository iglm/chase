package office

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// Frente 4: totales y líder por grupo en streaming sobre TODAS
// las filas, aunque la muestra guardada sea mínima.
func TestStreamingTotalsAndLeaderBeyondSample(t *testing.T) {
	var b strings.Builder
	b.WriteString("ciudad,producto,kilos\n")
	for i := 0; i < 20000; i++ {
		ciudad, kilos := "Cali", 1
		if i%2 == 0 {
			ciudad, kilos = "Sevilla", 3
		}
		fmt.Fprintf(&b, "%s,café,%d\n", ciudad, kilos)
	}
	doc, err := NewReader(Limits{MaxRows: 10}).ExtractBytes("ventas.csv", []byte(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Info.Rows != 20001 || doc.Info.RowsKept > 10 {
		t.Fatalf("filas=%d guardadas=%d", doc.Info.Rows, doc.Info.RowsKept)
	}
	var total float64
	for _, st := range doc.Info.Sheets[0].Numeric {
		if st.Header == "kilos" {
			total = st.Sum
		}
	}
	if total != 40000 { // 10000×3 + 10000×1
		t.Fatalf("total kilos=%v, esperaba 40000", total)
	}
	found := false
	for _, l := range doc.Info.Leaders {
		if l.GroupHeader == "ciudad" && l.ValueHeader == "kilos" {
			found = true
			if l.Leader != "Sevilla" || l.LeaderSum != 30000 || l.LeaderCount != 10000 {
				t.Fatalf("líder inesperado: %+v", l)
			}
		}
	}
	if !found {
		t.Fatalf("sin líder ciudad/kilos: %+v", doc.Info.Leaders)
	}
	if !strings.Contains(doc.Ficha(), "Líder en kilos por ciudad: Sevilla") {
		t.Fatalf("ficha sin líder:\n%s", doc.Ficha())
	}
}

// Frente 4 (Excel): el líder también sale del XLSX en streaming.
func TestXLSXLeader(t *testing.T) {
	data := zipFixture(t, map[string]string{
		"xl/workbook.xml": `<?xml version="1.0"?>
		<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"
		  xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
		<sheets><sheet name="Ventas" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0"?>
		<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
		<Relationship Id="rId1" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/sharedStrings.xml": `<?xml version="1.0"?>
		<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
		<si><t>producto</t></si><si><t>kilos</t></si><si><t>café</t></si><si><t>cacao</t></si></sst>`,
		"xl/worksheets/sheet1.xml": `<?xml version="1.0"?>
		<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
		<sheetData>
		<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row>
		<row r="2"><c r="A2" t="s"><v>2</v></c><c r="B2"><v>120</v></c></row>
		<row r="3"><c r="A3" t="s"><v>3</v></c><c r="B3"><v>80</v></c></row>
		<row r="4"><c r="A4" t="s"><v>2</v></c><c r="B4"><v>30</v></c></row>
		</sheetData></worksheet>`,
	})
	doc := mustExtract(t, "libro.xlsx", data)
	if len(doc.Info.Leaders) != 1 {
		t.Fatalf("líderes=%+v", doc.Info.Leaders)
	}
	l := doc.Info.Leaders[0]
	if l.Leader != "café" || l.LeaderSum != 150 || l.Groups != 2 {
		t.Fatalf("líder xlsx inesperado: %+v", l)
	}
}

// Frente 5 GPX: distancia haversine y desnivel.
func TestGPXHaversineAndElevation(t *testing.T) {
	gpx := `<?xml version="1.0"?>
	<gpx version="1.1" creator="test"><trk><name>Ruta finca</name><trkseg>
	<trkpt lat="0" lon="0"><ele>100</ele></trkpt>
	<trkpt lat="0" lon="0.01"><ele>150</ele></trkpt>
	<trkpt lat="0" lon="0.02"><ele>120</ele></trkpt>
	</trkseg></trk><wpt lat="0.001" lon="0.001"><ele>110</ele></wpt></gpx>`
	doc := mustExtract(t, "ruta.gpx", []byte(gpx))
	g := doc.Info.Geo
	if g == nil {
		t.Fatalf("sin Geo: %+v", doc.Info)
	}
	// 0,02° de longitud en el ecuador = 2223,9 m.
	if math.Abs(g.DistanceM-2223.9) > 1 {
		t.Fatalf("distancia=%v m", g.DistanceM)
	}
	if g.ElevationGainM != 50 || g.ElevationLossM != 30 {
		t.Fatalf("desnivel +%v/−%v", g.ElevationGainM, g.ElevationLossM)
	}
	if g.Points != 4 || g.TrackPoints != 3 || g.Waypoints != 1 || g.Name != "Ruta finca" {
		t.Fatalf("geo inesperado: %+v", g)
	}
	if !strings.Contains(doc.Ficha(), "Distancia (haversine)") ||
		!strings.Contains(doc.Ficha(), "Desnivel: +50") {
		t.Fatalf("ficha gpx:\n%s", doc.Ficha())
	}
}

// Frente 5 KML: área esférica en hectáreas y perímetro.
func TestKMLPolygonAreaHa(t *testing.T) {
	kml := `<?xml version="1.0"?>
	<kml xmlns="http://www.opengis.net/kml/2.2"><Document>
	<Placemark><name>Lote café</name><Polygon><outerBoundaryIs><LinearRing>
	<coordinates>0,0,0 0.01,0,0 0.01,0.01,0 0,0.01,0 0,0,0</coordinates>
	</LinearRing></outerBoundaryIs></Polygon></Placemark>
	</Document></kml>`
	doc := mustExtract(t, "lote.kml", []byte(kml))
	g := doc.Info.Geo
	if g == nil || g.Polygons != 1 {
		t.Fatalf("geo kml: %+v", g)
	}
	// Cuadrado de 0,01° en el ecuador: lado 1111,95 m,
	// área ≈ 123,64 ha, perímetro ≈ 4447,8 m.
	if math.Abs(g.AreaHa-123.64) > 0.5 {
		t.Fatalf("área=%v ha", g.AreaHa)
	}
	if math.Abs(g.PerimeterM-4447.8) > 2 {
		t.Fatalf("perímetro=%v m", g.PerimeterM)
	}
	if !strings.Contains(doc.Ficha(), "ha") {
		t.Fatalf("ficha kml:\n%s", doc.Ficha())
	}
}

// Verificación bloqueante geo: coordenada imposible o archivo
// sin puntos no entrega cifras.
func TestGeoBlockingVerification(t *testing.T) {
	bad := `<gpx><trk><trkseg><trkpt lat="95" lon="0"/></trkseg></trk></gpx>`
	if _, err := ExtractBytes("malo.gpx", []byte(bad)); err == nil {
		t.Fatal("lat 95 debió bloquearse")
	}
	empty := `<kml><Document></Document></kml>`
	if _, err := ExtractBytes("vacio.kml", []byte(empty)); err == nil {
		t.Fatal("KML sin puntos debió bloquearse")
	}
}
