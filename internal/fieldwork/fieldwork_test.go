package fieldwork

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Synthetic fixtures only: "Finca Demo", codes invented for tests.
func fixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"fincas.csv": "codigo_finca;finca;productor;vereda;area_cafe\n" +
			"1000000001;Finca Demo Uno;Productor Demo;Vereda Demo;2,5\n" +
			"1000000002;Finca Demo Dos;Productora Demo;Vereda Demo;3,0\n",
		"lotes.csv": "codigo_finca;codigo_lote;area;variedad\n" +
			"1000000001;100000000101;1,5;Variedad Demo\n" +
			"1000000001;100000000102;1,0;Variedad Demo\n" +
			"1000000002;100000000201;3,0;Variedad Demo\n",
		"programacion.csv": "fecha;codigo_finca;objetivo;vf_realizada;vereda;area_renovada\n" +
			"2026-12-01;1000000001;VF-POT;S;Vereda Demo;1,2\n" +
			"2026-12-01;1000000002;VF-POT;S;Vereda Demo;0,8\n" +
			"2026-12-02;1000000001;VF-ZOCA;N;Vereda Demo;\n" +
			"2026-12-03;1000000002;VF-ZOCA;;Vereda Demo;\n" +
			"2026-12-04;9999999999;VF-POT;S;Vereda Lejana;0,5\n",
		"kardex-chapolas.csv": "codigo_finca;productor;material;fecha_entrega;cantidad;colinos_pendientes\n" +
			"1000000001;Nombre Viejo Demo;chapola;2026-11-01;1000;200\n",
		"viaticos.json": `{"valor_dia":10000,"km_por_lugar":{"Vereda Demo":25},` +
			`"dias_especiales":[{"fecha":"2026-12-05","lugar":"Ciudad Demo","km":300,"valor":15000,"nota":"evento"}]}`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func load(t *testing.T) *Dataset {
	t.Helper()
	ds, err := Load(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	return ds
}

func TestSummaryAndCrosses(t *testing.T) {
	ds := load(t)
	s := ds.Summary()
	if s.Farms != 2 || s.Lots != 3 {
		t.Fatalf("summary farms=%d lots=%d", s.Farms, s.Lots)
	}
	orphans := ds.Orphans()
	if len(orphans) != 1 || orphans[0].Code != "9999999999" {
		t.Fatalf("orphans=%+v", orphans)
	}
	mm := ds.NameMismatches()
	if len(mm) != 1 || mm[0].Registry != "Productor Demo" {
		t.Fatalf("mismatches=%+v (code must win, registry name is current)", mm)
	}
	if got := ds.Search("finca demo uno"); len(got) != 1 || got[0] != "1000000001" {
		t.Fatalf("search=%v", got)
	}
	hit := ds.Farm("1000000001")
	if len(hit.Lines) < 4 {
		t.Fatalf("farm lines=%d %v", len(hit.Lines), hit.Lines)
	}
}

func TestProgrammingAndAllowances(t *testing.T) {
	ds := load(t)
	visits := ds.Visits()
	sum := SummarizeVisits(visits)
	if sum.Total != 5 || sum.Done != 3 || sum.NotDone != 1 || sum.Unmarked != 1 {
		t.Fatalf("programming=%+v", sum)
	}
	if sum.AreaDone < 2.49 || sum.AreaDone > 2.51 {
		t.Fatalf("area done=%v want 2.5", sum.AreaDone)
	}
	days := ds.Allowances()
	// 2026-12-01 (2 done), 2026-12-04 (1 done, km missing),
	// 2026-12-05 special. N and blank days never pay.
	if len(days) != 3 {
		t.Fatalf("allowance days=%+v", days)
	}
	n, km, money, rated := AllowanceTotals(days)
	if n != 3 || km != 325 || money != 35000 || !rated {
		t.Fatalf("totals n=%d km=%v money=%v rated=%v", n, km, money, rated)
	}
	if !days[0].KmIsEstimate {
		t.Fatal("km from place table must be flagged as estimate")
	}
	if !days[1].KmMissing {
		t.Fatal("unknown place must flag missing km, not invent it")
	}
	csv := AllowancesCSV(days)
	if !strings.Contains(csv, "2026-12-01;Vereda Demo;2;25;si;10000") {
		t.Fatalf("csv:\n%s", csv)
	}
}

func TestFollowUpsAndPending(t *testing.T) {
	ds := load(t)
	now := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	fu := ds.FollowUps(now)
	// chapola delivered 2026-11-01: +15d due, +90d not yet.
	if len(fu) != 1 || fu[0].DaysOver != 34 {
		t.Fatalf("followups=%+v", fu)
	}
	pend := ds.Pending()
	if len(pend) != 1 || pend[0].Qty != 200 {
		t.Fatalf("pending=%+v", pend)
	}
}

func TestNoRateNoInventedMoney(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "programacion.csv"),
		[]byte("fecha;codigo_finca;vf_realizada\n2026-12-01;1000000001;S\n"), 0600)
	ds, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, _, money, rated := AllowanceTotals(ds.Allowances())
	if rated || money != 0 {
		t.Fatalf("without configured rate money must not be invented: %v %v", money, rated)
	}
}

func TestSymlinkEscapeSkipped(t *testing.T) {
	dir := fixture(t)
	outside := filepath.Join(t.TempDir(), "fuera.csv")
	os.WriteFile(outside, []byte("codigo_finca;finca\n1000000009;Fuera\n"), 0600)
	if err := os.Symlink(outside, filepath.Join(dir, "enlace.csv")); err != nil {
		t.Skip(err)
	}
	ds, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if ds.Summary().Farms != 2 {
		t.Fatalf("symlink outside authorized folder was read: %+v", ds.Summary())
	}
}
