// Package campogeo cosecha ideas de ATAK/Meshtastic sin copiar su código:
// intercambio abierto GPX/KML para puntos de campo, solo biblioteca estándar.
package campogeo

import (
	"encoding/xml"
	"fmt"
	"html"
	"sort"
	"strings"
	"time"
)

// Point es un punto de campo con vencimiento visible: una posición vieja
// nunca se presenta como actual.
type Point struct {
	Name      string
	Lat       float64
	Lon       float64
	EleM      float64
	Time      time.Time
	Kind      string // lote, sensor, visita, alerta, persona
	Note      string
	ExpiresAt time.Time
}

func (p Point) Validate() error {
	if p.Lat < -90 || p.Lat > 90 {
		return fmt.Errorf("latitud fuera de rango: %v", p.Lat)
	}
	if p.Lon < -180 || p.Lon > 180 {
		return fmt.Errorf("longitud fuera de rango: %v", p.Lon)
	}
	return nil
}

// AgeText dice en español sencillo qué tan viejo es el dato.
func (p Point) AgeText(now time.Time) string {
	if p.Time.IsZero() {
		return "sin hora"
	}
	d := now.Sub(p.Time)
	if d < 0 {
		return "hora futura, revisar reloj"
	}
	switch {
	case d < time.Minute:
		return "ahora"
	case d < time.Hour:
		return fmt.Sprintf("hace %d min", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("hace %d h", int(d.Hours()))
	default:
		return fmt.Sprintf("hace %d días", int(d.Hours()/24))
	}
}

func (p Point) Expired(now time.Time) bool {
	return !p.ExpiresAt.IsZero() && now.After(p.ExpiresAt)
}

type gpxFile struct {
	XMLName xml.Name   `xml:"gpx"`
	Wpts    []gpxPoint `xml:"wpt"`
	TrkPts  []gpxPoint `xml:"trk>trkseg>trkpt"`
}
type gpxPoint struct {
	Lat  float64 `xml:"lat,attr"`
	Lon  float64 `xml:"lon,attr"`
	Ele  float64 `xml:"ele"`
	Name string  `xml:"name"`
	Desc string  `xml:"desc"`
	Type string  `xml:"type"`
	Time string  `xml:"time"`
}

// ParseGPX lee waypoints y trackpoints GPX abiertos. No ejecuta nada del archivo.
func ParseGPX(data []byte) ([]Point, error) {
	var f gpxFile
	if err := xml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("GPX no válido: %w", err)
	}
	all := append(append([]gpxPoint{}, f.Wpts...), f.TrkPts...)
	points := make([]Point, 0, len(all))
	for _, g := range all {
		p := Point{Name: strings.TrimSpace(g.Name), Lat: g.Lat, Lon: g.Lon, EleM: g.Ele, Kind: strings.TrimSpace(g.Type), Note: strings.TrimSpace(g.Desc)}
		if g.Time != "" {
			if t, err := time.Parse(time.RFC3339, g.Time); err == nil {
				p.Time = t
			}
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		points = append(points, p)
	}
	sort.Slice(points, func(i, j int) bool { return points[i].Time.Before(points[j].Time) })
	return points, nil
}

func esc(s string) string { return html.EscapeString(s) }

// ExportGPX escribe GPX 1.1 sencillo para celular, GPS, ATAK o QGIS.
func ExportGPX(points []Point) (string, error) {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<gpx version="1.1" creator="Chase" xmlns="http://www.topografix.com/GPX/1/1">` + "\n")
	for _, p := range points {
		if err := p.Validate(); err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "  <wpt lat=\"%f\" lon=\"%f\">\n", p.Lat, p.Lon)
		if p.EleM != 0 {
			fmt.Fprintf(&b, "    <ele>%.1f</ele>\n", p.EleM)
		}
		if !p.Time.IsZero() {
			fmt.Fprintf(&b, "    <time>%s</time>\n", p.Time.UTC().Format(time.RFC3339))
		}
		fmt.Fprintf(&b, "    <name>%s</name>\n", esc(p.Name))
		if p.Note != "" {
			fmt.Fprintf(&b, "    <desc>%s</desc>\n", esc(p.Note))
		}
		if p.Kind != "" {
			fmt.Fprintf(&b, "    <type>%s</type>\n", esc(p.Kind))
		}
		b.WriteString("  </wpt>\n")
	}
	b.WriteString("</gpx>\n")
	return b.String(), nil
}

// ExportKML escribe KML sencillo para Google Earth o ATAK.
func ExportKML(points []Point) (string, error) {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<kml xmlns="http://www.opengis.net/kml/2.2"><Document><name>Chase campo</name>` + "\n")
	for _, p := range points {
		if err := p.Validate(); err != nil {
			return "", err
		}
		b.WriteString("  <Placemark>\n")
		fmt.Fprintf(&b, "    <name>%s</name>\n", esc(p.Name))
		desc := p.Note
		if p.Kind != "" {
			desc = strings.TrimSpace(p.Kind + " " + desc)
		}
		if desc != "" {
			fmt.Fprintf(&b, "    <description>%s</description>\n", esc(desc))
		}
		fmt.Fprintf(&b, "    <Point><coordinates>%f,%f,%.1f</coordinates></Point>\n", p.Lon, p.Lat, p.EleM)
		b.WriteString("  </Placemark>\n")
	}
	b.WriteString("</Document></kml>\n")
	return b.String(), nil
}
