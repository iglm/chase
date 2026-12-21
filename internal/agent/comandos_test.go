package agent

import (
	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/memory"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/reinicio"
	"github.com/iglm/chase/internal/session"
)

func agenteComandos(t *testing.T) *Agent {
	t.Helper()
	dir := t.TempDir()
	store, _ := memory.Load(dir)
	a := &Agent{
		Cerebro:    dir,
		LedgerPath: filepath.Join(dir, ".ledger.jsonl"),
		Ledger:     budget.NewLedger(filepath.Join(dir, ".ledger.jsonl")),
		Store:      store,
		Sessions:   session.New(filepath.Join(dir, "sesiones.json")),
	}
	a.confirmID = identidadDesdeID("terminal:local")
	return a
}

func TestComandosSetCompleto(t *testing.T) {
	a := agenteComandos(t)
	a.Sessions.Record("terminal:local", "hola chase", "hola Lucas", "deterministic")
	casos := []struct{ msg, quiere string }{
		{"/commands", "/restart"},
		{"/help", "Comandos de Chase"},
		{"/status", "Último fallo real"},
		{"/version", "Chase "},
		{"/whoami", "dueño"},
		{"/tools", "herramientas nombradas"},
		{"/tools cafe", "Coinciden"},
		{"/usage", "Uso medido"},
		{"/sessions", "Sesiones vivas"},
		{"/memory", "memoria durable"},
		{"/memory buscar cafe", "memoria"},
		{"/export", "Markdown"},
		{"/logs", "registro"},
		{"/undo", "Deshecho"},
		{"/compact", "compacto"},
		{"/new", "Hilo olvidado"},
		{"/stop", "No hay misión"},
	}
	for _, c := range casos {
		rep, ok := a.comandosAnswer(c.msg, a.Sessions.Get("terminal:local"))
		if !ok || !strings.Contains(rep.Text, c.quiere) {
			t.Errorf("%q -> ok=%v texto=%q; quiero %q", c.msg, ok, rep.Text, c.quiere)
		}
	}
}

func TestComandosNoSecuestranConversacion(t *testing.T) {
	a := agenteComandos(t)
	for _, msg := range []string{"¿cómo reinicio el router?", "cuéntame del café", "para mañana"} {
		if _, ok := a.comandosAnswer(msg, nil); ok {
			t.Errorf("%q no debía reclamar", msg)
		}
	}
}

// Caso Lucas 2026-12-20: «como reinicio chase» se reinicia él
// mismo, nunca devuelve un tutorial. Pausa larga: la marca queda
// escrita y el proceso de prueba no se re-ejecuta.
func TestRestartRealMarcaYAviso(t *testing.T) {
	t.Setenv("CHASE_RESTART_PAUSE_MS", "3600000")
	a := agenteComandos(t)
	rep, ok := a.comandosAnswer("como reinicio chase", nil)
	if !ok || !strings.Contains(rep.Text, "Me reinicio yo mismo") {
		t.Fatalf("restart -> ok=%v %q", ok, rep.Text)
	}
	if strings.Contains(rep.Text, "systemctl") || strings.Contains(rep.Text, "Docker") {
		t.Fatalf("restart devolvió tutorial: %q", rep.Text)
	}
	m, ok := reinicio.Pendiente(a.dirEstado())
	if !ok || m.Canal != "terminal" {
		t.Fatalf("marca no escrita: %+v ok=%v", m, ok)
	}
	// Proceso ya reiniciado (nonce en entorno): avisa y consume.
	t.Setenv(reinicio.EnvNonce, m.Nonce)
	rep, ok = a.comandosAnswer("/restart", nil)
	if !ok || !strings.Contains(rep.Text, "Ya volví") {
		t.Fatalf("aviso -> ok=%v %q", ok, rep.Text)
	}
	if _, ok := reinicio.Pendiente(a.dirEstado()); ok {
		t.Fatal("marca no consumida")
	}
	_ = os.Remove(reinicio.RutaMarca(a.dirEstado()))
}

func TestRestartSoloDueno(t *testing.T) {
	a := agenteComandos(t)
	a.confirmID = identidadDesdeID("telegram:999")
	rep, ok := a.comandosAnswer("/restart", nil)
	if !ok || !strings.Contains(rep.Text, "solo el dueño") {
		t.Fatalf("no-dueño -> ok=%v %q", ok, rep.Text)
	}
	if _, ok := reinicio.Pendiente(a.dirEstado()); ok {
		t.Fatal("no-dueño escribió marca de reinicio")
	}
}
