package research

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLabelsAndStrength(t *testing.T) {
	if LabelExtrapolation.String() != "[extrapolación]" || EvidenceLabel("").String() != "[sin etiqueta]" {
		t.Fatal("render de etiquetas mal")
	}
	if EvidenceLabel("inventada").Valid() {
		t.Fatal("etiqueta inventada no debe valer")
	}
	if StrengthOpinion.CanSupport() || StrengthPreprint.CanSupport() || !StrengthPrimary.CanSupport() {
		t.Fatal("CanSupport mal: opinión/preprint no sostienen, primario sí")
	}
	if s, ok := ParseStrength("metaanálisis"); !ok || s != StrengthMetaAnalysis {
		t.Fatal("ParseStrength mal")
	}
	c := Claim{Text: "La dosis X bajó Y.", Label: LabelDirect}
	if c.Render() != "[directa] La dosis X bajó Y." {
		t.Fatalf("Render mal: %q", c.Render())
	}
}

func TestNormalizeDOI(t *testing.T) {
	good := map[string]string{
		"10.1234/AbC.Def":                    "10.1234/abc.def",
		"https://doi.org/10.1234/abc":        "10.1234/abc",
		"doi:10.1234/abc":                    "10.1234/abc",
		"  https://dx.doi.org/10.1234/abc. ": "10.1234/abc",
	}
	for in, want := range good {
		got, err := NormalizeDOI(in)
		if err != nil || got != want {
			t.Fatalf("NormalizeDOI(%q)=%q,%v want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "abc", "10.123/abc", "https://example.com/10.1234/abc"} {
		if _, err := NormalizeDOI(bad); err == nil {
			t.Fatalf("NormalizeDOI(%q) debió fallar", bad)
		}
	}
}

func TestVerifyCitation(t *testing.T) {
	c := Citation{ID: "c1", DOI: "https://doi.org/10.1234/cafe.2020",
		Title:   "Efecto del ácido húmico en café arábica",
		Authors: []string{"Tabares Franco, Lucas Mateo", "Jaramillo Ospina, Julián Andrés"},
		Year:    2020, Journal: "Revista de Café", Volume: "12", Pages: "34-45"}
	rec := &Record{DOI: "10.1234/cafe.2020", Title: "Efecto del acido humico en cafe arabica",
		Authors: []string{"Lucas Mateo Tabares Franco", "Julián Andrés Jaramillo Ospina"},
		Year:    2020, Journal: "Revista de Café", Volume: "12", Pages: "34-45"}
	if r := Verify(c, rec); !r.Citable() || r.Score < 0.99 {
		t.Fatalf("debió verificar: %+v", r)
	}
	// Delegate copied metadata wrong: year + pages + author count.
	bad := c
	bad.Year, bad.Pages, bad.Authors = 2019, "34-54", c.Authors[:1]
	r := Verify(bad, rec)
	if r.Status != CitationMismatch || len(r.Mismatches) != 3 {
		t.Fatalf("debió cazar 3 discrepancias: %+v", r)
	}
	// Not found => †; malformed / absent DOI+URL => unverifiable.
	if r := Verify(c, nil); r.Status != CitationNotFound || r.Mark() != "†" {
		t.Fatalf("no localizada mal: %+v", r)
	}
	if r := Verify(Citation{ID: "x", Title: "Sin DOI"}, rec); r.Status != CitationUnverifiable {
		t.Fatalf("sin DOI ni URL mal: %+v", r)
	}
	if r := Verify(Citation{ID: "x", DOI: "no-es-doi", Title: "T"}, rec); r.Status != CitationUnverifiable {
		t.Fatalf("DOI malformado mal: %+v", r)
	}
	// Sharing only the second surname is a different author.
	wrongAuthor := c
	wrongAuthor.Authors = []string{"Pérez Franco, Lucas Mateo", c.Authors[1]}
	if r := Verify(wrongAuthor, rec); r.Citable() {
		t.Fatalf("primer autor distinto no debe verificar: %+v", r)
	}
	// Different paper behind the DOI: title mismatch blocks.
	other := *rec
	other.Title = "Un tema completamente distinto sobre plátano"
	if r := Verify(c, &other); r.Citable() {
		t.Fatalf("título ajeno no debe verificar: %+v", r)
	}
	// Bibliography keeps only verified, excludes with reason.
	c2 := bad
	c2.ID = "c2"
	citable, excluded := Bibliography([]Citation{c, c2, {ID: "nunca"}},
		map[string]VerifyResult{"c1": Verify(c, rec), "c2": Verify(c2, rec)})
	if len(citable) != 1 || len(excluded) != 2 {
		t.Fatalf("bibliografía mal: citables=%d excluidas=%d", len(citable), len(excluded))
	}
}

type fakeFetcher struct {
	entry RetractionEntry
	err   error
	calls int
}

func (f *fakeFetcher) Fetch(_ context.Context, doi string) (RetractionEntry, error) {
	f.calls++
	if f.err != nil {
		return RetractionEntry{}, f.err
	}
	e := f.entry
	e.DOI = doi
	return e, nil
}

func TestRetractionCacheOfflineFirst(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "retractions.json")
	cache := NewCache(path)
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	cache.Now = func() time.Time { return now }

	// Offline + never checked = honest unknown, never "clean".
	res, err := cache.Check(context.Background(), "10.1234/abc", nil)
	if err != nil || res.Entry.Status != StatusUnknown || res.Warning == "" {
		t.Fatalf("offline desconocido mal: %+v err=%v", res, err)
	}
	// Explicit fetcher fills the cache; second check is cache-only.
	fetcher := &fakeFetcher{entry: RetractionEntry{Status: StatusRetracted, NoticeDOI: "10.1234/notice", Source: "fake"}}
	res, err = cache.Check(context.Background(), "https://doi.org/10.1234/ABC", fetcher)
	if err != nil || res.Entry.Status != StatusRetracted || res.FromCache || fetcher.calls != 1 {
		t.Fatalf("fetch mal: %+v calls=%d err=%v", res, fetcher.calls, err)
	}
	res, err = cache.Check(context.Background(), "10.1234/abc", fetcher)
	if err != nil || !res.FromCache || fetcher.calls != 1 {
		t.Fatalf("segunda vez debió salir de caché: %+v calls=%d", res, fetcher.calls)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Fatalf("caché no es 0600: %v", info.Mode())
	}
	// After TTL: stale flagged offline; fetch failure keeps stale.
	now = now.Add(DefaultCacheTTL + time.Hour)
	res, err = cache.Check(context.Background(), "10.1234/abc", nil)
	if err != nil || !res.Stale || res.Entry.Status != StatusRetracted {
		t.Fatalf("vencido offline mal: %+v err=%v", res, err)
	}
	failing := &fakeFetcher{err: errors.New("sin red")}
	res, err = cache.Check(context.Background(), "10.1234/abc", failing)
	if err != nil || !res.Stale || !strings.Contains(res.Warning, "vencido") {
		t.Fatalf("fallo con vencido mal: %+v err=%v", res, err)
	}
	if _, err := cache.Check(context.Background(), "10.1234/nuevo", failing); err == nil {
		t.Fatal("fallo sin caché debió devolver error")
	}
	// Persistence across instances + prune.
	cache2 := NewCache(path)
	cache2.Now = cache.Now
	if dois, err := cache2.DOIs(); err != nil || len(dois) != 1 || dois[0] != "10.1234/abc" {
		t.Fatalf("persistencia mal: %v err=%v", dois, err)
	}
	if removed, err := cache2.Prune(time.Hour); err != nil || removed != 1 {
		t.Fatalf("prune mal: %d err=%v", removed, err)
	}
	// Corrupt cache fails loud.
	if err := os.WriteFile(path, []byte("{roto"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := NewCache(path).Get("10.1234/abc"); err == nil {
		t.Fatal("caché corrupta debió fallar en voz alta")
	}
}

func TestCrossrefFetcher(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		switch {
		case strings.Contains(r.URL.Path, "retracted"):
			fmt.Fprint(w, `{"message":{"DOI":"10.1234/retracted","update-to":[
				{"DOI":"10.1234/fix","type":"correction","label":"Correction"},
				{"DOI":"10.1234/ret","type":"retraction","label":"Retraction"}]}}`)
		case strings.Contains(r.URL.Path, "clean"):
			fmt.Fprint(w, `{"message":{"DOI":"10.1234/clean"}}`)
		case strings.Contains(r.URL.Path, "relation"):
			fmt.Fprint(w, `{"message":{"DOI":"10.1234/relation","relation":{"is-retracted-by":[{"id-type":"doi","id":"10.1234/ret2"}]}}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	f := CrossrefFetcher{BaseURL: srv.URL, Client: srv.Client()}

	e, err := f.Fetch(context.Background(), "10.1234/retracted")
	if err != nil || e.Status != StatusRetracted || e.NoticeDOI != "10.1234/ret" {
		t.Fatalf("retractado mal (la severidad manda sobre corrección): %+v err=%v", e, err)
	}
	if gotPath != "/works/10.1234%2Fretracted" {
		t.Fatalf("DOI debe ir escapado una vez en la ruta: %s", gotPath)
	}
	if e, err = f.Fetch(context.Background(), "10.1234/clean"); err != nil || e.Status != StatusClean {
		t.Fatalf("limpio mal: %+v err=%v", e, err)
	}
	if e, err = f.Fetch(context.Background(), "10.1234/relation"); err != nil || e.Status != StatusRetracted || e.NoticeDOI != "10.1234/ret2" {
		t.Fatalf("relación is-retracted-by mal: %+v err=%v", e, err)
	}
	if e, err = f.Fetch(context.Background(), "10.1234/ausente"); err != nil || e.Status != StatusNotFound {
		t.Fatalf("404 mal: %+v err=%v", e, err)
	}
}

func testPlan() Plan {
	return NewPlan("inv-1", "¿La dosis X sirve en café de Sevilla?",
		"Si no hay efecto directo, no se recomienda.",
		[]Front{{ID: "colombia", Question: "Evidencia colombiana"},
			{ID: "mundial", Question: "Evidencia mundial"}},
		Budget{MaxSearchesPerFront: 2, MaxSteps: 10, MaxSources: 10, MaxTokens: 0})
}

func TestPlanBudgetFailsClosed(t *testing.T) {
	p := testPlan()
	if problems := p.Validate(); len(problems) != 0 {
		t.Fatalf("plan válido con problemas: %v", problems)
	}
	// 0 tokens by default: any model spend is refused.
	if err := p.SpendTokens(1); !errors.Is(err, ErrBudgetExhausted) || p.TokensUsed != 0 {
		t.Fatalf("0 tokens no se impuso: err=%v used=%d", err, p.TokensUsed)
	}
	if err := p.LogSearch(SearchEntry{FrontID: "colombia", Lane: "colombia", Database: "BAC", Query: "cafe AND humico", Results: 9, Selected: 2}); err != nil {
		t.Fatal(err)
	}
	// Not-found without consequence is rejected and does not spend.
	if err := p.LogSearch(SearchEntry{FrontID: "colombia", Lane: "colombia", Database: "BAC", Query: "x", NotFound: "nada"}); err == nil {
		t.Fatal("no-encontrado sin consecuencia debió rechazarse")
	}
	if err := p.SpendSearch("colombia"); err != nil {
		t.Fatal(err)
	}
	if err := p.SpendSearch("colombia"); !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("tope por frente no cerró: %v", err)
	}
	if p.Fronts[0].SearchesUsed != 2 || p.Remaining()["busquedas:colombia"] != 0 {
		t.Fatal("contador superó el presupuesto")
	}
	// Cancel the stuck front with reason; it cannot spend after.
	if err := p.CancelFront("mundial", ""); err == nil {
		t.Fatal("cancelar sin motivo debió fallar")
	}
	if err := p.CancelFront("mundial", "sin primarias tras 2 pasadas"); err != nil {
		t.Fatal(err)
	}
	if err := p.SpendSearch("mundial"); err == nil {
		t.Fatal("frente cancelado no gasta")
	}
	// Saturation: two empty passes.
	if p.RecordPass(3) || p.RecordPass(0) || !p.RecordPass(0) || !p.Saturated {
		t.Fatal("saturación mal")
	}
	if p.RecordPass(1) || p.Saturated {
		t.Fatal("una primaria nueva rompe la saturación")
	}
	// Invalid plans are reported, not silently run.
	bad := NewPlan("", "", "", nil, Budget{})
	if len(bad.Validate()) < 3 {
		t.Fatalf("plan vacío debió reportar problemas: %v", bad.Validate())
	}
}

func gateCheckpoint() Checkpoint {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	p := testPlan()
	p.Fronts[0].State, p.Fronts[1].State = FrontDone, FrontDone
	p.Saturated = true
	src := func(id, doi, cit, key string) Source {
		return Source{ID: id, CitationID: cit, Title: "Estudio " + id, Label: LabelDirect,
			Strength: StrengthPrimary, Lane: "colombia", DOI: doi, ConsultedAt: now, IndependentKey: key}
	}
	return Checkpoint{
		Plan:    p,
		Sources: []Source{src("s1", "10.1234/a", "c1", "equipo-a"), src("s2", "10.1234/b", "c2", "equipo-b")},
		Claims: []Claim{{ID: "k1", Text: "La dosis X bajó Y 12 %.", Label: LabelDirect,
			SourceIDs: []string{"s1", "s2"}, LoadBearing: true}},
		Citations: []Citation{{ID: "c1", DOI: "10.1234/a", Title: "Estudio s1"},
			{ID: "c2", DOI: "10.1234/b", Title: "Estudio s2"}},
		Verdicts: map[string]VerifyResult{
			"c1": {CitationID: "c1", Status: CitationVerified},
			"c2": {CitationID: "c2", Status: CitationVerified}},
		Retractions: map[string]RetractionEntry{
			"10.1234/a": {DOI: "10.1234/a", Status: StatusClean, CheckedAt: now},
			"10.1234/b": {DOI: "10.1234/b", Status: StatusClean, CheckedAt: now}},
		Conflicts: []string{"ninguno"},
		Gaps:      []string{"sin ensayo en Sevilla; se mide en piloto"},
	}
}

func TestGatePassAndBlockers(t *testing.T) {
	if g := Gate(gateCheckpoint()); !g.Pass {
		t.Fatalf("debió pasar: bloqueos=%v", g.Blockers)
	}
	cases := []struct {
		name   string
		mutate func(*Checkpoint)
		want   string
	}{
		{"retractado", func(cp *Checkpoint) {
			e := cp.Retractions["10.1234/a"]
			e.Status = StatusRetracted
			cp.Retractions["10.1234/a"] = e
		}, "retractado"},
		{"sin chequeo retractación", func(cp *Checkpoint) {
			delete(cp.Retractions, "10.1234/b")
		}, "sin chequeo de retractación"},
		{"cita no verificada", func(cp *Checkpoint) {
			cp.Verdicts["c1"] = VerifyResult{CitationID: "c1", Status: CitationNotFound}
		}, "no verificada"},
		{"sin triangulación", func(cp *Checkpoint) {
			cp.Sources[1].IndependentKey = "equipo-a"
		}, "sin triangulación"},
		{"por verificar de carga", func(cp *Checkpoint) {
			cp.Claims[0].Label = LabelUnverified
		}, "etiquetada"},
		{"sin conflictos ni huecos", func(cp *Checkpoint) {
			cp.Conflicts, cp.Gaps = nil, nil
		}, "lista de"},
		{"frente abierto", func(cp *Checkpoint) {
			cp.Plan.Fronts[1].State = FrontActive
		}, "sigue"},
		{"opinión sola", func(cp *Checkpoint) {
			cp.Sources[0].Strength, cp.Sources[1].Strength = StrengthOpinion, StrengthOpinion
		}, "opinión"},
		{"sin fecha de consulta", func(cp *Checkpoint) {
			cp.Sources[0].ConsultedAt = time.Time{}
		}, "fecha de consulta"},
	}
	for _, tc := range cases {
		cp := gateCheckpoint()
		tc.mutate(&cp)
		g := Gate(cp)
		if g.Pass || !strings.Contains(strings.Join(g.Blockers, " | "), tc.want) {
			t.Fatalf("%s: debió bloquear con %q: %+v", tc.name, tc.want, g)
		}
	}
	// Non-load-bearing unverified warns but does not block alone.
	cp := gateCheckpoint()
	cp.Claims = append(cp.Claims, Claim{ID: "k2", Text: "Dato curioso.", Label: LabelUnverified})
	if g := Gate(cp); !g.Pass || len(g.Warnings) == 0 {
		t.Fatalf("por-verificar no-carga debió advertir sin bloquear: %+v", g)
	}
}

func TestCheckpointRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cp.json")
	cp := gateCheckpoint()
	if err := SaveCheckpoint(path, cp); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Fatalf("checkpoint no es 0600: %v", info.Mode())
	}
	back, err := LoadCheckpoint(path)
	if err != nil {
		t.Fatal(err)
	}
	if back.Plan.ID != "inv-1" || len(back.Claims) != 1 || !Gate(back).Pass {
		t.Fatalf("round-trip mal: %+v", back.Plan)
	}
	if _, err := LoadCheckpoint(filepath.Join(t.TempDir(), "no.json")); !os.IsNotExist(err) {
		t.Fatalf("ausente debió ser IsNotExist: %v", err)
	}
	if err := os.WriteFile(path, []byte(`{"schema_version":99}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCheckpoint(path); err == nil {
		t.Fatal("schema desconocida debió fallar")
	}
}

func TestSortAndTriangulationHelpers(t *testing.T) {
	now := time.Now()
	sources := []Source{
		{ID: "blog", Title: "Blog", Strength: StrengthOpinion, ConsultedAt: now},
		{ID: "meta", Title: "Meta", Strength: StrengthMetaAnalysis, ConsultedAt: now},
		{ID: "prim", Title: "Primario", Strength: StrengthPrimary, ConsultedAt: now},
	}
	sorted := SortSources(sources)
	if sorted[0].ID != "meta" || sorted[2].ID != "blog" {
		t.Fatalf("orden por fuerza mal: %v", sorted)
	}
	byID := map[string]Source{}
	for _, s := range sources {
		byID[s.ID] = s
	}
	claim := Claim{SourceIDs: []string{"meta", "prim", "fantasma"}}
	if claim.IndependentSources(byID) != 2 || claim.StrongestStrength(byID) != StrengthMetaAnalysis {
		t.Fatal("helpers de afirmación mal")
	}
	if problems := ValidateSource(Source{ID: "x"}); len(problems) < 3 {
		t.Fatalf("fuente vacía debió reportar problemas: %v", problems)
	}
}
