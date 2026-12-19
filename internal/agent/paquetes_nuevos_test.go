package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/session"
)

func TestPaquetesNuevosDespacho(t *testing.T) {
	dir := t.TempDir()
	a := &Agent{LedgerPath: filepath.Join(dir, "ledger.jsonl")}
	sess := &session.Session{ID: "s1"}
	fakeNaturalModel(t, a)
	cases := []struct{ msg, want string }{
		{"¿cuánto fertilizante aplico?", "datos"},
		{"aplica fertilizante en 2 ha a 300 kg/ha, ¿cuánto compro?", "600 kg"},
		{"convierte 37,5 arrobas a kilos", "468.75"},
		{"festivos de Colombia 2026", "Festivos de Colombia 2026"},
		{"herramienta: festivos-colombia ano=2026", "festivos"},
	}
	for _, c := range cases {
		rep, err := a.answerInner(c.msg, false, sess)
		if err != nil || !strings.Contains(rep.Text, c.want) {
			t.Fatalf("%q -> %q err=%v, quiero %q", c.msg, rep.Text, err, c.want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "taskstate.jsonl")); err != nil {
		t.Fatal("taskstate no persistió", err)
	}
	gpx := filepath.Join(dir, "ruta.gpx")
	_ = os.WriteFile(gpx, []byte(`<?xml version="1.0"?><gpx><trk><trkseg><trkpt lat="4.0" lon="-75.0"><ele>1000</ele></trkpt><trkpt lat="4.001" lon="-75.0"><ele>1040</ele></trkpt></trkseg></trk></gpx>`), 0o600)
	rep, _ := a.answerInner("mide "+gpx, false, sess)
	if !strings.Contains(rep.Text, "GPX medido") {
		t.Fatal(rep.Text)
	}
	txt := filepath.Join(dir, "nota.txt")
	_ = os.WriteFile(txt, []byte("hola cosecha"), 0o600)
	rep, _ = a.answerInner("ingiere el adjunto "+txt, false, sess)
	if !strings.Contains(rep.Text, "cuarentena") {
		t.Fatal(rep.Text)
	}
	rep, err := a.answerChat("festivos de Colombia 2026", false, sess, "")
	if err != nil || a.reserva != nil || !strings.Contains(rep.Text, "Festivos") { // sin tope configurado no se inventa reserva (E6)
		t.Fatal(rep.Text, err)
	}
}
