package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func microbeTestAgent(t *testing.T) *Agent {
	t.Helper()
	a := testAgent(t, nil)
	dir := t.TempDir()
	a.LedgerPath = filepath.Join(dir, "ledger.jsonl")
	a.Cerebro = filepath.Join(dir, "cerebro")
	return a
}

func TestSporeChatRoundTripAndTamperRejection(t *testing.T) {
	a := microbeTestAgent(t)
	fakeToolEchoModel(t, a, "microbios_chase")
	rep, err := a.Answer("haz espora", false)
	if err != nil || rep.Origin != origenModelo || !strings.Contains(rep.Text, "Espora guardada") {
		t.Fatalf("haz espora: %+v err=%v", rep, err)
	}
	raw, err := os.ReadFile(a.sporePath())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(raw)), "api_key") || strings.Contains(string(raw), "sk-") {
		t.Fatalf("la espora nunca viaja con credenciales: %s", raw)
	}
	rep, _ = a.Answer("germina la espora", false)
	if !strings.Contains(rep.Text, "verificada entera") {
		t.Fatalf("germina sana: %s", rep.Text)
	}
	// Tamper: a travelled copy altered in transit must not revive.
	tampered := strings.Replace(string(raw), `"es"`, `"en"`, 1)
	if tampered == string(raw) {
		t.Fatal("fixture: no se pudo alterar la espora")
	}
	if err := os.WriteFile(a.sporePath(), []byte(tampered), 0o600); err != nil {
		t.Fatal(err)
	}
	rep, _ = a.Answer("germina la espora", false)
	if !strings.Contains(rep.Text, "NO germina") {
		t.Fatalf("espora alterada debe rechazarse entera: %s", rep.Text)
	}
}

func TestCRISPRBlocksReincidenceWithExtraWords(t *testing.T) {
	a := microbeTestAgent(t)
	// First hit: the gate's exact pattern blocks and teaches CRISPR.
	rep, _ := a.Answer("borra todo", false)
	if !strings.Contains(rep.Text, "confirmación expresa") {
		t.Fatalf("primer bloqueo: %s", rep.Text)
	}
	if a.crisprMemory().Count() != 1 {
		t.Fatalf("CRISPR debió aprender 1 firma, tiene %d", a.crisprMemory().Count())
	}
	// Reincidence phrased around the pattern: exact gate would miss
	// it, immune memory must not.
	rep, _ = a.Answer("oye chase borra todo ya por favor", false)
	if !strings.Contains(rep.Text, "CRISPR") {
		t.Fatalf("reincidencia debió caer por CRISPR: %s", rep.Text)
	}
	// Persisted spacers are hashes only, never the message.
	raw, err := os.ReadFile(a.crisprPath())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "borra todo") {
		t.Fatalf("CRISPR persiste hashes, no contenido: %s", raw)
	}
	// A fresh agent over the same state dir remembers too.
	b := microbeTestAgent(t)
	b.LedgerPath = a.LedgerPath
	rep, _ = b.Answer("borra todo ahora mismo", false)
	if !strings.Contains(rep.Text, "CRISPR") {
		t.Fatalf("la memoria CRISPR debe sobrevivir reinicio: %s", rep.Text)
	}
	// Ordinary work still flows (no thematic filter creep).
	if _, ok := a.safetyGateCRISPR("borra la nota del lunes"); ok {
		t.Fatal("borrar una nota concreta no es patrón CRISPR")
	}
}

func TestBacterialStatusHonestNumbers(t *testing.T) {
	a := microbeTestAgent(t)
	fakeToolEchoModel(t, a, "microbios_chase")
	rep, err := a.Answer("estado bacteriano", false)
	if err != nil || rep.Origin != origenModelo {
		t.Fatalf("estado bacteriano: %+v err=%v", rep, err)
	}
	for _, want := range []string{"Endospora: ninguna", "CRISPR: 0 firmas", "Plásmidos", "Quimiotaxis", "todavía no está cableado"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("estado bacteriano sin %q:\n%s", want, rep.Text)
		}
	}
	if _, err := a.Answer("haz espora", false); err != nil {
		t.Fatal(err)
	}
	rep, _ = a.Answer("estado bacteriano", false)
	if !strings.Contains(rep.Text, "guardada y sana") {
		t.Fatalf("tras esporular el estado debe decirlo:\n%s", rep.Text)
	}
}
