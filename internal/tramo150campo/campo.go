// Package tramo150campo implements deterministic, 0-token cores of
// ideas 3 and 21-30: structured field dictation (3), offline map-pack
// manifest verification (21), GPX/KML track with georeferenced notes
// (22), geofences + time-per-lot (23), local weather calculations (24),
// LoRa store-and-forward queue logic (25, radio/legal band outside),
// sensor calibration (26), threshold irrigation advice (27), drone
// flight-grid planning (28), node energy budget (29) and deferred
// sync with visible conflicts (30). No network, no model.
package tramo150campo

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ---- Idea 3: structured field dictation ----

type FieldRecord struct {
	Lot    string
	Crop   string
	Pest   string
	Dose   float64
	Unit   string
	Count  int
	Source string // always "dictado" here
	At     time.Time
	Lat    float64
	Lon    float64
	HasGPS bool
}

var (
	lotRe   = regexp.MustCompile(`(?i)\blote\s+([a-z0-9-]+)`)
	doseRe  = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*(cc|ml|g|kg|litros?|l)\b`)
	countRe = regexp.MustCompile(`(?i)(?:conteo|cont[eé]|hay)\s+(\d+)`)
	crops   = []string{"café", "cafe", "plátano", "platano", "banano", "maíz", "maiz", "aguacate", "cacao", "yuca"}
	pests   = []string{"roya", "broca", "ojo de gallo", "sigatoka", "minador", "araña roja", "trips", "cochinilla"}
)

// ParseDictation extracts typed slots; missing slots stay empty/zero
// and are reported, never guessed.
func ParseDictation(text string, at time.Time) (FieldRecord, []string) {
	low := strings.ToLower(text)
	r := FieldRecord{Source: "dictado", At: at}
	if m := lotRe.FindStringSubmatch(text); m != nil {
		r.Lot = m[1]
	}
	for _, c := range crops {
		if strings.Contains(low, c) {
			r.Crop = c
			break
		}
	}
	for _, p := range pests {
		if strings.Contains(low, p) {
			r.Pest = p
			break
		}
	}
	if m := doseRe.FindStringSubmatch(text); m != nil {
		r.Dose, _ = strconv.ParseFloat(strings.Replace(m[1], ",", ".", 1), 64)
		r.Unit = strings.ToLower(m[2])
	}
	if m := countRe.FindStringSubmatch(text); m != nil {
		r.Count, _ = strconv.Atoi(m[1])
	}
	var missing []string
	if r.Lot == "" {
		missing = append(missing, "lote")
	}
	if r.Crop == "" && r.Pest == "" {
		missing = append(missing, "cultivo_o_plaga")
	}
	return r, missing
}

// ---- Idea 21: offline map pack manifest ----

type PackFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

type MapPack struct {
	Farm  string     `json:"farm"`
	Files []PackFile `json:"files"` // base map, contours, lots, water points
}

// VerifyPack checks every file's hash via the opener; a single
// mismatch fails the whole pack before leaving for the field.
func VerifyPack(p MapPack, open func(path string) (io.ReadCloser, error)) error {
	if len(p.Files) == 0 {
		return fmt.Errorf("paquete vacío")
	}
	for _, f := range p.Files {
		rc, err := open(f.Path)
		if err != nil {
			return fmt.Errorf("%s: %w", f.Path, err)
		}
		h := sha256.New()
		n, err := io.Copy(h, rc)
		rc.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", f.Path, err)
		}
		if hex.EncodeToString(h.Sum(nil)) != strings.ToLower(f.SHA256) {
			return fmt.Errorf("%s: hash no coincide", f.Path)
		}
		if f.Bytes > 0 && n != f.Bytes {
			return fmt.Errorf("%s: tamaño %d != %d", f.Path, n, f.Bytes)
		}
	}
	return nil
}

// ---- Idea 22: GPX track + georeferenced notes + KML ----

type TrackPoint struct {
	Lat, Lon float64
	At       time.Time
	Note     string
	Lot      string
}

func GPX(name string, pts []TrackPoint) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<gpx version="1.1" creator="Chase"><trk><name>` + xmlEsc(name) + `</name><trkseg>` + "\n")
	for _, p := range pts {
		fmt.Fprintf(&b, `<trkpt lat="%.6f" lon="%.6f"><time>%s</time>`, p.Lat, p.Lon, p.At.UTC().Format(time.RFC3339))
		if p.Note != "" {
			b.WriteString("<name>" + xmlEsc(p.Note) + "</name>")
		}
		b.WriteString("</trkpt>\n")
	}
	b.WriteString("</trkseg></trk></gpx>\n")
	return b.String()
}

func KML(name string, pts []TrackPoint) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n<kml><Document><name>" + xmlEsc(name) + "</name>\n")
	for _, p := range pts {
		if p.Note == "" {
			continue
		}
		fmt.Fprintf(&b, "<Placemark><name>%s</name><Point><coordinates>%.6f,%.6f,0</coordinates></Point></Placemark>\n",
			xmlEsc(p.Note), p.Lon, p.Lat)
	}
	b.WriteString("</Document></kml>\n")
	return b.String()
}

