package localtools

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// All fixtures in this file are synthetic.

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadTableCSVTSVJSON(t *testing.T) {
	dir := t.TempDir()

	csvPath := filepath.Join(dir, "a.csv")
	writeFile(t, csvPath, "id,nombre\n1,alpha\n2,\"beta, con coma\"\n")
	rows, err := ReadTable(csvPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[2][1] != "beta, con coma" {
		t.Fatalf("csv rows = %v", rows)
	}

	tsvPath := filepath.Join(dir, "a.tsv")
	writeFile(t, tsvPath, "id\tnombre\n1\talpha\n")
	rows, err = ReadTable(tsvPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[1][1] != "alpha" {
		t.Fatalf("tsv rows = %v", rows)
	}

	// JSON array of objects: header in first-seen key order.
	jsonPath := filepath.Join(dir, "a.json")
	writeFile(t, jsonPath, `[{"id":1,"nombre":"alpha"},{"nombre":"beta","extra":true,"id":2}]`)
	rows, err = ReadTable(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"id", "nombre", "extra"},
		{"1", "alpha", ""},
		{"2", "beta", "true"},
	}
	if len(rows) != len(want) {
		t.Fatalf("json rows = %v", rows)
	}
	for i := range want {
		for j := range want[i] {
			if rows[i][j] != want[i][j] {
				t.Fatalf("json rows = %v, want %v", rows, want)
			}
		}
	}

	// JSON array of arrays with null.
	arrPath := filepath.Join(dir, "b.json")
	writeFile(t, arrPath, `[["id","v"],["1",null]]`)
	rows, err = ReadTable(arrPath)
	if err != nil {
		t.Fatal(err)
	}
	if rows[1][1] != "" {
		t.Fatalf("null cell = %q, want empty", rows[1][1])
	}

	if _, err := ReadTable(filepath.Join(dir, "missing.csv")); err == nil {
		t.Fatal("missing file must error")
	}
	badPath := filepath.Join(dir, "bad.json")
	writeFile(t, badPath, `{"not":"an array"}`)
	if _, err := ReadTable(badPath); err == nil {
		t.Fatal("non-array JSON must error")
	}
}

func TestSheetDiff(t *testing.T) {
	oldRows := [][]string{
		{"id", "valor"},
		{"1", "a"},
		{"2", "b"},
		{"3", "c"},
	}
	newRows := [][]string{
		{"id", "valor"},
		{"2", "b"},
		{"3", "cambiado"},
		{"4", "d"},
	}
	diff, err := SheetDiff(oldRows, newRows, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(diff.Added) != 1 || diff.Added[0].Key != "4" {
		t.Fatalf("added = %+v", diff.Added)
	}
	if len(diff.Removed) != 1 || diff.Removed[0].Key != "1" {
		t.Fatalf("removed = %+v", diff.Removed)
	}
	if len(diff.Changed) != 1 || diff.Changed[0].Key != "3" ||
		diff.Changed[0].Old[1] != "c" || diff.Changed[0].New[1] != "cambiado" {
		t.Fatalf("changed = %+v", diff.Changed)
	}

	dup := [][]string{{"id"}, {"1"}, {"1"}}
	if _, err := SheetDiff(dup, newRows, 0); err == nil {
		t.Fatal("duplicated key must error")
	}
	if _, err := SheetDiff(oldRows, newRows, -1); err == nil {
		t.Fatal("negative keyCol must error")
	}
}

func TestDataLint(t *testing.T) {
	rows := [][]string{
		{"id", "fecha", "monto"},
		{"1", "25/03/2026", "12,5"},  // proves dd/mm + decimal comma
		{"2", "03/25/2026", "12.5"},  // proves mm/dd + decimal point
		{"1", "02/03/2026", "1.234"}, // duplicate key; ambiguous values
	}
	issues := DataLint(rows)
	kinds := map[string]bool{}
	for _, issue := range issues {
		kinds[issue.Kind] = true
	}
	for _, want := range []string{"duplicate_key", "mixed_date_format", "mixed_decimal"} {
		if !kinds[want] {
			t.Fatalf("missing %s in %+v", want, issues)
		}
	}

	clean := [][]string{
		{"id", "fecha", "monto"},
		{"1", "25/03/2026", "12,5"},
		{"2", "02/03/2026", "1.234,56"},
	}
	if issues := DataLint(clean); len(issues) != 0 {
		t.Fatalf("clean table flagged: %+v", issues)
	}
}

func TestFileDedupSkipsSymlinks(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.txt"), "mismo contenido sintético")
	writeFile(t, filepath.Join(dir, "sub", "b.txt"), "mismo contenido sintético")
	writeFile(t, filepath.Join(dir, "c.txt"), "otro contenido")
	writeFile(t, filepath.Join(outside, "fuera.txt"), "mismo contenido sintético")
	// Symlink to a duplicate outside root must never be followed.
	if err := os.Symlink(filepath.Join(outside, "fuera.txt"), filepath.Join(dir, "link.txt")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "linkdir")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	groups, err := FileDedup(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 {
		t.Fatalf("groups = %+v", groups)
	}
	if len(groups[0].Paths) != 2 || groups[0].Paths[0] != "a.txt" || groups[0].Paths[1] != "sub/b.txt" {
		t.Fatalf("paths = %v", groups[0].Paths)
	}
	if len(groups[0].Hash) != 64 {
		t.Fatalf("hash = %q", groups[0].Hash)
	}
}

func TestConvertTable(t *testing.T) {
	rows := [][]string{{"id", "nota"}, {"1", "a|b"}, {"2", "línea1\nlínea2"}}

	csvOut, err := ConvertTable(rows, "csv")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(csvOut), "id,nota") {
		t.Fatalf("csv = %q", csvOut)
	}
	tsvOut, err := ConvertTable(rows, "tsv")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(tsvOut), "id\tnota") {
		t.Fatalf("tsv = %q", tsvOut)
	}
	mdOut, err := ConvertTable(rows, "md")
	if err != nil {
		t.Fatal(err)
	}
	md := string(mdOut)
	if !strings.Contains(md, "| id | nota |") || !strings.Contains(md, `a\|b`) ||
		!strings.Contains(md, "línea1<br>línea2") {
		t.Fatalf("md =\n%s", md)
	}
	jsonOut, err := ConvertTable(rows, "json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(jsonOut), `["id","nota"]`) {
		t.Fatalf("json = %q", jsonOut)
	}
	if _, err := ConvertTable(rows, "xml"); err == nil {
		t.Fatal("unknown format must error")
	}
}

func TestSchemaDrift(t *testing.T) {
	drift := SchemaDrift(
		[]string{"id", "nombre", "valor", "vieja"},
		[]string{"nombre", "id", "nueva", "valor"},
	)
	if len(drift.Added) != 1 || drift.Added[0] != "nueva" {
		t.Fatalf("added = %v", drift.Added)
	}
	if len(drift.Removed) != 1 || drift.Removed[0] != "vieja" {
		t.Fatalf("removed = %v", drift.Removed)
	}
	// id and nombre swapped relative order; valor only shifted by
	// the insertion and must not be reported as moved.
	moved := map[string]bool{}
	for _, m := range drift.Moved {
		moved[m.Name] = true
	}
	if !moved["id"] || !moved["nombre"] || moved["valor"] {
		t.Fatalf("moved = %+v", drift.Moved)
	}

	none := SchemaDrift([]string{"ID", " valor "}, []string{"id", "valor"})
	if len(none.Added)+len(none.Removed)+len(none.Moved) != 0 {
		t.Fatalf("case/space-only drift = %+v", none)
	}
}

func TestLedgerSummary(t *testing.T) {
	rows := [][]string{
		{"fecha", "concepto", "monto"},
		{"2026-01-05", "venta sintética", "1.000,50"},
		{"15/01/2026", "gasto sintético", "-250,25"},
		{"2026-02-01", "venta sintética", "$ 500.000"},
		{"2026-02-02", "gasto sintético", "(100.000)"},
	}
	summary, err := LedgerSummary(rows)
	if err != nil {
		t.Fatal(err)
	}
	if len(summary) != 2 {
		t.Fatalf("summary = %+v", summary)
	}
	jan, feb := summary[0], summary[1]
	if jan.Month != "2026-01" || math.Abs(jan.Income-1000.50) > 0.001 ||
		math.Abs(jan.Expenses-250.25) > 0.001 || math.Abs(jan.Balance-750.25) > 0.001 || jan.Count != 2 {
		t.Fatalf("jan = %+v", jan)
	}
	if feb.Month != "2026-02" || feb.Income != 500000 || feb.Expenses != 100000 || feb.Balance != 400000 {
		t.Fatalf("feb = %+v", feb)
	}

	english := [][]string{
		{"date", "description", "amount"},
		{"2026-03-01", "synthetic sale", "1,234.56"},
	}
	summary, err = LedgerSummary(english)
	if err != nil {
		t.Fatal(err)
	}
	if len(summary) != 1 || math.Abs(summary[0].Income-1234.56) > 0.001 {
		t.Fatalf("english summary = %+v", summary)
	}

	bad := [][]string{{"fecha", "monto"}, {"no-es-fecha", "10"}}
	if _, err := LedgerSummary(bad); err == nil {
		t.Fatal("bad date must error, not be skipped")
	}
	noHeader := [][]string{{"x", "y"}, {"2026-01-01", "10"}}
	if _, err := LedgerSummary(noHeader); err == nil {
		t.Fatal("missing fecha/monto columns must error")
	}
}

func TestDocAudit(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "existe.md"), "# existe\n")
	writeFile(t, filepath.Join(dir, "index.md"), strings.Join([]string{
		"# índice sintético",
		"[ok](existe.md) [ok ancla](existe.md#seccion) [externo](https://example.org/x.md)",
		"[roto](no-existe.md)",
		"DOI válido: doi:10.5281/zenodo.1234567",
		"DOI roto: doi:10.123/abc",
		"Otro roto: https://doi.org/no-es-un-doi",
	}, "\n")+"\n")

	issues, err := DocAudit(dir)
	if err != nil {
		t.Fatal(err)
	}
	var broken, dois int
	for _, issue := range issues {
		switch issue.Kind {
		case "broken_link":
			broken++
			if issue.Target != "no-existe.md" || issue.Line != 3 {
				t.Fatalf("broken issue = %+v", issue)
			}
		case "malformed_doi":
			dois++
		default:
			t.Fatalf("unexpected issue %+v", issue)
		}
	}
	if broken != 1 || dois != 2 {
		t.Fatalf("issues = %+v", issues)
	}
}

