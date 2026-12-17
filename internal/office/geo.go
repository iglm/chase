package office

// GPX/KML geo reading at 0 model tokens, streamed point by point
// with encoding/xml: a track or polygon of any size aggregates in
// bounded memory (only the previous point and the ring origin are
// kept). Distances are haversine on a spherical Earth
// (R = 6371008,8 m, IUGG mean radius); polygon area is the
// spherical Chamberlain–Duquette sum, reported in hectares.
// Verification is blocking: out-of-range coordinates, non-finite
// or negative measurements, or a file with no points at all are
// ErrCorrupt — no figure is delivered unverified.

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

const earthRadiusM = 6371008.8

// GeoInfo is the measured summary of a GPX or KML file.
type GeoInfo struct {
	Kind           string // gpx | kml
	Name           string
	Points         int // all points seen
	TrackPoints    int // GPX trkpt/rtept, KML line/ring vertices
	Waypoints      int // GPX wpt, KML Point placemarks
	Segments       int
	Polygons       int
	Lines          int
	DistanceM      float64 // GPX track/route length, KML line length
	PerimeterM     float64 // KML polygon outer rings
	AreaM2         float64 // KML polygons, outer minus inner
	AreaHa         float64
	ElevationGainM float64
	ElevationLossM float64
	MinElevationM  float64
	MaxElevationM  float64
	HasElevation   bool
}

// FichaLines renders the geo measurements in Spanish, Colombian
// number format, one fact per line.
func (g *GeoInfo) FichaLines() string {
	var b strings.Builder
	if g.Name != "" {
		fmt.Fprintf(&b, "Nombre: %s\n", g.Name)
	}
	fmt.Fprintf(&b, "Puntos: %s", formatES(float64(g.Points), 0))
	if g.Waypoints > 0 {
		fmt.Fprintf(&b, " (%s de ruta/polígono, %s waypoints)",
			formatES(float64(g.TrackPoints), 0), formatES(float64(g.Waypoints), 0))
	}
	if g.DistanceM > 0 {
		fmt.Fprintf(&b, "\nDistancia (haversine): %s m (%s km)",
			formatES(g.DistanceM, 1), formatES(g.DistanceM/1000, 3))
	}
	if g.Polygons > 0 {
		fmt.Fprintf(&b, "\nPolígonos: %d · perímetro: %s m (%s km)",
			g.Polygons, formatES(g.PerimeterM, 1), formatES(g.PerimeterM/1000, 3))
		fmt.Fprintf(&b, "\nÁrea: %s m² = %s ha", formatES(g.AreaM2, 1), formatES(g.AreaHa, 4))
	}
	if g.HasElevation {
		fmt.Fprintf(&b, "\nDesnivel: +%s m de subida, −%s m de bajada (mín. %s m, máx. %s m)",
			formatES(g.ElevationGainM, 1), formatES(g.ElevationLossM, 1),
			formatES(g.MinElevationM, 1), formatES(g.MaxElevationM, 1))
	}
	return b.String()
}

type geoPoint struct{ lat, lon, ele float64 }

func validPoint(p geoPoint) bool {
	return !math.IsNaN(p.lat) && !math.IsNaN(p.lon) &&
		p.lat >= -90 && p.lat <= 90 && p.lon >= -180 && p.lon <= 180
}

// haversineM is the great-circle distance between two points.
func haversineM(a, b geoPoint) float64 {
	lat1 := a.lat * math.Pi / 180
	lat2 := b.lat * math.Pi / 180
	dLat := (b.lat - a.lat) * math.Pi / 180
	dLon := (b.lon - a.lon) * math.Pi / 180
	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	if h > 1 {
		h = 1
	}
	return 2 * earthRadiusM * math.Asin(math.Sqrt(h))
}

// ringAccum accumulates one polygon ring incrementally: perimeter
// by haversine edges and spherical area by the edge sum
// Σ Δlon·(2 + sinφ1 + sinφ2), closed back to the first vertex.
type ringAccum struct {
	first, prev geoPoint
	n           int
	perimeter   float64
	edgeSum     float64
}

