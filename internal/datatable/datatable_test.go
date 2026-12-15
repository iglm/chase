package datatable

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func mustParseCSV(t *testing.T, input string) *Table {
	t.Helper()
	table, err := ParseCSV(strings.NewReader(input), ParseOptions{})
	if err != nil {
		t.Fatalf("ParseCSV: %v", err)
	}
	return table
}

func cell(t *testing.T, table *Table, row int, column string) Value {
	t.Helper()
	idx, err := table.ColumnIndex(column)
	if err != nil {
		t.Fatalf("ColumnIndex(%q): %v", column, err)
	}
	return table.Rows[row][idx]
}

func approx(t *testing.T, got, want float64, what string) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestColombianNumberInference(t *testing.T) {
	cases := []struct {
		in   string
		want float64
		ok   bool
	}{
		{"1.234.567,89", 1234567.89, true},
		{"1,234", 1.234, true},
		{"1.234", 1234, true},      // thousands dot
		{"0.123", 0.123, true},     // leading zero: decimal point
		{"1234.56", 1234.56, true}, // long integer part: decimal point
		{"1,234,567.89", 1234567.89, true},
		{"$ 1.234.000", 1234000, true},
		{"1.234.000 COP", 1234000, true},
		{"(1.234,5)", -1234.5, true},
		{"-1.234,5", -1234.5, true},
		{"1234,5-", -1234.5, true},
		{"1 234 567,89", 1234567.89, true},
		{"0,5", 0.5, true},
		{",5", 0.5, true},
		{"1,5e3", 1500, true},
		{"42", 42, true},
		{"0", 0, true},
		{"00123", 0, false},    // code with leading zeros
		{"00,5", 0, false},     // ditto
		{"12,5%", 0, false},    // percent: never rescaled silently
		{"12.34.56", 0, false}, // broken grouping
		{"1.23.456", 0, false},
		{"NaN", 0, false},
		{"Inf", 0, false},
		{"1e999", 0, false},
		{"12a", 0, false},
		{"1 2", 0, false}, // broken space grouping
		{"", 0, false},
		{"-", 0, false},
		{"5,", 0, false},
	}
	for _, c := range cases {
		got, ok := ParseColombianNumber(c.in)
		if ok != c.ok {
			t.Errorf("ParseColombianNumber(%q) ok=%v, want %v (got %v)", c.in, ok, c.ok, got)
			continue
		}
		if ok {
			approx(t, got, c.want, "ParseColombianNumber("+c.in+")")
		}
	}
}

func TestDateInference(t *testing.T) {
	cases := []struct{ in, want string }{
		{"02/01/2026", "2026-01-02"}, // day/month: 2 January
		{"2/1/2026", "2026-01-02"},
		{"2026-01-02", "2026-01-02"},
		{"02-01-2026", "2026-01-02"},
		{"02.01.2026", "2026-01-02"},
		{"2 de enero de 2026", "2026-01-02"},
		{"02-ene-2026", "2026-01-02"},
		{"15 de diciembre de 2026", "2026-12-15"},
		{"02/01/26", "2026-01-02"},
		{"02/01/99", "1999-01-02"},
		{"2026-01-02 15:04:05", "2026-01-02T15:04:05Z"},
	}
	for _, c := range cases {
		v := Infer(c.in)
		if v.Kind != KindDate {
			t.Errorf("Infer(%q) kind=%v, want fecha", c.in, v.Kind)
			continue
		}
		if v.Display() != c.want {
			t.Errorf("Infer(%q) = %q, want %q", c.in, v.Display(), c.want)
		}
	}
	for _, bad := range []string{"31/02/2026", "2026-13-01", "32/01/2026", "02/01/1800", "20260102", "ayer"} {
		if v := Infer(bad); v.Kind == KindDate {
			t.Errorf("Infer(%q) should not be a date, got %v", bad, v.Display())
		}
	}
}

func TestInferMisc(t *testing.T) {
	if v := Infer(" 00123 "); v.Kind != KindString || v.Text != "00123" {
		t.Errorf("leading-zero code mangled: %+v", v)
	}
	for _, null := range []string{"", "  ", "NULL", "N/A", "sin dato", "-", "NaN"} {
		if v := Infer(null); !v.IsNull() {
			t.Errorf("Infer(%q) = %+v, want null", null, v)
		}
	}
	if v := Infer("sí"); v.Kind != KindBool || !v.Bool {
		t.Errorf("sí: %+v", v)
	}
	if v := Infer("No"); v.Kind != KindBool || v.Bool {
		t.Errorf("No: %+v", v)
	}
	if v := Infer("1"); v.Kind != KindNumber {
		t.Errorf("1 must stay numeric, not bool: %+v", v)
	}
}

