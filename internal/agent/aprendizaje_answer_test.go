package agent

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/schedule"
)

// Aprendizaje autónomo (Lucas, 2026-12-22): frases cerradas del
// dueño entran deterministas sin modelo; la conversación abierta
// sobre el tema NO se secuestra.
func TestAprendizajeFrasesCerradasNoSecuestran(t *testing.T) {
	for _, msg := range []string{
		"qué opinas del aprendizaje autónomo",
		"cuéntame cómo aprende una red neuronal",
		"el aprendizaje de Martín en el colegio va bien",
		"hola",
	} {
		if _, _, ok := clasificarFraseAprendizaje(msg); ok {
			t.Errorf("%q reclamado y no debía", msg)
		}
	}
	casos := map[string]string{
		"aprendizaje estado":             "estado",
		"/aprendizaje":                   "estado",
		"/aprendizaje ciclo":             "ciclo",
		"activa aprendizaje":             "activar",
		"activa el aprendizaje autonomo": "activar",
		"pausa aprendizaje":              "pausar",
		"ejecuta ciclo de aprendizaje":   "ciclo",
		"aprendizaje ciclo":              "ciclo",
		"informe de aprendizaje":         "informe",
		"/aprendizaje informe":           "informe",
		"/aprendizaje activar":           "activar",
		"/aprendizaje pausar":            "pausar",
	}
	for msg, quiero := range casos {
		accion, _, ok := clasificarFraseAprendizaje(msg)
		if !ok || accion != quiero {
			t.Errorf("%q -> %q,%v; quiero %s", msg, accion, ok, quiero)
		}
	}
	accion, temas, ok := clasificarFraseAprendizaje("aprendizaje temas: café con Muse; agentes locales")
	if !ok || accion != "temas" || len(temas) != 2 || temas[0] != "café con Muse" {
		t.Errorf("temas mal: %q %v %v", accion, temas, ok)
	}
}

func agenteAprendizajePrueba(t *testing.T) *Agent {
	t.Helper()
	dir := t.TempDir()
	loc, _ := time.LoadLocation("America/Bogota")
	return &Agent{
		LedgerPath: filepath.Join(dir, "ledger.jsonl"),
		Cerebro:    dir,
		Schedule: &schedule.Store{Path: filepath.Join(dir, "schedule.json"),
			LogPath: filepath.Join(dir, "schedule.log.jsonl"), Loc: loc},
	}
}

func TestAprendizajeActivarPausarInformeSinRed(t *testing.T) {
	t.Setenv("CHASE_X_BEARER_TOKEN", "")
	a := agenteAprendizajePrueba(t)

	rep, ok := a.aprendizajeAnswer("aprendizaje estado")
	if !ok || rep.Route != "aprendizaje" || !strings.Contains(rep.Text, "pausado") {
		t.Fatalf("estado inicial mal: ok=%v %q", ok, rep.Text)
	}
	rep, ok = a.aprendizajeAnswer("activa el aprendizaje autonomo")
	if !ok || !strings.Contains(rep.Text, "activo") ||
		!strings.Contains(rep.Text, "daily:08:00") ||
		!strings.Contains(rep.Text, "daily:20:00") ||
		!strings.Contains(rep.Text, "daily:22:00") {
		t.Fatalf("activar mal: ok=%v %q", ok, rep.Text)
	}
	jobs, err := a.Schedule.List()
	if err != nil || len(jobs) != 3 {
		t.Fatalf("jobs tras activar: %v %v", jobs, err)
	}
	// Activar otra vez no duplica.
	if _, ok = a.aprendizajeAnswer("activa aprendizaje"); !ok {
		t.Fatal("segundo activar no reclamó")
	}
	if jobs, _ = a.Schedule.List(); len(jobs) != 3 {
		t.Fatalf("activar duplicó jobs: %d", len(jobs))
	}
	rep, ok = a.aprendizajeAnswer("aprendizaje temas: Muse para caficultura; agentes locales")
	if !ok || !strings.Contains(rep.Text, "Muse para caficultura") {
		t.Fatalf("temas mal: ok=%v %q", ok, rep.Text)
	}
	rep, ok = a.aprendizajeAnswer("informe de aprendizaje")
	if !ok || !strings.Contains(rep.Text, "Informe diario de aprendizaje") ||
		!strings.Contains(rep.Text, "sin cuenta/API de X") {
		t.Fatalf("informe mal: ok=%v %q", ok, rep.Text)
	}
	rep, ok = a.aprendizajeAnswer("pausa aprendizaje")
	if !ok || !strings.Contains(rep.Text, "pausado") {
		t.Fatalf("pausar mal: ok=%v %q", ok, rep.Text)
	}
	if jobs, _ = a.Schedule.List(); len(jobs) != 0 {
		t.Fatalf("pausar dejó jobs: %d", len(jobs))
	}
	// Herramienta del modelo: solo estado|informe, ciclo denegado.
	if out, errStr := a.herramientaAprendizaje("estado"); out == "" || errStr != "" {
		t.Errorf("herramienta estado: %q %q", out, errStr)
	}
	if _, errStr := a.herramientaAprendizaje("ciclo"); !strings.Contains(errStr, "PERMISSION_DENIED") {
		t.Errorf("herramienta ciclo debió denegarse: %q", errStr)
	}
}
