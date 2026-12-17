// Package fieldgeo calcula GPX y KML localmente, sin red ni dependencias:
// distancia por segmentos (nunca salta entre segmentos), desnivel positivo
// con histéresis, área de polígonos con huecos y multipolígonos.
// XML con DOCTYPE o entidades se rechaza (anti-XXE): encoding/xml no
// resuelve entidades externas, pero el rechazo explícito es la puerta.
package fieldgeo

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const earthRadiusM = 6371000.0

// MaxInputBytes acota la lectura para no cargar archivos gigantes en RAM.
const MaxInputBytes = 32 << 20

func readSafeXML(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxInputBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxInputBytes {
		return nil, errors.New("fieldgeo: archivo demasiado grande")
	}
	upper := bytes.ToUpper(data)
	if bytes.Contains(upper, []byte("<!DOCTYPE")) || bytes.Contains(upper, []byte("<!ENTITY")) {
		return nil, errors.New("fieldgeo: DOCTYPE/entidades rechazados (anti-XXE)")
	}
	return data, nil
}

// Point es un punto de track o vértice.
type Point struct {
	Lat, Lon, Ele float64
	HasEle        bool
}

// GPXResult resume un GPX.
type GPXResult struct {
	Points       int
	Segments     int
	DistanceM    float64
	ElevationUpM float64 // desnivel positivo con histéresis
}

type gpxDoc struct {
	Tracks []struct {
		Segments []struct {
			Points []struct {
				Lat float64  `xml:"lat,attr"`
				Lon float64  `xml:"lon,attr"`
				Ele *float64 `xml:"ele"`
			} `xml:"trkpt"`
		} `xml:"trkseg"`
	} `xml:"trk"`
}

func haversineM(a, b Point) float64 {
	lat1, lat2 := a.Lat*math.Pi/180, b.Lat*math.Pi/180
	dLat := (b.Lat - a.Lat) * math.Pi / 180
	dLon := (b.Lon - a.Lon) * math.Pi / 180
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthRadiusM * math.Asin(math.Sqrt(h))
}

// ElevationGain suma solo subidas que superan el umbral de histéresis,
// para que el ruido del GPS (±1 m) no infle el desnivel.
func ElevationGain(eles []float64, thresholdM float64) float64 {
	if len(eles) == 0 {
		return 0
	}
	if thresholdM <= 0 {
		thresholdM = 3
	}
	gain, ref := 0.0, eles[0]
	for _, e := range eles[1:] {
		if e-ref >= thresholdM {
			gain += e - ref
			ref = e
		} else if ref-e >= thresholdM {
			ref = e
		}
	}
	return gain
}

// ParseGPX calcula distancia y desnivel por segmento: el salto entre el
// fin de un segmento y el inicio del siguiente nunca se suma.
func ParseGPX(r io.Reader, hysteresisM float64) (GPXResult, error) {
	data, err := readSafeXML(r)
	if err != nil {
		return GPXResult{}, err
	}
	var doc gpxDoc
	if err := xml.Unmarshal(data, &doc); err != nil {
		return GPXResult{}, fmt.Errorf("fieldgeo: GPX inválido: %w", err)
	}
	var res GPXResult
	for _, trk := range doc.Tracks {
		for _, seg := range trk.Segments {
			res.Segments++
			var prev *Point
			var eles []float64
			for _, p := range seg.Points {
				if p.Lat < -90 || p.Lat > 90 || p.Lon < -180 || p.Lon > 180 {
					return GPXResult{}, fmt.Errorf("fieldgeo: coordenada fuera de rango %v,%v", p.Lat, p.Lon)
				}
				pt := Point{Lat: p.Lat, Lon: p.Lon}
				if p.Ele != nil {
					pt.Ele, pt.HasEle = *p.Ele, true
					eles = append(eles, *p.Ele)
				}
				if prev != nil {
					res.DistanceM += haversineM(*prev, pt)
				}
				cp := pt
				prev = &cp
				res.Points++
			}
			res.ElevationUpM += ElevationGain(eles, hysteresisM)
		}
	}
	if res.Points == 0 {
		return GPXResult{}, errors.New("fieldgeo: GPX sin puntos de track")
	}
	return res, nil
}

// --- KML ---

