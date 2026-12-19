package agent

import (
	"strings"
	"testing"

	"github.com/iglm/chase/internal/session"
)

func TestCommanderDocePartes(t *testing.T) {
	a := &Agent{LedgerPath: t.TempDir() + "/ledger.jsonl"}
	sess := &session.Session{ID: "s1"}
	fakeNaturalModel(t, a)
	msg := "Tarea grande:\n1. calcula 17*24+5\n2. convierte 37,5 arrobas a kg\n3. festivos de Colombia 2026\n4. aplica fertilizante en 2 ha a 300 kg/ha, ¿cuánto compro?"
	rep, err := a.answerInner(msg, false, sess)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"1.", "413", "2.", "468", "3.", "Festivos", "4.", "600"} {
		if !strings.Contains(rep.Text, want) {
			t.Fatalf("falta %q en %s", want, rep.Text)
		}
	}
}
