package geo

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
)

// --- GPX 1.1 -------------------------------------------------------------
// Waypoints map to <wpt>, tracks to <trk> (routes <rte> are read as
// tracks), and polygons to a closed <trk> because GPX has no polygon
// element; a polygon track written by WriteGPX is read back as a track,
// so use KML when the polygon/track distinction must round-trip.

type gpxPoint struct {
	Lat  float64 `xml:"lat,attr"`
	Lon  float64 `xml:"lon,attr"`
	Ele  float64 `xml:"ele,omitempty"`
	Name string  `xml:"name,omitempty"`
}

type gpxTrack struct {
	Name     string `xml:"name,omitempty"`
	Segments []struct {
		Points []gpxPoint `xml:"trkpt"`
	} `xml:"trkseg"`
}

type gpxRoute struct {
	Name   string     `xml:"name,omitempty"`
	Points []gpxPoint `xml:"rtept"`
}

type gpxFile struct {
	XMLName   xml.Name   `xml:"gpx"`
	Version   string     `xml:"version,attr,omitempty"`
	Creator   string     `xml:"creator,attr,omitempty"`
	Xmlns     string     `xml:"xmlns,attr,omitempty"`
	Metadata  *gpxMeta   `xml:"metadata,omitempty"`
	Waypoints []gpxPoint `xml:"wpt"`
	Tracks    []gpxTrack `xml:"trk"`
	Routes    []gpxRoute `xml:"rte"`
}

type gpxMeta struct {
	Name string `xml:"name,omitempty"`
}

func toGPXPoint(p Point) gpxPoint {
	return gpxPoint{Lat: p.Lat, Lon: p.Lon, Ele: p.Ele, Name: p.Name}
}

func fromGPXPoint(p gpxPoint) Point {
	return Point{Lat: p.Lat, Lon: p.Lon, Ele: p.Ele, Name: p.Name}
}

// ReadGPX parses a GPX document (waypoints, tracks and routes).
func ReadGPX(r io.Reader) (Document, error) {
	data, err := readSafeXML(r)
	if err != nil {
		return Document{}, err
	}
	var f gpxFile
	if err := xml.NewDecoder(bytes.NewReader(data)).Decode(&f); err != nil {
		return Document{}, fmt.Errorf("geo: read GPX: %w", err)
	}
	doc := Document{}
	if f.Metadata != nil {
		doc.Name = f.Metadata.Name
	}
	for _, w := range f.Waypoints {
		p := fromGPXPoint(w)
		if err := p.Validate(); err != nil {
			return Document{}, fmt.Errorf("geo: GPX waypoint: %w", err)
		}
		doc.Waypoints = append(doc.Waypoints, p)
	}
	for _, t := range f.Tracks {
		track := Track{Name: t.Name}
		for _, seg := range t.Segments {
			var segPts []Point
			for _, gp := range seg.Points {
				p := fromGPXPoint(gp)
				if err := p.Validate(); err != nil {
					return Document{}, fmt.Errorf("geo: GPX track %q: %w", t.Name, err)
				}
				track.Points = append(track.Points, p)
				segPts = append(segPts, p)
			}
			if len(segPts) > 0 {
				track.Segments = append(track.Segments, segPts)
			}
		}
		doc.Tracks = append(doc.Tracks, track)
	}
	for _, rt := range f.Routes {
		track := Track{Name: rt.Name}
		for _, gp := range rt.Points {
			p := fromGPXPoint(gp)
			if err := p.Validate(); err != nil {
				return Document{}, fmt.Errorf("geo: GPX route %q: %w", rt.Name, err)
			}
			track.Points = append(track.Points, p)
		}
		doc.Tracks = append(doc.Tracks, track)
	}
	return doc, nil
}

// WriteGPX writes doc as GPX 1.1. Polygons become closed tracks.
func WriteGPX(w io.Writer, doc Document) error {
	f := gpxFile{
		Version: "1.1", Creator: "chase-geo",
		Xmlns: "http://www.topografix.com/GPX/1/1",
	}
	if doc.Name != "" {
		f.Metadata = &gpxMeta{Name: doc.Name}
	}
	for _, p := range doc.Waypoints {
		if err := p.Validate(); err != nil {
			return err
		}
		f.Waypoints = append(f.Waypoints, toGPXPoint(p))
	}
	var addTrackSegs func(name string, segs [][]Point) error
	addTrack := func(name string, pts []Point) error {
		return addTrackSegs(name, [][]Point{pts})
	}
	addTrackSegs = func(name string, segs [][]Point) error {
		var t gpxTrack
		t.Name = name
		for _, pts := range segs {
			if err := validatePoints(pts, 1, "GPX track"); err != nil {
				return err
			}
			seg := struct {
				Points []gpxPoint `xml:"trkpt"`
			}{}
			for _, p := range pts {
				seg.Points = append(seg.Points, toGPXPoint(p))
			}
			t.Segments = append(t.Segments, seg)
		}
		f.Tracks = append(f.Tracks, t)
		return nil
	}
	for _, t := range doc.Tracks {
		segs := t.Segments
		if len(segs) == 0 {
			segs = [][]Point{t.Points}
		}
		if err := addTrackSegs(t.Name, segs); err != nil {
			return err
		}
	}
	for _, poly := range doc.Polygons {
		ring, err := checkRing(poly.Ring)
		if err != nil {
			return err
		}
		closed := append(append([]Point{}, ring...), ring[0])
		if err := addTrack(poly.Name, closed); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	if err := enc.Encode(f); err != nil {
		return fmt.Errorf("geo: write GPX: %w", err)
	}
	if err := enc.Flush(); err != nil {
		return err
	}
	_, err := io.WriteString(w, "\n")
	return err
}