type kmlRing struct {
	Coordinates string `xml:"coordinates"`
}
type kmlPolygon struct {
	Outer struct {
		Ring kmlRing `xml:"LinearRing"`
	} `xml:"outerBoundaryIs"`
	Inners []struct {
		Ring kmlRing `xml:"LinearRing"`
	} `xml:"innerBoundaryIs"`
}

// Se recogen polígonos en cualquier nivel (Placemark, MultiGeometry)
// recorriendo el árbol genérico de elementos.
func collectPolygons(data []byte) ([]kmlPolygon, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var polys []kmlPolygon
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("fieldgeo: KML inválido: %w", err)
		}
		se, ok := tok.(xml.StartElement)
		if ok && se.Name.Local == "Polygon" {
			var p kmlPolygon
			if err := dec.DecodeElement(&p, &se); err != nil {
				return nil, fmt.Errorf("fieldgeo: polígono KML inválido: %w", err)
			}
			polys = append(polys, p)
		}
	}
	return polys, nil
}

func parseCoordinates(s string) ([]Point, error) {
	fields := strings.Fields(s)
	pts := make([]Point, 0, len(fields))
	for _, f := range fields {
		parts := strings.Split(f, ",")
		if len(parts) < 2 {
			return nil, fmt.Errorf("fieldgeo: coordenada KML inválida %q", f)
		}
		lon, err1 := strconv.ParseFloat(parts[0], 64)
		lat, err2 := strconv.ParseFloat(parts[1], 64)
		if err1 != nil || err2 != nil || lat < -90 || lat > 90 || lon < -180 || lon > 180 {
			return nil, fmt.Errorf("fieldgeo: coordenada KML fuera de rango %q", f)
		}
		pts = append(pts, Point{Lat: lat, Lon: lon})
	}
	return pts, nil
}

// ringAreaM2 proyecta equirectangular alrededor de la latitud media del
// anillo y aplica shoelace. Precisión suficiente para lotes de finca;
// no es geodesia de precisión para polígonos continentales.
func ringAreaM2(pts []Point) float64 {
	if len(pts) < 3 {
		return 0
	}
	lat0 := 0.0
	for _, p := range pts {
		lat0 += p.Lat
	}
	lat0 = lat0 / float64(len(pts)) * math.Pi / 180
	xs := make([]float64, len(pts))
	ys := make([]float64, len(pts))
	for i, p := range pts {
		xs[i] = earthRadiusM * math.Cos(lat0) * p.Lon * math.Pi / 180
		ys[i] = earthRadiusM * p.Lat * math.Pi / 180
	}
	sum := 0.0
	for i := range pts {
		j := (i + 1) % len(pts)
		sum += xs[i]*ys[j] - xs[j]*ys[i]
	}
	return math.Abs(sum) / 2
}

// KMLResult resume un KML de polígonos.
type KMLResult struct {
	Polygons int
	AreaM2   float64
	AreaHa   float64
}

// ParseKML suma área exterior menos huecos, en todos los polígonos.
func ParseKML(r io.Reader) (KMLResult, error) {
	data, err := readSafeXML(r)
	if err != nil {
		return KMLResult{}, err
	}
	polys, err := collectPolygons(data)
	if err != nil {
		return KMLResult{}, err
	}
	if len(polys) == 0 {
		return KMLResult{}, errors.New("fieldgeo: KML sin polígonos")
	}
	var res KMLResult
	for _, p := range polys {
		outer, err := parseCoordinates(p.Outer.Ring.Coordinates)
		if err != nil {
			return KMLResult{}, err
		}
		area := ringAreaM2(outer)
		for _, in := range p.Inners {
			hole, err := parseCoordinates(in.Ring.Coordinates)
			if err != nil {
				return KMLResult{}, err
			}
			area -= ringAreaM2(hole)
		}
		if area < 0 {
			return KMLResult{}, errors.New("fieldgeo: huecos mayores que el polígono exterior")
		}
		res.AreaM2 += area
		res.Polygons++
	}
	res.AreaHa = res.AreaM2 / 10000
	return res, nil
}

// CheckPath verifica que path quede dentro de root (allowlist), resolviendo
// symlinks cuando el destino existe. Devuelve la ruta limpia absoluta.
func CheckPath(root, path string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = resolved
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(absPath); err == nil {
		absPath = resolved
	} else if !os.IsNotExist(err) {
		return "", err
	}
	rel, err := filepath.Rel(absRoot, absPath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("fieldgeo: ruta fuera de la raíz permitida: %s", path)
	}
	return absPath, nil
}
