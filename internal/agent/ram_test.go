package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/session"
	"github.com/iglm/chase/internal/skills"
)

// Hibernación idle 0.38: con actividad reciente no suelta nada;
// tras el idle suelta cuerpos de skill y sesiones de RAM, y lo
// canónico sigue en disco.
func TestHibernateIdleSueltaDerivadas(t *testing.T) {
	dir := t.TempDir()
	a := &Agent{
		Sessions:   session.New(filepath.Join(dir, "sessions.json")),
		Limits:     budget.Default(),
		Ledger:     budget.NewLedger(filepath.Join(dir, "l.jsonl")),
		LedgerPath: filepath.Join(dir, "l.jsonl"),
		Skills:     []skills.Skill{skills.ParseIndex("---\nname: cafe\n---\ncuerpo cargado", "cafe", filepath.Join(dir, "SKILL.md"))},
	}
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: cafe\n---\ncuerpo cargado"), 0o644)
	if got := a.Skills[0].BodyCapped(100); !strings.Contains(got, "cuerpo cargado") {
		t.Fatalf("cuerpo perezoso no cargó: %q", got)
	}
	a.Sessions.Record("telegram:1", "hola", "respuesta", "deterministic")
	a.ensureShared()
	now := time.Now()
	a.actividad.ultimoTurno.Store(now.UnixNano())
	if ok, _ := a.HibernateIdle(now, 15*time.Minute); ok {
		t.Fatal("con actividad reciente no debe hibernar")
	}
	if got := a.Skills[0].BodyCapped(100); !strings.Contains(got, "cuerpo cargado") {
		t.Fatal("soltó el cuerpo sin idle")
	}
	ok, resumen := a.HibernateIdle(now.Add(16*time.Minute), 15*time.Minute)
	if !ok || !strings.Contains(resumen, "hibernación idle") {
		t.Fatalf("no hibernó tras idle: %v %q", ok, resumen)
	}
	if !strings.Contains(resumen, "1 cuerpos de skill") {
		t.Fatalf("el cuerpo de skill debió soltarse: %q", resumen)
	}
	if got := a.Sessions.Get("telegram:1"); got == nil || len(got.Turns) != 1 {
		t.Fatalf("lo canónico no volvió de disco: %+v", got)
	}
	// Con un turno en curso jamás hiberna.
	a.actividad.enCurso.Add(1)
	a.actividad.ultimoTurno.Store(now.Add(-time.Hour).UnixNano())
	if ok, _ := a.HibernateIdle(now, time.Minute); ok {
		t.Fatal("hibernó con un turno en curso")
	}
	a.actividad.enCurso.Add(-1)
	if IdleHibernateAfter() <= 0 {
		t.Fatal("defecto de idle debe ser positivo")
	}
	t.Setenv("CHASE_IDLE_HIBERNATE_MIN", "0")
	if IdleHibernateAfter() != 0 {
		t.Fatal("CHASE_IDLE_HIBERNATE_MIN=0 debe apagar la hibernación")
	}
}

// obsLedger 0.38: el prompt base no crece con cada observación;
// la última va íntegra, las anteriores con presupuesto total y
// la cadena de citas con techo declarado.
func TestObsLedgerSinDuplicar(t *testing.T) {
	l := &obsLedger{}
	base := "PREGUNTA DEL DUEÑO"
	obs := strings.Repeat("evidencia ", 600) // ~6000 runas
	for i := 0; i < 10; i++ {
		l.add(obs)
		p := l.prompt(base, obs, true)
		// Base + anteriores (<=6000) + última (6000) + cercos:
		// nunca 10×6000 como el prompt creciente anterior.
		if len([]rune(p)) > len(base)+obsPriorBudgetRunes+6000+500 {
			t.Fatalf("prompt creció sin cota en el paso %d: %d runas", i, len([]rune(p)))
		}
		if !strings.HasPrefix(p, base) {
			t.Fatal("la base inmutable debe ir primero")
		}
	}
	if got := len([]rune(l.String())); got > obsTotalBudgetRunes+200 {
		t.Fatalf("cadena de citas sin techo: %d runas", got)
	}
	if !strings.Contains(l.String(), "podada por techo total") {
		t.Fatal("el corte de la cadena debe declararse")
	}
	// Error de validación (no en ledger): las reales son anteriores.
	p := l.prompt(base, "INVALID_ARGS: ejemplo", false)
	if !strings.Contains(p, "INVALID_ARGS") || !strings.Contains(p, "evidencia") {
		t.Fatal("prompt con error debe conservar evidencia anterior")
	}
}

// Techo de salida en origen: pruneObs declara el corte y no
// materializa la cadena entera en runas.
func TestPruneObsDeclarado(t *testing.T) {
	out := pruneObs(strings.Repeat("á", 50000))
	if len([]rune(out)) > toolObsMaxRunes+100 {
		t.Fatalf("pruneObs no acotó: %d runas", len([]rune(out)))
	}
	if !strings.Contains(out, "observación podada") {
		t.Fatal("corte no declarado")
	}
	if pruneObs("corta") != "corta" {
		t.Fatal("observación corta tocada")
	}
}
