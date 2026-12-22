package verificador

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func baseCase(t *testing.T) Case {
	t.Helper()
	path := filepath.Join(t.TempDir(), "salida.txt")
	if err := os.WriteFile(path, []byte("resultado verificado"), 0o644); err != nil {
		t.Fatal(err)
	}
	return Case{ID: "caso-1", Request: "crear salida", Producer: "chase-productor",
		Verifier: "chase-verificador", Round: 1,
		Criteria:  []Criterion{{ID: "c1", Description: "contiene resultado", Required: true, Check: "file_contains", Params: map[string]string{"path": path, "contains": "resultado"}}},
		Artifacts: []Artifact{{Path: path}},
		Claims:    []Claim{{Text: "archivo creado", Evidence: []string{path}}}}
}

func TestPass(t *testing.T) {
	r := Verify(baseCase(t), nil, nil)
	if r.Verdict != "pass" || r.Hash == "" || r.CaseHash == "" {
		t.Fatalf("verdict=%s hash=%q findings=%v", r.Verdict, r.Hash, r.Findings)
	}
}
func TestProducerCannotApprove(t *testing.T) {
	c := baseCase(t)
	c.Verifier = c.Producer
	if Verify(c, nil, nil).Verdict != "fail" {
		t.Fatal("productor=verificador debe fallar")
	}
}
func TestClaimWithoutEvidenceBlocks(t *testing.T) {
	c := baseCase(t)
	c.Claims[0].Evidence = nil
	if Verify(c, nil, nil).Verdict != "fail" {
		t.Fatal("afirmación sin evidencia debe bloquear")
	}
}
func TestEffectWithoutReceiptBlocks(t *testing.T) {
	c := baseCase(t)
	c.Effects = []Effect{{Kind: "email", Target: "tercero"}}
	if Verify(c, nil, nil).Verdict != "fail" {
		t.Fatal("efecto sin recibo debe bloquear")
	}
}
func TestMissingRequiredCheckerBlocks(t *testing.T) {
	if Verify(baseCase(t), map[string]Checker{}, nil).Verdict != "fail" {
		t.Fatal("criterio obligatorio sin chequeo debe bloquear")
	}
}
func TestSecretBlocksWithoutLeaking(t *testing.T) {
	c := baseCase(t)
	c.Text = "token=supersecreto123"
	r := Verify(c, nil, nil)
	if r.Verdict != "fail" {
		t.Fatal("secreto debe bloquear")
	}
	for _, f := range r.Findings {
		if strings.Contains(f.Evidence+f.Message, "supersecreto123") {
			t.Fatal("secret leaked")
		}
	}
}

type adversarioFalso struct{ findings []Finding }

func (a adversarioFalso) Attack(c Case) ([]Finding, error) { return a.findings, nil }

func TestAdversaryCannotApproveDeterministicFail(t *testing.T) {
	c := baseCase(t)
	c.Claims[0].Evidence = nil
	r := Verify(c, nil, adversarioFalso{[]Finding{{Severity: Info, Code: "ok", Message: "me gusta"}}})
	if r.Verdict != "fail" {
		t.Fatal("el modelo no puede convertir un fallo determinista en aprobado")
	}
}
func TestAdversaryCanBlock(t *testing.T) {
	r := Verify(baseCase(t), nil, adversarioFalso{[]Finding{{Severity: Blocker, Code: "borde", Message: "caso borde roto"}}})
	if r.Verdict != "fail" {
		t.Fatal("hallazgo adversarial blocker debe bloquear")
	}
}
func TestHumanGateAndMaxRounds(t *testing.T) {
	c := baseCase(t)
	c.RequiresHuman = true
	if Verify(c, nil, nil).Verdict != "needs_human" {
		t.Fatal("puerta humana debe pedir needs_human")
	}
	c = baseCase(t)
	c.Claims[0].Evidence = nil
	c.Round = 3
	if Verify(c, nil, nil).Verdict != "needs_human" {
		t.Fatal("tercera ronda sin pasar debe ir a la persona")
	}
}
func TestCheckersPorTipo(t *testing.T) {
	dir := t.TempDir()
	pdf := filepath.Join(dir, "doc.pdf")
	os.WriteFile(pdf, []byte("%PDF-1.4 /Type /Page /Type /Page"), 0o644)
	c := baseCase(t)
	c.Criteria = []Criterion{
		{ID: "p", Required: true, Check: "pdf_pages", Params: map[string]string{"path": pdf, "min_pages": "2"}},
		{ID: "n", Required: true, Check: "number_close", Params: map[string]string{"expected": "100", "actual": "100,4", "tolerance": "0.5"}},
		{ID: "t", Required: true, Check: "text_not_contains", Params: map[string]string{"contains": "BORRADOR"}},
	}
	c.Text = "entrega final"
	if r := Verify(c, nil, nil); r.Verdict != "pass" {
		t.Fatalf("verdict=%s findings=%v", r.Verdict, r.Findings)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("publicado ok"))
	}))
	defer srv.Close()
	c.Criteria = []Criterion{{ID: "u", Required: true, Check: "url_contains", Params: map[string]string{"url": srv.URL, "contains": "publicado", "allow_local": "true"}}}
	if r := Verify(c, nil, nil); r.Verdict != "pass" {
		t.Fatalf("url verdict=%s findings=%v", r.Verdict, r.Findings)
	}
}
func TestSaveReportYTexto(t *testing.T) {
	r := Verify(baseCase(t), nil, nil)
	path, err := SaveReport(t.TempDir(), r)
	if err != nil || path == "" {
		t.Fatalf("save: %v", err)
	}
	if !strings.Contains(TextoReporte(r), "pass") {
		t.Fatal("texto sin veredicto")
	}
}

func TestSecretEnAfirmacionNoFiltra(t *testing.T) {
	c := baseCase(t)
	c.Claims = []Claim{{Text: "token=supersecreto123"}}
	r := Verify(c, nil, nil)
	if r.Verdict != "fail" {
		t.Fatal("debe bloquear")
	}
	for _, f := range r.Findings {
		if strings.Contains(f.Evidence+f.Message, "supersecreto123") {
			t.Fatal("secret leaked via claim finding")
		}
	}
}
func TestEvidenciaYReciboVerificables(t *testing.T) {
	c := baseCase(t)
	c.Claims[0].Evidence = []string{"x"}
	c.Effects = []Effect{{Kind: "email", Target: "tercero", Receipt: "ok"}}
	if Verify(c, nil, nil).Verdict != "fail" {
		t.Fatal("evidencia/recibo de relleno no deben pasar")
	}
}
func TestCriterioVacioYOpcional(t *testing.T) {
	c := baseCase(t)
	c.Criteria = []Criterion{{ID: "v", Required: true, Check: "text_contains", Params: map[string]string{"contains": ""}}}
	c.Text = "lo que sea"
	if Verify(c, nil, nil).Verdict != "fail" {
		t.Fatal("criterio vacío no aprueba")
	}
	c.Criteria = []Criterion{{ID: "o", Required: false, Check: "text_contains", Params: map[string]string{"contains": "ausente"}}}
	if Verify(c, nil, nil).Verdict != "needs_human" {
		t.Fatal("criterio opcional que falla pide humano, no tumba")
	}
}