func xmlEsc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// ---- Idea 23: geofences + time per lot ----

type Geofence struct {
	Name     string
	Lat, Lon float64
	RadiusM  float64
}

func HaversineM(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000.0
	rad := math.Pi / 180
	dLat, dLon := (lat2-lat1)*rad, (lon2-lon1)*rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * R * math.Asin(math.Sqrt(a))
}

func (g Geofence) Contains(lat, lon float64) bool {
	return HaversineM(g.Lat, g.Lon, lat, lon) <= g.RadiusM
}

type FenceEvent struct {
	Fence string
	Enter bool
	At    time.Time
}

// FenceTracker emits enter/exit events and accumulates time per fence.
type FenceTracker struct {
	fences  []Geofence
	inside  map[string]bool
	entered map[string]time.Time
	Total   map[string]time.Duration
}

func NewFenceTracker(fences []Geofence) *FenceTracker {
	return &FenceTracker{fences: fences, inside: map[string]bool{},
		entered: map[string]time.Time{}, Total: map[string]time.Duration{}}
}

func (t *FenceTracker) Update(lat, lon float64, at time.Time) []FenceEvent {
	var ev []FenceEvent
	for _, f := range t.fences {
		now := f.Contains(lat, lon)
		if now && !t.inside[f.Name] {
			t.inside[f.Name], t.entered[f.Name] = true, at
			ev = append(ev, FenceEvent{f.Name, true, at})
		}
		if !now && t.inside[f.Name] {
			t.inside[f.Name] = false
			t.Total[f.Name] += at.Sub(t.entered[f.Name])
			ev = append(ev, FenceEvent{f.Name, false, at})
		}
	}
	return ev
}

// ---- Idea 24: local weather calculations ----

type WeatherDay struct {
	Date       time.Time
	RainMM     float64
	TMin, TMax float64
	Humidity   float64 // %
	LeafWetH   float64 // hours of leaf wetness
}

// DegreeDays above base temperature; never negative.
func DegreeDays(days []WeatherDay, base float64) float64 {
	total := 0.0
	for _, d := range days {
		if avg := (d.TMin + d.TMax) / 2; avg > base {
			total += avg - base
		}
	}
	return total
}

// DiseaseRiskSimple: declared rule — long leaf wetness + mild temps.
func DiseaseRiskSimple(days []WeatherDay) (level string, wetHours float64) {
	for _, d := range days {
		wetHours += d.LeafWetH
	}
	switch {
	case wetHours >= 40:
		return "alto", wetHours
	case wetHours >= 20:
		return "medio", wetHours
	default:
		return "bajo", wetHours
	}
}

// ---- Idea 25: LoRa store-and-forward queue (radio outside) ----

type LoRaMsg struct {
	ID       string
	From     string
	Payload  string
	Urgent   bool
	At       time.Time
	Attempts int
	Acked    bool
}

// StoreForward dedupes by ID, orders urgent first, and only drops a
// message after ack: zero silent loss.
type StoreForward struct {
	msgs map[string]*LoRaMsg
}

func NewStoreForward() *StoreForward { return &StoreForward{msgs: map[string]*LoRaMsg{}} }

// Receive returns false for a duplicate already stored.
func (s *StoreForward) Receive(m LoRaMsg) bool {
	if _, ok := s.msgs[m.ID]; ok {
		return false
	}
	cp := m
	s.msgs[m.ID] = &cp
	return true
}

func (s *StoreForward) Pending() []LoRaMsg {
	var out []LoRaMsg
	for _, m := range s.msgs {
		if !m.Acked {
			out = append(out, *m)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Urgent != out[j].Urgent {
			return out[i].Urgent
		}
		return out[i].At.Before(out[j].At)
	})
	return out
}

func (s *StoreForward) Ack(id string) bool {
	m, ok := s.msgs[id]
	if !ok {
		return false
	}
	m.Acked = true
	return true
}

// ---- Idea 26: sensor calibration (linear, with measured error) ----

type Calibration struct {
	Sensor string
	Slope  float64
	Offset float64
	RMSE   float64
	At     time.Time
}

// Calibrate fits corrected = slope*raw + offset by least squares from
// known standards. Needs >=2 distinct standards.
func Calibrate(sensor string, raw, known []float64, at time.Time) (Calibration, error) {
	if len(raw) != len(known) || len(raw) < 2 {
		return Calibration{}, fmt.Errorf("calibración necesita >=2 patrones")
	}
	n := float64(len(raw))
	var sx, sy, sxx, sxy float64
	for i := range raw {
		sx += raw[i]
		sy += known[i]
		sxx += raw[i] * raw[i]
		sxy += raw[i] * known[i]
	}
	den := n*sxx - sx*sx
	if den == 0 {
		return Calibration{}, fmt.Errorf("patrones sin variación: no calibrable")
	}
	slope := (n*sxy - sx*sy) / den
	offset := (sy - slope*sx) / n
	var se float64
	for i := range raw {
		d := slope*raw[i] + offset - known[i]
		se += d * d
	}
	return Calibration{sensor, slope, offset, math.Sqrt(se / n), at}, nil
}

