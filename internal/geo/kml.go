package geo

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// --- KML 2.2 -------------------------------------------------------------
// Waypoints map to Placemark/Point, tracks to Placemark/LineString and
// polygons to Placemark/Polygon/outerBoundaryIs/LinearRing, so all three
// kinds round-trip. Placemarks nested in Folders are read too.

type kmlCoordinates struct {
	Text string `xml:",chardata"`
}

type kmlPolygonXML struct {
	Outer *kmlCoordinates  `xml:"outerBoundaryIs>LinearRing>coordinates,omitempty"`
	Inner []kmlCoordinates `xml:"innerBoundaryIs>LinearRing>coordinates,omitempty"`
}

type kmlMultiGeometry struct {
	Points      []kmlCoordinates `xml:"Point>coordinates,omitempty"`
	LineStrings []kmlCoordinates `xml:"LineString>coordinates,omitempty"`
	Polygons    []kmlPolygonXML  `xml:"Polygon,omitempty"`
}

type kmlPlacemark struct {
	Name          string            `xml:"name,omitempty"`
	Point         *kmlCoordinates   `xml:"Point>coordinates,omitempty"`
	LineString    *kmlCoordinates   `xml:"LineString>coordinates,omitempty"`
	Polygon       *kmlPolygonXML    `xml:"Polygon,omitempty"`
	MultiGeometry *kmlMultiGeometry `xml:"MultiGeometry,omitempty"`
}

type kmlFolder struct {
	Name       string         `xml:"name,omitempty"`
	Placemarks []kmlPlacemark `xml:"Placemark"`
	Folders    []kmlFolder    `xml:"Folder"`
}

type kmlDocument struct {
	Name       string         `xml:"name,omitempty"`
	Placemarks []kmlPlacemark `xml:"Placemark"`
	Folders    []kmlFolder    `xml:"Folder"`
}

type kmlFile struct {
	XMLName    xml.Name       `xml:"kml"`
	Xmlns      string         `xml:"xmlns,attr,omitempty"`
	Document   kmlDocument    `xml:"Document"`
	Placemarks []kmlPlacemark `xml:"Placemark"`
	Folders    []kmlFolder    `xml:"Folder"`
}

// parseKMLCoordinates parses "lon,lat[,ele] lon,lat[,ele] ..." tuples.
func parseKMLCoordinates(s string) ([]Point, error) {
	fields := strings.Fields(s)
	pts := make([]Point, 0, len(fields))
	for _, f := range fields {
		parts := strings.Split(f, ",")
		if len(parts) < 2 || len(parts) > 3 {
			return nil, fmt.Errorf("geo: KML coordinate %q", f)
		}
		lon, err := strconv.ParseFloat(parts[0], 64)
		if err != nil {
			return nil, fmt.Errorf("geo: KML coordinate %q: %w", f, err)
		}
		lat, err := strconv.ParseFloat(parts[1], 64)
		if err != nil {
			return nil, fmt.Errorf("geo: KML coordinate %q: %w", f, err)
		}
		p := Point{Lat: lat, Lon: lon}
		if len(parts) == 3 && parts[2] != "" {
			ele, err := strconv.ParseFloat(parts[2], 64)
			if err != nil {
				return nil, fmt.Errorf("geo: KML coordinate %q: %w", f, err)
			}
			p.Ele = ele
		}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		pts = append(pts, p)
	}
	return pts, nil
}

func formatKMLCoordinates(pts []Point) string {
	var b strings.Builder
	for i, p := range pts {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%.8f,%.8f,%.2f", p.Lon, p.Lat, p.Ele)
	}
	return b.String()
}

