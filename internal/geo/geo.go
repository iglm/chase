// Package geo provides farm-scale geospatial calculations using only the
// Go standard library: distances and bearings on a sphere, polygon area
// and perimeter, point-in-polygon, centroids, GPX/KML exchange and
// inverse-distance-weighted (IDW) interpolation for soil maps.
//
// Coordinates are decimal degrees (WGS84 assumed). Distances are metres,
// areas are hectares unless a name says otherwise, bearings are degrees
// clockwise from true north in [0, 360).
package geo

import (
	"errors"
	"fmt"
	"math"
)

// EarthRadiusM is the mean Earth radius used by every spherical formula
// in this package (IUGG mean radius R1).
const EarthRadiusM = 6371008.8

// Point is a geographic coordinate. Ele is elevation in metres and is
// only carried through GPX/KML; calculations ignore it.
type Point struct {
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
	Ele  float64 `json:"ele,omitempty"`
	Name string  `json:"name,omitempty"`
}

// Track is an ordered polyline (a walked path, a route, a boundary walk).
type Track struct {
	Name   string  `json:"name,omitempty"`
	Points []Point `json:"points"`
	// Segments conserva los trkseg GPX: la distancia se suma por
	// segmento, nunca saltando entre segmentos. Points es la
	// concatenación de todos los segmentos.
	Segments [][]Point `json:"segments,omitempty"`
}

// Polygon is an outer ring plus optional inner rings (holes, KML
// innerBoundaryIs). Rings may or may not repeat their first point
// at the end; every function accepts both forms. Area helpers on
// a ring alone ignore holes; Summarize subtracts them.
type Polygon struct {
	Name  string    `json:"name,omitempty"`
	Ring  []Point   `json:"ring"`
	Holes [][]Point `json:"holes,omitempty"`
}

// Document is the common model exchanged through GPX and KML.
type Document struct {
	Name      string    `json:"name,omitempty"`
	Waypoints []Point   `json:"waypoints,omitempty"`
	Tracks    []Track   `json:"tracks,omitempty"`
	Polygons  []Polygon `json:"polygons,omitempty"`
}

var ErrInvalidPoint = errors.New("geo: invalid point")

// Validate reports whether p is a finite coordinate in range.
func (p Point) Validate() error {
	if math.IsNaN(p.Lat) || math.IsInf(p.Lat, 0) || p.Lat < -90 || p.Lat > 90 {
		return fmt.Errorf("%w: latitude %v", ErrInvalidPoint, p.Lat)
	}
	if math.IsNaN(p.Lon) || math.IsInf(p.Lon, 0) || p.Lon < -180 || p.Lon > 180 {
		return fmt.Errorf("%w: longitude %v", ErrInvalidPoint, p.Lon)
	}
	return nil
}

func validatePoints(pts []Point, min int, what string) error {
	if len(pts) < min {
		return fmt.Errorf("geo: %s needs at least %d points, got %d", what, min, len(pts))
	}
	for i, p := range pts {
		if err := p.Validate(); err != nil {
			return fmt.Errorf("geo: %s point %d: %w", what, i, err)
		}
	}
	return nil
}

func rad(deg float64) float64 { return deg * math.Pi / 180 }
func deg(r float64) float64   { return r * 180 / math.Pi }

// HaversineM returns the great-circle distance between a and b in metres.
func HaversineM(a, b Point) (float64, error) {
	if err := a.Validate(); err != nil {
		return 0, err
	}
	if err := b.Validate(); err != nil {
		return 0, err
	}
	lat1, lat2 := rad(a.Lat), rad(b.Lat)
	dLat := lat2 - lat1
	dLon := rad(b.Lon - a.Lon)
	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	if h > 1 {
		h = 1 // antipodal rounding guard
	}
	return 2 * EarthRadiusM * math.Asin(math.Sqrt(h)), nil
}

// BearingDeg returns the initial bearing from a to b, degrees clockwise
// from true north in [0, 360). Identical points return 0.
func BearingDeg(a, b Point) (float64, error) {
	if err := a.Validate(); err != nil {
		return 0, err
	}
	if err := b.Validate(); err != nil {
		return 0, err
	}
	lat1, lat2 := rad(a.Lat), rad(b.Lat)
	dLon := rad(b.Lon - a.Lon)
	y := math.Sin(dLon) * math.Cos(lat2)
	x := math.Cos(lat1)*math.Sin(lat2) - math.Sin(lat1)*math.Cos(lat2)*math.Cos(dLon)
	brg := deg(math.Atan2(y, x))
	if brg < 0 {
		brg += 360
	}
	return brg, nil
}

// Destination returns the point reached from a travelling distanceM
// metres along bearingDeg. Longitude is normalised to [-180, 180].
func Destination(a Point, bearingDeg, distanceM float64) (Point, error) {
	if err := a.Validate(); err != nil {
		return Point{}, err
	}
	if math.IsNaN(bearingDeg) || math.IsInf(bearingDeg, 0) ||
		math.IsNaN(distanceM) || math.IsInf(distanceM, 0) || distanceM < 0 {
		return Point{}, fmt.Errorf("geo: invalid bearing %v or distance %v", bearingDeg, distanceM)
	}
	delta := distanceM / EarthRadiusM
	theta := rad(bearingDeg)
	lat1, lon1 := rad(a.Lat), rad(a.Lon)
	lat2 := math.Asin(math.Sin(lat1)*math.Cos(delta) +
		math.Cos(lat1)*math.Sin(delta)*math.Cos(theta))
	lon2 := lon1 + math.Atan2(math.Sin(theta)*math.Sin(delta)*math.Cos(lat1),
		math.Cos(delta)-math.Sin(lat1)*math.Sin(lat2))
	lon := deg(lon2)
	for lon > 180 {
		lon -= 360
	}
	for lon < -180 {
		lon += 360
	}
	return Point{Lat: deg(lat2), Lon: lon, Ele: a.Ele}, nil
}

// TrackLengthM sums haversine segment lengths along pts.
func TrackLengthM(pts []Point) (float64, error) {
	if err := validatePoints(pts, 2, "track"); err != nil {
		return 0, err
	}
	total := 0.0
	for i := 1; i < len(pts); i++ {
		d, err := HaversineM(pts[i-1], pts[i])
		if err != nil {
			return 0, err
		}
		total += d
	}
	return total, nil
}

// BBox is a latitude/longitude bounding box.
type BBox struct {
	MinLat, MinLon, MaxLat, MaxLon float64
}

// Bounds returns the bounding box of pts.
func Bounds(pts []Point) (BBox, error) {
	if err := validatePoints(pts, 1, "bounds"); err != nil {
		return BBox{}, err
	}
	b := BBox{pts[0].Lat, pts[0].Lon, pts[0].Lat, pts[0].Lon}
	for _, p := range pts[1:] {
		b.MinLat = math.Min(b.MinLat, p.Lat)
		b.MaxLat = math.Max(b.MaxLat, p.Lat)
		b.MinLon = math.Min(b.MinLon, p.Lon)
		b.MaxLon = math.Max(b.MaxLon, p.Lon)
	}
	return b, nil
}

// Contains reports whether p lies in the box, edges included.
func (b BBox) Contains(p Point) bool {
	return p.Lat >= b.MinLat && p.Lat <= b.MaxLat &&
		p.Lon >= b.MinLon && p.Lon <= b.MaxLon
}
