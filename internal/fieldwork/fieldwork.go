// Package fieldwork is Chase's deterministic, 0-token lane for
// agricultural fieldwork: farm registries (spreadsheet
// exports), operational spreadsheets (commitments, deliveries,
// new plantings), monthly visit programming and travel-allowance
// (viáticos) calculation.
//
// Rules learned from real fieldwork, encoded here:
//   - The farm CODE is the only join key. Names go stale in
//     operational spreadsheets; a different name for the same code
//     is a warning, never a different farm and never a reason to
//     "fix" a code.
//   - Programmed visits are marked S (done) / N (not done); blank
//     means not yet marked, and Chase never guesses it.
//   - Travel-allowance days are days with at least one done visit,
//     plus special days the owner declares. Kilometres are the
//     real route of the day: Chase pre-fills an estimate per place
//     from the owner's own table and flags every estimate so the
//     owner corrects only what does not match. Rates and km tables
//     are configuration, never hardcoded personal values.
//   - Original macro workbooks are never mutated. Chase reads and
//     proposes (CSV/Markdown tables); the owner pastes/marks.
//
// Privacy: everything runs locally on a folder the owner points
// at. No data leaves the machine, no model is called.
package fieldwork

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/iglm/chase/internal/datatable"
	"github.com/iglm/chase/internal/office"
)

// Kind classifies a table by its role in the fieldwork system.
type Kind string

const (
	KindFarms       Kind = "fincas"
	KindLots        Kind = "lotes"
	KindGrowers     Kind = "caficultores"
	KindCommitments Kind = "compromisos"
	KindDeliveries  Kind = "entregas"
	KindPlantings   Kind = "nuevas_siembras"
	KindVisits      Kind = "programacion"
	KindAllowances  Kind = "viaticos"
	KindGeneric     Kind = "generica"
)

// NamedTable is one sheet/table loaded from the owner's folder.
type NamedTable struct {
	Source string // file name
	Sheet  string
	Kind   Kind
	Table  *datatable.Table
}

// Config holds owner-supplied rates and km estimates. Zero rate
// means "not configured": Chase reports days/km without inventing
// money.
type Config struct {
	DailyRate    float64            `json:"valor_dia"`
	SpecialRate  float64            `json:"valor_dia_especial"`
	KmByPlace    map[string]float64 `json:"km_por_lugar"`
	SpecialDays  []SpecialDay       `json:"dias_especiales"`
	FollowUpDays map[string][]int   `json:"seguimiento_dias"` // material -> days after delivery
}

// SpecialDay is an allowance day without done visits (delivery
// day, event, group activity) declared by the owner.
type SpecialDay struct {
	Date  string  `json:"fecha"` // 2006-01-02
	Place string  `json:"lugar"`
	Km    float64 `json:"km"`
	Rate  float64 `json:"valor"`
	Note  string  `json:"nota"`
}

// Dataset is every table found under one authorized folder.
type Dataset struct {
	Root   string
	Tables []NamedTable
	Config Config
	Notes  []string
}

var tableExts = map[string]bool{
	".csv": true, ".tsv": true, ".json": true,
	".xlsx": true, ".ods": true,
}