func TestParseCSVColombianExcel(t *testing.T) {
	table := mustParseCSV(t, "vereda;precio;fecha;codigo\n"+
		"El Venado;$ 1.234.567,89;02/01/2026;00123\n"+
		"Palmichal;2.500,5;15/02/2026;00456\n")
	if table.NumRows() != 2 || table.NumCols() != 4 {
		t.Fatalf("shape %dx%d", table.NumRows(), table.NumCols())
	}
	approx(t, cell(t, table, 0, "precio").Num, 1234567.89, "precio[0]")
	approx(t, cell(t, table, 1, "precio").Num, 2500.5, "precio[1]")
	if got := cell(t, table, 0, "fecha").Display(); got != "2026-01-02" {
		t.Errorf("fecha = %q", got)
	}
	if got := cell(t, table, 0, "codigo"); got.Kind != KindString || got.Text != "00123" {
		t.Errorf("codigo = %+v", got)
	}
	if table.Columns[1].Kind != KindNumber || table.Columns[2].Kind != KindDate {
		t.Errorf("column kinds: %+v", table.Columns)
	}
	// Column lookup ignores case/accents/spaces.
	if _, err := table.ColumnIndex(" PRECIO "); err != nil {
		t.Errorf("ColumnIndex accent/case: %v", err)
	}
}

