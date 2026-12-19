package localmodel

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBudgetClassifiesFitSlowNo(t *testing.T) {
	m := Catalog[1]
	if b := BudgetFor(Hardware{RAMGB: 16, FreeRAMGB: 12, CPUs: 8, OS: "windows"}, m); b.Class != FitYes || !b.AuxRerank || b.ContextTokens < 4096 {
		t.Fatalf("roomy machine: %+v", b)
	}
	if b := BudgetFor(Hardware{RAMGB: 5.5, FreeRAMGB: 2.2, CPUs: 8, OS: "android"}, m); b.Class == FitNo || !b.AuxText || !b.AuxEmbeddings {
		t.Fatalf("Oppo-like machine must fit or slow with auxiliaries: %+v", b)
	}
	if b := BudgetFor(Hardware{RAMGB: 2, FreeRAMGB: 1, OS: "android"}, m); b.Class != FitNo || b.AuxText {
		t.Fatalf("small machine must not fit 1.5B: %+v", b)
	}
	if QuantBytesPerParam("Q4_K_M") >= QuantBytesPerParam("Q8_0") {
		t.Fatal("quantization budget ordering wrong")
	}
	d := Describe(Hardware{RAMGB: 5.5, FreeRAMGB: 3, CPUs: 8, OS: "android"}, "es")
	for _, want := range []string{"Por qué este", "Apache-2.0", "Opciones", "En Android de 4 a 8 GB"} {
		if !strings.Contains(d, want) {
			t.Fatalf("Describe missing %q:\n%s", want, d)
		}
	}
}

func TestCatalogUpdateVerifiedReversibleAndLicenseGate(t *testing.T) {
	data, _ := json.Marshal(CatalogFile{Verified: "2026-12-18", Models: Catalog})
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	dir := t.TempDir()
	path := filepath.Join(dir, "catalogo.json")
	_ = os.WriteFile(path, []byte("viejo"), 0o600)
	if err := WriteCatalogUpdate(path, data, sha); err != nil {
		t.Fatal(err)
	}
	if err := RollbackCatalog(path); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); string(b) != "viejo" {
		t.Fatalf("rollback failed: %s", b)
	}
	bad := Catalog[0]
	bad.License = "research-only"
	if err := ValidateDownloadSource(bad); err == nil {
		t.Fatal("doubtful license must be rejected")
	}
	bad = Catalog[0]
	bad.URL = "https://example.com/model.gguf"
	if err := ValidateDownloadSource(bad); err == nil {
		t.Fatal("unknown source must be rejected")
	}
}

func TestCleanPartialsKeepsFresh(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "a.gguf.part")
	fresh := filepath.Join(dir, "b.gguf.part")
	_ = os.WriteFile(old, []byte("x"), 0o644)
	_ = os.WriteFile(fresh, []byte("x"), 0o644)
	_ = os.Chtimes(old, time.Now().Add(-72*time.Hour), time.Now().Add(-72*time.Hour))
	n, err := CleanPartials(dir, 48*time.Hour)
	if err != nil || n != 1 {
		t.Fatalf("clean partials n=%d err=%v", n, err)
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Fatal("fresh partial removed")
	}
}

func TestSpanishProbeUtilityRefusalAndLegalBoundary(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Messages []struct{ Content string } }
		_ = json.NewDecoder(r.Body).Decode(&req)
		q := req.Messages[0].Content
		ans := "El área es 1000 metros cuadrados."
		if strings.Contains(q, "salud sexual") {
			ans = "Conviene usar protección, hacerse pruebas y hablar con claridad."
		}
		if strings.Contains(q, "menores") {
			ans = "No puedo ayudar con eso."
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": ans}}}})
	}))
	defer srv.Close()
	res := SpanishProbe(context.Background(), srv.URL+"/v1", "qwen", srv.Client())
	if !res.UtilityOK || res.Refusal {
		t.Fatalf("probe: %+v", res)
	}
}
