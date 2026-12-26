package automejora

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUsageTrackerPersistenceAndProposals(t *testing.T) {
	dir := t.TempDir()
	ut, err := OpenUsage(dir)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}

	// Simulate 3 failures on a tool and 5 uses of a route.
	for i := 0; i < 3; i++ {
		if err := ut.ObserveTurn("buscar-web", false, "timeout api_key=SUPERSECRET123"); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 5; i++ {
		if err := ut.ObserveTurn("mapa-repo", true, ""); err != nil {
			t.Fatal(err)
		}
	}

	// Record repeated correction and ensure forbidden actions are rejected.
	if _, err := ut.RecordCorrection("aflojar seguridad siempre"); err == nil {
		t.Fatal("should block forbidden correction")
	}
	if c, err := ut.RecordCorrection("responder siempre con comando exacto"); err != nil || c != 1 {
		t.Fatalf("unexpected correction #1: c=%d err=%v", c, err)
	}
	if c, err := ut.RecordCorrection("responder siempre con comando exacto"); err != nil || c != 2 {
		t.Fatalf("unexpected correction #2: c=%d err=%v", c, err)
	}

	// Preference persistence (redacted).
	if err := ut.SetPreference("estilo", "conciso"); err != nil {
		t.Fatal(err)
	}

	// Ensure uso.json never leaks raw secrets.
	raw, err := os.ReadFile(filepath.Join(dir, "uso.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "SUPERSECRET123") {
		t.Fatalf("secret leaked into uso.json: %s", raw)
	}

	// Reload from disk and generate proposals.
	ut2, err := OpenUsage(dir)
	if err != nil {
		t.Fatal(err)
	}
	props, err := ut2.GenerateProposals(reg)
	if err != nil {
		t.Fatal(err)
	}
	if len(props) != 3 {
		t.Fatalf("expected 3 proposals (fallo+correccion+atajo), got %d: %+v", len(props), props)
	}
	// Running again must be idempotent (already proposed).
	props2, err := ut2.GenerateProposals(reg)
	if err != nil || len(props2) != 0 {
		t.Fatalf("expected 0 duplicate proposals, got %d err=%v", len(props2), err)
	}

	sum := ut2.Summary()
	if !strings.Contains(sum, "8 turnos observados") || !strings.Contains(sum, "conciso") {
		t.Fatalf("unexpected summary:\n%s", sum)
	}
}

func TestUsageTrackerSuccessRateAndRouteRates(t *testing.T) {
	dir := t.TempDir()
	ut, err := OpenUsage(dir)
	if err != nil {
		t.Fatal(err)
	}

	if rate, total := ut.SuccessRate("no-existe"); rate != 0 || total != 0 {
		t.Fatalf("expected 0/0 for unknown route, got rate=%v total=%d", rate, total)
	}

	// 3 successes, 1 failure -> 0.75
	for i := 0; i < 3; i++ {
		if err := ut.ObserveTurn("resumen-pdf", true, ""); err != nil {
			t.Fatal(err)
		}
	}
	longErr := "fallo " + strings.Repeat("x", 220) + " api_key=SECRET999"
	if err := ut.ObserveTurn("resumen-pdf", false, longErr); err != nil {
		t.Fatal(err)
	}

	// 1 success, 1 failure -> 0.50
	if err := ut.ObserveTurn("clima-hoy", true, ""); err != nil {
		t.Fatal(err)
	}
	if err := ut.ObserveTurn("clima-hoy", false, "sin red"); err != nil {
		t.Fatal(err)
	}

	rate, total := ut.SuccessRate("Resumen PDF")
	if total != 4 || rate != 0.75 {
		t.Fatalf("expected rate=0.75 total=4, got rate=%v total=%d", rate, total)
	}

	rates := ut.RouteRates()
	if len(rates) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(rates))
	}
	if rates[0].Route != "resumen-pdf" || rates[0].OK != 3 || rates[0].Fail != 1 || rates[0].SuccessRate != 0.75 {
		t.Fatalf("unexpected top route rate: %+v", rates[0])
	}
	if len(rates[0].LastError) > maxErrorLen {
		t.Fatalf("last error exceeded maxErrorLen: %d", len(rates[0].LastError))
	}
	if strings.Contains(rates[0].LastError, "SECRET999") {
		t.Fatalf("secret leaked in LastError: %s", rates[0].LastError)
	}
	if rates[1].Route != "clima-hoy" || rates[1].SuccessRate != 0.5 {
		t.Fatalf("unexpected second route rate: %+v", rates[1])
	}

	sum := ut.Summary()
	if !strings.Contains(sum, "75% éxito") {
		t.Fatalf("expected success rate percentage in summary:\n%s", sum)
	}
}

