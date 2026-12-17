package tramo150campo

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"
)

func TestDictation(t *testing.T) {
	r, missing := ParseDictation("lote 3, café con roya, dosis 500 cc, conteo 42", time.Now())
	if r.Lot != "3" || r.Pest != "roya" || r.Dose != 500 || r.Unit != "cc" || r.Count != 42 || len(missing) != 0 {
		t.Fatalf("%+v %v", r, missing)
	}
	_, missing = ParseDictation("algo pasó", time.Now())
	if len(missing) != 2 {
		t.Fatalf("%v", missing)
	}
}

func TestPackGPXKML(t *testing.T) {
	data := []byte("mapa")
	sum := sha256.Sum256(data)
	p := MapPack{"finca", []PackFile{{"base.mbtiles", hex.EncodeToString(sum[:]), 4}}}
	open := func(string) (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("mapa")), nil }
	if err := VerifyPack(p, open); err != nil {
		t.Fatal(err)
	}
	p.Files[0].SHA256 = strings.Repeat("0", 64)
	if err := VerifyPack(p, open); err == nil {
		t.Fatal("pack corrupto aceptado")
	}
	pts := []TrackPoint{{4.5, -75.7, time.Unix(0, 0), "broca <aquí>", "3"}}
	if !strings.Contains(GPX("visita", pts), "broca &lt;aquí&gt;") {
		t.Fatal(GPX("visita", pts))
	}
	if !strings.Contains(KML("visita", pts), "-75.700000,4.500000") {
		t.Fatal(KML("visita", pts))
	}
}

func TestGeofenceWeather(t *testing.T) {
	tr := NewFenceTracker([]Geofence{{"lote3", 4.5, -75.7, 100}})
	t0 := time.Unix(0, 0)
	if ev := tr.Update(4.5, -75.7, t0); len(ev) != 1 || !ev[0].Enter {
		t.Fatalf("%v", ev)
	}
	ev := tr.Update(4.6, -75.7, t0.Add(30*time.Minute))
	if len(ev) != 1 || ev[0].Enter || tr.Total["lote3"] != 30*time.Minute {
		t.Fatalf("%v %v", ev, tr.Total)
	}
	days := []WeatherDay{{TMin: 15, TMax: 25, LeafWetH: 25}, {TMin: 10, TMax: 20, LeafWetH: 20}}
	if DegreeDays(days, 10) != 15 {
		t.Fatal(DegreeDays(days, 10))
	}
	if lvl, _ := DiseaseRiskSimple(days); lvl != "alto" {
		t.Fatal(lvl)
	}
}

func TestLoRaCalibrationIrrigation(t *testing.T) {
	s := NewStoreForward()
	now := time.Now()
	s.Receive(LoRaMsg{ID: "1", Payload: "normal", At: now})
	s.Receive(LoRaMsg{ID: "2", Payload: "alerta", Urgent: true, At: now.Add(time.Minute)})
	if s.Receive(LoRaMsg{ID: "1", Payload: "dup"}) {
		t.Fatal("duplicado aceptado")
	}
	if p := s.Pending(); len(p) != 2 || p[0].ID != "2" {
		t.Fatalf("%+v", p)
	}
	s.Ack("2")
	if len(s.Pending()) != 1 {
		t.Fatal("ack no retiró")
	}
	cal, err := Calibrate("humedad", []float64{0, 50, 100}, []float64{5, 55, 105}, now)
	if err != nil || cal.Correct(50) != 55 || cal.RMSE != 0 {
		t.Fatalf("%+v %v", cal, err)
	}
	if !AdviseIrrigation(20, 35, 0, 0).Water {
		t.Fatal("seco sin riego")
	}
	if AdviseIrrigation(20, 35, 0, 15).Water {
		t.Fatal("riego con lluvia anunciada")
	}
	if AdviseIrrigation(60, 35, 0, 0).Water {
		t.Fatal("riego húmedo")
	}
}

func TestDroneEnergySync(t *testing.T) {
	wp, err := FlightGrid(4.500, -75.700, 4.501, -75.699, 30)
	if err != nil || len(wp) < 4 {
		t.Fatalf("%v %v", wp, err)
	}
	eb, err := SizeNode(1, 24, 0.1, 100, 5, 3)
	if err != nil || eb.DailyWh < 26 || eb.AutonomyDays > 3.1 {
		t.Fatalf("%+v %v", eb, err)
	}
	local := []SyncRecord{{ID: "a", Version: 1, Body: json.RawMessage(`{"x":1}`)}}
	remote := []SyncRecord{{ID: "a", Version: 1, Body: json.RawMessage(`{"x":2}`)},
		{ID: "b", Version: 1, Body: json.RawMessage(`{"y":1}`)}}
	merged, conflicts := MergeSync(local, remote)
	if len(merged) != 2 || len(conflicts) != 1 || string(conflicts[0].Local.Body) != `{"x":1}` {
		t.Fatalf("%+v %+v", merged, conflicts)
	}
}
