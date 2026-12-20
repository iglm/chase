package geo

import (
	"fmt"
	"math"
)

// openRing returns the ring without a duplicated closing point.
func openRing(ring []Point) []Point {
	if len(ring) >= 2 {
		first, last := ring[0], ring[len(ring)-1]
		if first.Lat == last.Lat && first.Lon == last.Lon {
			return ring[:len(ring)-1]
		}
	}
	return ring
}

func checkRing(ring []Point) ([]Point, error) {
	r := openRing(ring)
	if err := validatePoints(r, 3, "polygon ring"); err != nil {
		return nil, err
	}
	return r, nil
}

// PerimeterM returns the haversine perimeter of the closed ring.
func PerimeterM(ring []Point) (float64, error) {
	r, err := checkRing(ring)
	if err != nil {
		return 0, err
	}
	total := 0.0
	for i := range r {
		d, err := HaversineM(r[i], r[(i+1)%len(r)])
		if err != nil {
			return 0, err
		}
		total += d
	}
	return total, nil
}

// AreaSphericalHa returns the polygon area on the sphere in hectares,
// using the Chamberlain–Duquette formula. Orientation does not matter.
// Rings crossing the antimeridian are not supported (farm scale).
func AreaSphericalHa(ring []Point) (float64, error) {
	r, err := checkRing(ring)
	if err != nil {
		return 0, err
	}
	total := 0.0
	for i := range r {
		a, b := r[i], r[(i+1)%len(r)]
		total += rad(b.Lon-a.Lon) * (2 + math.Sin(rad(a.Lat)) + math.Sin(rad(b.Lat)))
	}
	areaM2 := math.Abs(total) * EarthRadiusM * EarthRadiusM / 2
	return areaM2 / 10000, nil
}

// project maps points to local metres with an equirectangular projection
// centred on the mean latitude/longitude of pts. Accurate to well under
// 0.1% for farm-scale extents (a few kilometres).
func project(pts []Point) (xs, ys []float64, lat0, lon0 float64) {
	for _, p := range pts {
		lat0 += p.Lat
		lon0 += p.Lon
	}
	lat0 /= float64(len(pts))
	lon0 /= float64(len(pts))
	xs = make([]float64, len(pts))
	ys = make([]float64, len(pts))
	cosLat0 := math.Cos(rad(lat0))
	for i, p := range pts {
		xs[i] = EarthRadiusM * cosLat0 * rad(p.Lon-lon0)
		ys[i] = EarthRadiusM * rad(p.Lat-lat0)
	}
	return xs, ys, lat0, lon0
}

// AreaPlanarHa returns the polygon area in hectares after projecting the
// ring to local metres (equirectangular, centred on the ring) and
// applying the shoelace formula.
func AreaPlanarHa(ring []Point) (float64, error) {
	r, err := checkRing(ring)
	if err != nil {
		return 0, err
	}
	xs, ys, _, _ := project(r)
	twice := 0.0
	for i := range r {
		j := (i + 1) % len(r)
		twice += xs[i]*ys[j] - xs[j]*ys[i]
	}
	return math.Abs(twice) / 2 / 10000, nil
}

// Centroid returns the area centroid of the polygon, computed in the
// local projected plane and converted back to degrees. A degenerate
// (zero-area) ring falls back to the mean of its vertices.
func Centroid(ring []Point) (Point, error) {
	r, err := checkRing(ring)
	if err != nil {
		return Point{}, err
	}
	xs, ys, lat0, lon0 := project(r)
	var twiceArea, cx, cy float64
	for i := range r {
		j := (i + 1) % len(r)
		cross := xs[i]*ys[j] - xs[j]*ys[i]
		twiceArea += cross
		cx += (xs[i] + xs[j]) * cross
		cy += (ys[i] + ys[j]) * cross
	}
	if math.Abs(twiceArea) < 1e-9 {
		return Point{Lat: lat0, Lon: lon0}, nil
	}
	cx /= 3 * twiceArea
	cy /= 3 * twiceArea
	return Point{
		Lat: lat0 + deg(cy/EarthRadiusM),
		Lon: lon0 + deg(cx/(EarthRadiusM*math.Cos(rad(lat0)))),
	}, nil
}