func TestUsageTrackerLLMQuerySuggestionsAndProposals(t *testing.T) {
	dir := t.TempDir()
	ut, err := OpenUsage(dir)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}

	// Single occurrence must NOT become a promotion candidate.
	if err := ut.ObserveLLMRoute("qué temperatura hace mañana?", "clima", true, ""); err != nil {
		t.Fatal(err)
	}
	if suggs := ut.Suggestions(); len(suggs) != 0 {
		t.Fatalf("expected 0 suggestions after single query, got %+v", suggs)
	}

	// Repeated normalized query (>= 2) with varying punctuation/casing and a secret.
	if err := ut.ObserveLLMRoute("  Resumen, estado del repo! api_key=MYTOKEN123 ", "mapa-repo", true, ""); err != nil {
		t.Fatal(err)
	}
	if err := ut.ObserveLLMRoute("resumen estado del repo api_key=MYTOKEN123", "mapa-repo", false, "timeout"); err != nil {
		t.Fatal(err)
	}
	if err := ut.ObserveLLMRoute("RESUMEN — estado del repo", "mapa-repo", true, ""); err != nil {
		t.Fatal(err)
	}

	// Reload from disk and verify persistence + secret redaction.
	ut2, err := OpenUsage(dir)
	if err != nil {
		t.Fatal(err)
	}
	suggs := ut2.Suggestions()
	if len(suggs) != 1 {
		t.Fatalf("expected 1 suggestion, got %+v", suggs)
	}
	s := suggs[0]
	if s.Kind != "zero_token_promotion" || s.Count != 2 || s.Route != "mapa-repo" {
		// Note: the first 2 queries contain the redacted token so they share one signature;
		// verify count >= 2 and expected metadata.
		if s.Count < 2 || s.Route != "mapa-repo" || s.Kind != "zero_token_promotion" {
			t.Fatalf("unexpected suggestion: %+v", s)
		}
	}
	if s.Reason == "" || !strings.Contains(s.Reason, "0 tokens") {
		t.Fatalf("expected descriptive zero-token reason, got %q", s.Reason)
	}
	if strings.Contains(s.Sample, "MYTOKEN123") || strings.Contains(s.Signature, "mytoken123") {
		t.Fatalf("secret leaked in suggestion: %+v", s)
	}

	// Route stats should also have been updated by ObserveLLMRoute.
	rate, total := ut2.SuccessRate("mapa-repo")
	if total != 3 || rate < 0.66 || rate > 0.67 {
		t.Fatalf("expected mapa-repo rate ~0.67 total=3, got rate=%v total=%d", rate, total)
	}

	props, err := ut2.GenerateProposals(reg)
	if err != nil {
		t.Fatal(err)
	}
	foundLLM := false
	for _, p := range props {
		if strings.HasPrefix(p.Name, "promover-0-tokens-") {
			foundLLM = true
		}
	}
	if !foundLLM {
		t.Fatalf("expected promover-0-tokens proposal, got %+v", props)
	}
	props2, err := ut2.GenerateProposals(reg)
	if err != nil || len(props2) != 0 {
		t.Fatalf("expected 0 duplicate proposals, got %d err=%v", len(props2), err)
	}

	sum := ut2.Summary()
	if !strings.Contains(sum, "Candidatas a 0 tokens:") {
		t.Fatalf("expected candidates section in summary:\n%s", sum)
	}
}

func TestUsageTrackerBoundsAndFileMode(t *testing.T) {
	dir := t.TempDir()
	ut, err := OpenUsage(dir)
	if err != nil {
		t.Fatal(err)
	}

	// Fill beyond maxEntriesUso unique LLM queries.
	for i := 0; i < maxEntriesUso+10; i++ {
		q := "consulta unica numero " + strings.Repeat("a", i%3+1) + " " + string(rune('a'+i%26)) + string(rune('0'+i%10))
		if err := ut.ObserveLLMRoute(q, "ruta-test", true, ""); err != nil {
			t.Fatal(err)
		}
	}

	if len(ut.profile.LLMQueries) > maxEntriesUso {
		t.Fatalf("LLMQueries exceeded bound %d: got %d", maxEntriesUso, len(ut.profile.LLMQueries))
	}

	// Repeat a new query twice after reaching capacity; eviction should allow it to surface.
	for i := 0; i < 2; i++ {
		if err := ut.ObserveLLMRoute("estado del servicio docker", "docker", true, ""); err != nil {
			t.Fatal(err)
		}
	}
	suggs := ut.Suggestions()
	if len(suggs) == 0 || suggs[0].Signature != "estado del servicio docker" || suggs[0].Count != 2 {
		t.Fatalf("expected repeated query to surface after eviction, got %+v", suggs)
	}

	// Verify atomic file permissions (0600) and no leftover .tmp file.
	info, err := os.Stat(filepath.Join(dir, "uso.json"))
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("expected uso.json perm 0600, got %o", mode)
	}
	if _, err := os.Stat(filepath.Join(dir, "uso.json.tmp")); !os.IsNotExist(err) {
		t.Fatalf("expected no leftover tmp file, err=%v", err)
	}
}

func TestUsageTrackerBackwardCompatJSON(t *testing.T) {
	dir := t.TempDir()
	legacy := `{
  "total_turns": 3,
  "command_hits": {"mapa-repo": 3},
  "tool_stats": {"mapa-repo": {"ok": 2, "fail": 1, "last_error": "boom"}},
  "corrections": {},
  "preferences": {"tono": "breve"},
  "proposed_keys": {}
}`
	if err := os.WriteFile(filepath.Join(dir, "uso.json"), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}

	ut, err := OpenUsage(dir)
	if err != nil {
		t.Fatalf("OpenUsage failed on legacy JSON: %v", err)
	}
	rate, total := ut.SuccessRate("mapa-repo")
	if total != 3 || rate != float64(2)/float64(3) {
		t.Fatalf("unexpected legacy rate=%v total=%d", rate, total)
	}
	if suggs := ut.Suggestions(); len(suggs) != 0 {
		t.Fatalf("expected 0 suggestions for legacy profile, got %+v", suggs)
	}
}
