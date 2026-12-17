package campogeo

import (
	"strings"
	"testing"
	"time"
)

func TestGPXRoundTripYEdad(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	p := Point{Name: "Lote <La Esperanza>", Lat: 4.31, Lon: -75.85, EleM: 1450, Time: now.Add(-2 * time.Hour), Kind: "lote", Note: "café & plátano"}
	gpx, err := ExportGPX([]Point{p})
	if err != nil { t.Fatal(err) }
	if strings.Contains(gpx, "<La Esperanza>") { t.Fatal("nombre sin escapar") }
	got, err := ParseGPX([]byte(gpx))
	if err != nil { t.Fatal(err) }
	if len(got) != 1 || got[0].Kind != "lote" || got[0].AgeText(now) != "hace 2 h" {
		t.Fatalf("round trip inesperado: %+v edad=%s", got, got[0].AgeText(now))
	}
	kml, err := ExportKML([]Point{p})
	if err != nil { t.Fatal(err) }
	if !strings.Contains(kml, "-75.850000,4.310000") { t.Fatalf("KML sin coordenadas lon,lat: %s", kml) }
}

func TestValidateYVencido(t *testing.T) {
	if err := (Point{Lat: 91}).Validate(); err == nil { t.Fatal("latitud mala aceptada") }
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	p := Point{ExpiresAt: now.Add(-time.Minute)}
	if !p.Expired(now) { t.Fatal("punto vencido no detectado") }
}