// PointInPolygon reports whether p is inside the ring, using ray casting
// in longitude/latitude space. Points on an edge or vertex count as
// inside. Rings crossing the antimeridian are not supported.
func PointInPolygon(p Point, ring []Point) (bool, error) {
	if err := p.Validate(); err != nil {
		return false, err
	}
	r, err := checkRing(ring)
	if err != nil {
		return false, err
	}
	// Boundary test in projected metres (tolerance 1 micrometre-scale
	// relative to farm coordinates; exact vertices always match).
	pts := append(append([]Point{}, r...), p)
	xs, ys, _, _ := project(pts)
	px, py := xs[len(xs)-1], ys[len(ys)-1]
	for i := range r {
		j := (i + 1) % len(r)
		if onSegment(px, py, xs[i], ys[i], xs[j], ys[j]) {
			return true, nil
		}
	}
	inside := false
	for i := range r {
		j := (i + 1) % len(r)
		xi, yi, xj, yj := r[i].Lon, r[i].Lat, r[j].Lon, r[j].Lat
		if (yi > p.Lat) != (yj > p.Lat) {
			xCross := xi + (p.Lat-yi)*(xj-xi)/(yj-yi)
			if p.Lon < xCross {
				inside = !inside
			}
		}
	}
	return inside, nil
}

func onSegment(px, py, ax, ay, bx, by float64) bool {
	dx, dy := bx-ax, by-ay
	length2 := dx*dx + dy*dy
	if length2 == 0 {
		return px == ax && py == ay
	}
	t := ((px-ax)*dx + (py-ay)*dy) / length2
	if t < 0 || t > 1 {
		return false
	}
	cross := (px-ax)*dy - (py-ay)*dx
	// |cross| / length is the perpendicular distance in metres.
	return math.Abs(cross)/math.Sqrt(length2) < 1e-6
}

// Summary bundles the headline measurements of one lot polygon.
type Summary struct {
	Name            string  `json:"name,omitempty"`
	Vertices        int     `json:"vertices"`
	AreaSphericalHa float64 `json:"area_spherical_ha"`
	AreaPlanarHa    float64 `json:"area_planar_ha"`
	PerimeterM      float64 `json:"perimeter_m"`
	Centroid        Point   `json:"centroid"`
	Bounds          BBox    `json:"bounds"`
}

// Summarize measures a polygon in one call.
func Summarize(poly Polygon) (Summary, error) {
	r, err := checkRing(poly.Ring)
	if err != nil {
		return Summary{}, fmt.Errorf("geo: polygon %q: %w", poly.Name, err)
	}
	sph, err := AreaSphericalHa(r)
	if err != nil {
		return Summary{}, err
	}
	pla, err := AreaPlanarHa(r)
	if err != nil {
		return Summary{}, err
	}
	// Huecos (innerBoundaryIs): su área se resta, como hacía
	// fieldgeo; huecos mayores que el exterior son error.
	for _, hole := range poly.Holes {
		hs, err := AreaSphericalHa(hole)
		if err != nil {
			return Summary{}, fmt.Errorf("geo: polygon %q hole: %w", poly.Name, err)
		}
		hp, err := AreaPlanarHa(hole)
		if err != nil {
			return Summary{}, fmt.Errorf("geo: polygon %q hole: %w", poly.Name, err)
		}
		sph -= hs
		pla -= hp
	}
	if sph < 0 || pla < 0 {
		return Summary{}, fmt.Errorf("geo: polygon %q: huecos mayores que el polígono exterior", poly.Name)
	}
	per, err := PerimeterM(r)
	if err != nil {
		return Summary{}, err
	}
	cen, err := Centroid(r)
	if err != nil {
		return Summary{}, err
	}
	b, err := Bounds(r)
	if err != nil {
		return Summary{}, err
	}
	return Summary{
		Name: poly.Name, Vertices: len(r),
		AreaSphericalHa: sph, AreaPlanarHa: pla,
		PerimeterM: per, Centroid: cen, Bounds: b,
	}, nil
}
