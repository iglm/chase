package agent

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestContextTransferSeisPuntos(t *testing.T) {
	a := &Agent{LedgerPath: filepath.Join(t.TempDir(), "ledger.jsonl")}
	if _, err := a.Answer("/goal vender el libro sin gastar tokens", false); err != nil {
		t.Fatal(err)
	}
	rep, err := a.Answer("/context-transfer", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Input != 0 || rep.Output != 0 {
		t.Fatalf("debe costar 0 tokens: %+v", rep)
	}
	for _, want := range []string{"## 1) Objetivo", "## 6) Siguiente paso exacto", "vender el libro", "https://github.com/iglm/chase"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("falta %q en:\n%s", want, rep.Text)
		}
	}
}