func TestParseTSVAndQuoted(t *testing.T) {
	table, err := ParseTSV(strings.NewReader("nombre\tnota\n\"a\tb\"\t\"dijo \"\"hola\"\"\"\n"), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := cell(t, table, 0, "nombre").Text; got != "a\tb" {
		t.Errorf("quoted tab cell = %q", got)
	}
	if got := cell(t, table, 0, "nota").Text; got != `dijo "hola"` {
		t.Errorf("quoted quotes cell = %q", got)
	}
	// BOM + quoted newline + quoted delimiter.
	table = mustParseCSV(t, "\xef\xbb\xbfnombre,nota\n\"línea1\nlínea2\",\"a,b\"\n")
	if got := cell(t, table, 0, "nota").Text; got != "a,b" {
		t.Errorf("quoted delimiter = %q", got)
	}
	if !strings.Contains(cell(t, table, 0, "nombre").Text, "\n") {
		t.Errorf("quoted newline lost: %q", cell(t, table, 0, "nombre").Text)
	}
}

func TestParseJSONShapes(t *testing.T) {
	// Array of objects: union of keys, first-seen order.
	table, err := ParseJSON(strings.NewReader(
		`[{"vereda":"El Venado","precio":"1.234,5"},{"vereda":"Palmichal","extra":true,"precio":2500}]`),
		ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(table.Headers(), ","); got != "vereda,precio,extra" {
		t.Errorf("headers = %q", got)
	}
	approx(t, cell(t, table, 0, "precio").Num, 1234.5, "precio string inferred")
	if !cell(t, table, 0, "extra").IsNull() {
		t.Error("missing key should be null")
	}
	if v := cell(t, table, 1, "extra"); v.Kind != KindBool || !v.Bool {
		t.Errorf("extra = %+v", v)
	}
	// Array of arrays with header.
	table, err = ParseJSON(strings.NewReader(`[["a","b"],[1,2],[3]]`), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if table.NumRows() != 2 || !cell(t, table, 1, "b").IsNull() {
		t.Errorf("array-of-arrays: %+v", table.Rows)
	}
	// NDJSON.
	table, err = ParseJSON(strings.NewReader("{\"a\":1}\n{\"a\":2,\"b\":\"x\"}\n"), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if table.NumRows() != 2 || table.NumCols() != 2 {
		t.Errorf("ndjson shape %dx%d", table.NumRows(), table.NumCols())
	}
	// Nested cell becomes compact JSON text, key order preserved.
	table, err = ParseJSON(strings.NewReader(`[{"a":{"z":1,"y":[2,3]}}]`), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := cell(t, table, 0, "a").Text; got != `{"z":1,"y":[2,3]}` {
		t.Errorf("nested cell = %q", got)
	}
	// Duplicate keys: last wins.
	table, err = ParseJSON(strings.NewReader(`[{"a":1,"a":2}]`), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	approx(t, cell(t, table, 0, "a").Num, 2, "duplicate key")
}

func farmTable(t *testing.T) *Table {
	t.Helper()
	return mustParseCSV(t, "vereda;producto;kilos;precio;fecha\n"+
		"El Venado;café;10;1.000,5;02/01/2026\n"+
		"El Venado;plátano;20;500;03/01/2026\n"+
		"Palmichal;café;30;1.500,25;04/01/2026\n"+
		"Palmichal;café;;1.500,25;05/01/2026\n"+
		";café;5;100;06/01/2026\n")
}

func TestFilter(t *testing.T) {
	table := farmTable(t)
	// Numeric comparison with Colombian literal.
	out, err := table.Filter(Condition{Column: "precio", Op: OpGt, Value: "1.000"})
	if err != nil {
		t.Fatal(err)
	}
	if out.NumRows() != 3 {
		t.Errorf("precio>1000 rows = %d, want 3", out.NumRows())
	}
	// Accent-insensitive contains.
	out, err = table.Filter(Condition{Column: "producto", Op: OpContains, Value: "CAFE"})
	if err != nil || out.NumRows() != 4 {
		t.Errorf("contains cafe: rows=%d err=%v", out.NumRows(), err)
	}
	// Date comparison chronological, not lexical.
	out, err = table.Filter(Condition{Column: "fecha", Op: OpGe, Value: "04/01/2026"})
	if err != nil || out.NumRows() != 3 {
		t.Errorf("fecha>=04/01: rows=%d err=%v", out.NumRows(), err)
	}
	// Null semantics: != excludes nulls, es_nulo finds them.
	out, _ = table.Filter(Condition{Column: "kilos", Op: OpNe, Value: "10"})
	if out.NumRows() != 3 {
		t.Errorf("kilos!=10 rows=%d, want 3 (null excluded)", out.NumRows())
	}
	out, _ = table.Filter(Condition{Column: "kilos", Op: OpIsNull})
	if out.NumRows() != 1 {
		t.Errorf("kilos es_nulo rows=%d, want 1", out.NumRows())
	}
	// IN + OR.
	out, _ = table.Filter(Condition{Column: "vereda", Op: OpIn, Values: []string{"el venado", "PALMICHAL"}})
	if out.NumRows() != 4 {
		t.Errorf("in rows=%d, want 4", out.NumRows())
	}
	out, _ = table.FilterAny(
		Condition{Column: "kilos", Op: OpGt, Value: "25"},
		Condition{Column: "vereda", Op: OpEq, Value: "El Venado"})
	if out.NumRows() != 3 {
		t.Errorf("or rows=%d, want 3", out.NumRows())
	}
	if _, err := table.Filter(Condition{Column: "nope", Op: OpEq, Value: "x"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown column err = %v", err)
	}
	if _, err := table.Filter(Condition{Column: "kilos", Op: Op("~="), Value: "1"}); !errors.Is(err, ErrInvalid) {
		t.Errorf("bad op err = %v", err)
	}
	// Original untouched.
	if table.NumRows() != 5 {
		t.Error("filter mutated receiver")
	}
}

func TestGroupBy(t *testing.T) {
	table := farmTable(t)
	out, err := table.GroupBy([]string{"vereda"},
		AggSpec{Column: "kilos", Func: AggSum},
		AggSpec{Column: "precio", Func: AggMean, As: "precio_prom"},
		AggSpec{Func: AggCount},
		AggSpec{Column: "kilos", Func: AggCount, As: "kilos_datos"},
		AggSpec{Column: "precio", Func: AggMin},
		AggSpec{Column: "precio", Func: AggMax})
	if err != nil {
		t.Fatal(err)
	}
	if out.NumRows() != 3 {
		t.Fatalf("groups = %d, want 3 (incl. null vereda)", out.NumRows())
	}
	// Sorted by key, null last: El Venado, Palmichal, null.
	approx(t, cell(t, out, 0, "suma_kilos").Num, 30, "suma El Venado")
	approx(t, cell(t, out, 0, "precio_prom").Num, 750.25, "promedio El Venado")
	approx(t, cell(t, out, 1, "conteo").Num, 2, "conteo Palmichal")
	approx(t, cell(t, out, 1, "kilos_datos").Num, 1, "conteo no-nulos Palmichal")
	approx(t, cell(t, out, 1, "min_precio").Num, 1500.25, "min Palmichal")
	if !cell(t, out, 2, "vereda").IsNull() {
		t.Error("null group must sort last")
	}
	// Group with no numeric values: sum is null, not 0.
	empty := mustParseCSV(t, "g;v\na;\na;\nb;3\n")
	out, err = empty.GroupBy([]string{"g"}, AggSpec{Column: "v", Func: AggSum}, AggSpec{Column: "v", Func: AggMean})
	if err != nil {
		t.Fatal(err)
	}
	if !cell(t, out, 0, "suma_v").IsNull() || !cell(t, out, 0, "promedio_v").IsNull() {
		t.Errorf("empty group aggregates should be null: %+v", out.Rows[0])
	}
	if _, err := table.GroupBy(nil, AggSpec{Func: AggCount}); !errors.Is(err, ErrInvalid) {
		t.Errorf("no keys err = %v", err)
	}
	if _, err := table.GroupBy([]string{"vereda"}, AggSpec{Func: AggSum}); !errors.Is(err, ErrInvalid) {
		t.Errorf("sum without column err = %v", err)
	}
}

func TestPivot(t *testing.T) {
	table := farmTable(t)
	out, err := table.Pivot("vereda", "producto", "kilos", AggSum)
	if err != nil {
		t.Fatal(err)
	}
	// Columns: vereda, café, plátano (typed sort).
	if got := strings.Join(out.Headers(), ","); got != "vereda,café,plátano" {
		t.Fatalf("pivot headers = %q", got)
	}
	approx(t, cell(t, out, 0, "café").Num, 10, "El Venado café")
	approx(t, cell(t, out, 0, "plátano").Num, 20, "El Venado plátano")
	approx(t, cell(t, out, 1, "café").Num, 30, "Palmichal café (null kilos ignored)")
	if !cell(t, out, 1, "plátano").IsNull() {
		t.Error("missing combination must be null, not 0")
	}
}

func TestJoinOrphans(t *testing.T) {
	left := mustParseCSV(t, "codigo;nombre\n001;Ana\n002;Beto\n003;Cata\n;Sin código\n")
	right := mustParseCSV(t, "codigo;saldo\n002;1.500,5\n003;200\n004;999\n")
	// Note: 001 stays text on the left; right codes are text too.
	joined, report, err := left.Join(right, "codigo", "codigo", JoinFull)
	if err != nil {
		t.Fatal(err)
	}
	if report.LeftOrphanRows != 2 || report.RightOrphanRows != 1 {
		t.Errorf("orphans L=%d R=%d, want 2/1", report.LeftOrphanRows, report.RightOrphanRows)
	}
	if strings.Join(report.LeftOrphanKeys, ",") != ",001" {
		t.Errorf("left orphan keys = %q", report.LeftOrphanKeys)
	}
	if strings.Join(report.RightOrphanKeys, ",") != "004" {
		t.Errorf("right orphan keys = %q", report.RightOrphanKeys)
	}
	if joined.NumRows() != 5 { // 2 matched + 2 left orphans + 1 right orphan
		t.Errorf("full join rows = %d, want 5", joined.NumRows())
	}
	// Right orphan keeps its key identity in the shared column.
	found := false
	for i := range joined.Rows {
		if cell(t, joined, i, "codigo").Display() == "004" && cell(t, joined, i, "nombre").IsNull() {
			found = true
		}
	}
	if !found {
		t.Error("right orphan 004 lost its key")
	}
	inner, report, err := left.Join(right, "codigo", "codigo", JoinInner)
	if err != nil || inner.NumRows() != 2 || report.MatchedLeftRows != 2 {
		t.Errorf("inner: rows=%d report=%+v err=%v", inner.NumRows(), report, err)
	}
	leftJoin, _, err := left.Join(right, "codigo", "codigo", JoinLeft)
	if err != nil || leftJoin.NumRows() != 4 {
		t.Errorf("left join rows=%d err=%v", leftJoin.NumRows(), err)
	}
	// Typed key equality: 1 (number) matches "1,0" (number), and
	// accent variants match.
	a := mustParseCSV(t, "id;v\n1;x\nJosé;y\n")
	b := mustParseCSV(t, "id;w\n\"1,0\";p\njose;q\n")
	joined, report, err = a.Join(b, "id", "id", JoinInner)
	if err != nil || joined.NumRows() != 2 || report.LeftOrphanRows != 0 {
		t.Errorf("canonical join rows=%d orphans=%d err=%v", joined.NumRows(), report.LeftOrphanRows, err)
	}
	// Column collision gets _der.
	c := mustParseCSV(t, "id;v\n1;izq\n")
	d := mustParseCSV(t, "id;v\n1;der\n")
	joined, _, err = c.Join(d, "id", "id", JoinInner)
	if err != nil || strings.Join(joined.Headers(), ",") != "id,v,v_der" {
		t.Errorf("collision headers=%v err=%v", joined.Headers(), err)
	}
	if _, _, err := left.Join(right, "codigo", "codigo", JoinType("cross")); !errors.Is(err, ErrInvalid) {
		t.Errorf("bad join type err=%v", err)
	}
}

func TestDescribe(t *testing.T) {
	// Classic dataset: 2,4,4,4,5,5,7,9 (+ one null, one text).
	table := mustParseCSV(t, "v\n2\n4\n4\n4\n5\n5\n7\n9\nsin dato\ntexto\n")
	st, err := table.Describe("v")
	if err != nil {
		t.Fatal(err)
	}
	if st.Count != 8 || st.Nulls != 1 || st.NonNumeric != 1 {
		t.Errorf("counts: %+v", st)
	}
	approx(t, st.Mean, 5, "mean")
	approx(t, st.Median, 4.5, "median")
	approx(t, st.Q1, 4, "Q1")
	approx(t, st.Q3, 5.5, "Q3")
	approx(t, st.IQR, 1.5, "IQR")
	approx(t, st.PopulationStdDev, 2, "population stddev")
	approx(t, st.StdDev, math.Sqrt(32.0/7.0), "sample stddev")
	if st.Outliers != 1 { // 9 > 5.5+2.25
		t.Errorf("outliers = %d, want 1", st.Outliers)
	}
	if _, err := mustParseCSV(t, "v\na\nb\n").Describe("v"); !errors.Is(err, ErrNoData) {
		t.Errorf("describe text err = %v", err)
	}
}

func TestCorrelate(t *testing.T) {
	// y = 2x + 1 exactly.
	table := mustParseCSV(t, "x;y\n1;3\n2;5\n3;7\n4;9\n5;11\n")
	res, err := table.Correlate("x", "y")
	if err != nil {
		t.Fatal(err)
	}
	approx(t, res.Pearson, 1, "pearson")
	approx(t, res.Spearman, 1, "spearman")
	approx(t, res.Slope, 2, "slope")
	approx(t, res.Intercept, 1, "intercept")
	approx(t, res.RSquared, 1, "R2")
	// Warnings: small sample + causation, always.
	joined := strings.Join(res.Warnings, " | ")
	if !strings.Contains(joined, "muestra pequeña") || !strings.Contains(joined, "causalidad") {
		t.Errorf("warnings missing: %q", joined)
	}
	if y, warn := res.Predict(3); y != 7 || warn != "" {
		t.Errorf("predict inside range: %v %q", y, warn)
	}
	if _, warn := res.Predict(100); !strings.Contains(warn, "extrapolación") {
		t.Errorf("predict outside range should warn, got %q", warn)
	}
	// Constant variable and too few pairs are errors, not numbers.
	constant := mustParseCSV(t, "x;y\n1;3\n1;5\n1;7\n")
	if _, err := constant.Correlate("x", "y"); !errors.Is(err, ErrNoVariance) {
		t.Errorf("constant err = %v", err)
	}
	tiny := mustParseCSV(t, "x;y\n1;3\n2;5\n")
	if _, err := tiny.Correlate("x", "y"); !errors.Is(err, ErrNoData) {
		t.Errorf("tiny err = %v", err)
	}
	// Skipped pairs are reported.
	holey := mustParseCSV(t, "x;y\n1;3\n2;\n3;7\n4;9\n5;11\n")
	res, err = holey.Correlate("x", "y")
	if err != nil || res.N != 4 || res.Skipped != 1 {
		t.Errorf("holey: %+v err=%v", res, err)
	}
}

func TestCleanAndDedupe(t *testing.T) {
	table, err := NewTableValues(
		[]string{"nombre", "precio", "vacia"},
		[][]Value{
			{TextValue("  Ana "), TextValue(" 1.234,5 "), Null()},
			{TextValue("Ana"), Number(1234.5), Null()},
			{Null(), Null(), Null()},
			{TextValue("Beto"), TextValue("sin dato"), Null()},
		}, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	cleaned, report, err := table.Clean(CleanOptions{DropEmptyColumns: true})
	if err != nil {
		t.Fatal(err)
	}
	if report.EmptyRowsDropped != 1 || len(report.EmptyColumnsDropped) != 1 {
		t.Errorf("clean report: %+v", report)
	}
	if cleaned.NumCols() != 2 || cleaned.NumRows() != 3 {
		t.Fatalf("cleaned shape %dx%d", cleaned.NumRows(), cleaned.NumCols())
	}
	approx(t, cell(t, cleaned, 0, "precio").Num, 1234.5, "retyped precio")
	// After cleaning, the two Ana rows are canonical duplicates.
	deduped, removed, err := cleaned.Dedupe()
	if err != nil || removed != 1 || deduped.NumRows() != 2 {
		t.Errorf("dedupe removed=%d rows=%d err=%v", removed, deduped.NumRows(), err)
	}
	// Dedupe by key keeps first.
	byKey, removed, err := cleaned.Dedupe("nombre")
	if err != nil || removed != 1 || byKey.NumRows() != 2 {
		t.Errorf("dedupe by key removed=%d err=%v", removed, err)
	}
}

func TestSortSelectLimitValueCounts(t *testing.T) {
	table := farmTable(t)
	sorted, err := table.SortBy("kilos", true)
	if err != nil {
		t.Fatal(err)
	}
	if cell(t, sorted, 0, "kilos").Num != 30 {
		t.Errorf("desc first = %v", cell(t, sorted, 0, "kilos"))
	}
	if !cell(t, sorted, sorted.NumRows()-1, "kilos").IsNull() {
		t.Error("null must sort last even descending")
	}
	sel, err := table.Select("precio", "vereda")
	if err != nil || strings.Join(sel.Headers(), ",") != "precio,vereda" {
		t.Errorf("select: %v %v", sel.Headers(), err)
	}
	lim, _ := table.Limit(2)
	if lim.NumRows() != 2 {
		t.Errorf("limit rows = %d", lim.NumRows())
	}
	counts, err := table.ValueCounts("producto", 0)
	if err != nil || len(counts) != 2 || counts[0].Count != 4 {
		t.Errorf("value counts: %+v err=%v", counts, err)
	}
}

func TestExportRoundTrip(t *testing.T) {
	table := farmTable(t)
	csvBytes, err := table.CSV(ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	back, err := ParseCSV(strings.NewReader(string(csvBytes)), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if back.NumRows() != table.NumRows() {
		t.Fatalf("round trip rows %d != %d", back.NumRows(), table.NumRows())
	}
	approx(t, cell(t, back, 0, "precio").Num, 1000.5, "round trip precio")
	if got := cell(t, back, 0, "fecha").Display(); got != "2026-01-02" {
		t.Errorf("round trip fecha = %q", got)
	}
	// Colombian Excel export: ';' + decimal comma + thousands dot.
	coBytes, err := table.CSV(ExportOptions{DecimalComma: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(coBytes), "1.000,5") || !strings.Contains(string(coBytes), "vereda;producto") {
		t.Errorf("colombian csv:\n%s", coBytes)
	}
	back, err = ParseCSV(strings.NewReader(string(coBytes)), ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	approx(t, cell(t, back, 2, "precio").Num, 1500.25, "colombian round trip")
	// JSON: types preserved, keys in order.
	jsonBytes, err := table.JSON(ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(jsonBytes), `"kilos": 10`) ||
		!strings.Contains(string(jsonBytes), `"kilos": null`) ||
		!strings.Contains(string(jsonBytes), `"fecha": "2026-01-02"`) {
		t.Errorf("json export:\n%s", jsonBytes)
	}
	back, err = ParseJSON(strings.NewReader(string(jsonBytes)), ParseOptions{})
	if err != nil || back.NumRows() != 5 {
		t.Errorf("json round trip rows=%d err=%v", back.NumRows(), err)
	}
	// Markdown shape + numeric alignment.
	md, err := table.Markdown(ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(md), "| vereda | producto | kilos |") ||
		!strings.Contains(string(md), "---:") {
		t.Errorf("markdown:\n%s", md)
	}
}