func TestPrivacyScanTextRedacts(t *testing.T) {
	secret := "sk-sintetico1234567890abcdef"
	token := "tok3nSintetico0123456789abcdefXYZ"
	text := strings.Join([]string{
		"clave: " + secret,
		"token suelto " + token,
		"ruta /home/usuario_sintetico/proyecto/notas.md y correo persona@ejemplo.invalid",
		"esto menciona TerminoProhibidoSintetico en el texto",
		"línea limpia con una palabramuylargaquenodebeseruntoken",
	}, "\n")
	findings := PrivacyScanText(text, []string{"terminoprohibidosintetico"})
	kinds := map[string]int{}
	for _, f := range findings {
		kinds[f.Kind]++
		for _, leaked := range []string{secret, token, "usuario_sintetico", "persona@ejemplo", "TerminoProhibidoSintetico"} {
			if strings.Contains(f.Redacted, leaked) {
				t.Fatalf("finding %+v leaks %q", f, leaked)
			}
		}
	}
	for _, want := range []string{"api_key", "long_token", "home_path", "email", "forbidden_term"} {
		if kinds[want] != 1 {
			t.Fatalf("kind %s count = %d, findings = %+v", want, kinds[want], findings)
		}
	}
	if clean := PrivacyScanText("texto limpio sin secretos", nil); len(clean) != 0 {
		t.Fatalf("clean text flagged: %+v", clean)
	}
}

