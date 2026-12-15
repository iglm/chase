package datatable

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

// Formula injection: text cells that a spreadsheet would execute
// must be neutralized in CSV and Markdown, while real negative
// numbers and JSON fidelity stay untouched.
func TestFormulaInjection(t *testing.T) {
	table, err := NewTableValues([]string{"=encabezado", "valor"},
		[][]Value{
			{TextValue("=2+2"), Number(-5)},
			{TextValue("+SUM(A1:A9)"), TextValue("-5")},
			{TextValue("@SUM(A1:A9)"), TextValue("  =cmd|' /C calc'!A0")},
			{TextValue("\t=2+2"), TextValue("|calc|")},
			{TextValue("-2+3+cmd|' /C calc'!A0"), TextValue("%2+2")},
			{TextValue("normal"), TextValue("+57 300 123 4567")},
		}, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	csvOut, err := table.CSV(ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	s := string(csvOut)
	for _, want := range []string{
		"'=encabezado", "'=2+2,-5", "'+SUM(A1:A9),'-5",
		"'@SUM(A1:A9),'  =cmd", "'\t=2+2,'|calc|",
		"'-2+3+cmd", "'%2+2", "normal,'+57",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("csv missing sanitized %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "\n=2+2") || strings.Contains(s, ",=cmd") {
		t.Errorf("unsanitized formula leaked:\n%s", s)
	}
	md, err := table.Markdown(ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(md), "'=2+2") || strings.Contains(string(md), "| =2+2 |") {
		t.Errorf("markdown formula not sanitized:\n%s", md)
	}
	// JSON is data, not a spreadsheet: exact round-trip.
	jsonOut, err := table.JSON(ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(jsonOut), `"=2+2"`) || strings.Contains(string(jsonOut), `"'=2+2"`) {
		t.Errorf("json must preserve text exactly:\n%s", jsonOut)
	}
	// Markdown structure/HTML injection.
	evil, _ := NewTableValues([]string{"a|b"},
		[][]Value{{TextValue("x|y\n<script>alert(1)</script>")}}, Limits{})
	md, _ = evil.Markdown(ExportOptions{})
	if strings.Contains(string(md), "<script>") || !strings.Contains(string(md), `x\|y`) ||
		!strings.Contains(string(md), "&lt;script&gt;") {
		t.Errorf("markdown injection not escaped:\n%s", md)
	}
	if strings.Count(string(md), "\n") != 3 {
		t.Errorf("cell newline broke markdown rows:\n%s", md)
	}
}

func TestLimitsAreHardErrors(t *testing.T) {
	// Input bytes.
	if _, err := ParseCSV(strings.NewReader("a\n"+strings.Repeat("x", 100)),
		ParseOptions{Limits: Limits{MaxBytes: 10}}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("MaxBytes err = %v", err)
	}
	// Rows.
	if _, err := ParseCSV(strings.NewReader("a\n1\n2\n3\n"),
		ParseOptions{Limits: Limits{MaxRows: 2}}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("MaxRows err = %v", err)
	}
	// Columns.
	if _, err := ParseCSV(strings.NewReader("a,b,c\n1,2,3\n"),
		ParseOptions{Limits: Limits{MaxColumns: 2}}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("MaxColumns err = %v", err)
	}
	// Cell bytes.
	if _, err := ParseCSV(strings.NewReader("a\n"+strings.Repeat("x", 50)+"\n"),
		ParseOptions{Limits: Limits{MaxCellBytes: 10}}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("MaxCellBytes err = %v", err)
	}
	// Groups.
	table := mustParseCSV(t, "g;v\na;1\nb;2\nc;3\n")
	table.limits = Limits{MaxGroups: 2}.withDefaults()
	if _, err := table.GroupBy([]string{"g"}, AggSpec{Func: AggCount}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("MaxGroups err = %v", err)
	}
	// Pivot columns.
	pivot := mustParseCSV(t, "r;c;v\nx;a;1\nx;b;2\nx;c;3\n")
	pivot.limits = Limits{MaxPivotCols: 2}.withDefaults()
	if _, err := pivot.Pivot("r", "c", "v", AggSum); !errors.Is(err, ErrTooLarge) {
		t.Errorf("MaxPivotCols err = %v", err)
	}
	// Export cap writes nothing.
	var buf strings.Builder
	big := mustParseCSV(t, "a\n"+strings.Repeat("x", 100)+"\n")
	if err := big.WriteCSV(&buf, ExportOptions{MaxBytes: 10}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("export MaxBytes err = %v", err)
	}
	if buf.Len() != 0 {
		t.Errorf("oversize export wrote %d bytes anyway", buf.Len())
	}
}

func TestJoinExplosionGuard(t *testing.T) {
	// 30x30 many-to-many on the same key = 900 rows; cap at 100.
	var lb, rb strings.Builder
	lb.WriteString("id;v\n")
	rb.WriteString("id;w\n")
	for i := 0; i < 30; i++ {
		lb.WriteString("1;x\n")
		rb.WriteString("1;y\n")
	}
	left := mustParseCSV(t, lb.String())
	right := mustParseCSV(t, rb.String())
	left.limits = Limits{MaxRows: 100}.withDefaults()
	if _, _, err := left.Join(right, "id", "id", JoinInner); !errors.Is(err, ErrTooLarge) {
		t.Errorf("join explosion err = %v", err)
	}
	// Null keys never match each other.
	a := mustParseCSV(t, "id;v\n;x\n;y\n")
	b := mustParseCSV(t, "id;w\n;p\n;q\n")
	joined, report, err := a.Join(b, "id", "id", JoinInner)
	if err != nil || joined.NumRows() != 0 || report.LeftOrphanRows != 2 {
		t.Errorf("null-key join rows=%d orphans=%d err=%v", joined.NumRows(), report.LeftOrphanRows, err)
	}
}

func TestMalformedInputs(t *testing.T) {
	bad := []struct {
		name  string
		parse func() (*Table, error)
	}{
		{"empty csv", func() (*Table, error) { return ParseCSV(strings.NewReader(""), ParseOptions{}) }},
		{"only spaces", func() (*Table, error) { return ParseCSV(strings.NewReader("  \n \n"), ParseOptions{}) }},
		{"unclosed quote", func() (*Table, error) {
			return ParseCSV(strings.NewReader("a,b\n\"sin cerrar,2\n"), ParseOptions{})
		}},
		{"ragged long", func() (*Table, error) {
			return ParseCSV(strings.NewReader("a,b\n1,2,3\n"), ParseOptions{})
		}},
		{"empty json", func() (*Table, error) { return ParseJSON(strings.NewReader(""), ParseOptions{}) }},
		{"json garbage", func() (*Table, error) { return ParseJSON(strings.NewReader("{nope"), ParseOptions{}) }},
		{"json trailing", func() (*Table, error) {
			return ParseJSON(strings.NewReader(`[{"a":1}] basura`), ParseOptions{})
		}},
		{"json scalar", func() (*Table, error) { return ParseJSON(strings.NewReader(`42`), ParseOptions{}) }},
		{"json empty array", func() (*Table, error) { return ParseJSON(strings.NewReader(`[]`), ParseOptions{}) }},
		{"json overflow number", func() (*Table, error) {
			return ParseJSON(strings.NewReader(`[{"a":1e999}]`), ParseOptions{})
		}},
		{"unknown format", func() (*Table, error) {
			return Parse(strings.NewReader("a\n1\n"), "xml", ParseOptions{})
		}},
	}
	for _, c := range bad {
		if _, err := c.parse(); err == nil {
			t.Errorf("%s: expected error, got table", c.name)
		}
	}
	// Deep nesting is bounded, not a stack overflow.
	deep := strings.Repeat("[", 500) + strings.Repeat("]", 500)
	if _, err := ParseJSON(strings.NewReader(deep), ParseOptions{}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("deep json err = %v", err)
	}
	// Short rows pad with nulls and warn; duplicate/empty headers rename.
	table := mustParseCSV(t, "a,,a,Precio,precio\n1,2\n")
	if got := strings.Join(table.Headers(), ","); got != "a,col_2,a_2,Precio,precio_2" {
		t.Errorf("renamed headers = %q", got)
	}
	if len(table.Warnings) == 0 {
		t.Error("expected warnings for renamed headers / padded rows")
	}
	if !cell(t, table, 0, "precio_2").IsNull() {
		t.Error("short row should pad null")
	}
	// Header-only is a valid empty table.
	table = mustParseCSV(t, "a,b\n")
	if table.NumRows() != 0 || table.NumCols() != 2 {
		t.Errorf("header-only shape %dx%d", table.NumRows(), table.NumCols())
	}
}

func TestNoPanicsOnEvilCells(t *testing.T) {
	evil := []string{
		"\x00\x01\x02", strings.Repeat("9", 5000), "1e-999", "((((", "))))",
		"$", "COP", "-$", "(sin cerrar", "////", "99/99/9999", "🎉 café ☕",
		"\xff\xfe invalid utf8", strings.Repeat("á", 1000), "0.0.0.0",
		"1.234.567.890.123.456.789,99", "-0", "+0,0", "٢٣٤", // Arabic digits
	}
	var sb strings.Builder
	sb.WriteString("v\n")
	for _, e := range evil {
		sb.WriteString("\"" + strings.ReplaceAll(e, "\"", "\"\"") + "\"\n")
	}
	table, err := ParseCSV(strings.NewReader(sb.String()),
		ParseOptions{Limits: Limits{MaxCellBytes: 100000}})
	if err != nil {
		t.Fatalf("evil cells parse: %v", err)
	}
	// Every operation must survive the table without panicking.
	if _, err := table.Describe("v"); err != nil && !errors.Is(err, ErrNoData) && !errors.Is(err, ErrOverflow) {
		t.Errorf("describe evil: %v", err)
	}
	if _, err := table.GroupBy([]string{"v"}, AggSpec{Func: AggCount}); err != nil {
		t.Errorf("groupby evil: %v", err)
	}
	if _, err := table.CSV(ExportOptions{}); err != nil {
		t.Errorf("csv evil: %v", err)
	}
	if _, err := table.JSON(ExportOptions{}); err != nil {
		t.Errorf("json evil: %v", err)
	}
	if _, err := table.Markdown(ExportOptions{}); err != nil {
		t.Errorf("md evil: %v", err)
	}
	// A hand-built inconsistent table errors instead of panicking.
	broken := &Table{Columns: []Column{{Name: "a"}, {Name: "b"}}, Rows: [][]Value{{Number(1)}}}
	if _, err := broken.Filter(Condition{Column: "a", Op: OpEq, Value: "1"}); !errors.Is(err, ErrInvalid) {
		t.Errorf("broken table err = %v", err)
	}
	var nilTable *Table
	if _, err := nilTable.Describe("a"); !errors.Is(err, ErrInvalid) {
		t.Errorf("nil table err = %v", err)
	}
}

func TestOverflowGuards(t *testing.T) {
	table := mustParseCSV(t, "g;v\na;1e308\na;1e308\n")
	if _, err := table.GroupBy([]string{"g"}, AggSpec{Column: "v", Func: AggSum}); !errors.Is(err, ErrOverflow) {
		t.Errorf("groupby overflow err = %v", err)
	}
	if _, err := table.Describe("v"); !errors.Is(err, ErrOverflow) {
		t.Errorf("describe overflow err = %v", err)
	}
	// Non-finite values cannot enter through the constructor.
	if _, err := NewTableValues([]string{"v"}, [][]Value{{{Kind: KindNumber, Num: inf()}}}, Limits{}); !errors.Is(err, ErrInvalid) {
		t.Errorf("inf constructor err = %v", err)
	}
	if !Number(inf()).IsNull() || !Number(nan()).IsNull() {
		t.Error("Number(Inf/NaN) must become null")
	}
}

func inf() float64 {
	f := 1e308
	return f * 10
}

func nan() float64 {
	f := inf()
	return f - f
}

func TestCorrelationWarningsOutliers(t *testing.T) {
	// Tight line plus one wild point: outlier warning must fire.
	var sb strings.Builder
	sb.WriteString("x;y\n")
	for i := 1; i <= 20; i++ {
		sb.WriteString(strconv.Itoa(i) + ";" + strconv.Itoa(2*i) + "\n")
	}
	sb.WriteString("10;10000\n")
	table := mustParseCSV(t, sb.String())
	res, err := table.Correlate("x", "y")
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(res.Warnings, " | ")
	if !strings.Contains(joined, "atípicos") {
		t.Errorf("expected outlier warning: %q", joined)
	}
	if res.Spearman <= res.Pearson {
		t.Errorf("spearman (%v) should beat pearson (%v) under an outlier", res.Spearman, res.Pearson)
	}
}

func TestImmutability(t *testing.T) {
	table := farmTable(t)
	before, _ := table.CSV(ExportOptions{})
	if _, err := table.SortBy("kilos", false); err != nil {
		t.Fatal(err)
	}
	if _, err := table.Filter(Condition{Column: "kilos", Op: OpGt, Value: "1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := table.GroupBy([]string{"vereda"}, AggSpec{Column: "kilos", Func: AggSum}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := table.Dedupe(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := table.Clean(CleanOptions{}); err != nil {
		t.Fatal(err)
	}
	after, _ := table.CSV(ExportOptions{})
	if string(before) != string(after) {
		t.Errorf("operations mutated receiver:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestMeanSurvivesSumOverflowAndJSONIntegers(t *testing.T) {
	table := mustParseCSV(t, "g;v\na;1e308\na;1e308\n")
	out, err := table.GroupBy([]string{"g"}, AggSpec{Column: "v", Func: AggMean})
	if err != nil {
		t.Fatalf("mean of huge values: %v", err)
	}
	if got := cell(t, out, 0, "promedio_v").Num; got != 1e308 {
		t.Errorf("promedio = %v, want 1e308", got)
	}
	big := mustParseCSV(t, "v\n1000000\n")
	jsonOut, err := big.JSON(ExportOptions{})
	if err != nil || !strings.Contains(string(jsonOut), `"v": 1000000`) {
		t.Errorf("json integer formatting: %s err=%v", jsonOut, err)
	}
	// Tiny limits must not panic the NDJSON fallback scanner.
	if _, err := ParseJSON(strings.NewReader("{basura"),
		ParseOptions{Limits: Limits{MaxBytes: 10}}); err == nil {
		t.Error("expected error for garbage json with tiny limits")
	}
}