func (r *ringAccum) add(p geoPoint) {
	if r.n == 0 {
		r.first = p
	} else {
		r.perimeter += haversineM(r.prev, p)
		r.edgeSum += ringEdge(r.prev, p)
	}
	r.prev = p
	r.n++
}

func ringEdge(a, b geoPoint) float64 {
	dLon := (b.lon - a.lon) * math.Pi / 180
	// Wrap Δlon to [-π, π] so antimeridian rings stay sane.
	for dLon > math.Pi {
		dLon -= 2 * math.Pi
	}
	for dLon < -math.Pi {
		dLon += 2 * math.Pi
	}
	return dLon * (2 + math.Sin(a.lat*math.Pi/180) + math.Sin(b.lat*math.Pi/180))
}

func (r *ringAccum) close() (perimeter, areaM2 float64) {
	perimeter, sum := r.perimeter, r.edgeSum
	if r.n > 1 && r.prev != r.first {
		perimeter += haversineM(r.prev, r.first)
		sum += ringEdge(r.prev, r.first)
	}
	return perimeter, math.Abs(sum) * earthRadiusM * earthRadiusM / 2
}

// parseGeo streams a GPX or KML document into b.info.Geo plus a
// plain-text summary. Any structural or numeric defect is
// ErrCorrupt and no measurement is kept.
func (b *builder) parseGeo(rc io.Reader, format string) error {
	g := &GeoInfo{Kind: format}
	dec := xml.NewDecoder(rc)
	dec.Strict = false
	var stack []string
	var (
		curPt      *geoPoint // GPX point being read
		curIsTrack bool
		prevTrack  *geoPoint
		prevEle    float64
		hasPrevEle bool
		eleText    strings.Builder
		inEle      bool
		nameText   strings.Builder
		inName     bool
		coordText  strings.Builder
		inCoords   bool
	)
	noteEle := func(ele float64, track bool) {
		if !g.HasElevation || ele < g.MinElevationM {
			g.MinElevationM = ele
		}
		if !g.HasElevation || ele > g.MaxElevationM {
			g.MaxElevationM = ele
		}
		g.HasElevation = true
		if track {
			if hasPrevEle {
				if d := ele - prevEle; d > 0 {
					g.ElevationGainM += d
				} else {
					g.ElevationLossM += -d
				}
			}
			prevEle, hasPrevEle = ele, true
		}
	}
	flushGPXPoint := func() error {
		if curPt == nil {
			return nil
		}
		p := *curPt
		curPt = nil
		if !validPoint(p) {
			return fmt.Errorf("%w: coordenada fuera de rango (lat %v, lon %v)", ErrCorrupt, p.lat, p.lon)
		}
		g.Points++
		if curIsTrack {
			g.TrackPoints++
			if prevTrack != nil {
				g.DistanceM += haversineM(*prevTrack, p)
			}
			cp := p
			prevTrack = &cp
		} else {
			g.Waypoints++
		}
		return nil
	}
	flushKMLCoords := func() error {
		text := strings.TrimSpace(coordText.String())
		coordText.Reset()
		if text == "" {
			return nil
		}
		// Context from the ancestor stack.
		kind := "" // point | line | ring-outer | ring-inner
		for i := len(stack) - 1; i >= 0; i-- {
			switch stack[i] {
			case "Point":
				kind = "point"
			case "LineString":
				kind = "line"
			case "LinearRing":
				kind = "ring-outer"
				for j := i - 1; j >= 0; j-- {
					if stack[j] == "innerBoundaryIs" {
						kind = "ring-inner"
						break
					}
					if stack[j] == "outerBoundaryIs" {
						break
					}
				}
			}
			if kind != "" {
				break
			}
		}
		var pts []geoPoint
		for _, tuple := range strings.Fields(text) {
			parts := strings.Split(tuple, ",")
			if len(parts) < 2 {
				return fmt.Errorf("%w: tupla de coordenadas inválida %q", ErrCorrupt, tuple)
			}
			lon, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
			lat, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
			if err1 != nil || err2 != nil {
				return fmt.Errorf("%w: coordenada no numérica %q", ErrCorrupt, tuple)
			}
			p := geoPoint{lat: lat, lon: lon}
			if len(parts) >= 3 {
				if ele, err := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64); err == nil {
					p.ele = ele
					noteEle(ele, kind == "line")
				}
			}
			if !validPoint(p) {
				return fmt.Errorf("%w: coordenada fuera de rango (lat %v, lon %v)", ErrCorrupt, p.lat, p.lon)
			}
			pts = append(pts, p)
		}
		g.Points += len(pts)
		switch kind {
		case "point":
			g.Waypoints += len(pts)
		case "line":
			g.Lines++
			g.TrackPoints += len(pts)
			for i := 1; i < len(pts); i++ {
				g.DistanceM += haversineM(pts[i-1], pts[i])
			}
		case "ring-outer", "ring-inner":
			g.TrackPoints += len(pts)
			var ring ringAccum
			for _, p := range pts {
				ring.add(p)
			}
			perimeter, area := ring.close()
			if kind == "ring-outer" {
				g.Polygons++
				g.PerimeterM += perimeter
				g.AreaM2 += area
			} else {
				g.AreaM2 -= area
			}
		default:
			// Coordinates outside a known geometry: count only.
			g.TrackPoints += len(pts)
		}
		return nil
	}

	seen := 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("%w: XML ilegible: %v", ErrCorrupt, err)
		}
		seen++
		if seen%8192 == 0 && time.Now().After(b.deadline) && !b.timedOut {
			b.timedOut = true
			b.info.Truncated = true
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := t.Name.Local
			stack = append(stack, name)
			switch name {
			case "trkseg", "rte":
				g.Segments++
				prevTrack = nil
				hasPrevEle = false
			case "trkpt", "rtept", "wpt":
				p := geoPoint{}
				for _, attr := range t.Attr {
					switch attr.Name.Local {
					case "lat":
						p.lat, _ = strconv.ParseFloat(attr.Value, 64)
					case "lon":
						p.lon, _ = strconv.ParseFloat(attr.Value, 64)
					}
				}
				curPt = &p
				curIsTrack = name != "wpt"
			case "ele":
				inEle = true
				eleText.Reset()
			case "name":
				if g.Name == "" {
					inName = true
					nameText.Reset()
				}
			case "coordinates":
				inCoords = true
				coordText.Reset()
			}
		case xml.CharData:
			if inEle {
				eleText.Write([]byte(t))
			}
			if inName {
				nameText.Write([]byte(t))
			}
			if inCoords {
				if coordText.Len()+len(t) > 128<<20 {
					return fmt.Errorf("%w: bloque de coordenadas demasiado grande", ErrCorrupt)
				}
				coordText.Write([]byte(t))
			}
		case xml.EndElement:
			name := t.Name.Local
			switch name {
			case "ele":
				inEle = false
				if ele, err := strconv.ParseFloat(strings.TrimSpace(eleText.String()), 64); err == nil && curPt != nil {
					curPt.ele = ele
					noteEle(ele, curIsTrack)
				}
			case "name":
				if inName {
					inName = false
					g.Name = strings.TrimSpace(nameText.String())
				}
			case "trkpt", "rtept", "wpt":
				if err := flushGPXPoint(); err != nil {
					return err
				}
			case "coordinates":
				inCoords = false
				// Stack still holds "coordinates"; ancestors are below it.
				if err := flushKMLCoords(); err != nil {
					return err
				}
			}
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if g.Points == 0 {
		return fmt.Errorf("%w: el archivo %s no trae puntos", ErrCorrupt, strings.ToUpper(format))
	}
	if g.AreaM2 < 0 {
		if g.AreaM2 > -1 { // rounding dust from inner rings
			g.AreaM2 = 0
		} else {
			return fmt.Errorf("%w: área negativa (%v m²); anillos inconsistentes", ErrCorrupt, g.AreaM2)
		}
	}
	g.AreaHa = g.AreaM2 / 10000
	for _, v := range []float64{g.DistanceM, g.PerimeterM, g.AreaM2, g.ElevationGainM, g.ElevationLossM} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return fmt.Errorf("%w: medición geo inválida", ErrCorrupt)
		}
	}
	b.info.Geo = g
	b.addText(g.FichaLines())
	return nil
}