func TestQuickCapture(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "inbox")
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	path, err := QuickCapture(dir, "Idea Café!! ../etc", "nota sintética\x00 con control", now)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(path) != dir {
		t.Fatalf("capture escaped inbox: %s", path)
	}
	base := filepath.Base(path)
	if !strings.HasPrefix(base, "20260102-030405-idea-caf") || strings.Contains(base, "..") {
		t.Fatalf("capture name = %s", base)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "\x00") || !strings.Contains(string(data), "nota sintética") {
		t.Fatalf("capture body = %q", data)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("capture mode = %o, want 600", info.Mode().Perm())
	}
	// Same second, same tag: never overwrites.
	path2, err := QuickCapture(dir, "Idea Café!! ../etc", "otra nota", now)
	if err != nil {
		t.Fatal(err)
	}
	if path2 == path {
		t.Fatal("second capture overwrote the first")
	}
	if _, err := QuickCapture(dir, "x", strings.Repeat("a", MaxCaptureBytes+1), now); err == nil {
		t.Fatal("oversized capture must error")
	}
}

func TestSnapshotChangedSince(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.txt"), "uno")
	writeFile(t, filepath.Join(dir, "b.txt"), "dos")
	before, err := TakeSnapshot(dir)
	if err != nil {
		t.Fatal(err)
	}

	writeFile(t, filepath.Join(dir, "a.txt"), "uno modificado")
	writeFile(t, filepath.Join(dir, "c.txt"), "tres")
	if err := os.Remove(filepath.Join(dir, "b.txt")); err != nil {
		t.Fatal(err)
	}
	after, err := TakeSnapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	changes := ChangedSince(before, after)
	want := []FileChange{
		{Path: "a.txt", Kind: "modified"},
		{Path: "b.txt", Kind: "removed"},
		{Path: "c.txt", Kind: "added"},
	}
	if len(changes) != len(want) {
		t.Fatalf("changes = %+v", changes)
	}
	for i := range want {
		if changes[i] != want[i] {
			t.Fatalf("changes = %+v, want %+v", changes, want)
		}
	}
	if same := ChangedSince(after, after); len(same) != 0 {
		t.Fatalf("identical snapshots flagged: %+v", same)
	}
}