func (c Calibration) Correct(raw float64) float64 { return c.Slope*raw + c.Offset }

// NeedsRecalibration after maxAge.
func (c Calibration) NeedsRecalibration(now time.Time, maxAge time.Duration) bool {
	return now.Sub(c.At) > maxAge
}

// ---- Idea 27: threshold irrigation advice with shown numbers ----

type IrrigationAdvice struct {
	Water   bool
	Reason  string
	SoilPct float64
	RainMM  float64
}

func AdviseIrrigation(soilPct, thresholdPct, rainLast24MM, rainForecastMM float64) IrrigationAdvice {
	a := IrrigationAdvice{SoilPct: soilPct, RainMM: rainLast24MM}
	switch {
	case rainForecastMM >= 10:
		a.Reason = fmt.Sprintf("esperar: pronóstico %.0f mm; humedad %.0f%% (umbral %.0f%%)", rainForecastMM, soilPct, thresholdPct)
	case soilPct < thresholdPct && rainLast24MM < 5:
		a.Water = true
		a.Reason = fmt.Sprintf("regar: humedad %.0f%% < umbral %.0f%% y lluvia 24h %.0f mm", soilPct, thresholdPct, rainLast24MM)
	default:
		a.Reason = fmt.Sprintf("esperar: humedad %.0f%% >= umbral %.0f%% o lluvia suficiente (%.0f mm)", soilPct, thresholdPct, rainLast24MM)
	}
	return a
}

// ---- Idea 28: drone flight grid over a rectangle lot ----

type Waypoint struct{ Lat, Lon float64 }

// FlightGrid lays parallel passes spaced spacingM over a lat/lon box.
func FlightGrid(minLat, minLon, maxLat, maxLon, spacingM float64) ([]Waypoint, error) {
	if spacingM <= 0 || maxLat <= minLat || maxLon <= minLon {
		return nil, fmt.Errorf("lote o espaciamiento inválido")
	}
	heightM := HaversineM(minLat, minLon, maxLat, minLon)
	rows := int(heightM/spacingM) + 1
	var out []Waypoint
	for r := 0; r < rows; r++ {
		lat := minLat + (maxLat-minLat)*float64(r)/float64(max(rows-1, 1))
		if r%2 == 0 {
			out = append(out, Waypoint{lat, minLon}, Waypoint{lat, maxLon})
		} else {
			out = append(out, Waypoint{lat, maxLon}, Waypoint{lat, minLon})
		}
	}
	return out, nil
}

// ---- Idea 29: node energy budget ----

type EnergyBudget struct {
	DailyWh      float64
	AutonomyDays float64
	PanelW       float64 // suggested, with cloudy-day margin
	LowBattery   bool
}

// SizeNode: load W continuous + sends/day; battery Wh usable at 80%.
func SizeNode(loadW float64, sendsPerDay int, sendWh, batteryWh, sunHours float64, cloudyDays float64) (EnergyBudget, error) {
	if loadW < 0 || batteryWh <= 0 || sunHours <= 0 {
		return EnergyBudget{}, fmt.Errorf("datos de energía inválidos")
	}
	daily := loadW*24 + float64(sendsPerDay)*sendWh
	autonomy := batteryWh * 0.8 / daily
	panel := daily / sunHours * 1.3 // losses + margin
	if cloudyDays > autonomy {
		panel *= 1.5
	}
	return EnergyBudget{daily, autonomy, panel, autonomy < cloudyDays}, nil
}

// ---- Idea 30: deferred sync, conflicts visible, never silent overwrite ----

type SyncRecord struct {
	ID      string          `json:"id"`
	Author  string          `json:"author"`
	At      time.Time       `json:"at"`
	Version int             `json:"version"`
	Body    json.RawMessage `json:"body"`
}

type SyncConflict struct {
	ID     string
	Local  SyncRecord
	Remote SyncRecord
}

// MergeSync: same ID + same version + different body = conflict kept
// whole for the user to choose. Newer version wins only if it is
// strictly newer AND based on the same lineage (version = old+1).
func MergeSync(local, remote []SyncRecord) (merged []SyncRecord, conflicts []SyncConflict) {
	byID := map[string]SyncRecord{}
	for _, r := range local {
		byID[r.ID] = r
	}
	for _, r := range remote {
		l, ok := byID[r.ID]
		if !ok {
			byID[r.ID] = r
			continue
		}
		if string(l.Body) == string(r.Body) {
			continue
		}
		if r.Version == l.Version+1 {
			byID[r.ID] = r
		} else if l.Version == r.Version+1 {
			// local already newer: keep
		} else {
			conflicts = append(conflicts, SyncConflict{r.ID, l, r})
		}
	}
	for _, r := range byID {
		merged = append(merged, r)
	}
	sort.Slice(merged, func(i, j int) bool { return merged[i].ID < merged[j].ID })
	return merged, conflicts
}
