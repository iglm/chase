package cosecha

import (
	"crypto/ed25519"
	"os"
	"path/filepath"
	"testing"
)

func TestExactEdit(t *testing.T) {
	if _, err := ExactEdit("a a", "a", "b"); err == nil {
		t.Fatal("debió rechazar múltiple")
	}
	out, err := ExactEdit("hola mundo", "mundo", "Chase")
	if err != nil || out != "hola Chase" {
		t.Fatal(out, err)
	}
}
func TestRepoMap(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "x.go"), []byte("package x\ntype T struct{}\nfunc F(){}\n"), 0644)
	s, err := RepoMap(dir, 10)
	if err != nil || len(s) != 2 {
		t.Fatal(s, err)
	}
}
func TestDAGEnvelopeLoopScore(t *testing.T) {
	tasks := []TaskContract{{ID: "a", Input: "i", Output: "o", BudgetTokens: 10, DeadlineSeconds: 5}, {ID: "b", Input: "i", Output: "o", BudgetTokens: 10, DeadlineSeconds: 5, DependsOn: []string{"a"}}}
	if err := ValidateDAG(tasks, 4); err != nil {
		t.Fatal(err)
	}
	pub, priv, _ := ed25519.GenerateKey(nil)
	e := SignEnvelope(priv, "lucas", "telegram", "n1", "hola")
	if !VerifyEnvelope(pub, e) {
		t.Fatal("firma")
	}
	e.Payload = "otro"
	if VerifyEnvelope(pub, e) {
		t.Fatal("debió fallar")
	}
	l := &LoopDetector{}
	l.Add("A")
	l.Add("B")
	l.Add("A")
	if stop, _ := l.Add("B"); !stop {
		t.Fatal("ciclo")
	}
	if !RegressionGate(Scorecard{Pass: map[string]int{"x": 9}, Total: map[string]int{"x": 10}}, Scorecard{Pass: map[string]int{"x": 9}, Total: map[string]int{"x": 10}}, 0.01) {
		t.Fatal("gate")
	}
	if len(ResearchPlan("café")) != 5 {
		t.Fatal("plan")
	}
	cr := NewChangeRequest("a.txt", "viejo", "nuevo")
	if cr.Hash == "" || cr.Diff == "" {
		t.Fatal(cr)
	}
}