func TestAuditLogAndDryRunPlan(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit", "log.jsonl")
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := AppendAuditLog(path, AuditEntry{Time: when, Action: "capture", Detail: "sintético"}); err != nil {
		t.Fatal(err)
	}
	if err := AppendAuditLog(path, AuditEntry{Action: "dedup"}); err != nil {
		t.Fatal(err)
	}
	if err := AppendAuditLog(path, AuditEntry{Detail: "sin acción"}); err == nil {
		t.Fatal("entry without action must error")
	}
	entries, err := ReadAuditLog(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Action != "capture" || !entries[0].Time.Equal(when) ||
		entries[1].Action != "dedup" || entries[1].Time.IsZero() {
		t.Fatalf("entries = %+v", entries)
	}
	missing, err := ReadAuditLog(filepath.Join(t.TempDir(), "no.jsonl"))
	if err != nil || len(missing) != 0 {
		t.Fatalf("missing log = %v, %v", missing, err)
	}

	plan := DryRunPlan([]string{" mover a.txt ", "", "borrar duplicado b.txt"})
	if len(plan) != 2 ||
		plan[0] != "1. [dry-run] would: mover a.txt" ||
		plan[1] != "2. [dry-run] would: borrar duplicado b.txt" {
		t.Fatalf("plan = %v", plan)
	}
}