// ReadKML parses a KML document.
func ReadKML(r io.Reader) (Document, error) {
	data, err := readSafeXML(r)
	if err != nil {
		return Document{}, err
	}
	var f kmlFile
	if err := xml.NewDecoder(bytes.NewReader(data)).Decode(&f); err != nil {
		return Document{}, fmt.Errorf("geo: read KML: %w", err)
	}
	doc := Document{Name: f.Document.Name}
	addPolygon := func(name string, px kmlPolygonXML) error {
		if px.Outer == nil {
			return fmt.Errorf("geo: KML polygon %q sin outerBoundaryIs", name)
		}
		pts, err := parseKMLCoordinates(px.Outer.Text)
		if err != nil {
			return err
		}
		if _, err := checkRing(pts); err != nil {
			return fmt.Errorf("geo: KML polygon %q: %w", name, err)
		}
		poly := Polygon{Name: name, Ring: pts}
		for _, inner := range px.Inner {
			hole, err := parseKMLCoordinates(inner.Text)
			if err != nil {
				return err
			}
			if _, err := checkRing(hole); err != nil {
				return fmt.Errorf("geo: KML polygon %q hole: %w", name, err)
			}
			poly.Holes = append(poly.Holes, hole)
		}
		doc.Polygons = append(doc.Polygons, poly)
		return nil
	}
	var addPlacemarks func([]kmlPlacemark) error
	var addFolders func([]kmlFolder) error
	addPlacemarks = func(pms []kmlPlacemark) error {
		for _, pm := range pms {
			if pm.MultiGeometry != nil {
				for _, px := range pm.MultiGeometry.Polygons {
					if err := addPolygon(pm.Name, px); err != nil {
						return err
					}
				}
				for _, ls := range pm.MultiGeometry.LineStrings {
					pts, err := parseKMLCoordinates(ls.Text)
					if err != nil {
						return err
					}
					doc.Tracks = append(doc.Tracks, Track{Name: pm.Name, Points: pts})
				}
				for _, pt := range pm.MultiGeometry.Points {
					pts, err := parseKMLCoordinates(pt.Text)
					if err != nil {
						return err
					}
					if len(pts) != 1 {
						return fmt.Errorf("geo: KML point %q has %d coordinates", pm.Name, len(pts))
					}
					pts[0].Name = pm.Name
					doc.Waypoints = append(doc.Waypoints, pts[0])
				}
			}
			switch {
			case pm.Polygon != nil:
				if err := addPolygon(pm.Name, *pm.Polygon); err != nil {
					return err
				}
			case pm.LineString != nil:
				pts, err := parseKMLCoordinates(pm.LineString.Text)
				if err != nil {
					return err
				}
				doc.Tracks = append(doc.Tracks, Track{Name: pm.Name, Points: pts})
			case pm.Point != nil:
				pts, err := parseKMLCoordinates(pm.Point.Text)
				if err != nil {
					return err
				}
				if len(pts) != 1 {
					return fmt.Errorf("geo: KML point %q has %d coordinates", pm.Name, len(pts))
				}
				pts[0].Name = pm.Name
				doc.Waypoints = append(doc.Waypoints, pts[0])
			}
		}
		return nil
	}
	addFolders = func(folders []kmlFolder) error {
		for _, folder := range folders {
			if err := addPlacemarks(folder.Placemarks); err != nil {
				return err
			}
			if err := addFolders(folder.Folders); err != nil {
				return err
			}
		}
		return nil
	}
	if err := addPlacemarks(f.Document.Placemarks); err != nil {
		return Document{}, err
	}
	if err := addFolders(f.Document.Folders); err != nil {
		return Document{}, err
	}
	// Placemarks sueltos en la raíz (sin Document), como los que
	// fieldgeo recogía recorriendo el árbol.
	if err := addPlacemarks(f.Placemarks); err != nil {
		return Document{}, err
	}
	if err := addFolders(f.Folders); err != nil {
		return Document{}, err
	}
	return doc, nil
}

// WriteKML writes doc as KML 2.2. Polygon rings are closed explicitly,
// as KML requires.
func WriteKML(w io.Writer, doc Document) error {
	f := kmlFile{Xmlns: "http://www.opengis.net/kml/2.2"}
	f.Document.Name = doc.Name
	for _, p := range doc.Waypoints {
		if err := p.Validate(); err != nil {
			return err
		}
		f.Document.Placemarks = append(f.Document.Placemarks, kmlPlacemark{
			Name:  p.Name,
			Point: &kmlCoordinates{Text: formatKMLCoordinates([]Point{p})},
		})
	}
	for _, t := range doc.Tracks {
		if err := validatePoints(t.Points, 1, "KML track"); err != nil {
			return err
		}
		f.Document.Placemarks = append(f.Document.Placemarks, kmlPlacemark{
			Name:       t.Name,
			LineString: &kmlCoordinates{Text: formatKMLCoordinates(t.Points)},
		})
	}
	for _, poly := range doc.Polygons {
		ring, err := checkRing(poly.Ring)
		if err != nil {
			return err
		}
		closed := append(append([]Point{}, ring...), ring[0])
		px := &kmlPolygonXML{Outer: &kmlCoordinates{Text: formatKMLCoordinates(closed)}}
		for _, hole := range poly.Holes {
			hr, err := checkRing(hole)
			if err != nil {
				return err
			}
			hclosed := append(append([]Point{}, hr...), hr[0])
			px.Inner = append(px.Inner, kmlCoordinates{Text: formatKMLCoordinates(hclosed)})
		}
		f.Document.Placemarks = append(f.Document.Placemarks, kmlPlacemark{
			Name:    poly.Name,
			Polygon: px,
		})
	}
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	if err := enc.Encode(f); err != nil {
		return fmt.Errorf("geo: write KML: %w", err)
	}
	if err := enc.Flush(); err != nil {
		return err
	}
	_, err := io.WriteString(w, "\n")
	return err
}