// Load reads every spreadsheet/table under root (bounded, never
// following symlinks that escape root) and classifies each sheet.
func Load(root string) (*Dataset, error) {
	abs, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("carpeta de campo no accesible: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("no es una carpeta: %s", root)
	}
	ds := &Dataset{Root: abs}
	ds.loadConfig()
	files := 0
	err = filepath.WalkDir(abs, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && path != abs {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if !tableExts[ext] || isConfigName(d.Name()) {
			return nil
		}
		if files >= 300 {
			ds.Notes = append(ds.Notes, "tope de 300 archivos alcanzado; resto omitido")
			return filepath.SkipAll
		}
		if real, e := filepath.EvalSymlinks(path); e != nil || !within(abs, real) {
			ds.Notes = append(ds.Notes, "omitido enlace fuera de la carpeta: "+d.Name())
			return nil
		}
		files++
		ds.loadFile(path, ext)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(ds.Tables) == 0 {
		return nil, fmt.Errorf("no encontré tablas (csv/tsv/json/xlsx/ods) en %s", root)
	}
	return ds, nil
}

func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func isConfigName(name string) bool {
	n := norm(name)
	return n == "fieldwork.json" || n == "viaticos.json" || n == "campo.json"
}

func (ds *Dataset) loadConfig() {
	for _, name := range []string{"fieldwork.json", "viaticos.json", "campo.json"} {
		data, err := os.ReadFile(filepath.Join(ds.Root, name))
		if err != nil {
			continue
		}
		var cfg Config
		if err := json.Unmarshal(data, &cfg); err == nil {
			ds.Config = cfg
			return
		}
		ds.Notes = append(ds.Notes, name+" no se pudo leer como JSON; ignorado")
	}
	// Environment fallback for the daily rate (never a default).
	if v := os.Getenv("CHASE_VIATICOS_DIA"); v != "" {
		if f, ok := datatable.ParseColombianNumber(v); ok {
			ds.Config.DailyRate = f
		}
	}
}

func (ds *Dataset) loadFile(path, ext string) {
	base := filepath.Base(path)
	switch ext {
	case ".csv", ".tsv", ".json":
		f, err := os.Open(path)
		if err != nil {
			ds.Notes = append(ds.Notes, base+": "+err.Error())
			return
		}
		defer f.Close()
		t, err := datatable.Parse(f, strings.TrimPrefix(ext, "."), datatable.ParseOptions{})
		if err != nil {
			ds.Notes = append(ds.Notes, base+": "+err.Error())
			return
		}
		ds.addTable(base, "", t)
	default: // xlsx / ods through the bounded office reader
		doc, err := office.Extract(path)
		if err != nil {
			ds.Notes = append(ds.Notes, base+": "+err.Error())
			return
		}
		for _, sheet := range doc.Sheets {
			if t, ok := tableFromRows(sheet.Rows); ok {
				ds.addTable(base, sheet.Name, t)
			}
		}
	}
}

// tableFromRows finds the real header row (operational workbooks
// often carry title rows above it) and builds a typed table.
func tableFromRows(rows [][]string) (*datatable.Table, bool) {
	header := -1
	for i := 0; i < len(rows) && i < 15; i++ {
		joined := norm(strings.Join(rows[i], " "))
		if strings.Contains(joined, "codigo") ||
			(strings.Contains(joined, "fecha") && (strings.Contains(joined, "finca") || strings.Contains(joined, "realizada") || strings.Contains(joined, "vereda"))) {
			header = i
			break
		}
	}
	if header < 0 {
		// First non-empty row with at least two cells.
		for i, r := range rows {
			n := 0
			for _, c := range r {
				if strings.TrimSpace(c) != "" {
					n++
				}
			}
			if n >= 2 {
				header = i
				break
			}
		}
	}
	if header < 0 || header+1 >= len(rows) {
		return nil, false
	}
	t, err := datatable.NewTable(rows[header], rows[header+1:], datatable.Limits{})
	if err != nil {
		return nil, false
	}
	return t, true
}

func (ds *Dataset) addTable(source, sheet string, t *datatable.Table) {
	ds.Tables = append(ds.Tables, NamedTable{
		Source: source, Sheet: sheet,
		Kind: classify(source+" "+sheet, t.Headers()), Table: t,
	})
}

func classify(name string, headers []string) Kind {
	n := norm(name)
	h := norm(strings.Join(headers, " "))
	switch {
	case strings.Contains(n, "viatico"):
		return KindAllowances
	case strings.Contains(n, "programacion") || strings.Contains(h, "realizada"):
		return KindVisits
	case strings.Contains(n, "kardex") || strings.Contains(n, "entrega") ||
		strings.Contains(n, "remision") || strings.Contains(n, "chapola") || strings.Contains(n, "colino"):
		return KindDeliveries
	case strings.Contains(n, "producto") || strings.Contains(n, "compromiso"):
		return KindCommitments
	case strings.Contains(n, "nueva") && strings.Contains(n, "siembra"):
		return KindPlantings
	case strings.Contains(n, "lote") || strings.Contains(n, "hectarea") || strings.Contains(h, "codigo lote"):
		return KindLots
	case strings.Contains(n, "caficultor") || strings.Contains(n, "productor"):
		return KindGrowers
	case strings.Contains(n, "finca"):
		return KindFarms
	}
	return KindGeneric
}

// ---- header helpers -------------------------------------------------

func norm(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		r = stripAccent(r)
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func stripAccent(r rune) rune {
	switch r {
	case 'á', 'à', 'ä', 'â':
		return 'a'
	case 'é', 'è', 'ë', 'ê':
		return 'e'
	case 'í', 'ì', 'ï', 'î':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô':
		return 'o'
	case 'ú', 'ù', 'ü', 'û':
		return 'u'
	case 'ñ':
		return 'n'
	}
	return r
}

// col finds a column whose normalized header contains any alias
// (aliases already normalized, most specific first).
func col(t *datatable.Table, aliases ...string) int {
	headers := t.Headers()
	for _, a := range aliases {
		for i, h := range headers {
			if norm(h) == a {
				return i
			}
		}
	}
	for _, a := range aliases {
		for i, h := range headers {
			if strings.Contains(norm(h), a) {
				return i
			}
		}
	}
	return -1
}

func cell(row []datatable.Value, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i].Display())
}

func codeCol(t *datatable.Table) int {
	return col(t, "codigo finca", "cod finca", "codigo de finca", "codigo")
}

// nameCol finds the grower/farm name column, never the code column
// (a header like "codigo finca" contains "finca" but holds codes).
func nameCol(t *datatable.Table) int {
	ci := codeCol(t)
	for _, a := range []string{"nombre productor", "productor", "caficultor", "nombre finca", "finca"} {
		for i, h := range t.Headers() {
			if i != ci && !strings.Contains(norm(h), "codigo") && norm(h) == a {
				return i
			}
		}
	}
	for _, a := range []string{"nombre productor", "productor", "caficultor", "nombre finca", "finca"} {
		for i, h := range t.Headers() {
			if i != ci && !strings.Contains(norm(h), "codigo") && strings.Contains(norm(h), a) {
				return i
			}
		}
	}
	return -1
}

// Code normalizes a farm code: digits only, leading zeros kept.
func Code(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func num(s string) (float64, bool) {
	if s == "" {
		return 0, false
	}
	return datatable.ParseColombianNumber(s)
}

func parseDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	if t, ok := datatable.ParseDate(s); ok {
		return t, true
	}
	// Excel serial date (xlsx cells often arrive as numbers).
	if f, err := strconv.ParseFloat(s, 64); err == nil && f > 20000 && f < 80000 {
		base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
		return base.AddDate(0, 0, int(f)), true
	}
	return time.Time{}, false
}

// ---- summary & crosses ----------------------------------------------

// Summary counts what the folder holds, by role.
type Summary struct {
	Tables     int
	ByKind     map[Kind]int
	Rows       int
	Farms      int // distinct codes in fincas tables
	Lots       int
	Growers    int
	AreaCoffee float64
	Notes      []string
}

func (ds *Dataset) Summary() Summary {
	s := Summary{ByKind: map[Kind]int{}, Notes: ds.Notes}
	farms := map[string]bool{}
	for _, nt := range ds.Tables {
		s.Tables++
		s.ByKind[nt.Kind]++
		s.Rows += nt.Table.NumRows()
		switch nt.Kind {
		case KindFarms:
			ci := codeCol(nt.Table)
			ai := col(nt.Table, "area cafe", "area en cafe", "hectareas cafe", "area")
			for _, row := range nt.Table.Rows {
				if c := Code(cell(row, ci)); c != "" && !farms[c] {
					farms[c] = true
					if v, ok := num(cell(row, ai)); ok {
						s.AreaCoffee += v
					}
				}
			}
		case KindLots:
			s.Lots += nt.Table.NumRows()
		case KindGrowers:
			s.Growers += nt.Table.NumRows()
		}
	}
	s.Farms = len(farms)
	return s
}

func (ds *Dataset) farmCodes() map[string]bool {
	out := map[string]bool{}
	for _, nt := range ds.Tables {
		if nt.Kind != KindFarms && nt.Kind != KindLots {
			continue
		}
		ci := codeCol(nt.Table)
		for _, row := range nt.Table.Rows {
			if c := Code(cell(row, ci)); c != "" {
				out[c] = true
			}
		}
	}
	return out
}

// Orphan is a code used by an operational table that the registry
// does not know. Reported, never auto-created.
type Orphan struct {
	Code   string
	Source string
	Kind   Kind
	Rows   int
}

func (ds *Dataset) Orphans() []Orphan {
	known := ds.farmCodes()
	if len(known) == 0 {
		return nil
	}
	seen := map[string]*Orphan{}
	for _, nt := range ds.Tables {
		if nt.Kind == KindFarms || nt.Kind == KindLots || nt.Kind == KindGrowers {
			continue
		}
		ci := codeCol(nt.Table)
		if ci < 0 {
			continue
		}
		for _, row := range nt.Table.Rows {
			c := Code(cell(row, ci))
			if c == "" || known[c] {
				continue
			}
			key := c + "|" + nt.Source + nt.Sheet
			if o, ok := seen[key]; ok {
				o.Rows++
			} else {
				seen[key] = &Orphan{Code: c, Source: nt.Source, Kind: nt.Kind, Rows: 1}
			}
		}
	}
	out := make([]Orphan, 0, len(seen))
	for _, o := range seen {
		out = append(out, *o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// NameMismatch: same code, different grower/farm name between the
// registry and an operational table. The code wins; the registry
// name is the current one.
type NameMismatch struct {
	Code, Registry, Other, Source string
}

func (ds *Dataset) NameMismatches() []NameMismatch {
	registry := map[string]string{}
	for _, nt := range ds.Tables {
		if nt.Kind != KindFarms {
			continue
		}
		ci := codeCol(nt.Table)
		ni := nameCol(nt.Table)
		for _, row := range nt.Table.Rows {
			if c := Code(cell(row, ci)); c != "" && cell(row, ni) != "" {
				registry[c] = cell(row, ni)
			}
		}
	}
	var out []NameMismatch
	seen := map[string]bool{}
	for _, nt := range ds.Tables {
		if nt.Kind == KindFarms || nt.Kind == KindLots || nt.Kind == KindGrowers {
			continue
		}
		ci := codeCol(nt.Table)
		ni := nameCol(nt.Table)
		if ci < 0 || ni < 0 {
			continue
		}
		for _, row := range nt.Table.Rows {
			c, name := Code(cell(row, ci)), cell(row, ni)
			if c == "" || name == "" {
				continue
			}
			if reg, ok := registry[c]; ok && norm(reg) != norm(name) && !seen[c+nt.Source] {
				seen[c+nt.Source] = true
				out = append(out, NameMismatch{c, reg, name, nt.Source})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// ---- farm lookup -----------------------------------------------------

// FarmHit is everything known about one code, with sources.
type FarmHit struct {
	Code  string
	Lines []string // "source/sheet: header=value · ..."
}

func (ds *Dataset) Farm(code string) FarmHit {
	code = Code(code)
	hit := FarmHit{Code: code}
	for _, nt := range ds.Tables {
		ci := codeCol(nt.Table)
		if ci < 0 {
			continue
		}
		headers := nt.Table.Headers()
		for _, row := range nt.Table.Rows {
			if Code(cell(row, ci)) != code {
				continue
			}
			var parts []string
			for i, h := range headers {
				if v := cell(row, i); v != "" {
					parts = append(parts, h+"="+v)
				}
			}
			src := nt.Source
			if nt.Sheet != "" {
				src += "/" + nt.Sheet
			}
			hit.Lines = append(hit.Lines, fmt.Sprintf("[%s] %s: %s", nt.Kind, src, strings.Join(parts, " · ")))
		}
	}
	return hit
}

// Search finds codes whose rows mention a term (name, farm,
// village). Returns codes; the caller then shows Farm(code) so
// the current registry name is what the owner reads.
func (ds *Dataset) Search(term string) []string {
	term = norm(term)
	if term == "" {
		return nil
	}
	found := map[string]bool{}
	for _, nt := range ds.Tables {
		ci := codeCol(nt.Table)
		if ci < 0 {
			continue
		}
		for _, row := range nt.Table.Rows {
			for _, v := range row {
				if strings.Contains(norm(v.Display()), term) {
					if c := Code(cell(row, ci)); c != "" {
						found[c] = true
					}
					break
				}
			}
		}
	}
	out := make([]string, 0, len(found))
	for c := range found {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

// ---- visit programming ----------------------------------------------

// Visit is one programmed farm visit.
type Visit struct {
	Date      time.Time
	Code      string
	Done      string // "S", "N" or "" (unmarked)
	Objective string
	Place     string
	AreaDone  float64
	Source    string
}

func (ds *Dataset) Visits() []Visit {
	var out []Visit
	for _, nt := range ds.Tables {
		if nt.Kind != KindVisits {
			continue
		}
		t := nt.Table
		di := col(t, "fecha labor", "fecha visita", "fecha")
		ci := codeCol(t)
		ri := col(t, "vf realizada", "visita realizada", "realizada", "s n")
		oi := col(t, "objetivo", "labor", "actividad")
		pi := col(t, "vereda", "lugar", "zona")
		ai := col(t, "area renovada", "area reportada", "area")
		for _, row := range t.Rows {
			date, ok := parseDate(cell(row, di))
			code := Code(cell(row, ci))
			if !ok && code == "" {
				continue
			}
			done := strings.ToUpper(strings.TrimSpace(cell(row, ri)))
			if done != "S" && done != "N" {
				done = ""
			}
			area, _ := num(cell(row, ai))
			out = append(out, Visit{date, code, done, cell(row, oi), cell(row, pi), area, nt.Source})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out
}

// ProgrammingSummary aggregates S/N/unmarked and renovated area.
type ProgrammingSummary struct {
	Total, Done, NotDone, Unmarked int
	AreaDone                       float64
	ByObjective                    map[string]int
}

func SummarizeVisits(visits []Visit) ProgrammingSummary {
	s := ProgrammingSummary{ByObjective: map[string]int{}}
	for _, v := range visits {
		s.Total++
		switch v.Done {
		case "S":
			s.Done++
			s.AreaDone += v.AreaDone
		case "N":
			s.NotDone++
		default:
			s.Unmarked++
		}
		if v.Objective != "" {
			s.ByObjective[v.Objective]++
		}
	}
	return s
}

// ---- travel allowances (viáticos) ------------------------------------

// AllowanceDay is one payable day.
type AllowanceDay struct {
	Date         time.Time
	Place        string
	Visits       int
	Km           float64
	KmIsEstimate bool
	KmMissing    bool
	Rate         float64
	Special      string
}

// Allowances computes payable days: days with >=1 done visit plus
// declared special days. Km comes from the owner's place table as
// a flagged estimate; money only when a rate is configured.
func (ds *Dataset) Allowances() []AllowanceDay {
	byDay := map[string]*AllowanceDay{}
	places := map[string]map[string]int{}
	for _, v := range ds.Visits() {
		if v.Done != "S" || v.Date.IsZero() {
			continue
		}
		key := v.Date.Format("2006-01-02")
		d, ok := byDay[key]
		if !ok {
			d = &AllowanceDay{Date: v.Date, Rate: ds.Config.DailyRate}
			byDay[key] = d
			places[key] = map[string]int{}
		}
		d.Visits++
		if v.Place != "" {
			places[key][v.Place]++
		}
	}
	for key, d := range byDay {
		best, n := "", -1
		for p, c := range places[key] {
			if c > n {
				best, n = p, c
			}
		}
		d.Place = best
		if km, ok := ds.kmFor(best); ok {
			d.Km, d.KmIsEstimate = km, true
		} else {
			d.KmMissing = true
		}
	}
	for _, sp := range ds.Config.SpecialDays {
		date, ok := parseDate(sp.Date)
		if !ok {
			continue
		}
		key := date.Format("2006-01-02")
		if d, exists := byDay[key]; exists {
			// Same day already payable by visits: annotate, and
			// take the declared real km over the estimate.
			d.Special = sp.Note
			if sp.Km > 0 {
				d.Km, d.KmIsEstimate, d.KmMissing = sp.Km, false, false
			}
			continue
		}
		rate := sp.Rate
		if rate == 0 {
			rate = ds.Config.SpecialRate
		}
		if rate == 0 {
			rate = ds.Config.DailyRate
		}
		byDay[key] = &AllowanceDay{Date: date, Place: sp.Place, Km: sp.Km,
			KmMissing: sp.Km == 0, Rate: rate, Special: sp.Note}
	}
	out := make([]AllowanceDay, 0, len(byDay))
	for _, d := range byDay {
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out
}

func (ds *Dataset) kmFor(place string) (float64, bool) {
	if place == "" {
		return 0, false
	}
	for k, v := range ds.Config.KmByPlace {
		if norm(k) == norm(place) {
			return v, true
		}
	}
	return 0, false
}

// AllowanceTotals sums days, km and money (money only if rated).
func AllowanceTotals(days []AllowanceDay) (n int, km, money float64, rated bool) {
	for _, d := range days {
		n++
		km += d.Km
		if d.Rate > 0 {
			rated = true
			money += d.Rate
		}
	}
	return
}

// AllowancesCSV renders the table to paste into the owner's
// template. Estimates are marked; originals are never mutated.
func AllowancesCSV(days []AllowanceDay) string {
	var b strings.Builder
	b.WriteString("fecha;lugar;visitas_realizadas;km;km_es_estimado;valor_dia;nota\n")
	for _, d := range days {
		est := "no"
		if d.KmIsEstimate {
			est = "si"
		}
		if d.KmMissing {
			est = "sin_dato"
		}
		fmt.Fprintf(&b, "%s;%s;%d;%.0f;%s;%.0f;%s\n",
			d.Date.Format("2006-01-02"), d.Place, d.Visits, d.Km, est, d.Rate, d.Special)
	}
	return b.String()
}

// ---- deliveries, follow-ups, pending ---------------------------------

// FollowUp is a post-delivery visit that is due or overdue.
type FollowUp struct {
	Code      string
	Material  string
	Delivered time.Time
	Due       time.Time
	DaysOver  int
	Source    string
}

// default follow-up cadence when the owner configures none:
// seedlings (chapola) at 15 and 90 days, cuttings (colino) at 30.
func (ds *Dataset) followUpDays(material string) []int {
	for k, v := range ds.Config.FollowUpDays {
		if strings.Contains(norm(material), norm(k)) {
			return v
		}
	}
	m := norm(material)
	switch {
	case strings.Contains(m, "chapola"):
		return []int{15, 90}
	case strings.Contains(m, "colino"):
		return []int{30}
	}
	return nil
}

func (ds *Dataset) FollowUps(now time.Time) []FollowUp {
	var out []FollowUp
	for _, nt := range ds.Tables {
		if nt.Kind != KindDeliveries {
			continue
		}
		t := nt.Table
		ci := codeCol(t)
		di := col(t, "fecha entrega", "fecha")
		mi := col(t, "material", "tipo", "producto")
		for _, row := range t.Rows {
			date, ok := parseDate(cell(row, di))
			if !ok {
				continue
			}
			material := cell(row, mi)
			if material == "" {
				material = nt.Sheet + " " + nt.Source
			}
			for _, days := range ds.followUpDays(material) {
				due := date.AddDate(0, 0, days)
				if !due.After(now) {
					out = append(out, FollowUp{Code(cell(row, ci)), material, date, due,
						int(now.Sub(due).Hours() / 24), nt.Source})
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Due.Before(out[j].Due) })
	return out
}

// PendingRow is a commitment/delivery row with something pending.
type PendingRow struct {
	Code, What, Source string
	Qty                float64
}

func (ds *Dataset) Pending() []PendingRow {
	var out []PendingRow
	for _, nt := range ds.Tables {
		if nt.Kind != KindDeliveries && nt.Kind != KindCommitments && nt.Kind != KindPlantings {
			continue
		}
		t := nt.Table
		ci := codeCol(t)
		for i, h := range t.Headers() {
			nh := norm(h)
			if !strings.Contains(nh, "pendiente") && !strings.Contains(nh, "sin sembrar") && !strings.Contains(nh, "por entregar") {
				continue
			}
			for _, row := range t.Rows {
				if v, ok := num(cell(row, i)); ok && v > 0 {
					out = append(out, PendingRow{Code(cell(row, ci)), h, nt.Source, v})
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// ---- cut-over-cut diff ------------------------------------------------

// Diff compares two registry cuts (this dataset vs an older one).
type Diff struct {
	FarmsBefore, FarmsAfter int
	Added, Removed          []string
	LotsBefore, LotsAfter   int
}

func (ds *Dataset) DiffFrom(older *Dataset) Diff {
	before, after := older.farmCodes(), ds.farmCodes()
	d := Diff{FarmsBefore: len(before), FarmsAfter: len(after),
		LotsBefore: older.Summary().Lots, LotsAfter: ds.Summary().Lots}
	for c := range after {
		if !before[c] {
			d.Added = append(d.Added, c)
		}
	}
	for c := range before {
		if !after[c] {
			d.Removed = append(d.Removed, c)
		}
	}
	sort.Strings(d.Added)
	sort.Strings(d.Removed)
	return d
}
